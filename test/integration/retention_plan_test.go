// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// retentionReads are the rule sweep's four candidate reads (data-retention.md §5), as
// db/queries/Retention.sql holds them, with the anchor each orders by.
var retentionReads = []string{
	"RetentionCandidatesByCompletedAt", "RetentionCandidatesByArchivedAt",
	"RetentionCandidatesByDeletedAt", "RetentionMarkedItemsDue",
}

// How the sweep's candidate reads cost on a workspace of HUBTASK_RETENTION_ENTRIES entries: each
// read's plan as the app role, and the time of a page of 1,000 from the start and from the middle.
// A measurement, not a gate, as the upgrade at scale: seeding a million entries is minutes. It
// logs, and fails only when a read does; whether an index is wanted is read from its log.
func TestTheRetentionReadsAtScale(t *testing.T) {
	entries, _ := strconv.Atoi(os.Getenv("HUBTASK_RETENTION_ENTRIES"))
	if entries <= 0 {
		t.Skip("HUBTASK_RETENTION_ENTRIES not set")
	}
	ctx := context.Background()
	owner, _ := databaseMigratedTo(ctx, t, "retention_plan", latestMigration(t))
	app := appPoolOf(ctx, t, "retention_plan")

	tenant := seedRetentionWorkspace(ctx, t, owner, entries)
	statements := retentionStatements(t)
	for _, name := range retentionReads {
		query, order := statements[name].sql, statements[name].params
		args := func(afterAt *time.Time, afterID *string) []any {
			values := map[string]any{
				"cutoff": time.Now(), "now": time.Now(), "batch": 1000, "own_chain": false,
				"rule_id": "00000000-0000-0000-0000-000000000000", "after_at": afterAt, "after_id": afterID,
			}
			out := make([]any, len(order))
			for i, param := range order {
				out[i] = values[param]
			}
			return out
		}

		var plan []string
		asApp(ctx, t, app, tenant, func(tx pgx.Tx) {
			rows, err := tx.Query(ctx, "EXPLAIN (ANALYZE, BUFFERS) "+query, args(nil, nil)...)
			if err != nil {
				t.Fatalf("%s: explaining: %v", name, err)
			}
			for rows.Next() {
				var line string
				if err := rows.Scan(&line); err != nil {
					t.Fatal(err)
				}
				plan = append(plan, line)
			}
			if err := rows.Err(); err != nil {
				t.Fatalf("%s: explaining: %v", name, err)
			}
		})
		t.Logf("%s at %d entries:\n%s", name, entries, strings.Join(plan, "\n"))

		// The middle: the anchor and identifier of the row half way through the read's set.
		var middleAt time.Time
		var middleID string
		asApp(ctx, t, app, tenant, func(tx pgx.Tx) {
			if err := tx.QueryRow(ctx, retentionMiddle[name], tenant).Scan(&middleAt, &middleID); err != nil {
				t.Fatalf("%s: finding the middle: %v", name, err)
			}
		})
		for _, from := range []struct {
			label string
			at    *time.Time
			id    *string
		}{{"first page", nil, nil}, {"middle page", &middleAt, &middleID}} {
			var took []time.Duration
			for range 5 {
				asApp(ctx, t, app, tenant, func(tx pgx.Tx) {
					started := time.Now()
					rows, err := tx.Query(ctx, query, args(from.at, from.id)...)
					if err != nil {
						t.Fatalf("%s: reading: %v", name, err)
					}
					n := 0
					for rows.Next() {
						n++
					}
					if err := rows.Err(); err != nil || n != 1000 {
						t.Fatalf("%s %s: %d rows (%v), want a full page", name, from.label, n, err)
					}
					took = append(took, time.Since(started))
				})
			}
			slices.Sort(took)
			t.Logf("%s %s per 1,000 at %d entries: min %s, median %s, max %s", name, from.label, entries,
				took[0].Round(time.Microsecond), took[2].Round(time.Microsecond), took[4].Round(time.Microsecond))
		}
	}
}

// retentionMiddle answers, as the read would order them, the row half way through each read's set.
var retentionMiddle = map[string]string{
	"RetentionCandidatesByCompletedAt": `SELECT completed_at, id::text FROM work_item WHERE tenant_id = $1
		AND completed_at IS NOT NULL AND deleted_at IS NULL AND archived_at IS NULL
		ORDER BY completed_at, id OFFSET (SELECT count(*) / 2 FROM work_item WHERE tenant_id = $1
		AND completed_at IS NOT NULL AND deleted_at IS NULL AND archived_at IS NULL) LIMIT 1`,
	"RetentionCandidatesByArchivedAt": `SELECT archived_at, id::text FROM work_item WHERE tenant_id = $1
		AND archived_at IS NOT NULL AND deleted_at IS NULL
		ORDER BY archived_at, id OFFSET (SELECT count(*) / 2 FROM work_item WHERE tenant_id = $1
		AND archived_at IS NOT NULL AND deleted_at IS NULL) LIMIT 1`,
	"RetentionCandidatesByDeletedAt": `SELECT deleted_at, id::text FROM work_item WHERE tenant_id = $1
		AND deleted_at IS NOT NULL
		ORDER BY deleted_at, id OFFSET (SELECT count(*) / 2 FROM work_item WHERE tenant_id = $1
		AND deleted_at IS NOT NULL) LIMIT 1`,
	"RetentionMarkedItemsDue": `SELECT pending_until, item_id::text FROM work_item_retention
		WHERE tenant_id = $1 AND pending_until IS NOT NULL
		ORDER BY pending_until, item_id OFFSET (SELECT count(*) / 2 FROM work_item_retention
		WHERE tenant_id = $1 AND pending_until IS NOT NULL) LIMIT 1`,
}

// asApp runs fn in a transaction of the app role with the workspace set, as the wrapper of rule 3
// sets it.
func asApp(ctx context.Context, t *testing.T, app *pgxpool.Pool, tenant string, fn func(pgx.Tx)) {
	t.Helper()
	tx, err := app.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
		t.Fatal(err)
	}
	fn(tx)
}

type retentionStatement struct {
	sql    string
	params []string
}

// retentionStatements reads the four reads out of the query file, each sqlc argument turned into a
// positional one, so the measurement reads what the server runs.
func retentionStatements(t *testing.T) map[string]retentionStatement {
	t.Helper()
	raw, err := os.ReadFile("../../db/queries/Retention.sql")
	if err != nil {
		t.Fatal(err)
	}
	arg := regexp.MustCompile(`sqlc\.n?arg\('(\w+)'\)`)
	found := map[string]retentionStatement{}
	for _, block := range strings.Split(string(raw), "-- name: ")[1:] {
		name := strings.Fields(block)[0]
		if !slices.Contains(retentionReads, name) {
			continue
		}
		var body []string
		for _, line := range strings.Split(block, "\n")[1:] {
			if !strings.HasPrefix(strings.TrimSpace(line), "--") {
				body = append(body, line)
			}
		}
		var params []string
		sql := arg.ReplaceAllStringFunc(strings.TrimSpace(strings.Join(body, "\n")), func(m string) string {
			param := arg.FindStringSubmatch(m)[1]
			at := slices.Index(params, param)
			if at < 0 {
				params = append(params, param)
				at = len(params) - 1
			}
			return fmt.Sprintf("$%d", at+1)
		})
		found[name] = retentionStatement{sql: strings.TrimSuffix(sql, ";"), params: params}
	}
	if len(found) != len(retentionReads) {
		t.Fatalf("found %d of the %d reads in Retention.sql", len(found), len(retentionReads))
	}
	return found
}

// seedRetentionWorkspace writes a workspace whose entries are all completed long ago, one in three
// also archived and one in three in the trash, and one in thirty marked as due: each read's set is
// a third of the workspace or more, every row of it before the cutoff, the case the sweep's
// keyset walks through when a condition or a hold keeps the rows it reads.
func seedRetentionWorkspace(ctx context.Context, t *testing.T, owner *pgxpool.Pool, entries int) string {
	t.Helper()
	seeded := time.Now()
	var tenant string
	if err := owner.QueryRow(ctx, `
		WITH t AS (
		  INSERT INTO tenant (id, slug, display_name)
		  VALUES (gen_random_uuid(), 'retention-plan', 'Retention plan') RETURNING id
		), h AS (
		  INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		  SELECT gen_random_uuid(), t.id, 'HUB', 'Hub', 'a0', gen_random_uuid() FROM t
		  RETURNING id, tenant_id, created_by
		), c AS (
		  INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
		  SELECT gen_random_uuid(), h.tenant_id, 'COLLECTION', h.id, 'Collection ' || g, 'a' || g, h.created_by
		  FROM h, generate_series(0, 9) g RETURNING tenant_id
		)
		SELECT DISTINCT tenant_id::text FROM c`).Scan(&tenant); err != nil {
		t.Fatalf("seeding the workspace: %v", err)
	}
	// In batches, one transaction each, as upgrade_at_scale_test seeds: one statement of a million
	// rows makes each collection's counter row's version chain quadratic.
	const batch = 10_000
	for from := 1; from <= entries; from += batch {
		if _, err := owner.Exec(ctx, `
			WITH c AS (
			  SELECT id, tenant_id, created_by, row_number() OVER (ORDER BY id) - 1 AS n
			  FROM container WHERE type = 'COLLECTION'
			)
			INSERT INTO work_item (id, tenant_id, collection_id, type, path, depth, title, order_key,
			                       content_language, created_by, is_completed, completed_at, archived_at,
			                       deleted_at)
			SELECT gen_random_uuid(), c.tenant_id, c.id, 'TASK', '/' || gen_random_uuid() || '/', 1,
			       'Entry ' || g, 'a' || g, 'en', c.created_by, true,
			       timestamptz '2020-01-01' + g * interval '1 second',
			       CASE WHEN g % 3 = 1 THEN timestamptz '2021-01-01' + g * interval '1 second' END,
			       CASE WHEN g % 3 = 2 THEN timestamptz '2022-01-01' + g * interval '1 second' END
			FROM generate_series($1::int, least($1::int + $2::int - 1, $3::int)) g JOIN c ON c.n = g % 10`,
			from, batch, entries); err != nil {
			t.Fatalf("seeding the entries: %v", err)
		}
	}
	if _, err := owner.Exec(ctx, `
		INSERT INTO work_item_retention (tenant_id, item_id, pending_until, rule_id, action)
		SELECT tenant_id, id, completed_at + interval '1 day', gen_random_uuid(), 'HARD_DELETE'
		FROM work_item WHERE deleted_at IS NULL AND archived_at IS NULL
		  AND hashtext(id::text) % 10 = 0`); err != nil {
		t.Fatalf("marking entries: %v", err)
	}
	if _, err := owner.Exec(ctx, `ANALYZE`); err != nil {
		t.Fatal(err)
	}
	t.Logf("seeded %d entries in %s", entries, time.Since(seeded).Round(time.Millisecond))
	return tenant
}
