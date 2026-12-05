// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// configuration.md §6, a hub template: a template's hub part is taken by a hub once the workspace took
// the template's own part, applied to the hub through the hub's use cases, and recorded as that
// hub's provenance - not the workspace's, and the base of the hub's own upgrade.
func TestAHubTakesATemplatesHubPart(t *testing.T) {
	f := hubFixture()
	workspacePart := map[string]any{"types": map[string]any{"incident": map[string]any{"level": "TASK", "name": "Incident"}}}
	published := invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "desk", "name": "Desk", "document": workspacePart,
		"hub_document": map[string]any{"scheme": map[string]any{"every_type": map[string]any{"workflow": "service"}}},
	})
	if published["hub_document"] == nil {
		t.Fatalf("the hub part was not kept: %v", published)
	}

	// The hub's gallery says so before anybody chooses it (user-experience.md §5.2).
	if row := listedAt(t, f, supportHub)["desk"]; row["workspace_first"] != true {
		t.Errorf("before the workspace took it the hub's row is %v, want workspace_first", row)
	}
	_, err := PlanConfigTemplate{f.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{"key": "desk", "hub_id": supportHub})
	if refusals := refusalsIn(err); len(refusals) != 1 || refusals[0].Code != "config.template_workspace_first" {
		t.Fatalf("a hub took the template before the workspace: %v", err)
	}
	take := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "desk"})
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": take["document"], "plan_hash": take["plan_hash"], "template": take["template"],
	})

	if row := listedAt(t, f, supportHub)["desk"]; row["workspace_first"] != false {
		t.Errorf("once the workspace took it the hub's row is %v", row)
	}
	f.world.preview = usecase.Output{"entries": 2, "moves": []usecase.Output{}, "removed": []usecase.Output{}}
	hubPlan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "desk", "hub_id": supportHub})
	if hubPlan["hub_id"] != supportHub || hubPlan["plan_hash"] == nil {
		t.Fatalf("the hub's plan %v", hubPlan)
	}
	applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": hubPlan["document"], "plan_hash": hubPlan["plan_hash"], "template": hubPlan["template"],
		"mode": hubPlan["mode"], "hub_id": supportHub, "acknowledge": true,
	})
	if applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	schemes := f.world.inputs["SetWorkflowScheme"]
	if len(schemes) != 1 || schemes[0]["container_id"] != supportHub || schemes[0].String("entry_type") != "" {
		t.Errorf("the hub part ran %v", schemes)
	}
	var hubUses, workspaceUses int
	for _, use := range f.store.uses {
		switch use.HubID {
		case shared.ID(supportHub):
			hubUses++
			if use.Document["scheme"] == nil || use.Document["types"] != nil {
				t.Errorf("the hub's base is not the hub part: %v", use.Document)
			}
		case "":
			workspaceUses++
		}
	}
	if hubUses != 1 || workspaceUses != 1 {
		t.Errorf("the uses recorded: %+v", f.store.uses)
	}

	listed := invoke(t, ListConfigTemplates{f.desk}.Descriptor(), person, usecase.Input{"hub_id": supportHub})["data"].([]usecase.Output)
	byKey := map[string]usecase.Output{}
	for _, row := range listed {
		byKey[row["key"].(string)] = row
	}
	if byKey["desk"]["taken_version"] != 1 || byKey["list"] != nil {
		t.Errorf("a hub's templates are %v", listed)
	}
	if _, offered := byKey["itil_service_desk"]; !offered {
		t.Errorf("the ITIL template is not offered to a hub: %v", listed)
	}

	_, err = PlanConfigTemplate{f.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{"key": "list", "hub_id": supportHub})
	if refusals := refusalsIn(err); len(refusals) != 1 || refusals[0].Code != "config.template_not_for_hubs" {
		t.Errorf("a template of the workspace only was planned for a hub: %v", err)
	}
	_, err = ApplyConfig{f.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{
		"document": map[string]any{}, "plan_hash": "x", "template": "list@1", "hub_id": supportHub,
	})
	if err == nil {
		t.Error("a hub recorded a template of the workspace only")
	}
}

// A hub part that does not pass is not published, named under hub_document.
func TestABrokenHubPartIsNotPublished(t *testing.T) {
	f := hubFixture()
	_, err := PublishConfigTemplate{f.desk}.Descriptor().Handler.Invoke(t.Context(), person, usecase.Input{
		"key": "desk", "name": "Desk", "document": map[string]any{},
		"hub_document": map[string]any{"types": map[string]any{"incident": map[string]any{"level": "TASK", "name": "Incident"}}},
	})
	if refusals := refusalsIn(err); len(refusals) != 1 || refusals[0].Path != "/hub_document/types" {
		t.Errorf("a hub part with a workspace section was published: %v", err)
	}
}

// listedAt answers a hub's templates by key.
func listedAt(t *testing.T, f fixture, hub string) map[string]usecase.Output {
	t.Helper()
	listed := invoke(t, ListConfigTemplates{f.desk}.Descriptor(), person, usecase.Input{"hub_id": hub})["data"].([]usecase.Output)
	byKey := map[string]usecase.Output{}
	for _, row := range listed {
		byKey[row["key"].(string)] = row
	}
	return byKey
}

// A hub's options that hold the standard set, or that the newer version switches on, are no change
// of its own: switching a product on at a hub stores each option there, and an upgrade that switches
// one of them on took it as a conflict and left it, so the newer ladder was refused for want of Own
// levels. An option the hub left out of the standard set itself stays a conflict.
func TestAnUpgradeTakesAnOptionTheHubWasGiven(t *testing.T) {
	f := hubFixture()
	f.world.moduleOptions = []any{
		map[string]any{"option": "own_levels", "value": "AVAILABLE", "source": "WORKSPACE"},
		map[string]any{"option": "approvals", "value": "ON", "source": "WORKSPACE"},
	}
	invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "team", "name": "Team", "document": map[string]any{},
		"hub_document": map[string]any{"modules": map[string]any{"workflows": map[string]any{"switch": "ON"}}},
	})
	for _, hub := range []string{"", supportHub} {
		in := usecase.Input{"key": "team"}
		if hub != "" {
			in["hub_id"] = hub
		}
		take := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, in)
		invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
			"document": take["document"], "plan_hash": take["plan_hash"], "template": take["template"],
			"mode": take["mode"], "hub_id": take["hub_id"], "acknowledge": true,
		})
	}
	invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "team", "name": "Team", "document": map[string]any{},
		"hub_document": map[string]any{"modules": map[string]any{"workflows": map[string]any{"switch": "ON", "options": map[string]any{"own_levels": "ON"}}}},
	})
	for _, each := range []struct {
		name, ownLevels, state string
	}{{"held at the standard set", "OFF", "TAKE"}, {"switched on by the newer version", "OFF", "TAKE"}, {"approvals left out by the hub", "OFF", "CONFLICT"}} {
		f.world.hubModuleOptions = []any{
			map[string]any{"option": "own_levels", "value": each.ownLevels, "source": "HUB"},
			map[string]any{"option": "approvals", "value": "ON", "source": "HUB"},
		}
		if each.name == "switched on by the newer version" {
			// The workspace's set holds Own levels now, which the hub was not given.
			f.world.moduleOptions[0] = map[string]any{"option": "own_levels", "value": "ON", "source": "WORKSPACE"}
		}
		if each.state == "CONFLICT" {
			f.world.hubModuleOptions[1] = map[string]any{"option": "approvals", "value": "OFF", "source": "HUB"}
		}
		plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "team", "hub_id": supportHub})
		var states []any
		for _, change := range plan["upgrade"].([]usecase.Output) {
			if change["path"] == "modules.workflows.options" {
				states = append(states, change["state"])
			}
		}
		if !slices.Equal(states, []any{each.state}) {
			t.Errorf("%s: the options are %v, want %s", each.name, states, each.state)
		}
	}
}

// Configuration.md, a bundle on an existing hub: a bundle switches on the options its hub part
// names ON, as it switches on a product - an option switched on hides nothing -, so a ladder of
// own levels finds Own levels in use at the apply. An option it names OFF where the hub holds it
// ON stays the hub's, answered KEPT.
func TestABundleSwitchesOnTheOptionsItNames(t *testing.T) {
	f := hubFixture()
	invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
		"key": "levels", "name": "Levels", "document": map[string]any{},
		"hub_document": map[string]any{"modules": map[string]any{"workflows": map[string]any{
			"switch": "ON", "options": map[string]any{"own_levels": "ON", "approvals": "OFF"},
		}}},
	})
	f.world.hubModuleOptions = []any{
		map[string]any{"option": "own_levels", "value": "OFF", "source": "HUB"},
		map[string]any{"option": "approvals", "value": "ON", "source": "HUB"},
	}
	plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "levels", "hub_id": supportHub, "add_only": true})
	block, _ := plan["document"].(map[string]any)["modules"].(map[string]any)["workflows"].(map[string]any)
	options, _ := block["options"].(map[string]any)
	if options["own_levels"] != "ON" || options["approvals"] != "ON" {
		t.Fatalf("added only at the hub, the Workflows options are %v, want Own levels switched on and approvals the hub's", options)
	}
	var kept []any
	for _, row := range plan["upgrade"].([]usecase.Output) {
		if row["state"] == "KEPT" {
			kept = append(kept, row["path"])
		}
	}
	if !slices.Equal(kept, []any{"modules.workflows"}) {
		t.Errorf("kept %v, want the Workflows block once, for approvals", kept)
	}
	applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": plan["document"], "plan_hash": plan["plan_hash"], "template": plan["template"],
		"mode": plan["mode"], "hub_id": supportHub, "acknowledge": true,
	})
	if applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	written := map[string]string{}
	for _, in := range f.world.inputs["SetModuleOption"] {
		written[in.String("option")] = in.String("value")
	}
	if len(written) != 1 || written["own_levels"] != "ON" {
		t.Errorf("the options written are %v, want Own levels ON alone", written)
	}
}

// Configuration.md, a bundle on an existing hub: an option the workspace locks or switches off is
// refused by the plan, as setModuleOption refuses it at the apply - the person reads the refusal
// before anything runs, never a failed apply.
func TestABundlesPlanRefusesAnOptionTheWorkspaceHolds(t *testing.T) {
	for _, each := range []struct {
		name string
		row  map[string]any
		code string
	}{
		{"switched off", map[string]any{"option": "own_levels", "value": "OFF", "source": "WORKSPACE", "storable": []any{"OFF"}}, "setting.not_allowed"},
		{"locked", map[string]any{"option": "own_levels", "value": "OFF", "source": "WORKSPACE", "locked_by": "WORKSPACE", "storable": []any{}}, "setting.locked"},
		{"allowed", map[string]any{"option": "own_levels", "value": "OFF", "source": "HUB", "storable": []any{"ON", "OFF"}}, ""},
	} {
		f := hubFixture()
		invoke(t, PublishConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{
			"key": "levels", "name": "Levels", "document": map[string]any{},
			"hub_document": map[string]any{"modules": map[string]any{"workflows": map[string]any{
				"switch": "ON", "options": map[string]any{"own_levels": "ON"},
			}}},
		})
		f.world.hubModuleOptions = []any{each.row}
		plan := invoke(t, PlanConfigTemplate{f.desk}.Descriptor(), person, usecase.Input{"key": "levels", "hub_id": supportHub, "add_only": true})
		refusals, _ := plan["refusals"].([]usecase.Output)
		if each.code == "" {
			if len(refusals) != 0 || plan["plan_hash"] == nil {
				t.Errorf("%s: the plan refused %v", each.name, refusals)
			}
			continue
		}
		if !refusedAt(plan, "/modules/workflows/options/own_levels "+each.code) || plan["plan_hash"] != nil {
			t.Errorf("%s: the plan answered %v, want %s at the option", each.name, refusals, each.code)
		}
		if each.code == "setting.locked" && len(refusals) == 1 && refusals[0]["params"].(map[string]string)["origin"] != "WORKSPACE" {
			t.Errorf("%s: the refusal names %v, want the workspace", each.name, refusals[0]["params"])
		}
	}
}
