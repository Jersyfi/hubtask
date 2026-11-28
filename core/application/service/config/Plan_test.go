// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"testing"
	"time"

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
