// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"errors"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// testBound is the installation's matrix as domain-model.md §2 ships it. The shared table with the
// client is read by the application's test (Hidden_test.go), since the domain does not decode.
func testBound() StructureBound {
	profiles := []CapabilityProfile{
		{Type: ItemTask, Capabilities: []Capability{
			CapabilityCompletion, CapabilityDueDate, CapabilityReminder, CapabilityAssignment,
			CapabilityMembers, CapabilityBucket, CapabilityNotes, CapabilityLabels, CapabilityComments,
			CapabilityCover, CapabilityAttachments, CapabilityHistory, CapabilityRecurrence,
			CapabilityCustomFields,
		}, AllowedChildTypes: []ItemType{ItemWorkPackage, ItemActivity}, MaxDepth: 3},
		{Type: ItemWorkPackage, Capabilities: []Capability{
			CapabilityCompletion, CapabilityDueDate, CapabilityReminder, CapabilityAssignment,
			CapabilityMembers, CapabilityNotes, CapabilityLabels, CapabilityComments,
			CapabilityAttachments, CapabilityHistory, CapabilityCustomFields,
		}, AllowedChildTypes: []ItemType{ItemActivity}, MaxDepth: 2},
		{Type: ItemActivity, Capabilities: []Capability{
			CapabilityCompletion, CapabilityDueDate, CapabilityReminder, CapabilityAssignment,
			CapabilityHistory,
		}, MaxDepth: 1},
	}
	return NewStructureBound(profiles, profiles)
}

func TestAnActivityUnderAHiddenWorkPackageIsHiddenThoughItsTypeIsOffered(t *testing.T) {
	bound := testBound()
	offered := NewOffered(bound, EffectiveStructure{Values: StructureValues{
		Levels: []Level{{Type: ItemTask}, {Type: ItemActivity}},
	}})
	if offered.Hidden(ItemActivity, "", []ItemType{ItemTask}).Level {
		t.Error("an activity directly under a task is hidden")
	}
	if !offered.Hidden(ItemActivity, "", []ItemType{ItemWorkPackage, ItemTask}).Level {
		t.Error("an activity under a work package is shown although the work package is hidden")
	}
}

func listOffered(t *testing.T) (Offered, StructureBound) {
	t.Helper()
	bound := testBound()
	values := StructureValues{
		Levels: []Level{{Type: ItemTask}},
		Fields: map[ItemType]LevelFields{
			ItemTask: {Capabilities: []Capability{CapabilityCompletion, CapabilityHistory, CapabilityCustomFields}},
		},
	}
	return NewOffered(bound, EffectiveStructure{Values: values}), bound
}

func TestAHiddenValueIsRefusedAsHiddenAndAMissingOneAsUnsupported(t *testing.T) {
	offered, bound := listOffered(t)
	task, _ := bound.Profile(ItemTask)
	narrowed := offered.Narrow(task, "")

	err := narrowed.Require(CapabilityDueDate, "/due_at")
	var refusal *shared.Error
	if !errors.As(err, &refusal) || !errors.Is(err, shared.ErrCapabilityNotSupported) {
		t.Fatalf("a hidden due date answered %v, want capability_not_supported", err)
	}
	if refusal.DetailCode != "items.capability_hidden" {
		t.Errorf("detail = %q, want items.capability_hidden", refusal.DetailCode)
	}
	if refusal.Params["capability"] != "DUE_DATE" || refusal.Params["item_type"] != "TASK" {
		t.Errorf("params = %v, want the type and the capability only", refusal.Params)
	}

	activity, _ := bound.Profile(ItemActivity)
	err = offered.Narrow(activity, "").Require(CapabilityNotes, "/notes")
	if !errors.As(err, &refusal) || refusal.DetailCode != "items.capability_not_supported" {
		t.Errorf("notes on an activity answered %v, want the installation's items.capability_not_supported", err)
	}
}

func TestCompletionIsNeverHidden(t *testing.T) {
	bound := testBound()
	values := StructureValues{
		Levels: []Level{{Type: ItemTask}},
		Fields: map[ItemType]LevelFields{ItemTask: {Capabilities: []Capability{CapabilityHistory}}},
	}
	offered := NewOffered(bound, EffectiveStructure{Values: values})
	task, _ := bound.Profile(ItemTask)
	if err := offered.Narrow(task, "").Require(CapabilityCompletion, "/completion"); err != nil {
		t.Errorf("completion refused: %v", err)
	}
	if slices.Contains(offered.Hidden(ItemTask, "", nil).Capabilities, CapabilityCompletion) {
		t.Error("completion is marked hidden")
	}
}

// The history keeps the installation's form: a task's history does not turn compact because its
// collection stopped offering notes, labels, comments and fields.
func TestTheHistoryFormIgnoresTheStructure(t *testing.T) {
	bound := testBound()
	values := StructureValues{
		Levels: []Level{{Type: ItemTask}},
		Fields: map[ItemType]LevelFields{ItemTask: {Capabilities: []Capability{CapabilityCompletion}}},
	}
	task, _ := bound.Profile(ItemTask)
	narrowed := NewOffered(bound, EffectiveStructure{Values: values}).Narrow(task, "")
	if narrowed.HistoryIsCompact() {
		t.Error("a task's history turned compact under a narrower structure")
	}
	activity, _ := bound.Profile(ItemActivity)
	if !OfferedByBound(bound).Narrow(activity, "").HistoryIsCompact() {
		t.Error("an activity's history is no longer compact")
	}
}

func TestTheBoundOffersEverything(t *testing.T) {
	bound := testBound()
	offered := OfferedByBound(bound)
	for _, itemType := range bound.Types() {
		got := offered.Hidden(itemType, "", []ItemType{ItemWorkPackage, ItemTask})
		if got.Level || len(got.Capabilities) != 0 {
			t.Errorf("%s: the bound hides %+v", itemType, got)
		}
	}
}

func TestALevelRefusalNamesTheTypeAndTheField(t *testing.T) {
	offered, _ := listOffered(t)
	err := offered.RequireLevel(ItemWorkPackage, []ItemType{ItemTask}, "/type")
	var refusal *shared.Error
	if !errors.As(err, &refusal) || !errors.Is(err, shared.ErrCapabilityNotSupported) {
		t.Fatalf("answered %v, want capability_not_supported", err)
	}
	if refusal.DetailCode != "items.level_hidden" || refusal.Params["item_type"] != "WORK_PACKAGE" {
		t.Errorf("refusal = %s %v", refusal.DetailCode, refusal.Params)
	}
	if len(refusal.Fields) != 1 || refusal.Fields[0].Path != "/type" {
		t.Errorf("fields = %v, want /type", refusal.Fields)
	}
	// A type the installation does not hold is the installation's question, not the structure's.
	if err := offered.RequireLevel(ItemType("MILESTONE"), nil, ""); err != nil {
		t.Errorf("an unknown type answered %v", err)
	}
}

// Counted asks Hidden's level question the way a statement over an entry's path does: an entry is
// shown exactly where its type and every type above it are counted. Every combination of levels,
// under the full bound and under one that no longer holds the activity, over every chain the
// matrix allows.
func TestCountedTypesAnswerWhatHiddenAnswers(t *testing.T) {
	full := testBound()
	profiles := []CapabilityProfile{}
	for _, itemType := range []ItemType{ItemTask, ItemWorkPackage} {
		profile, _ := full.Profile(itemType)
		profile.AllowedChildTypes = slices.DeleteFunc(slices.Clone(profile.AllowedChildTypes),
			func(child ItemType) bool { return child == ItemActivity })
		profiles = append(profiles, profile)
	}
	withoutActivities := NewStructureBound(profiles, profiles)

	chains := [][]ItemType{
		{ItemTask}, {ItemWorkPackage, ItemTask}, {ItemActivity, ItemTask},
		{ItemActivity, ItemWorkPackage, ItemTask},
	}
	for _, bound := range []StructureBound{full, withoutActivities} {
		for mask := 1; mask < 8; mask++ {
			var levels []Level
			for i, itemType := range ItemTypes() {
				if mask&(1<<i) != 0 {
					levels = append(levels, Level{Type: itemType})
				}
			}
			offered := NewOffered(bound, EffectiveStructure{Values: StructureValues{Levels: levels}})
			counted := offered.Counted()
			for _, chain := range chains {
				shown := true
				for _, itemType := range chain {
					shown = shown && slices.Contains(counted, itemType)
				}
				if hidden := offered.Hidden(chain[0], "", chain[1:]).Level; hidden == shown {
					t.Errorf("levels %v, chain %v: Hidden says %v, Counted shows %v", levels, chain, hidden, shown)
				}
			}
		}
	}
}

func TestWhatLiesBelowIsHiddenWhereAnyTypeOnTheWayIs(t *testing.T) {
	offered := NewOffered(testBound(), EffectiveStructure{Values: StructureValues{
		Levels: []Level{{Type: ItemTask}, {Type: ItemActivity}},
	}})
	for _, tc := range []struct {
		name  string
		types []ItemType
		want  bool
	}{
		{"nothing on the way", nil, false},
		{"an offered activity directly under", []ItemType{ItemActivity}, false},
		{"a work package", []ItemType{ItemWorkPackage}, true},
		{"an activity under a work package", []ItemType{ItemActivity, ItemWorkPackage}, true},
		{"in either order", []ItemType{ItemWorkPackage, ItemActivity}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := offered.HidesAnyOf(tc.types); got != tc.want {
				t.Errorf("HidesAnyOf(%v) = %v, want %v", tc.types, got, tc.want)
			}
		})
	}
}

// D-4 at the gate: an entry's fields and entry types are read by its level, a system level by its
// shape and a level of the workspace's own by its key; an own level the value leaves unsaid carries
// its shape's fields but never takes its shape's list of types.
func TestAnEntrysFieldsAndTypesAreReadByItsLevel(t *testing.T) {
	bound := testBound()
	values := StructureValues{
		Levels: []Level{{Type: ItemTask, Key: "epic"}, {Type: ItemTask, Key: "task"}},
		Fields: map[ItemType]LevelFields{
			ItemTask: {Capabilities: []Capability{CapabilityCompletion}},
			"epic":   {Capabilities: []Capability{CapabilityCompletion, CapabilityDueDate}},
		},
		EntryTypes: map[ItemType][]string{ItemTask: {"chore"}, "epic": {"initiative"}},
	}
	offered := NewOffered(bound, EffectiveStructure{Values: values})
	task, _ := bound.Profile(ItemTask)
	for _, tc := range []struct {
		level    string
		dueDate  bool
		types    []string
		dueShown bool
	}{
		{"epic", true, []string{"initiative"}, true},
		{"", false, []string{"chore"}, false},
		{"task", false, []string{"chore"}, false},
		{"story", false, nil, false},
	} {
		carries := offered.Narrow(task, tc.level).Require(CapabilityDueDate, "/due_at") == nil
		if carries != tc.dueDate {
			t.Errorf("level %q carries a due date: %v", tc.level, carries)
		}
		if got := offered.EntryTypesOn(ItemTask, tc.level); !slices.Equal(got, tc.types) {
			t.Errorf("level %q offers the types %v", tc.level, got)
		}
		hidden := slices.Contains(offered.Hidden(ItemTask, tc.level, nil).Capabilities, CapabilityDueDate)
		if hidden == tc.dueShown {
			t.Errorf("level %q marks the due date hidden: %v", tc.level, hidden)
		}
	}
}

// A type stands on every level of its shape that offers it, not only on the shape's system level:
// a level that names no types offers each one no other level of its shape names (§3.5a).
func TestATypeStandsOnTheLevelsOfItsShapeThatOfferIt(t *testing.T) {
	values := StructureValues{
		Levels: []Level{{Type: ItemTask, Key: "task", Board: true}, {Type: ItemTask, Key: "log_entry"}, {Type: ItemWorkPackage}},
		EntryTypes: map[ItemType][]string{
			ItemTask: {"task", "deliverable"}, "log_entry": {"raid_item", "risk"},
		},
	}
	offered := NewOffered(testBound(), EffectiveStructure{Values: values})
	for _, tc := range []struct {
		shape  ItemType
		key    string
		levels []string
	}{
		{ItemTask, "deliverable", []string{"task"}},
		{ItemTask, "risk", []string{"log_entry"}},
		{ItemTask, "issue", nil},
		{ItemWorkPackage, "work_package", []string{"work_package"}},
		{ItemActivity, "activity", []string{"activity"}},
	} {
		if got := offered.LevelsOfType(tc.shape, tc.key); !slices.Equal(got, tc.levels) {
			t.Errorf("%s stands on %v, want %v", tc.key, got, tc.levels)
		}
	}
	open := NewOffered(testBound(), EffectiveStructure{Values: StructureValues{
		Levels:     []Level{{Type: ItemTask, Key: "task"}, {Type: ItemTask, Key: "log_entry"}},
		EntryTypes: map[ItemType][]string{"log_entry": {"risk"}},
	}})
	if got := open.LevelsOfType(ItemTask, "risk"); !slices.Equal(got, []string{"log_entry"}) {
		t.Errorf("a type another level names stands on %v", got)
	}
	if got := open.LevelsOfType(ItemTask, "chore"); !slices.Equal(got, []string{"task"}) {
		t.Errorf("a type no level names stands on %v", got)
	}
}

// A board's workflows are those of its level's types alone: a type on another level of the shape
// stands in no column (§3.5a).
func TestTheBoardLevelKeepsItsOwnTypes(t *testing.T) {
	offered := NewOffered(testBound(), EffectiveStructure{Values: StructureValues{
		Levels:     []Level{{Type: ItemTask, Key: "phase", Board: true}, {Type: ItemTask, Key: "log_entry"}},
		EntryTypes: map[ItemType][]string{"phase": {"task", "deliverable"}, "log_entry": {"risk", "issue"}},
	}})
	if got := offered.OnBoardLevel([]string{"task", "deliverable", "risk", "issue", "epic"}); !slices.Equal(got, []string{"task", "deliverable"}) {
		t.Errorf("the board level's types are %v", got)
	}
	open := NewOffered(testBound(), EffectiveStructure{Values: StructureValues{
		Levels: []Level{{Type: ItemTask}}, EntryTypes: map[ItemType][]string{},
	}})
	if got := open.OnBoardLevel([]string{"task", "story"}); !slices.Equal(got, []string{"task", "story"}) {
		t.Errorf("a ladder without a board level keeps %v", got)
	}
}
