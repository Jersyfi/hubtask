// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

// Columns as the list's structure (application.md §2.7, contract.md §6.2): adding columns makes an
// open and a done column and places the board level's entries by completion; the views stay.

func newAddColumns(h *switchHarness) AddColumns {
	return AddColumns{Columns: h.switcher.Columns, Workspaces: h.switcher.Workspaces, Renderer: h.switcher.Renderer}
}

// Adding columns to a list: two columns, the completed entries in the done one and the open ones
// in the other, each placed entry recorded, the collection answered, the audit with its counts.
func TestAddingColumnsGivesAListAnOpenAndADoneColumn(t *testing.T) {
	h := newSwitchHarness()
	out, err := newAddColumns(h).Descriptor().Handler.Invoke(t.Context(), actor(), usecase.Input{"collection_id": collectionID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if out["id"] != collectionID.String() || out["type"] != string(domain.ContainerCollection) {
		t.Fatalf("answer %+v, want the collection", out)
	}
	board, err := h.buckets.List(t.Context(), collectionID)
	if err != nil || len(board) != 2 || board[0].IsDoneBucket || !board[1].IsDoneBucket {
		t.Fatalf("board %+v (%v), want an open and a done column", board, err)
	}
	want := []placedByStatus{{completed: true, from: unplaced, column: board[1].ID}, {completed: false, from: unplaced, column: board[0].ID}}
	if len(h.board.placed) != 2 || h.board.placed[0] != want[0] || h.board.placed[1] != want[1] {
		t.Fatalf("placed %+v, want the completed into the done column and the open into the other", h.board.placed)
	}
	if h.eventsOf(event.BucketCreated) != 2 {
		t.Errorf("events %+v, want each column announced", h.events.appended)
	}
	if len(h.audit.entries) != 1 || h.audit.entries[0].Action != ColumnsAddedAction {
		t.Fatalf("audit %+v, want board.columns_added", h.audit.entries)
	}
	changes := h.audit.entries[0].Changes
	created, _ := changes["columns_created"].(map[string]any)
	placed, _ := changes["entries_placed"].(map[string]any)
	placing, _ := changes["board_placement"].(map[string]any)
	if created["to"] != "2" || placed["to"] != "7" || placing["to"] != "INLINE" {
		t.Errorf("audited %+v, want two columns and seven entries placed inline", changes)
	}
}

// Above limits.max_relevel_sync the entries are left to the board-placement job S1's level change
// queues, for this collection alone; the request places none of them.
func TestAddingColumnsAboveTheLimitQueuesTheBoardPlacement(t *testing.T) {
	h := newSwitchHarness()
	h.board.cells = []domain.BoardCell{{Count: 2}, {Count: 1, Completed: true}}
	queued := &jobs{}
	add := newAddColumns(h)
	add.Placement = BoardPlacement{Jobs: queued, InlineUpTo: 2}
	if _, err := add.Execute(t.Context(), actor(), collectionID); err != nil {
		t.Fatal(err)
	}
	if len(h.board.placed) != 0 {
		t.Fatalf("placed %+v, want nothing placed in the request", h.board.placed)
	}
	want := queue.BoardPlacement(tenantID, collectionID, []shared.ID{collectionID})
	if len(queued.enqueued) != 1 || queued.enqueued[0].Kind != queue.KindBoardPlacement ||
		queued.enqueued[0].DedupeKey != want.DedupeKey {
		t.Fatalf("enqueued %+v, want the board placement of this collection", queued.enqueued)
	}
	placing, _ := h.audit.entries[0].Changes["board_placement"].(map[string]any)
	if placing["to"] != "QUEUED" {
		t.Errorf("audited %+v, want the placement queued", h.audit.entries[0].Changes)
	}
	if columns, _ := h.buckets.List(t.Context(), collectionID); len(columns) != 2 {
		t.Errorf("columns %+v, want both made in the request", columns)
	}
}

// Above the limit the answer names the job, as a structure write's does: the REST door answers 202
// with it (board_placement_queued); at the limit the answer is the collection alone.
func TestAddingColumnsAboveTheLimitAnswersTheJob(t *testing.T) {
	for _, tc := range []struct {
		name   string
		cells  []domain.BoardCell
		queued bool
	}{
		{"above the limit", []domain.BoardCell{{Count: 2}, {Count: 1, Completed: true}}, true},
		{"at the limit", []domain.BoardCell{{Count: 2}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newSwitchHarness()
			h.board.cells = tc.cells
			add := newAddColumns(h)
			add.Placement = BoardPlacement{Jobs: &jobs{}, InlineUpTo: 2}
			out, err := add.Descriptor().Handler.Invoke(t.Context(), actor(), usecase.Input{"collection_id": collectionID.String()})
			if err != nil {
				t.Fatal(err)
			}
			if out["id"] != collectionID.String() {
				t.Fatalf("answer %+v, want the collection", out)
			}
			_, queued := out["board_placement_queued"]
			if queued != tc.queued {
				t.Fatalf("answer %+v, board_placement_queued %v, want %v", out, queued, tc.queued)
			}
			if tc.queued && out["job_id"] != "0192f000-0000-7000-8000-0000000000b1" {
				t.Errorf("job_id %v, want the queued job", out["job_id"])
			}
		})
	}
}

// At the limit the request places the entries itself.
func TestAddingColumnsAtTheLimitPlacesInline(t *testing.T) {
	h := newSwitchHarness()
	h.board.cells = []domain.BoardCell{{Count: 2}}
	queued := &jobs{}
	add := newAddColumns(h)
	add.Placement = BoardPlacement{Jobs: queued, InlineUpTo: 2}
	if _, err := add.Execute(t.Context(), actor(), collectionID); err != nil {
		t.Fatal(err)
	}
	if len(queued.enqueued) != 0 || len(h.board.placed) != 2 {
		t.Fatalf("enqueued %+v, placed %+v, want the entries placed in the request", queued.enqueued, h.board.placed)
	}
}

// Refused (UC-WRK-05 check 11): a collection with columns, a workflow running for tasks, a hub,
// and whoever may not shape the collection - nothing written in each case.
func TestAddingColumnsIsRefused(t *testing.T) {
	tests := []struct {
		name    string
		arrange func(*switchHarness, *AddColumns)
		detail  string
	}{
		{"columns already there", func(h *switchHarness, _ *AddColumns) { threeColumnBoard(h.buckets) }, "board.columns_exist"},
		{"a workflow running for tasks", func(_ *switchHarness, add *AddColumns) {
			add.Workflow = WorkflowGate{Workflows: hubWorkflows{
				rows:    []domain.Workflow{{Key: "service"}},
				schemes: []domain.WorkflowScheme{{ContainerID: hubID, WorkflowKey: "service"}},
			}}
		}, "board.workflow_runs"},
		{"a hub", func(h *switchHarness, _ *AddColumns) {
			hub := h.containers.stored[collectionID]
			hub.Type, hub.ParentID = domain.ContainerHub, ""
			h.containers.stored[collectionID] = hub
		}, "board.no_columns"},
		{"somebody who may not shape it", func(h *switchHarness, _ *AddColumns) { h.authorizer.err = shared.ErrForbidden }, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newSwitchHarness()
			add := newAddColumns(h)
			tt.arrange(h, &add)
			inserted := len(h.buckets.inserted)
			_, err := add.Execute(t.Context(), actor(), collectionID)
			if err == nil || detail(err) != tt.detail {
				t.Fatalf("err %v, want the refusal %q", err, tt.detail)
			}
			if tt.detail == "board.columns_exist" && !errors.Is(err, shared.ErrConflict) {
				t.Errorf("err %v, want a conflict", err)
			}
			if len(h.buckets.inserted) != inserted || len(h.board.placed) != 0 || len(h.audit.entries) != 0 {
				t.Fatal("a refused addition wrote something")
			}
		})
	}
}
