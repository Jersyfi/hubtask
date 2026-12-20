// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/test/dbtest"
)

// Moving a month out of the trail's catch-all partition detaches it, and the detach holds the lock
// every audit write of every workspace waits on until the move commits (RB-A34). This bounds that
// length with 10,000 rows in the default, on a database whose owner is a superuser and on one whose
// owner is neither superuser nor BYPASSRLS, and pins the error the attach raises for a row of a
// workspace that no longer exists. It logs whether the trail's delete trigger fires on the detached
// default; the move deletes under the purge marker either way.
func TestTheDefaultMonthMovesUnderAShortLock(t *testing.T) {
	ctx := context.Background()

	t.Run("on a self-hosted database", func(t *testing.T) {
		_, ownerDSN := databaseMigratedTo(ctx, t, "audit_move_self", latestMigration(t))
		appDSN := rewrite(t, ownerDSN, "hubtask_app", dbtest.AppPassword, "audit_move_self")
		probeTheMove(ctx, t, ownerDSN, appDSN)
	})
	t.Run("on a managed database", func(t *testing.T) {
		ownerDSN, appDSN := managedDatabase(ctx, t, "audit_move_managed")
		if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
			t.Fatalf("migrating: %v", err)
		}
		probeTheMove(ctx, t, ownerDSN, appDSN)
	})
}

const (
	moveFirst  = "31111111-1111-4111-8111-111111111111"
	moveSecond = "32222222-2222-4222-8222-222222222222"
	moveGone   = "3fffffff-ffff-4fff-8fff-ffffffffffff"
)

// moveMonth has no partition: the trail's first is 2026-08, and later ones are made by the leader.
var moveMonth = time.Date(2025, time.March, 1, 0, 0, 0, 0, time.UTC)

func probeTheMove(ctx context.Context, t *testing.T, ownerDSN, appDSN string) {
	t.Helper()
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatalf("application pool: %v", err)
	}
	defer app.Close()
	owner, err := pgxpool.New(ctx, ownerDSN)
	if err != nil {
		t.Fatalf("owner pool: %v", err)
	}
	defer owner.Close()

	for i, id := range []string{moveFirst, moveSecond} {
		inRawTenant(ctx, t, app, id, true, func(tx pgx.Tx) {
			if _, err := tx.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Move')`,
				id, []string{"move-first", "move-second"}[i]); err != nil {
				t.Fatalf("writing a workspace: %v", err)
			}
			seedDefault(ctx, t, tx, id, moveMonth, 5000)
		})
	}

	// U2: the length of the move, from the detach to the commit, while the lock is held.
	var detach, attach, whole time.Duration
	var moved int64
	var u1 string
	func() {
		tx, err := owner.Begin(ctx)
		if err != nil {
			t.Fatalf("begin: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		start := time.Now()
		if _, err := tx.Exec(ctx, `ALTER TABLE audit_log DETACH PARTITION audit_log_default`); err != nil {
			t.Fatalf("detaching: %v", err)
		}
		detach = time.Since(start)
		u1 = deleteWithoutMarker(ctx, t, tx)
		var made *string
		if err := tx.QueryRow(ctx, `SELECT ensure_audit_partition($1::date)`, moveMonth).Scan(&made); err != nil || made == nil {
			t.Fatalf("making the month's partition (%v, %v)", made, err)
		}
		for _, id := range []string{moveFirst, moveSecond} {
			moved += moveOne(ctx, t, tx, id, moveMonth)
		}
		attachStart := time.Now()
		if _, err := tx.Exec(ctx, `ALTER TABLE audit_log ATTACH PARTITION audit_log_default DEFAULT`); err != nil {
			t.Fatalf("attaching: %v", err)
		}
		attach = time.Since(attachStart)
		if err := tx.Commit(ctx); err != nil {
			t.Fatalf("commit: %v", err)
		}
		whole = time.Since(start)
	}()
	if moved != 10000 {
		t.Errorf("moved %d rows, want 10000", moved)
	}
	t.Logf("U2: 10,000 rows moved; detach %s, attach %s, detach to commit %s", detach, attach, whole)
	// Measured at about 80 ms. Past a second the leader would make every audit write wait too long,
	// and the move belongs to an operator in a quiet hour instead.
	if whole > time.Second {
		t.Errorf("the move held the trail's lock for %s, over the second the leader's move is bound by", whole)
	}
	t.Logf("U1: %s", u1)

	// A row of a workspace that no longer exists: the loop over tenant never reaches it, and the
	// attach meets it. The next month, since the first now has its partition.
	next := moveMonth.AddDate(0, 1, 0)
	inRawTenant(ctx, t, app, moveGone, true, func(tx pgx.Tx) {
		seedDefault(ctx, t, tx, moveGone, next, 1)
	})
	inRawTenant(ctx, t, app, moveFirst, true, func(tx pgx.Tx) {
		seedDefault(ctx, t, tx, moveFirst, next, 10)
	})
	tx, err := owner.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `ALTER TABLE audit_log DETACH PARTITION audit_log_default`); err != nil {
		t.Fatalf("detaching: %v", err)
	}
	var made *string
	if err := tx.QueryRow(ctx, `SELECT ensure_audit_partition($1::date)`, next).Scan(&made); err != nil || made == nil {
		t.Fatalf("making the next month's partition (%v, %v)", made, err)
	}
	moveOne(ctx, t, tx, moveFirst, next)
	_, err = tx.Exec(ctx, `ALTER TABLE audit_log ATTACH PARTITION audit_log_default DEFAULT`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("the attach with a gone workspace's row answered %v, want a refusal", err)
	}
	// The move undoes itself on exactly this code.
	if pgErr.Code != "23514" {
		t.Errorf("the attach refused with %s (%s), want check_violation", pgErr.Code, pgErr.Message)
	}
}

// seedDefault writes rows of the month as the application writes them, into the default.
func seedDefault(ctx context.Context, t *testing.T, tx pgx.Tx, tenant string, month time.Time, n int) {
	t.Helper()
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_log (id, tenant_id, seq, occurred_at, action, outcome, actor_type, hash)
		SELECT gen_random_uuid(), $1, s.n + coalesce((SELECT max(seq) FROM audit_log WHERE tenant_id = $1), 0),
		       $2::timestamptz + s.n * interval '1 minute', 'probe.written', 'SUCCESS', 'SYSTEM', '\x00'
		FROM generate_series(1, $3::int) AS s(n)`, tenant, month, n); err != nil {
		t.Fatalf("seeding the default: %v", err)
	}
}

// moveOne copies one workspace's rows of the month whole and deletes them from the detached
// default under the purge marker, reading as that workspace.
func moveOne(ctx context.Context, t *testing.T, tx pgx.Tx, tenant string, month time.Time) int64 {
	t.Helper()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		t.Fatalf("setting the workspace: %v", err)
	}
	copied, err := tx.Exec(ctx, `
		INSERT INTO audit_log SELECT d.* FROM audit_log_default d
		WHERE d.tenant_id = $1 AND d.occurred_at >= $2 AND d.occurred_at < $2::timestamptz + interval '1 month'`,
		tenant, month)
	if err != nil {
		t.Fatalf("copying: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('hubtask.trail_purge', $1, true)`, tenant); err != nil {
		t.Fatalf("setting the marker: %v", err)
	}
	deleted, err := tx.Exec(ctx, `
		DELETE FROM audit_log_default d
		WHERE d.tenant_id = $1 AND d.occurred_at >= $2 AND d.occurred_at < $2::timestamptz + interval '1 month'`,
		tenant, month)
	if err != nil {
		t.Fatalf("deleting: %v", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('hubtask.trail_purge', '', true), set_config('app.tenant_id', '', true)`); err != nil {
		t.Fatalf("clearing: %v", err)
	}
	if copied.RowsAffected() != deleted.RowsAffected() {
		t.Errorf("copied %d and deleted %d", copied.RowsAffected(), deleted.RowsAffected())
	}
	return copied.RowsAffected()
}

// deleteWithoutMarker tries one delete on the detached default without the purge marker, inside a
// savepoint, and tells whether the trail's trigger refused it.
func deleteWithoutMarker(ctx context.Context, t *testing.T, tx pgx.Tx) string {
	t.Helper()
	inner, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("savepoint: %v", err)
	}
	defer func() { _ = inner.Rollback(ctx) }()
	if _, err := inner.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, moveFirst); err != nil {
		t.Fatalf("setting the workspace: %v", err)
	}
	tag, err := inner.Exec(ctx, `DELETE FROM audit_log_default WHERE tenant_id = $1`, moveFirst)
	var pgErr *pgconn.PgError
	switch {
	case errors.As(err, &pgErr):
		return "the trigger fires on the detached default: " + pgErr.Code + " " + pgErr.Message
	case err != nil:
		t.Fatalf("deleting: %v", err)
	}
	return "the trigger does not fire on the detached default: " + tag.String()
}
