// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"
	"testing"
	"time"
)

// D-4: the fields and entry types settings are keyed by level; a level of the workspace's own only
// narrows its shape's profile.
func TestTheFieldsAreKeyedByLevel(t *testing.T) {
	archived := agileRank().Levels()
	at := time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)
	for i := range archived {
		if archived[i].Key == "feature" {
			archived[i].ArchivedAt = &at
		}
	}
	withArchived := NewStructureBound(withTaskHoldingActivities(), withTaskHoldingActivities()).
		WithLevels(NewRankOrder(archived), 0)
	completion := []Capability{CapabilityCompletion}
	cases := []struct {
		name   string
		bound  StructureBound
		fields map[ItemType]LevelFields
		want   string
	}{
		{"a system level by its shape", agileBound(0), map[ItemType]LevelFields{ItemTask: {Capabilities: completion}}, ""},
		{"an own level narrowing its shape", agileBound(0), map[ItemType]LevelFields{
			"epic":  {Capabilities: []Capability{CapabilityCompletion, CapabilityDueDate}},
			"phase": {Capabilities: []Capability{CapabilityCompletion, CapabilityNotes}},
		}, ""},
		{"an own level widening its shape", agileBound(0), map[ItemType]LevelFields{
			"phase": {Capabilities: []Capability{CapabilityCompletion, CapabilityBucket}},
		}, "structure.widens"},
		{"an own level without completion", agileBound(0), map[ItemType]LevelFields{"epic": {Capabilities: []Capability{CapabilityDueDate}}}, "structure.setting_invalid"},
		{"a level the workspace does not have", agileBound(0), map[ItemType]LevelFields{"saga": {Capabilities: completion}}, "levels.unknown"},
		{"an archived level", withArchived, map[ItemType]LevelFields{"feature": {Capabilities: completion}}, "levels.unknown"},
		{"a system level spelled by its key", agileBound(0), map[ItemType]LevelFields{"task": {Capabilities: completion}}, "levels.unknown"},
		{"a shape the installation does not hold", agileBound(0), map[ItemType]LevelFields{"MILESTONE": {Capabilities: completion}}, "structure.widens"},
		{"an own level without the workspace's levels", NewStructureBound(seededMatrix(), seededMatrix()), map[ItemType]LevelFields{"epic": {Capabilities: completion}}, "levels.unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.bound.Validate(StructureValues{Fields: tc.fields}, nil)
			switch {
			case tc.want == "" && err != nil:
				t.Fatalf("refused: %v", err)
			case tc.want != "" && err == nil:
				t.Fatalf("accepted, want %s", tc.want)
			case tc.want != "" && detailOf(t, err) != tc.want:
				t.Fatalf("refused %s, want %s", detailOf(t, err), tc.want)
			}
		})
	}
}

// D-4: entry types name a level the same way.
func TestTheEntryTypesAreKeyedByLevel(t *testing.T) {
	if _, err := agileBound(0).Validate(StructureValues{EntryTypes: map[ItemType][]string{"epic": {"initiative"}}}, nil); err != nil {
		t.Fatalf("an own level's types refused: %v", err)
	}
	_, err := agileBound(0).Validate(StructureValues{EntryTypes: map[ItemType][]string{"saga": {"initiative"}}}, nil)
	if err == nil || detailOf(t, err) != "levels.unknown" {
		t.Fatalf("an unknown level's types: %v", err)
	}
}

// D-4: a stored value keeps an own level's fields, clipped to its shape, beside the shapes; a key
// the workspace no longer has is dropped on read, never refused.
func TestClipKeepsAnOwnLevelsFieldsInsideItsShape(t *testing.T) {
	clipped := agileBound(0).Clip(StructureValues{
		Fields: map[ItemType]LevelFields{
			"phase": {Capabilities: []Capability{CapabilityBucket, CapabilityNotes}},
			"saga":  {Capabilities: []Capability{CapabilityCompletion}},
		},
		EntryTypes: map[ItemType][]string{"epic": {"initiative"}, "saga": {"x"}},
	})
	if got := clipped.Fields["phase"].Capabilities; !slices.Equal(got, []Capability{CapabilityCompletion, CapabilityNotes}) {
		t.Errorf("phase clipped to %v", got)
	}
	if _, kept := clipped.Fields["saga"]; kept {
		t.Error("a level the workspace does not have is kept")
	}
	if len(clipped.Fields[ItemTask].Capabilities) == 0 {
		t.Error("the system level left unsaid lost its default")
	}
	if !slices.Equal(clipped.EntryTypes["epic"], []string{"initiative"}) || clipped.EntryTypes["saga"] != nil {
		t.Errorf("entry types clipped to %v", clipped.EntryTypes)
	}
}

// D-4: an own level that its value leaves unsaid carries its shape's system level's fields here;
// its entry types never take its shape's.
func TestALevelReadsItsFieldsOrItsShapes(t *testing.T) {
	values := StructureValues{
		Fields: map[ItemType]LevelFields{
			ItemTask: {Capabilities: []Capability{CapabilityCompletion, CapabilityDueDate}},
			"epic":   {Capabilities: []Capability{CapabilityCompletion}},
		},
		EntryTypes: map[ItemType][]string{ItemTask: {"bug"}},
	}
	epic, feature, task := Level{Type: ItemTask, Key: "epic"}, Level{Type: ItemTask, Key: "feature"}, Level{Type: ItemTask, Key: "task"}
	if fields, _ := values.FieldsOf(epic); len(fields.Capabilities) != 1 {
		t.Errorf("epic carries %v", fields.Capabilities)
	}
	if fields, _ := values.FieldsOf(feature); len(fields.Capabilities) != 2 {
		t.Errorf("feature carries %v, want the task's", fields.Capabilities)
	}
	if task.SettingKey() != ItemTask || (Level{Type: ItemTask}).SettingKey() != ItemTask || epic.SettingKey() != "epic" {
		t.Error("a system level is not keyed by its shape")
	}
	if _, offered := values.EntryTypesOf(feature); offered {
		t.Error("an own level took its shape's entry types")
	}
	if keys, _ := values.EntryTypesOf(task); !slices.Equal(keys, []string{"bug"}) {
		t.Errorf("the task offers %v", keys)
	}
}

// D-4: old lock keys resolve, and a level of the workspace's own locks under its key.
func TestALockNamesALevel(t *testing.T) {
	cases := map[string]bool{
		"fields.TASK.DUE_DATE":   true,
		"fields.epic.DUE_DATE":   true,
		"fields.phase.NOTES":     true,
		"fields.phase.BUCKET":    false,
		"fields.saga.DUE_DATE":   false,
		"fields.task.DUE_DATE":   false,
		"fields.ACTIVITY.BUCKET": false,
		"views":                  true,
	}
	for raw, want := range cases {
		_, err := ParseLockKey(raw, agileBound(0))
		if (err == nil) != want {
			t.Errorf("%s: err %v, want accepted %v", raw, err, want)
		}
	}
	locked := map[ItemType]LevelFields{"epic": {Capabilities: []Capability{CapabilityCompletion, CapabilityDueDate}}}
	fields := map[ItemType]LevelFields{"epic": {Capabilities: []Capability{CapabilityCompletion}}}
	fixed := fixCapabilities(fields, locked, []LockKey{"fields.epic.DUE_DATE"}, nil)
	if !slices.Contains(fixed["epic"].Capabilities, CapabilityDueDate) {
		t.Errorf("the own level's lock did not hold: %v", fixed["epic"].Capabilities)
	}
}

// D-4: a hub's own level is named in the fields and entry types of its hub alone.
func TestAHubsLevelIsKeyedInItsHubAlone(t *testing.T) {
	values := StructureValues{Fields: map[ItemType]LevelFields{"phase": {Capabilities: []Capability{CapabilityCompletion}}}}
	if err := agileBound(0).LevelsAt(values, ""); err == nil || detailOf(t, err) != "levels.unknown" {
		t.Errorf("the workspace's fields named the hub's level: %v", err)
	}
	if err := agileBound(0).LevelsAt(StructureValues{EntryTypes: map[ItemType][]string{"phase": {"x"}}}, ""); err == nil {
		t.Error("the workspace's entry types named the hub's level")
	}
	if err := agileBound(0).LevelsAt(values, ladderHub); err != nil {
		t.Errorf("the hub's own fields refused: %v", err)
	}
}
