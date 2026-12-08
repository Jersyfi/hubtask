// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/setting"
)

// ranked gives levels the rank keys of their order.
func ranked(levels ...LevelDefinition) RankOrder {
	for i := range levels {
		levels[i].Rank = string(rune('b' + i))
	}
	return NewRankOrder(levels)
}

// L-8 both ways: a change of rank breaks exactly the pairs it inverts, a system level under both
// of its spellings.
func TestAChangeOfRankInvertsOnlyThePairsItPasses(t *testing.T) {
	epic, story := newLevel(t, 1, "epic", ItemTask), newLevel(t, 2, "story", ItemTask)
	task := SystemLevels()[0]
	before := ranked(epic, story, task)
	cases := []struct {
		name  string
		after RankOrder
		want  []LevelPair
	}{
		{"nothing moved", ranked(epic, story, task), nil},
		{"two own levels swap", ranked(story, epic, task), []LevelPair{
			{ChildShape: ItemTask, ChildLevel: "story", ParentShape: ItemTask, ParentLevel: "epic"},
		}},
		{"an own level passes the system level", ranked(epic, task, story), []LevelPair{
			{ChildShape: ItemTask, ChildLevel: "", ParentShape: ItemTask, ParentLevel: "story"},
			{ChildShape: ItemTask, ChildLevel: "task", ParentShape: ItemTask, ParentLevel: "story"},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := before.Inverted(c.after)
			if !slices.Equal(got, c.want) {
				t.Fatalf("inverted %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestALadderBreaksWhenItsLevelsLeaveTheRankOrder(t *testing.T) {
	epic, story := newLevel(t, 1, "epic", ItemTask), newLevel(t, 2, "story", ItemTask)
	order := ranked(epic, story, SystemLevels()[0])
	cases := []struct {
		name   string
		ladder StoredLadder
		breaks bool
	}{
		{"rungs in rank order", StoredLadder{Rungs: []LadderRung{{Level: "epic", Children: []string{"story"}}, {Level: "story"}, {Level: "task"}}}, false},
		{"rungs out of rank order", StoredLadder{Rungs: []LadderRung{{Level: "story"}, {Level: "epic"}}}, true},
		{"a rung's child above it", StoredLadder{Rungs: []LadderRung{{Level: "story", Children: []string{"epic"}}}}, true},
		{"an old ladder of the system levels", StoredLadder{Rungs: []LadderRung{{Level: "task"}, {Level: "work_package"}, {Level: "activity"}}}, false},
		{"a level the order does not hold", StoredLadder{Rungs: []LadderRung{{Level: "gone"}, {Level: "epic"}}}, false},
	}
	for _, c := range cases {
		if got := order.Breaks(c.ladder); got != c.breaks {
			t.Errorf("%s: breaks %v, want %v", c.name, got, c.breaks)
		}
	}
}

// contract §2: structure.max_levels at the installation and a plan, a plan only lowering, never
// above 30 nor below the three system levels.
func TestTheBoundOnLevelsResolvesFromTheInstallationAndThePlan(t *testing.T) {
	layer := func(level setting.Level, value any, hold setting.Hold) setting.Layer {
		entries := map[setting.Key]setting.Entry{}
		if value != nil {
			entries[MaxLevelsKey] = setting.Entry{Value: value, Hold: hold}
		}
		return setting.Layer{Level: level, Entries: entries}
	}
	set, lock := setting.HoldSet, setting.HoldLock
	cases := []struct {
		name           string
		instance, plan any
		instanceHold   setting.Hold
		want           int
	}{
		{"nothing stored", nil, nil, set, MaxWorkspaceLevels},
		{"the installation lowers it", 12, nil, set, 12},
		{"a plan lowers it further", 12, 8, set, 8},
		{"a plan cannot raise it", 12, 20, set, 12},
		{"a lock holds a plan's lower value off", 12, 8, lock, 12},
		{"above the product's maximum", 50, nil, set, MaxWorkspaceLevels},
		{"below the three system levels", 1, nil, set, 3},
	}
	for _, c := range cases {
		got := MaxLevels(layer(setting.LevelInstance, c.instance, c.instanceHold), layer(setting.LevelPlan, c.plan, set))
		if got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	if err := MaxLevelsDefinition().Validate(); err != nil {
		t.Fatal(err)
	}
}
