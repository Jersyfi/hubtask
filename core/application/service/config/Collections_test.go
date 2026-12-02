// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
)

const (
	otherHub        = "0190a8f0-0000-7000-8000-0000000000a9"
	otherCollection = "0190a8f0-0000-7000-8000-0000000000c9"
	secondHub       = "0190a8f0-0000-7000-8000-0000000000b1"
	secondNetwork   = "0190a8f0-0000-7000-8000-0000000000b2"
)

// placesCatalogue answers what a collection decides itself - its structure and its tolerance -
// and the hub's tolerance, and records what is written; the rest is the shared fake's.
type placesCatalogue struct {
	catalogue
	structure map[string]map[string]any
	tolerance map[string]map[string]any
	// prefixes are the collections' key prefixes, as GetContainer answers them.
	prefixes map[string]string
	// options are ListModuleOptions' rows by collection and product.
	options map[string]map[string][]any
	written map[string][]usecase.Input
}

func (c placesCatalogue) Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	switch name {
	case "GetContainer":
		own, held := c.structure[in.String("container_id")]
		if !held {
			return c.catalogue.Invoke(ctx, name, actor, in)
		}
		sources := map[string]any{}
		for name := range own {
			sources[name] = "COLLECTION"
		}
		out := usecase.Output{"type": "COLLECTION", "parent_id": c.w.parentOf(in.String("container_id")),
			"structure": map[string]any{"settings": maps.Clone(own), "sources": sources}}
		if prefix := c.prefixes[in.String("container_id")]; prefix != "" {
			out["key_prefix"] = prefix
		}
		return out, nil
	case "ReadPlanTolerance":
		if in["tolerance_only"] != true {
			panic("the document read the plan's standing")
		}
		if row, held := c.tolerance[in.String("plan_id")]; held {
			return usecase.Output(row), nil
		}
		return usecase.Output{"source": "WORKSPACE", "time_tolerance_days": nil, "locked_by": nil}, nil
	case "ListModuleOptions":
		return usecase.Output{"data": c.options[in.String("collection_id")][in.String("module")]}, nil
	case "SetPlanTolerance", "SetContainerStructure", "RenameContainer", "SetModuleOption":
		c.written[name] = append(c.written[name], maps.Clone(in))
		return usecase.Output{}, nil
	}
	return c.catalogue.Invoke(ctx, name, actor, in)
}

// collectionsFixture is the desk hub with its network queue, which decides its own structure,
// tolerance, queue and rule; another hub's collection beside it decides its own too.
func collectionsFixture() (fixture, placesCatalogue) {
	f := furnitureFixture()
	f.world.containers = append(f.world.containers,
		map[string]any{"id": otherHub, "type": "HUB", "handle": "field"},
		map[string]any{"id": otherCollection, "type": "COLLECTION", "parent_id": otherHub, "handle": "visits"})
	f.world.views["network_open"] = map[string]any{"id": "0190a8f0-0000-7000-8000-0000000000e7", "key": "open", "scope_type": "COLLECTION",
		"scope_id": networkQueue, "sharing": "SCOPE", "name": "Open network", "layout": "LIST_EXPANDED",
		"query": map[string]any{"scope_container_id": networkQueue}}
	f.world.views["visits_open"] = map[string]any{"id": "0190a8f0-0000-7000-8000-0000000000e8", "key": "open", "scope_type": "COLLECTION",
		"scope_id": otherCollection, "sharing": "SCOPE", "name": "Open visits", "layout": "LIST_EXPANDED", "query": map[string]any{}}
	f.world.rules["triage"] = map[string]any{"id": "0190a8f0-0000-7000-8000-0000000000d7", "key": "triage",
		"scope": map[string]any{"type": "COLLECTION", "id": networkQueue}, "name": "Triage", "enabled": true,
		"trigger": map[string]any{"kind": "MANUAL"}, "conditions": []any{}, "on_error": "STOP",
		"actions": []any{map[string]any{"kind": "ADD_COMMENT", "params": map[string]any{"body": "Seen"}}}}
	c := placesCatalogue{
		catalogue: catalogue{f.world},
		structure: map[string]map[string]any{networkQueue: {"completion": "MANUAL"}, otherCollection: {"completion": "AUTO"}},
		tolerance: map[string]map[string]any{
			deskHub:      {"source": "HUB", "time_tolerance_days": 5, "locked_by": "HUB"},
			networkQueue: {"source": "COLLECTION", "time_tolerance_days": 2, "locked_by": nil},
		},
		prefixes: map[string]string{networkQueue: "NET"},
		written:  map[string][]usecase.Input{},
	}
	f.desk.Catalogue = c
	return f, c
}

// configuration.md §1, UC-CFG-01: a hub's document holds its collections' own configuration -
// structure, tolerance, queue and rule - by the collection's handle, and the hub's own tolerance;
// another hub's collection is in none of it.
func TestAHubsDocumentHoldsItsCollectionsOwnBlocks(t *testing.T) {
	f, _ := collectionsFixture()
	out := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub})
	document := out["document"].(map[string]any)
	if got := block(t, document, "tolerance", "time_tolerance_days"); got["value"] != float64(5) || got["lock"] != true {
		t.Errorf("the hub's tolerance reads %v", got)
	}
	if got := block(t, document, "collection_structure", "network.completion"); got["value"] != "MANUAL" {
		t.Errorf("the collection's structure reads %v", got)
	}
	if got := block(t, document, "collection_tolerance", "network.time_tolerance_days"); got["value"] != float64(2) || got["lock"] != nil {
		t.Errorf("the collection's tolerance reads %v", got)
	}
	queue := block(t, document, "collection_views", "network.open")
	if queue["name"] != "Open network" || queue["query"].(map[string]any)["scope_container_id"] != "network" {
		t.Errorf("the collection's queue reads %v", queue)
	}
	if got := block(t, document, "collection_rules", "network.triage"); got["name"] != "Triage" {
		t.Errorf("the collection's rule reads %v", got)
	}
	for _, name := range []string{"collection_structure", "collection_views"} {
		if section := document[name].(map[string]any); len(section) != 1 {
			t.Errorf("%s holds another hub's collection: %v", name, section)
		}
	}
}

// UC-CFG-01: a collection's queue, rule, structure and tolerance survive an export applied to a
// second hub - a second workspace's, whose collection has the same handle - and are written there
// through their use cases at that collection.
func TestACollectionsQueueSurvivesExportAppliedToASecondHub(t *testing.T) {
	f, _ := collectionsFixture()
	exported := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub})["document"].(map[string]any)
	raw, err := json.Marshal(exported)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}

	second, c := collectionsFixture()
	second.world.hub = secondHub
	second.world.containers = []any{
		map[string]any{"id": secondHub, "type": "HUB", "handle": "desk"},
		map[string]any{"id": secondNetwork, "type": "COLLECTION", "parent_id": secondHub, "handle": "network"},
	}
	second.world.views = map[string]map[string]any{}
	second.world.rules = map[string]map[string]any{}
	c.structure, c.tolerance = map[string]map[string]any{}, map[string]map[string]any{}
	second.desk.Catalogue = c

	in := usecase.Input{"document": document, "mode": "MERGE", "hub_id": secondHub}
	plan := invoke(t, PlanConfig{second.desk}.Descriptor(), person, in)
	if plan["plan_hash"] == nil {
		t.Fatalf("plan %v", plan)
	}
	in["plan_hash"], in["acknowledge"] = plan["plan_hash"], true
	if applied := invoke(t, ApplyConfig{second.desk}.Descriptor(), person, in); applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	var views []usecase.Input
	for _, view := range second.world.inputs["CreateSavedView"] {
		if view["scope_type"] == "COLLECTION" {
			views = append(views, view)
		}
	}
	if len(views) != 1 || views[0]["key"] != "open" || views[0]["scope_type"] != "COLLECTION" || views[0]["scope_id"] != secondNetwork ||
		views[0]["query"].(map[string]any)["scope_container_id"] != secondNetwork {
		t.Errorf("the queue was written as %v", views)
	}
	rules := second.world.inputs["CreateRule"]
	if len(rules) != 1 || rules[0]["key"] != "triage" || rules[0]["scope"].(map[string]any)["id"] != secondNetwork {
		t.Errorf("the rule was written as %v", rules)
	}
	structure := c.written["SetContainerStructure"]
	if len(structure) != 1 || structure[0]["container_id"] != secondNetwork || structure[0]["settings"].(map[string]any)["completion"] != "MANUAL" {
		t.Errorf("the collection's structure was written as %v", structure)
	}
	tolerances := map[string]any{}
	for _, write := range c.written["SetPlanTolerance"] {
		tolerances[write.String("plan_id")] = write["time_tolerance_days"]
	}
	if len(tolerances) != 2 || tolerances[secondHub] != float64(5) || tolerances[secondNetwork] != float64(2) {
		t.Errorf("the tolerances were written as %v", c.written["SetPlanTolerance"])
	}
}

// Refusal instead of corruption, T-04: a handle that names no collection of the hub - another
// hub's, another workspace's, or none - is refused, never written to whatever holds it.
func TestACollectionBlockOfAnotherPlaceIsRefused(t *testing.T) {
	f, _ := collectionsFixture()
	for _, key := range []string{"visits.open", "nowhere.open", "network", "network.Open"} {
		plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub, "mode": "MERGE",
			"document": map[string]any{"collection_views": map[string]any{key: map[string]any{"name": "Theirs", "layout": "LIST_EXPANDED"}}}})
		refusals, _ := plan["refusals"].([]usecase.Output)
		if plan["plan_hash"] != nil || len(refusals) != 1 {
			t.Errorf("%s planned as %v", key, plan)
			continue
		}
		want := "config.collection_unknown"
		if key == "network" || key == "network.Open" {
			want = "config.key_invalid"
		}
		if refusals[0]["code"] != want {
			t.Errorf("%s was refused with %v, want %s", key, refusals[0], want)
		}
	}
}

// UC-CFG-01 check 9: a rule's condition naming a place by its identifier - a literal in its
// expression - is exported by the place's handle and applied to the place of that handle in the
// second hub, so the rule does not stay bound to the first hub's collection.
func TestARuleConditionNamesItsPlaceByHandle(t *testing.T) {
	f, _ := collectionsFixture()
	f.world.rules["triage"]["conditions"] = []any{
		map[string]any{"expr": "collection.id == '" + networkQueue + "' && hub.id == \"" + deskHub + "\" && item.title != 'network'"},
	}
	exported := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub})["document"].(map[string]any)
	raw, err := json.Marshal(exported)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	rule := document["collection_rules"].(map[string]any)["network.triage"].(map[string]any)
	want := "collection.id == 'place:network' && hub.id == \"place:@hub\" && item.title != 'network'"
	if got := rule["conditions"].([]any)[0].(map[string]any)["expr"]; got != want {
		t.Fatalf("exported %q, want %q", got, want)
	}

	second, c := collectionsFixture()
	second.world.hub = secondHub
	second.world.containers = []any{
		map[string]any{"id": secondHub, "type": "HUB", "handle": "desk"},
		map[string]any{"id": secondNetwork, "type": "COLLECTION", "parent_id": secondHub, "handle": "network"},
	}
	second.world.views, second.world.rules = map[string]map[string]any{}, map[string]map[string]any{}
	c.structure, c.tolerance = map[string]map[string]any{}, map[string]map[string]any{}
	second.desk.Catalogue = c
	in := usecase.Input{"document": document, "mode": "MERGE", "hub_id": secondHub}
	plan := invoke(t, PlanConfig{second.desk}.Descriptor(), person, in)
	in["plan_hash"], in["acknowledge"] = plan["plan_hash"], true
	if applied := invoke(t, ApplyConfig{second.desk}.Descriptor(), person, in); applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	rules := second.world.inputs["CreateRule"]
	if len(rules) != 1 {
		t.Fatalf("rules written %v", rules)
	}
	applied := "collection.id == '" + secondNetwork + "' && hub.id == \"" + secondHub + "\" && item.title != 'network'"
	if got := rules[0]["conditions"].([]any)[0].(map[string]any)["expr"]; got != applied {
		t.Errorf("applied %q, want %q", got, applied)
	}
}

// Refusal instead of corruption: a condition naming a place no handle of the workspace holds is
// refused at the plan, never written as a condition that is silently never true.
func TestARuleConditionNamingAnUnknownPlaceIsRefused(t *testing.T) {
	f, _ := collectionsFixture()
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub, "mode": "MERGE",
		"document": map[string]any{"collection_rules": map[string]any{"network.watch": map[string]any{
			"name": "Watch", "trigger": map[string]any{"kind": "MANUAL"}, "on_error": "STOP",
			"conditions": []any{map[string]any{"expr": "collection.id == 'place:nowhere'"}},
			"actions":    []any{map[string]any{"kind": "ADD_COMMENT", "params": map[string]any{"body": "Seen"}}},
		}}}})
	refusals, _ := plan["refusals"].([]usecase.Output)
	if plan["plan_hash"] != nil || len(refusals) != 1 || refusals[0]["code"] != "config.place_unknown" {
		t.Fatalf("planned as %v", plan)
	}
}

// configuration.md §1, UC-CFG-01 check 9: a collection's own custom fields are blocks of the hub's
// document by the collection's handle - not the workspace's fields, not another hub's - and an
// export applied to a second hub defines them at that hub's collection of the same handle.
func TestACollectionsOwnFieldsTravelWithTheHub(t *testing.T) {
	own := func(f *fixture) {
		f.world.fields = map[string]map[string]any{
			"circuit": {"id": "0190a8f0-0000-7000-8000-0000000000f1", "key": "circuit", "kind": "TEXT", "options": []any{},
				"collection_id": networkQueue, "applies_to": []any{"TASK"}},
			"visit_no": {"id": "0190a8f0-0000-7000-8000-0000000000f2", "key": "visit_no", "kind": "TEXT", "options": []any{},
				"collection_id": otherCollection, "applies_to": []any{"TASK"}},
		}
	}
	f, _ := collectionsFixture()
	own(&f)
	exported := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub})["document"].(map[string]any)
	fields, _ := exported["collection_fields"].(map[string]any)
	if len(fields) != 1 || block(t, exported, "collection_fields", "network.circuit")["kind"] != "TEXT" {
		t.Fatalf("the hub's collection fields read %v", exported["collection_fields"])
	}
	workspace := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{})["document"].(map[string]any)
	if got, _ := workspace["fields"].(map[string]any); len(got) != 0 {
		t.Errorf("the workspace's fields hold a collection's own: %v", got)
	}

	raw, err := json.Marshal(map[string]any{"collection_fields": fields})
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	second, c := collectionsFixture()
	second.world.hub = secondHub
	second.world.containers = []any{
		map[string]any{"id": secondHub, "type": "HUB", "handle": "desk"},
		map[string]any{"id": secondNetwork, "type": "COLLECTION", "parent_id": secondHub, "handle": "network"},
	}
	second.world.fields = map[string]map[string]any{}
	second.desk.Catalogue = c
	c.catalogue = catalogue{second.world}
	second.desk.Catalogue = c
	in := usecase.Input{"document": document, "mode": "MERGE", "hub_id": secondHub}
	plan := invoke(t, PlanConfig{second.desk}.Descriptor(), person, in)
	if plan["plan_hash"] == nil {
		t.Fatalf("plan %v", plan)
	}
	in["plan_hash"], in["acknowledge"] = plan["plan_hash"], true
	if applied := invoke(t, ApplyConfig{second.desk}.Descriptor(), person, in); applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	defined := second.world.inputs["DefineCustomField"]
	if len(defined) != 1 || defined[0]["key"] != "circuit" || defined[0]["collection_id"] != secondNetwork || defined[0]["kind"] != "TEXT" {
		t.Errorf("the collection's field was defined as %v", defined)
	}
}

// configuration.md §1: a field's name travels in the document - exported, and a changed name
// applied as a change of the field, not a new definition.
func TestAFieldsNameTravelsAndIsChangedInPlace(t *testing.T) {
	f := newFixture()
	f.world.fields = map[string]map[string]any{"severity": {
		"id": "0190a8f0-0000-7000-8000-0000000000c1", "key": "severity", "name": "Severity", "kind": "TEXT",
		"options": []any{}, "applies_to": []any{"TASK"},
	}}
	exported := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{})["document"].(map[string]any)
	if got := block(t, exported, "fields", "severity")["name"]; got != "Severity" {
		t.Fatalf("the exported field's name reads %v", got)
	}

	document := map[string]any{"fields": map[string]any{"severity": map[string]any{
		"name": "How bad", "kind": "TEXT", "applies_to": []any{"TASK"},
	}}}
	in := usecase.Input{"document": document, "mode": "MERGE"}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, in)
	if plan["plan_hash"] == nil {
		t.Fatalf("plan %v", plan)
	}
	in["plan_hash"], in["acknowledge"] = plan["plan_hash"], true
	if applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, in); applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	changed := f.world.inputs["UpdateCustomField"]
	if len(changed) != 1 || changed[0]["name"] != "How bad" {
		t.Errorf("the field was changed with %v, defined with %v", changed, f.world.inputs["DefineCustomField"])
	}
}

// A CALCULATED field is defined after the fields of the same document, which its formula may read:
// DefineCustomField compiles the formula against the fields that exist, and in the order of their
// keys scaled agile's cost of delay came before two of its inputs (fields.formula_invalid).
func TestACalculatedFieldIsDefinedAfterTheFieldsItReads(t *testing.T) {
	f := newFixture()
	f.world.fields = map[string]map[string]any{}
	document := map[string]any{"fields": map[string]any{
		"feature_business_value":   map[string]any{"name": "Business value", "kind": "NUMBER"},
		"feature_cost_of_delay":    map[string]any{"name": "Cost of delay", "kind": "CALCULATED", "formula": "entry.custom_fields.feature_business_value + entry.custom_fields.feature_risk_reduction"},
		"feature_risk_reduction":   map[string]any{"name": "Risk reduction", "kind": "NUMBER"},
		"feature_time_criticality": map[string]any{"name": "Time criticality", "kind": "NUMBER"},
	}}
	in := usecase.Input{"document": document, "mode": "MERGE"}
	plan := invoke(t, PlanConfig{f.desk}.Descriptor(), person, in)
	if plan["plan_hash"] == nil {
		t.Fatalf("plan %v", plan)
	}
	in["plan_hash"], in["acknowledge"] = plan["plan_hash"], true
	if applied := invoke(t, ApplyConfig{f.desk}.Descriptor(), person, in); applied["state"] != "APPLIED" {
		t.Fatalf("not applied: %v", applied)
	}
	var keys []any
	for _, defined := range f.world.inputs["DefineCustomField"] {
		keys = append(keys, defined["key"])
	}
	want := []any{"feature_business_value", "feature_risk_reduction", "feature_time_criticality", "feature_cost_of_delay"}
	if !slices.Equal(keys, want) {
		t.Errorf("the fields were defined in the order %v, want %v", keys, want)
	}
}
