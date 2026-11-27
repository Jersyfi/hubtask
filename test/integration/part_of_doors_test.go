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

// partOfCatalogueFor wires create, read, and the three operations of the parent in another place
// to the real adapters.
func partOfCatalogueFor(ctx context.Context, t *testing.T) *usecase.Registry {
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
	resolver := work.StructureResolver{
		Containers: containerRepo(), Structures: postgres.NewStructureRepository(), Profiles: profiles,
		Levels: postgres.NewLevelRepository(),
	}
	gate := work.EntryGate{Structure: resolver, Types: itemRepo(),
		Release: work.LadderGate{Floor: floorAt(true), GateMigration: 451}}
	reading := work.PartsReading{
		Items: itemRepo(), Parts: itemRepo(), Containers: containerRepo(), Anchored: authorizer,
		Reader: authorizer, UnitOfWork: unitOfWork,
	}
	writer := work.PartOfWriter{
		Items: itemRepo(), Parts: itemRepo(), Containers: containerRepo(), Profiles: profiles, Gate: gate,
		Authorizer: authorizer, Permits: authorizer, Reading: reading, Events: outbox, Changes: changes,
		Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
	}
	registry, err := usecase.NewRegistry(nil,
		work.CreateWorkItem{
			Structure: resolver, Gate: gate, Items: itemRepo(), Containers: containerRepo(), Profiles: profiles,
			Authorizer: authorizer, Ownership: authorizer, Events: outbox, Changes: changes, PartOf: writer,
			Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		}.Descriptor(),
		work.GetWorkItem{
			Items: itemRepo(), ItemLabels: postgres.NewItemLabelRepository(), Containers: containerRepo(),
			Authorizer: authorizer, UnitOfWork: unitOfWork, Parts: reading,
		}.Descriptor(),
		work.SetEntryPartOf{Writer: writer}.Descriptor(),
		work.ClearEntryPartOf{Writer: writer}.Descriptor(),
		work.ListEntryParts{
			Items: itemRepo(), Containers: containerRepo(), Authorizer: authorizer, Reading: reading,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

// epicLadder gives B's collection a ladder whose top is a TASK level of B's own ranking above the
// task, and answers its key.
func epicLadder(ctx context.Context, t *testing.T, collection shared.ID) string {
	t.Helper()
	id := freshID(t)
	key := "epic_" + strings.ReplaceAll(id.String(), "-", "")[20:]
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
			ID: id, TenantID: tenantB, Key: key, Name: "Epic", PluralName: "Epics", Icon: "task",
			Shape: domain.ItemTask, Rank: "Z0", Children: []string{"task"}, Standalone: true, CreatedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
		found, err := containerRepo().Find(ctx, collection)
		if err != nil {
			return err
		}
		found.Structure.Values.Levels = []domain.Level{
			{Type: domain.ItemTask, Key: key, Children: []string{"task"}, Standalone: true},
			{Type: domain.ItemTask, Key: "task", Children: []string{"work_package", "activity"}, Standalone: true, Board: true},
			{Type: domain.ItemWorkPackage, Key: "work_package", Children: []string{"activity"}},
			{Type: domain.ItemActivity, Key: "activity", Children: []string{}},
		}
		return postgres.NewStructureRepository().SetContainerStructure(ctx, found, found.Version)
	}); err != nil {
		t.Fatalf("laddering the collection: %v", err)
	}
	return key
}

// UC-WRK-48 checks 1, 2 and 3 at the server, through REST and MCP: an epic of B's own level in one
// collection becomes the parent of a task in another, set by setEntryPartOf and by a create's
// part_of_id; the entry answers its parent, the epic its progress over its parts, listEntryParts
// the parts. A parent of another workspace is not found rather than a failed write (data.md §10),
// and a create naming a tree parent beside it is refused.
func TestAParentInAnotherPlaceThroughEveryDoor(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	away := collectionFor(ctx, t, tenantB, authorB)
	own := epicLadder(ctx, t, home)
	registry := partOfCatalogueFor(ctx, t)

	epic := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+home.String()+`","level":"`+own+`","title":"Epic"}`).Body.String())
	task := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+away.String()+`","title":"Task"}`).Body.String())

	set := overREST(ctx, t, registry, http.MethodPut, "/items/"+task+"/part-of", `{"parent_id":"`+epic+`"}`)
	if set.Code != http.StatusOK || !strings.Contains(set.Body.String(), `"part_of":{"available":true`) ||
		!strings.Contains(set.Body.String(), `"id":"`+epic+`"`) {
		t.Fatalf("setEntryPartOf answered %d: %s", set.Code, set.Body)
	}
	if item := placed(ctx, t, task); item.PartOf.String() != epic {
		t.Errorf("stored the parent %q", item.PartOf)
	}

	viaMCP := toolCall(ctx, t, registry, "create_work_item", map[string]any{
		"type": "TASK", "collection_id": away.String(), "part_of_id": epic, "title": "Second",
	})
	if item := placed(ctx, t, viaMCP["id"].(string)); item.PartOf.String() != epic {
		t.Errorf("a create's part_of_id stored %q", item.PartOf)
	}

	read := overREST(ctx, t, registry, http.MethodGet, "/items/"+epic, "")
	var answered struct {
		Progress struct{ Done, Total int } `json:"progress"`
	}
	if err := json.Unmarshal(read.Body.Bytes(), &answered); err != nil || answered.Progress.Total != 2 {
		t.Errorf("the epic's progress: %v %s", err, read.Body)
	}
	parts := overREST(ctx, t, registry, http.MethodGet, "/items/"+epic+"/parts", "")
	if parts.Code != http.StatusOK || strings.Count(parts.Body.String(), `"title":"`) < 2 {
		t.Errorf("listEntryParts answered %d: %s", parts.Code, parts.Body)
	}

	foreign := freshID(t)
	foreignCollection := collectionFor(ctx, t, tenantA, authorA)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, taskIn(tenantA, authorA, foreignCollection, foreign, "A's", "a0"))
		return err
	}); err != nil {
		t.Fatalf("writing A's entry: %v", err)
	}
	cleared := overREST(ctx, t, registry, http.MethodDelete, "/items/"+task+"/part-of", "")
	if cleared.Code != http.StatusOK {
		t.Fatalf("clearEntryPartOf answered %d: %s", cleared.Code, cleared.Body)
	}
	stolen := overREST(ctx, t, registry, http.MethodPut, "/items/"+task+"/part-of", `{"parent_id":"`+foreign.String()+`"}`)
	if stolen.Code != http.StatusNotFound || problemOf(t, stolen).DetailCode != "items.not_found" {
		t.Errorf("a parent of another workspace answered %d: %s", stolen.Code, stolen.Body)
	}

	both := overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"WORK_PACKAGE","parent_id":"`+task+`","part_of_id":"`+epic+`","title":"x"}`)
	if both.Code != http.StatusConflict || problemOf(t, both).DetailCode != "items.parent_has_part_of" {
		t.Errorf("a create with both parents answered %d: %s", both.Code, both.Body)
	}
}
