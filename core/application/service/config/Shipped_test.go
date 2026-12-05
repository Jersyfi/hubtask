// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func TestEveryPresetIsOfferedAsATemplateOfItsOrigin(t *testing.T) {
	f := newFixture()
	rows := invoke(t, ListConfigTemplates{f.desk}.Descriptor(), person, nil)["data"].([]usecase.Output)
	origins := map[string]string{}
	for _, row := range rows {
		origins[row["key"].(string)] = row["origin"].(string)
	}
	for _, key := range []string{"list", "tasks", "project", "flow"} {
		if origins[key] != "HUBTASK" {
			t.Errorf("%s is not offered as Hubtask's template: %v", key, origins)
		}
	}
	if origins["installation_0190a8f00000700080000000000000cc"] != "INSTALLATION" {
		t.Errorf("the installation's preset is not offered as its template: %v", origins)
	}
}

func TestTakingAHubtaskTemplatePlansItsStructureAndRecordsItsProvenance(t *testing.T) {
	f := newFixture()
	f.world.structure = map[string]any{}
	plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "list"})
	if plan["template"] != "list@1" {
		t.Fatalf("the provenance is %v", plan["template"])
	}
	document := plan["document"].(map[string]any)
	if _, held := document["structure"].(map[string]any)["completion"]; !held {
		t.Fatalf("the template does not set the preset's structure: %v", document)
	}
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": document, "plan_hash": plan["plan_hash"], "template": "list@1",
	})
	if f.world.structure["completion"] == nil {
		t.Errorf("the preset's completion was not set: %v", f.world.structure)
	}
	if len(f.store.uses) != 1 || f.store.uses[0].TemplateKey != "list" {
		t.Errorf("the template taken was not recorded: %+v", f.store.uses)
	}
}

func TestAWorkspaceTemplateMayNotTakeAPresetsKey(t *testing.T) {
	for _, key := range []string{"tasks", "installation_x", "preset_x", "own_x"} {
		f := newFixture()
		_, err := PublishConfigTemplate{f.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{"key": key, "name": "Ours"})
		if !hasField(err, "config.template_key_shipped") {
			t.Errorf("%s was taken: %v", key, err)
		}
	}
}

func hasField(err error, code string) bool {
	var e *shared.Error
	if !errors.As(err, &e) {
		return false
	}
	for _, field := range e.Fields {
		if field.Code == code {
			return true
		}
	}
	return false
}

// A preset's template carries a block per setting alone: the ladder answered beside the levels and
// the board's read-only mark are no settings, and a block of either would be refused
// config.key_unknown when the template is taken.
func TestAPresetsTemplateCarriesTheSettingsAlone(t *testing.T) {
	template, ok := presetTemplate(map[string]any{
		"origin": "HUBTASK", "key": "LIST",
		"settings": map[string]any{
			"completion": "MANUAL", "levels": []any{map[string]any{"type": "TASK"}},
			"ladder": []any{map[string]any{"key": "task", "shape": "TASK", "board": true}}, "board_placing": false,
		},
	})
	if !ok {
		t.Fatal("no template")
	}
	structure := template.Document[sectionStructure]
	if len(structure) != 2 || structure["ladder"] != nil || structure["board_placing"] != nil {
		t.Errorf("the template's structure is %v", structure)
	}
}

// Data §7: a reworked shipped template names the migration it needs, and its previous version is
// shipped beside it under shipped/previous/, so both are read; a file without the member needs none.
func TestAShippedTemplateIsReadWithTheFloorItNeedsAndItsPreviousVersion(t *testing.T) {
	files := fstest.MapFS{
		"shipped/scrum.json":          {Data: []byte(`{"key": "scrum", "version": 4, "requires_floor": 451, "document": {}}`)},
		"shipped/kanban.json":         {Data: []byte(`{"key": "kanban", "version": 2, "document": {}}`)},
		"shipped/previous/scrum.json": {Data: []byte(`{"key": "scrum", "version": 3, "document": {}}`)},
	}
	templates, err := loadShipped(files)
	if err != nil {
		t.Fatal(err)
	}
	floors := map[string]int{}
	for _, template := range templates {
		floors[template.Provenance()] = template.RequiresFloor
	}
	want := map[string]int{"scrum@4": 451, "scrum@3": 0, "kanban@2": 0}
	if len(floors) != len(want) {
		t.Fatalf("read %v, want %v", floors, want)
	}
	for provenance, floor := range want {
		if got, ok := floors[provenance]; !ok || got != floor {
			t.Errorf("%s needs the floor %d (read %t), want %d", provenance, got, ok, floor)
		}
	}
	if _, err := loadShipped(fstest.MapFS{"shipped/kanban.json": files["shipped/kanban.json"]}); err != nil {
		t.Errorf("without previous versions: %v", err)
	}
}
