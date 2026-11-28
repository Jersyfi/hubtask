// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting

import (
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// An option a collection may leave out is judged only at a collection: a call that names a hub
// alone is refused, never answered by the hub (specification "levels", application §3.2).
func TestAnOptionOfACollectionNeedsTheCollection(t *testing.T) {
	perList := module.Option{Module: module.Workflows, Key: "per_list", Standard: true, Collection: true}
	on := module.Set{module.Workflows}
	layers := []domain.Layer{{Level: domain.LevelWorkspace}, {Level: domain.LevelHub}}
	hubID := shared.MustParseID("018f0000-0000-7000-8000-000000000002")
	listID := shared.MustParseID("018f0000-0000-7000-8000-000000000003")
	var refusal *shared.Error
	if err := optionIn(perList, on, layers, GatePlace{Hub: hubID}, true); !errors.As(err, &refusal) || refusal.DetailCode != module.OptionOffCode {
		t.Fatalf("a hub alone: %v", err)
	}
	withList := append(layers, domain.Layer{Level: domain.LevelCollection})
	if err := optionIn(perList, on, withList, GatePlace{Hub: hubID, Collection: listID}, true); err != nil {
		t.Fatalf("the collection: %v", err)
	}
}

// Every field the gate resolves to a collection is one it resolves at all.
func TestTheCollectionFieldsAreGateFields(t *testing.T) {
	place, collection := GateFields("")
	resolved := map[string]bool{}
	for _, name := range place {
		resolved[name] = true
	}
	for _, name := range collection {
		if !resolved[name] {
			t.Errorf("%s locates a collection but no place", name)
		}
	}
}
