// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// batchedMapping is the mapping whose batches of a change of the board level move the entries
// queued for them, at most limit a call, and keep the board level each was asked for.
type batchedMapping struct {
	*mapping
	clear    []repository.MovedEntry
	byStatus map[string][]repository.MovedEntry
	unplaced map[bool][]repository.MovedEntry
	asked    []string
}

func take(queue *[]repository.MovedEntry, limit int) []repository.MovedEntry {
	n := min(limit, len(*queue))
	moved := (*queue)[:n]
	*queue = (*queue)[n:]
	return moved
}

func (b *batchedMapping) ClearBoardColumns(_ context.Context, _ shared.ID, level string, limit int, _ time.Time) ([]repository.MovedEntry, error) {
	b.asked = append(b.asked, level)
	return take(&b.clear, limit), nil
}

func (b *batchedMapping) PlaceByStatusBatch(_ context.Context, _ shared.ID, _, status string, _ shared.ID, limit int, _ time.Time) ([]repository.MovedEntry, error) {
	queue := b.byStatus[status]
	moved := take(&queue, limit)
	b.byStatus[status] = queue
	return moved, nil
}

func (b *batchedMapping) PlaceUnplacedBatch(_ context.Context, _ shared.ID, _ string, completed bool, _ shared.ID, limit int, _ time.Time) ([]repository.MovedEntry, error) {
	queue := b.unplaced[completed]
	moved := take(&queue, limit)
	b.unplaced[completed] = queue
	return moved, nil
}

// itemBatch answers FindMany from the items fake.
type itemBatch struct{ items *items }

func (b itemBatch) FindMany(_ context.Context, ids []shared.ID) ([]domain.WorkItem, error) {
	var out []domain.WorkItem
	for _, id := range ids {
		if item, ok := b.items.stored[id]; ok {
			out = append(out, item)
		}
	}
	return out, nil
}

// placementOf is a board of three columns, a status mapped to the middle one, and the collection
// marked board_placing: one entry leaves the columns of the former level, one goes into its
// status's column and one, completed, into the done column.
func placementOf(h *placementHarness) (BoardPlacement, *batchedMapping, *structureStore) {
	board := &buckets{stored: map[shared.ID]domain.Bucket{}}
	threeColumnBoard(board)
	statuses := &batchedMapping{
		mapping:  &mapping{rows: []domain.ColumnStatus{{BucketID: doingColumn, Status: "review"}}},
		clear:    []repository.MovedEntry{{ID: sourceTaskID, Version: 2, From: doingColumn}},
		byStatus: map[string][]repository.MovedEntry{"review": {{ID: targetTaskID, Version: 2}}},
		unplaced: map[bool][]repository.MovedEntry{true: {{ID: movedPackID, Version: 2}}},
	}
	collection := h.containers.stored[collectionID]
	collection.Structure.Values.BoardPlacing = true
	h.containers.stored[collectionID] = collection
	structures := newStructureStore(h.containers)
	return BoardPlacement{
		Boards: Boards{Buckets: board, Statuses: statuses},
		Structure: StructureResolver{
			Containers: h.containers, Structures: structures, Profiles: &profiles{rows: seededProfiles()},
		},
		Items: itemBatch{items: h.items}, Events: h.events, Changes: h.changes, HLC: &hlcSource{}, IDs: &ids{},
		Jobs: &jobs{}, Batch: 1,
	}, statuses, structures
}

// application.md §2.2: the job places a batch a run, announcing each entry's new column, and the
// run that finds nothing left clears the collection's mark and tells offline clients its structure.
func TestTheBoardPlacementJobPlacesABatchARunAndClearsTheMark(t *testing.T) {
	h := newPlacementHarness()
	placement, statuses, structures := placementOf(h)
	if !placement.Wired() {
		t.Fatal("the placement is not wired")
	}
	ctx := context.Background()
	cmd := BoardPlacementCommand{Layer: collectionID, Collections: []shared.ID{collectionID}}

	wantColumns := []shared.ID{"", doingColumn, doneColumn}
	for run, want := range wantColumns {
		done, err := placement.Run(ctx, placementActor(), cmd, now)
		if err != nil || done {
			t.Fatalf("run %d: done %v, %v", run, done, err)
		}
		if len(h.events.appended) != run+1 || len(h.changes.recorded) != run+1 {
			t.Fatalf("run %d: %d events, %d changes", run, len(h.events.appended), len(h.changes.recorded))
		}
		if got := h.events.appended[run]; got.Type != event.ItemUpdated {
			t.Errorf("run %d announced %s", run, got.Type)
		}
		change := h.changes.recorded[run]
		if change.Field != domain.FieldBucketID || change.Payload[domain.FieldBucketID] != idOrNil(want) || change.ContainerID != collectionID {
			t.Errorf("run %d recorded %+v, want column %v", run, change, idOrNil(want))
		}
	}
	if len(structures.written) != 0 {
		t.Fatal("a run with entries left cleared the mark")
	}

	done, err := placement.Run(ctx, placementActor(), cmd, now)
	if err != nil || !done {
		t.Fatalf("the last run: done %v, %v", done, err)
	}
	if len(structures.written) != 1 || h.containers.stored[collectionID].Structure.Values.BoardPlacing {
		t.Fatalf("the mark: %d writes, placing %v", len(structures.written), h.containers.stored[collectionID].Structure.Values.BoardPlacing)
	}
	last := h.changes.recorded[len(h.changes.recorded)-1]
	if last.Entity != containerTarget || last.EntityID != collectionID || last.Field != structureField {
		t.Errorf("the structure's change: %+v", last)
	}
	for _, level := range statuses.asked {
		if level != "" {
			t.Errorf("a batch was asked for the level %q, not the system task's", level)
		}
	}

	// A run after a later write already cleared the mark writes nothing more.
	recorded := len(h.changes.recorded)
	if done, err := placement.Run(ctx, placementActor(), cmd, now); err != nil || !done || len(structures.written) != 1 || len(h.changes.recorded) != recorded {
		t.Errorf("a second last run: done %v, %v, %d writes", done, err, len(structures.written))
	}
}

// The workspace's ladder carries the mark when the layer is zero; the last run clears it there and
// tells offline clients each board's structure. A layer gone since is left.
func TestTheBoardPlacementClearsTheWorkspacesMark(t *testing.T) {
	h := newPlacementHarness()
	placement, statuses, structures := placementOf(h)
	statuses.clear, statuses.byStatus, statuses.unplaced = nil, map[string][]repository.MovedEntry{}, map[bool][]repository.MovedEntry{}
	structures.workspace.Layer.Values.BoardPlacing = true
	ctx := context.Background()
	done, err := placement.Run(ctx, placementActor(), BoardPlacementCommand{Collections: []shared.ID{collectionID}}, now)
	if err != nil || !done {
		t.Fatalf("done %v, %v", done, err)
	}
	if structures.workspace.Layer.Values.BoardPlacing || structures.version != 2 {
		t.Errorf("the workspace's mark: placing %v at version %d", structures.workspace.Layer.Values.BoardPlacing, structures.version)
	}
	if len(h.changes.recorded) != 1 || h.changes.recorded[0].EntityID != collectionID {
		t.Errorf("the boards' structures: %+v", h.changes.recorded)
	}

	gone := shared.MustParseID("0192f000-0000-7000-8000-0000000b0fff")
	if done, err := placement.Run(ctx, placementActor(), BoardPlacementCommand{Layer: gone, Collections: []shared.ID{collectionID}}, now); err != nil || !done {
		t.Errorf("a layer gone since: done %v, %v", done, err)
	}
	if len(h.changes.recorded) != 1 {
		t.Error("a layer gone since recorded a structure")
	}
}

// Inline, the write places every entry at once and queues nothing; above the bound it queues the
// job for the layer and the boards.
func TestTheBoardPlacementSettlesInlineOrQueues(t *testing.T) {
	ctx := context.Background()
	h := newPlacementHarness()
	placement, _, _ := placementOf(h)
	job, err := placement.settle(ctx, placementActor(), collectionID, boardMove{collections: []shared.ID{collectionID}}, now)
	if err != nil || !job.IsZero() || len(h.events.appended) != 3 {
		t.Fatalf("inline: job %v, %v, %d events", job, err, len(h.events.appended))
	}
	queued := placement.Jobs.(*jobs)
	job, err = placement.settle(ctx, placementActor(), collectionID, boardMove{collections: []shared.ID{collectionID}, queued: true}, now)
	if err != nil || job.IsZero() || len(queued.enqueued) != 1 {
		t.Fatalf("queued: job %v, %v, %d jobs", job, err, len(queued.enqueued))
	}
	out := map[string]any{}
	boardJobOutput(out, job)
	if out["board_placement_queued"] != true || out["job_id"] != job.String() {
		t.Errorf("the answer: %v", out)
	}
	if audit := boardMoveAudit(boardMove{collections: []shared.ID{collectionID}, queued: true}); len(audit) != 2 || audit[1].To != "QUEUED" {
		t.Errorf("the audit: %+v", audit)
	}
}

// A board's types are the system task, the registry's task types and the scheme's types that are
// not of another shape; the board's workflows join the statuses of those in force.
func TestTheBoardsTypesAndWorkflows(t *testing.T) {
	ctx := context.Background()
	schemes := []domain.WorkflowScheme{
		{ContainerID: hubID, WorkflowKey: "review"},
		{ContainerID: hubID, EntryType: "bug", WorkflowKey: "review"},
		{ContainerID: hubID, EntryType: "step", WorkflowKey: "review"},
	}
	types := &entryTypes{rows: []domain.EntryType{
		{Key: "story", Level: domain.ItemTask}, {Key: "step", Level: domain.ItemWorkPackage},
	}}
	got, err := BoardTypesOf(ctx, types, schemes)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{domain.SystemEntryTypeKey(domain.ItemTask), "story", "bug"}
	if len(got) != len(want) {
		t.Fatalf("the board's types %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("the board's types %v, want %v", got, want)
		}
	}
	if alone, _ := BoardTypesOf(ctx, nil, schemes); len(alone) != 3 || alone[2] != "step" {
		t.Errorf("without a registry: %v", alone)
	}

	collection := domain.Container{ID: collectionID, ParentID: hubID, Type: domain.ContainerCollection}
	if shape, err := (WorkflowGate{}).OnBoard(ctx, collection, types); err != nil || shape != nil {
		t.Errorf("unwired: %v, %v", shape, err)
	}
	if shape, err := (WorkflowGate{Workflows: &workflowStore{rows: []domain.Workflow{reviewWorkflow()}}}).OnBoard(ctx, collection, types); err != nil || shape != nil {
		t.Errorf("without a scheme: %v, %v", shape, err)
	}
	gate := WorkflowGate{Workflows: &workflowStore{rows: []domain.Workflow{reviewWorkflow()}, schemes: schemes}}
	shape, err := gate.OnBoard(ctx, collection, types)
	if err != nil || shape == nil || shape.Initial != "todo" || len(shape.Statuses) != len(reviewWorkflow().Published.Statuses) {
		t.Errorf("under the review workflow: %+v, %v", shape, err)
	}
}

// A structure write that moves a collection's board level reaches its board: the entries in the
// former level's columns and every entry of the new level count toward the inline bound, above
// which a job places them. A write that leaves the levels alone reaches no board.
func TestAChangeOfTheBoardLevelIsPlacedInlineOrQueued(t *testing.T) {
	ctx := context.Background()
	h := newPlacementHarness()
	placement, statuses, _ := placementOf(h)
	ladder, definitions := levelLadder()
	placement.Structure.Levels = levelRows{rows: definitions}
	placement.Boards.Ladders = Ladders{Profiles: &profiles{rows: seededProfiles()}, Structure: placement.Structure}
	statuses.cells = []domain.BoardCell{{BucketID: todoColumn, Count: 3}, {Count: 2}}

	before := h.containers.stored[collectionID]
	if levels, boards, err := placement.boardsBefore(ctx, placement.Structure.within(repository.LayerRead), before, []domain.StructureSetting{domain.SettingViews}); err != nil || levels != nil || boards != nil {
		t.Fatalf("a write leaving the levels alone: %v, %v, %v", levels, boards, err)
	}
	levels, boards, err := placement.boardsBefore(ctx, placement.Structure.within(repository.LayerRead), before, []domain.StructureSetting{domain.SettingLevels})
	if err != nil || len(boards) != 1 || levels[collectionID] != "" {
		t.Fatalf("the board before: %v, %v, %v", levels, boards, err)
	}

	for i := range ladder {
		ladder[i].Board = ladder[i].Key == "epic"
	}
	after := before
	after.Structure.Values.Levels = ladder
	for _, tc := range []struct {
		inline int
		queued bool
	}{{10, false}, {5, true}} {
		placement.InlineUpTo = tc.inline
		move, err := placement.changed(ctx, placement.Structure.within(repository.LayerRead), boards, levels, after)
		if err != nil {
			t.Fatal(err)
		}
		if len(move.collections) != 1 || move.queued != tc.queued {
			t.Errorf("up to %d inline: %+v", tc.inline, move)
		}
	}
	if move, err := placement.changed(ctx, placement.Structure.within(repository.LayerRead), boards, levels, before); err != nil || len(move.collections) != 0 {
		t.Errorf("the same board level: %+v, %v", move, err)
	}
}
