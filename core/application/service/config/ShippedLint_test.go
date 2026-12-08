// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domainwork "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	textport "github.com/Jersyfi/hubtask/core/port/text"
)

// usedBy is the product a template's block needs: a section only that product's use cases write.
var usedBy = map[string]string{
	sectionTypes: "workflows", sectionWorkflows: "workflows", sectionScheme: "workflows", sectionLevels: "workflows",
	sectionTemplatePages: "knowledge", "ci_classes": "assets", "goal_sets": "goals", "time_work_types": "time",
	"sla_policies": "service_desk", "reply_templates": "service_desk",
}

// declaredUse is a product or option a template switches on whose use is its way of working rather
// than a block of its own: the screen the product is, which no section writes. Each says why.
var declaredUse = map[string]map[string]string{
	"scrum_team":          {"planning": "sprints", "knowledge": "the team's pages", "posts": "the team's posts"},
	"classic_project":     {"planning": "milestones and baselines", "knowledge": "the project's pages", "posts": "the project's posts"},
	"hybrid_project":      {"planning": "milestones and sprints", "knowledge": "the project's pages", "posts": "the project's posts"},
	"client_project":      {"planning": "milestones", "time": "time booked to the client"},
	"scaled_agile":        {"planning": "iterations and releases of the train"},
	"itil_service_desk":   {"service_desk": "the desk", "knowledge": "the knowledge articles", "posts": "the desk's announcements"},
	"team_wiki":           {"knowledge": "the wiki", "posts": "the team's posts"},
	"okr":                 {"goals": "objectives and key results"},
	"portfolio":           {"goals": "portfolios over hubs"},
	"approvals":           {"service_desk": "the approvals' requests"},
	"customer_support":    {"service_desk": "the desk"},
	"facility_requests":   {"service_desk": "the desk"},
	"hr_requests":         {"service_desk": "the desk"},
	"internal_it":         {"service_desk": "the desk"},
	"procurement":         {"service_desk": "the requests"},
	"configuration_items": {"assets": "the configuration items"},
}

// The template lint (build.md §3 "S11", UC-WRK-50 check 14): no bundle switches on a product or
// option it does not use; every ladder it ships is valid over the system levels and the levels it
// creates; every view it ships names a level of its hub's ladder; and every file that waits for
// the release gate keeps the version before it under shipped/previous/. Every rung of a ladder
// names the entry types it offers, each of its shape, a type of a level of its own on that level,
// and every task type of the template stands on some rung; a template that brings a ladder or
// levels waits for the gate (requires_floor).
func TestEveryShippedTemplatePassesTheTemplateLint(t *testing.T) {
	templates, err := newestBundled()
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range templates {
		lintProducts(t, template)
		ladder := lintLadder(t, template)
		lintViews(t, template, ladder)
		lintTypesOnLevels(t, template)
		lintSamples(t, template)
		if (template.Hub[sectionStructure][structureLadder] != nil || len(template.Document[sectionLevels]) > 0) && template.RequiresFloor == 0 {
			t.Errorf("%s brings a ladder or levels and does not wait for the release gate", template.Key)
		}
	}
	lintPrevious(t)
	lintLevelKeys(t)
}

// lintLevelKeys holds a level's key apart from every type key a shipped template brings, in any of
// its versions: keys are unique across levels and types (levels contract §2), a workspace may take
// any two templates, and one that took a previous version keeps its types when it takes the newest.
func lintLevelKeys(t *testing.T) {
	t.Helper()
	all, err := bundledTemplates()
	if err != nil {
		t.Fatal(err)
	}
	types := map[string]string{}
	for _, template := range all {
		for key := range template.Document[sectionTypes] {
			types[key] = fmt.Sprintf("%s@%d", template.Key, template.Version)
		}
	}
	for _, template := range all {
		for key := range template.Document[sectionLevels] {
			if holder, held := types[key]; held {
				t.Errorf("%s@%d: the level %s has the key of a type of %s", template.Key, template.Version, key, holder)
			}
		}
	}
}

// lintSamples holds a sample to a type whose form asks for nothing but the title: a sample carries
// a title and a type alone, and a form's required field refuses it (fields.value_required).
func lintSamples(t *testing.T, template domain.Template) {
	t.Helper()
	for key, sample := range template.Hub[sectionSamples] {
		declared := template.Document[sectionTypes][text(sample["entry_type"])]
		form, _ := declared["form"].(map[string]any)
		fields, _ := form["fields"].([]any)
		for _, raw := range fields {
			field, _ := raw.(map[string]any)
			if required, _ := field["required"].(bool); required && text(field["key"]) != "title" {
				t.Errorf("%s: the sample %s is of %v, whose form requires %v", template.Key, key, sample["entry_type"], field["key"])
			}
		}
	}
}

// lintTypesOnLevels holds a ladder's rungs to the types they offer (build.md §3 "S11").
func lintTypesOnLevels(t *testing.T, template domain.Template) {
	t.Helper()
	block := template.Hub[sectionStructure][structureLadder]
	if block == nil {
		return
	}
	rungs, _ := block[settingValueField].([]any)
	types := template.Document[sectionTypes]
	placed := map[string]bool{}
	for _, raw := range rungs {
		rung, _ := raw.(map[string]any)
		key, shape := text(rung["key"]), text(rung["shape"])
		offered, _ := rung["entry_types"].([]any)
		if len(offered) == 0 {
			t.Errorf("%s: the rung %s names no entry type", template.Key, key)
		}
		for _, each := range offered {
			name := text(each)
			placed[name] = true
			if domainwork.IsSystemLevelKey(name) {
				if name != strings.ToLower(shape) {
					t.Errorf("%s: the rung %s offers the system type %s of another shape", template.Key, key, name)
				}
				continue
			}
			declared, held := types[name]
			switch {
			case !held:
				t.Errorf("%s: the rung %s offers %s, which the template does not bring", template.Key, key, name)
			case text(declared["level"]) != shape:
				t.Errorf("%s: the rung %s of shape %s offers %s of %v", template.Key, key, shape, name, declared["level"])
			case text(declared["level_key"]) != "" && text(declared["level_key"]) != key:
				t.Errorf("%s: %s sits on its level %v, offered on the rung %s", template.Key, name, declared["level_key"], key)
			}
		}
	}
	for name, declared := range types {
		if declared != nil && text(declared["level"]) == string(domainwork.ItemTask) && !placed[name] {
			t.Errorf("%s: its type %s stands on no rung of its ladder", template.Key, name)
		}
	}
}

func lintProducts(t *testing.T, template domain.Template) {
	t.Helper()
	used := map[string]bool{}
	for _, part := range []domain.Document{template.Document, template.Hub, template.Collection} {
		for section, blocks := range part {
			if module, gated := usedBy[section]; gated && len(blocks) > 0 {
				used[module] = true
			}
		}
	}
	sprintView := false
	for _, block := range template.Hub[sectionViews] {
		sprintView = sprintView || strings.Contains(canonicalJSON(block["query"]), `"sprint_id"`)
	}
	for module := range declaredUse[template.Key] {
		used[module] = true
	}
	// A product used needs the products it cannot work without (module.Key.Needs).
	for module := range maps.Clone(used) {
		for _, needed := range moduleKey(module).Needs() {
			used[strings.ToLower(string(needed))] = true
		}
	}
	for module, options := range switchedOn(template) {
		if !used[module] {
			t.Errorf("%s switches %s on and uses nothing of it", template.Key, module)
		}
		for option, value := range options {
			if text(value) != "ON" {
				continue
			}
			ok := false
			switch module + "." + option {
			case "workflows.own_levels":
				ok = len(template.Document[sectionLevels])+len(template.Hub[sectionLevels]) > 0
			case "planning.sprints":
				ok = sprintView
			case "planning.estimates":
				ok = text(options["sprints"]) == "ON"
			}
			if !ok {
				t.Errorf("%s switches %s.%s on and uses nothing of it", template.Key, module, option)
			}
		}
	}
	if len(template.Document[sectionLevels]) > 0 && text(switchedOn(template)["workflows"]["own_levels"]) != "ON" {
		t.Errorf("%s creates levels without switching Own levels on", template.Key)
	}
}

// lintLadder validates the hub part's ladder over the system levels and the levels the template
// creates, placed in the order of their position as the plan runs them; it answers the ladder's keys.
func lintLadder(t *testing.T, template domain.Template) []string {
	t.Helper()
	block := template.Hub[sectionStructure][structureLadder]
	if block == nil {
		return nil
	}
	rank := domainwork.NewRankOrder(nil)
	created := inPositionOrder(domain.Diff(domain.Document{}, domain.Document{sectionLevels: template.Document[sectionLevels]}))
	for _, change := range created {
		planned := domainwork.LevelDefinition{
			Key: change.Key, Shape: domainwork.ItemType(text(change.After["shape"])),
		}
		planned.Standalone, _ = change.After["standalone"].(bool)
		var err error
		if rank, err = rank.Planned(planned, levelPosition(change.After), 0, service.OrderKeyBetween); err != nil {
			t.Errorf("%s: its level %s cannot be made: %v", template.Key, change.Key, err)
			return nil
		}
	}
	values, err := ladderOver(rank, block)
	if err != nil {
		t.Errorf("%s: its ladder is refused: %v", template.Key, err)
		return nil
	}
	keys := make([]string, 0, len(values.Levels))
	for _, rung := range values.Levels {
		keys = append(keys, rung.LevelKey())
	}
	return keys
}

// ladderOver validates a hub part's ladder block over a rank order, as the structure write does.
func ladderOver(rank domainwork.RankOrder, block domain.Block) (domainwork.StructureValues, error) {
	values, err := work.StructureValuesFrom(map[string]any{structureLadder: block[settingValueField]})
	if err != nil {
		return values, err
	}
	bound := domainwork.NewStructureBound(lintProfiles(), lintProfiles()).WithLevels(rank, domainwork.MaxLadderLevels)
	return bound.Validate(values, textport.Composing{})
}

func lintProfiles() []domainwork.CapabilityProfile {
	return []domainwork.CapabilityProfile{
		{Type: domainwork.ItemTask, Capabilities: []domainwork.Capability{domainwork.CapabilityCompletion, domainwork.CapabilityBucket},
			AllowedChildTypes: []domainwork.ItemType{domainwork.ItemWorkPackage}, MaxDepth: 3},
		{Type: domainwork.ItemWorkPackage, Capabilities: []domainwork.Capability{domainwork.CapabilityCompletion},
			AllowedChildTypes: []domainwork.ItemType{domainwork.ItemActivity}, MaxDepth: 2},
		{Type: domainwork.ItemActivity, Capabilities: []domainwork.Capability{domainwork.CapabilityCompletion}, MaxDepth: 1},
	}
}

// lintViews holds every view's level - the query's level leaf, a grouping by an ancestor - to the
// hub's ladder; without a ladder of its own a hub works with the system levels.
func lintViews(t *testing.T, template domain.Template, ladder []string) {
	t.Helper()
	if ladder == nil {
		ladder = []string{"task", "work_package", "activity"}
	}
	for key, block := range template.Hub[sectionViews] {
		var named []string
		var walk func(any)
		walk = func(node any) {
			switch n := node.(type) {
			case map[string]any:
				if n["field"] == "level" {
					if value, ok := n["value"].(string); ok {
						named = append(named, value)
					}
				}
				for _, child := range n {
					walk(child)
				}
			case []any:
				for _, child := range n {
					walk(child)
				}
			}
		}
		walk(block["query"])
		grouping, _ := block["grouping"].(map[string]any)
		if field := text(grouping["field"]); strings.HasPrefix(field, "ancestor.") {
			named = append(named, strings.TrimPrefix(field, "ancestor."))
		}
		for _, level := range named {
			if !slices.Contains(ladder, level) {
				t.Errorf("%s: the view %s names %s, which its ladder %v does not hold", template.Key, key, level, ladder)
			}
		}
	}
}

// lintPrevious holds every file with requires_floor to the version before it beside it, offered
// until the release gate opens (data.md §7).
func lintPrevious(t *testing.T) {
	t.Helper()
	entries, err := fs.ReadDir(shipped, "shipped")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		raw, err := fs.ReadFile(shipped, "shipped/"+entry.Name())
		if err != nil {
			t.Fatal(err)
		}
		newest, err := shippedTemplate(raw)
		if err != nil {
			t.Fatal(err)
		}
		if newest.RequiresFloor == 0 {
			continue
		}
		raw, err = fs.ReadFile(shipped, "shipped/previous/"+entry.Name())
		if err != nil {
			t.Errorf("%s waits for the floor %d and keeps no previous version: %v", newest.Key, newest.RequiresFloor, err)
			continue
		}
		previous, err := shippedTemplate(raw)
		if err != nil {
			t.Fatal(err)
		}
		if previous.Key != newest.Key || previous.Version >= newest.Version || previous.RequiresFloor != 0 {
			t.Errorf("%s's previous version is %s@%d (floor %d)", newest.Key, previous.Key, previous.Version, previous.RequiresFloor)
		}
	}
}

func moduleKey(name string) module.Key { return module.Key(strings.ToUpper(name)) }

func canonicalJSON(v any) string { return domain.Canonical(v) }

// UC-WRK-49 check 8: a hub made from a method template - Scrum, scaled agile, portfolio, classic
// project and the reworked others - shows its ladder and views without a setting touched: the
// template's workspace part, taken through PlanConfigTemplate, makes the levels; the hub part then
// writes the ladder, which the structure preview validates over the levels the workspace now has
// as the server does, and saves each view, every view's query one the view store accepts.
func TestAHubFromAMethodTemplateBringsItsLadderAndViews(t *testing.T) {
	for _, key := range []string{
		"scrum_team", "scaled_agile", "portfolio", "classic_project", "kanban_team",
		"hybrid_project", "client_project", "bug_tracking", "content_calendar", "event_planning", "itil_service_desk",
	} {
		t.Run(key, func(t *testing.T) {
			var template domain.Template
			templates, err := newestBundled()
			if err != nil {
				t.Fatal(err)
			}
			for _, each := range templates {
				if each.Key == key {
					template = each
				}
			}
			for name, block := range template.Hub[sectionViews] {
				query, _ := block["query"].(map[string]any)
				query = maps.Clone(query)
				query["scope_container_id"] = supportHub
				if _, err := view.ValidatedViewQuery(query); err != nil {
					t.Errorf("the view %s's query is refused: %v", name, err)
				}
				if !view.Layout(text(block["layout"])).Valid() {
					t.Errorf("the view %s's layout %v is none", name, block["layout"])
				}
			}
			// The workspace part's levels through the template's own plan and apply; the fake
			// catalogue writes nothing of the products, types and workflows, whose blocks the
			// shipped and catalogue tests hold.
			f := hubFixture()
			f.world.levels = systemLevelRows()
			takeLevelsOf(t, f, key)
			f.world.views = map[string]map[string]any{}
			f.world.ladderChecked = true
			document := map[string]any{
				sectionStructure: documentMap(domain.Document{sectionStructure: template.Hub[sectionStructure]})[sectionStructure],
				sectionViews:     documentMap(domain.Document{sectionViews: template.Hub[sectionViews]})[sectionViews],
			}
			plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"document": document, "mode": "MERGE", "hub_id": supportHub})
			if refusals, _ := plan["refusals"].([]usecase.Output); len(refusals) > 0 || plan["plan_hash"] == nil {
				t.Fatalf("the hub part is refused: %v", refusals)
			}
			applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
				"document": document, "plan_hash": plan["plan_hash"], "mode": "MERGE", "hub_id": supportHub, "acknowledge": true,
			})
			if applied["state"] != "APPLIED" {
				t.Fatalf("not applied: %v", applied)
			}
			if checked := len(f.world.inputs["PreviewContainerStructure"]); checked == 0 {
				t.Error("the ladder was never previewed")
			}
			var ladder []any
			for _, in := range f.world.inputs["SetContainerStructure"] {
				if settings, _ := in["settings"].(map[string]any); settings["ladder"] != nil && in["container_id"] == supportHub {
					ladder, _ = settings["ladder"].([]any)
				}
			}
			want, _ := template.Hub[sectionStructure][structureLadder][settingValueField].([]any)
			if len(ladder) == 0 || len(ladder) != len(want) {
				t.Errorf("the hub's ladder written is %v, want %d rungs", ladder, len(want))
			}
			if saved := len(f.world.inputs["CreateSavedView"]); saved != len(template.Hub[sectionViews]) {
				t.Errorf("%d views saved, want %d", saved, len(template.Hub[sectionViews]))
			}
		})
	}
}

// Over the shipped samples: a sample names its type and no level, so it lands on its
// type's own level, else on the first standalone rung that offers its type - in a hub from Scrum
// the epic on Epic, the stories and the bug on Story, never a story on Epic. Every method
// template's samples find their level so; the create's half is TestACreateOfANamedTypeLandsOnItsLevel.
func TestAMethodTemplatesSamplesStandOnTheirLevels(t *testing.T) {
	templates, err := newestBundled()
	if err != nil {
		t.Fatal(err)
	}
	scrum := map[string]string{}
	for _, template := range templates {
		rungs, _ := template.Hub[sectionStructure][structureLadder][settingValueField].([]any)
		if len(rungs) == 0 {
			continue
		}
		for key, sample := range template.Hub[sectionSamples] {
			entryType := text(sample["entry_type"])
			level := text(template.Document[sectionTypes][entryType]["level_key"])
			for _, raw := range rungs {
				rung, _ := raw.(map[string]any)
				offered, _ := rung["entry_types"].([]any)
				if level == "" && rung["standalone"] == true && (entryType == "" || slices.Contains(offered, any(entryType))) {
					level = text(rung["key"])
				}
				// A sample has no parent, so its type's own level must stand alone.
				if level == text(rung["key"]) && rung["standalone"] != true {
					t.Errorf("%s: the sample %s stands on %s, which needs a parent", template.Key, key, level)
				}
			}
			if level == "" {
				t.Errorf("%s: the sample %s of type %q stands on no level of its ladder", template.Key, key, entryType)
			}
			if template.Key == "scrum_team" {
				scrum[key] = level
			}
		}
	}
	want := map[string]string{
		"guest_checkout": "epics", "pay_as_guest": "task", "remember_address": "task", "coupon_total": "task",
	}
	if !maps.Equal(scrum, want) {
		t.Errorf("Scrum's samples stand on %v, want %v", scrum, want)
	}
}
