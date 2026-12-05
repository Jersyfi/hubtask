// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var ladderHub = shared.MustParseID("0192f000-0000-7000-8000-0000000000b1")

// agileRank is a workspace with two levels of its own above the system task, and a hub's own phase.
func agileRank() RankOrder {
	levels := SystemLevels()
	levels = append(levels,
		LevelDefinition{Key: "epic", Shape: ItemTask, Rank: "Z0", Children: []string{"feature"}, Standalone: true, Board: true},
		LevelDefinition{Key: "feature", Shape: ItemTask, Rank: "Z5", Children: []string{"task"}},
		LevelDefinition{Key: "phase", Shape: ItemWorkPackage, HubID: ladderHub, Rank: "a2"},
	)
	return NewRankOrder(levels)
}

func agileBound(maxLadder int) StructureBound {
	return NewStructureBound(withTaskHoldingActivities(), withTaskHoldingActivities()).WithLevels(agileRank(), maxLadder)
}

// D-3, UC-WRK-47 check 3: the ladder's rules, each refusal with its code.
func TestALadderHoldsTheLevelRules(t *testing.T) {
	epic := Level{Key: "epic", Children: []string{"feature"}, Standalone: true, Board: true}
	feature := Level{Key: "feature", Children: []string{"task"}}
	task := Level{Key: "task", Children: []string{"activity"}}
	activity := Level{Key: "activity"}
	nine := make([]Level, 9)
	for i := range nine {
		nine[i] = Level{Key: "task", Board: true}
	}
	cases := []struct {
		name   string
		bound  StructureBound
		ladder []Level
		want   string
	}{
		{"the four-level agile ladder", agileBound(0), []Level{epic, feature, task, activity}, ""},
		{"nine levels", agileBound(0), nine, "levels.ladder_too_long"},
		{"longer than the installation allows", agileBound(2), []Level{epic, feature, task}, "levels.ladder_too_long"},
		{"a key the workspace does not have", agileBound(0), []Level{epic, {Key: "saga"}}, "levels.unknown"},
		{"a child outside the ladder", agileBound(0), []Level{epic}, "levels.unknown"},
		{"a shape the level does not have", agileBound(0), []Level{{Key: "epic", Type: ItemActivity, Board: true}}, "levels.fixed"},
		{"a level twice", agileBound(0), []Level{epic, {Key: "epic"}}, "structure.setting_invalid"},
		{"rungs out of rank order", agileBound(0), []Level{feature, {Key: "epic", Board: true}}, "levels.rank_order"},
		{"a child ranked above", agileBound(0), []Level{{Key: "epic", Board: true}, {Key: "feature", Children: []string{"epic"}}}, "levels.rank_order"},
		{"a child under a step", agileBound(0), []Level{{Key: "task", Board: true, Children: []string{"activity"}}, {Key: "activity", Children: []string{"activity"}}}, "levels.shape_order"},
		{"no board level", agileBound(0), []Level{{Key: "task"}}, "structure.board_level_invalid"},
		{"two board levels", agileBound(0), []Level{{Key: "feature", Board: true, Children: []string{"task"}}, {Key: "task", Board: true}}, "structure.board_level_invalid"},
		{"a board level of another shape", agileBound(0), []Level{{Key: "task", Children: []string{"work_package"}}, {Key: "work_package", Board: true}}, "structure.board_level_invalid"},
		{"nesting beyond eleven", agileBound(0), []Level{{Key: "task", Board: true, Nests: 12}}, "structure.setting_invalid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.bound.Validate(StructureValues{Levels: tc.ladder}, nil)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("accepted, want %s", tc.want)
			}
			if got := detailOf(t, err); got != tc.want {
				t.Errorf("refused %s, want %s", got, tc.want)
			}
		})
	}
}

// A rung's own plural is held to the name's rule: trimmed, at most sixty code points, kept.
func TestALadderKeepsARungsOwnPlural(t *testing.T) {
	ladder := func(plural string) StructureValues {
		return StructureValues{Levels: []Level{{Key: "task", Name: "Teilaufgabe", PluralName: plural, Board: true}}}
	}
	validated, err := agileBound(0).Validate(ladder("  Teilaufgaben "), nil)
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if got := validated.Levels[0]; got.PluralName != "Teilaufgaben" || got.Name != "Teilaufgabe" {
		t.Errorf("kept %+v", got)
	}
	long := strings.Repeat("s", 61)
	if _, err := agileBound(0).Validate(ladder(long), nil); err == nil || detailOf(t, err) != "structure.level_name_invalid" {
		t.Errorf("a plural of 61 code points: %v", err)
	}
	if one, other := (Level{Key: "task", PluralName: "Stories"}), (Level{Key: "task"}); one.Equal(other) {
		t.Error("two rungs differing in their plural read as equal")
	}
}

// A rung that leaves its children unsaid takes its level's, held to the ladder; the shape comes from
// the level; the first level stands alone where none says so.
func TestALadderFillsWhatARungLeavesUnsaid(t *testing.T) {
	values, err := agileBound(0).Validate(StructureValues{Levels: []Level{
		{Key: "feature", Board: true}, {Key: "task"}, {Key: "activity"},
	}}, nil)
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	feature, task := values.Levels[0], values.Levels[1]
	if feature.Type != ItemTask || !slices.Equal(feature.Children, []string{"task"}) || !feature.Standalone {
		t.Errorf("feature reads %+v", feature)
	}
	if !slices.Equal(task.Children, []string{"activity"}) || task.Standalone {
		t.Errorf("task reads %+v", task)
	}
}

// An old value without keys is judged as before and reads as the system levels: the same children
// held to the ladder, the task standing alone and carrying the board.
func TestAnOldValueReadsAsTheSystemLevels(t *testing.T) {
	bound := NewStructureBound(withTaskHoldingActivities(), withTaskHoldingActivities())
	values, err := bound.Validate(StructureValues{Levels: []Level{{Type: ItemTask, Name: "Story"}, {Type: ItemActivity}}}, nil)
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if IsLadder(values.Levels) {
		t.Fatalf("an old value is stored as a ladder: %+v", values.Levels)
	}
	ladder := ReadLadder(values.Levels)
	want := []Level{
		{Type: ItemTask, Key: "task", Name: "Story", Children: []string{"activity"}, Standalone: true, Board: true},
		{Type: ItemActivity, Key: "activity", Children: []string{}},
	}
	if !slices.EqualFunc(ladder, want, Level.Equal) {
		t.Errorf("read %+v, want %+v", ladder, want)
	}
	if OwnLevels(ladder) {
		t.Error("the system levels count as own levels")
	}
}

// A ladder of a hub may name that hub's own levels; another place may not.
func TestAHubsOwnLevelBelongsToItsHub(t *testing.T) {
	bound := agileBound(0)
	ladder := []Level{{Key: "task", Board: true, Children: []string{"phase"}}, {Key: "phase"}}
	values, err := bound.Validate(StructureValues{Levels: ladder}, nil)
	if err != nil {
		t.Fatalf("refused: %v", err)
	}
	if err := bound.LadderAt(values.Levels, ladderHub); err != nil {
		t.Errorf("its hub refused: %v", err)
	}
	if got := detailOf(t, bound.LadderAt(values.Levels, "")); got != "levels.unknown" {
		t.Errorf("the workspace's layer refused %s", got)
	}
	if !OwnLevels(values.Levels) {
		t.Error("a hub's level does not count as an own level")
	}
}

// A ladder narrowed by the installation since keeps every rung of the shapes it still holds,
// several of one shape among them.
func TestAStoredLadderKeepsEveryRungOfAShape(t *testing.T) {
	narrowed := withTaskHoldingActivities()[:1]
	bound := NewStructureBound(narrowed, withTaskHoldingActivities())
	clipped := bound.Clip(StructureValues{Levels: []Level{
		{Type: ItemTask, Key: "epic", Board: true}, {Type: ItemTask, Key: "task"}, {Type: ItemActivity, Key: "activity"},
	}})
	if got := len(clipped.Levels); got != 2 {
		t.Errorf("%d rungs kept, want the two task levels", got)
	}
}

// UC-WRK-47 check 9: the installation bounds a ladder, never above eight.
func TestTheLaddersBoundIsAtMostEight(t *testing.T) {
	if got := MaxLadder(); got != MaxLadderLevels {
		t.Errorf("unset, the bound is %d", got)
	}
	definition := MaxLadderDefinition()
	if *definition.Maximum != 8 || *definition.Minimum != 1 {
		t.Errorf("the bound's range is %d to %d", *definition.Minimum, *definition.Maximum)
	}
}
