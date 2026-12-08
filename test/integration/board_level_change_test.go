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

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	textadapter "github.com/Jersyfi/hubtask/infrastructure/text"
	"github.com/Jersyfi/hubtask/presentation/worker"
)

// ownLevelsInUse answers every place as working with own levels: the option gate has its own
// test (ModuleGate_test.go), this one is about the board.
type ownLevelsInUse struct{}

func (ownLevelsInUse) RequireOption(context.Context, appshared.ActorContext, shared.ID, shared.ID, module.OptionRef) error {
	return nil
}

// failingOnce fails the first placement of a batch without a column, as a database that drops
// the connection mid-walk would.
type failingOnce struct {
	repository.BucketStatuses
	failed *bool
}

func (f failingOnce) PlaceUnplacedBatch(
	ctx context.Context, collection shared.ID, level string, completed bool, column shared.ID, limit int, at time.Time,
) ([]repository.MovedEntry, error) {
	if !*f.failed {
		*f.failed = true
		return nil, shared.ErrUnavailable.WithDetail("postgres.query_failed")
	}
	return f.BucketStatuses.PlaceUnplacedBatch(ctx, collection, level, completed, column, limit, at)
}

// boardLevelCatalogue wires the collection's structure write to the real adapters, with a board
// placement that places up to inline entries in the write and batch entries per run of its job.
func boardLevelCatalogue(ctx context.Context, t *testing.T, inline, batch int) (*usecase.Registry, work.BoardPlacement) {
	t.Helper()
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
	profiles := postgres.NewCapabilityProfileRepository()
	resolver := work.StructureResolver{
		Containers: containerRepo(), Structures: postgres.NewStructureRepository(), Profiles: profiles,
		Levels: postgres.NewLevelRepository(),
	}
	outbox, changes := postgres.NewOutbox(jobQueue(t)), postgres.NewChangeLog()
	placement := work.BoardPlacement{
		Boards: work.Boards{
			Buckets: postgres.NewBucketRepository(), Statuses: postgres.NewBucketStatusRepository(),
			Containers: containerRepo(), Ladders: work.Ladders{Profiles: profiles, Structure: resolver},
		},
		Structure: resolver, Items: itemRepo(), Events: outbox, Changes: changes, HLC: hybrid, IDs: ids,
		Jobs: jobQueue(t), InlineUpTo: inline, Batch: batch,
	}
	writer := work.ContainerWriter{
		Containers: containerRepo(), Authorizer: authorizer, Events: outbox, Changes: changes, Audit: sink,
		UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid, Text: textadapter.Forms{},
	}
	registry, err := usecase.NewRegistry(nil, work.SetContainerStructure{
		Writer: writer, Structure: resolver, Epochs: postgres.NewEpochRepository(), Labels: labelRepo(),
		Ladders:   work.LadderGate{Options: ownLevelsInUse{}, Floor: floorAt(true), GateMigration: 451},
		Placement: placement,
	}.Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry, placement
}

// boardOnEpic is the body that moves the board of epicLadder's collection from the task to the
// epic above it.
func boardOnEpic(epic string) string {
	return `{"settings":{"ladder":[` +
		`{"key":"` + epic + `","shape":"TASK","children":["task"],"standalone":true,"board":true},` +
		`{"key":"task","shape":"TASK","children":["work_package","activity"],"standalone":true},` +
		`{"key":"work_package","shape":"WORK_PACKAGE","children":["activity"]},` +
		`{"key":"activity","shape":"ACTIVITY","children":[]}]}}`
}

// boardLevelFixture is a collection whose board stands on the task, two tasks in its columns
// and three epics without one: open, completed, and in a status a column shows.
type boardLevelFixture struct {
	collection                    shared.ID
	open, done                    domain.Bucket
	epic                          string
	taskOpen, taskDone            shared.ID
	epicOpen, epicDone, epicDoing shared.ID
}

func seedBoardLevelFixture(ctx context.Context, t *testing.T) boardLevelFixture {
	t.Helper()
	seedMemberships(ctx, t)
	f := boardLevelFixture{collection: collectionFor(ctx, t, tenantB, authorB)}
	f.epic = epicLadder(ctx, t, f.collection)
	f.open = seedBoardColumn(ctx, t, tenantB, f.collection, "a0", false)
	f.done = seedBoardColumn(ctx, t, tenantB, f.collection, "a1", true)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return postgres.NewBucketStatusRepository().Replace(ctx, f.collection,
			[]domain.ColumnStatus{{BucketID: f.open.ID, Status: "doing"}})
	}); err != nil {
		t.Fatalf("mapping the status: %v", err)
	}
	f.taskOpen = seedOnBoard(ctx, t, tenantB, authorB, f.collection, f.open.ID, false, "")
	f.taskDone = seedOnBoard(ctx, t, tenantB, authorB, f.collection, f.done.ID, true, "")
	onEpic := func(completed bool, status string) shared.ID {
		t.Helper()
		item := taskIn(tenantB, authorB, f.collection, freshID(t), freshName(t), "a0")
		item.Level, item.Status = f.epic, status
		if completed {
			item = item.Completed(authorB, created)
		}
		if err := write(ctx, t, tenantB, func(ctx context.Context) error {
			if _, err := itemRepo().Insert(ctx, item); err != nil || !completed {
				return err
			}
			return itemRepo().SetCompletion(ctx, item, item.Version)
		}); err != nil {
			t.Fatalf("seeding the epic: %v", err)
		}
		return item.ID
	}
	f.epicOpen, f.epicDone, f.epicDoing = onEpic(false, ""), onEpic(true, ""), onEpic(false, "doing")
	return f
}

// placedOnEpic asserts the board after the change: the tasks out of the columns with their
// completion kept, each epic in the column of its status or completion.
func (f boardLevelFixture) placedOnEpic(ctx context.Context, t *testing.T) {
	t.Helper()
	for id, want := range map[shared.ID]shared.ID{
		f.taskOpen: "", f.taskDone: "", f.epicOpen: f.open.ID, f.epicDone: f.done.ID, f.epicDoing: f.open.ID,
	} {
		if got := readEntry(ctx, t, tenantB, id); got.BucketID != want {
			t.Errorf("%s stands in %q, want %q", id, got.BucketID, want)
		}
	}
	if got := readEntry(ctx, t, tenantB, f.taskDone); !got.Completion.IsCompleted {
		t.Error("the completed task lost its completion with its column")
	}
	for _, id := range []shared.ID{f.taskOpen, f.epicDone} {
		if n := countIn(ctx, t, `SELECT count(*) FROM outbox_event WHERE subject = $1 AND event_type = 'de.hubtask.work.item.updated.v1'
			AND payload #> '{change_set,bucket_id}' IS NOT NULL`, "item/"+id.String()); n != 1 {
			t.Errorf("%s announced %d item.updated with its column, want 1", id, n)
		}
	}
}

func (f boardLevelFixture) placing(ctx context.Context, t *testing.T) bool {
	t.Helper()
	return findIn(ctx, t, tenantB, f.collection).Structure.Values.BoardPlacing
}

// UC-WRK-47 check 13 at the server, inline: a change of the board level that reaches no more
// than limits.max_relevel_sync entries places them in the write, which answers 200 with
// board_placing false.
func TestABoardLevelChangePlacesItsEntriesInTheWrite(t *testing.T) {
	ctx := context.Background()
	f := seedBoardLevelFixture(ctx, t)
	registry, _ := boardLevelCatalogue(ctx, t, 0, 0)

	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		"/containers/"+f.collection.String()+"/structure", boardOnEpic(f.epic))
	if answer.Code != http.StatusOK || !strings.Contains(answer.Body.String(), `"board_placing":false`) {
		t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
	}
	f.placedOnEpic(ctx, t)
	if f.placing(ctx, t) {
		t.Error("the ladder is still marked placing")
	}
}

// UC-WRK-47 check 13 at the server, by the job (contract.md §4): above the bound the write
// answers 202 with the job and the ladder marked placing; meanwhile the new level's entries stand
// without a column; each run places one batch in its own transaction, a failed one is retried
// from where the last committed run ended, and the last run clears the mark.
func TestABoardLevelChangeAboveTheBoundIsPlacedByItsJob(t *testing.T) {
	ctx := context.Background()
	f := seedBoardLevelFixture(ctx, t)
	registry, placement := boardLevelCatalogue(ctx, t, 2, 2)

	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		"/containers/"+f.collection.String()+"/structure", boardOnEpic(f.epic))
	if answer.Code != http.StatusAccepted {
		t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
	}
	var ref struct {
		JobID  string `json:"job_id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &ref); err != nil || ref.JobID == "" || ref.Status != "QUEUED" {
		t.Fatalf("the job: %v %s", err, answer.Body)
	}
	if !f.placing(ctx, t) {
		t.Fatal("the ladder is not marked placing")
	}
	for _, id := range []shared.ID{f.epicOpen, f.epicDone, f.epicDoing} {
		if got := readEntry(ctx, t, tenantB, id); !got.BucketID.IsZero() {
			t.Errorf("the epic %s stands in %s before the job ran", id, got.BucketID)
		}
	}

	var kind, payload string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT kind, payload::text FROM job WHERE id = $1`, ref.JobID).
		Scan(&kind, &payload); err != nil {
		t.Fatalf("reading the job: %v", err)
	}
	job := queue.Job{ID: shared.ID(ref.JobID), TenantID: tenantB, Kind: queue.Kind(kind)}
	if err := json.Unmarshal([]byte(payload), &job.Payload); err != nil || job.Kind != queue.KindBoardPlacement {
		t.Fatalf("the job is %s: %v", kind, err)
	}
	run := func(placement work.BoardPlacement) (queue.Result, error) {
		var result queue.Result
		err := write(ctx, t, tenantB, func(ctx context.Context) error {
			var err error
			result, err = worker.BoardPlacing{Placement: placement, Clock: portclock.Fixed(created)}.Run(ctx, job)
			return err
		})
		return result, err
	}

	failing := placement
	failed := false
	failing.Boards.Statuses = failingOnce{BucketStatuses: placement.Boards.Statuses, failed: &failed}
	if result, err := run(failing); err != nil || !result.Repeat {
		t.Fatalf("the first run, clearing two tasks: %+v, %v", result, err)
	}
	// The failing run places the epic in its status's column before it fails; its rollback takes
	// that back too.
	before := readEntry(ctx, t, tenantB, f.epicDoing).Version
	if _, err := run(failing); err == nil {
		t.Fatal("the failing run succeeded")
	}
	if got := readEntry(ctx, t, tenantB, f.epicDoing); got.Version != before || !got.BucketID.IsZero() {
		t.Errorf("the failed run left the epic at version %d in %q", got.Version, got.BucketID)
	}
	if !f.placing(ctx, t) {
		t.Error("the failed run cleared the mark")
	}
	runs := 0
	for {
		result, err := run(placement)
		if err != nil {
			t.Fatalf("a run: %v", err)
		}
		runs++
		if !result.Repeat {
			break
		}
		if runs > 5 {
			t.Fatal("the job does not end")
		}
	}
	if runs != 2 {
		t.Errorf("three epics in batches of two took %d runs after the retry, want 2", runs)
	}
	f.placedOnEpic(ctx, t)
	if f.placing(ctx, t) {
		t.Error("the last run left the mark")
	}
}

// The cross-tenant negative: a run under another workspace, naming B's board, moves nothing of B's
// and clears no mark of B's.
func TestABoardPlacementPlacesNothingInAnotherWorkspace(t *testing.T) {
	ctx := context.Background()
	f := seedBoardLevelFixture(ctx, t)
	registry, placement := boardLevelCatalogue(ctx, t, 2, 2)
	if answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		"/containers/"+f.collection.String()+"/structure", boardOnEpic(f.epic)); answer.Code != http.StatusAccepted {
		t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
	}
	versions := map[shared.ID]int{}
	for _, id := range []shared.ID{f.taskOpen, f.taskDone, f.epicOpen} {
		versions[id] = readEntry(ctx, t, tenantB, id).Version
	}
	var done bool
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		done, err = placement.Run(ctx, appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: tenantA},
			work.BoardPlacementCommand{Layer: f.collection, Collections: []shared.ID{f.collection}}, created)
		return err
	}); err != nil || !done {
		t.Fatalf("the run in A: %v, done %v", err, done)
	}
	for id, version := range versions {
		if got := readEntry(ctx, t, tenantB, id); got.Version != version {
			t.Errorf("a run in A changed B's %s", id)
		}
	}
	if !f.placing(ctx, t) {
		t.Error("a run in A cleared B's mark")
	}
}
