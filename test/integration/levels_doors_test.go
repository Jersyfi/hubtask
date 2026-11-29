// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/text"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/presentation/mcp"
)

// levelsDoorsCatalogueFor wires the levels and the entries behind the option gate, with the real
// module settings: Own levels is judged as the server judges it.
func levelsDoorsCatalogueFor(ctx context.Context, t *testing.T) *usecase.Registry {
	t.Helper()
	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	fixed := portclock.Fixed(created)
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	hybrid, err := clockadapter.NewHybridClock(fixed, "server-integration")
	if err != nil {
		t.Fatalf("building the clock: %v", err)
	}
	sink := postgres.NewAuditSink(ids)
	profiles := postgres.NewCapabilityProfileRepository()
	journal := work.ActivityJournal{Entries: historyRepo(), IDs: ids}
	outbox, changes := postgres.NewOutbox(jobQueue(t)), postgres.NewChangeLog()
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork, Audit: sink, Clock: fixed,
	}
	modules := settingservice.Modules{
		Settings: postgres.SettingRepository{}, Containers: containerRepo(), Authorizer: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids,
		Epochs: postgres.NewEpochRepository(), Hold: postgres.NewConfigRepository(), Changes: changes, HLC: hybrid,
	}
	levels := levelservice.Registry{
		Levels: postgres.NewLevelRepository(), Authorizer: authorizer, Visibility: authorizer, Hubs: containerRepo(),
		Changes: changes, Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		Text: text.Composing{}, Floor: floorAt(true), GateMigration: 451, Options: modules,
		Settings: postgres.SettingRepository{},
	}
	resolver := work.StructureResolver{
		Containers: containerRepo(), Structures: postgres.NewStructureRepository(), Profiles: profiles,
		Levels: postgres.NewLevelRepository(),
	}
	gate := work.EntryGate{Structure: resolver, Types: itemRepo(),
		Release: work.LadderGate{Options: modules, Floor: floorAt(true), GateMigration: 451}}
	registry, err := usecase.NewRegistry(settingservice.ModuleGate{Modules: modules, Items: itemRepo()}.Wrap(nil),
		levelservice.ListLevels{Registry: levels}.Descriptor(),
		levelservice.CreateLevel{Registry: levels}.Descriptor(),
		work.CreateWorkItem{
			Structure: resolver, Gate: gate, Items: itemRepo(), Containers: containerRepo(), Profiles: profiles,
			EntryTypes: postgres.NewEntryTypeRepository(),
			Authorizer: authorizer, Ownership: authorizer, Events: outbox, Changes: changes,
			Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		}.Descriptor(),
		work.GetWorkItem{
			Items: itemRepo(), ItemLabels: postgres.NewItemLabelRepository(), Containers: containerRepo(),
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

// levelsWorkspace is a workspace of its own - the levels bound is the workspace's, and the shared
// tenants hold the other tests' levels - with an owner, one hub and one collection, and Workflows
// on. It answers the tenant, the owner as a signed-in person, the hub and the collection.
func levelsWorkspace(ctx context.Context, t *testing.T) (shared.ID, appshared.ActorContext, shared.ID, shared.ID) {
	t.Helper()
	tenant, owner, grant, hub, collection := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	admin := adminPool(ctx, t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Levels')`, []any{tenant.String(), "levels-" + tenant.String()[24:]}},
		{`INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Owner')`, []any{owner.String(), tenant.String()}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, role) VALUES ($1, $2, $3, 'TENANT', 'OWNER')`,
			[]any{grant.String(), tenant.String(), owner.String()}},
		{`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, updated_at)
		  VALUES (gen_random_uuid(), $1, 'WORKSPACE', $1, 'module.workflows', 'true', now())`, []any{tenant.String()}},
	} {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the workspace: %v", err)
		}
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := containerRepo().Insert(ctx, containerIn(tenant, owner, hub, freshName(t), "a0")); err != nil {
			return err
		}
		c := containerIn(tenant, owner, collection, freshName(t), "a0")
		c.Type, c.ParentID = domain.ContainerCollection, hub
		_, err := containerRepo().Insert(ctx, c)
		return err
	}); err != nil {
		t.Fatalf("seeding the hub: %v", err)
	}
	actor := levelWriter(tenant, owner)
	actor.Scopes = append(actor.Scopes, "workspace:manage")
	return tenant, actor, hub, collection
}

// mcpCall calls one tool over JSON-RPC as the actor and answers the raw result.
func mcpCall(ctx context.Context, t *testing.T, registry *usecase.Registry, actor appshared.ActorContext, tool string, arguments map[string]any) (bool, map[string]any, string) {
	t.Helper()
	encoded, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": tool, "arguments": arguments},
	})
	if err != nil {
		t.Fatalf("encoding the call: %v", err)
	}
	server := mcp.Server{Catalogue: registry, Name: "hubtask", Version: "test"}
	request := httptest.NewRequestWithContext(appshared.ContextWithActor(ctx, actor), http.MethodPost, mcp.Path, strings.NewReader(string(encoded)))
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	var answer struct {
		Result struct {
			IsError    bool           `json:"isError"`
			Structured map[string]any `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatalf("decoding the %s answer: %v %s", tool, err, recorder.Body)
	}
	return answer.Result.IsError, answer.Result.Structured, recorder.Body.String()
}

// levelKeysOf reads the keys of a levels list in rank order.
func levelKeysOf(t *testing.T, data any) []string {
	t.Helper()
	rows, _ := data.([]any)
	keys := make([]string, 0, len(rows))
	for _, raw := range rows {
		row, _ := raw.(map[string]any)
		keys = append(keys, row["key"].(string))
	}
	return keys
}

// UC-WRK-47 checks 2, 10 and 12 and "where it ends" against the database, through REST and MCP:
// where Own levels is not in use a hub's level is refused module.option_off through both doors
// and nothing is written, the system levels listed alike; once it is, the level both doors make
// is listed alike by both, an entry made on it answers its level through both, and a create
// naming no level lands on the ladder's first standalone level. Check 14: the entry on the level
// of the workspace's own is made and kept without a type, as one on the system task is - neither
// stores a type, and both answer their shape's system type key, as every door answers an entry
// without a type of its own (premise 77). Another workspace neither lists
// the level nor places an entry on it.
func TestLevelsAnswerTheSameThroughEveryDoor(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	tenant, owner, hub, collection := levelsWorkspace(ctx, t)
	registry := levelsDoorsCatalogueFor(ctx, t)
	suffix := strings.ReplaceAll(freshID(t).String(), "-", "")[20:]
	epic, saga := "epic_"+suffix, "saga_"+suffix
	create := func(key string) string {
		return `{"key":"` + key + `","shape":"TASK","name":"Epic","icon":"flag","hub_id":"` + hub.String() +
			`","children":["task"],"standalone":true,"position":0}`
	}
	listed := func(rest bool) []string {
		t.Helper()
		if rest {
			answer := overRESTAs(ctx, t, registry, owner, http.MethodGet, "/levels?hub_id="+hub.String(), "")
			var page struct {
				Data           []any
				ReleaseWaiting *bool `json:"release_waiting"`
			}
			if answer.Code != http.StatusOK || json.Unmarshal(answer.Body.Bytes(), &page) != nil {
				t.Fatalf("listLevels answered %d: %s", answer.Code, answer.Body)
			}
			if page.ReleaseWaiting == nil || *page.ReleaseWaiting {
				t.Errorf("a new installation's list says own levels wait: %s", answer.Body)
			}
			return levelKeysOf(t, page.Data)
		}
		failed, out, body := mcpCall(ctx, t, registry, owner, "list_levels", map[string]any{"hub_id": hub.String()})
		if failed {
			t.Fatalf("list_levels failed: %s", body)
		}
		return levelKeysOf(t, out["data"])
	}

	refused := overRESTAs(ctx, t, registry, owner, http.MethodPost, "/levels", create(epic))
	if refused.Code != http.StatusForbidden || problemOf(t, refused).DetailCode != "module.option_off" {
		t.Errorf("a hub's level without Own levels answered %d over REST: %s", refused.Code, refused.Body)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(create(saga)), &args); err != nil {
		t.Fatal(err)
	}
	if failed, _, body := mcpCall(ctx, t, registry, owner, "create_level", args); !failed || !strings.Contains(body, "module.option_off") {
		t.Errorf("a hub's level without Own levels over MCP: %s", body)
	}
	system := []string{"task", "work_package", "activity"}
	for _, rest := range []bool{true, false} {
		if got := listed(rest); strings.Join(got, ",") != strings.Join(system, ",") {
			t.Errorf("with Own levels off (REST %v) the levels are %v", rest, got)
		}
	}

	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, updated_at)
		VALUES (gen_random_uuid(), $1, 'WORKSPACE', $1, 'module.workflows.own_levels', '"ON"', now())`, tenant.String()); err != nil {
		t.Fatalf("switching Own levels on: %v", err)
	}
	if made := overRESTAs(ctx, t, registry, owner, http.MethodPost, "/levels", create(epic)); made.Code != http.StatusCreated && made.Code != http.StatusOK {
		t.Fatalf("createLevel answered %d: %s", made.Code, made.Body)
	}
	if failed, _, body := mcpCall(ctx, t, registry, owner, "create_level", args); failed {
		t.Fatalf("create_level failed: %s", body)
	}
	viaREST, viaMCP := listed(true), listed(false)
	if strings.Join(viaREST, ",") != strings.Join(viaMCP, ",") || len(viaREST) != 5 || viaREST[0] != saga || viaREST[1] != epic {
		t.Errorf("the doors list %v over REST and %v over MCP", viaREST, viaMCP)
	}

	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		found, err := containerRepo().Find(ctx, collection)
		if err != nil {
			return err
		}
		found.Structure.Values.Levels = []domain.Level{
			{Type: domain.ItemTask, Key: epic, Children: []string{"task"}, Standalone: true},
			{Type: domain.ItemTask, Key: "task", Children: []string{"work_package", "activity"}, Standalone: true, Board: true},
			{Type: domain.ItemWorkPackage, Key: "work_package", Children: []string{"activity"}},
			{Type: domain.ItemActivity, Key: "activity", Children: []string{}},
		}
		return postgres.NewStructureRepository().SetContainerStructure(ctx, found, found.Version)
	}); err != nil {
		t.Fatalf("laddering the collection: %v", err)
	}
	onEpic := overRESTAs(ctx, t, registry, owner, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+collection.String()+`","level":"`+epic+`","title":"On the epic"}`)
	id := createdID(t, onEpic.Body.String())
	read := overRESTAs(ctx, t, registry, owner, http.MethodGet, "/items/"+id, "")
	failed, item, body := mcpCall(ctx, t, registry, owner, "get_work_item", map[string]any{"item_id": id})
	if failed || !strings.Contains(read.Body.String(), `"level":"`+epic+`"`) || item["level"] != epic {
		t.Errorf("the entry's level over REST %s and over MCP %s", read.Body, body)
	}
	onTask := overRESTAs(ctx, t, registry, owner, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+collection.String()+`","level":"task","title":"On the task"}`)
	taskID := createdID(t, onTask.Body.String())
	for _, made := range []struct{ id, body string }{{id, read.Body.String()}, {taskID, onTask.Body.String()}} {
		var stored *string
		if err := adminPool(ctx, t).QueryRow(ctx, `SELECT entry_type FROM work_item WHERE id = $1`, made.id).Scan(&stored); err != nil {
			t.Fatal(err)
		}
		if stored != nil || !strings.Contains(made.body, `"entry_type":"task"`) {
			t.Errorf("an entry made without a type stores %v and answers %s", stored, made.body)
		}
	}
	failed, plain, body := mcpCall(ctx, t, registry, owner, "create_work_item",
		map[string]any{"type": "TASK", "collection_id": collection.String(), "title": "No level named"})
	if failed || plain["level"] != epic {
		t.Errorf("a create naming no level landed on %v: %s", plain["level"], body)
	}

	other := levelWriter(tenantB, authorB)
	other.Scopes = append(other.Scopes, "workspace:manage")
	elsewhere := overRESTAs(ctx, t, registry, other, http.MethodGet, "/levels", "")
	if strings.Contains(elsewhere.Body.String(), epic) {
		t.Errorf("another workspace lists the level: %s", elsewhere.Body)
	}
	home := collectionFor(ctx, t, tenantB, authorB)
	stolen := overRESTAs(ctx, t, registry, other, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+home.String()+`","level":"`+epic+`","title":"x"}`)
	if stolen.Code < 400 || problemOf(t, stolen).DetailCode != "items.level_unknown" {
		t.Errorf("another workspace placed an entry on the level: %d %s", stolen.Code, stolen.Body)
	}
}

// laterCatalogue hands a drop its entry's own operations: the registry the drop itself stands in.
type laterCatalogue struct{ registry *usecase.Registry }

func (c *laterCatalogue) Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	return c.registry.Invoke(ctx, name, actor, in)
}

// levelsQueryCatalogueFor wires queryItems with the readable collections, the heads, the rollup
// and the expansions, and dropItemOnGroup with the completion and the read it hands on to, all on
// the real adapters.
func levelsQueryCatalogueFor(ctx context.Context, t *testing.T) *usecase.Registry {
	t.Helper()
	queries := parentQueries(ctx, t)
	queries.Fields = postgres.NewCustomFieldRepository()
	queries.Parts.Figures = itemRepo()
	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	fixed := portclock.Fixed(created)
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	hybrid, err := clockadapter.NewHybridClock(fixed, "server-integration")
	if err != nil {
		t.Fatalf("building the clock: %v", err)
	}
	sink := postgres.NewAuditSink(ids)
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork, Audit: sink, Clock: fixed,
	}
	completion := work.CompletionWriter{
		Items: itemRepo(), Containers: containerRepo(), Profiles: postgres.NewCapabilityProfileRepository(),
		Authorizer: authorizer, Events: postgres.NewOutbox(jobQueue(t)), Changes: postgres.NewChangeLog(),
		Audit: sink, Activity: work.ActivityJournal{Entries: historyRepo(), IDs: ids}, UnitOfWork: unitOfWork,
		Clock: fixed, IDs: ids, HLC: hybrid,
	}
	later := &laterCatalogue{}
	registry, err := usecase.NewRegistry(nil,
		queries.Descriptor(),
		work.GetWorkItem{
			Items: itemRepo(), ItemLabels: postgres.NewItemLabelRepository(), Containers: containerRepo(),
			Authorizer: authorizer, UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.CompleteWorkItem{Completion: completion}.Descriptor(),
		work.ReopenWorkItem{Completion: completion}.Descriptor(),
		work.DropItemOnGroup{
			Items: itemRepo(), Containers: containerRepo(), Fields: postgres.NewCustomFieldRepository(),
			Operations: later, Authorizer: authorizer, Audit: sink, UnitOfWork: unitOfWork, Clock: fixed,
		}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	later.registry = registry
	return registry
}

// doorAnswer is what one door answered: the status, or for MCP whether it failed, the detail code
// of a refusal, and the answer decoded as JSON.
type doorAnswer struct {
	failed bool
	detail string
	body   map[string]any
	raw    string
}

// overBothDoors sends one operation through REST and through MCP as the actor.
func overBothDoors(
	ctx context.Context, t *testing.T, registry *usecase.Registry, actor appshared.ActorContext,
	method, path, body, tool string, arguments map[string]any,
) (doorAnswer, doorAnswer) {
	t.Helper()
	answer := overRESTAs(ctx, t, registry, actor, method, path, body)
	rest := doorAnswer{failed: answer.Code >= 400, raw: answer.Body.String()}
	if rest.failed {
		rest.detail = problemOf(t, answer).DetailCode
	} else if err := json.Unmarshal(answer.Body.Bytes(), &rest.body); err != nil {
		t.Fatalf("decoding the REST answer of %s: %v %s", path, err, answer.Body)
	}
	failed, structured, raw := mcpCall(ctx, t, registry, actor, tool, arguments)
	viaMCP := doorAnswer{failed: failed, body: structured, raw: raw}
	if failed {
		viaMCP.detail = toolDetail(raw)
	}
	return rest, viaMCP
}

// toolDetail finds the detail code an MCP refusal carries.
func toolDetail(raw string) string {
	var answer struct {
		Result struct {
			Structured map[string]any `json:"structuredContent"`
			Content    []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"result"`
	}
	if json.Unmarshal([]byte(raw), &answer) != nil {
		return ""
	}
	for _, key := range []string{"detail_code", "code"} {
		if code, ok := answer.Result.Structured[key].(string); ok {
			return code
		}
	}
	for _, content := range answer.Result.Content {
		var problem map[string]any
		if json.Unmarshal([]byte(content.Text), &problem) == nil {
			if code, ok := problem["detail_code"].(string); ok {
				return code
			}
		}
	}
	return ""
}

// queryShape is a query's answer reduced to what both doors must agree on: each row with its
// match, parent in another place, progress and rollup, each group with its key, head and rows, the
// ancestors, and whether more groups follow.
func queryShape(body map[string]any) string {
	var b strings.Builder
	row := func(raw any) string {
		r, _ := raw.(map[string]any)
		parts := []string{fmt.Sprint(r["id"])}
		if matched, held := r["matched"]; held {
			parts = append(parts, fmt.Sprintf("matched=%v", matched))
		}
		if ref, held := r["part_of"].(map[string]any); held {
			parts = append(parts, fmt.Sprintf("part_of=%v/%v", ref["available"], ref["id"]))
		}
		if p, held := r["progress"].(map[string]any); held {
			parts = append(parts, fmt.Sprintf("progress=%v/%v", p["done"], p["total"]))
		}
		if rollup, held := r["rollup"]; held {
			parts = append(parts, fmt.Sprintf("rollup=%v", rollup))
		}
		return strings.Join(parts, " ")
	}
	rows := func(raw any) []string {
		list, _ := raw.([]any)
		out := make([]string, 0, len(list))
		for _, each := range list {
			out = append(out, row(each))
		}
		return out
	}
	fmt.Fprintf(&b, "data %v\n", rows(body["data"]))
	if groups, held := body["groups"].([]any); held {
		for _, raw := range groups {
			g, _ := raw.(map[string]any)
			head, _ := g["head"].(map[string]any)
			headText := ""
			if head != nil {
				p, _ := head["progress"].(map[string]any)
				headText = fmt.Sprintf("%v %v %v/%v", head["id"], head["title"], p["done"], p["total"])
			}
			fmt.Fprintf(&b, "group %v [%s] %v\n", g["key"], headText, rows(g["data"]))
		}
	}
	if ancestors, held := body["ancestors"]; held {
		fmt.Fprintf(&b, "ancestors %v\n", rows(ancestors))
	}
	if page, held := body["groups_page"].(map[string]any); held {
		fmt.Fprintf(&b, "more groups %v\n", page["has_more"])
	}
	return b.String()
}

// sameQuery asks one query through both doors and answers its shape, failing where they differ.
func sameQuery(
	ctx context.Context, t *testing.T, registry *usecase.Registry, actor appshared.ActorContext,
	name, body string,
) (string, map[string]any, map[string]any) {
	t.Helper()
	var request map[string]any
	if err := json.Unmarshal([]byte(body), &request); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	arguments := map[string]any{}
	for key, value := range request {
		switch key {
		case "scope":
			for k, v := range value.(map[string]any) {
				arguments[map[string]string{"container_id": "scope_container_id", "item_id": "scope_item_id"}[k]] = v
			}
		case "expand":
			for _, each := range value.([]any) {
				arguments["expand_"+each.(string)] = true
			}
		default:
			arguments[key] = value
		}
	}
	rest, viaMCP := overBothDoors(ctx, t, registry, actor, http.MethodPost, "/items:query", body, "query_items", arguments)
	if rest.failed || viaMCP.failed {
		t.Fatalf("%s: REST %s, MCP %s", name, rest.raw, viaMCP.raw)
	}
	viaREST, viaTool := queryShape(rest.body), queryShape(viaMCP.body)
	if viaREST != viaTool {
		t.Errorf("%s: REST answers\n%s\nMCP answers\n%s", name, viaREST, viaTool)
	}
	return viaREST, rest.body, viaMCP.body
}

// UC-WRK-47, UC-WRK-48 and UC-WRK-49 against the database, through REST and MCP: the query's
// level, parent, parent.any and ancestor leaves, the groupings by parent and by ancestor with
// their heads, with_ancestors, a rollup and the two expansions answer alike through both doors.
// A reader without the parent's collection reads the group UNAVAILABLE and the parent without its
// id through both; another workspace is refused alike.
func TestTheLevelsQueryAnswersTheSameThroughRESTAndMCP(t *testing.T) {
	ctx := context.Background()
	seeded := seedReadersOfAParent(ctx, t, partOfCatalogueFor(ctx, t))
	childrenOf(ctx, t, seeded.home, seeded.epic, 2)
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE work_item SET due_at = $2 WHERE parent_id = $1`,
		seeded.epic, created.AddDate(0, 0, 3)); err != nil {
		t.Fatalf("dating the children: %v", err)
	}
	var level string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT level FROM work_item WHERE id = $1`, seeded.epic).Scan(&level); err != nil {
		t.Fatalf("reading the epic's level: %v", err)
	}
	registry := levelsQueryCatalogueFor(ctx, t)
	owner, reader := levelWriter(tenantB, authorB), levelWriter(tenantB, seeded.reader)
	home, away, epic := `{"container_id":"`+seeded.home.String()+`"}`, `{"container_id":"`+seeded.away.String()+`"}`, seeded.epic

	shape, _, _ := sameQuery(ctx, t, registry, owner, "level",
		`{"scope":`+home+`,"filter":{"field":"level","op":"EQ","value":"`+level+`"}}`)
	if shape != "data ["+epic+"]\n" {
		t.Errorf("the level answers %s", shape)
	}
	children, body, _ := sameQuery(ctx, t, registry, owner, "parent",
		`{"scope":`+home+`,"filter":{"field":"parent","op":"EQ","value":"`+epic+`"}}`)
	rows, _ := body["data"].([]any)
	if len(rows) != 2 {
		t.Fatalf("the parent answers %s", children)
	}
	if shape, _, _ := sameQuery(ctx, t, registry, owner, "ancestor",
		`{"scope":`+home+`,"filter":{"field":"ancestor.`+level+`","op":"EQ","value":"`+epic+`"}}`); shape != children {
		t.Errorf("the ancestor answers %s, the parent %s", shape, children)
	}
	if shape, _, _ := sameQuery(ctx, t, registry, owner, "parent.any",
		`{"scope":`+away+`,"q":"parent.any: `+epic+`"}`); shape != "data ["+seeded.task+"]\n" {
		t.Errorf("parent.any answers %s", shape)
	}
	if shape, _, _ := sameQuery(ctx, t, registry, reader, "parent.any for a reader without the parent",
		`{"scope":`+away+`,"q":"parent.any: `+epic+`"}`); shape != "data []\n" {
		t.Errorf("parent.any answers a reader without the parent %s", shape)
	}

	for _, field := range []string{"parent", "ancestor." + level} {
		group := `{"scope":` + away + `,"group_by":{"field":"` + field + `","limit_per_group":50}}`
		shape, _, _ := sameQuery(ctx, t, registry, owner, field+" grouping", group)
		if !strings.Contains(shape, "group "+epic+" ["+epic+" Secret epic 1/3] ["+seeded.task) {
			t.Errorf("grouped by %s the owner reads %s", field, shape)
		}
		hidden, rest, viaMCP := sameQuery(ctx, t, registry, reader, field+" grouping for a reader without the parent", group)
		if !strings.Contains(hidden, "group "+view.GroupUnavailable+" [] ["+seeded.task) || strings.Contains(hidden, epic) {
			t.Errorf("grouped by %s a reader without the parent reads %s", field, hidden)
		}
		for _, answer := range []map[string]any{rest, viaMCP} {
			if text := fmt.Sprint(answer); strings.Contains(text, epic) || strings.Contains(text, "Secret epic") {
				t.Errorf("the parent reached the reader: %s", text)
			}
		}
	}

	shape, _, _ = sameQuery(ctx, t, registry, owner, "with_ancestors",
		`{"scope":`+home+`,"filter":{"field":"parent","op":"EQ","value":"`+epic+`"},"with_ancestors":true}`)
	if !strings.HasPrefix(shape, "data ["+epic+" matched=false ") || strings.Count(shape, "matched=true") != 2 {
		t.Errorf("with_ancestors answers %s", shape)
	}
	shape, _, _ = sameQuery(ctx, t, registry, owner, "rollup",
		`{"scope":`+home+`,"filter":{"field":"level","op":"EQ","value":"`+level+`"},"rollup":[{"function":"MAX","field":"due_at"}]}`)
	if !strings.Contains(shape, "rollup=map[MAX:due_at:") || strings.Contains(shape, "MAX:due_at:<nil>") {
		t.Errorf("the rollup answers %s", shape)
	}
	expand := `{"scope":` + away + `,"expand":["progress","part_of"]}`
	if shape, _, _ := sameQuery(ctx, t, registry, owner, "expand", expand); !strings.Contains(shape, seeded.task+" part_of=true/"+epic+" progress=0/0") {
		t.Errorf("expanded the owner reads %s", shape)
	}
	if shape, _, _ := sameQuery(ctx, t, registry, reader, "expand for a reader without the parent", expand); !strings.Contains(shape, seeded.task+" part_of=false/<nil>") {
		t.Errorf("expanded a reader without the parent reads %s", shape)
	}

	stranger := levelWriter(tenantA, authorA)
	rest, viaMCP := overBothDoors(ctx, t, registry, stranger, http.MethodPost, "/items:query", `{"scope":`+home+`}`,
		"query_items", map[string]any{"scope_container_id": seeded.home.String()})
	if !rest.failed || !viaMCP.failed || rest.detail != viaMCP.detail || rest.detail != "query.scope_not_found" {
		t.Errorf("another workspace's query: REST %s, MCP %s", rest.raw, viaMCP.raw)
	}
}

// Contract §5 through REST and MCP: grouped by parent, the first page holds MaxGroups groups and
// a groups_cursor, and the second page asked with it through either door holds the same groups.
func TestTheGroupsPageAlikeThroughRESTAndMCP(t *testing.T) {
	ctx := context.Background()
	// A workspace of its own: 402 entries in the shared tenants would push other tests' walks
	// past their bounds.
	tenant, owner, _, collection := levelsWorkspace(ctx, t)
	author := owner.AccountID
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for i := range view.MaxGroups + 1 {
			parentID, childID := freshID(t), freshID(t)
			parent := taskIn(tenant, author, collection, parentID, freshName(t), fmt.Sprintf("a%03d", i))
			child := taskIn(tenant, author, collection, childID, freshName(t), "a0")
			child.ParentID, child.Path, child.Depth = parentID, parent.ChildPath(childID), 2
			for _, item := range []domain.WorkItem{parent, child} {
				if _, err := itemRepo().Insert(ctx, item); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	registry := levelsQueryCatalogueFor(ctx, t)
	scope := `{"container_id":"` + collection.String() + `"}`
	first, rest, viaMCP := sameQuery(ctx, t, registry, owner, "first page",
		`{"scope":`+scope+`,"group_by":{"field":"parent","limit_per_group":5}}`)
	groups, _ := rest["groups"].([]any)
	page, _ := rest["groups_page"].(map[string]any)
	cursor, _ := page["next_cursor"].(string)
	if len(groups) != view.MaxGroups || cursor == "" || !strings.Contains(first, "more groups true") {
		t.Fatalf("the first page holds %d groups and the walk %v", len(groups), page)
	}
	if tool, _ := viaMCP["groups_page"].(map[string]any); tool["next_cursor"] == nil {
		t.Errorf("MCP answers no cursor: %v", tool)
	}
	second, _, _ := sameQuery(ctx, t, registry, owner, "second page",
		`{"scope":`+scope+`,"group_by":{"field":"parent","limit_per_group":5,"groups_cursor":"`+cursor+`"}}`)
	if strings.Count(second, "group ") != 2 || !strings.Contains(second, "group <nil>") {
		t.Errorf("the second page holds %s", second)
	}
}

// completed reads an entry's completion as both doors answer it.
func completed(entry map[string]any) bool {
	completion, _ := entry["completion"].(map[string]any)
	return completion["is_completed"] == true
}

// D-15 through REST and MCP: an entry dropped on the done group is completed and one dropped on
// the open group reopened, each door answering the entry as it now stands; a reader of another
// collection is refused alike through both.
func TestADropOnAGroupAnswersTheSameThroughRESTAndMCP(t *testing.T) {
	ctx := context.Background()
	seeded := seedReadersOfAParent(ctx, t, partOfCatalogueFor(ctx, t))
	childrenOf(ctx, t, seeded.home, seeded.epic, 2)
	registry := levelsQueryCatalogueFor(ctx, t)
	owner, reader := levelWriter(tenantB, authorB), levelWriter(tenantB, seeded.reader)
	_, body, _ := sameQuery(ctx, t, registry, owner, "the children",
		`{"scope":{"container_id":"`+seeded.home.String()+`"},"filter":{"field":"parent","op":"EQ","value":"`+seeded.epic+`"}}`)
	var open, done string
	for _, raw := range body["data"].([]any) {
		row := raw.(map[string]any)
		if completed(row) {
			done = row["id"].(string)
		} else {
			open = row["id"].(string)
		}
	}
	if open == "" || done == "" {
		t.Fatalf("the children are %v", body["data"])
	}
	// Each door drops its own entry onto the other group and back, and answers it as it stands.
	drop := func(rest bool, id, from, to string) doorAnswer {
		if rest {
			response := overRESTAs(ctx, t, registry, owner, http.MethodPost, "/items/"+id+":drop-on-group",
				`{"field":"is_completed","from":"`+from+`","to":"`+to+`"}`)
			answer := doorAnswer{failed: response.Code >= 400, raw: response.Body.String()}
			if !answer.failed && json.Unmarshal(response.Body.Bytes(), &answer.body) != nil {
				t.Fatalf("decoding %s", answer.raw)
			}
			return answer
		}
		failed, structured, raw := mcpCall(ctx, t, registry, owner, "drop_item_on_group",
			map[string]any{"item_id": id, "field": "is_completed", "from": from, "to": to})
		return doorAnswer{failed: failed, body: structured, raw: raw}
	}
	for _, entry := range []struct {
		rest     bool
		id       string
		done     bool
		from, to string
	}{{true, open, false, "false", "true"}, {false, done, true, "true", "false"}} {
		there := drop(entry.rest, entry.id, entry.from, entry.to)
		back := drop(entry.rest, entry.id, entry.to, entry.from)
		if there.failed || back.failed || there.body["id"] != entry.id || completed(there.body) == entry.done ||
			completed(back.body) != entry.done {
			t.Errorf("REST %v: dropped there %s, back %s", entry.rest, there.raw, back.raw)
		}
	}

	rest, viaMCP := overBothDoors(ctx, t, registry, reader, http.MethodPost, "/items/"+done+":drop-on-group",
		`{"field":"is_completed","from":"true","to":"false"}`,
		"drop_item_on_group", map[string]any{"item_id": done, "field": "is_completed", "from": "true", "to": "false"})
	if !rest.failed || !viaMCP.failed || rest.detail != viaMCP.detail {
		t.Errorf("a reader of another collection dropped: REST %s, MCP %s", rest.raw, viaMCP.raw)
	}
	if entry := findItem(ctx, t, tenantB, shared.MustParseID(done)); !entry.Completion.IsCompleted {
		t.Error("the refused drop reopened the entry")
	}
}

// Contract §6.2 through REST and MCP: columns added through one door are refused again through the
// other with board.columns_exist, removed through either, and refused again with board.no_columns.
func TestColumnsAnswerTheSameThroughRESTAndMCP(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	registry, _ := columnsCatalogue(ctx, t, 0)
	as := administrator(tenantA, authorA)
	for _, first := range []string{"REST", "MCP"} {
		_, collection := hubWithCollection(ctx, t, tenantA, authorA)
		seedOnBoard(ctx, t, tenantA, authorA, collection, shared.ID(""), true, "")
		path := "/containers/" + collection.String() + "/columns:"
		arguments := map[string]any{"collection_id": collection.String()}
		for _, step := range []struct{ suffix, tool, detail string }{
			{"add", "add_columns", ""}, {"add", "add_columns", "board.columns_exist"},
			{"remove", "remove_columns", ""}, {"remove", "remove_columns", "board.no_columns"},
		} {
			var answer doorAnswer
			if (first == "REST") == (step.detail == "") {
				response := overRESTAs(ctx, t, registry, as, http.MethodPost, path+step.suffix, "")
				answer = doorAnswer{failed: response.Code >= 400, raw: response.Body.String()}
				if answer.failed {
					answer.detail = problemOf(t, response).DetailCode
				}
			} else {
				failed, _, raw := mcpCall(ctx, t, registry, as, step.tool, arguments)
				answer = doorAnswer{failed: failed, raw: raw, detail: toolDetail(raw)}
			}
			if answer.failed != (step.detail != "") || (step.detail != "" && answer.detail != step.detail) {
				t.Errorf("%s first, %s: %s", first, step.tool, answer.raw)
			}
		}
		if len(liveColumns(ctx, t, tenantA, collection)) != 0 {
			t.Errorf("%s first: the columns stayed", first)
		}
	}
	stranger := administrator(tenantB, authorA)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	response := overRESTAs(ctx, t, registry, stranger, http.MethodPost, "/containers/"+collection.String()+"/columns:add", "")
	failed, _, raw := mcpCall(ctx, t, registry, stranger, "add_columns", map[string]any{"collection_id": collection.String()})
	if response.Code != http.StatusNotFound || !failed || toolDetail(raw) != problemOf(t, response).DetailCode {
		t.Errorf("another workspace added columns: REST %d %s, MCP %s", response.Code, response.Body, raw)
	}
	if len(liveColumns(ctx, t, tenantA, collection)) != 0 {
		t.Error("another workspace's request made columns")
	}
}
