// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"context"
	"errors"
	"slices"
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

// Choice 275, contract §10: a later use that switches a product OFF or leaves it to the level above
// ends the bundle of the template that switched it on; a use switching it on again names itself.
func TestABundleEndsWhereALaterUseSwitchesTheProductOff(t *testing.T) {
	hub := shared.ID("0190a8f0-0000-7000-8000-0000000000b1")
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
			Document: switches(map[string]string{"planning": "ON", "whiteboard": "ON", "time": "ON"})},
		{HubID: hub, TemplateKey: "quiet", Version: 1, At: at.Add(time.Hour),
			Document: switches(map[string]string{"planning": "OFF", "whiteboard": "INHERIT"})},
		{HubID: hub, TemplateKey: "scrum", Version: 3, At: at.Add(2 * time.Hour),
			Document: switches(map[string]string{"whiteboard": "ON"})},
	}}
	bundles, err := TakenTemplates{Store: s}.Bundles(t.Context(), hub)
	if err != nil {
		t.Fatal(err)
	}
	want := map[module.Key]string{module.Whiteboard: "scrum@3", module.Time: "kanban@2"}
	if len(bundles) != len(want) || bundles[module.Whiteboard] != want[module.Whiteboard] || bundles[module.Time] != want[module.Time] {
		t.Fatalf("bundles %v, want %v: Planning switched off by a later use names nothing", bundles, want)
	}
}

// Contract §10, concept §7.8: a later use taken with add_only whose block switches a product OFF
// keeps the place's switch ON, so the bundle of the template that switched it on still stands. The
// fixture's world answers Workflows alone, so Workflows stands for the product.
func TestABundleStandsWhereALaterUseAddedOnlyKeptTheSwitch(t *testing.T) {
	f := newFixture()
	f.world.workflowsOff = true
	take := func(key string, block map[string]any, addOnly bool) {
		t.Helper()
		invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
			"key": key, "name": key, "document": map[string]any{
				"modules": map[string]any{"workflows": block},
				"types":   map[string]any{key: map[string]any{"name": key, "level": "TASK"}},
			},
		})
		out := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": key, "add_only": addOnly})
		invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
			"document": out["document"], "mode": "MERGE", "plan_hash": out["plan_hash"], "acknowledge": true,
			"template": key + "@1",
		})
	}
	take("a", map[string]any{"switch": "ON"}, false)
	take("b", map[string]any{"switch": "OFF"}, true)
	if f.world.workflowsOff {
		t.Fatal("added only, b switched Workflows off")
	}
	bundles, err := TakenTemplates{Store: f.store}.Bundles(t.Context(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(bundles) != 1 || bundles[module.Workflows] != "a@1" {
		t.Fatalf("bundles %v, want Workflows by a@1: b's OFF was kept, not written", bundles)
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

// Concept §7.8, choice 276: with add_only a module's block whose switch stays ON keeps every option
// the place stores and adds only the options it lacks; an option the template sets differently is
// KEPT, as a switch is.
func TestABundleAddedOnlyKeepsThePlacesOwnOptions(t *testing.T) {
	f := newFixture()
	f.world.moduleOptions = []any{
		map[string]any{"module": "WORKFLOWS", "option": "approvals", "kind": "CHOICE", "value": "ON", "source": "WORKSPACE"},
		map[string]any{"module": "WORKFLOWS", "option": "own_levels", "kind": "CHOICE", "value": "ON", "source": "WORKSPACE"},
	}
	invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "options", "name": "Options", "document": map[string]any{
			"modules": map[string]any{"workflows": map[string]any{
				"switch": "ON", "options": map[string]any{"approvals": "OFF", "types_forms": "AVAILABLE"},
			}},
		},
	})
	out := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "options", "add_only": true})
	block, _ := out["document"].(map[string]any)["modules"].(map[string]any)["workflows"].(map[string]any)
	options, _ := block["options"].(map[string]any)
	if block["switch"] != "ON" || len(options) != 3 || options["approvals"] != "ON" || options["own_levels"] != "ON" ||
		options["types_forms"] != "AVAILABLE" {
		t.Fatalf("added only, the Workflows block is %v, want the place's two options and types_forms added", block)
	}
	kept := 0
	for _, row := range out["upgrade"].([]usecase.Output) {
		if row["state"] == "KEPT" && row["path"] == "modules.workflows" && row["removed"] == false {
			kept++
		}
	}
	if kept != 1 {
		t.Errorf("the template's other approvals is not answered KEPT once: %v", out["upgrade"])
	}
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": out["document"], "mode": "MERGE", "plan_hash": out["plan_hash"], "acknowledge": true,
	})
	written := map[string]string{}
	for _, in := range f.world.inputs["SetModuleOption"] {
		written[in.String("option")] = in.String("value")
	}
	if len(written) != 1 || written["types_forms"] != "AVAILABLE" {
		t.Errorf("added only, the options were written %v, want types_forms AVAILABLE alone", written)
	}

	// A template saved from the configuration in force carries the options the place decides; a
	// place that since decides one otherwise keeps its own, and one it does not name is not written.
	f.world.types = map[string]map[string]any{}
	saved := invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "in_force", "name": "In force"})
	if saved["key"] != "in_force" {
		t.Fatalf("saving the configuration in force answers %v", saved)
	}
	f.world.moduleOptions = []any{
		map[string]any{"module": "WORKFLOWS", "option": "approvals", "kind": "CHOICE", "value": "OFF", "source": "WORKSPACE"},
		map[string]any{"module": "WORKFLOWS", "option": "types_forms", "kind": "CHOICE", "value": "ON", "source": "WORKSPACE"},
	}
	out = invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "in_force", "add_only": true})
	block, _ = out["document"].(map[string]any)["modules"].(map[string]any)["workflows"].(map[string]any)
	options, _ = block["options"].(map[string]any)
	if len(options) != 3 || options["approvals"] != "OFF" || options["types_forms"] != "ON" || options["own_levels"] != "ON" {
		t.Errorf("added only, the saved template's Workflows block is %v, want the place's options and own_levels added", block)
	}
}

// floorAt answers the release gate as open or not, recording the migration asked.
type floorAt struct {
	reached bool
	asked   []int64
}

func (f *floorAt) Reached(_ context.Context, migration int64) (bool, error) {
	f.asked = append(f.asked, migration)
	return f.reached, nil
}

// Contract §10, data §7: a template version that needs a newer release waits for the release
// gate. Before it opens the gallery answers the newest version the floor reaches with
// update_waiting, a plan without a version takes that one, and planning or applying the waiting
// version by its key and version is refused levels.release_incomplete; without the port nothing
// waiting is offered. Once it opens, the new version is answered with the floor it needs.
func TestATemplateVersionWaitsForTheReleaseGate(t *testing.T) {
	f := newFixture()
	types := func(name string) domain.Document {
		return domain.Document{"types": domain.Section{"story": domain.Block{"name": name, "level": "TASK"}}}
	}
	f.store.templates = append(f.store.templates,
		domain.Template{Key: "tracker", Version: 1, Name: "Tracker", Origin: domain.OriginWorkspace, Document: types("Story")},
		domain.Template{Key: "tracker", Version: 2, Name: "Tracker", Origin: domain.OriginWorkspace, Document: types("User story"), RequiresFloor: 451},
	)
	row := func() usecase.Output {
		t.Helper()
		for _, row := range invoke(t, ListConfigTemplates{f.desk}.Descriptor(), person, nil)["data"].([]usecase.Output) {
			if row["key"] == "tracker" {
				return row
			}
		}
		t.Fatal("the tracker is not listed")
		return nil
	}
	floor := &floorAt{}
	f.desk.Floor = floor
	if got := row(); got["version"] != 1 || got["update_waiting"] != true || got["requires_floor"] != nil {
		t.Fatalf("before the gate the gallery answers %v, want version 1 waiting", got)
	}
	if len(floor.asked) == 0 || floor.asked[0] != 451 {
		t.Errorf("the floor was asked %v, want 451", floor.asked)
	}
	if planned := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "tracker"}); planned["template"] != "tracker@1" {
		t.Errorf("a plan without a version took %v, want tracker@1", planned["template"])
	}
	_, err := PlanConfigTemplate{f.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{"key": "tracker", "version": 2})
	if !errors.Is(err, shared.ErrConflict) || !isDetail(err, "levels.release_incomplete") {
		t.Errorf("planning the waiting version: %v, want levels.release_incomplete", err)
	}
	if _, err := f.desk.provenance(t.Context(), person, "tracker@2", "", ""); !isDetail(err, "levels.release_incomplete") {
		t.Errorf("applying the waiting version: %v, want levels.release_incomplete", err)
	}

	f.desk.Floor = nil
	if got := row(); got["version"] != 1 || got["update_waiting"] != true {
		t.Errorf("without the port the gallery answers %v, want version 1 waiting", got)
	}

	floor.reached = true
	f.desk.Floor = floor
	if got := row(); got["version"] != 2 || got["update_waiting"] != false || got["requires_floor"] != 451 {
		t.Errorf("after the gate the gallery answers %v, want version 2 with its floor", got)
	}
	if planned := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "tracker", "version": 2}); planned["template"] != "tracker@2" {
		t.Errorf("planning the new version took %v", planned["template"])
	}
}

// Contract §10, application §2.4 and §2.9: a bundle's ladder block carries removed_levels as the
// structure write takes it. The plan answers relevel from the structure preview of that write, a
// level the template names nothing for is hidden and never moved, the apply writes what the plan
// previewed, and a Move to the preview refuses - a rank broken either way, links.part_of_level -
// refuses the plan.
func TestABundlesLadderRelevelsOnlyWhatItNames(t *testing.T) {
	rungs := []any{
		map[string]any{"key": "story", "shape": "TASK", "children": []any{}, "standalone": true, "board": true},
	}
	publish := func(f fixture, removed map[string]any) {
		t.Helper()
		ladder := map[string]any{"value": rungs}
		if removed != nil {
			ladder["removed_levels"] = removed
		}
		invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
			"key": "stories", "name": "Stories", "document": map[string]any{},
			"hub_document": map[string]any{"structure": map[string]any{"ladder": ladder}},
		})
	}
	ladderWrites := func(f fixture) []usecase.Input {
		var out []usecase.Input
		for _, in := range f.world.inputs["SetContainerStructure"] {
			if settings, _ := in["settings"].(map[string]any); settings["ladder"] != nil {
				out = append(out, in)
			}
		}
		return out
	}

	f := hubFixture()
	f.world.levels = systemLevelRows()
	publish(f, map[string]any{"task": "story"})
	f.world.relevel = []any{
		map[string]any{"from": "task", "to": "story", "entries": 7, "children": 2},
		map[string]any{"from": "work_package", "to": nil, "entries": 3, "children": 0},
	}
	planned := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "stories", "hub_id": supportHub})
	if refusals, _ := planned["refusals"].([]usecase.Output); len(refusals) > 0 {
		t.Fatalf("the plan was refused: %v", refusals)
	}
	previews := f.world.inputs["PreviewContainerStructure"]
	if len(previews) != 1 || previews[0]["container_id"] != supportHub {
		t.Fatalf("the structure preview was asked %v, want once for the hub", previews)
	}
	if removed, _ := previews[0]["removed_levels"].(map[string]any); len(removed) != 1 || removed["task"] != "story" {
		t.Errorf("the preview was asked with removed_levels %v, want only task to story", previews[0]["removed_levels"])
	}
	relevel, _ := planned["relevel"].([]usecase.Output)
	if len(relevel) != 2 || relevel[0]["from"] != "task" || relevel[0]["to"] != "story" || relevel[0]["entries"] != 7 ||
		relevel[1]["from"] != "work_package" || relevel[1]["to"] != nil || relevel[1]["entries"] != 3 {
		t.Errorf("the plan answers relevel %v, want task to story (7) and work_package hidden (3)", planned["relevel"])
	}
	for _, change := range planned["changes"].([]usecase.Output) {
		if fields, _ := change["fields"].([]string); len(fields) != 1 || fields[0] != settingValueField {
			t.Errorf("the ladder's change names %v, want the ladder's value alone", change["fields"])
		}
	}
	applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": planned["document"], "plan_hash": planned["plan_hash"], "template": planned["template"],
		"mode": planned["mode"], "hub_id": supportHub, "acknowledge": true,
	})
	if applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	writes := ladderWrites(f)
	if len(writes) != 1 {
		t.Fatalf("the ladder was written %v, want once", f.world.inputs["SetContainerStructure"])
	}
	if removed, _ := writes[0]["removed_levels"].(map[string]any); len(removed) != 1 || removed["task"] != "story" {
		t.Errorf("the ladder was written with removed_levels %v, want only task to story", writes[0]["removed_levels"])
	}

	hidden := hubFixture()
	hidden.world.levels = systemLevelRows()
	publish(hidden, nil)
	invoke(t, PlanConfigTemplate{hidden.desk}.Descriptor(), person, usecase.Input{"key": "stories", "hub_id": supportHub})
	if previews := hidden.world.inputs["PreviewContainerStructure"]; len(previews) != 1 || previews[0]["removed_levels"] != nil {
		t.Errorf("a ladder naming nothing was previewed with %v, want no removed_levels", previews)
	}

	broken := hubFixture()
	broken.world.levels = systemLevelRows()
	publish(broken, map[string]any{"task": "story"})
	broken.world.structureRefusal = shared.ErrValidation.WithDetail("links.part_of_level").
		WithFields(shared.FieldError{Path: "/removed_levels/task", Code: "links.part_of_level", Params: map[string]string{"level": "story"}})
	refusedPlan := invoke(t, PlanConfigTemplate{broken.desk}.Descriptor(), person, usecase.Input{"key": "stories", "hub_id": supportHub})
	refusals, _ := refusedPlan["refusals"].([]usecase.Output)
	if len(refusals) != 1 || refusals[0]["code"] != "links.part_of_level" || refusedPlan["plan_hash"] != nil {
		t.Errorf("a Move to that breaks a rank answers %v (hash %v), want links.part_of_level and no hash", refusals, refusedPlan["plan_hash"])
	}
}

// removed_levels belongs to a ladder block alone: beside another structure setting it is refused.
func TestRemovedLevelsBelongToALadderThatChanges(t *testing.T) {
	f := hubFixture()
	planned := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{
		"hub_id": supportHub, "mode": "MERGE",
		"document": map[string]any{"structure": map[string]any{
			"completion": map[string]any{"value": "MANUAL", "removed_levels": map[string]any{"task": "HIDE"}},
		}},
	})
	refusals, _ := planned["refusals"].([]usecase.Output)
	if len(refusals) != 1 || refusals[0]["code"] != "config.attribute_unknown" || refusals[0]["path"] != "/structure/completion/removed_levels" {
		t.Errorf("removed_levels beside another setting answers %v, want config.attribute_unknown", refusals)
	}
}

// build.md §3 "S11": with the floor below 451 the gallery answers each of the eleven reworked
// templates at its previous version with update_waiting, and every other key as it stands; once
// the floor is reached it answers the newest, nothing waiting.
func TestTheBundledSetWaitsForTheFloorKeyByKey(t *testing.T) {
	bundled, err := bundledTemplates()
	if err != nil {
		t.Fatal(err)
	}
	reworked := []string{
		"bug_tracking", "classic_project", "client_project", "content_calendar", "event_planning", "hybrid_project",
		"itil_service_desk", "kanban_team", "okr", "portfolio", "scaled_agile", "scrum_team",
	}
	versions := map[string][]int{}
	for _, template := range bundled {
		versions[template.Key] = append(versions[template.Key], template.Version)
	}
	for _, reached := range []bool{false, true} {
		f := newFixture()
		f.store.templates = append(f.store.templates, bundled...)
		f.desk.Floor = &floorAt{reached: reached}
		rows := map[string]usecase.Output{}
		for _, row := range invoke(t, ListConfigTemplates{f.desk}.Descriptor(), person, nil)["data"].([]usecase.Output) {
			if row["origin"] == "HUBTASK" {
				rows[text(row["key"])] = row
			}
		}
		for key, held := range versions {
			row := rows[key]
			if row == nil {
				t.Errorf("floor reached %v: %s is not listed", reached, key)
				continue
			}
			waits := slices.Contains(reworked, key) && !reached
			want := slices.Max(held)
			if waits {
				want = slices.Min(held)
			}
			if row["version"] != want || row["update_waiting"] != waits {
				t.Errorf("floor reached %v: %s answers version %v waiting %v, want %d waiting %v",
					reached, key, row["version"], row["update_waiting"], want, waits)
			}
		}
	}
	for _, key := range reworked {
		if len(versions[key]) != 2 {
			t.Errorf("%s ships %v, want its previous version beside the newest", key, versions[key])
		}
	}
}
