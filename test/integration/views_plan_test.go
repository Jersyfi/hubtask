// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/query"
)

// The views' statements as the compiler writes them (data.md §8.3), planned as the application's
// role with sequential scans off over a ladder of its own: 200 epics, four stories each, ten
// sub-tasks each story, beside three more collections. Under row-level security a function that is
// not leakproof over another row's column is no index condition (known-traps.md, "A function under
// row-level security"), so each plan is read for the conditions an index must carry.

var viewsEpic = view.LevelRef{Key: "epic", Shape: "TASK", Stored: "epic"}

// The nearest ancestor reads the entries on an entry's path by their keys: an epic is found by
// work_item_pkey, never by a filter over every epic of the workspace.
func TestTheNearestAncestorReadsThePathByItsKeys(t *testing.T) {
	ctx := context.Background()
	tenant, collection, epic := seedViewsLadder(ctx, t)
	search := viewsSearch(t, collection, map[string]any{"field": "ancestor.epic", "op": "EQ", "value": epic.String()}, view.Spec{})
	statement, err := query.Rows(search, query.Boundary{}, 51)
	if err != nil {
		t.Fatalf("compiling: %v", err)
	}
	plan := explainAsApp(ctx, t, appPool(ctx, t), tenant, statement)
	byKey := regexp.MustCompile(`(?m)Index Scan using work_item_pkey on work_item a\b.*\n\s+Index Cond: \(id = pa\.id\)`)
	if !byKey.MatchString(plan) || pathFilter.MatchString(plan) {
		t.Errorf("the ancestor is not read by its key:\n%s", plan)
	}
}

// Grouped by ancestor in two phases (data.md §8.3): each group reads its head's subtree by the path
// range, both ends of it in wi_path_idx's Index Cond and no other index ANDed to it - at 10⁶ the
// collection's index was, 56 745 entries a group - and no entry's key is a filter over the path.
func TestAGroupingByAncestorReadsEachHeadsSubtree(t *testing.T) {
	ctx := context.Background()
	tenant, collection, _ := seedViewsLadder(ctx, t)
	group, err := view.ParseGroupBy(map[string]any{"field": "ancestor.epic", "limit_per_group": 20}, "/group_by")
	if err != nil {
		t.Fatalf("the grammar refused the grouping: %v", err)
	}
	statement, err := query.PagedGroups(viewsSearch(t, collection, nil, view.Spec{GroupBy: group}), shared.ID(""), 21)
	if err != nil {
		t.Fatalf("compiling: %v", err)
	}
	plan := explainAsApp(ctx, t, appPool(ctx, t), tenant, statement)
	subtree := regexp.MustCompile(`(?m)(Index Scan using|Bitmap Index Scan on) wi_path_idx.*\n\s+Index Cond: .*path ~>=~ k\.p\) AND \(path ~<~ k\.e\)`)
	// A BitmapAnd elsewhere - the entries without an ancestor read by the scope - is the planner's
	// choice; ANDed to the path range it is the read of the whole collection.
	rangeAnded := regexp.MustCompile(`(?m)BitmapAnd.*\n(.*\n){0,3}?.*Bitmap Index Scan on wi_path_idx`)
	if !subtree.MatchString(plan) || pathFilter.MatchString(plan) || rangeAnded.MatchString(plan) {
		t.Errorf("a group reads no subtree by its path range alone:\n%s", plan)
	}
	// Whether a head's subtree holds another entry on the level is read by the level and the path
	// range in one index; the entry's type is a filter under row-level security (known-traps.md).
	onLevel := regexp.MustCompile(`(?m)(Index Scan using|Index Only Scan using|Bitmap Index Scan on) wi_by_level_path_idx.*\n\s+Index Cond: .*END = '[a-z]+'::text\) AND \(path ~>=~ [hk]\.p\) AND \(path ~<~ [hk]\.e\)`)
	if !onLevel.MatchString(plan) {
		t.Errorf("no subtree is asked for its entries on the level by the level's index:\n%s", plan)
	}
}

// Grouped by the parent across places, the heads are read by their keys from the parents the
// scope's entries name, not by a scan of the collection in its manual order.
func TestAGroupingByTheParentReadsItsHeadsByKey(t *testing.T) {
	ctx := context.Background()
	tenant, collection, _ := seedViewsLadder(ctx, t)
	group, err := view.ParseGroupBy(map[string]any{"field": "parent", "limit_per_group": 20}, "/group_by")
	if err != nil {
		t.Fatalf("the grammar refused the grouping: %v", err)
	}
	group.Readable = []shared.ID{collection}
	statement, err := query.PagedGroups(viewsSearch(t, collection, nil, view.Spec{GroupBy: group}), shared.ID(""), 21)
	if err != nil {
		t.Fatalf("compiling: %v", err)
	}
	plan := explainAsApp(ctx, t, appPool(ctx, t), tenant, statement)
	heads := regexp.MustCompile(`(?m)Index (Only )?Scan using work_item_pkey on work_item h\b`)
	if !heads.MatchString(plan) {
		t.Errorf("the heads are not read by their keys:\n%s", plan)
	}
}

// pathFilter is the path's identifiers compared behind the tenant policy, row by row.
var pathFilter = regexp.MustCompile(`Filter: .*work_item_path_ids`)

// viewsSearch is a query over the whole collection, its levels and its own collection answered.
func viewsSearch(t *testing.T, collection shared.ID, filter any, spec view.Spec) repository.ItemSearch {
	t.Helper()
	node, err := view.ParseFilter(filter, "/filter")
	if err != nil {
		t.Fatalf("the grammar refused the filter: %v", err)
	}
	if spec.Sort, err = view.ParseSort(nil, "/sort"); err != nil {
		t.Fatalf("the default sort: %v", err)
	}
	spec.Filter = node
	spec = spec.AnswerLevels([]view.LevelRef{viewsEpic}, nil).AnswerCollections([]shared.ID{collection})
	return repository.ItemSearch{
		Anchor: repository.Anchor{Kind: repository.AnchorCollection, CollectionID: collection, IncludeDescendants: true},
		Spec:   spec,
	}
}

// explainAsApp answers the plan of statement with its arguments, as the application's role in
// tenant with sequential scans off.
func explainAsApp(ctx context.Context, t *testing.T, pool *pgxpool.Pool, tenant shared.ID, statement query.Statement) string {
	t.Helper()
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
	rows, err := tx.Query(ctx, "EXPLAIN "+statement.SQL, statement.Args...)
	if err != nil {
		t.Fatalf("planning: %v", err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		plan.WriteString(line + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("planning: %v", err)
	}
	return plan.String()
}

// seedViewsLadder writes a workspace whose collection holds 200 epics, four stories under each and
// ten sub-tasks under each story, and three more collections, analyses work_item and answers the
// workspace, the collection and its first epic.
func seedViewsLadder(ctx context.Context, t *testing.T) (shared.ID, shared.ID, shared.ID) {
	t.Helper()
	pool := adminPool(ctx, t)
	tenant, hub, collection, author := freshID(t), freshID(t), freshID(t), freshID(t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Views ladder')`,
			[]any{tenant.String(), slugOf(tenant)}},
		{`INSERT INTO container (id, tenant_id, type, name, order_key, created_by) VALUES ($2, $1, 'HUB', 'Hub', 'a0', $3)`,
			[]any{tenant.String(), hub.String(), author.String()}},
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
		  VALUES ($3, $1, 'COLLECTION', $2, 'Ladder', 'a0', $4)`,
			[]any{tenant.String(), hub.String(), collection.String(), author.String()}},
		{`INSERT INTO level (id, tenant_id, key, shape, name, icon, rank_key, created_at, updated_at)
		  SELECT gen_random_uuid(), $1, key, 'TASK', key, 'list', 'b' || n, now(), now()
		  FROM unnest(ARRAY['epic', 'story', 'feature', 'bug']) WITH ORDINALITY AS l(key, n)`,
			[]any{tenant.String()}},
		{`INSERT INTO work_item (id, tenant_id, collection_id, type, path, depth, title, notes, order_key,
		                         content_language, created_by, level)
		  SELECT e.id, $1, $2, 'TASK', '/' || e.id || '/', 1, 'Epic ' || e.g, '', 'a' || lpad(e.g::text, 4, '0'),
		         'en', $3, 'epic'
		  FROM (SELECT gen_random_uuid() AS id, g FROM generate_series(0, 199) g) e`,
			[]any{tenant.String(), collection.String(), author.String()}},
		// The identifiers are drawn per row in a CTE: an uncorrelated LATERAL is read once, and its
		// identifiers would repeat under every parent.
		{`WITH s AS (SELECT gen_random_uuid() AS id, p.id AS parent, p.path, g FROM work_item p, generate_series(0, 3) g
		           WHERE p.collection_id = $2 AND p.depth = 1)
		  INSERT INTO work_item (id, tenant_id, collection_id, type, parent_id, path, depth, title, notes, order_key,
		                         content_language, created_by, level)
		  SELECT s.id, $1, $2, 'TASK', s.parent, s.path || s.id || '/', 2, 'Story ' || s.g, '', 'b' || s.g, 'en', $3, 'story'
		  FROM s`,
			[]any{tenant.String(), collection.String(), author.String()}},
		{`WITH s AS (SELECT gen_random_uuid() AS id, p.id AS parent, p.path, g FROM work_item p, generate_series(0, 9) g
		           WHERE p.collection_id = $2 AND p.depth = 2)
		  INSERT INTO work_item (id, tenant_id, collection_id, type, parent_id, path, depth, title, notes, order_key,
		                         content_language, created_by)
		  SELECT s.id, $1, $2, 'WORK_PACKAGE', s.parent, s.path || s.id || '/', 3, 'Sub-task ' || s.g, '', 'c' || s.g, 'en', $3
		  FROM s`,
			[]any{tenant.String(), collection.String(), author.String()}},
	} {
		if _, err := pool.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the ladder: %v", err)
		}
	}
	seedOtherCollections(ctx, t, tenant, 3)
	var epic string
	if err := pool.QueryRow(ctx, `SELECT id FROM work_item WHERE collection_id = $1 AND depth = 1 ORDER BY order_key LIMIT 1`,
		collection.String()).Scan(&epic); err != nil {
		t.Fatalf("reading the first epic: %v", err)
	}
	return tenant, collection, shared.MustParseID(epic)
}
