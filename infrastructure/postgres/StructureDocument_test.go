// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// UC-FLW-01 check 3: the types a level offers are stored and read back in their order, and the
// empty offer - every type - stays a decision rather than reading as "inherit".
func TestTheOfferedEntryTypesSurviveTheDocument(t *testing.T) {
	cases := map[string]map[work.ItemType][]string{
		"narrowed":   {work.ItemTask: {"feature", "bug"}},
		"every type": {},
	}
	for name, offered := range cases {
		t.Run(name, func(t *testing.T) {
			encoded, err := json.Marshal(valuesDocument(work.StructureValues{EntryTypes: offered}))
			if err != nil {
				t.Fatal(err)
			}
			var document structureSettingsDocument
			if err := json.Unmarshal(encoded, &document); err != nil {
				t.Fatal(err)
			}
			read := valuesFrom(&document)
			if !read.Has(work.SettingEntryTypes) || len(read.EntryTypes) != len(offered) ||
				!slices.Equal(read.EntryTypes[work.ItemTask], offered[work.ItemTask]) {
				t.Fatalf("read back %v from %s", read.EntryTypes, encoded)
			}
		})
	}
	if valuesFrom(&structureSettingsDocument{Completion: "MANUAL"}).Has(work.SettingEntryTypes) {
		t.Error("a document without the key decides the offer")
	}
}

// D-4: a level of the workspace's own keeps its fields and entry types under its key beside the
// shapes, and the ladder's board mark travels with the ladder alone.
func TestALevelsFieldsAndTheBoardMarkSurviveTheDocument(t *testing.T) {
	values := work.StructureValues{
		Levels: []work.Level{{Type: work.ItemTask, Key: "task", Board: true, Standalone: true}},
		Fields: map[work.ItemType]work.LevelFields{
			work.ItemTask: {Capabilities: []work.Capability{work.CapabilityCompletion}},
			"story":       {Capabilities: []work.Capability{work.CapabilityCompletion, work.CapabilityDueDate}},
		},
		EntryTypes:   map[work.ItemType][]string{"story": {"bug"}},
		BoardPlacing: true,
	}
	encoded, err := json.Marshal(valuesDocument(values))
	if err != nil {
		t.Fatal(err)
	}
	var document structureSettingsDocument
	if err := json.Unmarshal(encoded, &document); err != nil {
		t.Fatal(err)
	}
	read := valuesFrom(&document)
	if !slices.Equal(read.Fields["story"].Capabilities, values.Fields["story"].Capabilities) ||
		!slices.Equal(read.EntryTypes["story"], []string{"bug"}) || !read.BoardPlacing {
		t.Fatalf("read back %+v from %s", read, encoded)
	}
	values.Levels = nil
	if encoded, err = json.Marshal(valuesDocument(values)); err != nil {
		t.Fatal(err)
	}
	var without structureSettingsDocument
	if err := json.Unmarshal(encoded, &without); err != nil || valuesFrom(&without).BoardPlacing {
		t.Errorf("a layer without a ladder carries the board mark: %s", encoded)
	}
}

// A rung's own plural is stored beside its name and read back; a rung without one stores no key.
func TestARungsOwnPluralSurvivesTheDocument(t *testing.T) {
	values := work.StructureValues{Levels: []work.Level{
		{Type: work.ItemWorkPackage, Key: "work_package", Name: "Teilaufgabe", PluralName: "Teilaufgaben"},
		{Type: work.ItemTask, Key: "task", Board: true},
	}}
	encoded, err := json.Marshal(valuesDocument(values))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(encoded), "plural_name") != 1 {
		t.Errorf("stored %s", encoded)
	}
	var document structureSettingsDocument
	if err := json.Unmarshal(encoded, &document); err != nil {
		t.Fatal(err)
	}
	if read := valuesFrom(&document); read.Levels[0].PluralName != "Teilaufgaben" || read.Levels[1].PluralName != "" {
		t.Fatalf("read back %+v from %s", read.Levels, encoded)
	}
}
