// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting

import (
	"errors"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// An option a collection may leave out is judged at the collection an operation's input names; an
// operation that declares such an input and names none is refused, never answered by the hub
// (specification "levels", application §3.2). One that declares none - an act above the
// collections - is judged at the hub or the workspace it names (choice 196's proposal).
func TestAnOptionOfACollectionNeedsTheCollection(t *testing.T) {
	on := module.Set{module.Workflows}
	hubID := shared.MustParseID("018f0000-0000-7000-8000-000000000002")
	listID := shared.MustParseID("018f0000-0000-7000-8000-000000000003")
	off := domain.Entry{Value: module.ValueOff, Hold: domain.HoldSet}
	on1 := domain.Entry{Value: module.ValueOn, Hold: domain.HoldSet}
	key := domain.Key("module.workflows.approvals")
	layers := []domain.Layer{
		{Level: domain.LevelWorkspace}, {Level: domain.LevelHub, Entries: map[domain.Key]domain.Entry{key: on1}},
	}
	withList := append(slices.Clone(layers), domain.Layer{Level: domain.LevelCollection, Entries: map[domain.Key]domain.Entry{key: off}})
	atCollection := usecase.Descriptor{Name: "AtACollection", Option: module.Approvals, Input: []usecase.Field{
		{Name: "hub_id", Kind: usecase.KindID}, {Name: "collection_id", Kind: usecase.KindID},
	}}
	aboveCollections := usecase.Descriptor{Name: "AboveTheCollections", Option: module.Approvals, Input: []usecase.Field{
		{Name: "hub_id", Kind: usecase.KindID},
	}}
	gate := ModuleGate{}
	var refusal *shared.Error
	if err := gate.judge(atCollection, nil, on, layers, GatePlace{Hub: hubID}, true); !errors.As(err, &refusal) || refusal.DetailCode != module.OptionOffCode {
		t.Errorf("an operation of a collection naming a hub alone: %v, want module.option_off", err)
	}
	if err := gate.judge(atCollection, nil, on, withList, GatePlace{Hub: hubID, Collection: listID}, true); !errors.As(err, &refusal) || refusal.DetailCode != module.OptionOffCode {
		t.Errorf("a collection that leaves the option out: %v, want module.option_off", err)
	}
	if err := gate.judge(aboveCollections, nil, on, layers, GatePlace{Hub: hubID}, true); err != nil {
		t.Errorf("an operation above the collections, at a hub that uses the option: %v", err)
	}
	layers[1].Entries = map[domain.Key]domain.Entry{key: off}
	if err := gate.judge(aboveCollections, nil, on, layers, GatePlace{Hub: hubID}, true); !errors.As(err, &refusal) || refusal.DetailCode != module.OptionOffCode {
		t.Errorf("an operation above the collections, at a hub that leaves it out: %v, want module.option_off", err)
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
