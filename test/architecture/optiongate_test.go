// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package architecture

import (
	"slices"
	"testing"

	usecases "github.com/Jersyfi/hubtask/core/application/catalogue"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	modulemodel "github.com/Jersyfi/hubtask/core/domain/model/module"
)

func declares(descriptor usecase.Descriptor, fields []string) bool {
	for _, field := range descriptor.Input {
		if slices.Contains(fields, field.Name) {
			return true
		}
	}
	return false
}

// T-35 (specification "levels", application §3.2): the gate judges a module or an option where the
// input locates the call, so every gated operation declares an input the gate resolves, or says why
// it is the workspace's - never neither, never both.
func TestEveryGatedOperationIsLocatedOrJudgedAtTheWorkspace(t *testing.T) {
	for _, descriptor := range usecases.Descriptors() {
		place, _ := settingservice.GateFields(descriptor.Module)
		gated := descriptor.Module != "" || !descriptor.Option.IsZero()
		located := declares(descriptor, place)
		switch {
		case gated && !located && descriptor.JudgedAtWorkspace == "":
			t.Errorf("%s is gated by %s and declares no input the gate resolves, and no JudgedAtWorkspace", descriptor.Name, descriptor.Module)
		case located && descriptor.JudgedAtWorkspace != "":
			t.Errorf("%s declares an input the gate resolves and says it is judged at the workspace", descriptor.Name)
		case !gated && descriptor.JudgedAtWorkspace != "":
			t.Errorf("%s is judged at the workspace and gated by nothing", descriptor.Name)
		}
	}
}

// aboveTheCollections are the operations carrying an option a collection may leave out that act
// above the collections - a workspace's or a hub's types, a person's approvals and delegations
// across hubs, the sprints running anywhere, a plan's estimates over its collections. The gate
// judges them at their hub or the workspace (choice 196's proposal, for the owner).
var aboveTheCollections = map[string]bool{
	"ListEntryTypes": true, "CreateEntryType": true, "ChangeEntryType": true, "DeleteEntryType": true,
	"CopyEntryTypeHere": true, "SetEntryTypeForm": true, "ListMyApprovals": true,
	"SetApprovalDelegation": true, "ReadApprovalDelegation": true, "EndApprovalDelegation": true,
	"ListMyRunningSprints": true, "ReadEstimatesVsActuals": true,
}

// An option a collection may leave out is judged at a collection, so whatever carries it names one -
// never a hub alone - unless it is named above as an act above the collections.
func TestEveryOptionOfACollectionIsLocatedAtACollection(t *testing.T) {
	above := map[string]bool{}
	for _, descriptor := range usecases.Descriptors() {
		_, collection := settingservice.GateFields(descriptor.Module)
		refs := []modulemodel.OptionRef{descriptor.Option}
		for _, field := range descriptor.Input {
			refs = append(refs, field.Option)
		}
		for _, ref := range refs {
			option, known := modulemodel.LookupOption(ref)
			if !known || !option.Collection {
				continue
			}
			located := declares(descriptor, collection)
			switch {
			case !located && !aboveTheCollections[descriptor.Name]:
				t.Errorf("%s carries %s, which a collection may leave out, and names no collection", descriptor.Name, ref)
			case located && aboveTheCollections[descriptor.Name]:
				t.Errorf("%s names a collection and is listed as an act above the collections", descriptor.Name)
			case !located:
				above[descriptor.Name] = true
			}
		}
	}
	for name := range aboveTheCollections {
		if !above[name] {
			t.Errorf("%s is listed as an act above the collections and carries no such option", name)
		}
	}
}

// Every option of the catalogue gates something; an option nothing asks for is a switch that does
// nothing. Every act approved is asked by admission (application §3.6); Sessions is held by the
// client alone, as known-traps.md records (§3.7).
func TestEveryOptionGatesAnOperationOrAField(t *testing.T) {
	gating := map[modulemodel.OptionRef]bool{modulemodel.ApproveEveryAct: true, modulemodel.WhiteboardSessions: true}
	for _, descriptor := range usecases.Descriptors() {
		gating[descriptor.Option] = true
		for _, field := range descriptor.Input {
			gating[field.Option] = true
		}
	}
	for _, option := range modulemodel.Options() {
		if !gating[option.Ref()] {
			t.Errorf("%s gates no operation and no field", option.Ref())
		}
	}
}

// P-03 (contract §7.4): exporting a page, a whiteboard, time records or a hub's objects is the
// base's - no product and no option refuses the export, which keeps its permissions. An input of it
// may still be an option's, as the costs of time records are Rates and budgets'.
func TestTheExportsNeedNoProduct(t *testing.T) {
	want := map[string]bool{"ExportPage": true, "ExportWhiteboard": true, "ExportTimeRecords": true, "ExportCis": true}
	for _, descriptor := range usecases.Descriptors() {
		if !want[descriptor.Name] {
			continue
		}
		delete(want, descriptor.Name)
		if descriptor.Module != "" || !descriptor.Option.IsZero() {
			t.Errorf("%s is refused by %s %v, want neither", descriptor.Name, descriptor.Module, descriptor.Option)
		}
	}
	if len(want) != 0 {
		t.Errorf("not in the catalogue: %v", want)
	}
}
