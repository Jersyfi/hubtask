// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"

	metarepo "github.com/Jersyfi/hubtask/core/application/repository/meta"
	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	SetEntryPartOfName   = "SetEntryPartOf"
	ClearEntryPartOfName = "ClearEntryPartOf"
	ListEntryPartsName   = "ListEntryParts"

	// ItemPartOfSetAction and ItemPartOfClearedAction are the audit codes of an entry given, or
	// relieved of, a parent in another place. Stable (audit.md §2).
	ItemPartOfSetAction     audit.Action = "item.part_of_set"
	ItemPartOfClearedAction audit.Action = "item.part_of_cleared"
)

// PartOfWriter is what setting and clearing a parent in another place share (UC-WRK-48).
type PartOfWriter struct {
	Items      repository.Items
	Parts      repository.ItemParts
	Containers repository.Containers
	Profiles   metarepo.CapabilityProfiles
	// Gate carries the structure resolver the rank is read through, and the release gate.
	Gate       EntryGate
	Authorizer Authorizer
	// Permits answers whether the writer may read the parent, without writing a refusal: an
	// unreadable parent is not found, as a missing one is (T-04).
	Permits    Permitting
	Reading    PartsReading
	Events     outbox.Events
	Changes    changelog.ChangeLog
	Audit      audit.Sink
	Activity   ActivityJournal
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	HLC        clock.HLCSource
}

// SetEntryPartOf gives an entry a parent in another collection (D-10). The same parent again
// writes nothing. A base function: no module gate.
type SetEntryPartOf struct{ Writer PartOfWriter }

// SetEntryPartOfCommand is the input, typed.
type SetEntryPartOfCommand struct {
	ItemID          shared.ID
	ParentID        shared.ID
	ExpectedVersion int
}

// Execute sets the parent and returns the entry.
func (h SetEntryPartOf) Execute(ctx context.Context, actor appshared.ActorContext, cmd SetEntryPartOfCommand) (domain.WorkItem, error) {
	w := h.Writer
	if cmd.ItemID.IsZero() {
		return domain.WorkItem{}, itemIDRequired()
	}
	if cmd.ParentID.IsZero() {
		return domain.WorkItem{}, shared.ErrValidation.WithDetail("usecase.field_required").
			WithFields(shared.FieldError{Path: "/parent_id", Code: "usecase.field_required"})
	}
	item, collection, err := readItemScope(ctx, w.UnitOfWork, w.Items, w.Containers, actor, cmd.ItemID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := w.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionWriteItems, Path: containerPath(collection),
		Action: ItemPartOfSetAction, TokenScope: itemsWrite, TargetType: itemTarget,
		TargetID: item.ID, On: changing(item),
	}); err != nil {
		return domain.WorkItem{}, err
	}
	// The parent's readability before any other question about it, so no rank or loop is learnt
	// of an entry the writer cannot see.
	parent, parentCollection, err := w.readableParent(ctx, actor, cmd.ParentID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if parent.DeletedAt != nil {
		return domain.WorkItem{}, shared.ErrConflict.WithDetail("items.parent_trashed").
			WithFields(shared.FieldError{Path: "/parent_id", Code: "items.parent_trashed"})
	}
	// Before the floor an older binary's move could break the row's CHECK.
	if err := w.Gate.Release.requireRelease(ctx); err != nil {
		return domain.WorkItem{}, err
	}

	var changed domain.WorkItem
	err = w.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := w.Parts.Lock(ctx, cmd.ItemID); err != nil {
			return err
		}
		current, err := findItem(ctx, w.Items, cmd.ItemID)
		if err != nil {
			return err
		}
		if err := current.EnsureEditable(); err != nil {
			return err
		}
		if cmd.ExpectedVersion != 0 && cmd.ExpectedVersion != current.Version {
			return shared.ErrVersionConflict.WithDetail("items.version_conflict")
		}
		if current.PartOf == parent.ID {
			changed = current
			return nil
		}
		chain, ended, err := w.Parts.Chain(ctx, parent.ID)
		if err != nil {
			return err
		}
		hierarchy, err := Ladders{Profiles: w.Profiles, Structure: w.Gate.Structure}.For(ctx, collection)
		if err != nil {
			return err
		}
		if err := hierarchy.PartOfAllowed(current, parent, chain, ended); err != nil {
			return err
		}
		next := current
		next.PartOf = parent.ID
		changed, err = w.write(ctx, actor, current, next, parentCollection.ID)
		return err
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return changed, nil
}

// readableParent reads the parent and its collection, and answers not found where the caller may
// not read it.
func (w PartOfWriter) readableParent(
	ctx context.Context, actor appshared.ActorContext, parentID shared.ID,
) (domain.WorkItem, domain.Container, error) {
	parent, collection, err := readItemScope(ctx, w.UnitOfWork, w.Items, w.Containers, actor, parentID)
	if errors.Is(err, shared.ErrNotFound) {
		return domain.WorkItem{}, domain.Container{}, appshared.ItemNotFound(parentID)
	}
	if err != nil {
		return domain.WorkItem{}, domain.Container{}, err
	}
	sees, err := w.Permits.Permits(ctx, actor, access.Request{
		Permission: service.PermissionRead, Path: containerPath(collection),
		Action: ItemReadAction, TokenScope: itemsRead, TargetType: itemTarget,
		TargetID: parent.ID, On: reading(parent),
	})
	if err != nil {
		return domain.WorkItem{}, domain.Container{}, err
	}
	if !sees {
		return domain.WorkItem{}, domain.Container{}, appshared.ItemNotFound(parentID)
	}
	return parent, collection, nil
}

// write stores the parent in another place and records what the change owes, in the caller's
// transaction: the event, the change record, the history and the audit entry.
func (w PartOfWriter) write(
	ctx context.Context, actor appshared.ActorContext, current, next domain.WorkItem, parentCollection shared.ID,
) (domain.WorkItem, error) {
	now := w.Clock.Now()
	next.UpdatedAt = now
	if err := w.Parts.SetPartOf(ctx, next, current.Version); err != nil {
		return domain.WorkItem{}, err
	}
	next.Version = current.Version + 1
	from, to := idOrNil(current.PartOf), idOrNil(next.PartOf)
	verb, action := activity.ItemPartOfSet, ItemPartOfSetAction
	if next.PartOf.IsZero() {
		verb, action = activity.ItemPartOfCleared, ItemPartOfClearedAction
	}
	announcement, err := event.NewItemUpdated(w.IDs.NewID(), next,
		[]domain.FieldChange{{Field: domain.FieldPartOfID, From: current.PartOf.String(), To: next.PartOf.String()}},
		event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := w.Events.Append(ctx, announcement); err != nil {
		return domain.WorkItem{}, err
	}
	payload := map[string]any{domain.FieldPartOfID: to}
	if !next.PartOf.IsZero() {
		payload[PartOfCollectionKey] = parentCollection.String()
	}
	if err := w.Changes.Record(ctx, changelog.Change{
		TenantID: actor.TenantID, Entity: "item", EntityID: next.ID, Op: changelog.Upsert,
		ContainerID: next.CollectionID, ActorID: actor.AccountID, HLC: w.HLC.Next(),
		Field: domain.FieldPartOfID, Payload: payload,
	}); err != nil {
		return domain.WorkItem{}, err
	}
	// The history names no entry: the parent may be out of a later reader's reach.
	if err := w.Activity.record(ctx, actor, next, verb, map[string]any{}, now); err != nil {
		return domain.WorkItem{}, err
	}
	return next, w.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: now, Action: action,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: itemTarget, TargetID: next.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(audit.Change{Field: domain.FieldPartOfID, Classification: audit.Open, From: from, To: to}),
	})
}

// answer is the entry as a write to its parent in another place answers it: with that parent as
// the writer may see it.
func (w PartOfWriter) answer(ctx context.Context, actor appshared.ActorContext, item domain.WorkItem) (usecase.Output, error) {
	out := ItemOutput(item)
	if !w.Reading.Wired() {
		return out, nil
	}
	refs, err := w.Reading.parentsOf(ctx, actor, []domain.WorkItem{item})
	if err != nil {
		return nil, err
	}
	if ref, ok := refs[item.ID]; ok {
		out["part_of"] = ref
	}
	return out, nil
}

// Descriptor is the catalogue entry.
func (h SetEntryPartOf) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       SetEntryPartOfName,
		Permission: service.PermissionWriteItems,
		Summary: "Gives an entry a parent in another collection, which ranks above the entry's level. " +
			"An entry with a parent in its own list, or already with another parent in another place, " +
			"is refused, as is a parent that would close a loop. The same parent again answers the " +
			"entry unchanged; a parent the caller may not read is not found.",
		SideEffects: "Writes the entry's parent in another place, announces " + string(event.ItemUpdated) +
			", writes it into the entry's history, records a change for offline clients, and writes an audit entry.",
		TokenScope: itemsWrite,
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The entry."},
			{Name: "parent_id", Kind: usecase.KindID, Required: true, Description: "The parent in another collection."},
			{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read, for optimistic locking."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemPartOfSetAction, TargetType: itemTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{Verb: activity.ItemPartOfSet},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			itemID, err := in.ID("item_id")
			if err != nil {
				return nil, err
			}
			parentID, err := in.ID("parent_id")
			if err != nil {
				return nil, err
			}
			item, err := h.Execute(ctx, actor, SetEntryPartOfCommand{
				ItemID: itemID, ParentID: parentID, ExpectedVersion: in.Int("expected_version"),
			})
			if err != nil {
				return nil, err
			}
			return h.Writer.answer(ctx, actor, item)
		}),
	}
}

// ClearEntryPartOf removes an entry's parent in another place. An entry without one writes nothing.
type ClearEntryPartOf struct{ Writer PartOfWriter }

// ClearEntryPartOfCommand is the input, typed.
type ClearEntryPartOfCommand struct {
	ItemID          shared.ID
	ExpectedVersion int
}

// Execute clears the parent and returns the entry.
func (h ClearEntryPartOf) Execute(ctx context.Context, actor appshared.ActorContext, cmd ClearEntryPartOfCommand) (domain.WorkItem, error) {
	w := h.Writer
	if cmd.ItemID.IsZero() {
		return domain.WorkItem{}, itemIDRequired()
	}
	item, collection, err := readItemScope(ctx, w.UnitOfWork, w.Items, w.Containers, actor, cmd.ItemID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := w.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionWriteItems, Path: containerPath(collection),
		Action: ItemPartOfClearedAction, TokenScope: itemsWrite, TargetType: itemTarget,
		TargetID: item.ID, On: changing(item),
	}); err != nil {
		return domain.WorkItem{}, err
	}
	var changed domain.WorkItem
	err = w.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		current, err := findItem(ctx, w.Items, cmd.ItemID)
		if err != nil {
			return err
		}
		if err := current.EnsureEditable(); err != nil {
			return err
		}
		if cmd.ExpectedVersion != 0 && cmd.ExpectedVersion != current.Version {
			return shared.ErrVersionConflict.WithDetail("items.version_conflict")
		}
		if current.PartOf.IsZero() {
			changed = current
			return nil
		}
		next := current
		next.PartOf = noID
		changed, err = w.write(ctx, actor, current, next, noID)
		return err
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return changed, nil
}

// Descriptor is the catalogue entry.
func (h ClearEntryPartOf) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ClearEntryPartOfName,
		Permission: service.PermissionWriteItems,
		Summary: "Removes an entry's parent in another collection. An entry without one answers " +
			"unchanged.",
		SideEffects: "Clears the entry's parent in another place, announces " + string(event.ItemUpdated) +
			", writes it into the entry's history, records a change for offline clients, and writes an audit entry.",
		TokenScope: itemsWrite,
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The entry."},
			{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read, for optimistic locking."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemPartOfClearedAction, TargetType: itemTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{Verb: activity.ItemPartOfCleared},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			itemID, err := in.ID("item_id")
			if err != nil {
				return nil, err
			}
			item, err := h.Execute(ctx, actor, ClearEntryPartOfCommand{
				ItemID: itemID, ExpectedVersion: in.Int("expected_version"),
			})
			if err != nil {
				return nil, err
			}
			return ItemOutput(item), nil
		}),
	}
}

// ListEntryParts answers the parts naming an entry, in the collections the reader may read, each
// with its progress.
type ListEntryParts struct {
	Items      repository.Items
	Containers repository.Containers
	Authorizer Authorizer
	Reading    PartsReading
	UnitOfWork persistence.UnitOfWork
}

// ListEntryPartsQuery is the input, typed.
type ListEntryPartsQuery struct {
	ItemID shared.ID
	Cursor string
	Size   int
}

// Execute answers a page of the parts.
func (h ListEntryParts) Execute(
	ctx context.Context, actor appshared.ActorContext, query ListEntryPartsQuery,
) (domain.WorkItem, domain.Container, repository.ItemPage, error) {
	if query.ItemID.IsZero() {
		return domain.WorkItem{}, domain.Container{}, repository.ItemPage{}, itemIDRequired()
	}
	parent, collection, err := readItemScope(ctx, h.UnitOfWork, h.Items, h.Containers, actor, query.ItemID)
	if err != nil {
		return domain.WorkItem{}, domain.Container{}, repository.ItemPage{}, err
	}
	if err := h.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRead, Path: containerPath(collection),
		Action: ItemReadAction, TokenScope: itemsRead, TargetType: itemTarget,
		TargetID: parent.ID, On: reading(parent),
	}); err != nil {
		return domain.WorkItem{}, domain.Container{}, repository.ItemPage{}, err
	}
	var counts []repository.PartCount
	if err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		counts, err = h.Reading.Parts.PartProgress(ctx, []shared.ID{parent.ID})
		return err
	}); err != nil {
		return domain.WorkItem{}, domain.Container{}, repository.ItemPage{}, err
	}
	collections := make([]shared.ID, 0, len(counts))
	for _, c := range counts {
		collections = append(collections, c.CollectionID)
	}
	readable, err := h.Reading.readableCollections(ctx, actor, collections)
	if err != nil {
		return domain.WorkItem{}, domain.Container{}, repository.ItemPage{}, err
	}
	shown := make([]shared.ID, 0, len(readable))
	for _, id := range collections {
		if readable[id] {
			shown = append(shown, id)
		}
	}
	var page repository.ItemPage
	if err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		page, err = h.Reading.Parts.ListParts(ctx, parent.ID, shown,
			repository.Page{Cursor: query.Cursor, Size: PageSize(query.Size)})
		return err
	}); err != nil {
		return domain.WorkItem{}, domain.Container{}, repository.ItemPage{}, err
	}
	return parent, collection, page, nil
}

// Descriptor is the catalogue entry.
func (h ListEntryParts) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListEntryPartsName,
		Permission: service.PermissionRead,
		Summary: "Lists the entries that name this one as their parent in another collection, in " +
			"their order; a part answers only where the caller may read its collection.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The parent."},
			{Name: "cursor", Kind: usecase.KindString, Description: "The cursor of the page before."},
			{Name: "size", Kind: usecase.KindInt, Description: "How many parts a page holds."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemReadAction, TargetType: itemTarget, Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			itemID, err := in.ID("item_id")
			if err != nil {
				return nil, err
			}
			parent, collection, page, err := h.Execute(ctx, actor, ListEntryPartsQuery{
				ItemID: itemID, Cursor: in.String("cursor"), Size: in.Int("size"),
			})
			if err != nil {
				return nil, err
			}
			progress, err := h.Reading.progressOf(ctx, actor, page.Items)
			if err != nil {
				return nil, err
			}
			hidden, err := h.Reading.hiddenOf(ctx, actor, []domain.WorkItem{parent})
			if err != nil {
				return nil, err
			}
			ref := parentRef(parent, collection.ParentID, hidden[parent.ID])
			rows := make([]usecase.Output, 0, len(page.Items))
			for _, part := range page.Items {
				out := ItemOutput(part)
				out["part_of"] = ref
				out["progress"] = progressOutput(progress[part.ID])
				rows = append(rows, out)
			}
			return pageOutput(rows, page.Info), nil
		}),
	}
}
