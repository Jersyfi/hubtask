// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"testing"

	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// Choice 790: a create that names a type and no level lands on the type's own level where it has
// one, else on the first level the ladder allows that offers the type - a template's sample story
// on the Story level, not on the Epic level above it. Without a type, the ladder's default stands.
func TestACreateOfANamedTypeLandsOnItsLevel(t *testing.T) {
	h := newPartHarness()
	collection := h.containers.stored[collectionID]
	collection.Structure.Values.EntryTypes = map[domain.ItemType][]string{
		domain.Level{Type: domain.ItemTask, Key: "epic"}.SettingKey():  {"saga"},
		domain.Level{Type: domain.ItemTask, Key: "story"}.SettingKey(): {"user_story", "defect"},
	}
	h.containers.stored[collectionID] = collection
	gate := h.writer.Gate
	gate.Types = h.items
	create := CreateWorkItem{
		Items: h.items, Containers: h.containers, Profiles: &profiles{rows: systemProfiles()},
		Structure: gate.Structure, Gate: gate, Authorizer: h.authorizer, Ownership: h.authorizer,
		Events: h.events, Changes: h.changes, Audit: h.audit,
		Activity: ActivityJournal{Entries: h.history, IDs: &ids{}}, UnitOfWork: h.uow,
		Clock: clock.Fixed(now), IDs: &ids{}, HLC: &hlcSource{}, Options: &ladderOptions{},
		EntryTypes: &entryTypes{rows: []domain.EntryType{
			{Key: "saga", Level: domain.ItemTask, LevelKey: "epic", Version: 1},
			{Key: "user_story", Level: domain.ItemTask, Version: 1},
			{Key: "defect", Level: domain.ItemTask, Version: 1},
		}},
	}
	for _, tc := range []struct{ entryType, level string }{
		{"saga", "epic"},
		{"user_story", "story"},
		{"defect", "story"},
		{"", "epic"},
	} {
		created, _, err := create.Execute(context.Background(), actor(), CreateWorkItemCommand{
			Type: domain.ItemTask, CollectionID: collectionID, Title: "Sample", EntryType: tc.entryType,
		})
		if err != nil {
			t.Fatalf("%q: %v", tc.entryType, err)
		}
		if got := created.EffectiveLevel(); got != tc.level {
			t.Errorf("a %q lands on %s, want %s", tc.entryType, got, tc.level)
		}
	}
}
