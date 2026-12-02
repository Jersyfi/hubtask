// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import "testing"

// Concept §6 and §7.9: the household and the shopping list stay one level and switch on no
// product - neither runs a workflow (premise 761) - and a hub made from either still starts with
// sample entries of its own.
func TestTheHouseholdAndTheShoppingListSwitchOnNoProduct(t *testing.T) {
	templates, err := newestBundled()
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, template := range templates {
		if template.Key != "shopping" && template.Key != "household" {
			continue
		}
		found++
		if on := switchedOn(template); len(on) > 0 {
			t.Errorf("%s switches on %v", template.Key, on)
		}
		if len(template.Document[sectionTypes])+len(template.Document[sectionWorkflows]) > 0 || template.Hub[sectionStructure] != nil {
			t.Errorf("%s brings types, workflows or a ladder", template.Key)
		}
		if !template.ForHubs() || len(template.Hub[sectionSamples]) == 0 {
			t.Errorf("%s is no hub template with samples", template.Key)
		}
	}
	if found != 2 {
		t.Fatalf("found %d of the two templates", found)
	}
}
