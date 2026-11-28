// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// operationCall is one operation a drop handed on, and whether a transaction ran around it.
type operationCall struct {
	name string
	in   usecase.Input
}

// dropOperations is the registry as the drop sees it: it keeps every call and answers the entry.
type dropOperations struct {
	calls []operationCall
	err   map[string]error
}

func (o *dropOperations) Invoke(_ context.Context, name string, _ appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	o.calls = append(o.calls, operationCall{name: name, in: in})
	if err := o.err[name]; err != nil {
		return nil, err
	}
	return usecase.Output{"id": in["item_id"]}, nil
}

// dropFields defines custom fields by key, the same in every collection.
type dropFields map[string]domain.CustomFieldKind

func (f dropFields) FindInScope(_ context.Context, _ shared.ID, key string) (domain.CustomFieldDefinition, error) {
	kind, defined := f[key]
	if !defined {
		return domain.CustomFieldDefinition{}, shared.ErrNotFound
	}
	return domain.CustomFieldDefinition{Key: key, Kind: kind}, nil
}

func dropHarness() (*partHarness, *dropOperations, DropItemOnGroup) {
	h := newPartHarness()
	story := h.items.stored[storyTaskID]
	story.CustomFields = map[string]any{"areas": []any{"web", "api"}}
	h.items.stored[storyTaskID] = story
	ops := &dropOperations{}
	return h, ops, DropItemOnGroup{
		Items: h.items, Containers: h.containers, Fields: dropFields{
			"phase": domain.CustomFieldSelect, "areas": domain.CustomFieldMultiSelect, "points": domain.CustomFieldNumber,
		},
		Operations: ops, Authorizer: h.authorizer, Audit: h.audit, UnitOfWork: h.uow, Clock: clock.Fixed(now),
	}
}

// contract §6.1, D-15 through the use case: each grouping's drop reaches the entry's own
// operation with its input, READ asked first, and the entry answered as GetWorkItem reads it.
func TestADropOnAGroupHandsTheWriteToTheEntrysOwnOperation(t *testing.T) {
	text := func(value string) *string { return &value }
	story := storyTaskID.String()
	cases := []struct {
		name     string
		item     shared.ID
		field    string
		from, to *string
		zone     string
		want     []operationCall
	}{
		{"done completes", storyTaskID, view.FieldIsCompleted, text("false"), text("true"), "",
			[]operationCall{{CompleteWorkItemName, usecase.Input{"item_id": story, "expected_version": 4}}}},
		{"no one unassigns", storyTaskID, view.FieldAssigneeID, text(accountID.String()), nil, "",
			[]operationCall{{UnassignWorkItemName, usecase.Input{"item_id": story, "expected_version": 4}}}},
		{"a person assigns", storyTaskID, view.FieldAssigneeID, nil, text(accountID.String()), "",
			[]operationCall{{AssignWorkItemName, usecase.Input{"item_id": story, "account_id": accountID.String(), "expected_version": 4}}}},
		{"a label adds the target and removes the source", storyTaskID, view.FieldLabels, text("red"), text("blue"), "",
			[]operationCall{
				{AddLabelName, usecase.Input{"item_id": story, "label_id": "blue"}},
				{RemoveLabelName, usecase.Input{"item_id": story, "label_id": "red"}},
			}},
		{"today in the reader's zone", storyTaskID, view.FieldDueBucket, nil, text(view.DueToday), "Europe/Berlin",
			[]operationCall{{SetDueDateName, usecase.Input{
				"item_id": story, "due_at": "2026-08-16T22:00:00Z", "due_date_only": true,
				"due_time_zone": "Europe/Berlin", "expected_version": 4,
			}}}},
		{"this week is its Friday", storyTaskID, view.FieldDueBucket, nil, text(view.DueThisWeek), "",
			[]operationCall{{SetDueDateName, usecase.Input{
				"item_id": story, "due_at": "2026-08-21T00:00:00Z", "due_date_only": true, "expected_version": 4,
			}}}},
		{"no date clears", storyTaskID, view.FieldDueBucket, text(view.DueToday), nil, "",
			[]operationCall{{ClearDueDateName, usecase.Input{"item_id": story, "expected_version": 4}}}},
		{"a choice sets it", storyTaskID, "custom_fields.phase", nil, text("final"), "",
			[]operationCall{{SetCustomFieldName, usecase.Input{"item_id": story, "key": "phase", "value": "final", "expected_version": 4}}}},
		{"several choices move one option", storyTaskID, "custom_fields.areas", text("web"), text("ops"), "",
			[]operationCall{{SetCustomFieldName, usecase.Input{"item_id": story, "key": "areas", "value": []any{"api", "ops"}, "expected_version": 4}}}},
		{"the last choice taken off clears it", storyTaskID, "custom_fields.phase", text("draft"), nil, "",
			[]operationCall{{SetCustomFieldName, usecase.Input{"item_id": story, "key": "phase", "value": nil, "expected_version": 4}}}},
		{"a parent of the collection moves it", awayTaskID, view.FieldParent, nil, text(otherEpicID.String()), "",
			[]operationCall{{MoveWorkItemName, usecase.Input{"item_id": awayTaskID.String(), "target_parent_id": otherEpicID.String(), "expected_version": 4}}}},
		{"a parent elsewhere sets the parent in another place", awayTaskID, view.FieldParent, nil, text(epicID.String()), "",
			[]operationCall{{SetEntryPartOfName, usecase.Input{"item_id": awayTaskID.String(), "parent_id": epicID.String(), "expected_version": 4}}}},
		{"without a parent moves a child to the top", storyTaskID, view.FieldParent, text(epicID.String()), nil, "",
			[]operationCall{{MoveWorkItemName, usecase.Input{
				"item_id": story, "target_parent_id": nil, "target_collection_id": collectionID.String(), "expected_version": 4,
			}}}},
		{"a type sets it", storyTaskID, view.FieldEntryType, text("task"), text("bug"), "",
			[]operationCall{{SetItemEntryTypeName, usecase.Input{"item_id": story, "entry_type": "bug", "expected_version": 4}}}},
		{"its own group writes nothing", storyTaskID, view.FieldLabels, text("red"), text("red"), "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h, ops, drop := dropHarness()
			reader := placementActor()
			reader.TimeZone = tc.zone
			out, err := drop.Execute(context.Background(), reader, GroupDropCommand{
				ItemID: tc.item, Field: tc.field, From: tc.from, To: tc.to, ExpectedVersion: 4,
			})
			if err != nil {
				t.Fatalf("Execute: %v", err)
			}
			want := append(tc.want, operationCall{GetWorkItemName, usecase.Input{"item_id": tc.item.String()}})
			if !reflect.DeepEqual(ops.calls, want) {
				t.Errorf("the drop handed on\n%v\nwant\n%v", ops.calls, want)
			}
			if out["id"] != tc.item.String() {
				t.Errorf("answered %v", out)
			}
			if len(h.authorizer.requests) == 0 || h.authorizer.requests[0].Permission != service.PermissionRead ||
				h.authorizer.requests[0].Action != ItemGroupDropAction {
				t.Errorf("asked %v first, want READ for item.group_drop", h.authorizer.requests)
			}
		})
	}
}

// The label pair runs in one transaction the two operations join, and a failed removal takes the
// added label back with it.
func TestALabelDropRunsItsPairInOneTransaction(t *testing.T) {
	h, ops, drop := dropHarness()
	ops.err = map[string]error{RemoveLabelName: shared.ErrNotFound.WithDetail("labels.not_found")}
	writes := h.uow.writes
	from, to := "red", "blue"
	_, err := drop.Execute(context.Background(), placementActor(), GroupDropCommand{
		ItemID: storyTaskID, Field: view.FieldLabels, From: &from, To: &to,
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("a failed removal answered %v", err)
	}
	if h.uow.writes != writes+1 || !h.uow.rolledBack || len(ops.calls) != 2 {
		t.Errorf("%d transactions, rolled back %v, %d calls; want one, rolled back, two", h.uow.writes-writes, h.uow.rolledBack, len(ops.calls))
	}
}

// A group that takes no drop refuses board.drop_not_writable, hands nothing on and audits the
// refusal as item.group_drop - naming the field, never the group's value (rule 10).
func TestADropOnAGroupThatTakesNoneIsRefusedAndAudited(t *testing.T) {
	text := func(value string) *string { return &value }
	for _, tc := range []struct {
		name, field, recorded string
		to                    *string
	}{
		{"overdue", view.FieldDueBucket, view.FieldDueBucket, text(view.DueOverdue)},
		{"later", view.FieldDueBucket, view.FieldDueBucket, text(view.DueLater)},
		{"not available", view.FieldParent, view.FieldParent, text(view.GroupUnavailable)},
		{"a number field", "custom_fields.points", "custom_fields.*", text("3")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, ops, drop := dropHarness()
			_, err := drop.Execute(context.Background(), placementActor(), GroupDropCommand{
				ItemID: storyTaskID, Field: tc.field, To: tc.to,
			})
			var refused *shared.Error
			if !errors.As(err, &refused) || refused.DetailCode != "board.drop_not_writable" {
				t.Fatalf("answered %v, want board.drop_not_writable", err)
			}
			if len(ops.calls) != 0 {
				t.Errorf("a refused drop handed on %v", ops.calls)
			}
			if len(h.audit.entries) != 1 {
				t.Fatalf("%d audit entries, want 1", len(h.audit.entries))
			}
			entry := h.audit.entries[0]
			if entry.Action != ItemGroupDropAction || entry.Outcome != audit.OutcomeFailed || entry.TargetID != storyTaskID {
				t.Errorf("audited %s %s on %s", entry.Action, entry.Outcome, entry.TargetID)
			}
			if got, _ := entry.Changes["field"].(map[string]any); got["to"] != tc.recorded || len(entry.Changes) != 1 {
				t.Errorf("audited the changes %v, want the field %s alone", entry.Changes, tc.recorded)
			}
		})
	}
}

// A reader the entry's collection refuses READ is refused before anything is decided.
func TestADropAsksReadOnTheEntryFirst(t *testing.T) {
	h, ops, drop := dropHarness()
	h.authorizer.err = shared.ErrForbidden.WithDetail("access.not_permitted")
	to := "true"
	if _, err := drop.Execute(context.Background(), placementActor(), GroupDropCommand{
		ItemID: storyTaskID, Field: view.FieldIsCompleted, To: &to,
	}); !errors.Is(err, shared.ErrForbidden) || len(ops.calls) != 0 {
		t.Errorf("answered %v and handed on %v", err, ops.calls)
	}
}

// readOnly lets READ through and refuses every write, as the authorisation service does for a
// viewer.
type readOnly struct{ *authorizer }

func (r readOnly) Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error {
	if err := r.authorizer.Authorize(ctx, actor, request); err != nil {
		return err
	}
	if request.Permission != service.PermissionRead {
		return shared.ErrForbidden.WithDetail("access.not_permitted")
	}
	return nil
}

// lateCatalogue is the registry handed to the drop before it is built.
type lateCatalogue struct{ registry *usecase.Registry }

func (l *lateCatalogue) Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	return l.registry.Invoke(ctx, name, actor, in)
}

// A reader who may read the entry but not write it passes the drop's READ and is refused by the
// entry's own operation, through the registry, with that operation's own code.
func TestAReaderIsRefusedByTheEntrysOwnOperation(t *testing.T) {
	h, _, drop := dropHarness()
	viewer := readOnly{h.authorizer}
	set := h.set
	set.Writer.Authorizer = viewer
	catalogue := &lateCatalogue{}
	drop.Operations, drop.Authorizer = catalogue, viewer
	registry, err := usecase.NewRegistry(nil, drop.Descriptor(), set.Descriptor())
	if err != nil {
		t.Fatal(err)
	}
	catalogue.registry = registry
	actor := placementActor()
	actor.Scopes = []string{itemsWrite}
	_, err = registry.Invoke(context.Background(), DropOnGroupName, actor, usecase.Input{
		"item_id": awayTaskID.String(), "field": view.FieldParent, "to": epicID.String(),
	})
	if !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("a reader's drop answered %v, want the operation's refusal", err)
	}
	var asked []string
	for _, request := range h.authorizer.requests {
		asked = append(asked, string(request.Permission)+" "+string(request.Action))
	}
	if len(asked) < 2 || asked[0] != string(service.PermissionRead)+" "+string(ItemGroupDropAction) ||
		asked[1] != string(service.PermissionWriteItems)+" "+string(ItemPartOfSetAction) {
		t.Errorf("asked %v, want READ for the drop, then the operation's WRITE_ITEMS", asked)
	}
	if !h.items.stored[awayTaskID].PartOf.IsZero() {
		t.Error("the refused drop wrote the parent")
	}
}
