// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/test/dbtest"
)

// The third way an installation gets a database: one the operator brings and hands over as a
// connection string (ADR-0052). `database.enabled` is off in the chart by default, and every
// deployment reads its DSN from a Secret, so the chart supports it. The *migrations* have to as
// well.
//
// Nothing else in the suite would notice if they did not: Compose, CI and the integration
// environment all migrate as the PostgreSQL **superuser**, and a superuser ignores
// `FORCE ROW LEVEL SECURITY`. A managed service hands out an owner with `CREATEROLE` and no
// superuser, and under that role a migration cannot seed rows its own policy forbids anybody to
// write - migration 0002's system defaults are such rows.
//
// So this test migrates the way a managed service would, in a database of its own on the shared
// container. What it guards is not a feature but an absence of privilege: the day somebody writes a
// migration that only a superuser can apply, this turns red instead of a customer's installation.

// managedOwnerPassword is a fixture, not a secret: it lives for the length of the container.
const managedOwnerPassword = "test-only-managed-owner"

// managedDatabase creates a database owned by hubtask_migrator, the role the schema's own grants
// name, and hands back the DSNs to reach it as the owner and as the application.
//
// The two roles already exist, created by the shared database's migration - which is exactly the
// arrangement `0001_init.sql` describes for a managed instance: "the operator creates the two roles
// beforehand". All this adds is a login for the owner, because a managed service would have handed
// one over.
func managedDatabase(ctx context.Context, t *testing.T, name string) (ownerDSN, appDSN string) {
	t.Helper()
	shared := dbtest.Start(t)

	admin, err := pgxpool.New(ctx, shared.AdminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	// ALTER ROLE and CREATE DATABASE take no parameters, so the two values that reach them are a
	// constant and a name this file chose. Quoted anyway, which is the habit rule 9 rests on.
	if _, err := admin.Exec(ctx,
		"ALTER ROLE hubtask_migrator WITH LOGIN PASSWORD '"+managedOwnerPassword+"'"); err != nil {
		t.Fatalf("granting the owner a login: %v", err)
	}
	if _, err := admin.Exec(ctx, `DROP DATABASE IF EXISTS "`+name+`"`); err != nil {
		t.Fatalf("dropping a previous %s: %v", name, err)
	}
	if _, err := admin.Exec(ctx, `CREATE DATABASE "`+name+`" OWNER hubtask_migrator`); err != nil {
		t.Fatalf("creating %s: %v", name, err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		pool, err := pgxpool.New(cleanup, shared.AdminDSN)
		if err != nil {
			return
		}
		defer pool.Close()
		_, _ = pool.Exec(cleanup, `DROP DATABASE IF EXISTS "`+name+`" WITH (FORCE)`)
	})

	return rewrite(t, shared.AdminDSN, "hubtask_migrator", managedOwnerPassword, name),
		rewrite(t, shared.AdminDSN, "hubtask_app", dbtest.AppPassword, name)
}

// inRawTenant runs fn inside a transaction with the tenant set the way the transaction wrapper sets
// it (ADR-0010).
//
// The rollback is deferred rather than trailing, and that is not tidiness: a `t.Fatalf` inside a
// transaction ends the test's goroutine, the connection is never returned, and the pool's Close
// waits for it until the package's timeout. The failure then reads as "the suite hung" rather than
// as the assertion that actually failed.
func inRawTenant(ctx context.Context, t *testing.T, pool *pgxpool.Pool, tenantID string, commit bool, fn func(pgx.Tx)) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantID); err != nil {
		t.Fatalf("setting the tenant: %v", err)
	}
	fn(tx)
	if commit {
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit: %v", err)
		}
	}
}

// rewrite points a DSN at another role and another database on the same server.
func rewrite(t *testing.T, dsn, user, password, database string) string {
	t.Helper()
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("the shared DSN is not a URL: %v", err)
	}
	parsed.User = url.UserPassword(user, password)
	parsed.Path = "/" + database
	return parsed.String()
}

// The regression guard, and the whole point of the file: every migration applies under an owner
// that is not a superuser and cannot become one.
func TestTheMigrationsApplyWithoutASuperuser(t *testing.T) {
	ctx := context.Background()
	ownerDSN, _ := managedDatabase(ctx, t, "hubtask_managed")

	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	defer owner.Close()

	// What a managed service gives you, stated rather than assumed - if this ever became a
	// superuser the test below would prove nothing at all.
	var super, bypass, createRole bool
	if err := owner.QueryRow(ctx, `
		SELECT rolsuper, rolbypassrls, rolcreaterole FROM pg_roles WHERE rolname = 'hubtask_migrator'`).
		Scan(&super, &bypass, &createRole); err != nil {
		t.Fatalf("reading the owner: %v", err)
	}
	if super || bypass {
		t.Fatalf("the owner is superuser=%t bypassrls=%t, so this test is not testing anything", super, bypass)
	}

	if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
		t.Fatalf("the migrations do not apply on a database an operator brings: %v", err)
	}

	// The seed migration 0002 could not write before ADR-0052.
	var defaults int
	if err := owner.QueryRow(ctx,
		`SELECT count(*) FROM item_capability_profile WHERE tenant_id IS NULL`).Scan(&defaults); err != nil {
		t.Fatalf("reading the system defaults: %v", err)
	}
	if defaults != 3 {
		t.Errorf("the system defaults are %d rows, want 3", defaults)
	}

	// And a migration that changes one of them later (0185) is applied by the same owner.
	var children string
	if err := owner.QueryRow(ctx, `SELECT allowed_child_types::text FROM item_capability_profile
		WHERE tenant_id IS NULL AND type = 'TASK'`).Scan(&children); err != nil {
		t.Fatalf("reading the task's children: %v", err)
	}
	if children != "{WORK_PACKAGE,ACTIVITY}" {
		t.Errorf("the system TASK row holds %s after migrating as the owner", children)
	}
}

// And the claim ADR-0052 turns on: freeing the owner frees nobody else. This is the test that has
// to fail if freeing the owner is ever widened into a hole.
func TestTheBoundaryHoldsOnADatabaseWithoutASuperuser(t *testing.T) {
	ctx := context.Background()
	ownerDSN, appDSN := managedDatabase(ctx, t, "hubtask_managed_boundary")
	if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
		t.Fatalf("migrating: %v", err)
	}

	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("application pool: %v", err)
	}
	defer app.Close()

	t.Run("the application role is still bounded", func(t *testing.T) {
		var super, bypass bool
		if err := app.QueryRow(ctx,
			`SELECT rolsuper, rolbypassrls FROM pg_roles WHERE rolname = 'hubtask_app'`).
			Scan(&super, &bypass); err != nil {
			t.Fatalf("reading the role: %v", err)
		}
		if super || bypass {
			t.Errorf("hubtask_app is superuser=%t bypassrls=%t", super, bypass)
		}
	})

	t.Run("it may read the system defaults", func(t *testing.T) {
		var visible int
		if err := app.QueryRow(ctx,
			`SELECT count(*) FROM item_capability_profile WHERE tenant_id IS NULL`).Scan(&visible); err != nil {
			t.Fatalf("query: %v", err)
		}
		if visible != 3 {
			t.Errorf("the application sees %d system defaults, want 3", visible)
		}
	})

	t.Run("and may not write them", func(t *testing.T) {
		_, err := app.Exec(ctx, `
			INSERT INTO item_capability_profile (tenant_id, type, capabilities, allowed_child_types, max_depth)
			VALUES (NULL, 'TASK', ARRAY['COMPLETION'], ARRAY[]::item_type[], 3)`)
		if err == nil {
			t.Fatal("the application wrote a system default")
		}
		if !strings.Contains(err.Error(), "row-level security") {
			t.Errorf("refused for the wrong reason: %v", err)
		}
	})

	t.Run("without a tenant it sees nothing", func(t *testing.T) {
		var tenants, items int
		if err := app.QueryRow(ctx,
			`SELECT (SELECT count(*) FROM tenant), (SELECT count(*) FROM work_item)`).
			Scan(&tenants, &items); err != nil {
			t.Fatalf("query: %v", err)
		}
		if tenants != 0 || items != 0 {
			t.Errorf("visible without a tenant: %d tenants, %d items", tenants, items)
		}
	})

	// The behavioural half: two workspaces written through the application role the way the
	// transaction wrapper writes them, and neither sees the other.
	t.Run("one tenant sees nothing of another", func(t *testing.T) {
		const (
			first  = "11111111-1111-4111-8111-111111111111"
			second = "22222222-2222-4222-8222-222222222222"
		)
		for i, id := range []string{first, second} {
			inRawTenant(ctx, t, app, id, true, func(tx pgx.Tx) {
				if _, err := tx.Exec(ctx,
					`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, $3)`,
					id, fmt.Sprintf("managed-%d", i), fmt.Sprintf("Managed %d", i)); err != nil {
					t.Fatalf("writing a workspace: %v", err)
				}
			})
		}

		for _, id := range []string{first, second} {
			inRawTenant(ctx, t, app, id, false, func(tx pgx.Tx) {
				var visible int
				var seen string
				if err := tx.QueryRow(ctx,
					`SELECT count(*), coalesce(max(id::text), '') FROM tenant`).Scan(&visible, &seen); err != nil {
					t.Fatalf("query: %v", err)
				}
				if visible != 1 || seen != id {
					t.Errorf("under %s the application sees %d workspaces (%s)", id, visible, seen)
				}
			})
		}
	})

	t.Run("exactly one table gives up FORCE", func(t *testing.T) {
		owner, err := pgxpool.New(ctx, ownerDSN)
		if err != nil {
			t.Fatalf("owner pool: %v", err)
		}
		defer owner.Close()

		rows, err := owner.Query(ctx, `
			SELECT c.relname
			FROM pg_class c
			JOIN pg_namespace n ON n.oid = c.relnamespace
			JOIN pg_attribute a ON a.attrelid = c.oid AND a.attname = 'tenant_id' AND NOT a.attisdropped
			WHERE n.nspname = 'public' AND c.relkind IN ('r', 'p') AND NOT c.relispartition
			  AND NOT (c.relrowsecurity AND c.relforcerowsecurity)
			ORDER BY c.relname`)
		if err != nil {
			t.Fatalf("catalogue query: %v", err)
		}
		defer rows.Close()
		for rows.Next() {
			var table string
			if err := rows.Scan(&table); err != nil {
				t.Fatalf("scan: %v", err)
			}
			if _, documented := rlsExceptions[table]; !documented {
				t.Errorf("%s has no forced row level security and no entry saying why", table)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("rows: %v", err)
		}
	})

	// The owner's policies reach the tables the doors read (legal holds among them), but not the
	// trail's partitions, each of which carries its own tenant policy. The drop asks each partition
	// one workspace at a time, as that workspace, so an aged month goes here as on a self-hosted
	// database: a hold keeps its month, and every workspace of a month that went is counted.
	t.Run("the trail drops an aged month and counts each workspace", func(t *testing.T) {
		const (
			held  = "41111111-1111-4111-8111-111111111111"
			other = "42222222-2222-4222-8222-222222222222"
		)
		now := time.Now().UTC()
		keptMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -16, 0)
		goneMonth := keptMonth.AddDate(0, 1, 0)
		var keptPart, gonePart string
		if err := app.QueryRow(ctx, `SELECT ensure_audit_partition($1::date), ensure_audit_partition($2::date)`,
			keptMonth, goneMonth).Scan(&keptPart, &gonePart); err != nil {
			t.Fatalf("making the months: %v", err)
		}
		trail := func(tx pgx.Tx, tenant string, month time.Time, n int) {
			if _, err := tx.Exec(ctx, `
				INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
				SELECT gen_random_uuid(), $1,
				       s.n + coalesce((SELECT max(seq) FROM audit_log WHERE tenant_id = $1), 0),
				       $2::timestamptz + s.n * interval '1 hour', 'container.created', 'SUCCESS', 'SYSTEM', '\x00'
				FROM generate_series(1, $3::int) AS s(n)`, tenant, month, n); err != nil {
				t.Fatalf("writing the trail: %v", err)
			}
		}
		for i, id := range []string{held, other} {
			inRawTenant(ctx, t, app, id, true, func(tx pgx.Tx) {
				if _, err := tx.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Trail')`,
					id, fmt.Sprintf("managed-trail-%d", i)); err != nil {
					t.Fatalf("writing a workspace: %v", err)
				}
			})
		}
		inRawTenant(ctx, t, app, held, true, func(tx pgx.Tx) {
			trail(tx, held, keptMonth, 1)
			if _, err := tx.Exec(ctx, `
				INSERT INTO legal_hold (id, tenant_id, scope_kind, reason, placed_by)
				VALUES (gen_random_uuid(), $1, 'TENANT', 'litigation', gen_random_uuid())`, held); err != nil {
				t.Fatalf("placing the hold: %v", err)
			}
		})
		// A month without a partition: its entry is in the default, aged, and counted as this
		// workspace's under FORCE.
		strayMonth := time.Date(2024, time.September, 1, 0, 0, 0, 0, time.UTC)
		inRawTenant(ctx, t, app, other, true, func(tx pgx.Tx) {
			trail(tx, other, keptMonth, 1)
			trail(tx, other, goneMonth, 3)
			trail(tx, other, strayMonth, 1)
		})

		rows, err := app.Query(ctx, `SELECT part, coalesce(workspace::text, ''), coalesce(entries, -1), outcome
			FROM drop_audit_partition(400)`)
		if err != nil {
			t.Fatalf("dropping: %v", err)
		}
		defer rows.Close()
		var answers []string
		for rows.Next() {
			var part, workspace, outcome string
			var entries int64
			if err := rows.Scan(&part, &workspace, &entries, &outcome); err != nil {
				t.Fatalf("scan: %v", err)
			}
			answers = append(answers, fmt.Sprintf("%s %s %s %d", outcome, part, workspace, entries))
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("reading the drop: %v", err)
		}
		want := []string{
			fmt.Sprintf("held %s  -1", keptPart),
			fmt.Sprintf("dropped %s %s 3", gonePart, other),
			"default_aged audit_log_default  1",
		}
		if fmt.Sprint(answers) != fmt.Sprint(want) {
			t.Errorf("the drop answered %q, want %q", answers, want)
		}
	})

	// Entries in the catch-all partition move into their month here too, as the leader asks: the
	// move finds the oldest month as each workspace, reads and deletes each workspace's rows as
	// that workspace, and each keeps seeing only its own. The month is older than the previous
	// subtest's stray entry.
	t.Run("a stray month moves into its own partition", func(t *testing.T) {
		const (
			first  = "44444444-4444-4444-8444-444444444444"
			second = "45555555-5555-4555-8555-555555555555"
		)
		month := time.Date(2024, time.June, 1, 0, 0, 0, 0, time.UTC)
		for i, id := range []string{first, second} {
			inRawTenant(ctx, t, app, id, true, func(tx pgx.Tx) {
				if _, err := tx.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Stray')`,
					id, fmt.Sprintf("managed-stray-%d", i)); err != nil {
					t.Fatalf("writing a workspace: %v", err)
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
					SELECT gen_random_uuid(), $1, s.n, $2::timestamptz + s.n * interval '1 hour',
					       'container.created', 'SUCCESS', 'SYSTEM', '\x00'
					FROM generate_series(1, $3::int) AS s(n)`, id, month, i+1); err != nil {
					t.Fatalf("writing the trail: %v", err)
				}
			})
		}
		var movedMonth time.Time
		var moved int64
		var outcome string
		if err := app.QueryRow(ctx, `SELECT moved_month, moved, outcome FROM move_audit_default_month(NULL)`).
			Scan(&movedMonth, &moved, &outcome); err != nil {
			t.Fatalf("moving: %v", err)
		}
		if outcome != "moved" || moved != 3 || !movedMonth.Equal(month) {
			t.Errorf("the move answered %s with %d entries of %s, want 3 of 2024-06 moved",
				outcome, moved, movedMonth.Format("2006-01"))
		}
		for i, id := range []string{first, second} {
			inRawTenant(ctx, t, app, id, false, func(tx pgx.Tx) {
				var inMonth, inDefault int
				if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM audit_log_2024_06),
					(SELECT count(*) FROM audit_log_default WHERE occurred_at < '2024-07-01')`).
					Scan(&inMonth, &inDefault); err != nil {
					t.Fatalf("reading the trail: %v", err)
				}
				if inMonth != i+1 || inDefault != 0 {
					t.Errorf("the workspace sees %d entries in its month and %d left in the default, want %d and 0",
						inMonth, inDefault, i+1)
				}
			})
		}
	})

	// A stream's month goes whole, and the evidence counts its rows on this database too: each
	// workspace's rows are counted as that workspace.
	t.Run("a stream's month is counted before it goes", func(t *testing.T) {
		const writer = "43333333-3333-4333-8333-333333333333"
		owner, err := pgxpool.New(ctx, ownerDSN)
		if err != nil {
			t.Fatalf("owner pool: %v", err)
		}
		defer owner.Close()
		// The history partition reaches up to the month after the migration; an aged month needs it
		// ended earlier, which the owner may do to an empty table.
		month := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
		for _, statement := range []string{
			`ALTER TABLE activity_entry DETACH PARTITION activity_entry_history`,
			`ALTER TABLE activity_entry ATTACH PARTITION activity_entry_history FOR VALUES FROM (MINVALUE) TO ('2025-01-01')`,
		} {
			if _, err := owner.Exec(ctx, statement); err != nil {
				t.Fatalf("ending the history early: %v", err)
			}
		}
		var made *string
		if err := app.QueryRow(ctx, `SELECT ensure_stream_partition('activity_entry', $1::date)`, month).Scan(&made); err != nil || made == nil {
			t.Fatalf("making the month (%v, %v)", made, err)
		}
		inRawTenant(ctx, t, app, writer, true, func(tx pgx.Tx) {
			if _, err := tx.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'managed-stream', 'Stream')`,
				writer); err != nil {
				t.Fatalf("writing a workspace: %v", err)
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO activity_entry (id, tenant_id, actor_type, verb, occurred_at)
				SELECT gen_random_uuid(), $1, 'SYSTEM', 'updated', $2::timestamptz + s.n * interval '1 hour'
				FROM generate_series(1, 4) AS s(n)`, writer, month); err != nil {
				t.Fatalf("writing the stream: %v", err)
			}
		})
		var removed int64 = -1
		if err := app.QueryRow(ctx, `SELECT rows_removed FROM drop_stream_partition('activity_entry', 30)
			WHERE dropped = $1`, *made).Scan(&removed); err != nil {
			t.Fatalf("dropping: %v", err)
		}
		if removed != 4 {
			t.Errorf("the month went with %d rows counted, want 4", removed)
		}
	})
}

// 0336 drew the stable keys of hubs, saved views and rules written before 0293, as the owner -
// which FORCE showed no row on a database whose owner is neither superuser nor BYPASSRLS, so the
// walk found nothing and reported success. 0483 walks again with a policy for its own length.
func TestTheStableKeysAreDrawnOnADatabaseWithoutASuperuser(t *testing.T) {
	ctx := context.Background()
	ownerDSN, appDSN := managedDatabase(ctx, t, "hubtask_managed_keys")
	if err := dbtest.MigrateTo(ctx, ownerDSN, 292); err != nil {
		t.Fatalf("migrating to 292: %v", err)
	}
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("application pool: %v", err)
	}
	defer app.Close()

	const (
		workspace = "51111111-1111-4111-8111-111111111111"
		author    = "52222222-2222-4222-8222-222222222222"
	)
	inRawTenant(ctx, t, app, workspace, true, func(tx pgx.Tx) {
		for _, statement := range []string{
			`INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'managed-keys', 'Keys')`,
			`INSERT INTO account (id, tenant_id, display_name) VALUES ('` + author + `', $1, 'Ines')`,
			`INSERT INTO container (id, tenant_id, type, name, order_key, created_by, created_at)
			 VALUES (gen_random_uuid(), $1, 'HUB', 'Operations', 'a', gen_random_uuid(), now())`,
			`INSERT INTO saved_view (id, tenant_id, scope_type, name, layout, query, created_at)
			 VALUES (gen_random_uuid(), $1, 'TENANT', 'Open work', 'LIST_COLLAPSED', '{}'::jsonb, now())`,
			`INSERT INTO automation_rule (id, tenant_id, scope_type, name, run_as, trigger, actions, created_by)
			 VALUES (gen_random_uuid(), $1, 'TENANT', 'Close stale', '` + author + `', '{}'::jsonb,
			         '[]'::jsonb, '` + author + `')`,
		} {
			if _, err := tx.Exec(ctx, statement, workspace); err != nil {
				t.Fatalf("seeding at 292: %v", err)
			}
		}
	})

	if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
		t.Fatalf("migrating on: %v", err)
	}
	inRawTenant(ctx, t, app, workspace, false, func(tx pgx.Tx) {
		var hubs, views, rules int
		if err := tx.QueryRow(ctx, `
			SELECT (SELECT count(*) FROM container WHERE type = 'HUB' AND handle IS NULL),
			       (SELECT count(*) FROM saved_view WHERE key IS NULL),
			       (SELECT count(*) FROM automation_rule WHERE key IS NULL)`).Scan(&hubs, &views, &rules); err != nil {
			t.Fatalf("reading the keys: %v", err)
		}
		if hubs != 0 || views != 0 || rules != 0 {
			t.Errorf("without a key: %d hubs, %d views, %d rules; want none", hubs, views, rules)
		}
	})
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	defer owner.Close()
	var left int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM pg_policy WHERE polname = 'keys_backfill'`).Scan(&left); err != nil || left != 0 {
		t.Errorf("the walk left %d of its policies (%v)", left, err)
	}
}
