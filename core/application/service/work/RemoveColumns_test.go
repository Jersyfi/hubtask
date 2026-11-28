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
)

func newRemoveColumns(h *switchHarness) RemoveColumns {
	return RemoveColumns{Columns: h.switcher.Columns}
}

// Removing columns takes every column off, the done one last; the entries stand in no column and
// keep their completion and status, the collection is answered and the removal audited.
func TestRemovingColumnsTakesThemOffTheDoneOneLast(t *testing.T) {
	h := newSwitchHarness()
	threeColumnBoard(h.buckets)
	out, err := newRemoveColumns(h).Descriptor().Handler.Invoke(t.Context(), actor(), usecase.Input{"collection_id": collectionID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if out["id"] != collectionID.String() {
		t.Fatalf("answer %+v, want the collection", out)
	}
	if len(h.buckets.moved) != 3 || h.buckets.moved[2].source != doneColumn {
		t.Fatalf("moved %+v, want the done column's entries last", h.buckets.moved)
	}
	for _, move := range h.buckets.moved {
		if !move.target.IsZero() {
			t.Errorf("entries of %s went into %s, want no column", move.source, move.target)
		}
	}
	if left, _ := h.buckets.List(t.Context(), collectionID); len(left) != 0 {
		t.Errorf("columns left: %+v", left)
	}
	if len(h.board.completedIn) != 0 || len(h.board.placed) != 0 || len(h.board.statused) != 0 {
		t.Error("removing columns changed a completion or a status")
	}
	if h.eventsOf(event.BucketDeleted) != 3 {
		t.Errorf("%d deletions announced, want three", h.eventsOf(event.BucketDeleted))
	}
	if len(h.audit.entries) != 1 || h.audit.entries[0].Action != ColumnsRemovedAction {
		t.Fatalf("audit %+v, want board.columns_removed", h.audit.entries)
	}
	removed, _ := h.audit.entries[0].Changes["columns_removed"].(map[string]any)
	if removed["to"] != "3" {
		t.Errorf("audited %+v, want three columns removed", h.audit.entries[0].Changes)
	}
}

// Refused: a list without columns, a workflow running for tasks, and whoever may not shape the
// collection - nothing written in each case.
func TestRemovingColumnsIsRefused(t *testing.T) {
	tests := []struct {
		name    string
		arrange func(*switchHarness, *RemoveColumns)
		detail  string
	}{
		{"no columns", func(*switchHarness, *RemoveColumns) {}, "board.no_columns"},
		{"a workflow running for tasks", func(h *switchHarness, remove *RemoveColumns) {
			threeColumnBoard(h.buckets)
			remove.Workflow = WorkflowGate{Workflows: hubWorkflows{
				rows:    []domain.Workflow{{Key: "service"}},
				schemes: []domain.WorkflowScheme{{ContainerID: hubID, WorkflowKey: "service"}},
			}}
		}, "board.workflow_runs"},
		{"somebody who may not shape it", func(h *switchHarness, _ *RemoveColumns) {
			threeColumnBoard(h.buckets)
			h.authorizer.err = shared.ErrForbidden
		}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newSwitchHarness()
			remove := newRemoveColumns(h)
			tt.arrange(h, &remove)
			_, err := remove.Execute(t.Context(), actor(), collectionID)
			if err == nil || detail(err) != tt.detail {
				t.Fatalf("err %v, want the refusal %q", err, tt.detail)
			}
			if tt.detail == "board.no_columns" && !errors.Is(err, shared.ErrConflict) {
				t.Errorf("err %v, want a conflict", err)
			}
			if len(h.buckets.moved) != 0 || len(h.buckets.written) != 0 || len(h.audit.entries) != 0 {
				t.Fatal("a refused removal wrote something")
			}
		})
	}
}
