// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domainwork "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// levelsAnswer is the level use cases as the fake catalogue answers them: ListLevels the rows of
// the place asked (the workspace's alone without hub_id), the writes recorded and kept.
func levelsAnswer(w *world, name string, in usecase.Input) (usecase.Output, error) {
	if w.levels == nil {
		return nil, shared.ErrValidation.WithDetail("module.off")
	}
	if w.inputs == nil {
		w.inputs = map[string][]usecase.Input{}
	}
	if name != "ListLevels" {
		w.inputs[name] = append(w.inputs[name], in)
	}
	key := in.String("key")
	switch name {
	case "ListLevels":
		// As ListLevels answers: rank among the levels shown and in use (an archived one among
		// those shown), position among every level in use, hubs' own included.
		hub := in.String("hub_id")
		rows := []any{}
		rank, archivedRank, position := 0, 0, 0
		for _, row := range w.levels {
			archived, _ := row["archived"].(bool)
			own := text(row["hub_id"])
			shown := own == "" || own == hub
			if shown && (!archived || in.Bool("include_archived")) {
				listed := maps.Clone(row)
				if archived {
					listed["rank"] = archivedRank
				} else {
					listed["rank"], listed["position"] = rank, position
				}
				rows = append(rows, listed)
			}
			if shown {
				archivedRank++
				if !archived {
					rank++
				}
			}
			if !archived {
				position++
			}
		}
		return usecase.Output{"data": rows, "page": map[string]any{"has_more": false}}, nil
	case "CreateLevel":
		// Inserted at its position among the levels, as CreateLevel places it.
		row := map[string]any{"system": false}
		maps.Copy(row, in)
		for _, held := range w.levels {
			if held["key"] == key {
				return nil, shared.ErrConflict.WithDetail("levels.key_taken")
			}
		}
		at, inUse := len(w.levels), 0
		for i, held := range w.levels {
			if archived, _ := held["archived"].(bool); archived {
				continue
			}
			if inUse == in.Int("position") {
				at = i
				break
			}
			inUse++
		}
		w.levels = slices.Insert(w.levels, at, row)
	case "ChangeLevel":
		for i, row := range w.levels {
			if row["key"] != key {
				continue
			}
			maps.Copy(row, in)
			if _, moved := in["position"]; moved {
				w.levels = slices.Delete(w.levels, i, i+1)
				w.levels = slices.Insert(w.levels, min(max(in.Int("position"), 0), len(w.levels)), row)
			}
			break
		}
	case "DeleteLevel":
		w.levels = slices.DeleteFunc(w.levels, func(row map[string]any) bool { return row["key"] == key })
	}
	return usecase.Output{}, nil
}

// ladderOverWorld validates a structure preview's ladder over the world's levels in use and the
// levels the preview plans, placed as the server's preview places them.
func ladderOverWorld(w *world, in usecase.Input) error {
	settings, _ := in["settings"].(map[string]any)
	ladder, held := settings[structureLadder]
	if !held {
		return nil
	}
	var rows []domainwork.LevelDefinition
	for i, row := range w.levels {
		if archived, _ := row["archived"].(bool); archived {
			continue
		}
		definition := domainwork.LevelDefinition{Key: text(row["key"]), Shape: domainwork.ItemType(text(row["shape"])),
			Rank: fmt.Sprintf("R%03d", i)}
		definition.Standalone, _ = row["standalone"].(bool)
		definition.System, _ = row["system"].(bool)
		rows = append(rows, definition)
	}
	rank := domainwork.NewRankOrder(rows)
	planned, _ := in["planned_levels"].([]any)
	for _, raw := range planned {
		level, _ := raw.(map[string]any)
		definition := domainwork.LevelDefinition{Key: text(level["key"]), Shape: domainwork.ItemType(text(level["shape"]))}
		var err error
		if rank, err = rank.Planned(definition, number(level["position"]), 0, service.OrderKeyBetween); err != nil {
			return err
		}
	}
	_, err := ladderOver(rank, domain.Block{settingValueField: ladder})
	return err
}

func systemLevelRows() []map[string]any {
	return []map[string]any{
		{"key": "task", "system": true, "shape": "TASK", "name": nil, "icon": "task", "children": []any{"work_package", "activity"},
			"standalone": true, "nests": 0, "board": true, "hub_id": nil, "translations": map[string]any{}},
		{"key": "work_package", "system": true, "shape": "WORK_PACKAGE", "name": nil, "icon": "package", "children": []any{"activity"},
			"standalone": false, "nests": 0, "board": false, "hub_id": nil, "translations": map[string]any{}},
		{"key": "activity", "system": true, "shape": "ACTIVITY", "name": nil, "icon": "check", "children": []any{},
			"standalone": false, "nests": 0, "board": false, "hub_id": nil, "translations": map[string]any{}},
	}
}

// UC-WRK-47 check 10 at the configuration document: the workspace's levels are a section of the
// document, the system levels changed and never removed, an own level added, changed and removed
// through the level use cases, its shape fixed (configuration document, contract §13).
func TestTheWorkspacesLevelsTravelInItsDocument(t *testing.T) {
	f := newFixture()
	f.world.levels = append([]map[string]any{{"key": "epic", "system": false, "shape": "TASK", "name": "Epic",
		"plural_name": "Epics", "icon": "flag", "children": []any{"task"}, "standalone": true, "nests": 0,
		"board": false, "hub_id": nil, "translations": map[string]any{}}}, systemLevelRows()...)
	f.world.levels = append(f.world.levels, map[string]any{"key": "squad_item", "shape": "TASK", "hub_id": "0190a8f0-0000-7000-8000-0000000000e1"})
	document := invoke(t, ExportConfig{f.desk}.Descriptor(), person, nil)["document"].(map[string]any)
	levels := document["levels"].(map[string]any)
	if len(levels) != 4 {
		t.Fatalf("the levels section holds %d blocks, want the workspace's four: %v", len(levels), levels)
	}
	epic := levels["epic"].(map[string]any)
	if epic["name"] != "Epic" || epic["position"] != float64(0) || epic["shape"] != "TASK" {
		t.Errorf("the epic's block is %v", epic)
	}
	if _, held := levels["task"].(map[string]any)["name"]; held {
		t.Error("a system level nobody named carries a name")
	}

	desired := map[string]any{"levels": map[string]any{
		"epic": nil,
		"task": map[string]any{"shape": "TASK", "name": "Story", "icon": "task", "position": 1,
			"children": []any{"work_package", "activity"}, "standalone": true, "nests": 0, "board": true, "translations": map[string]any{}},
		"feature": map[string]any{"shape": "TASK", "name": "Feature", "icon": "flag", "position": 0,
			"children": []any{"task"}, "standalone": true},
	}}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired})
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "plan_hash": plan["plan_hash"], "acknowledge": true})
	created := f.world.inputs["CreateLevel"]
	if len(created) != 1 || created[0]["key"] != "feature" || created[0]["shape"] != "TASK" || created[0]["hub_id"] != nil {
		t.Errorf("CreateLevel ran with %v", created)
	}
	changed := f.world.inputs["ChangeLevel"]
	if len(changed) != 1 || changed[0]["key"] != "task" || changed[0]["name"] != "Story" {
		t.Errorf("ChangeLevel ran with %v", changed)
	}
	if removed := f.world.inputs["DeleteLevel"]; len(removed) != 1 || removed[0]["key"] != "epic" {
		t.Errorf("DeleteLevel ran with %v", removed)
	}

	for name, block := range map[string]map[string]any{
		"/levels/task/shape config.attribute_fixed": {"shape": "ACTIVITY"},
		"/levels/task config.not_removable":         nil,
	} {
		desired := map[string]any{"levels": map[string]any{"task": block}}
		if block != nil {
			current := maps.Clone(document["levels"].(map[string]any)["task"].(map[string]any))
			maps.Copy(current, block)
			desired["levels"] = map[string]any{"task": current}
		}
		out := invoke(t, ValidateConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired})
		if out["valid"] != false || !refusedAt(out, name) {
			t.Errorf("%s: %v", name, out)
		}
	}
}

// A hub's own levels are its document's section, and only a create names the hub: a level's key
// is the workspace's.
func TestAHubsOwnLevelsTravelInTheHubsDocument(t *testing.T) {
	f := newFixture()
	f.world.hub = supportHub
	f.world.hubStructure = map[string]any{}
	f.world.levels = append(systemLevelRows(), map[string]any{"key": "squad_item", "system": false, "shape": "TASK",
		"name": "Squad item", "icon": "task", "children": []any{}, "standalone": true, "nests": 0, "board": false,
		"hub_id": supportHub, "translations": map[string]any{}})
	document := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": supportHub})["document"].(map[string]any)
	levels := document["levels"].(map[string]any)
	if len(levels) != 1 || levels["squad_item"] == nil {
		t.Fatalf("the hub's levels section is %v, want its own level alone", levels)
	}
	desired := map[string]any{"levels": map[string]any{
		"squad_item": levels["squad_item"],
		"crew_item":  map[string]any{"shape": "TASK", "name": "Crew item", "icon": "task", "standalone": true},
	}}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "hub_id": supportHub})
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "plan_hash": plan["plan_hash"], "hub_id": supportHub})
	if created := f.world.inputs["CreateLevel"]; len(created) != 1 || created[0]["hub_id"] != supportHub {
		t.Errorf("CreateLevel ran with %v", created)
	}
}

// A ladder that says more than the old members stands in the structure as one ladder block in
// place of levels, fields and entry_types, and is written and reset whole; one the old members say
// whole keeps its old blocks (contract §4, C-3).
func TestALadderWithOwnLevelsIsOneBlockOfTheStructure(t *testing.T) {
	oldLevels := []any{map[string]any{"type": "TASK", "name": nil, "done_name": nil}}
	systemRung := map[string]any{"key": "task", "shape": "TASK", "name": nil, "done_name": nil, "children": []any{},
		"standalone": true, "nests": 0, "board": true}
	f := newFixture()
	f.world.structure = map[string]any{"levels": oldLevels, "ladder": []any{systemRung}, "fields": map[string]any{}}
	structure := invoke(t, ExportConfig{f.desk}.Descriptor(), person, nil)["document"].(map[string]any)["structure"].(map[string]any)
	if _, held := structure["ladder"]; held || structure["levels"] == nil || structure["fields"] == nil {
		t.Errorf("a ladder the old members say whole changed the document: %v", structure)
	}

	epicRung := map[string]any{"key": "epic", "shape": "TASK", "name": nil, "done_name": nil, "children": []any{"task"},
		"standalone": true, "nests": 0, "board": false}
	f.world.structure = map[string]any{"levels": oldLevels, "ladder": []any{epicRung, systemRung}, "fields": map[string]any{}}
	structure = invoke(t, ExportConfig{f.desk}.Descriptor(), person, nil)["document"].(map[string]any)["structure"].(map[string]any)
	ladder, _ := structure["ladder"].(map[string]any)["value"].([]any)
	if len(ladder) != 2 || structure["levels"] != nil || structure["fields"] != nil {
		t.Fatalf("the ladder's structure is %v", structure)
	}

	desired := map[string]any{"structure": map[string]any{"ladder": map[string]any{"value": []any{systemRung}}}}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired})
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "plan_hash": plan["plan_hash"]})
	calls := f.world.inputs["SetWorkspaceStructure"]
	if len(calls) != 1 || calls[0]["settings"].(map[string]any)["ladder"] == nil {
		t.Fatalf("SetWorkspaceStructure ran with %v", calls)
	}

	f.world.structure = map[string]any{"levels": oldLevels, "ladder": []any{epicRung, systemRung}}
	f.world.inputs = nil
	desired = map[string]any{"structure": map[string]any{"ladder": nil}}
	plan = invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired})
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "plan_hash": plan["plan_hash"]})
	calls = f.world.inputs["SetWorkspaceStructure"]
	if len(calls) != 1 || len(calls[0]["reset"].([]any)) != 3 {
		t.Errorf("removing the ladder ran %v, want a reset of levels, fields and entry_types", calls)
	}
}

// refusedAt reports whether a validation refused "<path> <code>".
func refusedAt(out usecase.Output, want string) bool {
	refusals, _ := out["refusals"].([]usecase.Output)
	for _, refusal := range refusals {
		if text(refusal["path"])+" "+text(refusal["code"]) == want {
			return true
		}
	}
	return false
}

// An entry type names the level it sits on by level_key, set when it is made.
func TestAnEntryTypesLevelKeyTravelsAndStaysFixed(t *testing.T) {
	f := newFixture()
	f.world.types["story"] = map[string]any{"key": "story", "system": false, "level": "TASK", "name": "Story", "level_key": "epic"}
	types := invoke(t, ExportConfig{f.desk}.Descriptor(), person, nil)["document"].(map[string]any)["types"].(map[string]any)
	if types["story"].(map[string]any)["level_key"] != "epic" {
		t.Fatalf("the type's block is %v", types["story"])
	}
	out := invoke(t, ValidateConfig{f.desk}.Descriptor(), person, usecase.Input{"document": map[string]any{
		"types": map[string]any{"story": map[string]any{"level": "TASK", "name": "Story", "level_key": "feature"}},
	}})
	if out["valid"] != false || !refusedAt(out, "/types/story/level_key config.attribute_fixed") {
		t.Errorf("a changed level_key: %v", out)
	}
}

// A template's hub part carries the hub's own level and a ladder naming it, and a hub taking the
// template creates the level at the hub and writes the ladder through the hub's structure.
func TestATemplatesHubPartCarriesALadderWithAnOwnLevel(t *testing.T) {
	f := hubFixture()
	f.world.levels = systemLevelRows()
	rungs := []any{
		map[string]any{"key": "squad_item", "shape": "TASK", "children": []any{"task"}, "standalone": true},
		map[string]any{"key": "task", "shape": "TASK", "children": []any{}, "board": true},
	}
	invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "squads", "name": "Squads", "document": map[string]any{},
		"hub_document": map[string]any{
			"levels":    map[string]any{"squad_item": map[string]any{"shape": "TASK", "name": "Squad item", "icon": "flag", "standalone": true}},
			"structure": map[string]any{"ladder": map[string]any{"value": rungs}},
		},
	})
	take := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "squads"})
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": take["document"], "plan_hash": take["plan_hash"], "template": take["template"],
	})
	f.world.preview = usecase.Output{"entries": 0, "moves": []usecase.Output{}, "removed": []usecase.Output{}}
	hubPlan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "squads", "hub_id": supportHub})
	applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": hubPlan["document"], "plan_hash": hubPlan["plan_hash"], "template": hubPlan["template"],
		"mode": hubPlan["mode"], "hub_id": supportHub, "acknowledge": true,
	})
	if applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	if created := f.world.inputs["CreateLevel"]; len(created) != 1 || created[0]["hub_id"] != supportHub || created[0]["key"] != "squad_item" {
		t.Errorf("CreateLevel ran with %v", created)
	}
	var ladder []any
	for _, in := range f.world.inputs["SetContainerStructure"] {
		if settings, _ := in["settings"].(map[string]any); settings["ladder"] != nil && in["container_id"] == supportHub {
			ladder, _ = settings["ladder"].([]any)
		}
	}
	if len(ladder) != 2 {
		t.Errorf("the hub's ladder was not written: %v", f.world.inputs["SetContainerStructure"])
	}
}

// A document that creates a level and names it in the ladder asks
// the structure preview with that ladder and the level as planned, so the plan answers a hash
// and the document applies in one step. The new levels are run in the order of their position.
func TestALadderNamingALevelTheSameDocumentCreatesIsPlannedInOneStep(t *testing.T) {
	f := newFixture()
	f.world.levels = systemLevelRows()
	f.world.structure = map[string]any{"levels": []any{map[string]any{"type": "TASK", "name": nil, "done_name": nil}}}
	epicRung := map[string]any{"key": "epic", "shape": "TASK", "name": nil, "done_name": nil, "children": []any{"story"},
		"standalone": true, "nests": 0, "board": false}
	storyRung := map[string]any{"key": "story", "shape": "TASK", "name": nil, "done_name": nil, "children": []any{"task"},
		"standalone": true, "nests": 0, "board": false}
	taskRung := map[string]any{"key": "task", "shape": "TASK", "name": nil, "done_name": nil, "children": []any{},
		"standalone": false, "nests": 0, "board": true}
	desired := map[string]any{
		"levels": map[string]any{
			"story": map[string]any{"shape": "TASK", "name": "Story", "icon": "flag", "position": 1,
				"children": []any{"task"}, "standalone": true},
			"epic": map[string]any{"shape": "TASK", "name": "Epic", "icon": "flag", "position": 0,
				"children": []any{"story"}, "standalone": true},
		},
		"structure": map[string]any{"ladder": map[string]any{"value": []any{epicRung, storyRung, taskRung}}},
	}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "mode": "MERGE"})
	asked := f.world.inputs["PreviewWorkspaceStructure"]
	if len(asked) != 1 {
		t.Fatalf("the preview was asked %v", asked)
	}
	planned, _ := asked[0]["planned_levels"].([]any)
	if len(planned) != 2 || planned[0].(map[string]any)["key"] != "epic" || planned[1].(map[string]any)["key"] != "story" {
		t.Errorf("the preview was asked with the planned levels %v, want epic then story", planned)
	}
	if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) != 0 || plan["plan_hash"] == nil {
		t.Errorf("the plan answers %v (hash %v), want no refusal and a hash", refusals, plan["plan_hash"])
	}
	var created []string
	for _, op := range plan["operations"].([]usecase.Output) {
		if op["use_case"] == "CreateLevel" {
			created = append(created, text(op["path"]))
		}
	}
	if strings.Join(created, " ") != "levels.epic levels.story" {
		t.Errorf("the levels are created as %v, want epic before story", created)
	}
}

// UC-WRK-49 check 8: a workspace that takes the portfolio and Scrum in either order, or one alone,
// applies each template's workspace part in one step, and an epic can be part of an initiative: a
// level the workspace already has is reused where it stands, a new one placed by the template's
// ladder.
func TestATemplatesLevelsArePlacedByItsLadder(t *testing.T) {
	templates, err := newestBundled()
	if err != nil {
		t.Fatal(err)
	}
	for _, order := range [][]string{
		{"portfolio", "scrum_team"}, {"scrum_team", "portfolio"}, {"portfolio"}, {"scrum_team"},
		{"scaled_agile"}, {"portfolio", "scaled_agile"}, {"scaled_agile", "portfolio"}, {"scrum_team", "scaled_agile"},
		{"portfolio", "scrum_team", "scaled_agile"},
		{"classic_project"}, {"scrum_team", "classic_project"}, {"classic_project", "scrum_team"}, {"portfolio", "scrum_team", "classic_project"},
	} {
		t.Run(strings.Join(order, "+"), func(t *testing.T) {
			f := newFixture()
			f.world.levels = systemLevelRows()
			// Each template's levels and its ladder, as a newer version than the bundled one; the fake
			// catalogue holds no types or products, whose blocks the shipped tests hold.
			for _, template := range templates {
				template.Version += 100
				template.Document = domain.Document{sectionLevels: template.Document[sectionLevels]}
				f.store.templates = append(f.store.templates, template)
			}
			f.desk.Floor = &floorAt{reached: true}
			for _, key := range order {
				plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": key})
				if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) > 0 || plan["plan_hash"] == nil {
					t.Fatalf("%s's workspace part is refused: %v", key, refusals)
				}
				applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
					"document": plan["document"], "plan_hash": plan["plan_hash"], "template": plan["template"],
				})
				if applied["state"] != "APPLIED" {
					t.Fatalf("%s is not applied: %v", key, applied)
				}
			}
			var keys []string
			for _, row := range f.world.levels {
				keys = append(keys, text(row["key"]))
			}
			for _, made := range f.world.inputs["CreateLevel"] {
				if slices.Contains([]string{"epics", "capabilities", "features"}, text(made["key"])) && countOf(f.world.inputs["CreateLevel"], text(made["key"])) > 1 {
					t.Errorf("the level %v is created twice", made["key"])
				}
			}
			want := []string{}
			for _, key := range []string{"initiatives", "epics", "capabilities", "features", "task", "log_entry", "work_package", "activity"} {
				if slices.Contains(keys, key) {
					want = append(want, key)
				}
			}
			if !slices.Equal(keys, want) {
				t.Errorf("the levels rank %v, want %v", keys, want)
			}
			// The creates replayed on the domain's rank order, as CreateLevel inserts them: the same
			// ranks, an epic in a team's list part of an initiative in the portfolio's, and each
			// template's hub ladder valid over the levels the workspace now has.
			rank := domainwork.NewRankOrder(nil)
			for _, made := range f.world.inputs["CreateLevel"] {
				level := domainwork.LevelDefinition{Key: made.String("key"), Shape: domainwork.ItemType(made.String("shape")), Standalone: made.Bool("standalone")}
				if rank, err = rank.Planned(level, made.Int("position"), 0, service.OrderKeyBetween); err != nil {
					t.Fatalf("the level %s is refused by the rank: %v", level.Key, err)
				}
			}
			var ranked []string
			for _, level := range rank.InUse() {
				ranked = append(ranked, level.Key)
			}
			if !slices.Equal(ranked, want) {
				t.Errorf("the domain ranks the levels %v, want %v", ranked, want)
			}
			if slices.Contains(want, "initiatives") && slices.Contains(want, "epics") {
				initiative := domainwork.WorkItem{ID: shared.MustParseID("0190a8f0-0000-7000-8000-0000000000a1"),
					CollectionID: shared.MustParseID("0190a8f0-0000-7000-8000-0000000000c1"), Type: domainwork.ItemTask, Level: "initiatives"}
				epic := domainwork.WorkItem{ID: shared.MustParseID("0190a8f0-0000-7000-8000-0000000000a2"),
					CollectionID: shared.MustParseID("0190a8f0-0000-7000-8000-0000000000c2"), Type: domainwork.ItemTask, Level: "epics"}
				if err := domainwork.PartOfAllowed(epic, initiative, rank, nil, true); err != nil {
					t.Errorf("an epic cannot be part of an initiative: %v", err)
				}
			}
			for _, template := range templates {
				if block := template.Hub[sectionStructure][structureLadder]; slices.Contains(order, template.Key) && block != nil {
					if _, err := ladderOver(rank, block); err != nil {
						t.Errorf("%s's ladder is refused over %v: %v", template.Key, ranked, err)
					}
				}
			}
		})
	}
}

// takeLevelsOf plans and applies the workspace part of each template's levels in the world, as
// TestATemplatesLevelsArePlacedByItsLadder does.
func takeLevelsOf(t *testing.T, f fixture, keys ...string) {
	t.Helper()
	templates, err := newestBundled()
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range templates {
		template.Version += 100
		template.Document = domain.Document{sectionLevels: template.Document[sectionLevels]}
		f.store.templates = append(f.store.templates, template)
	}
	f.desk.Floor = &floorAt{reached: true}
	for _, key := range keys {
		plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": key})
		if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) > 0 || plan["plan_hash"] == nil {
			t.Fatalf("%s's workspace part is refused: %v", key, refusals)
		}
		applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
			"document": plan["document"], "plan_hash": plan["plan_hash"], "template": plan["template"],
		})
		if applied["state"] != "APPLIED" {
			t.Fatalf("%s is not applied: %v", key, applied)
		}
	}
}

func levelKeys(f fixture) []string {
	var keys []string
	for _, row := range f.world.levels {
		keys = append(keys, text(row["key"]))
	}
	return keys
}

// A hub's own level ranked above the workspace's: the new epic still goes directly
// below the kept initiative, because its position counts the hub's level as CreateLevel does.
func TestATemplatesLevelIsPlacedPastAHubsOwnLevel(t *testing.T) {
	f := newFixture()
	f.world.levels = append([]map[string]any{
		{"key": "theme", "system": false, "shape": "TASK", "name": "Theme", "icon": "layers", "children": []any{},
			"standalone": true, "nests": 0, "board": false, "hub_id": "0190a8f0-0000-7000-8000-0000000000e1", "translations": map[string]any{}},
		{"key": "initiatives", "system": false, "shape": "TASK", "name": "Initiative", "icon": "rocket", "children": []any{},
			"standalone": true, "nests": 0, "board": false, "hub_id": nil, "translations": map[string]any{}},
	}, systemLevelRows()...)
	takeLevelsOf(t, f, "scrum_team")
	if got := strings.Join(levelKeys(f), " "); got != "theme initiatives epics task work_package activity" {
		t.Errorf("the levels rank %s, want the epic below the initiative", got)
	}
}

// A level of the template's key the workspace holds is reused as it stands: its own
// names, icon and placement kept, an archived one brought back; one a hub's own level holds is
// refused by a code naming the hub (levels.key_taken_in_hub, held in the level and domain tests).
func TestATemplatesLevelReusesTheWorkspacesOwn(t *testing.T) {
	for _, archived := range []bool{false, true} {
		f := newFixture()
		f.world.levels = append([]map[string]any{
			{"key": "epics", "system": false, "shape": "TASK", "name": "Theme", "plural_name": "Themes", "icon": "layers",
				"children": []any{}, "standalone": false, "nests": 0, "board": false, "hub_id": nil,
				"translations": map[string]any{}, "archived": archived},
		}, systemLevelRows()...)
		takeLevelsOf(t, f, "scrum_team")
		if made := f.world.inputs["CreateLevel"]; len(made) != 0 {
			t.Errorf("archived %v: the epic is created again: %v", archived, made)
		}
		changes := f.world.inputs["ChangeLevel"]
		epic := f.world.levels[0]
		if epic["name"] != "Theme" || epic["icon"] != "layers" || epic["standalone"] != false {
			t.Errorf("archived %v: the workspace's epic is overwritten: %v", archived, epic)
		}
		switch {
		case archived && (len(changes) != 1 || changes[0]["archived"] != false || len(changes[0]) != 2):
			t.Errorf("the archived epic is brought back by %v, want archived false alone", changes)
		case !archived && len(changes) != 0:
			t.Errorf("the epic in use is changed: %v", changes)
		}
	}
}

func countOf(inputs []usecase.Input, key string) int {
	n := 0
	for _, in := range inputs {
		if in.String("key") == key {
			n++
		}
	}
	return n
}
