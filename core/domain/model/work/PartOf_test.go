// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A ladder of initiative (task shape) above epic (task shape) above the system levels.
func partOfRank(t *testing.T) RankOrder {
	t.Helper()
	initiative := newLevel(t, 1, "initiative", ItemTask)
	initiative.Rank = "S"
	epic := newLevel(t, 2, "epic", ItemTask)
	epic.Rank = "T"
	return NewRankOrder(append(SystemLevels(), initiative, epic))
}

// D-10: the parent in another place ranks strictly higher, lives elsewhere, is the only parent,
// and no walk upwards returns to the child.
func TestAParentInAnotherPlace(t *testing.T) {
	rank := partOfRank(t)
	listA, listB := levelID(100), levelID(101)
	initiative := WorkItem{ID: levelID(1), CollectionID: listA, Type: ItemTask, Level: "initiative"}
	epic := WorkItem{ID: levelID(2), CollectionID: listB, Type: ItemTask, Level: "epic"}
	for _, tc := range []struct {
		name          string
		child, parent WorkItem
		chain         []shared.ID
		ended         bool
		code          string
	}{
		{"an epic under an initiative", epic, initiative, nil, true, ""},
		{"the same parent again", WorkItem{ID: epic.ID, CollectionID: listB, Type: ItemTask, Level: "epic", PartOf: initiative.ID}, initiative, nil, true, ""},
		{"an initiative under an epic", initiative, epic, nil, true, "links.part_of_level"},
		{"two epics", epic, WorkItem{ID: levelID(3), CollectionID: listA, Type: ItemTask, Level: "epic"}, nil, true, "links.part_of_level"},
		{"a child with a tree parent", WorkItem{ID: epic.ID, CollectionID: listB, Type: ItemTask, Level: "epic", ParentID: levelID(9)}, initiative, nil, true, "links.part_of_has_parent"},
		{"one collection", WorkItem{ID: epic.ID, CollectionID: listA, Type: ItemTask, Level: "epic"}, initiative, nil, true, "links.part_of_same_collection"},
		{"another parent already", WorkItem{ID: epic.ID, CollectionID: listB, Type: ItemTask, Level: "epic", PartOf: levelID(8)}, initiative, nil, true, "links.cardinality"},
		{"a loop across three collections", epic, initiative, []shared.ID{levelID(4), epic.ID}, true, "links.cycle"},
		{"a loop through a tree parent", epic, initiative, []shared.ID{levelID(5), levelID(6), epic.ID}, true, "links.cycle"},
		{"a walk of thirty-one steps", epic, initiative, make([]shared.ID, MaxPartOfChain), false, "links.cycle"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := PartOfAllowed(tc.child, tc.parent, rank, tc.chain, tc.ended)
			if code := levelCode(err); code != tc.code {
				t.Fatalf("answered %q, want %q", code, tc.code)
			}
			if refusal := shared.AsError(err); refusal != nil && tc.code == "links.cycle" && len(refusal.Params) > 0 {
				t.Error("a loop's refusal names an entry")
			}
		})
	}
}

// D-10: every path that changes a level checks the rank both ways.
func TestTheRankHoldsBothWays(t *testing.T) {
	rank := partOfRank(t)
	for _, tc := range []struct {
		name   string
		level  string
		partOf string
		parts  []string
		code   string
	}{
		{"an epic under an initiative, above tasks", "epic", "initiative", []string{"task"}, ""},
		{"no parent, no parts", "task", "", nil, ""},
		{"upwards: a level no longer below its parent", "initiative", "epic", nil, "links.part_of_level"},
		{"downwards: a level no longer above a part", "task", "", []string{"epic"}, "links.parts_rank_below"},
		{"downwards: the same level as a part", "epic", "", []string{"epic"}, "links.parts_rank_below"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := RankHolds(tc.level, tc.partOf, tc.parts, rank)
			if code := levelCode(err); code != tc.code {
				t.Fatalf("answered %q, want %q", code, tc.code)
			}
			// A part may stand in a place the writer cannot read: the refusal names only the level
			// the writer chose (T-36).
			if refusal := shared.AsError(err); refusal != nil && refusal.Params["level"] != tc.level {
				t.Errorf("the refusal names %q, want only %q", refusal.Params["level"], tc.level)
			}
		})
	}
}

// D-11: progress sums the tree and the parts.
func TestProgressCombinesTheTreeAndTheParts(t *testing.T) {
	for _, tc := range []struct{ tree, parts, want Progress }{
		{Progress{1, 3}, Progress{2, 2}, Progress{3, 5}},
		{Progress{}, Progress{}, Progress{}},
		{Progress{0, 4}, Progress{}, Progress{0, 4}},
	} {
		if got := Combine(tc.tree, tc.parts); got != tc.want {
			t.Errorf("Combine(%v, %v) = %v", tc.tree, tc.parts, got)
		}
	}
}

// D-8: the effective level of a row stored before the levels is its shape's system level.
func TestTheEffectiveLevelOfALegacyRow(t *testing.T) {
	if got := (WorkItem{Type: ItemWorkPackage}).EffectiveLevel(); got != "work_package" {
		t.Errorf("a legacy work package stands on %q", got)
	}
	if got := (WorkItem{Type: ItemTask, Level: "epic"}).EffectiveLevel(); got != "epic" {
		t.Errorf("an epic stands on %q", got)
	}
	if StoredLevel("task") != "" || StoredLevel("epic") != "epic" {
		t.Error("a system level is stored, or an own one is not")
	}
}
