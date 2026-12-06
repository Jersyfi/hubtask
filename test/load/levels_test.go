// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build load

package load

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// levelsFrom is the last migration before the levels (migrations 0451 to 0457): the run seeds an
// installation of that schema and then times each later migration over its rows, as an upgrade
// meets them.
const levelsFrom = 450

// How each statement of the levels is held (data.md §9 of the levels specification): a read by
// eight callers, a write by one, because a change of a board's level and a batch of a level's move
// run one after another in one transaction each and eight writers on the same rows would measure
// their locks.
const (
	levelsReaders = 8
	levelsWriters = 1
	levelsHold    = 15 * time.Second
)

// LevelsFinding is the levels' run: the migrations' durations on the seeded database, each
// statement's database time as pgbench inside the container measures it, and the board on its
// level through the real binary.
type LevelsFinding struct {
	Test     string    `json:"test"`
	RanAt    time.Time `json:"ran_at"`
	Hardware string    `json:"hardware"`
	VCPUs    int       `json:"vcpus"`
	Dataset  struct {
		Tenants int `json:"tenants"`
		Items   int `json:"items"`
	} `json:"dataset"`
	// Ladder is what the levels' seed wrote into the largest workspace and the board's workspace.
	Ladder     map[string]int     `json:"ladder"`
	Migrations []LevelsMigration  `json:"migrations"`
	Statements []LevelsStatement  `json:"statements"`
	Paths      []CapacityPath     `json:"paths"`
	NotRun     map[string]string  `json:"not_run"`
	Budgets    map[string]float64 `json:"budgets_ms"`
}

// LevelsMigration is one migration's duration over the seeded rows.
type LevelsMigration struct {
	Version int     `json:"version"`
	Seconds float64 `json:"seconds"`
}

// LevelsStatement is one statement's transactions as pgbench logged them, in ms.
type LevelsStatement struct {
	Name    string  `json:"name"`
	Callers int     `json:"callers"`
	Count   int     `json:"count"`
	P50     float64 `json:"p50_ms"`
	P95     float64 `json:"p95_ms"`
	P99     float64 `json:"p99_ms"`
}

// TestLevelsAtScale measures the levels at scale (UC-WRK-47, data.md §9): it skips unless
// HUBTASK_LOAD_CAPACITY is set, like the capacity run beside it.
func TestLevelsAtScale(t *testing.T) {
	if os.Getenv(envCapacity) == "" {
		t.Skip(envCapacity + " is not set; run `make capacity`")
	}
	tenants, items := datasetSize(t)
	budget := 20*time.Minute + time.Duration(items/1_000_000)*15*time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()

	finding := LevelsFinding{Test: "levels", RanAt: time.Now().UTC(), Hardware: hardware(), VCPUs: runtime.NumCPU(),
		Ladder: map[string]int{}, NotRun: map[string]string{
			"complete_twelve_deep": "the roll-up of a completion runs through an automation rule after the write " +
				"commits; neither pgbench nor a read path of this harness holds a twelve-deep chain with an armed rule",
		},
		Budgets: map[string]float64{
			"board_on_level": 60, "board_level_change": 300, "move_level_batch": 250, "complete_twelve_deep": 150,
			"level_in_use": 50, "level_in_ladder": 50, "list_ladders": 80, "parts_broken_by_rank": 100, "gated_call": 2,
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
	finding.Migrations, err = timeMigrations(ctx, container, levelsFrom, 0)
	if err != nil {
		t.Fatalf("migrating: %v", err)
	}
	for _, m := range finding.Migrations {
		t.Logf("migration %04d: %.1f s", m.Version, m.Seconds)
	}

	large := levelsPlace{tenant: derived(ctx, "tenant", 0), hub: derived(ctx, "hub", 0),
		collection: derived(ctx, "collection", 0, 0), other: derived(ctx, "collection", 0, 1)}
	board, err := boardPlace(ctx, container, large.tenant)
	if err != nil {
		t.Fatalf("finding the board's collection: %v", err)
	}
	for _, place := range []levelsPlace{large, board} {
		if err := seedLadder(ctx, container, place); err != nil {
			t.Fatalf("seeding the ladder in %s: %v", place.collection, err)
		}
	}
	for _, count := range []struct{ name, sql string }{
		{"largest_collection_entries", "SELECT count(*) FROM work_item WHERE collection_id = '" + large.collection + "'"},
		{"epics", "SELECT count(*) FROM work_item WHERE level = 'epic'"},
		{"stories", "SELECT count(*) FROM work_item WHERE level = 'story'"},
		{"subtasks", "SELECT count(*) FROM work_item WHERE level = 'subtask'"},
		{"parts_in_another_place", "SELECT count(*) FROM work_item WHERE part_of_id IS NOT NULL"},
		{"in_a_column", "SELECT count(*) FROM work_item WHERE bucket_id IS NOT NULL"},
		{"board_collection_entries", "SELECT count(*) FROM work_item WHERE collection_id = '" + board.collection + "'"},
		{"board_collection_in_a_column", "SELECT count(*) FROM work_item WHERE collection_id = '" + board.collection + "' AND bucket_id IS NOT NULL"},
	} {
		value, err := psqlValue(ctx, container, oneLine(count.sql))
		if err != nil {
			t.Fatalf("counting %s: %v", count.name, err)
		}
		finding.Ladder[count.name], _ = strconv.Atoi(value)
	}

	picked, err := psqlValue(ctx, container, oneLine(`SELECT p.id || ' ' || coalesce(nullif(p.level, ''), lower(p.type::text))
		FROM work_item p JOIN work_item c ON c.parent_id = p.id
		WHERE p.collection_id = '`+large.collection+`' AND p.parent_id IS NULL
		GROUP BY p.id ORDER BY count(*) DESC LIMIT 1`))
	if fields := strings.Fields(picked); err != nil || len(fields) != 2 {
		t.Fatalf("finding the largest subtree: %q %v", picked, err)
	} else {
		large.root, large.rootLevel = fields[0], fields[1]
	}
	for _, statement := range levelsStatements(large, board) {
		measured, err := pgbench(ctx, container, statement)
		if err != nil {
			t.Errorf("%s: %v", statement.name, err)
			continue
		}
		t.Logf("%s: %d transactions, P50 %.1f, P95 %.1f, P99 %.1f ms", measured.Name, measured.Count,
			measured.P50, measured.P95, measured.P99)
		finding.Statements = append(finding.Statements, measured)
	}

	if err := psql(ctx, container, "ALTER ROLE hubtask_app WITH LOGIN PASSWORD '"+appPassword+"'"); err != nil {
		t.Fatalf("granting login: %v", err)
	}
	minted, err := mintTokens(ctx, container, 1)
	if err != nil {
		t.Fatalf("minting: %v", err)
	}
	url, _, _, _, err := startServer(ctx, appDSN)
	if err != nil {
		t.Fatalf("starting the server: %v", err)
	}
	served := &stack{baseURL: url}
	for _, path := range capacityPaths {
		if path.name != "board_of_the_web_app" {
			continue
		}
		path.name = "board_on_level"
		measured := measurePath(t, served, minted[0], path)
		if measured.ServerErrors > 0 || measured.Latency.Count == 0 {
			t.Errorf("board_on_level: %d server errors over %d answers", measured.ServerErrors, measured.Latency.Count)
		}
		finding.Paths = append(finding.Paths, measured)
	}
	writeEvidence(t, fmt.Sprintf("levels-%d.json", items), finding)
}

// startDatabaseAt is startDatabase with the migrations applied up to version alone.
func startDatabaseAt(ctx context.Context, version string) (*tcpostgres.PostgresContainer, string, error) {
	upTo = version
	defer func() { upTo = "" }()
	return startDatabase(ctx)
}

// timeMigrations applies every migration after after, up to through (every one where through is 0),
// one at a time and answers each one's duration.
func timeMigrations(ctx context.Context, container *tcpostgres.PostgresContainer, after, through int) ([]LevelsMigration, error) {
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, err
	}
	files, err := filepath.Glob(filepath.Join(repositoryRoot(), "db", "migrations", "*.sql"))
	if err != nil {
		return nil, err
	}
	var versions []int
	for _, file := range files {
		version, err := strconv.Atoi(strings.SplitN(filepath.Base(file), "_", 2)[0])
		if err == nil && version > after && (through == 0 || version <= through) {
			versions = append(versions, version)
		}
	}
	slices.Sort(versions)
	timed := make([]LevelsMigration, 0, len(versions))
	for _, version := range versions {
		started := time.Now()
		upTo = strconv.Itoa(version)
		err := migrate(ctx, dsn)
		upTo = ""
		if err != nil {
			return timed, fmt.Errorf("migration %04d: %w", version, err)
		}
		timed = append(timed, LevelsMigration{Version: version, Seconds: time.Since(started).Seconds()})
	}
	return timed, nil
}

// levelsPlace is a workspace the levels' seed writes a ladder into: its collection and, for the
// parents in another place, a second collection of the same hub.
type levelsPlace struct {
	tenant, hub, collection, other string
	// root is the root entry of the collection with the most children, and rootLevel its level:
	// the subtree a move of it walks (SubtreeShape).
	root, rootLevel string
}

// boardPlace is the collection whose entries are nearest below work.MaxRelevelSync - the most a change of a
// board's level moves inline (data.md §9) - with its workspace.
func boardPlace(ctx context.Context, container *tcpostgres.PostgresContainer, besides string) (levelsPlace, error) {
	row, err := psqlValue(ctx, container, oneLine(`SELECT tenant_id || ' ' || collection_id FROM work_item WHERE tenant_id <> '`+besides+`'
		GROUP BY tenant_id, collection_id HAVING count(*) <= `+strconv.Itoa(work.MaxRelevelSync)+` ORDER BY count(*) DESC LIMIT 1`))
	if err != nil {
		return levelsPlace{}, err
	}
	ids := strings.Fields(row)
	if len(ids) != 2 {
		return levelsPlace{}, fmt.Errorf("no collection of at most %d entries: %q", work.MaxRelevelSync, row)
	}
	other, err := psqlValue(ctx, container, `SELECT c.id FROM container c JOIN container mine ON mine.id = '`+ids[1]+
		`' WHERE c.tenant_id = mine.tenant_id AND c.parent_id = mine.parent_id AND c.id <> mine.id AND c.type = 'COLLECTION' LIMIT 1`)
	if err != nil {
		return levelsPlace{}, err
	}
	return levelsPlace{tenant: ids[0], collection: ids[1], other: other}, nil
}

// seedLadder writes a ladder into a place, the shape data.md §9 asks for on the seed's own tree:
// the root tasks one in a hundred `epic`, the rest `story` (the board's level), each task's work
// packages `subtask`; the root tasks of the second collection `initiative`, and a third of the epics
// with a parent among them; a story in two of three in one of four columns; an own level nothing
// names, `unused`. The seed's tree stays as it is, so the nightly's baseline rows do not change.
func seedLadder(ctx context.Context, container *tcpostgres.PostgresContainer, at levelsPlace) error {
	levels := []struct {
		key, shape, rank, children string
		system, board              bool
	}{
		{"task", "TASK", "a0", "{work_package}", true, false},
		{"work_package", "WORK_PACKAGE", "a1", "{activity}", true, false},
		{"activity", "ACTIVITY", "a2", "{}", true, false},
		{"initiative", "TASK", "b0", "{epic}", false, false},
		{"epic", "TASK", "b1", "{story}", false, false},
		{"story", "TASK", "b2", "{subtask}", false, true},
		{"subtask", "WORK_PACKAGE", "b3", "{}", false, false},
		{"unused", "TASK", "b4", "{}", false, false},
	}
	var statements []string
	for _, level := range levels {
		name := level.key
		if level.system {
			name = ""
		}
		statements = append(statements, fmt.Sprintf(`INSERT INTO level (id, tenant_id, key, system, shape, name, icon,
			rank_key, children, board, created_at, updated_at) VALUES (gen_random_uuid(), '%s', '%s', %t, '%s', '%s',
			'list', '%s', '%s', %t, now(), now()) `, at.tenant, level.key, level.system, level.shape, name, level.rank,
			level.children, level.board))
	}
	buckets := make([]string, 4)
	for n := range buckets {
		buckets[n] = derivedBucket(at.collection, n)
		statements = append(statements, fmt.Sprintf(`INSERT INTO bucket (id, tenant_id, collection_id, name, order_key)
			VALUES ('%s', '%s', '%s', 'Column %d', 'a%d')`, buckets[n], at.tenant, at.collection, n, n))
	}
	statements = append(statements,
		fmt.Sprintf(`UPDATE work_item SET level = CASE WHEN number %% 100 = 0 THEN 'epic' ELSE 'story' END
			WHERE collection_id = '%s' AND type = 'TASK' AND parent_id IS NULL`, at.collection),
		fmt.Sprintf(`UPDATE work_item SET level = 'subtask' WHERE collection_id = '%s' AND type = 'WORK_PACKAGE'`, at.collection),
		fmt.Sprintf(`UPDATE work_item SET level = 'initiative' WHERE collection_id = '%s' AND type = 'TASK' AND parent_id IS NULL`, at.other),
		fmt.Sprintf(`WITH initiatives AS (
			  SELECT id, row_number() OVER (ORDER BY id) AS n, count(*) OVER () AS total FROM work_item
			  WHERE collection_id = '%s' AND level = 'initiative'),
			epics AS (
			  SELECT id, row_number() OVER (ORDER BY id) AS n FROM work_item
			  WHERE collection_id = '%s' AND level = 'epic')
			UPDATE work_item wi SET part_of_id = i.id FROM epics e JOIN initiatives i ON i.n = e.n %% i.total + 1
			WHERE wi.id = e.id AND e.n %% 3 = 0`, at.other, at.collection),
		fmt.Sprintf(`UPDATE work_item SET bucket_id = (ARRAY['%s','%s','%s','%s']::uuid[])[number %% 4 + 1]
			WHERE collection_id = '%s' AND level = 'story' AND number %% 3 <> 0`,
			buckets[0], buckets[1], buckets[2], buckets[3], at.collection),
		"VACUUM (ANALYZE, PARALLEL 0) work_item, level, bucket",
	)
	for _, statement := range statements {
		if err := psql(ctx, container, statement); err != nil {
			return err
		}
	}
	return nil
}

// derivedBucket is a column's id, fixed by its collection and number so the statements can name it.
func derivedBucket(collection string, n int) string {
	return collection[:len(collection)-4] + fmt.Sprintf("%04x", 0xb000+n)
}

// levelsStatement is one transaction pgbench holds: SQL run as the application's role inside its
// workspace, ended by a rollback where it writes.
type levelsStatement struct {
	name    string
	tenant  string
	callers int
	sql     string
}

func levelsStatements(large, board levelsPlace) []levelsStatement {
	pairs := `ARRAY['TASK:epic>TASK:initiative','TASK:story>TASK:epic']::text[]`
	return []levelsStatement{
		// The wrapper alone, as every statement below pays it: what a gated call adds is gated_call
		// less this.
		{name: "transaction_floor", tenant: large.tenant, callers: levelsReaders, sql: "SELECT 1"},
		{name: "level_in_use", tenant: large.tenant, callers: levelsReaders, sql: levelInUse("story")},
		{name: "level_in_use_unused", tenant: large.tenant, callers: levelsReaders, sql: levelInUse("unused")},
		{name: "level_in_ladder", tenant: large.tenant, callers: levelsReaders, sql: `SELECT (
			EXISTS (SELECT 1 FROM tenant tn WHERE tn.id = current_tenant_id()
			  AND tn.settings #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', 'unused')))
			OR EXISTS (SELECT 1 FROM container c WHERE c.tenant_id = current_tenant_id()
			  AND c.policies #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', 'unused')))
			OR EXISTS (SELECT 1 FROM structure_preset p WHERE p.tenant_id = current_tenant_id()
			  AND p.settings #> '{levels}' @> jsonb_build_array(jsonb_build_object('key', 'unused'))))::boolean`},
		{name: "list_ladders", tenant: large.tenant, callers: levelsReaders, sql: `
			SELECT (tn.settings #> '{structure,settings,levels}')::jsonb FROM tenant tn
			WHERE tn.id = current_tenant_id() AND jsonb_typeof(tn.settings #> '{structure,settings,levels}') = 'array'
			UNION ALL SELECT (c.policies #> '{structure,settings,levels}')::jsonb FROM container c
			WHERE c.tenant_id = current_tenant_id() AND jsonb_typeof(c.policies #> '{structure,settings,levels}') = 'array'
			UNION ALL SELECT (p.settings #> '{levels}')::jsonb FROM structure_preset p
			WHERE p.tenant_id = current_tenant_id() AND jsonb_typeof(p.settings #> '{levels}') = 'array'`},
		{name: "parts_broken_by_rank", tenant: large.tenant, callers: levelsReaders, sql: `
			SELECT c.collection_id, col.parent_id, count(*)::integer FROM work_item c
			JOIN work_item p ON p.tenant_id = c.tenant_id AND p.id = c.part_of_id
			JOIN container col ON col.tenant_id = c.tenant_id AND col.id = c.collection_id
			WHERE c.tenant_id = current_tenant_id() AND c.part_of_id IS NOT NULL AND c.deleted_at IS NULL
			  AND (c.type::text || ':' || coalesce(c.level, '') || '>' || p.type::text || ':' || coalesce(p.level, ''))
			      = ANY(` + pairs + `)
			GROUP BY c.collection_id, col.parent_id`},
		{name: "gated_call", tenant: large.tenant, callers: levelsReaders, sql: `
			SELECT id, type, parent_id FROM container WHERE tenant_id = current_tenant_id() AND id = '` + large.hub + `';
			SELECT key, value, lock_origin FROM instance_setting WHERE key LIKE 'module.%' ORDER BY key;
			SELECT ps.key, ps.value, ps.locked FROM tenant t JOIN plan_setting ps ON ps.plan_id = t.plan_id
			  WHERE t.id = current_tenant_id() AND t.deleted_at IS NULL AND ps.key LIKE 'module.%' ORDER BY ps.key;
			SELECT sv.level, sv.scope_id, sv.key, sv.value, sv.hold, sv.allowed FROM setting_value sv
			  WHERE (sv.level, sv.scope_id) IN (SELECT unnest(ARRAY['WORKSPACE','HUB']::text[]),
			    unnest(ARRAY[current_tenant_id(), '` + large.hub + `'::uuid]))
			  AND sv.key LIKE 'module.%' ORDER BY sv.key`},
		// The board's level changes from story to epic inline: the columns of every entry off the
		// new level are cleared, the new level's entries without a status go into the first column.
		{name: "board_level_change", tenant: board.tenant, callers: levelsWriters, sql: `
			WITH batch AS (SELECT wi.id FROM work_item wi WHERE wi.tenant_id = current_tenant_id()
			  AND wi.collection_id = '` + board.collection + `' AND wi.type = 'TASK' AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END <> 'epic'
			  AND wi.bucket_id IS NOT NULL LIMIT ` + strconv.Itoa(work.MaxRelevelSync) + ` FOR UPDATE)
			UPDATE work_item wi SET bucket_id = NULL, updated_at = now(), version = wi.version + 1 FROM batch
			WHERE wi.tenant_id = current_tenant_id() AND wi.id = batch.id RETURNING wi.id, wi.version;
			WITH batch AS (SELECT wi.id FROM work_item wi WHERE wi.tenant_id = current_tenant_id()
			  AND wi.collection_id = '` + board.collection + `' AND wi.type = 'TASK' AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = 'epic'
			  AND wi.status IS NULL AND wi.bucket_id IS NULL AND wi.is_completed = false LIMIT ` + strconv.Itoa(work.MaxRelevelSync) + ` FOR UPDATE)
			UPDATE work_item wi SET bucket_id = '` + derivedBucket(board.collection, 0) + `', updated_at = now(),
			  version = wi.version + 1 FROM batch
			WHERE wi.tenant_id = current_tenant_id() AND wi.id = batch.id RETURNING wi.id, wi.version;
			WITH batch AS (SELECT wi.id FROM work_item wi WHERE wi.tenant_id = current_tenant_id()
			  AND wi.collection_id = '` + board.collection + `' AND wi.type = 'TASK' AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = 'epic'
			  AND wi.status IS NULL AND wi.bucket_id IS NULL AND wi.is_completed = true LIMIT ` + strconv.Itoa(work.MaxRelevelSync) + ` FOR UPDATE)
			UPDATE work_item wi SET bucket_id = '` + derivedBucket(board.collection, 3) + `', updated_at = now(),
			  version = wi.version + 1 FROM batch
			WHERE wi.tenant_id = current_tenant_id() AND wi.id = batch.id RETURNING wi.id, wi.version`},
		// SubtreeShape as db/queries/Work.sql holds it, below the root with the most children: what
		// a move that changes the subtree's place reads once.
		{name: "subtree_shape", tenant: large.tenant, callers: levelsReaders, sql: `
			WITH RECURSIVE below (id, level, parent_level, direct, run, from_root, depth) AS (
			  SELECT c.id, e.level, '` + large.rootLevel + `'::text, true,
			         CASE WHEN e.level = '` + large.rootLevel + `' THEN 1 ELSE 0 END, e.level = '` + large.rootLevel + `', c.depth
			  FROM work_item c CROSS JOIN LATERAL (SELECT coalesce(nullif(c.level, ''), lower(c.type::text)) AS level) e
			  WHERE c.tenant_id = current_tenant_id() AND c.parent_id = '` + large.root + `'
			  UNION ALL
			  SELECT c.id, e.level, b.level, false, CASE WHEN e.level = b.level THEN b.run + 1 ELSE 0 END,
			         b.from_root AND e.level = b.level, c.depth
			  FROM below b JOIN work_item c ON c.tenant_id = current_tenant_id() AND c.parent_id = b.id
			  CROSS JOIN LATERAL (SELECT coalesce(nullif(c.level, ''), lower(c.type::text)) AS level) e)
			SELECT b.parent_level, b.level, b.direct, b.from_root, max(b.run)::int, max(b.depth)::int
			FROM below b GROUP BY b.parent_level, b.level, b.direct, b.from_root`},
		// LevelRunInCollection as db/queries/Work.sql holds it: the stories moved onto the epic, every
		// story and epic of the largest collection read.
		{name: "level_run_in_collection", tenant: large.tenant, callers: levelsReaders, sql: `
			WITH RECURSIVE landing AS (
			  SELECT wi.id, wi.parent_id, coalesce(wi.level, '') = ANY(ARRAY['story']::text[]) AS moved
			  FROM work_item wi
			  WHERE wi.tenant_id = current_tenant_id() AND wi.collection_id = '` + large.collection + `'
			    AND wi.type = 'TASK' AND CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END = ANY(ARRAY['epic','story']::text[]) AND wi.deleted_at IS NULL
			), run (id, length, moved) AS (
			  SELECT l.id, 1, l.moved FROM landing l WHERE NOT EXISTS (SELECT 1 FROM landing p WHERE p.id = l.parent_id)
			  UNION ALL
			  SELECT l.id, r.length + 1, r.moved OR l.moved FROM run r JOIN landing l ON l.parent_id = r.id)
			SELECT coalesce(max(length) FILTER (WHERE moved), 0)::int AS run FROM run`},
		// MoveLevelEntries as db/queries/Work.sql holds it, one batch of 500.
		{name: "move_level_batch", tenant: large.tenant, callers: levelsWriters, sql: `
			UPDATE work_item SET level = 'epic', version = version + 1, updated_at = now()
			WHERE tenant_id = current_tenant_id() AND collection_id = '` + large.collection + `' AND type = 'TASK'
			  AND CASE WHEN level IS NULL THEN '' ELSE level END = 'story' AND deleted_at IS NULL
			  AND id IN (SELECT id FROM work_item WHERE tenant_id = current_tenant_id()
			    AND collection_id = '` + large.collection + `' AND type = 'TASK' AND CASE WHEN level IS NULL THEN '' ELSE level END = 'story'
			    AND deleted_at IS NULL ORDER BY id LIMIT 500)
			RETURNING id, version`},
	}
}

func levelInUse(key string) string {
	return `SELECT (
		EXISTS (SELECT 1 FROM work_item wi WHERE wi.tenant_id = current_tenant_id() AND wi.level = '` + key + `')
		OR EXISTS (SELECT 1 FROM entry_type t WHERE t.tenant_id = current_tenant_id() AND t.level_key = '` + key + `')
		OR EXISTS (SELECT 1 FROM tenant tn WHERE tn.id = current_tenant_id()
		  AND tn.settings #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', '` + key + `')))
		OR EXISTS (SELECT 1 FROM container c WHERE c.tenant_id = current_tenant_id()
		  AND c.policies #> '{structure,settings,levels}' @> jsonb_build_array(jsonb_build_object('key', '` + key + `')))
		OR EXISTS (SELECT 1 FROM structure_preset p WHERE p.tenant_id = current_tenant_id()
		  AND p.settings #> '{levels}' @> jsonb_build_array(jsonb_build_object('key', '` + key + `')))
		OR EXISTS (SELECT 1 FROM saved_view v WHERE v.tenant_id = current_tenant_id()
		  AND (jsonb_path_exists(v.query, 'lax $.** ? (@.field == "level" && (@.value == $k || @.values[*] == $k))',
		         jsonb_build_object('k', '` + key + `'), true)
		       OR jsonb_path_exists(v.grouping, 'lax $.** ? (@ == $f)', jsonb_build_object('f', 'ancestor.` + key + `'), true)))
	)::boolean`
}

// pgbench holds one statement inside the container and answers its transactions' latencies from
// pgbench's own log: the database's time, the round trip of a local socket included.
func pgbench(ctx context.Context, container *tcpostgres.PostgresContainer, statement levelsStatement) (LevelsStatement, error) {
	end := "COMMIT;"
	if statement.callers == levelsWriters {
		end = "ROLLBACK;"
	}
	script := "BEGIN;\nSET LOCAL ROLE hubtask_app;\nSELECT set_config('app.tenant_id', '" + statement.tenant + "', true);\n" +
		oneLine(statement.sql) + ";\n" + end + "\n"
	local, err := os.CreateTemp("", "hubtask-levels-*.sql")
	if err != nil {
		return LevelsStatement{}, err
	}
	defer func() { _ = os.Remove(local.Name()) }()
	if _, err := local.WriteString(script); err != nil {
		return LevelsStatement{}, err
	}
	_ = local.Close()
	target := "/tmp/" + statement.name + ".sql"
	if err := container.CopyFileToContainer(ctx, local.Name(), target, 0o644); err != nil {
		return LevelsStatement{}, err
	}
	callers := strconv.Itoa(statement.callers)
	prefix := "/tmp/bench-" + statement.name
	if _, err := containerOutput(ctx, container, "pgbench", "-U", "postgres", "-d", "hubtask_load", "-n",
		"-c", callers, "-j", callers, "-T", strconv.Itoa(int(levelsHold/time.Second)), "-f", target,
		"-l", "--log-prefix="+prefix); err != nil {
		return LevelsStatement{}, err
	}
	logged, err := containerOutput(ctx, container, "sh", "-c", "cat "+prefix+".* && rm -f "+prefix+".*")
	if err != nil {
		return LevelsStatement{}, err
	}
	var samples []float64
	for _, line := range strings.Split(logged, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		micros, err := strconv.ParseFloat(fields[2], 64)
		if err == nil {
			samples = append(samples, micros/1000)
		}
	}
	if len(samples) == 0 {
		return LevelsStatement{}, fmt.Errorf("pgbench logged no transaction")
	}
	slices.Sort(samples)
	at := func(q float64) float64 { return samples[min(len(samples)-1, int(q*float64(len(samples))))] }
	return LevelsStatement{Name: statement.name, Callers: statement.callers, Count: len(samples),
		P50: at(0.50), P95: at(0.95), P99: at(0.99)}, nil
}

// oneLine joins a statement's lines, because pgbench reads a script's SQL command by line.
func oneLine(sql string) string {
	return strings.Join(strings.Fields(sql), " ")
}

func containerOutput(ctx context.Context, container *tcpostgres.PostgresContainer, command ...string) (string, error) {
	code, reader, err := container.Exec(ctx, command, tcexec.Multiplexed())
	if err != nil {
		return "", err
	}
	out, _ := io.ReadAll(reader)
	if code != 0 {
		return "", fmt.Errorf("%s exited %d: %s", command[0], code, out)
	}
	return string(out), nil
}
