// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// The doors of an entry's level (UC-WRK-47 checks 4, 10, 11 and 12 at the server): REST and MCP
// create, move and re-level entries on a ladder holding levels of the workspace's own, against
// the rows the server reads. Tenant B, as activity_under_task_test.go.

// entryLevelCatalogueFor wires create, move and the change of level to the real adapters, with
// the collection's ladder read through the structure resolver and the workspace's levels.
func entryLevelCatalogueFor(ctx context.Context, t *testing.T, released bool) *usecase.Registry {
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
	outbox := postgres.NewOutbox(jobQueue(t))
	changes := postgres.NewChangeLog()
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork, Audit: sink, Clock: fixed,
	}
	resolver := work.StructureResolver{
		Containers: containerRepo(), Structures: postgres.NewStructureRepository(), Profiles: profiles,
		Levels: postgres.NewLevelRepository(),
	}
	gate := work.EntryGate{Structure: resolver, Types: itemRepo(),
		Release: work.LadderGate{Floor: floorAt(released), GateMigration: 451}}
	registry, err := usecase.NewRegistry(nil,
		work.CreateWorkItem{
			Structure: resolver, Gate: gate, Items: itemRepo(), Containers: containerRepo(), Profiles: profiles,
			Authorizer: authorizer, Ownership: authorizer, Events: outbox, Changes: changes,
			Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		}.Descriptor(),
		work.MoveWorkItem{Placement: work.PlacementWriter{
			Gate: gate, Levels: itemRepo(), Items: itemRepo(), Buckets: bucketRepo(), Containers: containerRepo(),
			Profiles: profiles, Authorizer: authorizer, Events: outbox, Changes: changes, Audit: sink,
			Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		}}.Descriptor(),
		work.ChangeEntryLevel{
			Gate: gate, Items: itemRepo(), Levels: itemRepo(), Containers: containerRepo(), Profiles: profiles,
			Authorizer: authorizer, Events: outbox, Changes: changes, Audit: sink, Activity: journal,
			UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

// laddered gives B's collection a ladder with a TASK level of B's own above the task and a
// WORK_PACKAGE level of B's own beside the work package, and answers both keys.
func laddered(ctx context.Context, t *testing.T, collection shared.ID) (own, phase string) {
	t.Helper()
	own = ownLevelIn(ctx, t, tenantB)
	phase = "ph" + own[3:]
	ladder := []domain.Level{
		{Type: domain.ItemTask, Key: own, Children: []string{"work_package"}, Standalone: true},
		{Type: domain.ItemTask, Key: "task", Children: []string{"work_package", phase, "activity"}, Standalone: true, Board: true},
		{Type: domain.ItemWorkPackage, Key: "work_package", Children: []string{"activity"}},
		{Type: domain.ItemWorkPackage, Key: phase, Children: []string{"activity"}},
		{Type: domain.ItemActivity, Key: "activity", Children: []string{}},
	}
	levels := postgres.NewLevelRepository()
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		system := domain.SystemLevels()
		for i := range system {
			system[i].ID = freshID(t)
		}
		if err := levels.InsertSystemLevels(ctx, system, time.Now().UTC()); err != nil {
			return err
		}
		if err := levels.Insert(ctx, domain.LevelDefinition{
			ID: freshID(t), TenantID: tenantB, Key: phase, Name: "Phase", PluralName: "Phases", Icon: "task",
			Shape: domain.ItemWorkPackage, Rank: "o", Children: []string{"activity"}, CreatedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
		found, err := containerRepo().Find(ctx, collection)
		if err != nil {
			return err
		}
		found.Structure.Values.Levels = ladder
		return postgres.NewStructureRepository().SetContainerStructure(ctx, found, found.Version)
	}); err != nil {
		t.Fatalf("laddering the collection: %v", err)
	}
	return own, phase
}

func createdID(t *testing.T, body string) string {
	t.Helper()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(body), &created); err != nil || created.ID == "" {
		t.Fatalf("the answer carries no id: %v %s", err, body)
	}
	return created.ID
}

// Checks 10 and 12: REST and MCP create on a level of the workspace's own; a create naming no
// level - an old client's type=TASK - lands on the ladder's first standalone TASK level, under a
// parent on the first level it allows; the answer names the level.
func TestAnEntryIsCreatedOnItsLevelThroughEveryDoor(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	own, phase := laddered(ctx, t, collection)
	registry := entryLevelCatalogueFor(ctx, t, true)

	viaREST := overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+collection.String()+`","level":"task","title":"Plain"}`)
	if viaREST.Code != http.StatusCreated || !strings.Contains(viaREST.Body.String(), `"level":"task"`) {
		t.Fatalf("REST answered %d: %s", viaREST.Code, viaREST.Body)
	}
	plain := createdID(t, viaREST.Body.String())

	viaMCP := toolCall(ctx, t, registry, "create_work_item", map[string]any{
		"type": "TASK", "collection_id": collection.String(), "level": own, "title": "Epic",
	})
	if viaMCP["level"] != own {
		t.Errorf("MCP answered the level %v", viaMCP["level"])
	}
	if item := placed(ctx, t, viaMCP["id"].(string)); item.Level != own {
		t.Errorf("MCP stored the level %q", item.Level)
	}

	defaulted := overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+collection.String()+`","title":"Old client"}`)
	if defaulted.Code != http.StatusCreated {
		t.Fatalf("type=TASK answered %d: %s", defaulted.Code, defaulted.Body)
	}
	if item := placed(ctx, t, createdID(t, defaulted.Body.String())); item.Level != own {
		t.Errorf("type=TASK landed on %q, not the first standalone level %s", item.Level, own)
	}

	under := toolCall(ctx, t, registry, "create_work_item", map[string]any{
		"type": "WORK_PACKAGE", "parent_id": plain, "level": phase, "title": "Phase one",
	})
	if item := placed(ctx, t, under["id"].(string)); item.Level != phase || item.ParentID.String() != plain {
		t.Errorf("the phase stands on %q under %s", item.Level, item.ParentID)
	}
}

// Check 4: a placement the ladder does not allow is refused with its reason and the level's key; a
// level the workspace does not hold is unknown, one it holds that the ladder leaves out not offered.
func TestAPlacementOffTheLadderIsRefusedWithTheLevel(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	own, phase := laddered(ctx, t, collection)
	registry := entryLevelCatalogueFor(ctx, t, true)
	elsewhere := ownLevelIn(ctx, t, tenantB)
	epic := toolCall(ctx, t, registry, "create_work_item", map[string]any{
		"type": "TASK", "collection_id": collection.String(), "level": own, "title": "Epic",
	})["id"].(string)

	for name, tc := range map[string]struct{ body, code, level string }{
		"a phase under the epic":      {`{"type":"WORK_PACKAGE","parent_id":"` + epic + `","level":"` + phase + `","title":"x"}`, "items.parent_type_invalid", phase},
		"a phase at the top":          {`{"type":"WORK_PACKAGE","collection_id":"` + collection.String() + `","level":"` + phase + `","title":"x"}`, "items.parent_item_required", phase},
		"a level of another shape":    {`{"type":"ACTIVITY","parent_id":"` + epic + `","level":"` + phase + `","title":"x"}`, "items.level_shape_differs", phase},
		"a level the workspace lacks": {`{"type":"TASK","collection_id":"` + collection.String() + `","level":"story_none","title":"x"}`, "items.level_unknown", "story_none"},
		"a level the ladder lacks":    {`{"type":"TASK","collection_id":"` + collection.String() + `","level":"` + elsewhere + `","title":"x"}`, "items.level_not_offered", elsewhere},
	} {
		refused := overREST(ctx, t, registry, http.MethodPost, "/items", tc.body)
		problem := problemOf(t, refused)
		if refused.Code != http.StatusUnprocessableEntity || problem.DetailCode != tc.code ||
			!strings.Contains(refused.Body.String(), `"level":"`+tc.level+`"`) {
			t.Errorf("%s answered %d: %s", name, refused.Code, refused.Body)
		}
	}
}

// Checks 10 and 11: a move names the level the entry stands on where it arrives (REST and MCP); a
// move to a collection whose ladder lacks a descendant's level is refused, never hidden.
func TestAMoveNamesTheLevelAndHoldsTheDescendants(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	own, phase := laddered(ctx, t, collection)
	registry := entryLevelCatalogueFor(ctx, t, true)
	create := func(in map[string]any) string {
		t.Helper()
		return toolCall(ctx, t, registry, "create_work_item", in)["id"].(string)
	}
	first := create(map[string]any{"type": "TASK", "collection_id": collection.String(), "level": "task", "title": "One"})
	second := create(map[string]any{"type": "TASK", "collection_id": collection.String(), "level": "task", "title": "Two"})

	moved := overREST(ctx, t, registry, http.MethodPost, "/items/"+first+":move",
		`{"target_collection_id":"`+collection.String()+`","target_parent_id":null,"target_level":"`+own+`"}`)
	if moved.Code != http.StatusOK {
		t.Fatalf("the REST move answered %d: %s", moved.Code, moved.Body)
	}
	if item := placed(ctx, t, first); item.Level != own {
		t.Errorf("after the REST move the entry stands on %q", item.Level)
	}
	toolCall(ctx, t, registry, "move_work_item", map[string]any{
		"item_id": second, "target_collection_id": collection.String(), "target_parent_id": nil, "target_level": own,
	})
	if item := placed(ctx, t, second); item.Level != own {
		t.Errorf("after the MCP move the entry stands on %q", item.Level)
	}

	holder := create(map[string]any{"type": "TASK", "collection_id": collection.String(), "level": "task", "title": "Holder"})
	create(map[string]any{"type": "WORK_PACKAGE", "parent_id": holder, "level": phase, "title": "Phase"})
	plain := collectionFor(ctx, t, tenantB, authorB)
	refused := overREST(ctx, t, registry, http.MethodPost, "/items/"+holder+":move",
		`{"target_collection_id":"`+plain.String()+`","target_parent_id":null}`)
	if refused.Code != http.StatusUnprocessableEntity || problemOf(t, refused).DetailCode != "items.level_not_offered" ||
		!strings.Contains(refused.Body.String(), `"level":"`+phase+`"`) {
		t.Errorf("a move dropping the phase answered %d: %s", refused.Code, refused.Body)
	}
	if item := placed(ctx, t, holder); item.CollectionID != collection {
		t.Error("the refused move moved the entry")
	}
}

// Check 11: the change of level keeps parent, children and type (REST and MCP); a level of
// another shape is refused, and the same level again answers the entry unchanged.
func TestTheLevelChangesThroughEveryDoor(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	own, phase := laddered(ctx, t, collection)
	registry := entryLevelCatalogueFor(ctx, t, true)
	task := toolCall(ctx, t, registry, "create_work_item", map[string]any{
		"type": "TASK", "collection_id": collection.String(), "level": "task", "title": "Task",
	})["id"].(string)
	pack := toolCall(ctx, t, registry, "create_work_item", map[string]any{
		"type": "WORK_PACKAGE", "parent_id": task, "title": "Pack",
	})["id"].(string)

	answer := toolCall(ctx, t, registry, "change_entry_level", map[string]any{"item_id": pack, "level": phase})
	if answer["level"] != phase || placed(ctx, t, pack).Level != phase {
		t.Errorf("MCP answered %v", answer["level"])
	}
	refuses := overREST(ctx, t, registry, http.MethodPut, "/items/"+task+"/level", `{"level":"`+own+`"}`)
	if refuses.Code != http.StatusUnprocessableEntity || problemOf(t, refuses).DetailCode != "items.level_refuses_children" {
		t.Errorf("a level that does not allow the phase answered %d: %s", refuses.Code, refuses.Body)
	}
	shape := overREST(ctx, t, registry, http.MethodPut, "/items/"+pack+"/level", `{"level":"task"}`)
	if shape.Code != http.StatusUnprocessableEntity || problemOf(t, shape).DetailCode != "items.level_shape_differs" {
		t.Errorf("a level of another shape answered %d: %s", shape.Code, shape.Body)
	}
	toolCall(ctx, t, registry, "change_entry_level", map[string]any{"item_id": pack, "level": "work_package"})

	changed := overREST(ctx, t, registry, http.MethodPut, "/items/"+task+"/level", `{"level":"`+own+`"}`)
	if changed.Code != http.StatusOK || !strings.Contains(changed.Body.String(), `"level":"`+own+`"`) {
		t.Fatalf("REST answered %d: %s", changed.Code, changed.Body)
	}
	if item := placed(ctx, t, task); item.Level != own || item.Type != domain.ItemTask || item.Version != 2 {
		t.Errorf("the entry stands on %q as %s at version %d", item.Level, item.Type, item.Version)
	}
	if child := placed(ctx, t, pack); child.ParentID.String() != task {
		t.Error("the change of level moved the child")
	}
	again := overREST(ctx, t, registry, http.MethodPut, "/items/"+task+"/level", `{"level":"`+own+`"}`)
	if again.Code != http.StatusOK || placed(ctx, t, task).Version != 2 {
		t.Errorf("the same level again answered %d and wrote", again.Code)
	}
}

// Check 16: before every server runs this release, a create, a move and a change of level naming
// a level of the workspace's own are refused levels.release_incomplete (409); the system levels work.
func TestALevelOfTheWorkspacesOwnWaitsForTheReleaseAtEveryWrite(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	own, _ := laddered(ctx, t, collection)
	registry := entryLevelCatalogueFor(ctx, t, false)
	task := toolCall(ctx, t, registry, "create_work_item", map[string]any{
		"type": "TASK", "collection_id": collection.String(), "level": "task", "title": "Task",
	})["id"].(string)

	for name, call := range map[string][3]string{
		"create": {http.MethodPost, "/items", `{"type":"TASK","collection_id":"` + collection.String() + `","level":"` + own + `","title":"x"}`},
		"move":   {http.MethodPost, "/items/" + task + ":move", `{"target_collection_id":"` + collection.String() + `","target_parent_id":null,"target_level":"` + own + `"}`},
		"change": {http.MethodPut, "/items/" + task + "/level", `{"level":"` + own + `"}`},
	} {
		refused := overREST(ctx, t, registry, call[0], call[1], call[2])
		if refused.Code != http.StatusConflict || problemOf(t, refused).DetailCode != "levels.release_incomplete" {
			t.Errorf("the %s answered %d: %s", name, refused.Code, refused.Body)
		}
	}
	if item := placed(ctx, t, task); item.Level != "" || item.Version != 1 {
		t.Errorf("a refused write wrote: level %q version %d", item.Level, item.Version)
	}
}
