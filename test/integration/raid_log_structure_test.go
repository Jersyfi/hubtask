// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// raidLogCreates wires the create of an entry with its person and its due day to the real adapters.
func raidLogCreates(ctx context.Context, t *testing.T) *usecase.Registry {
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
	assignment := work.AssignmentWriter{
		Items: itemRepo(), Containers: containerRepo(), Profiles: profiles, Gate: gate, Authorizer: authorizer,
		Visibility: authorizer, Events: outbox, Changes: changes, Audit: sink, Activity: journal,
		UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
	}
	registry, err := usecase.NewRegistry(nil, work.CreateWorkItem{
		Structure: resolver, Gate: gate, Items: itemRepo(), Containers: containerRepo(), Profiles: profiles,
		Authorizer: authorizer, Ownership: authorizer, Events: outbox, Changes: changes,
		Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		AutoAssign: work.AutoAssignWorkItem{Assignment: assignment},
		DueDates: work.DueDateWriter{
			Items: itemRepo(), Containers: containerRepo(), Profiles: profiles, Gate: gate, Authorizer: authorizer,
			Reminders: postgres.NewReminderRepository(), Jobs: jobQueue(t), Events: outbox, Changes: changes,
			Audit: sink, Activity: journal, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
		},
	}.Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

// The showcase's RAID log, as `hubctl workspace demo` makes it: a collection made as a List, then
// given a ladder of a log level of the workspace's own alone and list views. List carries no
// person, due day or note on a task, so a rung that leaves its fields out leaves its entries
// without them and the log entries the demo writes are refused (items.capability_hidden); the rung
// that names a task's fields takes them.
func TestARaidLogOfOneLogLevelTakesItsEntriesPersonDueAndNotes(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	id := freshID(t)
	logLevel := "log_" + strings.ReplaceAll(id.String(), "-", "")[20:]
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		levels := postgres.NewLevelRepository()
		system := domain.SystemLevels()
		for i := range system {
			system[i].ID = freshID(t)
		}
		if err := levels.InsertSystemLevels(ctx, system, time.Now().UTC()); err != nil {
			return err
		}
		return levels.Insert(ctx, domain.LevelDefinition{
			ID: id, TenantID: tenantB, Key: logLevel, Name: "Log entry", PluralName: "RAID log", Icon: "list",
			Shape: domain.ItemTask, Rank: "Z1", Children: []string{}, Standalone: true, CreatedAt: time.Now().UTC(),
		})
	}); err != nil {
		t.Fatalf("adding the log level: %v", err)
	}
	structures, _ := ladderChangeCatalogue(ctx, t, 0, 0)
	creates := raidLogCreates(ctx, t)
	if _, err := structures.Invoke(ctx, "SetContainerStructure", structureActor(tenantB, authorB), usecase.Input{
		"container_id": collection.String(), "preset": "LIST",
	}); err != nil {
		t.Fatalf("making it a list: %v", err)
	}
	ladder := func(fields string) string {
		return `{"settings":{"ladder":[{"key":"` + logLevel + `","shape":"TASK","name":"RAID-Eintrag","children":[],` +
			`"standalone":true,"board":true,"nests":0` + fields + `}],` +
			`"views":{"offered":["LIST_EXPANDED","LIST_COLLAPSED"],"default":"LIST_EXPANDED"}}}`
	}
	entry := `{"type":"TASK","collection_id":"` + collection.String() + `","level":"` + logLevel + `",` +
		`"title":"Access road unresolved","notes":"Meeting on Thursday","assignee_id":"` + authorB.String() + `",` +
		`"due_at":"2027-03-04T00:00:00Z","due_date_only":true}`
	path := "/containers/" + collection.String() + "/structure"

	if answer := overRESTAs(ctx, t, structures, structureActor(tenantB, authorB), http.MethodPatch, path, ladder("")); answer.Code != http.StatusOK {
		t.Fatalf("the ladder without fields answered %d: %s", answer.Code, answer.Body)
	}
	if answer := overRESTAs(ctx, t, creates, levelWriter(tenantB, authorB), http.MethodPost, "/items", entry); answer.Code == http.StatusCreated ||
		!strings.Contains(answer.Body.String(), "items.capability_hidden") {
		t.Errorf("under List's fields the entry answered %d: %s, want items.capability_hidden", answer.Code, answer.Body)
	}

	fields := `,"fields":{"capabilities":["COMPLETION","DUE_DATE","REMINDER","ASSIGNMENT","MEMBERS","BUCKET","NOTES",` +
		`"LABELS","COMMENTS","COVER","ATTACHMENTS","HISTORY","RECURRENCE","CUSTOM_FIELDS"]}`
	if answer := overRESTAs(ctx, t, structures, structureActor(tenantB, authorB), http.MethodPatch, path, ladder(fields)); answer.Code != http.StatusOK {
		t.Fatalf("the ladder with a task's fields answered %d: %s", answer.Code, answer.Body)
	}
	answer := overRESTAs(ctx, t, creates, levelWriter(tenantB, authorB), http.MethodPost, "/items", entry)
	if answer.Code != http.StatusCreated {
		t.Fatalf("the log entry answered %d: %s", answer.Code, answer.Body)
	}
	for _, held := range []string{`"level":"` + logLevel + `"`, `"assignee_id":"` + authorB.String() + `"`, `"notes":"Meeting on Thursday"`} {
		if !strings.Contains(answer.Body.String(), held) {
			t.Errorf("the log entry does not answer %s: %s", held, answer.Body)
		}
	}
}
