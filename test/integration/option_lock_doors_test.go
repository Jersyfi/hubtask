// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	configservice "github.com/Jersyfi/hubtask/core/application/service/config"
	knowledgeservice "github.com/Jersyfi/hubtask/core/application/service/knowledge"
	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	syncservice "github.com/Jersyfi/hubtask/core/application/service/sync"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	syncdomain "github.com/Jersyfi/hubtask/core/domain/model/sync"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/infrastructure/automation"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// lockDoorsCatalogueFor wires, behind the option gate with the real module settings, the levels,
// the entries, a hub's pages, the configuration document and its template pages, so that every
// door below reaches the registry the server builds. The configuration desk reads the sections
// this catalogue does not hold as withheld, as for a reader who may not read them.
func lockDoorsCatalogueFor(ctx context.Context, t *testing.T) *usecase.Registry {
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
	changes := postgres.NewChangeLog()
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
	space := knowledgeservice.Space{
		Pages: postgres.NewPageRepository(), Containers: containerRepo(), Authorizer: authorizer, Reader: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, Text: text.Composing{}, Changes: changes, HLC: hybrid,
	}
	catalogue := &withheldElsewhere{}
	desk := configservice.Desk{
		Catalogue: catalogue, Store: postgres.NewConfigRepository(), TemplatePages: postgres.TemplatePageRepository{},
		Settings: postgres.SettingRepository{}, Authorizer: authorizer, Audit: sink, UnitOfWork: unitOfWork,
		Clock: fixed, IDs: ids, Floor: floorAt(true),
	}
	registry, err := usecase.NewRegistry(settingservice.ModuleGate{Modules: modules, Items: itemRepo()}.Wrap(nil),
		levelservice.ListLevels{Registry: levels}.Descriptor(),
		levelservice.CreateLevel{Registry: levels}.Descriptor(),
		work.CreateWorkItem{
			Structure: resolver, Gate: gate, Items: itemRepo(), Containers: containerRepo(), Profiles: profiles,
			EntryTypes: postgres.NewEntryTypeRepository(), Options: modules,
			Authorizer: authorizer, Ownership: authorizer, Events: postgres.NewOutbox(jobQueue(t)), Changes: changes,
			Audit: sink, Activity: work.ActivityJournal{Entries: historyRepo(), IDs: ids},
			UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		}.Descriptor(),
		work.GetContainer{
			Containers: containerRepo(), Authorizer: authorizer, UnitOfWork: unitOfWork, Structure: resolver,
		}.Descriptor(),
		knowledgeservice.CreatePage{Space: space}.Descriptor(),
		configservice.PlanConfig{Desk: desk}.Descriptor(),
		configservice.ApplyConfig{Desk: desk}.Descriptor(),
		configservice.AddHubTemplatePage{Desk: desk}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	catalogue.registry = registry
	return registry
}

// withheldElsewhere is the desk's catalogue: the registry, and a section whose list this test
// does not wire answered as one the reader may not read.
type withheldElsewhere struct{ registry *usecase.Registry }

func (c *withheldElsewhere) Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	if _, found := c.registry.Lookup(name); !found {
		return nil, shared.ErrForbidden.WithDetail("config.section_withheld")
	}
	return c.registry.Invoke(ctx, name, actor, in)
}

func (c *withheldElsewhere) Lookup(name string) (usecase.Descriptor, bool) {
	return c.registry.Lookup(name)
}

// UC-WRK-50 check 9 and security-performance.md §2 against PostgreSQL: where the workspace or its
// plan holds an option OFF, or the Wiki not allowed, an attempt to use it is refused through every
// door that can write - REST (and hubctl, which is REST), MCP, an automation action, a device's
// push, the configuration document's apply and a template's pages - and writes nothing. Own
// levels stands for the levels' doors, Types and forms for the push, whose writes name no level,
// and the Wiki's page tree for a template's subpages. The installation's level is not seeded here:
// its row would reach every other test's workspace.
func TestAnOptionHeldOffIsRefusedThroughEveryDoor(t *testing.T) {
	ctx := context.Background()
	registry := lockDoorsCatalogueFor(ctx, t)
	heldOff := []struct{ key, value string }{
		{"module.workflows.own_levels", `"OFF"`}, {"module.workflows.types_forms", `"OFF"`}, {"module.knowledge", "false"},
	}
	for _, above := range []string{"WORKSPACE", "PLAN"} {
		t.Run(above, func(t *testing.T) {
			tenant, owner, hub, collection := levelsWorkspace(ctx, t)
			owner.Scopes = append(owner.Scopes, "workspace:read", "containers:read", "config:plan", "config:apply")
			admin := adminPool(ctx, t)
			type statement struct {
				sql  string
				args []any
			}
			var holdOff []statement
			plan := freshID(t)
			if above == "PLAN" {
				holdOff = append(holdOff, statement{`INSERT INTO plan (id, name, display_name, created_at, updated_at) VALUES ($1, $2, 'Plan', now(), now())`,
					[]any{plan.String(), "lock-" + strings.ReplaceAll(plan.String(), "-", "")[:30]}})
			}
			for _, held := range heldOff {
				if above == "PLAN" {
					holdOff = append(holdOff, statement{`INSERT INTO plan_setting (plan_id, key, value, locked) VALUES ($1, $2, $3::jsonb, false)`,
						[]any{plan.String(), held.key, held.value}})
					continue
				}
				holdOff = append(holdOff, statement{`INSERT INTO setting_value (id, tenant_id, level, scope_id, key, value, updated_at)
				    VALUES (gen_random_uuid(), $1, 'WORKSPACE', $1, $2, $3::jsonb, now())`, []any{tenant.String(), held.key, held.value}})
			}
			if above == "PLAN" {
				holdOff = append(holdOff, statement{`UPDATE tenant SET plan_id = $1 WHERE id = $2`, []any{plan.String(), tenant.String()}})
			}
			for _, step := range holdOff {
				if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
					t.Fatalf("holding the option off: %v", err)
				}
			}
			level := func(key string) map[string]any {
				return map[string]any{"key": key, "shape": "TASK", "name": "Epic", "icon": "flag",
					"hub_id": hub.String(), "children": []any{"task"}, "standalone": true, "position": 0}
			}
			suffix := strings.ReplaceAll(freshID(t).String(), "-", "")[20:]
			refusedAs := func(err error, code string) bool {
				var refusal *shared.Error
				return errors.As(err, &refusal) && refusal.DetailCode == code
			}

			body, _ := json.Marshal(level("rest_" + suffix))
			answer := overRESTAs(ctx, t, registry, owner, http.MethodPost, "/levels", string(body))
			if answer.Code != http.StatusForbidden || problemOf(t, answer).DetailCode != module.OptionOffCode {
				t.Errorf("REST answered %d: %s", answer.Code, answer.Body)
			}
			if failed, _, raw := mcpCall(ctx, t, registry, owner, "create_level", level("mcp_"+suffix)); !failed ||
				!strings.Contains(raw, module.OptionOffCode) {
				t.Errorf("MCP answered %s", raw)
			}
			rule := owner
			rule.Kind = appshared.ActorAutomation
			if _, err := automation.NewActionDispatcher(registry).Dispatch(ctx, rule, automation.Action{
				Kind: "CREATE_LEVEL", Params: level("rule_" + suffix),
			}, nil); !refusedAs(err, module.OptionOffCode) {
				t.Errorf("the automation action answered %v, want %s", err, module.OptionOffCode)
			}

			// A device's push: an entry of the system type is applied, one naming a type of the
			// workspace's own is refused at its entry_type.
			push := syncservice.PushChanges{
				Stream: streamFor(ctx, t), IDs: clockadapter.NewUUIDv7(portclock.Fixed(created)),
				Devices: postgres.NewDeviceRepository(), Ops: postgres.NewSyncOpLog(),
				Tombstones: postgres.NewTombstoneRepository(), Catalogue: registry, Skew: 5 * time.Minute,
				Clocks: postgres.NewChangeLog(),
			}
			entry := func(fields map[string]any) syncservice.Mutation {
				payload := map[string]any{"type": "TASK", "collection_id": collection.String(), "title": "Pushed"}
				for k, v := range fields {
					payload[k] = v
				}
				return syncservice.Mutation{OpID: freshID(t), Kind: syncdomain.ItemCreate, ItemID: freshID(t), Payload: payload}
			}
			pushed, err := push.Push(ctx, owner, syncservice.PushRequest{DeviceID: freshID(t), Mutations: []syncservice.Mutation{
				entry(nil), entry(map[string]any{"entry_type": "incident"}),
			}})
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			if pushed.Results[0].Result != syncdomain.Applied {
				t.Errorf("the push of a plain entry answered %+v %+v", pushed.Results[0], pushed.Results[0].Error)
			}
			if refused := pushed.Results[1]; refused.Result != syncdomain.Rejected || refused.Error == nil ||
				refused.Error.MessageCode != module.OptionOffCode {
				t.Errorf("the push naming an own type answered %+v %+v, want %s", refused, refused.Error, module.OptionOffCode)
			}

			// The configuration document: the plan is made, its apply refused by the level's own use case.
			document := map[string]any{"levels": map[string]any{"config_" + suffix: map[string]any{
				"shape": "TASK", "name": "Epic", "icon": "flag", "position": 0, "children": []any{"task"}, "standalone": true,
			}}}
			planned, err := registry.Invoke(ctx, configservice.PlanConfigName, owner, usecase.Input{"document": document})
			if err != nil || planned["plan_hash"] == nil {
				t.Fatalf("planning the document: %v %v", planned, err)
			}
			if _, err := registry.Invoke(ctx, configservice.ApplyConfigName, owner, usecase.Input{
				"document": document, "plan_hash": planned["plan_hash"], "acknowledge": true,
			}); !refusedAs(err, module.OptionOffCode) {
				t.Errorf("the configuration apply answered %v, want %s", err, module.OptionOffCode)
			}

			// A template's pages: a page alone is a note, the base; its subpages are the Wiki's tree.
			if _, err := registry.Invoke(ctx, configservice.AddHubTemplatePageName, owner, usecase.Input{
				"hub_id": hub.String(), "key": "note_" + suffix, "title": "A note",
			}); err != nil {
				t.Errorf("a template's page without subpages: %v", err)
			}
			if _, err := registry.Invoke(ctx, configservice.AddHubTemplatePageName, owner, usecase.Input{
				"hub_id": hub.String(), "key": "tree_" + suffix, "title": "A tree",
				"subpages": []any{map[string]any{"title": "Beneath"}},
			}); !refusedAs(err, module.OffCode) {
				t.Errorf("a template's page with subpages answered %v, want %s", err, module.OffCode)
			}

			var levels, entries, pages int
			if err := admin.QueryRow(ctx, `SELECT (SELECT count(*) FROM level WHERE tenant_id = $1),
			    (SELECT count(*) FROM work_item WHERE tenant_id = $1), (SELECT count(*) FROM page WHERE tenant_id = $1)`,
				tenant.String()).Scan(&levels, &entries, &pages); err != nil {
				t.Fatal(err)
			}
			if levels != 0 || entries != 1 || pages != 1 {
				t.Errorf("the doors wrote %d levels, %d entries and %d pages, want 0, the plain entry and the note", levels, entries, pages)
			}
		})
	}
}
