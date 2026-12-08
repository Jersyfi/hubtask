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
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// partOfCatalogueFor wires create, read, trash, restore, move and the three operations of the
// parent in another place to the real adapters.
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
		Reader: authorizer, Gate: gate, UnitOfWork: unitOfWork,
	}
	listing := reading
	listing.Batch = itemRepo()
	writer := work.PartOfWriter{
		Items: itemRepo(), Parts: itemRepo(), Containers: containerRepo(), Profiles: profiles, Gate: gate,
		Authorizer: authorizer, Permits: authorizer, Reading: reading, Events: outbox, Changes: changes,
		Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
	}
	lifecycle := work.LifecycleWriter{
		Items: itemRepo(), Containers: containerRepo(), Authorizer: authorizer, Events: outbox, Changes: changes,
		Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid, Queue: jobQueue(t),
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
		work.TrashWorkItem{Lifecycle: lifecycle}.Descriptor(),
		work.RestoreWorkItem{Lifecycle: lifecycle}.Descriptor(),
		work.MoveWorkItem{Placement: work.PlacementWriter{
			Gate: gate, Levels: itemRepo(), Items: itemRepo(), Buckets: bucketRepo(), Containers: containerRepo(),
			Profiles: profiles, Authorizer: authorizer, Events: outbox, Changes: changes, Audit: sink,
			Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		}}.Descriptor(),
		work.ListEntryParts{
			Items: itemRepo(), Containers: containerRepo(), Authorizer: authorizer, Reading: reading,
			UnitOfWork: unitOfWork,
		}.Descriptor(),
		work.ListWorkItems{
			Items: itemRepo(), ItemLabels: postgres.NewItemLabelRepository(), Containers: containerRepo(),
			Authorizer: authorizer, UnitOfWork: unitOfWork, Parts: listing,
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

// readersOfAParent creates in B a parent ("Secret epic") in one hub's collection, home, and a part
// naming it in another hub's, away, and seeds two VIEWERs: reader of away's hub alone and
// homeReader of home's hub alone.
type readersOfAParent struct {
	home, away         shared.ID
	epic, task         string
	reader, homeReader shared.ID
}

func seedReadersOfAParent(ctx context.Context, t *testing.T, registry *usecase.Registry) readersOfAParent {
	t.Helper()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	away := collectionFor(ctx, t, tenantB, authorB)
	own := epicLadder(ctx, t, home)

	epic := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+home.String()+`","level":"`+own+`","title":"Secret epic"}`).Body.String())
	task := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+away.String()+`","part_of_id":"`+epic+`","title":"Task"}`).Body.String())

	reader, grant, homeReader, homeGrant := freshID(t), freshID(t), freshID(t), freshID(t)
	var awayHub, homeHub shared.ID
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := containerRepo().Find(ctx, away)
		if err != nil {
			return err
		}
		awayHub = found.ParentID
		found, err = containerRepo().Find(ctx, home)
		homeHub = found.ParentID
		return err
	}); err != nil {
		t.Fatalf("reading the hub: %v", err)
	}
	admin := adminPool(ctx, t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Second reader')`,
			[]any{reader.String(), tenantB.String()}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, scope_id, role)
		  VALUES ($1, $2, $3, 'HUB', $4, 'VIEWER')`,
			[]any{grant.String(), tenantB.String(), reader.String(), awayHub.String()}},
		{`INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Home reader')`,
			[]any{homeReader.String(), tenantB.String()}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, scope_id, role)
		  VALUES ($1, $2, $3, 'HUB', $4, 'VIEWER')`,
			[]any{homeGrant.String(), tenantB.String(), homeReader.String(), homeHub.String()}},
	} {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the second reader: %v", err)
		}
	}
	return readersOfAParent{home: home, away: away, epic: epic, task: task, reader: reader, homeReader: homeReader}
}

// UC-WRK-48 checks 2 and 3 at the server, through REST against the database: a reader of the part's
// collection alone, without the parent's, reads `part_of` as `{available: false}` with no id or
// title, and the parent itself is not found for them; a reader of the parent's collection alone
// reads its progress without the part they may not read.
func TestAParentInAnotherPlaceIsWithheldFromAReaderWithoutItsCollection(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	epic, task, homeReader := seeded.epic, seeded.task, seeded.homeReader
	reader := seeded.reader
	second := levelWriter(tenantB, reader)

	read := overRESTAs(ctx, t, registry, second, http.MethodGet, "/items/"+task, "")
	if read.Code != http.StatusOK {
		t.Fatalf("the second reader's read answered %d: %s", read.Code, read.Body)
	}
	var answered struct {
		PartOf map[string]any `json:"part_of"`
	}
	if err := json.Unmarshal(read.Body.Bytes(), &answered); err != nil {
		t.Fatalf("decoding: %v", err)
	}
	if answered.PartOf["available"] != false || answered.PartOf["id"] != nil || answered.PartOf["title"] != nil {
		t.Errorf("the second reader read part_of %v", answered.PartOf)
	}
	if strings.Contains(read.Body.String(), epic) || strings.Contains(read.Body.String(), "Secret epic") {
		t.Errorf("the parent's id or title reached the second reader: %s", read.Body)
	}
	if parent := overRESTAs(ctx, t, registry, second, http.MethodGet, "/items/"+epic, ""); parent.Code != http.StatusNotFound {
		t.Errorf("the parent answered the second reader %d: %s", parent.Code, parent.Body)
	}
	owner := overREST(ctx, t, registry, http.MethodGet, "/items/"+task, "")
	if !strings.Contains(owner.Body.String(), `"id":"`+epic+`"`) {
		t.Errorf("the owner does not read the parent: %s", owner.Body)
	}

	progressOf := func(actor appshared.ActorContext) int {
		t.Helper()
		answer := overRESTAs(ctx, t, registry, actor, http.MethodGet, "/items/"+epic, "")
		var epicRead struct {
			Progress *struct{ Total int } `json:"progress"`
		}
		if err := json.Unmarshal(answer.Body.Bytes(), &epicRead); err != nil || answer.Code != http.StatusOK {
			t.Fatalf("reading the epic answered %d: %s", answer.Code, answer.Body)
		}
		if epicRead.Progress == nil {
			return 0
		}
		return epicRead.Progress.Total
	}
	if total := progressOf(levelWriter(tenantB, authorB)); total != 1 {
		t.Errorf("the owner's progress counts %d, want the one part", total)
	}
	if total := progressOf(levelWriter(tenantB, homeReader)); total != 0 {
		t.Errorf("the home reader's progress counts %d, want none of the part they may not read", total)
	}
}

// UC-WRK-48 check 4 at the server, through REST against the database: a parent in another place
// whose own collection stops offering its level stays the part's parent and reads with the hidden
// mark; offered again, it reads without it. Another workspace reads neither the part nor the mark.
func TestAParentOnAHiddenLevelReadsWithTheHiddenMark(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	away := collectionFor(ctx, t, tenantB, authorB)
	own := epicLadder(ctx, t, home)
	registry := partOfCatalogueFor(ctx, t)

	epic := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+home.String()+`","level":"`+own+`","title":"Epic"}`).Body.String())
	task := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+away.String()+`","part_of_id":"`+epic+`","title":"Task"}`).Body.String())

	partOf := func() map[string]any {
		t.Helper()
		answer := overREST(ctx, t, registry, http.MethodGet, "/items/"+task, "")
		var read struct {
			PartOf map[string]any `json:"part_of"`
		}
		if err := json.Unmarshal(answer.Body.Bytes(), &read); err != nil || answer.Code != http.StatusOK {
			t.Fatalf("reading the part answered %d: %s", answer.Code, answer.Body)
		}
		return read.PartOf
	}
	ladder := func(levels []domain.Level) {
		t.Helper()
		if err := write(ctx, t, tenantB, func(ctx context.Context) error {
			found, err := containerRepo().Find(ctx, home)
			if err != nil {
				return err
			}
			found.Structure.Values.Levels = levels
			return postgres.NewStructureRepository().SetContainerStructure(ctx, found, found.Version)
		}); err != nil {
			t.Fatalf("changing the parent's ladder: %v", err)
		}
	}

	if ref := partOf(); ref["hidden"] != false {
		t.Errorf("an offered parent read %v, want hidden false", ref)
	}
	offered := []domain.Level{
		{Type: domain.ItemTask, Key: own, Children: []string{"task"}, Standalone: true},
		{Type: domain.ItemTask, Key: "task", Children: []string{"work_package", "activity"}, Standalone: true, Board: true},
		{Type: domain.ItemWorkPackage, Key: "work_package", Children: []string{"activity"}},
		{Type: domain.ItemActivity, Key: "activity", Children: []string{}},
	}
	// A collection hides a level by its shape: without a TASK level, the epic's is hidden.
	ladder(offered[2:])
	if ref := partOf(); ref["id"] != epic || ref["hidden"] != true {
		t.Errorf("a parent on a hidden level read %v, want it kept with the hidden mark", ref)
	}
	ladder(offered)
	if ref := partOf(); ref["id"] != epic || ref["hidden"] != false {
		t.Errorf("a parent offered again read %v, want it without the mark", ref)
	}

	foreign := overRESTAs(ctx, t, registry, levelWriter(tenantA, authorA), http.MethodGet, "/items/"+task, "")
	if foreign.Code != http.StatusNotFound || strings.Contains(foreign.Body.String(), `"hidden"`) {
		t.Errorf("another workspace read the part: %d %s", foreign.Code, foreign.Body)
	}
}

// UC-WRK-48 check 5 at the server, through REST against the database: an entry with a parent in
// its own list is refused a parent in another place, and nothing is stored.
func TestAnEntryWithATreeParentIsRefusedAParentInAnotherPlace(t *testing.T) {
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
	child := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"WORK_PACKAGE","collection_id":"`+away.String()+`","parent_id":"`+task+`","title":"Part"}`).Body.String())

	refused := overREST(ctx, t, registry, http.MethodPut, "/items/"+child+"/part-of", `{"parent_id":"`+epic+`"}`)
	if refused.Code != http.StatusConflict || problemOf(t, refused).DetailCode != "links.part_of_has_parent" {
		t.Errorf("a parent in another place beside a tree parent answered %d: %s", refused.Code, refused.Body)
	}
	if item := placed(ctx, t, child); !item.PartOf.IsZero() {
		t.Errorf("the refused parent was stored: %s", item.PartOf)
	}
}

// UC-WRK-48 check 4 at the server, through REST against the database: trashing the parent keeps
// the part's parent, which reads as trashed; restored, it reads as before; moved to another
// collection, it stays the parent. Another workspace can neither trash, restore nor move the
// parent, nor read the part.
func TestAParentInAnotherPlaceSurvivesTrashRestoreAndMove(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	away := collectionFor(ctx, t, tenantB, authorB)
	elsewhere := collectionFor(ctx, t, tenantB, authorB)
	own := epicLadder(ctx, t, home)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := containerRepo().Find(ctx, home)
		if err != nil {
			return err
		}
		target, err := containerRepo().Find(ctx, elsewhere)
		if err != nil {
			return err
		}
		target.Structure.Values.Levels = found.Structure.Values.Levels
		return postgres.NewStructureRepository().SetContainerStructure(ctx, target, target.Version)
	}); err != nil {
		t.Fatalf("laddering the third collection: %v", err)
	}
	registry := partOfCatalogueFor(ctx, t)

	epic := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+home.String()+`","level":"`+own+`","title":"Epic"}`).Body.String())
	task := createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
		`{"type":"TASK","collection_id":"`+away.String()+`","part_of_id":"`+epic+`","title":"Task"}`).Body.String())

	partOf := func() map[string]any {
		t.Helper()
		answer := overREST(ctx, t, registry, http.MethodGet, "/items/"+task, "")
		var read struct {
			PartOf map[string]any `json:"part_of"`
		}
		if err := json.Unmarshal(answer.Body.Bytes(), &read); err != nil || answer.Code != http.StatusOK {
			t.Fatalf("reading the part answered %d: %s", answer.Code, answer.Body)
		}
		return read.PartOf
	}
	stored := func(when string) {
		t.Helper()
		if item := placed(ctx, t, task); item.PartOf.String() != epic {
			t.Errorf("%s the part stores the parent %q, want %s", when, item.PartOf, epic)
		}
	}
	foreign := levelWriter(tenantA, authorA)

	for _, attempt := range []struct{ method, path, body string }{
		{http.MethodDelete, "/items/" + epic, ""},
		{http.MethodPost, "/items/" + epic + ":move", `{"target_collection_id":"` + elsewhere.String() + `","target_parent_id":null}`},
	} {
		if answer := overRESTAs(ctx, t, registry, foreign, attempt.method, attempt.path, attempt.body); answer.Code != http.StatusNotFound {
			t.Errorf("another workspace's %s %s answered %d: %s", attempt.method, attempt.path, answer.Code, answer.Body)
		}
	}
	stored("after another workspace's attempts")

	if trashed := overREST(ctx, t, registry, http.MethodDelete, "/items/"+epic, ""); trashed.Code != http.StatusNoContent {
		t.Fatalf("trashing the parent answered %d: %s", trashed.Code, trashed.Body)
	}
	stored("with the parent in the trash")
	if ref := partOf(); ref["id"] != epic || ref["trashed"] != true {
		t.Errorf("a trashed parent read %v, want it kept and marked trashed", ref)
	}
	if answer := overRESTAs(ctx, t, registry, foreign, http.MethodPost, "/items/"+epic+":restore", ""); answer.Code != http.StatusNotFound {
		t.Errorf("another workspace's restore answered %d: %s", answer.Code, answer.Body)
	}

	if restored := overREST(ctx, t, registry, http.MethodPost, "/items/"+epic+":restore", ""); restored.Code != http.StatusOK {
		t.Fatalf("restoring the parent answered %d: %s", restored.Code, restored.Body)
	}
	stored("with the parent restored")
	if ref := partOf(); ref["id"] != epic || ref["trashed"] != false {
		t.Errorf("a restored parent read %v, want it as before", ref)
	}

	moved := overREST(ctx, t, registry, http.MethodPost, "/items/"+epic+":move",
		`{"target_collection_id":"`+elsewhere.String()+`","target_parent_id":null}`)
	if moved.Code != http.StatusOK {
		t.Fatalf("moving the parent answered %d: %s", moved.Code, moved.Body)
	}
	if parent := placed(ctx, t, epic); parent.CollectionID != elsewhere {
		t.Fatalf("the parent stands in %s, want %s", parent.CollectionID, elsewhere)
	}
	stored("with the parent moved")
	if ref := partOf(); ref["id"] != epic || ref["trashed"] != false {
		t.Errorf("a moved parent read %v, want it kept", ref)
	}

	if answer := overRESTAs(ctx, t, registry, foreign, http.MethodGet, "/items/"+task, ""); answer.Code != http.StatusNotFound ||
		strings.Contains(answer.Body.String(), epic) {
		t.Errorf("another workspace read the part: %d %s", answer.Code, answer.Body)
	}
}

// UC-WRK-48 check 3 at the server, scene #s8, through REST against the database: a list asked with
// expand=parts_in names, on the epic's row, the hub its part stands in for a reader of that hub; a
// reader of the epic's hub alone reads the hub counted and not named; another workspace reads no
// row of the list.
func TestAListNamesTheHubsAnEntrysPartsStandIn(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	var awayHub shared.ID
	var awayName string
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := containerRepo().Find(ctx, seeded.away)
		if err != nil {
			return err
		}
		awayHub = found.ParentID
		hub, err := containerRepo().Find(ctx, awayHub)
		awayName = hub.Name
		return err
	}); err != nil {
		t.Fatalf("reading the part's hub: %v", err)
	}
	path := "/items?collection_id=" + seeded.home.String() + "&expand=parts_in"
	type row struct {
		ID      string `json:"id"`
		PartsIn *struct {
			Hubs   []struct{ ID, Name string } `json:"hubs"`
			Others int                         `json:"others"`
		} `json:"parts_in"`
	}
	rowsOf := func(actor appshared.ActorContext) (map[string]row, string) {
		t.Helper()
		answer := overRESTAs(ctx, t, registry, actor, http.MethodGet, path, "")
		var page struct {
			Data []row `json:"data"`
		}
		if answer.Code != http.StatusOK {
			return nil, answer.Body.String()
		}
		if err := json.Unmarshal(answer.Body.Bytes(), &page); err != nil {
			t.Fatalf("decoding: %v", err)
		}
		byID := map[string]row{}
		for _, each := range page.Data {
			byID[each.ID] = each
		}
		return byID, answer.Body.String()
	}

	owner, _ := rowsOf(levelWriter(tenantB, authorB))
	in := owner[seeded.epic].PartsIn
	if in == nil || len(in.Hubs) != 1 || in.Hubs[0].ID != awayHub.String() || in.Hubs[0].Name != awayName || in.Others != 0 {
		t.Errorf("the owner reads parts_in %+v, want the part's hub %s named", in, awayName)
	}

	home, body := rowsOf(levelWriter(tenantB, seeded.homeReader))
	in = home[seeded.epic].PartsIn
	if in == nil || len(in.Hubs) != 0 || in.Others != 1 {
		t.Errorf("the home reader reads parts_in %+v, want one hub counted and none named", in)
	}
	if strings.Contains(body, awayHub.String()) {
		t.Errorf("the hub the home reader may not read reached them: %s", body)
	}

	foreign, body := rowsOf(levelWriter(tenantA, authorA))
	if len(foreign) != 0 || strings.Contains(body, seeded.epic) {
		t.Errorf("another workspace read the list: %s", body)
	}
}
