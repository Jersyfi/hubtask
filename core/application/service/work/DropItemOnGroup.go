// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"log/slog"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	DropOnGroupName = "DropItemOnGroup"

	// ItemGroupDropAction is the audit code of a drop on a group that is refused; a drop that
	// writes is audited by the entry's own operation it hands the write to.
	ItemGroupDropAction audit.Action = "item.group_drop"
)

// EntryOperations runs an entry's own operation by name: the registry, so that the operation asks
// its own permission and writes its own audit, history and event (registry.Invoke).
type EntryOperations interface {
	Invoke(ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error)
}

// ScopedFields finds the custom field a collection sees under a key.
type ScopedFields interface {
	FindInScope(ctx context.Context, collectionID shared.ID, key string) (domain.CustomFieldDefinition, error)
}

// DropItemOnGroup writes the field a board groups by when a card is dropped on a group (concept
// §7.4, contract §6.1, D-15). It asks only READ on the entry; DropWrite decides the write and the
// entry's own operation makes it.
type DropItemOnGroup struct {
	Items      repository.Items
	Containers repository.Containers
	Fields     ScopedFields
	// Weeks answers the calendars the week ends by; unwired, the week is Monday to Friday.
	Weeks      WeekCalendars
	Operations EntryOperations
	Authorizer Authorizer
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
}

// GroupDropCommand is the input: the grouping's field and the groups the card came from and
// lands in, nil for the group without a value.
type GroupDropCommand struct {
	ItemID          shared.ID
	Field           string
	From, To        *string
	ExpectedVersion int
}

// Execute decides the drop and hands it to the entry's own operation; it answers the entry as
// GetWorkItem reads it afterwards.
func (h DropItemOnGroup) Execute(ctx context.Context, actor appshared.ActorContext, cmd GroupDropCommand) (usecase.Output, error) {
	if cmd.ItemID.IsZero() {
		return nil, itemIDRequired()
	}
	item, collection, err := readItemScope(ctx, h.UnitOfWork, h.Items, h.Containers, actor, cmd.ItemID)
	if err != nil {
		return nil, err
	}
	if err := h.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRead, Path: containerPath(collection), Action: ItemGroupDropAction,
		TokenScope: itemsWrite, TargetType: itemTarget, TargetID: item.ID, On: reading(item),
	}); err != nil {
		return nil, err
	}

	var (
		grouping view.DropGrouping
		week     = view.WorkingWeek{Start: view.WeekStartOf(actor.WeekStart)}
	)
	if err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		grouping, err = h.groupingOf(ctx, item, cmd)
		if err != nil || cmd.Field != view.FieldDueBucket || h.Weeks == nil {
			return err
		}
		own, workspace, err := h.Weeks.Week(ctx, hubOfAnchor(collection))
		week.Calendars = []calendar.BusinessCalendar{own, workspace}
		return err
	}); err != nil {
		return nil, err
	}
	location := actorLocation(actor)
	local := h.Clock.Now().In(location)
	today := calendar.Date{Year: local.Year(), Month: local.Month(), Day: local.Day()}
	change, err := view.DropWrite(grouping, cmd.From, cmd.To, week, today)
	if err != nil {
		h.recordRefusal(ctx, actor, item.ID, cmd.Field)
		return nil, err
	}
	if err := h.dispatch(ctx, actor, item, change, location, cmd.ExpectedVersion); err != nil {
		return nil, err
	}
	return h.Operations.Invoke(ctx, GetWorkItemName, actor, usecase.Input{"item_id": item.ID.String()})
}

// groupingOf reads what DropWrite needs beyond the field: a custom field's kind and what a
// MULTI_SELECT holds, and where a parent dropped on lies. A parent the reader cannot find is
// handed on as one in another place, whose own operation answers it not found.
func (h DropItemOnGroup) groupingOf(ctx context.Context, item domain.WorkItem, cmd GroupDropCommand) (view.DropGrouping, error) {
	grouping := view.DropGrouping{Field: cmd.Field, TreeParent: !item.ParentID.IsZero()}
	if key, custom := view.CustomField(cmd.Field); custom && h.Fields != nil {
		definition, err := h.Fields.FindInScope(ctx, item.CollectionID, key)
		switch {
		case errors.Is(err, shared.ErrNotFound):
			return grouping, nil
		case err != nil:
			return grouping, err
		}
		grouping.Kind = definition.Kind
		grouping.Held = heldOptions(item.CustomFields[key])
	}
	if cmd.Field == view.FieldParent && cmd.To != nil && *cmd.To != view.GroupUnavailable {
		// A group that is no identifier is handed on as well, and the operation refuses it.
		parentID, err := shared.ParseID(*cmd.To)
		if err != nil {
			return grouping, nil
		}
		parent, err := h.Items.Find(ctx, parentID)
		switch {
		case errors.Is(err, shared.ErrNotFound):
		case err != nil:
			return grouping, err
		default:
			grouping.Local = parent.CollectionID == item.CollectionID
		}
	}
	return grouping, nil
}

// dispatch hands the change to the entry's own operation; the label pair runs in one transaction,
// which the operations join.
func (h DropItemOnGroup) dispatch(
	ctx context.Context, actor appshared.ActorContext, item domain.WorkItem, change view.DropChange,
	location *time.Location, version int,
) error {
	id := item.ID.String()
	versioned := func(in usecase.Input) usecase.Input {
		if version > 0 {
			in["expected_version"] = version
		}
		return in
	}
	invoke := func(ctx context.Context, name string, in usecase.Input) error {
		_, err := h.Operations.Invoke(ctx, name, actor, in)
		return err
	}
	switch change.Kind {
	case view.DropComplete:
		return invoke(ctx, CompleteWorkItemName, versioned(usecase.Input{"item_id": id}))
	case view.DropReopen:
		return invoke(ctx, ReopenWorkItemName, versioned(usecase.Input{"item_id": id}))
	case view.DropAssign:
		return invoke(ctx, AssignWorkItemName, versioned(usecase.Input{"item_id": id, "account_id": change.Target}))
	case view.DropUnassign:
		return invoke(ctx, UnassignWorkItemName, versioned(usecase.Input{"item_id": id}))
	case view.DropLabels:
		return h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			if change.Add != "" {
				if err := invoke(ctx, AddLabelName, usecase.Input{"item_id": id, "label_id": change.Add}); err != nil {
					return err
				}
			}
			if change.Remove != "" {
				return invoke(ctx, RemoveLabelName, usecase.Input{"item_id": id, "label_id": change.Remove})
			}
			return nil
		})
	case view.DropDue:
		in := usecase.Input{
			"item_id": id, "due_date_only": true,
			"due_at": time.Date(change.Due.Year, change.Due.Month, change.Due.Day, 0, 0, 0, 0, location).
				UTC().Format(time.RFC3339),
		}
		if location != time.UTC {
			in["due_time_zone"] = location.String()
		}
		return invoke(ctx, SetDueDateName, versioned(in))
	case view.DropClearDue:
		return invoke(ctx, ClearDueDateName, versioned(usecase.Input{"item_id": id}))
	case view.DropField:
		return invoke(ctx, SetCustomFieldName, versioned(usecase.Input{"item_id": id, "key": change.Key, "value": fieldValue(change.Value)}))
	case view.DropMove:
		in := usecase.Input{"item_id": id, "target_parent_id": nil, "target_collection_id": item.CollectionID.String()}
		if change.Target != "" {
			in = usecase.Input{"item_id": id, "target_parent_id": change.Target}
		}
		return invoke(ctx, MoveWorkItemName, versioned(in))
	case view.DropPartOf:
		return invoke(ctx, SetEntryPartOfName, versioned(usecase.Input{"item_id": id, "parent_id": change.Target}))
	case view.DropClearPartOf:
		return invoke(ctx, ClearEntryPartOfName, versioned(usecase.Input{"item_id": id}))
	case view.DropEntryType:
		return invoke(ctx, SetItemEntryTypeName, versioned(usecase.Input{"item_id": id, "entry_type": change.Target}))
	}
	return nil
}

// recordRefusal writes the FAILED entry of a drop the group takes none of, in a transaction of
// its own: the refusal stands whether or not the entry could be written. Only the field is
// recorded; a group may be an option's text (rule 10).
func (h DropItemOnGroup) recordRefusal(ctx context.Context, actor appshared.ActorContext, itemID shared.ID, field string) {
	if _, custom := view.CustomField(field); custom {
		field = view.CustomFieldPrefix + "*"
	}
	entry := audit.Entry{
		TenantID: actor.TenantID, OccurredAt: h.Clock.Now(), Action: ItemGroupDropAction,
		Outcome: audit.OutcomeFailed, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: itemTarget, TargetID: itemID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(audit.Change{Field: "field", Classification: audit.Open, To: field}),
	}
	if err := h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return h.Audit.Append(ctx, entry)
	}); err != nil {
		slog.ErrorContext(ctx, "recording a refused drop failed", slog.String("error", err.Error()))
	}
}

// heldOptions reads a MULTI_SELECT value as stored: a list of options.
func heldOptions(value any) []string {
	switch held := value.(type) {
	case []string:
		return held
	case []any:
		options := make([]string, 0, len(held))
		for _, option := range held {
			if text, ok := option.(string); ok {
				options = append(options, text)
			}
		}
		return options
	}
	return nil
}

// fieldValue is a choice field's value as SetCustomField reads it: a list as []any, and an empty
// list as null, which clears the field.
func fieldValue(value any) any {
	options, listed := value.([]string)
	if !listed {
		return value
	}
	if len(options) == 0 {
		return nil
	}
	values := make([]any, len(options))
	for i, option := range options {
		values[i] = option
	}
	return values
}

// Descriptor is the catalogue entry.
func (h DropItemOnGroup) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       DropOnGroupName,
		Permission: service.PermissionRead,
		Summary: "Drops an entry onto a group of a board grouped by a field, and writes that field " +
			"through the entry's own operation: done completes or reopens, a person assigns, a label " +
			"or an option adds the target's and removes the source's, Today and This week set the due " +
			"date, a choice sets it, a parent re-parents, a type sets the type. A group that takes no " +
			"drop - Overdue, Later, Not available, a field no drop writes - is refused.",
		SideEffects: "What the entry's own operation writes: the entry, its event, history, audit and " +
			"the change for offline clients. A refusal of the group writes an audit entry.",
		TokenScope: itemsWrite,
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The entry dropped."},
			{
				Name: "field", Kind: usecase.KindString, Required: true,
				Description: "The grouping's field: is_completed, assignee_id, labels, due_bucket, " +
					"custom_fields.<key>, parent or entry_type.",
			},
			{Name: "from", Kind: usecase.KindString, Description: "The group it came from; labels and several choices remove it."},
			{Name: "to", Kind: usecase.KindString, Description: "The group it lands in; omitted or null for the group without a value."},
			{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read, for optimistic locking."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemGroupDropAction, TargetType: itemTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "the entry's own operation the drop hands its write to writes the entry's history itself.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h DropItemOnGroup) invoke(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	itemID, err := in.ID("item_id")
	if err != nil {
		return nil, err
	}
	return h.Execute(ctx, actor, GroupDropCommand{
		ItemID: itemID, Field: in.String("field"), From: in.OptionalString("from"), To: in.OptionalString("to"),
		ExpectedVersion: in.Int("expected_version"),
	})
}
