// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package service

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// ladderRank is a workspace with an epic and a feature of its own above the system task, and a
// phase of its own between the task and the work package.
func ladderRank() work.RankOrder {
	return work.NewRankOrder(append(work.SystemLevels(),
		work.LevelDefinition{Key: "epic", Shape: work.ItemTask, Rank: "Z0"},
		work.LevelDefinition{Key: "feature", Shape: work.ItemTask, Rank: "Z5"},
		work.LevelDefinition{Key: "phase", Shape: work.ItemWorkPackage, Rank: "a2"},
	))
}

// agileLadder: epic → feature → story (the task) → activity; a story may stand alone (decision
// #1627's skipping: an activity directly under a story).
func agileLadder(t *testing.T) Hierarchy {
	t.Helper()
	return hierarchyOf(t, systemProfiles()).WithLadder([]work.Level{
		{Type: work.ItemTask, Key: "epic", Children: []string{"feature"}, Standalone: true},
		{Type: work.ItemTask, Key: "feature", Children: []string{"task"}},
		{Type: work.ItemTask, Key: "task", Children: []string{"activity"}, Standalone: true, Board: true},
		{Type: work.ItemActivity, Key: "activity"},
	}, ladderRank())
}

// classicLadder: a task, a phase that nests twice and may stand alone, and the work package.
func classicLadder(t *testing.T) Hierarchy {
	t.Helper()
	return hierarchyOf(t, systemProfiles()).WithLadder([]work.Level{
		{Type: work.ItemTask, Key: "task", Children: []string{"phase", "work_package"}, Standalone: true, Board: true},
		{Type: work.ItemWorkPackage, Key: "phase", Children: []string{"work_package"}, Nests: 2, Standalone: true},
		{Type: work.ItemWorkPackage, Key: "work_package"},
	}, ladderRank())
}

func on(id string, shape work.ItemType, level string, depth int) *work.WorkItem {
	itemID := shared.MustParseID("0192f000-0000-7000-8000-" + id)
	return &work.WorkItem{ID: itemID, Type: shape, Level: level, Path: work.RootPath(itemID), Depth: depth}
}

// D-6: where an entry may stand on a ladder, each refusal with its code.
func TestALadderDecidesWhereAnEntryStands(t *testing.T) {
	epic := on("000000000201", work.ItemTask, "epic", 1)
	feature := on("000000000202", work.ItemTask, "feature", 2)
	story := on("000000000203", work.ItemTask, "", 3)
	phase := on("000000000204", work.ItemWorkPackage, "phase", 2)
	deep := on("000000000205", work.ItemTask, "", MaxDepth)
	cases := []struct {
		name   string
		h      Hierarchy
		parent *work.WorkItem
		level  string
		shape  work.ItemType
		run    int
		want   string
		landed string
	}{
		{"an epic alone", agileLadder(t), nil, "epic", work.ItemTask, 0, "", "epic"},
		{"a feature under an epic", agileLadder(t), epic, "feature", work.ItemTask, 0, "", "feature"},
		{"a story under a feature", agileLadder(t), feature, "task", work.ItemTask, 0, "", "task"},
		{"a story without a feature", agileLadder(t), nil, "task", work.ItemTask, 0, "", "task"},
		{"an activity directly under a story", agileLadder(t), story, "activity", work.ItemActivity, 0, "", "activity"},
		{"a feature alone", agileLadder(t), nil, "feature", work.ItemTask, 0, "items.parent_item_required", ""},
		{"a story under an epic, skipping what the epic does not allow", agileLadder(t), epic, "task", work.ItemTask, 0, "items.parent_type_invalid", ""},
		{"a level the ladder does not offer", agileLadder(t), nil, "phase", work.ItemWorkPackage, 0, "items.level_not_offered", ""},
		{"a system level the ladder leaves out", agileLadder(t), story, "work_package", work.ItemWorkPackage, 0, "items.level_not_offered", ""},
		{"a level the workspace does not hold", agileLadder(t), nil, "saga", work.ItemTask, 0, "items.level_unknown", ""},
		{"a level of another shape", agileLadder(t), nil, "epic", work.ItemActivity, 0, "items.level_shape_differs", ""},
		{"an epic under an epic", agileLadder(t), epic, "epic", work.ItemTask, 1, "items.nesting_too_deep", ""},
		{"depth twelve allowed", agileLadder(t), on("000000000206", work.ItemTask, "", MaxDepth-1), "activity", work.ItemActivity, 0, "", "activity"},
		{"depth thirteen refused", agileLadder(t), deep, "activity", work.ItemActivity, 0, "items.depth_exceeded", ""},
		{"a standalone part", classicLadder(t), nil, "phase", work.ItemWorkPackage, 0, "", "phase"},
		{"a phase one deep in a phase", classicLadder(t), phase, "phase", work.ItemWorkPackage, 1, "", "phase"},
		{"a phase two deep in phases", classicLadder(t), phase, "phase", work.ItemWorkPackage, 2, "", "phase"},
		{"a phase three deep in phases", classicLadder(t), phase, "phase", work.ItemWorkPackage, 3, "items.nesting_too_deep", ""},
		{"an old client's type=TASK lands on the first standalone TASK level", agileLadder(t), nil, "", work.ItemTask, 0, "", "epic"},
		{"under a parent, the first level allowed there", agileLadder(t), feature, "", work.ItemTask, 0, "", "task"},
		{"no level takes the shape", agileLadder(t), nil, "", work.ItemWorkPackage, 0, "items.level_required", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			placed, landed, err := tc.h.PlaceOn(tc.parent, tc.level, tc.shape, tc.run)
			if tc.want != "" {
				if got := shared.AsError(err); got == nil || got.DetailCode != tc.want {
					t.Fatalf("answered %v, want %s", err, tc.want)
				}
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			if landed != tc.landed {
				t.Errorf("landed on %s, want %s", landed, tc.landed)
			}
			if tc.parent != nil && placed.Depth != tc.parent.Depth+1 {
				t.Errorf("depth %d under a parent at %d", placed.Depth, tc.parent.Depth)
			}
		})
	}
}

// A ladder read from an old value keeps today's placement: a work package needs a task, an activity
// may stand under either.
func TestAnOldValueKeepsTodaysPlacement(t *testing.T) {
	h := hierarchyOf(t, systemProfiles()).WithLadder([]work.Level{
		{Type: work.ItemTask}, {Type: work.ItemWorkPackage}, {Type: work.ItemActivity},
	}, work.NewRankOrder(nil))
	if _, _, err := h.PlaceOn(nil, "", work.ItemWorkPackage, 0); err == nil {
		t.Error("a work package stood alone")
	}
	if _, landed, err := h.PlaceOn(taskItem(), "", work.ItemActivity, 0); err != nil || landed != "activity" {
		t.Errorf("an activity under a task: %s, %v", landed, err)
	}
	if h.BoardLevel() != "task" || !h.Standalone("task") {
		t.Errorf("the board stands on %s", h.BoardLevel())
	}
}

// A place that names no ladder stands on the system levels of the installation's shapes: an old
// client's type=TASK lands on the task, a work package needs a task above it.
func TestAPlaceWithoutALadderStandsOnTheSystemLevels(t *testing.T) {
	h := hierarchyOf(t, systemProfiles())
	if _, landed, err := h.PlaceOn(nil, "", work.ItemTask, 0); err != nil || landed != "task" {
		t.Errorf("a task without a parent: %s, %v", landed, err)
	}
	if _, _, err := h.PlaceOn(nil, "", work.ItemWorkPackage, 0); err == nil {
		t.Error("a work package stood alone")
	}
	if _, landed, err := h.PlaceOn(taskItem(), "", work.ItemWorkPackage, 0); err != nil || landed != "work_package" {
		t.Errorf("a work package under a task: %s, %v", landed, err)
	}
	if h.BoardLevel() != "task" || len(h.Ladder()) != 3 {
		t.Errorf("the ladder %v, the board on %s", h.Ladder(), h.BoardLevel())
	}
}

// A move under a tree parent is refused while the entry has a parent in another place.
func TestAnEntryWithAParentInAnotherPlaceTakesNoTreeParent(t *testing.T) {
	item := *on("000000000207", work.ItemTask, "", 1)
	item.PartOf = shared.MustParseID("0192f000-0000-7000-8000-000000000299")
	_, _, err := agileLadder(t).MoveOn(item, on("000000000202", work.ItemTask, "feature", 2), "", 0)
	if got := shared.AsError(err); got == nil || got.DetailCode != "items.parent_has_part_of" {
		t.Errorf("answered %v", err)
	}
}

// D-7: a change of level, each refusal with its code; parent, children and type are the caller's
// and stay.
func TestAChangeOfLevelHoldsTheLadderAndTheRank(t *testing.T) {
	story := *on("000000000208", work.ItemTask, "", 3)
	epic := on("000000000201", work.ItemTask, "epic", 1)
	feature := on("000000000202", work.ItemTask, "feature", 2)
	cases := []struct {
		name   string
		to     string
		change LevelChange
		want   string
	}{
		{"a story becomes a feature under an epic", "feature", LevelChange{Parent: epic}, ""},
		{"to a level of another shape", "activity", LevelChange{}, "items.level_shape_differs"},
		{"to a level the ladder does not offer", "phase", LevelChange{}, "items.level_not_offered"},
		{"to a level the workspace does not hold", "saga", LevelChange{}, "items.level_unknown"},
		{"the parent does not allow it", "epic", LevelChange{Parent: feature}, "items.parent_type_invalid"},
		{"a feature cannot stand alone", "feature", LevelChange{}, "items.parent_item_required"},
		{"its children are not allowed below", "epic", LevelChange{ChildLevels: []string{"activity"}}, "items.level_refuses_children"},
		{"the parent in another place must rank above", "epic", LevelChange{PartOf: "feature"}, "links.part_of_level"},
		{"every part must rank below", "task", LevelChange{PartLevels: []string{"feature"}}, "links.parts_rank_below"},
		{"the rank holds both ways", "feature", LevelChange{Parent: epic, PartOf: "epic", PartLevels: []string{"task"}}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := agileLadder(t).ChangeLevel(story, tc.to, tc.change)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if got := shared.AsError(err); got == nil || got.DetailCode != tc.want {
				t.Errorf("answered %v, want %s", err, tc.want)
			}
		})
	}
}

// D-10 on the workspace's rank: an epic may hold a story of another collection, a story no epic,
// and the rank of a place without levels of its own is the system levels'.
func TestAParentInAnotherPlaceRanksOnTheWorkspacesRank(t *testing.T) {
	collection := shared.MustParseID("0192f000-0000-7000-8000-000000000301")
	other := shared.MustParseID("0192f000-0000-7000-8000-000000000302")
	epic := *on("000000000311", work.ItemTask, "epic", 1)
	epic.CollectionID = other
	story := *on("000000000312", work.ItemTask, "", 1)
	story.CollectionID = collection
	cases := []struct {
		name          string
		h             Hierarchy
		child, parent work.WorkItem
		want          string
	}{
		{"an epic holds a story", agileLadder(t), story, epic, ""},
		{"a story holds no epic", agileLadder(t), epic, story, "links.part_of_level"},
		{"two tasks on the system levels", hierarchyOf(t, systemProfiles()), story, func() work.WorkItem {
			task := *on("000000000313", work.ItemTask, "", 1)
			task.CollectionID = other
			return task
		}(), "links.part_of_level"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.h.PartOfAllowed(c.child, c.parent, []shared.ID{c.parent.ID}, true)
			if c.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if got := shared.AsError(err); got == nil || got.DetailCode != c.want {
				t.Fatalf("answered %v, want %s", err, c.want)
			}
		})
	}
}

// L-3 to L-5 by the subtree (D-6): what moves with an entry is judged by what its new place
// changes - the depth always, the children where the level changed, a run of its level reaching
// down from it, and every link on another ladder.
func TestWhatMovesWithAnEntryIsJudged(t *testing.T) {
	task := *on("000000000301", work.ItemTask, "", 1)
	phase := *on("000000000302", work.ItemWorkPackage, "phase", 2)
	feature := *on("000000000303", work.ItemTask, "feature", 2)
	toActivity := work.SubtreeLink{Parent: "task", Child: "activity", Direct: true}
	phaseInPhase := work.SubtreeLink{Parent: "phase", Child: "phase", Direct: true, Run: 1, FromRoot: true}
	cases := []struct {
		name    string
		h       Hierarchy
		item    work.WorkItem
		depth   int
		level   string
		run     int
		below   work.Subtree
		another bool
		want    string
	}{
		{"the deepest entry at twelve", agileLadder(t), task, 10, "task", 0, work.Subtree{Height: 3}, false, ""},
		{"the deepest entry at thirteen", agileLadder(t), task, 11, "task", 0, work.Subtree{Height: 3}, false, "items.depth_exceeded"},
		{"a new level that refuses a child", agileLadder(t), task, 1, "epic",
			0, work.Subtree{Height: 2, Links: []work.SubtreeLink{{Parent: "epic", Child: "activity", Direct: true}}}, false, "items.level_refuses_children"},
		{"the same level keeps its children unasked", agileLadder(t), task, 1, "task", 0, work.Subtree{Height: 2, Links: []work.SubtreeLink{toActivity}}, false, ""},
		{"a phase in a phase under no phase", classicLadder(t), phase, 2, "phase", 0, work.Subtree{Height: 2, Links: []work.SubtreeLink{phaseInPhase}}, false, ""},
		{"a phase in a phase under a phase", classicLadder(t), phase, 3, "phase", 1, work.Subtree{Height: 2, Links: []work.SubtreeLink{phaseInPhase}}, false, ""},
		{"a phase in a phase under two phases", classicLadder(t), phase, 4, "phase", 2, work.Subtree{Height: 2, Links: []work.SubtreeLink{phaseInPhase}}, false, "items.nesting_too_deep"},
		{"another ladder without a level below", agileLadder(t), task, 1, "task", 0,
			work.Subtree{Height: 2, Links: []work.SubtreeLink{{Parent: "task", Child: "work_package", Direct: true}}}, true, "items.level_not_offered"},
		{"another ladder that does not allow a link below", agileLadder(t), feature, 2, "feature", 0,
			work.Subtree{Height: 3, Links: []work.SubtreeLink{{Parent: "task", Child: "feature"}, {Parent: "feature", Child: "task", Direct: true}}}, true, "items.parent_type_invalid"},
		{"the same ladder keeps a link below unasked", agileLadder(t), feature, 2, "feature", 0,
			work.Subtree{Height: 3, Links: []work.SubtreeLink{{Parent: "task", Child: "feature"}, {Parent: "feature", Child: "task", Direct: true}}}, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.h.Carries(tc.item, Placement{Depth: tc.depth}, tc.level, tc.run, tc.below, tc.another)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if got := shared.AsError(err); got == nil || got.DetailCode != tc.want {
				t.Fatalf("answered %v, want %s", err, tc.want)
			}
		})
	}
}

// The shape below an entry read from its descendants: a phase holding a phase holding a work
// package spans three levels, the inner phase a run of one reaching the entry.
func TestTheShapeBelowAnEntryIsReadFromItsDescendants(t *testing.T) {
	root := *on("000000000311", work.ItemWorkPackage, "phase", 2)
	inner := *on("000000000312", work.ItemWorkPackage, "phase", 3)
	inner.ParentID = root.ID
	pack := *on("000000000313", work.ItemWorkPackage, "", 4)
	pack.ParentID = inner.ID
	shape := work.SubtreeOf(root, "phase", []work.WorkItem{inner, pack})
	if shape.Height != 3 || len(shape.Links) != 2 {
		t.Fatalf("read %+v", shape)
	}
	for _, link := range shape.Links {
		want := work.SubtreeLink{Parent: "phase", Child: "phase", Direct: true, Run: 1, FromRoot: true}
		if link.Child == "work_package" {
			want = work.SubtreeLink{Parent: "phase", Child: "work_package"}
		}
		if link != want {
			t.Errorf("link %+v, want %+v", link, want)
		}
	}
}

// L-8's Move to on the agile ladder after a level "story" of the task's shape left it: the target
// takes the entries only where it holds their links, each refusal with its code.
func TestMoveToTakesALevelsEntriesOnlyWhereTheTargetHoldsTheirLinks(t *testing.T) {
	cases := []struct {
		name  string
		to    string
		links work.LevelLinks
		moved map[string]string
		want  string
	}{
		{"under an epic, with tasks below, to the feature", "feature", work.LevelLinks{Parents: []string{"epic"}, Children: []string{"task"}}, nil, ""},
		{"standing alone, to the task", "task", work.LevelLinks{Standalone: true, Children: []string{"activity"}}, nil, ""},
		{"to a level of another shape", "activity", work.LevelLinks{}, nil, "levels.move_refuses_children"},
		{"to a level the new ladder leaves out", "phase", work.LevelLinks{}, nil, "levels.unknown"},
		{"the target does not allow a child's level", "feature", work.LevelLinks{Children: []string{"activity"}}, nil, "levels.move_refuses_children"},
		{"the target cannot stand alone", "feature", work.LevelLinks{Standalone: true}, nil, "levels.move_refuses_children"},
		{"a parent does not allow the target", "epic", work.LevelLinks{Parents: []string{"feature"}}, nil, "levels.move_refuses_children"},
		{"a story under a story lands under its own level, which does not nest", "feature", work.LevelLinks{Parents: []string{"story"}}, nil, "levels.move_refuses_children"},
		{"a child on another moved level is judged where it lands", "feature", work.LevelLinks{Children: []string{"subtask"}}, map[string]string{"subtask": "task"}, ""},
		{"a child on a hidden level stays hidden", "feature", work.LevelLinks{Children: []string{"subtask"}}, nil, ""},
		{"the parent in another place must rank above", "epic", work.LevelLinks{Standalone: true, PartOf: []string{"feature"}}, nil, "links.part_of_level"},
		{"every part must rank below", "task", work.LevelLinks{Standalone: true, Parts: []string{"epic"}}, nil, "links.parts_rank_below"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := agileLadder(t).MoveLevel("story", tc.to, work.ItemTask, tc.links, tc.moved)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if got := shared.AsError(err); got == nil || got.DetailCode != tc.want {
				t.Errorf("answered %v, want %s", err, tc.want)
			}
		})
	}
}

// L-5 through the whole run: a story left out moves to a task that nests as given; the longest
// run of entries standing on the task afterwards - the stories among them - stays within it.
func TestMoveToHoldsTheTargetsNestingThroughTheWholeRun(t *testing.T) {
	cases := []struct {
		name       string
		nests, run int
		want       string
	}{
		{"a run of two where the task nests once", 1, 2, ""},
		{"a run of three where the task nests once", 1, 3, "levels.move_refuses_children"},
		{"a run of three where the task nests twice", 2, 3, ""},
		{"no run reported", 0, 0, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ladder := hierarchyOf(t, systemProfiles()).WithLadder([]work.Level{
				{Type: work.ItemTask, Key: "task", Children: []string{"activity"}, Standalone: true, Nests: tc.nests, Board: true},
				{Type: work.ItemActivity, Key: "activity"},
			}, ladderRank())
			err := ladder.MoveLevel("story", "task", work.ItemTask, work.LevelLinks{Standalone: true, Run: tc.run}, nil)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if got := shared.AsError(err); got == nil || got.DetailCode != tc.want {
				t.Errorf("answered %v, want %s", err, tc.want)
			}
		})
	}
}
