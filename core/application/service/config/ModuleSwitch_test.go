// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func workflowsOn(blocks map[string]any) map[string]any {
	return map[string]any{
		"modules":   map[string]any{"workflows": map[string]any{"switch": "ON"}},
		"workflows": blocks,
	}
}

// user-experience.md §3.2, configuration.md §2: a document that switches a module on writes the
// blocks that module carries in the same plan and apply - the switch first - instead of refusing
// them as withheld; a template's part names its modules beside its types and workflows.
func TestADocumentThatSwitchesAModuleOnWritesItsSection(t *testing.T) {
	f := newFixture()
	f.world.workflowsOff = true
	document := workflowsOn(map[string]any{"card": map[string]any{"name": "Card", "shape": serviceShape("todo")}})

	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": document})
	if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) != 0 {
		t.Fatalf("refused %v", refusals)
	}
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": document, "plan_hash": plan["plan_hash"], "acknowledge": true,
	})
	if f.world.workflows["card"] == nil {
		t.Errorf("the workflow was not made: %v", f.world.workflows)
	}
	switched, created := slices.Index(f.world.calls, "SetModule"), slices.Index(f.world.calls, "CreateWorkflow")
	if switched < 0 || created < switched {
		t.Errorf("the calls ran %v, want the switch before the workflow", f.world.calls)
	}
}

// UC-INS-21 check 13: an apply of the workspace's document that names existing hubs - the hub a
// template is taken for - names them in each switch of a module on, so the switch does not leave
// that hub without the module; the plan is the document's, with hubs named or not, and a hub's
// own document takes none.
func TestAnApplyNamesTheChosenHubsInItsSwitch(t *testing.T) {
	f := newFixture()
	f.world.workflowsOff = true
	document := workflowsOn(map[string]any{"card": map[string]any{"name": "Card", "shape": serviceShape("todo")}})
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": document})
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": document, "plan_hash": plan["plan_hash"], "acknowledge": true, "module_hub_ids": []any{supportHub},
	})
	switches := f.world.inputs["SetModule"]
	if len(switches) != 1 || switches[0].String("switch") != "ON" || switches[0].String("hub_id") != "" {
		t.Fatalf("the workspace's document switched %v", switches)
	}
	named, err := switches[0].IDList("hub_ids")
	if err != nil || len(named) != 1 || named[0].String() != supportHub {
		t.Errorf("the switch names %v (%v), want the chosen hub", switches[0]["hub_ids"], err)
	}

	hub := hubFixture()
	own := map[string]any{"scheme": map[string]any{"every_type": map[string]any{"workflow": "service"}}}
	hub.world.preview = usecase.Output{"entries": 0, "moves": []usecase.Output{}, "removed": []usecase.Output{}}
	hubPlan := invoke(t, PlanConfig{hub.desk}.Descriptor(), person, usecase.Input{"document": own, "hub_id": supportHub})
	_, err = ApplyConfig{hub.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{
		"document": own, "hub_id": supportHub, "plan_hash": hubPlan["plan_hash"], "acknowledge": true,
		"module_hub_ids": []any{supportHub},
	})
	var refusal *shared.Error
	if !errors.As(err, &refusal) || refusal.DetailCode != "module.hubs_with_on_only" {
		t.Errorf("a hub's own document with chosen hubs answered %v", err)
	}
	if len(hub.world.calls) != 0 {
		t.Errorf("the refused apply ran %v", hub.world.calls)
	}
}

// An apply names at most as many hubs as the contract's bound: more are refused before anything
// runs, at the field that named them.
func TestAnApplyNamingTooManyHubsIsRefused(t *testing.T) {
	f := newFixture()
	f.world.workflowsOff = true
	document := workflowsOn(map[string]any{"card": map[string]any{"name": "Card", "shape": serviceShape("todo")}})
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": document})
	hubs := make([]any, module.MaxChosenHubs+1)
	for i := range hubs {
		hubs[i] = supportHub
	}
	_, err := ApplyConfig{f.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{
		"document": document, "plan_hash": plan["plan_hash"], "acknowledge": true, "module_hub_ids": hubs,
	})
	var refusal *shared.Error
	if !errors.As(err, &refusal) || refusal.DetailCode != module.TooManyHubsCode ||
		len(refusal.Fields) != 1 || refusal.Fields[0].Path != "/module_hub_ids" {
		t.Errorf("an apply naming %d hubs answered %v", len(hubs), err)
	}
	if len(f.world.calls) != 0 {
		t.Errorf("the refused apply ran %v", f.world.calls)
	}
}

// Without the switch, a section whose module is off stays refused by its module.
func TestASectionWhoseModuleStaysOffIsRefused(t *testing.T) {
	f := newFixture()
	f.world.workflowsOff = true
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": map[string]any{"workflows": map[string]any{"card": map[string]any{"name": "Card", "shape": serviceShape("todo")}}},
	})
	refusals, _ := plan["refusals"].([]usecase.Output)
	if !slices.ContainsFunc(refusals, func(r usecase.Output) bool { return r["code"] == module.OffCode }) {
		t.Fatalf("refusals %v, want %s", refusals, module.OffCode)
	}
}

// Contract §13: a module's block carries the options the place decides itself beside its switch,
// written through setModuleOption - one named INHERIT left to the level above, one MERGE does not
// name kept -, while a flag option travels as its setting and a key the product does not have is refused at
// modules.<module>.options.<option>.
func TestAModulesBlockCarriesTheOptionsThePlaceDecides(t *testing.T) {
	f := newFixture()
	f.world.moduleOptions = []any{
		map[string]any{"module": "WORKFLOWS", "option": "approvals", "kind": "CHOICE", "value": "AVAILABLE", "source": "WORKSPACE"},
		map[string]any{"module": "WORKFLOWS", "option": "own_levels", "kind": "CHOICE", "value": "ON", "source": "WORKSPACE"},
		map[string]any{"module": "WORKFLOWS", "option": "types_forms", "kind": "CHOICE", "value": "ON", "source": "DEFAULT"},
	}
	document := invoke(t, ExportConfig{f.desk}.Descriptor(), person, nil)["document"].(map[string]any)
	block, _ := document["modules"].(map[string]any)["workflows"].(map[string]any)
	options, _ := block["options"].(map[string]any)
	if block["switch"] != "ON" || len(options) != 2 || options["approvals"] != "AVAILABLE" || options["own_levels"] != "ON" {
		t.Fatalf("the module's block is %v, want its switch and the two options the workspace decides", block)
	}

	desired := map[string]any{"modules": map[string]any{"workflows": map[string]any{
		"switch": "ON", "options": map[string]any{"approvals": "ON", "types_forms": "AVAILABLE", "own_levels": "INHERIT"},
	}}}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "mode": "MERGE"})
	if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) != 0 {
		t.Fatalf("refused %v", refusals)
	}
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": desired, "mode": "MERGE", "plan_hash": plan["plan_hash"], "acknowledge": true,
	})
	written := map[string]string{}
	for _, in := range f.world.inputs["SetModuleOption"] {
		if in.String("module") != "WORKFLOWS" || in.String("hub_id") != "" {
			t.Errorf("an option was written with %v", in)
		}
		written[in.String("option")] = in.String("value")
	}
	if len(written) != 3 || written["approvals"] != "ON" || written["types_forms"] != "AVAILABLE" ||
		written["own_levels"] != "INHERIT" {
		t.Errorf("the options were written %v, want approvals ON, types_forms AVAILABLE, own_levels INHERIT", written)
	}
	if f.world.inputs["SetModule"] != nil {
		t.Errorf("an unchanged switch was written: %v", f.world.inputs["SetModule"])
	}
	if flags, _ := plan["flags"].(usecase.Output); flags["hides_data"] != false {
		t.Errorf("a plan putting options in use hides data: %v", plan["flags"])
	}
	leaving := map[string]any{"modules": map[string]any{"workflows": map[string]any{
		"switch": "ON", "options": map[string]any{"approvals": "OFF", "own_levels": "ON"},
	}}}
	plan = invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": leaving, "mode": "MERGE"})
	if flags, _ := plan["flags"].(usecase.Output); flags["hides_data"] != true {
		t.Errorf("a plan leaving an option out does not say it hides data: %v", plan["flags"])
	}

	for path, options := range map[string]map[string]any{
		"/modules/workflows/options/lanes module.option_unknown":           {"lanes": "ON"},
		"/modules/workflows/options/approvals module.option_value_invalid": {"approvals": "MAYBE"},
	} {
		desired := map[string]any{"modules": map[string]any{"workflows": map[string]any{"switch": "ON", "options": options}}}
		out := invoke(t, ValidateConfig{f.desk}.Descriptor(), person, usecase.Input{"document": desired, "mode": "MERGE"})
		if out["valid"] != false || !refusedAt(out, path) {
			t.Errorf("%s: %v", path, out)
		}
	}
}

// Administration → Products shows the document's modules section and Planning's settings as its
// file: that file, planned back as it was shown, is accepted and changes nothing.
func TestTheProductsFilePlansBackUnchanged(t *testing.T) {
	f := newFixture()
	f.world.moduleOptions = []any{
		map[string]any{"module": "WORKFLOWS", "option": "approvals", "kind": "CHOICE", "value": "AVAILABLE", "source": "WORKSPACE"},
		map[string]any{"module": "WORKFLOWS", "option": "own_levels", "kind": "CHOICE", "value": "ON", "source": "WORKSPACE"},
	}
	document := invoke(t, ExportConfig{f.desk}.Descriptor(), person, nil)["document"].(map[string]any)
	settings := map[string]any{}
	all, _ := document["settings"].(map[string]any)
	for key, value := range all {
		if strings.HasPrefix(key, "planning.") {
			settings[key] = value
		}
	}
	file := map[string]any{"modules": document["modules"], "settings": settings}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": file, "mode": "MERGE"})
	if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) != 0 {
		t.Fatalf("the Products file is refused: %v", refusals)
	}
	if changes, _ := plan["changes"].([]usecase.Output); len(changes) != 0 {
		t.Errorf("the Products file planned back changes %v", changes)
	}
}
