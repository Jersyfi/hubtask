// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// The entries' level and parent-in-another-place doors declare what every channel needs: the
// permission, the token scope, the audit action, the history verb and the required inputs.
func TestTheLevelAndPartOfDescriptorsDeclareWhatEveryChannelNeeds(t *testing.T) {
	for _, tc := range []struct {
		descriptor usecase.Descriptor
		name       string
		permission service.Permission
		scope      string
		action     string
		verb       activity.Verb
		readOnly   bool
		required   []string
	}{
		{ChangeEntryLevel{}.Descriptor(), ChangeEntryLevelName, service.PermissionWriteItems, itemsWrite, string(ItemLevelChangedAction), activity.ItemLevelChanged, false, []string{"item_id", "level"}},
		{SetEntryPartOf{}.Descriptor(), SetEntryPartOfName, service.PermissionWriteItems, itemsWrite, string(ItemPartOfSetAction), activity.ItemPartOfSet, false, []string{"item_id", "parent_id"}},
		{ClearEntryPartOf{}.Descriptor(), ClearEntryPartOfName, service.PermissionWriteItems, itemsWrite, string(ItemPartOfClearedAction), activity.ItemPartOfCleared, false, []string{"item_id"}},
		{ListEntryParts{}.Descriptor(), ListEntryPartsName, service.PermissionRead, itemsRead, string(ItemReadAction), "", true, []string{"item_id"}},
	} {
		d := tc.descriptor
		if d.Name != tc.name || d.Permission != tc.permission || d.TokenScope != tc.scope || d.ReadOnly != tc.readOnly {
			t.Errorf("%s: name %q, permission %q, scope %q, read-only %v", tc.name, d.Name, d.Permission, d.TokenScope, d.ReadOnly)
		}
		if string(d.Audit.Action) != tc.action || d.Audit.Required == tc.readOnly || d.Activity.Verb != tc.verb || d.Handler == nil {
			t.Errorf("%s: audit %+v, activity %+v", tc.name, d.Audit, d.Activity)
		}
		var required []string
		for _, f := range d.Input {
			if f.Required {
				required = append(required, f.Name)
			}
		}
		if len(required) != len(tc.required) {
			t.Errorf("%s: required %v, want %v", tc.name, required, tc.required)
			continue
		}
		for i := range required {
			if required[i] != tc.required[i] {
				t.Errorf("%s: required %v, want %v", tc.name, required, tc.required)
			}
		}
	}
}

// UC-WRK-47: the change-level door reads its fields and answers the entry at its new level.
func TestTheChangeLevelDoorMovesTheEntry(t *testing.T) {
	h := newLevelHarness()
	handler := h.handler.Descriptor().Handler
	out, err := handler.Invoke(context.Background(), placementActor(), usecase.Input{
		"item_id": targetTaskID.String(), "level": "epic", "expected_version": float64(1),
	})
	if err != nil {
		t.Fatal(err)
	}
	if out["level"] != "epic" || h.items.stored[targetTaskID].Level != "epic" {
		t.Errorf("answered level %v, stored %q", out["level"], h.items.stored[targetTaskID].Level)
	}
	if _, err := handler.Invoke(context.Background(), placementActor(), usecase.Input{"item_id": "nope", "level": "story"}); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("a malformed id: %v", err)
	}
}

// UC-WRK-48 check 1 through the doors: the set answers the entry with its parent as the caller sees
// it, the clear answers it without, and each refuses a malformed identifier.
func TestThePartOfDoorsSetAndClearTheParent(t *testing.T) {
	h := newPartHarness()
	ctx := context.Background()
	set := h.set.Descriptor().Handler
	out, err := set.Invoke(ctx, actor(), usecase.Input{"item_id": awayTaskID.String(), "parent_id": epicID.String()})
	if err != nil {
		t.Fatal(err)
	}
	ref, _ := out["part_of"].(usecase.Output)
	if ref["available"] != true || ref["id"] != epicID.String() || ref["collection_id"] != collectionID.String() || ref["hub_id"] != hubID.String() {
		t.Errorf("the parent answered as %v", out["part_of"])
	}
	if h.items.stored[awayTaskID].PartOf != epicID {
		t.Error("the parent was not written")
	}
	for _, in := range []usecase.Input{
		{"item_id": "nope", "parent_id": epicID.String()},
		{"item_id": awayTaskID.String(), "parent_id": "nope"},
	} {
		if _, err := set.Invoke(ctx, actor(), in); !errors.Is(err, shared.ErrValidation) {
			t.Errorf("%v: %v", in, err)
		}
	}

	// Unwired, the answer is the entry alone.
	unwired := h.set
	unwired.Writer.Reading = PartsReading{}
	if out, err := unwired.Descriptor().Handler.Invoke(ctx, actor(), usecase.Input{
		"item_id": awayTaskID.String(), "parent_id": epicID.String(),
	}); err != nil || out["part_of"] != nil {
		t.Errorf("an unwired reading answered %v, %v", out["part_of"], err)
	}

	clearing := h.clear.Descriptor().Handler
	if _, err := clearing.Invoke(ctx, actor(), usecase.Input{"item_id": "nope"}); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("a malformed id: %v", err)
	}
	out, err = clearing.Invoke(ctx, actor(), usecase.Input{"item_id": awayTaskID.String(), "expected_version": float64(2)})
	if err != nil {
		t.Fatal(err)
	}
	if out["version"] != 3 || !h.items.stored[awayTaskID].PartOf.IsZero() {
		t.Errorf("the clear answered %v, stored part of %v", out["version"], h.items.stored[awayTaskID].PartOf)
	}
	if _, err := h.clear.Execute(ctx, actor(), ClearEntryPartOfCommand{ItemID: awayTaskID, ExpectedVersion: 1}); !answeredCode(err, "items.version_conflict") {
		t.Errorf("a stale version: %v", err)
	}
	if _, err := h.clear.Execute(ctx, actor(), ClearEntryPartOfCommand{}); err == nil {
		t.Error("a clear without an entry went through")
	}
}

// UC-WRK-48 checks 2 and 3 through the parts list: the parts of the collections the reader may
// read, each with the parent and its own progress; a part of the hidden collection is left out.
func TestThePartsListShowsOnlyReadableParts(t *testing.T) {
	h := newPartHarness()
	ctx := context.Background()
	for _, id := range []shared.ID{awayTaskID, awayDoneID, hiddenTaskID} {
		part := h.items.stored[id]
		part.PartOf = epicID
		h.items.stored[id] = part
	}
	list := ListEntryParts{
		Items: h.items, Containers: h.containers, Authorizer: h.authorizer, Reading: h.reading, UnitOfWork: h.uow,
	}
	out, err := list.Descriptor().Handler.Invoke(ctx, actor(), usecase.Input{"item_id": epicID.String(), "size": float64(10)})
	if err != nil {
		t.Fatal(err)
	}
	rows := out["data"].([]usecase.Output)
	if len(rows) != 2 {
		t.Fatalf("%d parts listed, want the two of the readable collection", len(rows))
	}
	for _, row := range rows {
		if row["id"] == hiddenTaskID.String() {
			t.Error("a part of the hidden collection is listed")
		}
		if ref := row["part_of"].(usecase.Output); ref["id"] != epicID.String() {
			t.Errorf("a part's parent: %v", ref)
		}
		if progress := row["progress"].(map[string]any); progress["total"] != 0 {
			t.Errorf("a part without children counts %v", progress)
		}
	}
	if page := out["page"].(map[string]any); page["has_more"] != false {
		t.Errorf("the page: %v", page)
	}
	if _, _, _, err := list.Execute(ctx, actor(), ListEntryPartsQuery{}); err == nil {
		t.Error("a list without an entry went through")
	}
	if _, err := list.Descriptor().Handler.Invoke(ctx, actor(), usecase.Input{"item_id": "nope"}); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("a malformed id: %v", err)
	}
}

// An entry's answer carries its parent in another place and its progress, both as the reader may
// see them; an unwired reading adds neither.
func TestAnEntrysAnswerCarriesItsParentAndProgress(t *testing.T) {
	h := newPartHarness()
	ctx := context.Background()
	for _, id := range []shared.ID{awayTaskID, awayDoneID, hiddenTaskID} {
		part := h.items.stored[id]
		part.PartOf = epicID
		h.items.stored[id] = part
	}
	epic := h.items.stored[epicID]
	out, err := h.reading.decorate(ctx, actor(), ItemOutput(epic), epic)
	if err != nil {
		t.Fatal(err)
	}
	if progress := out["progress"].(map[string]any); progress["done"] != 1 || progress["total"] != 3 {
		t.Errorf("the epic's progress: %v", progress)
	}
	if _, has := out["part_of"]; has {
		t.Error("an entry without a parent in another place answers one")
	}
	part := h.items.stored[awayTaskID]
	out, err = h.reading.decorate(ctx, actor(), ItemOutput(part), part)
	if err != nil {
		t.Fatal(err)
	}
	if ref := out["part_of"].(usecase.Output); ref["id"] != epicID.String() {
		t.Errorf("the part's parent: %v", ref)
	}
	if out, _ := (PartsReading{}).decorate(ctx, actor(), ItemOutput(part), part); out["part_of"] != nil || out["progress"] != nil {
		t.Errorf("an unwired reading decorated %v", out)
	}
}

// UC-WRK-48: a create naming a parent in another place writes it in the same transaction and
// records the parent's collection beside it; a parent ranking no higher, a tree parent beside it,
// a trashed parent or an unwired writer is refused.
func TestACreateNamesAParentInAnotherPlace(t *testing.T) {
	newCreate := func(h *partHarness) CreateWorkItem {
		return CreateWorkItem{
			Items: h.items, Containers: h.containers, Profiles: &profiles{rows: systemProfiles()},
			Gate: h.writer.Gate, Authorizer: h.authorizer, Ownership: h.authorizer,
			Events: h.events, Changes: h.changes, Audit: h.audit,
			Activity: ActivityJournal{Entries: h.history, IDs: &ids{}}, UnitOfWork: h.uow,
			Clock: h.writer.Clock, IDs: &ids{}, HLC: &hlcSource{}, PartOf: h.set.Writer,
		}
	}
	h := newPartHarness()
	ctx := context.Background()
	created, _, err := newCreate(h).Execute(ctx, actor(), CreateWorkItemCommand{
		Type: domain.ItemTask, CollectionID: awayID, Title: "Part", PartOfID: epicID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.PartOf != epicID || h.items.stored[created.ID].PartOf != epicID || created.Version != 2 {
		t.Fatalf("created part of %v at version %d", created.PartOf, created.Version)
	}
	last := h.changes.recorded[len(h.changes.recorded)-1]
	if last.EntityID != created.ID || last.Payload[PartOfCollectionKey] != collectionID.String() {
		t.Errorf("the create's change: %+v", last.Payload)
	}

	for _, tc := range []struct {
		name string
		edit func(*CreateWorkItem)
		cmd  CreateWorkItemCommand
		want string
	}{
		{"with a tree parent beside it", nil, CreateWorkItemCommand{ParentID: epicID}, "items.parent_has_part_of"},
		{"a trashed parent", nil, CreateWorkItemCommand{PartOfID: trashedEpicID}, "items.parent_trashed"},
		{"a parent that ranks no higher", nil, CreateWorkItemCommand{PartOfID: storyTaskID}, "links.part_of_level"},
		{"before the release", func(c *CreateWorkItem) {
			c.PartOf.Gate.Release = LadderGate{Floor: ladderFloor{}, GateMigration: 451}
		}, CreateWorkItemCommand{PartOfID: epicID}, "levels.release_incomplete"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newPartHarness()
			create := newCreate(h)
			if tc.edit != nil {
				tc.edit(&create)
			}
			cmd := tc.cmd
			cmd.Type, cmd.CollectionID, cmd.Title = domain.ItemTask, awayID, "Part"
			if cmd.PartOfID.IsZero() {
				cmd.PartOfID = epicID
			}
			before := len(h.items.stored)
			if _, _, err := create.Execute(ctx, actor(), cmd); !answeredCode(err, tc.want) {
				t.Fatalf("answered %v, want %s", err, tc.want)
			}
			if len(h.items.stored) != before && tc.want != "links.part_of_level" {
				t.Error("a refused create wrote an entry")
			}
		})
	}
	unwired := newCreate(newPartHarness())
	unwired.PartOf = PartOfWriter{}
	if _, _, err := unwired.Execute(ctx, actor(), CreateWorkItemCommand{
		Type: domain.ItemTask, CollectionID: awayID, Title: "Part", PartOfID: epicID,
	}); !errors.Is(err, shared.ErrInternal) {
		t.Errorf("an unwired writer: %v", err)
	}
}

func answeredCode(err error, code string) bool {
	refusal := shared.AsError(err)
	return refusal != nil && refusal.DetailCode == code
}
