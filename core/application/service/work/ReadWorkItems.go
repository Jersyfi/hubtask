// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

const (
	GetWorkItemName   = "GetWorkItem"
	ListWorkItemsName = "ListWorkItems"
	itemsRead         = "items:read"

	// ItemReadAction is the audit code of an attempted read, declared for the same reason
	// ContainerReadAction is: an ordinary read writes no entry, a refused one does.
	ItemReadAction audit.Action = "item.read"
)

// GetWorkItem reads one entry on any level.
type GetWorkItem struct {
	Items repository.Items
	// Parts answers the entry's parent in another place and its progress, for this reader; unwired,
	// the answer carries neither.
	Parts      PartsReading
	ItemLabels repository.ItemLabels
	Containers repository.Containers
	Authorizer Authorizer
	UnitOfWork persistence.UnitOfWork
	// Gate marks what the entry's collection hides of it.
	Gate EntryGate
}

// GetWorkItemQuery is the input, typed.
type GetWorkItemQuery struct {
	ItemID shared.ID
	// CalendarUID names the entry by the address a calendar client knows it by instead of by its
	// identifier (offline-sync.md §4.2) - the tree's question when a PUT arrives at an address the
	// view does not answer. Read when ItemID is empty; the permission is decided the same way,
	// because the entry found is the same entry.
	CalendarUID string
	// ExpandLabels asks for the labels the entry carries.
	//
	// Asked for rather than always included, which is what `expand` is for (api-guidelines.md §4):
	// the labels are a second query, and a client rendering a plain list should not pay for chips
	// it is not drawing. Absent rather than empty when it was not asked for - so that a client can
	// tell "this entry has no labels" from "I did not ask".
	ExpandLabels bool
	// ForCalendar answers the entry as a calendar shows it: without a due date its collection
	// hides (ExportView.shown), so that a client's write that leaves DUE out clears nothing.
	ForCalendar bool
}

// Execute returns the item.
//
// Two reads before the permission question, not one: the item names its collection, and the
// collection names the hub. Both are needed because a membership at either applies downwards, and a
// path that stopped at the collection would refuse somebody who holds the right at the hub
// (domain-model.md §3.2). They are one round trip apart and inside the same read-only transaction.
func (h GetWorkItem) Execute(
	ctx context.Context, actor appshared.ActorContext, query GetWorkItemQuery,
) (domain.WorkItem, error) {
	var (
		item       domain.WorkItem
		collection domain.Container
	)

	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var (
			found domain.WorkItem
			err   error
		)
		if query.ItemID.IsZero() && query.CalendarUID != "" {
			found, err = h.Items.FindByCalendarUID(ctx, query.CalendarUID)
		} else {
			found, err = h.Items.Find(ctx, query.ItemID)
		}
		if err != nil {
			return err
		}
		item = found

		collection, err = h.Containers.Find(ctx, item.CollectionID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				// The item's collection is gone while the item is not. Not the client's mistake and
				// not something it can act on, so it is an internal error rather than a 404 for the
				// item that does exist - a tenant-scoped foreign key makes this unreachable
				// (ADR-0024), which is exactly why reaching it is a defect worth reporting as one.
				return shared.ErrInternal.WithDetail("items.collection_missing").WithCause(err)
			}
			return err
		}
		return nil
	})
	if err != nil {
		return domain.WorkItem{}, err
	}

	if err := h.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRead,
		Path:       containerPath(collection),
		Action:     ItemReadAction,
		TokenScope: itemsRead,
		TargetType: itemTarget,
		TargetID:   item.ID,
		On:         reading(item),
	}); err != nil {
		return domain.WorkItem{}, err
	}
	if query.ForCalendar {
		marks, err := h.Gate.marksOf(ctx, h.UnitOfWork, actor, []domain.WorkItem{item})
		if err != nil {
			return domain.WorkItem{}, err
		}
		item = shownInCalendar(item, marks[item.ID])
	}
	narrowed, err := h.Gate.narrow(ctx, h.UnitOfWork, actor, []domain.WorkItem{item})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return narrowed[0], nil
}

// labelsOf reads the labels a page of entries carries, or nothing when the caller did not ask.
//
// Read after the permission check rather than with the entries: a caller who may not read them is
// refused before the second query runs, which is one round trip a refusal does not pay for.
func labelsOf(
	ctx context.Context, uow persistence.UnitOfWork, labels repository.ItemLabels,
	actor appshared.ActorContext, expand bool, items []domain.WorkItem,
) (map[shared.ID][]shared.ID, error) {
	if !expand || len(items) == 0 {
		return nil, nil
	}

	ids := make([]shared.ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}

	var carried map[shared.ID][]shared.ID
	err := uow.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		carried, err = labels.ListFor(ctx, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	return carried, nil
}

// withLabels puts an entry's labels into its projection - as an empty array when it carries none,
// because the caller asked and "none" is the answer.
func withLabels(out usecase.Output, item domain.WorkItem, carried map[shared.ID][]shared.ID) usecase.Output {
	if carried == nil {
		return out
	}

	ids := make([]string, 0, len(carried[item.ID]))
	for _, id := range carried[item.ID] {
		ids = append(ids, id.String())
	}
	out["label_ids"] = ids
	return out
}

// Descriptor is the catalogue entry.
func (h GetWorkItem) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       GetWorkItemName,
		Permission: service.PermissionRead,
		Summary: "Reads one entry on any level by its identifier. An archived or " +
			"trashed item is returned as it is, with the timestamp saying so, rather than reported " +
			"as missing.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{
				Name: "item_id", Kind: usecase.KindID, Required: true,
				Description: "The item to read.",
			},
			{
				Name: "expand_labels", Kind: usecase.KindBool,
				Description: "Includes the labels the entry carries. Omitted leaves the field out " +
					"of the answer entirely, so that a client can tell an entry with no labels " +
					"from one whose labels it did not ask for.",
			},
			expandEstimateField,
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemReadAction, TargetType: itemTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h GetWorkItem) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	itemID, err := in.ID("item_id")
	if err != nil {
		return nil, err
	}

	expand := in.Bool("expand_labels")
	item, err := h.Execute(ctx, actor, GetWorkItemQuery{ItemID: itemID, ExpandLabels: expand})
	if err != nil {
		return nil, err
	}

	carried, err := labelsOf(ctx, h.UnitOfWork, h.ItemLabels, actor, expand, []domain.WorkItem{item})
	if err != nil {
		return nil, err
	}
	marks, err := h.Gate.marksOf(ctx, h.UnitOfWork, actor, []domain.WorkItem{item})
	if err != nil {
		return nil, err
	}
	out, err := h.Parts.decorate(ctx, actor, withHidden(withLabels(ItemOutput(item), item, carried), marks, item.ID), item)
	if err != nil || !in.Bool("expand_estimate") {
		return out, err
	}
	estimates, err := h.Parts.Estimates.of(ctx, actor, []domain.WorkItem{item})
	if err != nil {
		return nil, err
	}
	if estimate, held := estimates[item.ID]; held {
		out["estimate"] = estimate
	}
	return out, nil
}

// ListWorkItems reads one level of one collection.
type ListWorkItems struct {
	Items      repository.Items
	ItemLabels repository.ItemLabels
	Containers repository.Containers
	Authorizer Anchored
	UnitOfWork persistence.UnitOfWork
	// Gate marks what the collection hides of each entry.
	Gate EntryGate
	// Parts answers `expand=progress` and `expand=part_of`; unwired, neither member is answered.
	Parts PartsReading
}

// expandProgressField and expandPartOfField are the two expansions S1's members ride on a list
// (contract §5); expandPartsInField names the hubs of an entry's parts (#s8).
var (
	expandProgressField = usecase.Field{
		Name: "expand_progress", Kind: usecase.KindBool,
		Description: "Includes each entry's progress - its children and its parts one level down, " +
			"done and in all, that the reader may read - counted for the whole page at once.",
	}
	expandPartOfField = usecase.Field{
		Name: "expand_part_of", Kind: usecase.KindBool,
		Description: "Includes each entry's parent in another place as the reader may see it: " +
			"without its id where the reader may not read it.",
	}
	expandPartsInField = usecase.Field{
		Name: "expand_parts_in", Kind: usecase.KindBool,
		Description: "Includes, for each entry with parts in other places, the hubs they stand in: " +
			"named where the reader may read a collection holding them, else only counted.",
	}
	expandEstimateField = usecase.Field{
		Name: "expand_estimate", Kind: usecase.KindBool,
		Description: "Includes each entry's estimate where Planning's option Estimates is in use " +
			"at its hub; an entry without one, or elsewhere, carries none.",
	}
)

// ListWorkItemsQuery is the input, typed.
type ListWorkItemsQuery struct {
	// CollectionID is required. A list of every item in a tenant is an unindexed scan, and every
	// filter beyond one level is the query DSL's.
	CollectionID shared.ID
	// ParentID is the item whose children are wanted. Empty means the items directly in the
	// collection.
	ParentID        shared.ID
	IncludeArchived bool
	Cursor          string
	Size            int
}

// Execute returns one page of the level.
//
// One permission check for the whole page, unlike the hub level of ListContainers. This list is
// anchored: the client named a collection, so there is a single path to ask about, and the answer
// covers every row in it - a membership at the collection, or at its hub, applies to everything
// inside. A refusal is therefore a refusal rather than an empty page, which is the honest answer when
// the client named the container it cannot read.
//
// The one caller for whom that single answer is not the whole truth is somebody who holds no role on
// the collection and a membership on entries inside it. Their level is those entries, and the
// restriction goes into the query rather than filtering the page afterwards: filtered afterwards, a
// page would come back short and its cursor would skip.
func (h ListWorkItems) Execute(
	ctx context.Context, actor appshared.ActorContext, query ListWorkItemsQuery,
) (repository.ItemPage, error) {
	if query.CollectionID.IsZero() {
		return repository.ItemPage{}, shared.ErrValidation.
			WithDetail("items.collection_id_required").
			WithFields(shared.FieldError{Path: "/collection_id", Code: "items.collection_id_required"})
	}

	// The collection is read before the check, because the path to it is what the check is about.
	var collection domain.Container
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := h.Containers.Find(ctx, query.CollectionID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrNotFound.
					WithDetail("items.collection_not_found").
					WithParams(map[string]string{"collection_id": query.CollectionID.String()}).
					WithFields(shared.FieldError{
						Path: "/collection_id", Code: "items.collection_not_found",
					})
			}
			return err
		}
		collection = found
		return nil
	})
	if err != nil {
		return repository.ItemPage{}, err
	}

	reach, err := h.Authorizer.ReachInto(ctx, actor, access.Request{
		Permission: service.PermissionRead,
		Path:       containerPath(collection),
		Action:     ItemReadAction,
		TokenScope: itemsRead,
		TargetType: containerTarget,
		TargetID:   collection.ID,
	}, collection.ID)
	if err != nil {
		return repository.ItemPage{}, err
	}

	var page repository.ItemPage
	err = h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = h.Items.List(ctx, repository.ItemQuery{
			CollectionID:    collection.ID,
			ParentID:        query.ParentID,
			IncludeArchived: query.IncludeArchived,
			RestrictTo:      reach.Shared,
			Page:            repository.Page{Cursor: query.Cursor, Size: PageSize(query.Size)},
		})
		return err
	})
	if err != nil {
		return repository.ItemPage{}, err
	}
	if page.Items, err = h.Gate.narrow(ctx, h.UnitOfWork, actor, page.Items); err != nil {
		return repository.ItemPage{}, err
	}
	return page, nil
}

// Descriptor is the catalogue entry.
func (h ListWorkItems) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListWorkItemsName,
		Permission: service.PermissionRead,
		Summary: "Lists one level of a collection in its manual order: the items directly in the " +
			"collection when no parent is given, that item's children when one is. A whole subtree, " +
			"and every other filter, is what the query operation is for. Paged with an opaque cursor.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{
				Name: "collection_id", Kind: usecase.KindID, Required: true,
				Description: "The collection the level belongs to.",
			},
			{
				Name: "parent_id", Kind: usecase.KindID,
				Description: "The item whose children are wanted. Omitted for the items directly in " +
					"the collection.",
			},
			{
				Name: "include_archived", Kind: usecase.KindBool,
				Description: "Keeps archived items in the page. Trashed ones are never in it.",
			},
			{
				Name: "cursor", Kind: usecase.KindString,
				Description: "The next_cursor of the previous page. Opaque: it is produced by this " +
					"server and is not to be constructed or parsed.",
			},
			{
				Name: "size", Kind: usecase.KindInt,
				Description: "Rows per page, 1 to 200. Defaults to 50.",
			},
			{
				Name: "expand_labels", Kind: usecase.KindBool,
				Description: "Includes the labels each entry carries, read for the whole page in " +
					"one query. Omitted leaves the field out of the answer entirely.",
			},
			expandProgressField, expandPartOfField, expandPartsInField, expandEstimateField,
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemReadAction, TargetType: itemTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h ListWorkItems) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	collectionID, err := in.ID("collection_id")
	if err != nil {
		return nil, err
	}
	parentID, err := in.ID("parent_id")
	if err != nil {
		return nil, err
	}

	page, err := h.Execute(ctx, actor, ListWorkItemsQuery{
		CollectionID:    collectionID,
		ParentID:        parentID,
		IncludeArchived: in.Bool("include_archived"),
		Cursor:          in.String("cursor"),
		Size:            in.Int("size"),
	})
	if err != nil {
		return nil, err
	}

	carried, err := labelsOf(
		ctx, h.UnitOfWork, h.ItemLabels, actor, in.Bool("expand_labels"), page.Items)
	if err != nil {
		return nil, err
	}

	marks, err := h.Gate.marksOf(ctx, h.UnitOfWork, actor, page.Items)
	if err != nil {
		return nil, err
	}
	data := make([]usecase.Output, 0, len(page.Items))
	for _, item := range page.Items {
		data = append(data, withHidden(withLabels(ItemOutput(item), item, carried), marks, item.ID))
	}
	return h.Parts.Page(ctx, actor, Expanded(in), page.Items, pageOutput(data, page.Info))
}
