// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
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
			var page struct{ Data []any }
			if answer.Code != http.StatusOK || json.Unmarshal(answer.Body.Bytes(), &page) != nil {
				t.Fatalf("listLevels answered %d: %s", answer.Code, answer.Body)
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
