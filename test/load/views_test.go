// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build load

package load

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// viewsBackfill is the migration that rewrites the old List and Tasks views (data.md §6.3): the run
// stops before it, gives every container and workspace the old List value, and times it over them.
const viewsBackfill = 459

// ViewsFinding is stage S2's run (data.md §9): 0459's duration over every container, and each view
// path held through the real binary - its statements run as the application's role under row-level
// security - with the plans of its statements where HUBTASK_LOAD_EXPLAIN is set.
type ViewsFinding struct {
	Test     string    `json:"test"`
	RanAt    time.Time `json:"ran_at"`
	Hardware string    `json:"hardware"`
	VCPUs    int       `json:"vcpus"`
	Dataset  struct {
		Tenants int `json:"tenants"`
		Items   int `json:"items"`
	} `json:"dataset"`
	// Shape counts what the views' seed wrote into the largest workspace's collection.
	Shape      map[string]int     `json:"shape"`
	Migrations []LevelsMigration  `json:"migrations"`
	Paths      []ViewsPath        `json:"paths"`
	Budgets    map[string]float64 `json:"budgets_ms"`
	// Failed names each path whose probe was refused, and what it answered; it was not held.
	Failed map[string]string `json:"failed"`
}

// ViewsPath is one path's figures, the machine's load average around it and, under
// HUBTASK_LOAD_EXPLAIN, the statements one call of it ran.
type ViewsPath struct {
	CapacityPath
	Groups     int              `json:"groups"`
	Rows       int              `json:"rows"`
	LoadBefore string           `json:"load_before"`
	LoadAfter  string           `json:"load_after"`
	Statements []ViewsStatement `json:"statements,omitempty"`
}

// ViewsStatement is one statement of a path's calls as auto_explain logged it: the slowest of its
// runs, its text cut short and its plan. No parameter is logged (rule 10).
type ViewsStatement struct {
	Query     string  `json:"query"`
	Runs      int     `json:"runs"`
	SlowestMS float64 `json:"slowest_ms"`
	Plan      string  `json:"plan"`
	// whole is the text uncut, which tells apart statements with the same opening.
	whole string
}

// viewsPaths are data.md §9's view paths over the largest workspace's collection. progress_page and
// rollup_page are budgeted as what they add, so each stands beside the same page without it.
func viewsPaths(collection string) []capacityPath {
	query := func(name, body string) capacityPath {
		return capacityPath{name: name, method: http.MethodPost,
			path: func(tenant) string { return "/api/v1/items:query" },
			body: func(tenant) string { return `{"scope":{"container_id":"` + collection + `"},` + body + `}` }}
	}
	stories := `"filter":{"field":"level","op":"EQ","value":"story"},"sort":[{"field":"order_key","dir":"ASC"}],"page":{"size":50}`
	epics := `"filter":{"field":"level","op":"EQ","value":"epic"},"sort":[{"field":"order_key","dir":"ASC"}],"page":{"size":50}`
	return []capacityPath{
		query("list_level", stories),
		query("progress_page", stories+`,"expand":["progress","part_of"]`),
		query("list_epics", epics),
		query("rollup_page", epics+`,"rollup":[{"function":"SUM","field":"custom_fields.points"},{"function":"MAX","field":"due_at"}]`),
		query("group_by_parent", `"filter":{"field":"level","op":"EQ","value":"story"},"group_by":{"field":"parent","limit_per_group":20}`),
		query("group_by_ancestor", `"filter":{"field":"level","op":"EQ","value":"subtask"},"group_by":{"field":"ancestor.epic","limit_per_group":20}`),
		query("group_by_labels", `"group_by":{"field":"labels","limit_per_group":20}`),
		query("group_by_due", `"group_by":{"field":"due_bucket","limit_per_group":50}`),
	}
}

// TestViewsAtScale is stage S2's measurement of the levels' views (UC-WRK-47): it skips unless
// HUBTASK_LOAD_CAPACITY is set, like the capacity run beside it.
func TestViewsAtScale(t *testing.T) {
	if os.Getenv(envCapacity) == "" {
		t.Skip(envCapacity + " is not set; run `make capacity`")
	}
	tenants, items := datasetSize(t)
	budget := 20*time.Minute + time.Duration(items/1_000_000)*15*time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()

	finding := ViewsFinding{Test: "views", RanAt: time.Now().UTC(), Hardware: hardware(), VCPUs: runtime.NumCPU(),
		Shape: map[string]int{}, Failed: map[string]string{}, Budgets: map[string]float64{
			"list_level": 15, "progress_page": 15, "rollup_page": 40, "group_by_parent": 120,
			"group_by_ancestor": 150, "group_by_labels": 120, "group_by_due": 120,
		}}
	finding.Dataset.Tenants, finding.Dataset.Items = tenants, items

	container, appDSN, err := startDatabaseAt(ctx, strconv.Itoa(levelsFrom))
	if err != nil {
		t.Fatalf("starting the database at %d: %v", levelsFrom, err)
	}
	teardown = append(teardown, func() { _ = testcontainers.TerminateContainer(container) })
	if err := seed(ctx, container, tenants, items); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	if _, err := timeMigrations(ctx, container, levelsFrom, viewsBackfill-1); err != nil {
		t.Fatalf("migrating: %v", err)
	}
	if err := seedOldViews(ctx, container); err != nil {
		t.Fatalf("writing the old views: %v", err)
	}
	for _, count := range []struct{ name, sql string }{
		{"containers", "SELECT count(*) FROM container"},
		{"containers_with_old_views", `SELECT count(*) FROM container WHERE policies #> '{structure,settings,views}' IS NOT NULL`},
	} {
		value, err := psqlValue(ctx, container, count.sql)
		if err != nil {
			t.Fatalf("counting %s: %v", count.name, err)
		}
		finding.Shape[count.name], _ = strconv.Atoi(value)
	}
	finding.Migrations, err = timeMigrations(ctx, container, viewsBackfill-1, 0)
	if err != nil {
		t.Fatalf("migrating: %v", err)
	}
	for _, m := range finding.Migrations {
		t.Logf("migration %04d: %.1f s over %d containers", m.Version, m.Seconds, finding.Shape["containers"])
	}
	left, err := psqlValue(ctx, container, `SELECT count(*) FROM container WHERE policies #> '{structure,settings,views,offered}' = '["LIST_COLLAPSED"]'`)
	if err != nil || left != "0" {
		t.Fatalf("0459 left %s containers on the old view: %v", left, err)
	}

	large := levelsPlace{tenant: derived(ctx, "tenant", 0), hub: derived(ctx, "hub", 0),
		collection: derived(ctx, "collection", 0, 0), other: derived(ctx, "collection", 0, 1)}
	if err := seedLadder(ctx, container, large); err != nil {
		t.Fatalf("seeding the ladder: %v", err)
	}
	if err := seedViews(ctx, container, large); err != nil {
		t.Fatalf("seeding the views' shape: %v", err)
	}
	for _, count := range []struct{ name, sql string }{
		{"collection_entries", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "'"},
		{"epics", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "' AND level = 'epic'"},
		{"stories", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "' AND level = 'story'"},
		{"subtasks", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "' AND level = 'subtask'"},
		{"deepest", "SELECT max(depth) FROM work_item WHERE collection_id = '" + large.collection + "'"},
		{"stories_without_epic", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "' AND level = 'story' AND parent_id IS NULL"},
		{"epics_with_a_part_of", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "' AND part_of_id IS NOT NULL"},
		{"labelled_entries", "SELECT count(DISTINCT item_id) FROM item_label il JOIN work_item wi ON wi.id = il.item_id WHERE wi.collection_id = '" + large.collection + "'"},
		{"labels", "SELECT count(*) FROM label WHERE collection_id = '" + large.collection + "'"},
		{"point_values", "SELECT count(*) FROM entry_field_value efv JOIN work_item wi ON wi.id = efv.entry_id WHERE wi.collection_id = '" + large.collection + "'"},
		{"due_entries", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "' AND due_at IS NOT NULL"},
	} {
		value, err := psqlValue(ctx, container, oneLine(count.sql))
		if err != nil {
			t.Fatalf("counting %s: %v", count.name, err)
		}
		finding.Shape[count.name], _ = strconv.Atoi(value)
		t.Logf("%s: %s", count.name, value)
	}

	if err := psql(ctx, container, "ALTER ROLE hubtask_app WITH LOGIN PASSWORD '"+appPassword+"'"); err != nil {
		t.Fatalf("granting login: %v", err)
	}
	minted, err := mintTokens(ctx, container, 1)
	if err != nil {
		t.Fatalf("minting: %v", err)
	}
	as := minted[0]
	as.collection, as.hub = large.collection, large.hub
	url, _, _, serverLog, err := startServer(ctx, appDSN)
	if err != nil {
		t.Fatalf("starting the server: %v", err)
	}
	served := &stack{baseURL: url}
	paths := viewsPaths(large.collection)
	if only := os.Getenv(envViewsPaths); only != "" {
		paths = slices.DeleteFunc(paths, func(p capacityPath) bool { return !slices.Contains(strings.Split(only, ","), p.name) })
	}
	for _, path := range paths {
		groups, rows, err := probe(ctx, url, as, path)
		if err != nil {
			failedProbe(ctx, t, container, serverLog, path.name, err)
			finding.Failed[path.name] = err.Error()
			continue
		}
		measured := ViewsPath{Groups: groups, Rows: rows, LoadBefore: loadAverage()}
		measured.CapacityPath = measurePath(t, served, as, path)
		measured.LoadAfter = loadAverage()
		if measured.ServerErrors > 0 || measured.Latency.Count == 0 {
			t.Errorf("%s: %d server errors over %d answers", path.name, measured.ServerErrors, measured.Latency.Count)
		}
		t.Logf("%s: %d groups, %d rows; %.0f req/s, P50 %d, P95 %d, P99 %d ms; load %s, then %s",
			path.name, groups, rows, measured.PerSecond, measured.Latency.P50, measured.Latency.P95,
			measured.Latency.P99, measured.LoadBefore, measured.LoadAfter)
		finding.Paths = append(finding.Paths, measured)
	}
	explain := os.Getenv(envExplain) != ""
	plans := map[string][]ViewsStatement{}
	if explain {
		plans, err = pathStatements(ctx, container, appDSN, as, paths)
		if err != nil {
			t.Errorf("reading the plans: %v", err)
		}
	}
	// The readable collections' read lists up to MaxSummaryCollections collections: the hub grows to
	// that many and the two groupings that read it are held again.
	if err := seedWideHub(ctx, container, large); err != nil {
		t.Fatalf("widening the hub: %v", err)
	}
	value, err := psqlValue(ctx, container, "SELECT count(*) FROM container WHERE tenant_id = '"+large.tenant+"' AND type = 'COLLECTION'")
	if err != nil {
		t.Fatalf("counting the collections: %v", err)
	}
	finding.Shape["wide_collections"], _ = strconv.Atoi(value)
	var widePaths []capacityPath
	for _, path := range paths {
		if path.name != "group_by_parent" && path.name != "group_by_ancestor" {
			continue
		}
		path.name += "_wide"
		groups, rows, err := probe(ctx, url, as, path)
		if err != nil {
			failedProbe(ctx, t, container, serverLog, path.name, err)
			finding.Failed[path.name] = err.Error()
			continue
		}
		measured := ViewsPath{Groups: groups, Rows: rows, LoadBefore: loadAverage()}
		measured.CapacityPath = measurePath(t, served, as, path)
		measured.LoadAfter = loadAverage()
		t.Logf("%s over %s collections: P50 %d, P95 %d, P99 %d ms; load %s, then %s", path.name, value,
			measured.Latency.P50, measured.Latency.P95, measured.Latency.P99, measured.LoadBefore, measured.LoadAfter)
		finding.Paths = append(finding.Paths, measured)
		widePaths = append(widePaths, path)
	}
	if explain {
		wide, err := pathStatements(ctx, container, appDSN, as, widePaths)
		if err != nil {
			t.Errorf("reading the plans: %v", err)
		}
		for _, path := range widePaths {
			plans[path.name] = wide[path.name]
		}
		for n := range finding.Paths {
			finding.Paths[n].Statements = plans[finding.Paths[n].Name]
			for _, statement := range finding.Paths[n].Statements {
				t.Logf("%s ×%d, slowest %.1f ms: %s\n%s", finding.Paths[n].Name, statement.Runs,
					statement.SlowestMS, statement.Query, statement.Plan)
			}
		}
	}
	// The roll-up's worst grouped answer (T-3): the tree reshaped so that 200 parents hold 200
	// rows each, every row a figure under four custom keys, all four in one statement over every row.
	var rollupPaths []capacityPath
	for _, path := range groupedRollupPaths(large.collection) {
		if only := os.Getenv(envViewsPaths); only == "" || slices.Contains(strings.Split(only, ","), path.name) {
			rollupPaths = append(rollupPaths, path)
		}
	}
	if len(rollupPaths) > 0 {
		if err := seedGroupedRollup(ctx, container, large); err != nil {
			t.Fatalf("reshaping for the grouped roll-up: %v", err)
		}
		for _, count := range []struct{ name, sql string }{
			{"rollup_parents", "SELECT count(DISTINCT parent_id) FROM work_item WHERE collection_id = '" + large.collection + "' AND level = 'story'"},
			{"rollup_stories", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "' AND level = 'story'"},
			{"rollup_values", "SELECT count(*) FROM entry_field_value efv JOIN work_item wi ON wi.id = efv.entry_id WHERE wi.collection_id = '" + large.collection + "'"},
		} {
			value, err := psqlValue(ctx, container, oneLine(count.sql))
			if err != nil {
				t.Fatalf("counting %s: %v", count.name, err)
			}
			finding.Shape[count.name], _ = strconv.Atoi(value)
			t.Logf("%s: %s", count.name, value)
		}
		finding.Budgets["group_by_parent_200_rollup"] = 40
		finding.Budgets["group_by_parent_50_rollup"] = 40
		first := len(finding.Paths)
		for _, path := range rollupPaths {
			groups, rows, err := probe(ctx, url, as, path)
			if err != nil {
				failedProbe(ctx, t, container, serverLog, path.name, err)
				finding.Failed[path.name] = err.Error()
				continue
			}
			measured := ViewsPath{Groups: groups, Rows: rows, LoadBefore: loadAverage()}
			measured.CapacityPath = measurePath(t, served, as, path)
			measured.LoadAfter = loadAverage()
			if measured.ServerErrors > 0 || measured.Latency.Count == 0 {
				t.Errorf("%s: %d server errors over %d answers", path.name, measured.ServerErrors, measured.Latency.Count)
			}
			t.Logf("%s: %d groups, %d rows; %.0f req/s, P50 %d, P95 %d, P99 %d ms; load %s, then %s",
				path.name, groups, rows, measured.PerSecond, measured.Latency.P50, measured.Latency.P95,
				measured.Latency.P99, measured.LoadBefore, measured.LoadAfter)
			finding.Paths = append(finding.Paths, measured)
		}
		if explain {
			grouped, err := pathStatements(ctx, container, appDSN, as, rollupPaths)
			if err != nil {
				t.Errorf("reading the plans: %v", err)
			}
			for n := first; n < len(finding.Paths); n++ {
				finding.Paths[n].Statements = grouped[finding.Paths[n].Name]
				for _, statement := range finding.Paths[n].Statements {
					t.Logf("%s ×%d, slowest %.1f ms: %s\n%s", finding.Paths[n].Name, statement.Runs,
						statement.SlowestMS, statement.Query, statement.Plan)
				}
			}
		}
	}
	writeEvidence(t, fmt.Sprintf("views-%d.json", items), finding)
}

// groupedRollupPaths are the grouped answer at its bounds, MaxGroups parents of MaxGroupSize rows,
// without and with MaxRollups figures over custom keys, so the second's excess is the roll-up's;
// and the same with 50 rows a group, a smaller first page a client may ask.
func groupedRollupPaths(collection string) []capacityPath {
	grouped := func(rows int) string {
		return `{"scope":{"container_id":"` + collection + `"},"filter":{"field":"level","op":"EQ","value":"story"},` +
			`"group_by":{"field":"parent","limit_per_group":` + strconv.Itoa(rows) + `}`
	}
	figures := `,"rollup":[{"function":"SUM","field":"custom_fields.points"},{"function":"SUM","field":"custom_fields.estimate"},` +
		`{"function":"MAX","field":"custom_fields.cost"},{"function":"MIN","field":"custom_fields.risk"}]`
	path := func(name, body string) capacityPath {
		return capacityPath{name: name, method: http.MethodPost,
			path: func(tenant) string { return "/api/v1/items:query" },
			body: func(tenant) string { return body }}
	}
	return []capacityPath{
		path("group_by_parent_200", grouped(200)+`}`),
		path("group_by_parent_200_rollup", grouped(200)+figures+`}`),
		path("group_by_parent_50", grouped(50)+`}`),
		path("group_by_parent_50_rollup", grouped(50)+figures+`}`),
	}
}

// seedGroupedRollup reshapes the largest workspace's collection, in the order of its numbers: the
// first 200 entries epics at the root, the next 40 000 stories spread evenly under them, the rest
// sub-tasks, one under each story from the first on, none in a column; every story and sub-task
// holds a value of four number fields (points, estimate, cost, risk).
func seedGroupedRollup(ctx context.Context, container *tcpostgres.PostgresContainer, at levelsPlace) error {
	statements := []string{
		`WITH RECURSIVE ranked AS (
			  SELECT id, row_number() OVER (ORDER BY number, id) AS r FROM work_item WHERE collection_id = '` + at.collection + `'),
			shaped AS (
			  SELECT id, r, CASE WHEN r <= 200 THEN 'epic' WHEN r <= 40200 THEN 'story' ELSE 'subtask' END AS level,
			         CASE WHEN r <= 200 THEN NULL WHEN r <= 40200 THEN (r - 201) % 200 + 1
			              ELSE 201 + (r - 40201) % 40000 END AS parent_r
			  FROM ranked),
			mapped AS (SELECT s.id, s.level, p.id AS parent_id FROM shaped s LEFT JOIN shaped p ON p.r = s.parent_r),
			tree (id, parent_id, level, path, depth) AS (
			  SELECT id, NULL::uuid, level, '/' || id || '/', 0 FROM mapped WHERE parent_id IS NULL
			  UNION ALL
			  SELECT m.id, m.parent_id, m.level, t.path || m.id || '/', t.depth + 1 FROM tree t JOIN mapped m ON m.parent_id = t.id)
			UPDATE work_item wi SET parent_id = t.parent_id, path = t.path, depth = t.depth, level = t.level, part_of_id = NULL, bucket_id = NULL,
			  type = CASE WHEN t.level = 'subtask' THEN 'WORK_PACKAGE'::item_type ELSE 'TASK'::item_type END
			FROM tree t WHERE wi.id = t.id`,
		`INSERT INTO custom_field_definition (id, tenant_id, collection_id, key, kind, applies_to)
			SELECT gen_random_uuid(), '` + at.tenant + `', '` + at.collection + `', key, 'NUMBER', '{TASK,WORK_PACKAGE}'
			FROM unnest(ARRAY['estimate', 'cost', 'risk']) key`,
		// The projection's trigger finds a value's definition through custom_field_refs.
		`WITH d AS (
			  SELECT key, id FROM custom_field_definition
			  WHERE collection_id = '` + at.collection + `' AND key IN ('points', 'estimate', 'cost', 'risk'))
			UPDATE work_item wi SET
			  custom_fields = coalesce(wi.custom_fields, '{}'::jsonb) || (SELECT jsonb_object_agg(d.key, wi.number % 13 + length(d.key)) FROM d),
			  custom_field_refs = coalesce(wi.custom_field_refs, '{}'::jsonb) || (SELECT jsonb_object_agg(d.key, d.id) FROM d)
			WHERE wi.collection_id = '` + at.collection + `' AND wi.level <> 'epic'`,
		"VACUUM (ANALYZE, PARALLEL 0) work_item, custom_field_definition, entry_field_value",
	}
	for _, statement := range statements {
		if err := psql(ctx, container, oneLine(statement)); err != nil {
			return err
		}
	}
	return nil
}

// seedOldViews gives every container and workspace the views List offered before 0459, so the
// migration's walk rewrites each one instead of reading past them.
func seedOldViews(ctx context.Context, container *tcpostgres.PostgresContainer) error {
	old := `'{"offered": ["LIST_COLLAPSED"], "default": "LIST_COLLAPSED"}'::jsonb`
	for _, statement := range []string{
		`UPDATE container SET policies = jsonb_set(jsonb_set(jsonb_set(coalesce(policies, '{}'::jsonb),
			'{structure}', coalesce(policies -> 'structure', '{}'::jsonb)),
			'{structure,settings}', coalesce(policies #> '{structure,settings}', '{}'::jsonb)),
			'{structure,settings,views}', ` + old + `)`,
		`UPDATE tenant SET settings = jsonb_set(jsonb_set(jsonb_set(coalesce(settings, '{}'::jsonb),
			'{structure}', coalesce(settings -> 'structure', '{}'::jsonb)),
			'{structure,settings}', coalesce(settings #> '{structure,settings}', '{}'::jsonb)),
			'{structure,settings,views}', ` + old + `)`,
		"VACUUM (ANALYZE, PARALLEL 0) container, tenant",
	} {
		if err := psql(ctx, container, oneLine(statement)); err != nil {
			return err
		}
	}
	return nil
}

// seedViews gives the largest workspace's collection the shape data.md §9 asks of the views' seed,
// over the seed's own rows: in the order of their numbers, one in a hundred an epic at the root,
// one in five a story under the epic of its hundred (the first hundred's at the root, without an
// epic), the rest sub-tasks to depth 4 below their story (`subtask` nests twice); a story in two of
// three in a column; a third of the epics a part of an initiative; twenty labels on 30 % of the
// entries, a tenth of them with two; a number field `points` on every sub-task. The nesting phase
// level of data.md §9 is not seeded.
func seedViews(ctx context.Context, container *tcpostgres.PostgresContainer, at levelsPlace) error {
	buckets := make([]string, 4)
	for n := range buckets {
		buckets[n] = derivedBucket(at.collection, n)
	}
	statements := []string{
		`UPDATE level SET nests = 2 WHERE tenant_id = '` + at.tenant + `' AND key = 'subtask'`,
		`UPDATE work_item SET part_of_id = NULL, bucket_id = NULL WHERE collection_id = '` + at.collection + `'`,
		`WITH RECURSIVE ranked AS (
			  SELECT id, row_number() OVER (ORDER BY number, id) AS r FROM work_item WHERE collection_id = '` + at.collection + `'),
			shaped AS (
			  SELECT id, r, CASE WHEN r % 100 = 0 THEN 'epic' WHEN r % 5 = 1 THEN 'story' ELSE 'subtask' END AS level,
			         CASE WHEN r % 100 = 0 THEN NULL WHEN r % 5 = 1 THEN nullif((r / 100) * 100, 0)
			              WHEN r % 5 = 0 THEN r - 4 ELSE r - 1 END AS parent_r
			  FROM ranked),
			mapped AS (SELECT s.id, s.level, p.id AS parent_id FROM shaped s LEFT JOIN shaped p ON p.r = s.parent_r),
			tree (id, parent_id, level, path, depth) AS (
			  SELECT id, NULL::uuid, level, '/' || id || '/', 0 FROM mapped WHERE parent_id IS NULL
			  UNION ALL
			  SELECT m.id, m.parent_id, m.level, t.path || m.id || '/', t.depth + 1 FROM tree t JOIN mapped m ON m.parent_id = t.id)
			UPDATE work_item wi SET parent_id = t.parent_id, path = t.path, depth = t.depth, level = t.level,
			  type = CASE WHEN t.level = 'subtask' THEN 'WORK_PACKAGE'::item_type ELSE 'TASK'::item_type END
			FROM tree t WHERE wi.id = t.id`,
		`UPDATE work_item SET bucket_id = (ARRAY['` + strings.Join(buckets, "','") + `']::uuid[])[number % 4 + 1]
			WHERE collection_id = '` + at.collection + `' AND level = 'story' AND number % 3 <> 0`,
		`WITH initiatives AS (
			  SELECT id, row_number() OVER (ORDER BY id) AS n, count(*) OVER () AS total FROM work_item
			  WHERE collection_id = '` + at.other + `' AND level = 'initiative'),
			epics AS (
			  SELECT id, row_number() OVER (ORDER BY id) AS n FROM work_item
			  WHERE collection_id = '` + at.collection + `' AND level = 'epic')
			UPDATE work_item wi SET part_of_id = i.id FROM epics e JOIN initiatives i ON i.n = e.n % i.total + 1
			WHERE wi.id = e.id AND e.n % 3 = 0`,
		`INSERT INTO label (id, tenant_id, collection_id, name, color_token)
			SELECT gen_random_uuid(), '` + at.tenant + `', '` + at.collection + `', 'Label ' || n, 'blue'
			FROM generate_series(0, 19) n`,
		`WITH ranked AS (
			  SELECT id, row_number() OVER (ORDER BY number, id) AS r FROM work_item WHERE collection_id = '` + at.collection + `'),
			labels AS (
			  SELECT id, row_number() OVER (ORDER BY name) - 1 AS n FROM label WHERE collection_id = '` + at.collection + `')
			INSERT INTO item_label (tenant_id, item_id, label_id)
			SELECT '` + at.tenant + `', r.id, l.id FROM ranked r JOIN labels l
			  ON (r.r % 10 < 3 AND l.n = (r.r / 10) % 20) OR (r.r % 10 = 0 AND l.n = (r.r / 10 + 7) % 20)`,
		`INSERT INTO custom_field_definition (id, tenant_id, collection_id, key, kind, applies_to)
			VALUES (gen_random_uuid(), '` + at.tenant + `', '` + at.collection + `', 'points', 'NUMBER', '{TASK,WORK_PACKAGE}')`,
		// The projection's trigger finds a value's definition through custom_field_refs.
		`UPDATE work_item wi SET custom_fields = coalesce(wi.custom_fields, '{}'::jsonb) || jsonb_build_object('points', wi.number % 13),
			  custom_field_refs = coalesce(wi.custom_field_refs, '{}'::jsonb) || jsonb_build_object('points', d.id)
			FROM custom_field_definition d
			WHERE d.collection_id = '` + at.collection + `' AND d.key = 'points'
			  AND wi.collection_id = '` + at.collection + `' AND wi.level = 'subtask'`,
		"VACUUM (ANALYZE, PARALLEL 0) work_item, level, label, item_label, custom_field_definition, entry_field_value",
	}
	for _, statement := range statements {
		if err := psql(ctx, container, oneLine(statement)); err != nil {
			return err
		}
	}
	return nil
}

// probe calls a path once and answers its groups and rows; anything but 200 fails the run, since a
// refused request answers fast and would pass for a measurement.
func probe(ctx context.Context, baseURL string, as tenant, path capacityPath) (int, int, error) {
	body := ""
	if path.body != nil {
		body = path.body(as)
	}
	status, raw, err := viewsCall(ctx, baseURL, as, path.method, path.path(as), body)
	if err != nil {
		return 0, 0, err
	}
	if status != http.StatusOK {
		return 0, 0, fmt.Errorf("answered %d: %s", status, raw)
	}
	var answer struct {
		Data   []json.RawMessage `json:"data"`
		Groups []struct {
			Data []json.RawMessage `json:"data"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(raw, &answer); err != nil {
		return 0, 0, err
	}
	rows := len(answer.Data)
	for _, group := range answer.Groups {
		rows += len(group.Data)
	}
	return len(answer.Groups), rows, nil
}

func viewsCall(ctx context.Context, baseURL string, as tenant, method, path, body string) (int, []byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, baseURL+path, strings.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	request.Header.Set("Authorization", "Bearer "+as.token)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = response.Body.Close() }()
	raw, err := io.ReadAll(response.Body)
	return response.StatusCode, raw, err
}

// envViewsPaths holds only the named paths (comma-separated), for a rerun of one path.
const envViewsPaths = "HUBTASK_LOAD_VIEWS_PATHS"

// The calls whose statements are logged per path: enough to see a plan settle after the first.
const viewsPlanCalls = 5

var (
	viewsPlanHead = regexp.MustCompile(`\bLOG:\s+duration: ([0-9.]+) ms\s+plan:`)
	viewsMarker   = regexp.MustCompile(`Query Text: .*'views-plan:(\w+)'`)
	viewsLiteral  = regexp.MustCompile(`'[^']*'`)
)

// pathStatements logs every statement's plan for viewsPlanCalls calls of each path, after the
// measuring, and answers them per path. The container's command line sets auto_explain's threshold,
// which outranks ALTER SYSTEM, so the application's role takes 0 ms for its sessions and a server of
// its own opens them.
func pathStatements(ctx context.Context, container *tcpostgres.PostgresContainer, appDSN string, as tenant,
	paths []capacityPath) (map[string][]ViewsStatement, error) {
	if err := psql(ctx, container, "ALTER ROLE hubtask_app SET auto_explain.log_min_duration = 0"); err != nil {
		return nil, err
	}
	defer func() { _ = psql(ctx, container, "ALTER ROLE hubtask_app RESET auto_explain.log_min_duration") }()
	baseURL, _, pid, _, err := startServer(ctx, appDSN)
	if err != nil {
		return nil, err
	}
	defer func() {
		if process, err := os.FindProcess(pid); err == nil {
			_ = process.Kill()
		}
	}()
	marker := func(name string) error {
		return psql(ctx, container, "SET auto_explain.log_min_duration = 0; SELECT 'views-plan:"+name+"'")
	}
	for _, path := range paths {
		if err := marker(path.name); err != nil {
			return nil, err
		}
		for range viewsPlanCalls {
			body := ""
			if path.body != nil {
				body = path.body(as)
			}
			if _, _, err := viewsCall(ctx, baseURL, as, path.method, path.path(as), body); err != nil {
				return nil, err
			}
		}
	}
	if err := marker("end"); err != nil {
		return nil, err
	}
	logs, err := container.Logs(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = logs.Close() }()
	raw, err := io.ReadAll(logs)
	if err != nil {
		return nil, err
	}
	return splitStatements(strings.NewReader(string(raw)))
}

// splitStatements reads auto_explain's plans between the markers and keeps, per path and per
// statement text, the slowest run.
func splitStatements(r io.Reader) (map[string][]ViewsStatement, error) {
	found := map[string][]ViewsStatement{}
	var (
		path     string
		duration float64
		plan     []string
		open     bool
	)
	closePlan := func() {
		if !open {
			return
		}
		open = false
		if len(plan) == 0 {
			return
		}
		query := strings.TrimPrefix(strings.TrimSpace(plan[0]), "Query Text: ")
		if marker := viewsMarker.FindStringSubmatch(plan[0]); marker != nil {
			path = marker[1]
			return
		}
		if path == "" || path == "end" {
			return
		}
		// A literal could be content (rule 10): the text keeps its shape, never a quoted value.
		query = viewsLiteral.ReplaceAllString(query, "'…'")
		whole := query
		if len(query) > 240 {
			query = query[:240]
		}
		for n, kept := range found[path] {
			if kept.whole == whole {
				found[path][n].Runs++
				if duration > kept.SlowestMS {
					found[path][n].SlowestMS, found[path][n].Plan = duration, strings.Join(plan[1:], "\n")
				}
				return
			}
		}
		found[path] = append(found[path], ViewsStatement{Query: query, whole: whole, Runs: 1, SlowestMS: duration,
			Plan: strings.Join(plan[1:], "\n")})
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		// Docker's log stream puts an eight-byte frame header before each write.
		if len(line) >= 8 && (line[0] == 1 || line[0] == 2) && line[1] == 0 && line[2] == 0 && line[3] == 0 {
			line = line[8:]
		}
		if head := viewsPlanHead.FindStringSubmatch(line); head != nil {
			closePlan()
			duration, _ = strconv.ParseFloat(head[1], 64)
			plan, open = nil, true
			continue
		}
		if open && (strings.HasPrefix(line, "\t") || strings.HasPrefix(line, " ")) {
			plan = append(plan, line)
			continue
		}
		closePlan()
	}
	closePlan()
	return found, scanner.Err()
}

// loadAverage is the machine's load average over one, five and fifteen minutes, so a run measured
// on a loaded machine is told from one that was not.
func loadAverage() string {
	if raw, err := os.ReadFile("/proc/loadavg"); err == nil {
		return strings.Join(strings.Fields(string(raw))[:3], " ")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "sysctl", "-n", "vm.loadavg").Output()
	if err != nil {
		return "unknown"
	}
	return strings.Trim(strings.TrimSpace(string(out)), "{} ")
}

// seedWideHub gives the largest workspace's hub empty collections up to MaxSummaryCollections, the
// most the readable collections' read lists.
func seedWideHub(ctx context.Context, container *tcpostgres.PostgresContainer, at levelsPlace) error {
	return psql(ctx, container, oneLine(`INSERT INTO container
		SELECT (jsonb_populate_record(NULL::container, to_jsonb(c) || jsonb_build_object(
		  'id', gen_random_uuid(), 'name', 'Wide ' || n, 'order_key', 'w' || lpad(n::text, 5, '0'),
		  'handle', NULL, 'key_prefix', NULL))).*
		FROM container c CROSS JOIN generate_series(1, 2000 - (SELECT count(*) FROM container
		  WHERE tenant_id = '`+at.tenant+`' AND type = 'COLLECTION')) n
		WHERE c.id = '`+at.other+`'`))
}

// failedProbe fails the run, which goes on with the other paths, with what the server and the database said about the refused call.
func failedProbe(ctx context.Context, t *testing.T, container *tcpostgres.PostgresContainer, serverLog, name string, failed error) {
	t.Helper()
	if raw, err := os.ReadFile(serverLog); err == nil {
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		t.Logf("the server's last lines:\n%s", strings.Join(lines[max(0, len(lines)-10):], "\n"))
	}
	if logs, err := container.Logs(ctx); err == nil {
		raw, _ := io.ReadAll(logs)
		_ = logs.Close()
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, "ERROR:") || strings.Contains(line, "STATEMENT:") {
				t.Logf("database: %.600s", line)
			}
		}
	}
	t.Errorf("%s: %v", name, failed)
}
