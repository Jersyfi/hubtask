// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

var (
	levelTenant = shared.MustParseID("0193a5b0-0000-7000-8000-000000000001")
	levelHub    = shared.MustParseID("0193a5b0-0000-7000-8000-000000000002")
	levelNow    = time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
)

func levelID(n int) shared.ID {
	return shared.MustParseID("0193a5b0-0000-7000-8000-1" + strings.Repeat("0", 11-len(strconv.Itoa(n))) + strconv.Itoa(n))
}

func levelCode(err error) string {
	if e := shared.AsError(err); e != nil {
		return e.DetailCode
	}
	return ""
}

func newLevel(t *testing.T, n int, key string, shape ItemType, children ...string) LevelDefinition {
	t.Helper()
	l, err := NewLevelDefinition(NewLevelInput{
		ID: levelID(n), TenantID: levelTenant, Key: key, Shape: shape, Name: strings.ToUpper(key[:1]) + key[1:],
		Icon: "layers", Children: children, Now: levelNow, Text: text.Composing{},
	})
	if err != nil {
		t.Fatalf("making %s: %v", key, err)
	}
	return l
}

// The keys as base-ten digits: enough for a test, and byte order equals numeric order at one length.
func between(previous, next string) (string, error) {
	switch {
	case previous == "" && next == "":
		return "m", nil
	case previous == "":
		return next[:len(next)-1] + string(next[len(next)-1]-1) + "z", nil
	case next == "":
		return previous + "m", nil
	}
	return previous + "m", nil
}

// D-1: what a level holds by itself.
func TestANewLevelRefusesWhatItCannotHold(t *testing.T) {
	long := strings.Repeat("x", MaxLevelNameLength+1)
	for _, tc := range []struct {
		name string
		in   NewLevelInput
		code string
	}{
		{"a key with a capital", NewLevelInput{Key: "Epic", Shape: ItemTask, Name: "Epic", Icon: "layers"}, "levels.key_malformed"},
		{"a key of a system level", NewLevelInput{Key: "work_package", Shape: ItemWorkPackage, Name: "Phase", Icon: "layers"}, "levels.key_reserved"},
		{"no name", NewLevelInput{Key: "epic", Shape: ItemTask, Name: "  ", Icon: "layers"}, "levels.name_empty"},
		{"a long name", NewLevelInput{Key: "epic", Shape: ItemTask, Name: long, Icon: "layers"}, "levels.name_too_long"},
		{"two lines", NewLevelInput{Key: "epic", Shape: ItemTask, Name: "Ep\nic", Icon: "layers"}, "levels.name_malformed"},
		{"an icon outside the set's pattern", NewLevelInput{Key: "epic", Shape: ItemTask, Name: "Epic", Icon: "Layers!"}, "levels.icon_malformed"},
		{"columns on a work package level", NewLevelInput{Key: "phase", Shape: ItemWorkPackage, Name: "Phase", Icon: "layers", Board: true}, "structure.board_level_invalid"},
		{"children under a step", NewLevelInput{Key: "check", Shape: ItemActivity, Name: "Check", Icon: "layers", Children: []string{"activity"}}, "levels.shape_order"},
		{"nesting twelve times", NewLevelInput{Key: "epic", Shape: ItemTask, Name: "Epic", Icon: "layers", Nests: 12}, "levels.bound"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in
			in.ID, in.TenantID, in.Now, in.Text = levelID(1), levelTenant, levelNow, text.Composing{}
			_, err := NewLevelDefinition(in)
			if code := levelCode(err); code != tc.code {
				t.Fatalf("refused as %q, want %q", code, tc.code)
			}
			refusal := shared.AsError(err)
			for _, value := range refusal.Params {
				if strings.Contains(value, "xxxx") || strings.Contains(value, "Ep\n") {
					t.Error("the refusal carries the name (rule 10)")
				}
			}
		})
	}
}

// D-1: a system level without a row reads its defaults - today's placement.
func TestTheSystemLevelsReadTodaysPlacement(t *testing.T) {
	levels := SystemLevels()
	if len(levels) != 3 {
		t.Fatalf("%d system levels", len(levels))
	}
	for i, want := range []struct {
		key        string
		shape      ItemType
		standalone bool
		board      bool
		children   int
	}{{"task", ItemTask, true, true, 2}, {"work_package", ItemWorkPackage, false, false, 1}, {"activity", ItemActivity, false, false, 0}} {
		l := levels[i]
		if l.Key != want.key || l.Shape != want.shape || !l.System || l.Standalone != want.standalone ||
			l.Board != want.board || len(l.Children) != want.children || l.Version != 0 || !l.ID.IsZero() {
			t.Errorf("system level %d reads %+v", i, l)
		}
		if SystemLevelKey(l.Shape) != l.Key {
			t.Errorf("%s is not its shape's key", l.Key)
		}
	}
	order := NewRankOrder(nil)
	if !order.Above("task", "work_package") || !order.Above("work_package", "activity") {
		t.Error("the system levels are not in rank order")
	}
}

// D-1: a system level keeps its placement; its names and icon change.
func TestASystemLevelChangesOnlyItsWords(t *testing.T) {
	task := SystemLevels()[0]
	name := "Story"
	renamed, changes, err := task.Changed(LevelChange{Name: &name}, levelNow, text.Composing{})
	if err != nil || renamed.Name != "Story" || len(changes) != 1 || changes[0].From != "" || changes[0].To != "" {
		t.Fatalf("renaming the task level: %v %+v %+v", err, renamed, changes)
	}
	yes := true
	if _, _, err := task.Changed(LevelChange{Archived: &yes}, levelNow, text.Composing{}); levelCode(err) != "levels.system_not_archivable" {
		t.Errorf("archiving a system level answered %v", err)
	}
	if _, _, err := task.Changed(LevelChange{Standalone: &yes}, levelNow, text.Composing{}); levelCode(err) != "levels.fixed" {
		t.Errorf("changing a system level's placement answered %v", err)
	}
	if _, _, err := task.Changed(LevelChange{}, levelNow, text.Composing{}); levelCode(err) != "levels.update_empty" {
		t.Errorf("an empty change answered %v", err)
	}
}

// D-2: an insert above, between and below writes only the new level's key.
func TestAnInsertWritesOneKey(t *testing.T) {
	order := NewRankOrder(nil)
	for _, tc := range []struct {
		name  string
		at    int
		shape ItemType
		above string
		below string
	}{
		{"above every level", 0, ItemTask, "", "task"},
		{"between task and work package", 1, ItemTask, "task", "work_package"},
		{"between work package and activity", 2, ItemWorkPackage, "work_package", "activity"},
		{"below every level", 3, ItemActivity, "activity", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := order.Levels()
			placed, err := order.Insert(newLevel(t, 1, "added", tc.shape), tc.at, 0, between)
			if err != nil {
				t.Fatal(err)
			}
			after := NewRankOrder(append(order.Levels(), placed))
			if tc.above != "" && !after.Above(tc.above, "added") {
				t.Errorf("%s does not rank above the new level", tc.above)
			}
			if tc.below != "" && !after.Above("added", tc.below) {
				t.Errorf("the new level does not rank above %s", tc.below)
			}
			for i, l := range order.Levels() {
				if l.Rank != before[i].Rank {
					t.Errorf("%s changed its key", l.Key)
				}
			}
		})
	}
}

// D-2, L-2: no task level below a work package level, no work package below an activity; a system
// level moves only among the levels of its shape.
func TestTheRankKeepsTheShapesInOrder(t *testing.T) {
	order := NewRankOrder(nil)
	if _, err := order.Insert(newLevel(t, 1, "epic", ItemTask), 3, 0, between); levelCode(err) != "levels.shape_order" {
		t.Errorf("a task level below the activities answered %v", err)
	}
	if _, err := order.Insert(newLevel(t, 1, "phase", ItemWorkPackage), 0, 0, between); levelCode(err) != "levels.shape_order" {
		t.Errorf("a work package level above the tasks answered %v", err)
	}
	if _, err := order.Move("activity", 0, between); levelCode(err) != "levels.system_rank" {
		t.Errorf("the activity level moved above the task answered %v", err)
	}
	epic, err := order.Insert(newLevel(t, 1, "epic", ItemTask, "task"), 0, 0, between)
	if err != nil {
		t.Fatal(err)
	}
	withEpic := NewRankOrder(append(order.Levels(), epic))
	if _, err := withEpic.Move("task", 0, between); levelCode(err) != "levels.rank_order" {
		t.Errorf("the task moved above the epic that holds it answered %v", err)
	}
	if _, err := order.Insert(newLevel(t, 2, "story", ItemTask, "epic"), 3, 0, between); err == nil {
		t.Error("a level naming an unknown child was placed")
	}
	if _, err := withEpic.Insert(newLevel(t, 2, "story", ItemTask, "epic"), 1, 0, between); levelCode(err) != "levels.rank_order" {
		t.Errorf("a child ranked above its level answered %v", err)
	}
	if _, err := withEpic.Insert(newLevel(t, 2, "story", ItemWorkPackage, "epic"), 3, 0, between); levelCode(err) != "levels.shape_order" {
		t.Errorf("a task level under a work package level answered %v", err)
	}
}

// D-2, L-1, UC-WRK-47 check 9: thirty levels in use at most, an archived one not counted; ten of a
// hub's own; the installation's bound where tighter.
func TestTheBoundsOfTheLevels(t *testing.T) {
	levels := SystemLevels()
	rank := "b"
	for i := 0; len(levels) < MaxWorkspaceLevels; i++ {
		rank += "1"
		l := newLevel(t, i+10, "level_"+strconv.Itoa(i), ItemActivity)
		l.Rank = "a9" + rank
		levels = append(levels, l)
	}
	full := NewRankOrder(levels)
	if _, err := full.Insert(newLevel(t, 99, "one_more", ItemActivity), 30, 0, between); levelCode(err) != "levels.workspace_full" {
		t.Errorf("the thirty-first level answered %v", err)
	}
	archived := levelNow
	levels[len(levels)-1].ArchivedAt = &archived
	if _, err := NewRankOrder(levels).Insert(newLevel(t, 99, "one_more", ItemActivity), 30, 0, between); err != nil {
		t.Errorf("an archived level was counted: %v", err)
	}
	if _, err := NewRankOrder(nil).Insert(newLevel(t, 99, "one_more", ItemActivity), 3, 3, between); levelCode(err) != "levels.bound" {
		t.Errorf("an installation bound of three answered %v", err)
	}

	hubs := SystemLevels()
	for i := range MaxHubLevels {
		l := newLevel(t, i+40, "hub_"+strconv.Itoa(i), ItemActivity)
		l.HubID = levelHub
		l.Rank = "a9" + strings.Repeat("1", i+1)
		hubs = append(hubs, l)
	}
	eleventh := newLevel(t, 98, "hub_eleven", ItemActivity)
	eleventh.HubID = levelHub
	if _, err := NewRankOrder(hubs).Insert(eleventh, 20, 0, between); levelCode(err) != "levels.hub_full" {
		t.Errorf("the hub's eleventh level answered %v", err)
	}
}

// D-2: the position counts only what the reader may read, so a hub's level out of reach leaves no
// gap.
func TestThePositionLeavesOutWhatTheReaderCannotRead(t *testing.T) {
	hidden := newLevel(t, 5, "hidden", ItemTask)
	hidden.HubID, hidden.Rank = levelHub, "Z"
	order := NewRankOrder(append(SystemLevels(), hidden))
	everyone := order.Position("task", nil)
	reader := order.Position("task", func(l LevelDefinition) bool { return l.HubID.IsZero() })
	if everyone != 1 || reader != 0 {
		t.Errorf("task stands at %d for everyone and %d for a reader without the hub", everyone, reader)
	}
	if order.Position("hidden", func(l LevelDefinition) bool { return l.HubID.IsZero() }) != -1 {
		t.Error("a level out of reach has a position")
	}
}

// A level's name in a reader's language (UC-WRK-47 check 7): the language's own, else its base
// language's, else the level's name; empty for a system level nobody named.
func TestALevelsNameInALanguage(t *testing.T) {
	named := LevelDefinition{Key: "epic", Name: "Epic", Translations: map[string]LevelText{"de": {Name: "Vorhaben"}, "fr-CA": {Name: "Épopée"}}}
	tests := []struct {
		name   string
		level  LevelDefinition
		locale string
		want   string
	}{
		{"the language's own", named, "de", "Vorhaben"},
		{"the base language's", named, "de-AT", "Vorhaben"},
		{"a regional one", named, "fr-CA", "Épopée"},
		{"none for the language", named, "it", "Epic"},
		{"no locale", named, "", "Epic"},
		{"a system level nobody named", SystemLevels()[0], "de", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.level.NameIn(tc.locale); got != tc.want {
				t.Errorf("NameIn(%q) = %q, want %q", tc.locale, got, tc.want)
			}
		})
	}
}

// A level not yet made is placed as its create places it, checked as its create
// checks its key, its shape and the bounds, so a ladder naming it reads it; nothing is stored.
func TestAPlannedLevelIsPlacedAsItsCreateWouldPlaceIt(t *testing.T) {
	order := NewRankOrder(nil)
	planned, err := order.Planned(LevelDefinition{Key: "epic", Shape: ItemTask}, 0, 0, between)
	if err != nil {
		t.Fatal(err)
	}
	planned, err = planned.Planned(LevelDefinition{Key: "feature", Shape: ItemTask}, 1, 0, between)
	if err != nil {
		t.Fatal(err)
	}
	withHub, err := planned.Planned(LevelDefinition{Key: "squad", Shape: ItemTask, HubID: shared.MustParseID("0190a8f0-0000-7000-8000-0000000000aa")}, 0, 0, between)
	if err != nil {
		t.Fatal(err)
	}
	var keys []string
	for _, l := range planned.InUse() {
		keys = append(keys, l.Key)
	}
	if got := strings.Join(keys, " "); got != "epic feature task work_package activity" {
		t.Errorf("the planned order is %s", got)
	}
	if len(order.InUse()) != 3 {
		t.Errorf("planning changed the order it started from: %v", order.InUse())
	}
	for name, tc := range map[string]struct {
		level LevelDefinition
		code  string
	}{
		"a key the workspace holds":       {LevelDefinition{Key: "epic", Shape: ItemTask}, "levels.key_taken"},
		"a system level's key":            {LevelDefinition{Key: "task", Shape: ItemTask}, "levels.key_reserved"},
		"a malformed key":                 {LevelDefinition{Key: "Epic", Shape: ItemTask}, "levels.key_malformed"},
		"no shape":                        {LevelDefinition{Key: "phase"}, "levels.shape_order"},
		"nesting past the bound":          {LevelDefinition{Key: "phase", Shape: ItemTask, Nests: MaxLevelNests + 1}, "levels.bound"},
		"more children than bound":        {LevelDefinition{Key: "phase", Shape: ItemTask, Children: make([]string, MaxLevelChildren+1)}, "levels.bound"},
		"an activity with children":       {LevelDefinition{Key: "step", Shape: ItemActivity, Children: []string{"task"}}, "levels.shape_order"},
		"a board below the task shape":    {LevelDefinition{Key: "part", Shape: ItemWorkPackage, Board: true}, "structure.board_level_invalid"},
		"a key another hub's level holds": {LevelDefinition{Key: "squad", Shape: ItemTask}, "levels.key_taken_in_hub"},
	} {
		if _, err := withHub.Planned(tc.level, 0, 0, between); levelCode(err) != tc.code {
			t.Errorf("%s: answered %v, want %s", name, err, tc.code)
		}
	}
	if _, err := order.Planned(LevelDefinition{Key: "epic", Shape: ItemTask}, 0, 3, between); levelCode(err) != "levels.bound" {
		t.Errorf("past the bound: answered %v", err)
	}
}

// A position the writer counts among the levels it sees lands next to those levels; another hub's
// own levels, unseen, keep their places and take no number.
func TestAPositionAmongTheSeenLevels(t *testing.T) {
	hub, other := shared.ID("hub"), shared.ID("other")
	order := NewRankOrder([]LevelDefinition{
		{Key: "theme", Shape: ItemTask, Rank: "a0", HubID: other},
		{Key: "epic", Shape: ItemTask, Rank: "a1"},
		{Key: "mine", Shape: ItemTask, Rank: "a2", HubID: hub},
		{Key: "hidden", Shape: ItemTask, Rank: "a3", HubID: other},
		{Key: "story", Shape: ItemTask, Rank: "a4"},
		{Key: "late", Shape: ItemTask, Rank: "a5", HubID: other},
	})
	sees := func(l LevelDefinition) bool { return l.HubID.IsZero() || l.HubID == hub }
	cases := []struct {
		name string
		at   int
		key  string
		want int
	}{
		{"the top: below the unseen level above every seen one", 0, "new", 1},
		{"above the second seen level", 1, "new", 2},
		{"above the third seen level, past an unseen one", 2, "new", 4},
		{"past every seen level: just below the last", 3, "new", 5},
		{"far past the end", 9, "new", 5},
		{"a negative position counts as the top", -1, "new", 1},
		{"the level that moves counts in neither", 1, "epic", 3},
		{"a level sent to its own place stays past the unseen level above it", 2, "story", 4},
		{"a level sent to its own place stays above the unseen level below it", 1, "mine", 2},
	}
	for _, c := range cases {
		if got := order.Seen(c.at, c.key, sees); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
}
