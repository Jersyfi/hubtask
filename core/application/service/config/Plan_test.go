// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Contract §10: ModuleState.bundle names the template@version whose applied part switched a
// product on at the place; the latest such part wins, and a part that leaves a product alone or
// switches it off names nothing for it.
func TestABundleNamesTheTemplateThatSwitchedAProductOnHere(t *testing.T) {
	hub := shared.ID("0190a8f0-0000-7000-8000-0000000000b1")
	other := shared.ID("0190a8f0-0000-7000-8000-0000000000b2")
	at := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	switches := func(states map[string]string) domain.Document {
		section := domain.Section{}
		for key, state := range states {
			section[key] = domain.Block{switchAttribute: state}
		}
		return domain.Document{sectionModules: section}
	}
	s := &store{uses: []domain.TemplateUse{
		{HubID: hub, TemplateKey: "kanban", Version: 2, At: at,
			Document: switches(map[string]string{"planning": "ON", "whiteboard": "ON", "knowledge": "OFF"})},
		{HubID: hub, TemplateKey: "scrum", Version: 3, At: at.Add(time.Hour),
			Document: switches(map[string]string{"planning": "ON", "time": "INHERIT"})},
		{HubID: other, TemplateKey: "it_service", Version: 1, At: at, Document: switches(map[string]string{"service_desk": "ON"})},
		{TemplateKey: "goals", Version: 4, At: at, Document: switches(map[string]string{"goals": "ON"})},
	}}
	taken := TakenTemplates{Store: s}

	bundles, err := taken.Bundles(t.Context(), hub)
	if err != nil {
		t.Fatal(err)
	}
	want := map[module.Key]string{module.Planning: "scrum@3", module.Whiteboard: "kanban@2"}
	if len(bundles) != len(want) {
		t.Fatalf("bundles %v, want %v", bundles, want)
	}
	for key, name := range want {
		if bundles[key] != name {
			t.Errorf("%s: bundle %q, want %q", key, bundles[key], name)
		}
	}

	workspace, err := taken.Bundles(t.Context(), "")
	if err != nil || len(workspace) != 1 || workspace[module.Goals] != "goals@4" {
		t.Fatalf("the workspace's bundles %v (%v), want Goals by goals@4", workspace, err)
	}
}

// Contract §10, concept §7.8: a bundle added with add_only adds what the place lacks and overwrites
// nothing. A change to a value the place has is left out of the plan as KEPT, a product it
// switches on is added, and the plan names what it adds.
func TestABundleAddedOnlyAddsWhatThePlaceLacksAndKeepsTheRest(t *testing.T) {
	f := newFixture()
	f.world.types["bug"] = map[string]any{"key": "bug", "name": "Bug", "level": "TASK", "system": false, "position": 1}
	invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "tracker", "name": "Tracker", "document": map[string]any{
			"types": map[string]any{
				"bug":   map[string]any{"name": "Defect", "level": "TASK"},
				"story": map[string]any{"name": "Story", "level": "TASK"},
			},
			"modules": map[string]any{"workflows": map[string]any{"switch": "OFF"}},
		},
	})
	plan := func(addOnly bool) usecase.Output {
		t.Helper()
		return invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "tracker", "add_only": addOnly})
	}
	changed := func(out usecase.Output) map[string]string {
		ops := map[string]string{}
		for _, change := range out["changes"].([]usecase.Output) {
			ops[change["path"].(string)] = change["op"].(string)
		}
		return ops
	}

	whole := changed(plan(false))
	if whole["types.bug"] != "CHANGE" || whole["types.story"] != "ADD" || whole["modules.workflows"] != "CHANGE" {
		t.Fatalf("the whole bundle plans %v", whole)
	}

	out := plan(true)
	if ops := changed(out); len(ops) != 1 || ops["types.story"] != "ADD" {
		t.Fatalf("added only, the bundle plans %v, want the story type alone", ops)
	}
	kept := map[string]usecase.Output{}
	for _, row := range out["upgrade"].([]usecase.Output) {
		if row["state"] == "KEPT" {
			kept[row["path"].(string)] = row
		}
	}
	if len(kept) != 2 || kept["types.bug"] == nil || kept["modules.workflows"] == nil || kept["types.bug"]["removed"] != false {
		t.Fatalf("kept %v, want the bug type and the Workflows switch", kept)
	}
	adds := out["adds"].([]usecase.Output)
	if len(adds) != 1 || adds[0]["section"] != "types" || adds[0]["key"] != "story" {
		t.Fatalf("adds %v, want the story type", adds)
	}
	document := out["document"].(map[string]any)
	if bug, _ := document["types"].(map[string]any)["bug"].(map[string]any); bug != nil && bug["name"] != "Bug" {
		t.Errorf("the plan's document overwrites the bug type: %v", bug)
	}
}

// Concept §7.8: a product the bundle switches on is something the place lacks, so add_only adds
// it; a product already on is no change.
func TestABundleAddedOnlySwitchesOnTheProductsThePlaceLacks(t *testing.T) {
	f := newFixture()
	f.world.workflowsOff = true
	invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "switch_on", "name": "Switch on", "document": map[string]any{
			"modules": map[string]any{"workflows": map[string]any{"switch": "ON"}},
		},
	})
	out := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "switch_on", "add_only": true})
	changes := out["changes"].([]usecase.Output)
	if len(changes) != 1 || changes[0]["path"] != "modules.workflows" || changes[0]["op"] != "CHANGE" {
		t.Fatalf("added only, switching Workflows on plans %v", changes)
	}
	for _, row := range out["upgrade"].([]usecase.Output) {
		if row["state"] == "KEPT" {
			t.Fatalf("switching a product on was kept: %v", row)
		}
	}
}
