// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

var (
	deepParentID = shared.MustParseID("0192f000-0000-7000-8000-000000000711")
	phaseID      = shared.MustParseID("0192f000-0000-7000-8000-000000000712")
	innerPhaseID = shared.MustParseID("0192f000-0000-7000-8000-000000000713")
	outerPhaseID = shared.MustParseID("0192f000-0000-7000-8000-000000000714")
)

// withPhases puts the level harness's collection on a ladder whose phase nests once (L-5): a
// task holds phases and work packages, a phase holds work packages.
func withPhases(h *levelHarness) {
	ladder := []domain.Level{
		{Type: domain.ItemTask, Key: "task", Children: []string{"phase", "work_package"}, Standalone: true, Board: true},
		{Type: domain.ItemWorkPackage, Key: "phase", Children: []string{"work_package"}, Nests: 1},
		{Type: domain.ItemWorkPackage, Key: "work_package", Children: []string{"activity"}},
		{Type: domain.ItemActivity, Key: "activity", Children: []string{}},
	}
	definitions := append(domain.SystemLevels(),
		domain.LevelDefinition{Key: "phase", Shape: domain.ItemWorkPackage, Rank: "a2", Children: []string{"work_package"}, Nests: 1})
	collection := h.containers.stored[collectionID]
	collection.Structure.Values.Levels = ladder
	h.containers.stored[collectionID] = collection
	resolver := h.writer.Gate.Structure
	resolver.Levels = levelRows{rows: definitions}
	h.writer.Gate.Structure = resolver
}

func (h *levelHarness) move(cmd MoveWorkItemCommand) error {
	_, err := MoveWorkItem{Placement: h.writer}.Execute(context.Background(), placementActor(), cmd)
	return err
}

// L-3 by the subtree: an entry moves with everything below it, so the deepest entry below must
// still stand at depth twelve at most. The source task holds a work package holding an activity,
// three levels: under an epic at depth nine its activity lands at twelve, under one at ten at
// thirteen, refused items.depth_exceeded with nothing written.
func TestAMovedSubtreeStaysWithinTheDepth(t *testing.T) {
	for _, tc := range []struct {
		name  string
		depth int
		code  string
	}{
		{"the deepest entry at twelve", 9, ""},
		{"the deepest entry at thirteen", 10, "items.depth_exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newLevelHarness()
			deep := placedItem(deepParentID, domain.ItemTask, "", domain.RootPath(deepParentID), tc.depth)
			deep.Level = "epic"
			h.items.stored[deepParentID] = deep
			err := h.move(MoveWorkItemCommand{ItemID: sourceTaskID, TargetParentID: deepParentID, ParentGiven: true})
			if tc.code == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				if moved := h.items.stored[sourceTaskID]; moved.ParentID != deepParentID {
					t.Errorf("the task stands under %s", moved.ParentID)
				}
				return
			}
			ladderRefused(t, err, tc.code)
			if !h.items.stored[sourceTaskID].ParentID.IsZero() || len(h.events.appended) != 0 {
				t.Error("the refused move wrote")
			}
		})
	}
}

// D-7 on a move with target_level: the entry's new level must allow its children's levels, as a
// change of level asks. A story holds nothing, so the source task holding a work package is
// refused items.level_refuses_children; the epic, holding tasks, takes a task without children.
func TestAMoveToAnotherLevelKeepsItsChildrenAllowed(t *testing.T) {
	h := newLevelHarness()
	err := h.move(MoveWorkItemCommand{ItemID: sourceTaskID, TargetCollectionID: collectionID, ParentGiven: true, TargetLevel: "story"})
	ladderRefused(t, err, "items.level_refuses_children")
	if h.items.stored[sourceTaskID].Level != "" || len(h.events.appended) != 0 {
		t.Error("the refused move wrote")
	}
	if err := h.move(MoveWorkItemCommand{ItemID: targetTaskID, TargetCollectionID: collectionID, ParentGiven: true, TargetLevel: "story"}); err != nil {
		t.Errorf("a task without children was refused: %v", err)
	}
}

// L-5 by the subtree: a phase holding a phase moved under a phase makes the inner one stand twice
// under its own level where the rung nests once - refused items.nesting_too_deep; moved under the
// task, the inner phase stands once under a phase, as the rung allows.
func TestAMovedSubtreeKeepsItsNestingWithinTheRung(t *testing.T) {
	h := newLevelHarness()
	withPhases(h)
	target := h.items.stored[targetTaskID]
	outer := placedItem(outerPhaseID, domain.ItemWorkPackage, targetTaskID, target.ChildPath(outerPhaseID), 2)
	outer.Level = "phase"
	source := h.items.stored[sourceTaskID]
	phase := placedItem(phaseID, domain.ItemWorkPackage, sourceTaskID, source.ChildPath(phaseID), 2)
	phase.Level = "phase"
	inner := placedItem(innerPhaseID, domain.ItemWorkPackage, phaseID, phase.ChildPath(innerPhaseID), 3)
	inner.Level = "phase"
	h.items.stored[outerPhaseID], h.items.stored[phaseID], h.items.stored[innerPhaseID] = outer, phase, inner

	err := h.move(MoveWorkItemCommand{ItemID: phaseID, TargetParentID: outerPhaseID, ParentGiven: true})
	ladderRefused(t, err, "items.nesting_too_deep")
	if h.items.stored[phaseID].ParentID != sourceTaskID || len(h.events.appended) != 0 {
		t.Error("the refused move wrote")
	}
	if err := h.move(MoveWorkItemCommand{ItemID: phaseID, TargetParentID: targetTaskID, ParentGiven: true}); err != nil {
		t.Errorf("the phases under the task were refused: %v", err)
	}
}

// A move that changes nothing the subtree is judged by - the same collection's ladder, the same
// parent, the same level - does not walk below the entry: a reorder among its siblings reads no
// subtree. Under another parent it does.
func TestAReorderDoesNotReadTheSubtree(t *testing.T) {
	h := newLevelHarness()
	if err := h.move(MoveWorkItemCommand{ItemID: sourceTaskID, TargetCollectionID: collectionID, ParentGiven: true}); err != nil {
		t.Fatalf("the reorder was refused: %v", err)
	}
	if h.levels.shapesRead != 0 {
		t.Errorf("the reorder read the subtree %d times", h.levels.shapesRead)
	}
	if err := h.move(MoveWorkItemCommand{ItemID: sourceTaskID, TargetParentID: epicID, ParentGiven: true}); err != nil {
		t.Fatalf("the move under the epic was refused: %v", err)
	}
	if h.levels.shapesRead != 1 {
		t.Errorf("the move under another parent read the subtree %d times, want once", h.levels.shapesRead)
	}
}
