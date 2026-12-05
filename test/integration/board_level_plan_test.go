// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The six board statements and the three batches of a change of the board level against the
// board's level indexes (data.md §5, measurement board_on_level): each statement, as sqlc sends it,
// is planned as the application's role with sequential scans off over a board of its own. Its plan
// scans no work_item whole and reads wi_board_on_level_bucket_idx or wi_board_on_level_status_idx
// with the level in the Index Cond - under row-level security a COALESCE of the level would be a
// Filter behind the tenant policy (known-traps.md, "A COALESCE under row-level security").
// ClearBoardColumnsBatch alone asks for every other level: `<>` is no B-tree condition. The
// statements move and count trashed entries too, so the indexes carry no `deleted_at IS NULL`.
func TestTheBoardStatementsReadTheBoardLevelIndexes(t *testing.T) {
	ctx := context.Background()
	generated, err := os.ReadFile("../../infrastructure/postgres/sqlc/Structure.sql.go")
	if err != nil {
		t.Fatalf("reading the generated statements: %v", err)
	}
	tenant := seedBoardOnLevels(ctx, t)
	pool := appPool(ctx, t)
	for _, name := range []string{
		"placeWorkItemsByStatus", "placeWorkItemsByCompletion", "placeUnplacedWorkItems",
		"countBoardCells", "setWorkItemStatusInColumn", "completeWorkItemsInColumn",
		"clearBoardColumnsBatch", "placeBoardLevelByStatusBatch", "placeUnplacedBoardLevelBatch",
	} {
		t.Run(name, func(t *testing.T) {
			plan := genericPlan(ctx, t, pool, tenant, generated, name)
			// With sequential scans off a scan of work_item remains only where no index can serve
			// the statement. A small table such as bucket may be scanned whole.
			if strings.Contains(plan, "Seq Scan on work_item") {
				t.Errorf("%s scans work_item whole:\n%s", name, plan)
			}
			reads := boardLevelRead
			if name == "clearBoardColumnsBatch" {
				reads = boardLevelScan
			}
			if !reads.MatchString(plan) {
				t.Errorf("%s reads no board-level index by its level:\n%s", name, plan)
			}
		})
	}
}

// The statements of a level's Move to (L-8) against wi_by_level_idx: LevelLinksInCollection, as
// sqlc sends it, is planned as the application's role with sequential scans off and reads the index
// with the level in the Index Cond, as the board statements do. The workspace holds nine more
// collections, so that the collection narrows a scan as it does in a real workspace. Not held to it
// by a generic plan, where the planner rightly chooses by cost: MoveLevelEntries, whose
// `ORDER BY id LIMIT $n` may walk the tenant in id order, and LevelRunInCollection, whose `= ANY`
// over an array of unknown length narrows nothing in the estimate.
func TestTheLevelStatementsReadTheLevelIndexByTheLevel(t *testing.T) {
	ctx := context.Background()
	generated, err := os.ReadFile("../../infrastructure/postgres/sqlc/Work.sql.go")
	if err != nil {
		t.Fatalf("reading the generated statements: %v", err)
	}
	tenant := seedBoardOnLevels(ctx, t)
	seedOtherCollections(ctx, t, tenant, 9)
	pool := appPool(ctx, t)
	read := regexp.MustCompile(`(?m)(Index Scan using|Index Only Scan using|Bitmap Index Scan on) ` +
		`wi_by_level_idx.*\n\s+Index Cond: .*\blevel\b`)
	for _, name := range []string{"levelLinksInCollection"} {
		t.Run(name, func(t *testing.T) {
			plan := genericPlan(ctx, t, pool, tenant, generated, name)
			if strings.Contains(plan, "Seq Scan on work_item") || !read.MatchString(plan) {
				t.Errorf("%s reads wi_by_level_idx by no level:\n%s", name, plan)
			}
		})
	}
}

// seedOtherCollections writes count more collections of 1 000 tasks each over the five levels into
// the tenant's hub and analyses work_item.
func seedOtherCollections(ctx context.Context, t *testing.T, tenant shared.ID, count int) {
	t.Helper()
	pool := adminPool(ctx, t)
	for n := 0; n < count; n++ {
		collection := freshID(t)
		if _, err := pool.Exec(ctx, `
			INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
			SELECT $2, $1, 'COLLECTION', h.id, 'Other ' || $3::int, 'b' || $3::int, h.created_by
			FROM container h WHERE h.tenant_id = $1 AND h.type = 'HUB'`,
			tenant.String(), collection.String(), n); err != nil {
			t.Fatalf("seeding a collection: %v", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO work_item (id, tenant_id, collection_id, type, path, depth, title, notes, order_key,
			                       content_language, created_by, level)
			SELECT e.id, $1, $2, 'TASK', '/' || e.id || '/', 1, 'Entry ' || e.g, '', 'a' || e.g, 'en', h.created_by,
			       (ARRAY[NULL, 'epic', 'story', 'feature', 'bug'])[e.g % 5 + 1]
			FROM (SELECT gen_random_uuid() AS id, g FROM generate_series(0, 999) g) e,
			     container h WHERE h.tenant_id = $1 AND h.type = 'HUB'`,
			tenant.String(), collection.String()); err != nil {
			t.Fatalf("seeding a collection's entries: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `ANALYZE work_item`); err != nil {
		t.Fatalf("analysing: %v", err)
	}
}

// genericPlan answers the generic plan of the generated statement name, planned as the application's
// role in tenant with sequential scans off.
func genericPlan(ctx context.Context, t *testing.T, pool *pgxpool.Pool, tenant shared.ID, generated []byte, name string) string {
	t.Helper()
	found := regexp.MustCompile("(?s)const " + name + " = `(.*?)`").FindSubmatch(generated)
	if found == nil {
		t.Fatalf("no statement %s", name)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant.String()); err != nil {
		t.Fatal(err)
	}
	results, err := tx.Conn().PgConn().Exec(ctx, "EXPLAIN (GENERIC_PLAN) "+string(found[1])).ReadAll()
	if err != nil {
		t.Fatalf("planning: %v", err)
	}
	var plan strings.Builder
	for _, result := range results {
		for _, row := range result.Rows {
			plan.Write(row[0])
			plan.WriteString("\n")
		}
	}
	return plan.String()
}

// boardLevelRead is a scan of a board-level index whose Index Cond, the line after it, holds the
// level; boardLevelScan any scan of one.
var (
	boardLevelRead = regexp.MustCompile(`(?m)(Index Scan using|Index Only Scan using|Bitmap Index Scan on) ` +
		`wi_board_on_level_\w+.*\n\s+Index Cond: .*\blevel\b`)
	boardLevelScan = regexp.MustCompile(`(Index Scan using|Index Only Scan using|Bitmap Index Scan on) wi_board_on_level_`)
)

// seedBoardOnLevels writes two workspaces, each with one collection of 4 000 tasks spread evenly over
// the system level and four own levels, three statuses and none, four columns and none, analyses
// the tables and answers the first workspace. On a near-empty table the planner rightly takes the
// smallest index on collection_id, so the plan depended on what the tests before had written.
func seedBoardOnLevels(ctx context.Context, t *testing.T) shared.ID {
	t.Helper()
	pool := adminPool(ctx, t)
	tenant := seedBoardWorkspace(ctx, t, pool)
	seedBoardWorkspace(ctx, t, pool)
	if _, err := pool.Exec(ctx, `ANALYZE work_item, bucket`); err != nil {
		t.Fatalf("analysing: %v", err)
	}
	return tenant
}

func seedBoardWorkspace(ctx context.Context, t *testing.T, pool *pgxpool.Pool) shared.ID {
	t.Helper()
	tenant, hub, collection, author := freshID(t), freshID(t), freshID(t), freshID(t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Board on levels')`,
			[]any{tenant.String(), slugOf(tenant)}},
		{`INSERT INTO container (id, tenant_id, type, name, order_key, created_by) VALUES ($2, $1, 'HUB', 'Hub', 'a0', $3)`,
			[]any{tenant.String(), hub.String(), author.String()}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
		  VALUES ($3, $1, 'COLLECTION', $2, 'Board', 'a0', $4)`,
			[]any{tenant.String(), hub.String(), collection.String(), author.String()}},
		{`INSERT INTO level (id, tenant_id, key, shape, name, icon, rank_key, board, created_at, updated_at)
		  SELECT gen_random_uuid(), $1, key, 'TASK', key, 'list', 'b' || n, key = 'story', now(), now()
		  FROM unnest(ARRAY['epic', 'story', 'feature', 'bug']) WITH ORDINALITY AS l(key, n)`,
			[]any{tenant.String()}},
		{`INSERT INTO bucket (id, tenant_id, collection_id, name, order_key)
		  SELECT gen_random_uuid(), $1, $2, 'Column ' || n, 'a' || n FROM generate_series(0, 3) n`,
			[]any{tenant.String(), collection.String()}},
	} {
		if _, err := pool.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the workspace: %v", err)
		}
	}
	// In batches, one transaction each: one statement of all rows bumps the collection's number
	// counter in one transaction, and that row's version chain makes the seed slow.
	for from := 0; from < 4000; from += 1000 {
		if _, err := pool.Exec(ctx, `
			WITH columns AS (SELECT array_agg(id ORDER BY order_key) AS ids FROM bucket WHERE collection_id = $2),
			entries AS (SELECT gen_random_uuid() AS id, g FROM generate_series($4::int, $4::int + 999) g)
			INSERT INTO work_item (id, tenant_id, collection_id, type, path, depth, title, notes, order_key,
			                       content_language, created_by, level, status, bucket_id)
			SELECT e.id, $1, $2, 'TASK', '/' || e.id || '/', 1, 'Entry ' || e.g, '', 'a' || e.g, 'en', $3,
			       (ARRAY[NULL, 'epic', 'story', 'feature', 'bug'])[e.g % 5 + 1],
			       (ARRAY[NULL, 'OPEN', 'DOING', 'DONE'])[e.g % 4 + 1],
			       c.ids[e.g % 5 + 1]
			FROM entries e, columns c`, tenant.String(), collection.String(), author.String(), from); err != nil {
			t.Fatalf("seeding the entries: %v", err)
		}
	}
	return tenant
}
