// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	textadapter "github.com/Jersyfi/hubtask/infrastructure/text"
	"github.com/Jersyfi/hubtask/presentation/worker"
)

// ladderChangeCatalogue wires the collection's and the workspace's structure writes and their previews to the real
// adapters, with Move to moving up to inline entries in the write and batch per run of its job.
func ladderChangeCatalogue(ctx context.Context, t *testing.T, inline, batch int) (*usecase.Registry, work.ApplyLadderChange) {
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
	apply := work.ApplyLadderChange{
		Ladders: work.Ladders{Profiles: profiles, Structure: resolver}, Levels: itemRepo(), Items: itemRepo(),
		Events: outbox, Changes: changes, HLC: hybrid, IDs: ids,
		Activity: work.ActivityJournal{Entries: historyRepo(), IDs: ids}, Jobs: jobQueue(t),
		Placement: placement, InlineUpTo: inline, Batch: batch,
	}
	writer := work.ContainerWriter{
		Containers: containerRepo(), Authorizer: authorizer, Events: outbox, Changes: changes, Audit: sink,
		UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid, Text: textadapter.Forms{},
	}
	set := work.SetContainerStructure{
		Writer: writer, Structure: resolver, Epochs: postgres.NewEpochRepository(), Labels: labelRepo(),
		Ladders:   work.LadderGate{Options: ownLevelsInUse{}, Floor: floorAt(true), GateMigration: 451},
		Apply:     apply,
		Placement: placement,
	}
	workspace := work.SetWorkspaceStructure{
		Structure: resolver, Authorizer: authorizer, Changes: changes, Epochs: postgres.NewEpochRepository(),
		Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, HLC: hybrid, Text: textadapter.Forms{},
		Ladders: set.Ladders, Apply: apply, Placement: placement,
	}
	registry, err := usecase.NewRegistry(nil, set.Descriptor(),
		work.PreviewContainerStructure{Set: set, Shapes: itemRepo(), Reader: authorizer}.Descriptor(),
		workspace.Descriptor(),
		work.PreviewWorkspaceStructure{Set: workspace, Shapes: itemRepo(), Reader: authorizer}.Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry, apply
}

// withoutTheEpic is the body of a ladder that leaves the epic out, the task nesting nests deep,
// with removed_levels as given (empty for none).
func withoutTheEpic(nests int, removed string) string {
	body := `{"settings":{"ladder":[` +
		`{"key":"task","shape":"TASK","children":["work_package","activity"],"standalone":true,"board":true,"nests":` +
		strconv.Itoa(nests) + `},` +
		`{"key":"work_package","shape":"WORK_PACKAGE","children":["activity"]},` +
		`{"key":"activity","shape":"ACTIVITY","children":[]}]}`
	if removed != "" {
		body += `,"removed_levels":` + removed
	}
	return body + `}`
}

func (f ladderChangeFixture) levelOf(ctx context.Context, t *testing.T, id shared.ID) string {
	t.Helper()
	return readEntry(ctx, t, tenantB, id).EffectiveLevel()
}

func (f ladderChangeFixture) structurePath() string {
	return "/containers/" + f.collection.String() + "/structure"
}

// UC-WRK-47 check 6, the preview: a ladder that leaves the epic out reaches its two live epics,
// one of them with an entry below, and says where removed_levels takes them.
func TestALadderChangePreviewsWhatARemovedLevelReaches(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)

	for removed, to := range map[string]any{"": nil, `{"` + f.epic + `":"HIDE"}`: nil, `{"` + f.epic + `":"task"}`: "task"} {
		answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPost,
			f.structurePath()+":preview", withoutTheEpic(1, removed))
		if answer.Code != http.StatusOK {
			t.Fatalf("the preview with %q answered %d: %s", removed, answer.Code, answer.Body)
		}
		var preview struct {
			Narrows bool              `json:"narrows"`
			Levels  []json.RawMessage `json:"levels"`
			Relevel []struct {
				From     string `json:"from"`
				To       any    `json:"to"`
				Entries  int    `json:"entries"`
				Children int    `json:"children"`
			} `json:"relevel"`
		}
		if err := json.Unmarshal(answer.Body.Bytes(), &preview); err != nil {
			t.Fatalf("reading the preview: %v", err)
		}
		if len(preview.Relevel) != 1 || preview.Relevel[0].From != f.epic || preview.Relevel[0].To != to ||
			preview.Relevel[0].Entries != 2 || preview.Relevel[0].Children != 1 {
			t.Errorf("with %q the preview says %+v, want the epic's 2 entries, 1 with children, to %v", removed, preview.Relevel, to)
		}
		// The task keeps the epic's shape offered, so nothing narrows by shape: the epics are said
		// by relevel alone, which the save bar's reach counts.
		if preview.Narrows || len(preview.Levels) != 0 {
			t.Errorf("with %q the preview narrows %v by %d levels, want neither", removed, preview.Narrows, len(preview.Levels))
		}
	}
	if got := f.levelOf(ctx, t, f.epicA); got != f.epic {
		t.Errorf("the preview moved the epic to %q", got)
	}
}

// UC-WRK-47 check 6, Hide: the change keeps the epics where they are, on their level; put back,
// the level is offered again and they stand on it as before.
func TestAHiddenLevelsEntriesStayAndComeBackWhenItIsPutBack(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)

	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		f.structurePath(), withoutTheEpic(0, `{"`+f.epic+`":"HIDE"}`))
	if answer.Code != http.StatusOK {
		t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
	}
	for _, id := range []shared.ID{f.epicA, f.epicB} {
		if got := readEntry(ctx, t, tenantB, id); got.EffectiveLevel() != f.epic || got.Version != 1 {
			t.Errorf("the hidden epic %s now stands on %q at version %d", id, got.EffectiveLevel(), got.Version)
		}
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM outbox_event WHERE subject = $1 AND payload #> '{change_set,level}' IS NOT NULL`,
		"item/"+f.epicA.String()); n != 0 {
		t.Errorf("hiding announced %d changes of level", n)
	}

	answer = overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		f.structurePath(), boardOnEpic(f.epic))
	if answer.Code != http.StatusOK {
		t.Fatalf("putting the epic back answered %d: %s", answer.Code, answer.Body)
	}
	ladder := findIn(ctx, t, tenantB, f.collection).Structure.Values.Levels
	if len(ladder) == 0 || ladder[0].Key != f.epic {
		t.Errorf("the ladder put back is %+v", ladder)
	}
	if got := f.levelOf(ctx, t, f.epicB); got != f.epic {
		t.Errorf("the epic put back stands on %q", got)
	}
}

// UC-WRK-47 check 6, the refusal: the task does not nest, so the epic's task below it cannot
// stand under an epic become a task - levels.move_refuses_children, and nothing is written: the
// ladder keeps the epic and the epics their level.
func TestAMoveToALevelThatRefusesTheChildrenWritesNothing(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)
	before := findIn(ctx, t, tenantB, f.collection)

	for _, method := range []string{http.MethodPost, http.MethodPatch} {
		path := f.structurePath()
		if method == http.MethodPost {
			path += ":preview"
		}
		answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), method, path,
			withoutTheEpic(0, `{"`+f.epic+`":"task"}`))
		if answer.Code != http.StatusUnprocessableEntity || !strings.Contains(answer.Body.String(), "levels.move_refuses_children") {
			t.Fatalf("%s answered %d: %s", method, answer.Code, answer.Body)
		}
	}
	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch, f.structurePath(),
		withoutTheEpic(1, `{"`+f.epic+`":"activity"}`))
	if answer.Code != http.StatusUnprocessableEntity || !strings.Contains(answer.Body.String(), "levels.move_refuses_children") {
		t.Errorf("a move to another shape answered %d: %s", answer.Code, answer.Body)
	}
	answer = overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch, f.structurePath(),
		withoutTheEpic(1, `{"saga":"task"}`))
	if answer.Code != http.StatusUnprocessableEntity || !strings.Contains(answer.Body.String(), "levels.unknown") {
		t.Errorf("a level the change does not leave out answered %d: %s", answer.Code, answer.Body)
	}
	if after := findIn(ctx, t, tenantB, f.collection); after.Version != before.Version {
		t.Errorf("the refused change wrote the ladder: version %d, was %d", after.Version, before.Version)
	}
	for _, id := range []shared.ID{f.epicA, f.epicB} {
		if got := readEntry(ctx, t, tenantB, id); got.EffectiveLevel() != f.epic || got.Version != 1 {
			t.Errorf("the refused change moved %s to %q", id, got.EffectiveLevel())
		}
	}
}

// UC-WRK-47 check 6, Move to inline: with the task nesting once, both epics become tasks in the
// write; each moved entry is announced with change_set.level, recorded for offline clients and
// written into its history; the entry below and the task of its own are left alone.
func TestMoveToMovesARemovedLevelsEntriesInTheWrite(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)

	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		f.structurePath(), withoutTheEpic(1, `{"`+f.epic+`":"task"}`))
	if answer.Code != http.StatusOK {
		t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
	}
	f.movedToTask(ctx, t)
}

func (f ladderChangeFixture) movedToTask(ctx context.Context, t *testing.T) {
	t.Helper()
	for _, id := range []shared.ID{f.epicA, f.epicB} {
		got := readEntry(ctx, t, tenantB, id)
		if got.Level != "" || got.EffectiveLevel() != "task" || got.Version != 2 {
			t.Errorf("the epic %s stands on %q at version %d, want the task at 2", id, got.EffectiveLevel(), got.Version)
		}
		if n := countIn(ctx, t, `SELECT count(*) FROM outbox_event WHERE subject = $1 AND event_type = 'de.hubtask.work.item.updated.v1'
			AND payload #>> '{change_set,level,to}' = 'task'`, "item/"+id.String()); n != 1 {
			t.Errorf("%s announced %d changes of its level, want 1", id, n)
		}
		if n := countIn(ctx, t, `SELECT count(*) FROM change_log WHERE entity_id = $1 AND entity = 'item'`, id); n != 1 {
			t.Errorf("%s recorded %d changes for offline clients, want 1", id, n)
		}
		if n := countIn(ctx, t, `SELECT count(*) FROM activity_entry WHERE item_id = $1 AND verb = 'item.level_changed'`, id); n != 1 {
			t.Errorf("%s wrote %d steps of its history, want 1", id, n)
		}
	}
	for _, id := range []shared.ID{f.task, f.taskUnderA} {
		if got := readEntry(ctx, t, tenantB, id); got.Version != 1 {
			t.Errorf("the task %s was written: version %d", id, got.Version)
		}
	}
}

// UC-WRK-47 check 6, Move to by the job (contract.md §4): above the bound the write answers 202
// with the job; until it runs the epics stay on their level, hidden; each run moves one batch
// and the last ends the job.
func TestMoveToAboveTheBoundIsDoneByItsJob(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	registry, apply := ladderChangeCatalogue(ctx, t, 1, 1)

	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		f.structurePath(), withoutTheEpic(1, `{"`+f.epic+`":"task"}`))
	if answer.Code != http.StatusAccepted {
		t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
	}
	var ref struct {
		JobID string `json:"job_id"`
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &ref); err != nil || ref.JobID == "" {
		t.Fatalf("the job: %v %s", err, answer.Body)
	}
	if got := f.levelOf(ctx, t, f.epicA); got != f.epic {
		t.Errorf("the epic moved to %q before the job ran", got)
	}
	var kind, payload string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT kind, payload::text FROM job WHERE id = $1`, ref.JobID).
		Scan(&kind, &payload); err != nil {
		t.Fatalf("reading the job: %v", err)
	}
	job := queue.Job{ID: shared.ID(ref.JobID), TenantID: tenantB, Kind: queue.Kind(kind)}
	if err := json.Unmarshal([]byte(payload), &job.Payload); err != nil || job.Kind != queue.KindLevelMove {
		t.Fatalf("the job is %s: %v", kind, err)
	}
	handler := worker.LevelMoving{Apply: apply, Clock: portclock.Fixed(created)}
	runs := 0
	for repeat := true; repeat; runs++ {
		if runs > 5 {
			t.Fatal("the job did not end")
		}
		if err := write(ctx, t, tenantB, func(ctx context.Context) error {
			result, err := handler.Run(ctx, job)
			repeat = result.Repeat
			return err
		}); err != nil {
			t.Fatalf("run %d: %v", runs+1, err)
		}
	}
	if runs != 3 {
		t.Errorf("the job ran %d times, want one per epic and one that finds none left", runs)
	}
	f.movedToTask(ctx, t)
}

// A queued Move to re-reads the ladder each run: put back before the job runs, the epic is offered
// again and the job moves nothing; removed again with Move to, the new job moves the epics.
func TestALevelMoveJobSkipsALevelPutBackAndMovesItOnceRemovedAgain(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	registry, apply := ladderChangeCatalogue(ctx, t, 1, 1)
	remove := func() []byte {
		t.Helper()
		answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
			f.structurePath(), withoutTheEpic(1, `{"`+f.epic+`":"task"}`))
		if answer.Code != http.StatusAccepted {
			t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
		}
		return answer.Body.Bytes()
	}

	first := remove()
	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		f.structurePath(), boardOnEpic(f.epic))
	if answer.Code != http.StatusOK && answer.Code != http.StatusAccepted {
		t.Fatalf("putting the epic back answered %d: %s", answer.Code, answer.Body)
	}
	if runs := runLevelMove(ctx, t, apply, first); runs != 1 {
		t.Errorf("the job of the level put back ran %d times, want one that finds nothing to move", runs)
	}
	for _, id := range []shared.ID{f.epicA, f.epicB} {
		if got := readEntry(ctx, t, tenantB, id); got.EffectiveLevel() != f.epic || got.Version != 1 {
			t.Errorf("the epic put back %s was moved to %q at version %d", id, got.EffectiveLevel(), got.Version)
		}
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE job SET state = 'SUCCEEDED', finished_at = now() WHERE tenant_id = $1 AND kind = $2 AND state = 'PENDING'`,
		tenantB, string(queue.KindLevelMove)); err != nil {
		t.Fatalf("ending the first job: %v", err)
	}

	runLevelMove(ctx, t, apply, remove())
	f.movedToTask(ctx, t)
}

// runLevelMove runs the level move job a write answered 202 with until it ends, and answers how
// many runs it took.
func runLevelMove(ctx context.Context, t *testing.T, apply work.ApplyLadderChange, body []byte) int {
	t.Helper()
	var ref struct {
		JobID string `json:"job_id"`
	}
	if err := json.Unmarshal(body, &ref); err != nil || ref.JobID == "" {
		t.Fatalf("the job: %v %s", err, body)
	}
	var kind, payload string
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT kind, payload::text FROM job WHERE id = $1`, ref.JobID).
		Scan(&kind, &payload); err != nil {
		t.Fatalf("reading the job: %v", err)
	}
	job := queue.Job{ID: shared.ID(ref.JobID), TenantID: tenantB, Kind: queue.Kind(kind)}
	if err := json.Unmarshal([]byte(payload), &job.Payload); err != nil || job.Kind != queue.KindLevelMove {
		t.Fatalf("the job is %s: %v", kind, err)
	}
	handler := worker.LevelMoving{Apply: apply, Clock: portclock.Fixed(created)}
	runs := 0
	for repeat := true; repeat; runs++ {
		if runs > 12 {
			t.Fatal("the job did not end")
		}
		if err := write(ctx, t, tenantB, func(ctx context.Context) error {
			result, err := handler.Run(ctx, job)
			repeat = result.Repeat
			return err
		}); err != nil {
			t.Fatalf("run %d: %v", runs+1, err)
		}
	}
	return runs
}

// UC-WRK-47 checks 6 and 13: epics moved to the task, the board's level, stand in the column of
// their status or completion, whether the write moved them or its job did - the same board.
func TestEntriesMovedOntoTheBoardsLevelArePlacedAlikeInlineAndByTheJob(t *testing.T) {
	ctx := context.Background()
	board := func(f boardLevelFixture) map[shared.ID]shared.ID {
		t.Helper()
		got := map[shared.ID]shared.ID{}
		for _, id := range []shared.ID{f.taskOpen, f.taskDone, f.epicOpen, f.epicDone, f.epicDoing} {
			got[id] = readEntry(ctx, t, tenantB, id).BucketID
		}
		return got
	}
	want := func(f boardLevelFixture) map[shared.ID]shared.ID {
		return map[shared.ID]shared.ID{
			f.taskOpen: f.open.ID, f.taskDone: f.done.ID, f.epicOpen: f.open.ID, f.epicDone: f.done.ID, f.epicDoing: f.open.ID,
		}
	}
	body := func(f boardLevelFixture) string { return withoutTheEpic(1, `{"`+f.epic+`":"task"}`) }

	inline := seedBoardLevelFixture(ctx, t)
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)
	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		"/containers/"+inline.collection.String()+"/structure", body(inline))
	if answer.Code != http.StatusOK {
		t.Fatalf("the inline change answered %d: %s", answer.Code, answer.Body)
	}

	queued := seedBoardLevelFixture(ctx, t)
	registry, apply := ladderChangeCatalogue(ctx, t, 1, 1)
	answer = overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		"/containers/"+queued.collection.String()+"/structure", body(queued))
	if answer.Code != http.StatusAccepted {
		t.Fatalf("the queued change answered %d: %s", answer.Code, answer.Body)
	}
	if !queued.placing(ctx, t) {
		t.Error("the ladder is not marked placing while the job moves entries onto the board's level")
	}
	runLevelMove(ctx, t, apply, answer.Body.Bytes())
	if queued.placing(ctx, t) {
		t.Error("the ladder is still marked placing after the job")
	}

	for name, f := range map[string]boardLevelFixture{"inline": inline, "by the job": queued} {
		got, expected := board(f), want(f)
		for id, column := range expected {
			if got[id] != column {
				t.Errorf("moved %s, %s stands in %q, want %q", name, id, got[id], column)
			}
		}
		if readEntry(ctx, t, tenantB, f.epicDoing).EffectiveLevel() != "task" {
			t.Errorf("moved %s, the epic is not a task", name)
		}
	}
}

// A write that moves the board's level and a removed level's entries, both above the bound,
// answers one job, which does both: the tasks become epics, the board's new level, and every epic
// stands in the column of its status or completion; board_placing holds until the job ends.
func TestABoardLevelChangeAndAMoveToAboveTheBoundAreOneJob(t *testing.T) {
	ctx := context.Background()
	f := seedBoardLevelFixture(ctx, t)
	registry, apply := ladderChangeCatalogue(ctx, t, 1, 1)
	body := `{"settings":{"ladder":[` +
		`{"key":"` + f.epic + `","shape":"TASK","children":["work_package","activity"],"standalone":true,"board":true},` +
		`{"key":"work_package","shape":"WORK_PACKAGE","children":["activity"]},` +
		`{"key":"activity","shape":"ACTIVITY","children":[]}]},"removed_levels":{"task":"` + f.epic + `"}}`
	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		"/containers/"+f.collection.String()+"/structure", body)
	if answer.Code != http.StatusAccepted {
		t.Fatalf("the change answered %d: %s", answer.Code, answer.Body)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM job WHERE tenant_id = $1 AND state = 'PENDING'
		AND kind IN ('structure.board_placement', 'structure.level_move') AND payload::text LIKE '%' || $2 || '%'`,
		tenantB, f.collection.String()); n != 1 {
		t.Errorf("the write queued %d jobs, want one", n)
	}
	if !f.placing(ctx, t) {
		t.Error("the ladder is not marked placing while the job runs")
	}
	runLevelMove(ctx, t, apply, answer.Body.Bytes())
	for id, column := range map[shared.ID]shared.ID{
		f.taskOpen: f.open.ID, f.taskDone: f.done.ID, f.epicOpen: f.open.ID, f.epicDone: f.done.ID, f.epicDoing: f.open.ID,
	} {
		if got := readEntry(ctx, t, tenantB, id); got.EffectiveLevel() != f.epic || got.BucketID != column {
			t.Errorf("%s stands on %q in %q, want the epic in %q", id, got.EffectiveLevel(), got.BucketID, column)
		}
	}
	if f.placing(ctx, t) {
		t.Error("the ladder is still marked placing")
	}
}

// L-5 through the whole run: a task below the epic's task makes a run of three once the epic is a
// task - refused where the task nests once, though each link alone allows it, and moved where it
// nests twice.
func TestMoveToHoldsTheTargetsNestingThroughARunOfThree(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)
	under := readEntry(ctx, t, tenantB, f.taskUnderA)
	deepest := taskIn(tenantB, authorB, f.collection, freshID(t), freshName(t), "a0")
	deepest.ParentID, deepest.Path, deepest.Depth = under.ID, under.ChildPath(deepest.ID), 3
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, deepest)
		return err
	}); err != nil {
		t.Fatalf("seeding the third task: %v", err)
	}

	answer := overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		f.structurePath(), withoutTheEpic(1, `{"`+f.epic+`":"task"}`))
	if answer.Code != http.StatusUnprocessableEntity || !strings.Contains(answer.Body.String(), "levels.move_refuses_children") {
		t.Fatalf("a run of three where the task nests once answered %d: %s", answer.Code, answer.Body)
	}
	if got := f.levelOf(ctx, t, f.epicA); got != f.epic {
		t.Errorf("the refused change moved the epic to %q", got)
	}
	answer = overRESTAs(ctx, t, registry, structureActor(tenantB, authorB), http.MethodPatch,
		f.structurePath(), withoutTheEpic(2, `{"`+f.epic+`":"task"}`))
	if answer.Code != http.StatusOK {
		t.Fatalf("a run of three where the task nests twice answered %d: %s", answer.Code, answer.Body)
	}
	if got := f.levelOf(ctx, t, f.epicA); got != "task" {
		t.Errorf("the epic stands on %q, want the task", got)
	}
}

// Premise 116 against PostgreSQL: the structure preview judges a ladder by the levels the
// workspace holds, so a rung naming a level not yet created - one a configuration document creates
// in the same plan - is refused levels.unknown before anything is read.
func TestAStructurePreviewRefusesALevelTheWorkspaceDoesNotHoldYet(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO membership (id, tenant_id, account_id, scope_type, role)
		VALUES ($1, $2, $3, 'TENANT', 'OWNER')`, freshID(t).String(), tenant.String(), author.String()); err != nil {
		t.Fatalf("seeding the owner: %v", err)
	}
	registry, _ := ladderChangeCatalogue(ctx, t, 0, 0)
	ladder := []any{
		map[string]any{"key": "story", "shape": "TASK", "children": []any{"task"}, "standalone": true},
		map[string]any{"key": "task", "shape": "TASK", "children": []any{"work_package", "activity"}, "board": true},
		map[string]any{"key": "work_package", "shape": "WORK_PACKAGE", "children": []any{"activity"}},
		map[string]any{"key": "activity", "shape": "ACTIVITY", "children": []any{}},
	}
	actor := structureActor(tenant, author)
	actor.Scopes = append(actor.Scopes, "workspace:manage")
	_, err := registry.Invoke(ctx, work.PreviewWorkspaceStructureName, actor,
		usecase.Input{"settings": map[string]any{"ladder": ladder}})
	var refusal *shared.Error
	if !errors.As(err, &refusal) || refusal.DetailCode != "levels.unknown" || refusal.Params["key"] != "story" {
		t.Errorf("the preview of a ladder naming a level not yet created = %v, want levels.unknown for story", err)
	}
}
