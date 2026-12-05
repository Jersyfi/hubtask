// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
)

// Contract §13, UC-WRK-50 check 7: a hub's document holds what its collections leave out of the
// options marked collection, as `collection_options.<handle>.<module>.<option>` with the
// collection's own ON or OFF; a block is written through SetModuleOption at the collection, and a
// removed one leaves the option to the hub.
func TestAHubsDocumentHoldsWhatItsCollectionsLeaveOut(t *testing.T) {
	f, c := collectionsFixture()
	c.options = map[string]map[string][]any{networkQueue: {
		"WORKFLOWS": {
			map[string]any{"module": "WORKFLOWS", "option": "types_forms", "collection": true, "value": "OFF", "source": "COLLECTION"},
			map[string]any{"module": "WORKFLOWS", "option": "approvals", "collection": true, "value": "ON", "source": "HUB"},
			map[string]any{"module": "WORKFLOWS", "option": "own_levels", "collection": false, "value": "ON", "source": "HUB"},
		},
		"PLANNING": {
			map[string]any{"module": "PLANNING", "option": "sprints", "collection": true, "value": "OFF", "source": "COLLECTION"},
		},
	}}
	f.desk.Catalogue = c
	document := invoke(t, ExportConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub})["document"].(map[string]any)
	options, _ := document["collection_options"].(map[string]any)
	if len(options) != 2 {
		t.Fatalf("the collections' options read %v, want the network's two own", document["collection_options"])
	}
	if got := block(t, document, "collection_options", "network.workflows.types_forms"); got["value"] != "OFF" {
		t.Errorf("Types and forms reads %v", got)
	}
	if got := block(t, document, "collection_options", "network.planning.sprints"); got["value"] != "OFF" {
		t.Errorf("Sprints reads %v", got)
	}

	desired := map[string]any{"collection_options": map[string]any{
		"network.workflows.approvals": map[string]any{"value": "OFF"},
		"network.planning.sprints":    nil,
	}}
	planned := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{"hub_id": deskHub, "mode": "MERGE", "document": desired})
	if refusals, _ := planned["refusals"].([]usecase.Output); len(refusals) > 0 {
		t.Fatalf("the plan was refused: %v", refusals)
	}
	invoke(t, ApplyConfig{f.desk}.Descriptor(), person, usecase.Input{
		"document": desired, "plan_hash": planned["plan_hash"], "mode": "MERGE",
		"hub_id": deskHub, "acknowledge": true,
	})
	written := map[string]usecase.Input{}
	for _, in := range c.written["SetModuleOption"] {
		written[in.String("module")+"."+in.String("option")] = in
	}
	if in := written["WORKFLOWS.approvals"]; in == nil || in["collection_id"] != networkQueue || in["value"] != "OFF" {
		t.Errorf("Approvals was written %v, want OFF at the network", in)
	}
	if in := written["PLANNING.sprints"]; in == nil || in["collection_id"] != networkQueue || in["value"] != "INHERIT" {
		t.Errorf("Sprints was written %v, want INHERIT at the network", in)
	}
}

// Only an option marked collection, with ON or OFF, is a collection's block.
func TestACollectionsOptionBlockIsRefusedUnlessItsOptionIsACollections(t *testing.T) {
	f, _ := collectionsFixture()
	planned := invoke(t, PlanConfig{f.desk}.Descriptor(), person, usecase.Input{
		"hub_id": deskHub, "mode": "MERGE",
		"document": map[string]any{"collection_options": map[string]any{
			"network.workflows.own_levels": map[string]any{"value": "OFF"},
			"network.workflows.approvals":  map[string]any{"value": "AVAILABLE"},
		}},
	})
	got := map[string]string{}
	for _, refusal := range planned["refusals"].([]usecase.Output) {
		got[refusal["path"].(string)] = refusal["code"].(string)
	}
	if got["/collection_options/network/workflows/own_levels"] != "module.option_hub_only" ||
		got["/collection_options/network/workflows/approvals/value"] != "module.option_value_invalid" {
		t.Errorf("the refusals are %v", got)
	}
}
