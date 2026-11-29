// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build load

package load

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/Jersyfi/hubtask/test/load/harness"
)

// optionsBackfill is the migration that writes every option ON where its module is on (data.md
// §6.1, §6.2): the run stops before it, stores modules on at every workspace and hub, and times it.
const optionsBackfill = 460

// optionsWideHubs is how many hubs the largest workspace is given for hubs_using and the walk's
// switches: no ceiling of a workspace's hubs is written, so S2's wide hub of 2 000 collections.
const optionsWideHubs = 2000

// OptionsFinding is stage S3's run (data.md §9): 0460's duration, hubs_using and option_reach held
// through the real binary, and the walk's switches pages, with the statements of each path where
// HUBTASK_LOAD_EXPLAIN is set.
type OptionsFinding struct {
	Test     string    `json:"test"`
	RanAt    time.Time `json:"ran_at"`
	Hardware string    `json:"hardware"`
	VCPUs    int       `json:"vcpus"`
	Dataset  struct {
		Tenants int `json:"tenants"`
		Items   int `json:"items"`
	} `json:"dataset"`
	Shape      map[string]int    `json:"shape"`
	Migrations []LevelsMigration `json:"migrations"`
	Paths      []ViewsPath       `json:"paths"`
	Walk       OptionsWalk       `json:"walk"`
	// WalkStatements are the walk's statements slower than walkExplainAfter, as auto_explain logged
	// them over a second walk.
	WalkStatements []ViewsStatement   `json:"walk_statements,omitempty"`
	Budgets        map[string]float64 `json:"budgets_ms"`
	Failed         map[string]string  `json:"failed"`
}

// OptionsWalk is one null-cursor walk of the largest workspace: every page's time, and the pages
// carrying switches' records apart (choice 298's flag reads are theirs).
type OptionsWalk struct {
	Pages          int             `json:"pages"`
	Records        int             `json:"records"`
	PageLatency    harness.Latency `json:"page_latency_ms"`
	SettingPages   int             `json:"setting_pages"`
	SettingRecords int             `json:"setting_records"`
	SettingLatency harness.Latency `json:"setting_page_latency_ms"`
	// ContainerPages are the pages carrying containers' records, each judged per container as a
	// switches' page is per hub: the comparison for the setting pages.
	ContainerPages   int             `json:"container_pages"`
	ContainerLatency harness.Latency `json:"container_page_latency_ms"`
	Ended            bool            `json:"ended"`
}

// optionsPaths are data.md §9's option reads at the largest workspace and its hub, and one option
// write at the hub, whose record reads the flags (choice 298).
func optionsPaths(hub string) []capacityPath {
	get := func(name, path string) capacityPath {
		return capacityPath{name: name, method: http.MethodGet, path: func(tenant) string { return path }}
	}
	reach := "/api/v1/tenant/modules/WORKFLOWS/options/"
	return []capacityPath{
		get("hubs_using", "/api/v1/tenant/modules"),
		get("option_reach_own_levels", reach+"own_levels/reach?hub_id="+hub),
		get("option_reach_types_forms", reach+"types_forms/reach?hub_id="+hub),
		get("option_reach_approvals", reach+"approvals/reach?hub_id="+hub),
		get("option_reach_own_levels_workspace", reach+"own_levels/reach"),
		{name: "set_option_hub", method: http.MethodPut, path: func(tenant) string { return reach + "own_levels" },
			body: func(tenant) string { return `{"value":"ON","hub_id":"` + hub + `"}` }},
	}
}

// TestOptionsAtScale is stage S3's measurement of the products' options (UC-WRK-50): it skips
// unless HUBTASK_LOAD_CAPACITY is set, like the capacity run beside it.
func TestOptionsAtScale(t *testing.T) {
	if os.Getenv(envCapacity) == "" {
		t.Skip(envCapacity + " is not set; run `make capacity`")
	}
	tenants, items := datasetSize(t)
	budget := 20*time.Minute + time.Duration(items/1_000_000)*15*time.Minute
	ctx, cancel := context.WithTimeout(context.Background(), budget)
	defer cancel()

	finding := OptionsFinding{Test: "options", RanAt: time.Now().UTC(), Hardware: hardware(), VCPUs: runtime.NumCPU(),
		Shape: map[string]int{}, Failed: map[string]string{}, Budgets: map[string]float64{
			"hubs_using": 20, "option_reach_own_levels": 100, "option_reach_types_forms": 100,
			"option_reach_approvals": 100, "option_reach_own_levels_workspace": 100,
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
	if _, err := timeMigrations(ctx, container, levelsFrom, optionsBackfill-1); err != nil {
		t.Fatalf("migrating: %v", err)
	}
	large := levelsPlace{tenant: derived(ctx, "tenant", 0), hub: derived(ctx, "hub", 0),
		collection: derived(ctx, "collection", 0, 0), other: derived(ctx, "collection", 0, 1)}
	if err := seedModulesOn(ctx, container, large); err != nil {
		t.Fatalf("storing the modules on: %v", err)
	}
	for _, count := range []struct{ name, sql string }{
		{"hubs", "SELECT count(*) FROM container WHERE type = 'HUB'"},
		{"wide_hubs", "SELECT count(*) FROM container WHERE type = 'HUB' AND tenant_id = '" + large.tenant + "'"},
		{"module_rows_before", "SELECT count(*) FROM setting_value WHERE key LIKE 'module.%'"},
	} {
		value, err := psqlValue(ctx, container, count.sql)
		if err != nil {
			t.Fatalf("counting %s: %v", count.name, err)
		}
		finding.Shape[count.name], _ = strconv.Atoi(value)
		t.Logf("%s: %s", count.name, value)
	}
	finding.Migrations, err = timeMigrations(ctx, container, optionsBackfill-1, 0)
	if err != nil {
		t.Fatalf("migrating: %v", err)
	}
	for _, m := range finding.Migrations {
		t.Logf("migration %04d: %.1f s", m.Version, m.Seconds)
	}
	value, err := psqlValue(ctx, container, "SELECT count(*) FROM setting_value WHERE key LIKE 'module.%'")
	if err != nil {
		t.Fatalf("counting the options written: %v", err)
	}
	finding.Shape["module_rows_after"], _ = strconv.Atoi(value)
	t.Logf("module_rows_after: %s", value)

	if err := psql(ctx, container, "ALTER ROLE hubtask_app WITH LOGIN PASSWORD '"+appPassword+"'"); err != nil {
		t.Fatalf("granting login: %v", err)
	}
	minted, err := mintTokens(ctx, container, 1)
	if err != nil {
		t.Fatalf("minting: %v", err)
	}
	as := minted[0]
	// The option reads and writes ask workspace:read and workspace:manage, which a session carries.
	as.collection, as.hub, as.token = large.collection, large.hub, minted[0].walkToken
	url, _, _, serverLog, err := startServer(ctx, appDSN)
	if err != nil {
		t.Fatalf("starting the server: %v", err)
	}
	served := &stack{baseURL: url}
	paths := optionsPaths(large.hub)
	for _, path := range paths {
		if path.method != http.MethodGet {
			// A write is not held by eight callers on one row; its statements are read below.
			continue
		}
		_, rows, err := probe(ctx, url, as, path)
		if err != nil {
			failedProbe(ctx, t, container, serverLog, path.name, err)
			finding.Failed[path.name] = err.Error()
			continue
		}
		measured := ViewsPath{Rows: rows, LoadBefore: loadAverage()}
		measured.CapacityPath = measurePath(t, served, as, path)
		measured.LoadAfter = loadAverage()
		if measured.ServerErrors > 0 || measured.Latency.Count == 0 {
			t.Errorf("%s: %d server errors over %d answers", path.name, measured.ServerErrors, measured.Latency.Count)
		}
		t.Logf("%s: %d rows; %.0f req/s, P50 %d, P95 %d, P99 %d ms; load %s, then %s", path.name, rows,
			measured.PerSecond, measured.Latency.P50, measured.Latency.P95, measured.Latency.P99,
			measured.LoadBefore, measured.LoadAfter)
		finding.Paths = append(finding.Paths, measured)
	}
	if status, raw, err := viewsCall(ctx, url, as, http.MethodPut, paths[len(paths)-1].path(as), paths[len(paths)-1].body(as)); err != nil || status != http.StatusOK {
		finding.Failed["set_option_hub"] = fmt.Sprintf("answered %d: %s (%v)", status, raw, err)
		t.Errorf("set_option_hub answered %d: %s (%v)", status, raw, err)
	} else {
		finding.Paths = append(finding.Paths, ViewsPath{CapacityPath: CapacityPath{Name: "set_option_hub"}})
	}

	finding.Walk = walkSwitches(ctx, t, url, as.walkToken)
	t.Logf("walk: %d pages, %d records, P50 %d, P95 %d ms; %d setting pages with %d records, P50 %d, P95 %d, max %d ms; "+
		"%d container pages, P50 %d, P95 %d, max %d ms",
		finding.Walk.Pages, finding.Walk.Records, finding.Walk.PageLatency.P50, finding.Walk.PageLatency.P95,
		finding.Walk.SettingPages, finding.Walk.SettingRecords, finding.Walk.SettingLatency.P50,
		finding.Walk.SettingLatency.P95, finding.Walk.SettingLatency.Max, finding.Walk.ContainerPages,
		finding.Walk.ContainerLatency.P50, finding.Walk.ContainerLatency.P95, finding.Walk.ContainerLatency.Max)

	if os.Getenv(envExplain) != "" {
		if finding.WalkStatements, err = walkStatements(ctx, t, container, appDSN, as.walkToken); err != nil {
			t.Errorf("reading the walk's plans: %v", err)
		}
		for _, statement := range finding.WalkStatements {
			t.Logf("walk ×%d, slowest %.1f ms: %s\n%s", statement.Runs, statement.SlowestMS, statement.Query, statement.Plan)
		}
		plans, err := pathStatements(ctx, container, appDSN, as, paths)
		if err != nil {
			t.Errorf("reading the plans: %v", err)
		}
		for n := range finding.Paths {
			finding.Paths[n].Statements = plans[finding.Paths[n].Name]
			for _, statement := range finding.Paths[n].Statements {
				t.Logf("%s ×%d, slowest %.1f ms: %s\n%s", finding.Paths[n].Name, statement.Runs,
					statement.SlowestMS, statement.Query, statement.Plan)
			}
		}
	}
	if os.Getenv(envExplain) != "" {
		for _, over := range overBudget(finding.Paths, finding.Budgets) {
			t.Error(over)
		}
	} else {
		t.Log("the budgets are database time: asserted only with " + envExplain)
	}
	writeEvidence(t, fmt.Sprintf("options-%d.json", items), finding)
}

// overBudget names each budgeted path whose slowest statement took longer than its budget, or whose
// statements were not read: data.md §9's budgets are database time, so an end-to-end figure
// cannot meet one.
func overBudget(paths []ViewsPath, budgets map[string]float64) []string {
	var over []string
	for _, path := range paths {
		budget, budgeted := budgets[path.Name]
		if !budgeted {
			continue
		}
		if len(path.Statements) == 0 {
			over = append(over, fmt.Sprintf("%s: no statement read against its budget of %.0f ms", path.Name, budget))
			continue
		}
		for _, statement := range path.Statements {
			if statement.SlowestMS > budget {
				over = append(over, fmt.Sprintf("%s: %.1f ms over its budget of %.0f ms: %s", path.Name,
					statement.SlowestMS, budget, statement.Query))
			}
		}
	}
	return over
}

// seedModulesOn stores, before 0460, Workflows, Planning, Goals and the desk on at every workspace
// and hub, so the backfill writes their options everywhere; and gives the largest workspace
// optionsWideHubs hubs, each storing Workflows on and every second one Own levels ON.
func seedModulesOn(ctx context.Context, container *tcpostgres.PostgresContainer, at levelsPlace) error {
	if err := psql(ctx, container, oneLine(`INSERT INTO container
		SELECT (jsonb_populate_record(NULL::container, to_jsonb(c) || jsonb_build_object(
		  'id', gen_random_uuid(), 'name', 'Hub ' || n, 'order_key', 'h' || lpad(n::text, 5, '0'),
		  'handle', NULL, 'key_prefix', NULL))).*
		FROM container c CROSS JOIN generate_series(1, `+strconv.Itoa(optionsWideHubs)+` - 1) n
		WHERE c.id = '`+at.hub+`'`)); err != nil {
		return err
	}
	modules := `(VALUES ('module.workflows'), ('module.planning'), ('module.goals'), ('module.service_desk')) m(key)`
	if err := psql(ctx, container, oneLine(`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, updated_at)
		SELECT gen_random_uuid(), t.id, 'WORKSPACE', t.id, m.key, 'true', now() FROM tenant t CROSS JOIN `+modules+`
		ON CONFLICT DO NOTHING`)); err != nil {
		return err
	}
	if err := psql(ctx, container, oneLine(`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, updated_at)
		SELECT gen_random_uuid(), c.tenant_id, 'HUB', c.id, m.key, 'true', now() FROM container c CROSS JOIN `+modules+`
		WHERE c.type = 'HUB' ON CONFLICT DO NOTHING`)); err != nil {
		return err
	}
	return psql(ctx, container, oneLine(`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, updated_at)
		SELECT gen_random_uuid(), c.tenant_id, 'HUB', c.id, 'module.workflows.own_levels', '"ON"', now()
		FROM (SELECT id, tenant_id, row_number() OVER (ORDER BY id) n FROM container
		  WHERE type = 'HUB' AND tenant_id = '`+at.tenant+`') c
		WHERE c.n % 2 = 0 ON CONFLICT DO NOTHING`))
}

// walkSwitches walks the workspace from a null cursor to its end at the browser's page size and
// times the pages carrying switches' records apart.
func walkSwitches(ctx context.Context, t *testing.T, baseURL, token string) OptionsWalk {
	t.Helper()
	var run OptionsWalk
	device := newDevice(t)
	var cursor *string
	var all, settings, containers []int64
	for ctx.Err() == nil {
		at := time.Now()
		response, err := syncPost(ctx, baseURL, token, "/api/v1/sync:pull",
			map[string]any{"device_id": device, "platform": "load", "cursor": cursor, "limit": syncPageSize})
		if err != nil {
			t.Errorf("page %d: %v", run.Pages+1, err)
			break
		}
		raw, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		took := time.Since(at).Milliseconds()
		run.Pages++
		if err != nil || response.StatusCode != http.StatusOK {
			t.Errorf("page %d answered %d: %s", run.Pages, response.StatusCode, raw)
			break
		}
		var page struct {
			Changes []struct {
				Entity string `json:"entity"`
			} `json:"changes"`
			Cursor  string `json:"cursor"`
			HasMore bool   `json:"has_more"`
		}
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Errorf("page %d: %v", run.Pages, err)
			break
		}
		all = append(all, took)
		run.Records += len(page.Changes)
		if slices.ContainsFunc(page.Changes, func(c struct {
			Entity string `json:"entity"`
		}) bool {
			return c.Entity == "container"
		}) {
			run.ContainerPages++
			containers = append(containers, took)
		}
		if n := len(slices.DeleteFunc(page.Changes, func(c struct {
			Entity string `json:"entity"`
		}) bool {
			return c.Entity != "setting"
		})); n > 0 {
			run.SettingPages++
			run.SettingRecords += n
			settings = append(settings, took)
		}
		if !page.HasMore {
			run.Ended = true
			break
		}
		cursor = &page.Cursor
	}
	run.PageLatency, run.SettingLatency = harness.Percentiles(all), harness.Percentiles(settings)
	run.ContainerLatency = harness.Percentiles(containers)
	return run
}

// walkExplainAfter is the threshold past which a statement of the second walk is logged: only the
// slow ones, so the log stays small over every page.
const walkExplainAfter = "20"

// walkStatements walks the workspace a second time through a server of its own, whose sessions log
// every statement slower than walkExplainAfter, and answers them.
func walkStatements(ctx context.Context, t *testing.T, container *tcpostgres.PostgresContainer, appDSN, token string) ([]ViewsStatement, error) {
	if err := psql(ctx, container, "ALTER ROLE hubtask_app SET auto_explain.log_min_duration = "+walkExplainAfter); err != nil {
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
	if err := marker("walk"); err != nil {
		return nil, err
	}
	walkSwitches(ctx, t, baseURL, token)
	if err := marker("end"); err != nil {
		return nil, err
	}
	logs, err := container.Logs(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = logs.Close() }()
	plans, err := splitStatements(logs)
	return plans["walk"], err
}

// data.md §9: a path whose slowest statement exceeds its budget fails the run, as does one whose
// statements were not read; a path without a budget asks nothing.
func TestAnOptionsPathOverItsBudgetIsReported(t *testing.T) {
	path := func(name string, slowest ...float64) ViewsPath {
		p := ViewsPath{CapacityPath: CapacityPath{Name: name}}
		for _, ms := range slowest {
			p.Statements = append(p.Statements, ViewsStatement{Query: "SELECT", Runs: 5, SlowestMS: ms})
		}
		return p
	}
	budgets := map[string]float64{"hubs_using": 20, "option_reach_own_levels": 100, "option_reach_approvals": 100}
	over := overBudget([]ViewsPath{
		path("hubs_using", 0.2, 20.5), path("option_reach_own_levels", 0.6, 99), path("option_reach_approvals"),
		path("set_option_hub", 400),
	}, budgets)
	if len(over) != 2 {
		t.Fatalf("reported %q, want hubs_using over its budget and option_reach_approvals unread", over)
	}
}
