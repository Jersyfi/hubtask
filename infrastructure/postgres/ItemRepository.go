// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

// workItemPrimaryKey is the constraint a client-minted identifier the workspace already holds
// breaks. Named, for the reason containerNameIndex is: no other unique violation is a taken
// identity.
const workItemPrimaryKey = "work_item_pkey"

// workItemCalendarUIDIndex is the partial unique index a calendar UID the workspace already holds
// breaks (migration 0092): the other taken identity, one a calendar client chose.
const workItemCalendarUIDIndex = "wi_calendar_uid_uq"

// ItemRepository stores tasks, work packages and activities - one table for all three, because
// they are one aggregate (ADR-0006).
//
// Nothing here names a tenant. The transaction the caller opened decided that, and row level
// security applies it to every statement below (ADR-0010) - which is why the cross-tenant tests
// in test/integration are what prove this file correct, not a unit test with a fake.
type ItemRepository struct {
	cursors security.CursorCodec
	// countBudget bounds an exact count; past it the rows are answered uncounted.
	countBudget time.Duration
}

// countBudget is what an exact count may take: well inside the request's own statement timeout,
// so a collection too large to count in time still answers its rows (degraded, not failed).
const countBudget = 2 * time.Second

func NewItemRepository(cursors security.CursorCodec) ItemRepository {
	return ItemRepository{cursors: cursors, countBudget: countBudget}
}

// WithCountBudget is the repository with another bound on an exact count.
func (r ItemRepository) WithCountBudget(budget time.Duration) ItemRepository {
	r.countBudget = budget
	return r
}

var _ repository.Items = ItemRepository{}

// Find returns the item as it is stored, including a trashed or an archived one (I-W4).
func (r ItemRepository) Find(ctx context.Context, id shared.ID) (work.WorkItem, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return work.WorkItem{}, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return work.WorkItem{}, err
	}

	row, err := queries.FindWorkItem(ctx, key)
	if err != nil {
		if IsNoRows(err) {
			// Also the answer when the row belongs to another tenant: row level security removed
			// it from the result, and the caller must not be able to tell the two apart
			// (multi-tenancy.md §2).
			return work.WorkItem{}, shared.ErrNotFound.WithDetail("items.not_found")
		}
		return work.WorkItem{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the work item: %w", err))
	}
	return itemFrom(row)
}

var _ repository.ItemBatch = ItemRepository{}

var _ repository.EntryWalk = ItemRepository{}

// IDsAfter answers one page of the live entries of a collection, or of the workspace, after a cursor.
func (r ItemRepository) IDsAfter(ctx context.Context, collectionID, after shared.ID, limit int) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	params := sqlc.EntryIDsAfterParams{PageSize: int32(min(max(limit, 1), 1000))}
	if after.IsZero() {
		after = shared.ID("00000000-0000-0000-0000-000000000000")
	}
	if params.After, err = uuidOf(after); err != nil {
		return nil, err
	}
	if !collectionID.IsZero() {
		if params.CollectionID, err = uuidOf(collectionID); err != nil {
			return nil, err
		}
	}
	rows, err := queries.EntryIDsAfter(ctx, params)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("walking the work items: %w", err))
	}
	ids := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// FindMany returns the entries among ids as Find returns each; an identifier this tenant does not
// hold is absent from the answer, for the reason Find answers not found for it.
func (r ItemRepository) FindMany(ctx context.Context, ids []shared.ID) ([]work.WorkItem, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	rows, err := queries.FindWorkItems(ctx, keys)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the work items: %w", err))
	}
	items := make([]work.WorkItem, 0, len(rows))
	for _, row := range rows {
		// The two statements select the same columns, so their rows are one shape under two names.
		item, err := itemFrom(sqlc.FindWorkItemRow(row))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

// TypesOf answers the type of each entry among ids that this tenant holds.
func (r ItemRepository) TypesOf(ctx context.Context, ids []shared.ID) (map[shared.ID]work.ItemType, error) {
	types := make(map[shared.ID]work.ItemType, len(ids))
	if len(ids) == 0 {
		return types, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	rows, err := queries.WorkItemTypes(ctx, keys)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the types of work items: %w", err))
	}
	for _, row := range rows {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		types[id] = work.ItemType(row.Type)
	}
	return types, nil
}

// Flatten makes an entry a top-level entry of another type, and moves the paths of the trashed
// entries still under it along.
func (r ItemRepository) Flatten(ctx context.Context, flattening repository.Flattening) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	item := flattening.Item
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	collection, err := uuidOf(item.CollectionID)
	if err != nil {
		return err
	}
	placed, err := queries.FlattenWorkItem(ctx, sqlc.FlattenWorkItemParams{
		Type: sqlc.ItemType(item.Type), Path: item.Path, OrderKey: item.OrderKey,
		UpdatedAt: timestampOf(item.UpdatedAt), ID: id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(flattening.ExpectedVersion),
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("flattening %s: %w", item.ID, err))
	}
	if err := versionConflictIfUntouched(placed, item.ID, flattening.ExpectedVersion); err != nil {
		return err
	}
	if _, err := queries.MoveWorkItemSubtree(ctx, sqlc.MoveWorkItemSubtreeParams{
		CollectionID: collection, NewPrefix: item.Path, OldPrefix: flattening.OldPath,
		//nolint:gosec // G115: a depth delta is bounded by the profile's MaxDepth
		DepthDelta: int32(flattening.DepthDelta),
		UpdatedAt:  timestampOf(item.UpdatedAt),
		ItemID:     id,
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("moving what lies under %s: %w", item.ID, err))
	}
	return nil
}

// EntriesBelow answers the live entries under each entry among ids, in one recursive statement.
// Another tenant's entries are absent, by the predicate and row level security.
func (r ItemRepository) EntriesBelow(ctx context.Context, ids []shared.ID) ([]repository.EntriesBelow, error) {
	if len(ids) == 0 {
		return []repository.EntriesBelow{}, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	rows, err := queries.EntriesHiddenBelow(ctx, keys)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting the entries below work items: %w", err))
	}
	groups := make([]repository.EntriesBelow, 0, len(rows))
	for _, row := range rows {
		under, err := idFrom(row.RootID)
		if err != nil {
			return nil, err
		}
		seen := make([]work.ItemType, 0, len(row.Seen))
		for _, itemType := range row.Seen {
			seen = append(seen, work.ItemType(itemType))
		}
		groups = append(groups, repository.EntriesBelow{Under: under, Seen: seen, Entries: int(row.Entries)})
	}
	return groups, nil
}

// ShapesIn answers up to limit live entries of the collections, with the capabilities each holds
// a value for. Another tenant's collection is absent, by the predicate and row level security.
func (r ItemRepository) ShapesIn(
	ctx context.Context, collectionIDs []shared.ID, limit int,
) ([]repository.EntryShape, error) {
	if len(collectionIDs) == 0 || limit <= 0 {
		return []repository.EntryShape{}, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := uuidsOf(collectionIDs)
	if err != nil {
		return nil, err
	}
	rows, err := queries.CollectionEntryShapes(ctx, sqlc.CollectionEntryShapesParams{
		CollectionIds: keys, MaxRows: int32(min(limit, math.MaxInt32)),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the shapes of work items: %w", err))
	}
	shapes := make([]repository.EntryShape, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		collectionID, err := idFrom(row.CollectionID)
		if err != nil {
			return nil, err
		}
		holds := []work.Capability{}
		for capability, held := range map[work.Capability]bool{
			work.CapabilityDueDate: row.HasDueDate, work.CapabilityAssignment: row.HasAssignment,
			work.CapabilityBucket: row.HasBucket, work.CapabilityNotes: row.HasNotes,
			work.CapabilityCover: row.HasCover, work.CapabilityAmount: row.HasAmount,
			work.CapabilityRecurrence: row.HasRecurrence, work.CapabilityCustomFields: row.HasCustomFields,
			work.CapabilityLabels: row.HasLabels, work.CapabilityMembers: row.HasMembers,
			work.CapabilityComments: row.HasComments, work.CapabilityAttachments: row.HasAttachments,
			work.CapabilityReminder: row.HasReminder,
		} {
			if held {
				holds = append(holds, capability)
			}
		}
		slices.Sort(holds)
		shapes = append(shapes, repository.EntryShape{
			ID: id, CollectionID: collectionID, Type: work.ItemType(row.Type), Level: row.Level,
			Path: row.Path, Holds: holds,
		})
	}
	return shapes, nil
}

// FindByCalendarUID returns the item a calendar client's UID names.
//
// Not found is the whole of what a miss says, exactly as in Find: the partial unique index is
// per tenant and the transaction's tenant is the only one the statement can see, so an address
// another workspace's client chose is one this workspace does not hold.
func (r ItemRepository) FindByCalendarUID(ctx context.Context, uid string) (work.WorkItem, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return work.WorkItem{}, err
	}
	row, err := queries.FindWorkItemByCalendarUID(ctx, uid)
	if err != nil {
		if IsNoRows(err) {
			return work.WorkItem{}, shared.ErrNotFound.WithDetail("items.not_found")
		}
		return work.WorkItem{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the work item by its calendar UID: %w", err))
	}
	return itemFrom(sqlc.FindWorkItemRow(row))
}

// List returns one page of one level of one collection, in the items' manual order.
//
// Unlike Find, this filters: a trashed item is not part of a level, and an archived one only when
// the caller says so. Find answers "what is this item", where the lifecycle state is the answer;
// this answers "what is in here", where it is not.
func (r ItemRepository) List(ctx context.Context, query repository.ItemQuery) (repository.ItemPage, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return repository.ItemPage{}, err
	}

	collection, err := uuidOf(query.CollectionID)
	if err != nil {
		return repository.ItemPage{}, err
	}
	parent, err := optionalUUID(query.ParentID)
	if err != nil {
		return repository.ItemPage{}, err
	}
	from, err := cursorAfter(r.cursors, query.Page.Cursor)
	if err != nil {
		return repository.ItemPage{}, err
	}

	restrictTo, err := uuidsOf(query.RestrictTo)
	if err != nil {
		return repository.ItemPage{}, err
	}

	rows, err := queries.ListWorkItems(ctx, sqlc.ListWorkItemsParams{
		CollectionID:    collection,
		ParentID:        parent,
		IncludeArchived: query.IncludeArchived,
		RestrictTo:      restrictTo,
		CursorOrderKey:  from.sortKey,
		CursorID:        from.id,
		PageSize:        pageProbe(query.Page.Size),
	})
	if err != nil {
		return repository.ItemPage{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("listing the work items: %w", err))
	}

	page := repository.ItemPage{Items: make([]work.WorkItem, 0, len(rows))}
	for _, row := range rows {
		item, err := itemFrom(sqlc.FindWorkItemRow(row))
		if err != nil {
			return repository.ItemPage{}, err
		}
		page.Items = append(page.Items, item)
	}

	page.Items, page.Info = pageOf(page.Items, query.Page.Size, r.cursors,
		func(last work.WorkItem) security.Position {
			return security.At(last.OrderKey, last.ID)
		})
	return page, nil
}

// ChildCompletion counts one item's children and how many are done.
func (r ItemRepository) ChildCompletion(ctx context.Context, parentID shared.ID) (work.ChildCompletion, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return work.ChildCompletion{}, err
	}
	parent, err := uuidOf(parentID)
	if err != nil {
		return work.ChildCompletion{}, err
	}

	// No IsNoRows branch: an aggregate over no rows is still one row, with two zeroes in it. An item
	// with no children is therefore the same answer as an item whose children were all trashed, which is
	// what the roll-up wants - it concludes nothing from either.
	row, err := queries.ChildCompletion(ctx, parent)
	if err != nil {
		return work.ChildCompletion{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting the children of %s: %w", parentID, err))
	}
	return work.ChildCompletion{Total: int(row.Total), Completed: int(row.Completed)}, nil
}

// SetCompletion writes the completion, against the version the caller decided on.
func (r ItemRepository) SetCompletion(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	completedBy, err := optionalUUID(item.Completion.CompletedBy)
	if err != nil {
		return err
	}
	bucket, err := optionalUUID(item.BucketID)
	if err != nil {
		return err
	}

	var completedAt pgtype.Timestamptz
	if item.Completion.CompletedAt != nil {
		completedAt = timestampOf(*item.Completion.CompletedAt)
	}

	affected, err := queries.SetWorkItemCompletion(ctx, sqlc.SetWorkItemCompletionParams{
		IsCompleted: item.Completion.IsCompleted,
		CompletedAt: completedAt,
		CompletedBy: completedBy,
		Status:      optionalText(item.Status),
		BucketID:    bucket,
		UpdatedAt:   timestampOf(item.UpdatedAt),
		ID:          id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the completion of %s: %w", item.ID, err))
	}
	if affected == 0 {
		// Either it is gone or somebody else moved it on. The second is the interesting one and the one a
		// client can act on: read it again and reapply. It is also the answer when the row belongs to
		// another tenant, because row level security removed it from the update's reach - and a caller
		// must not be able to tell that apart from a version that moved (multi-tenancy.md §2).
		return shared.ErrVersionConflict.
			WithDetail("items.version_conflict").
			WithParams(map[string]string{
				"item_id": item.ID.String(), "expected_version": strconv.Itoa(expectedVersion),
			})
	}
	return nil
}

// SetAttributes writes an item's own fields: the title, and the notes where the type carries them.
//
// One statement writing both columns, whichever of them moved. What the row should say was decided by the
// use case, and re-deciding it here from a list of changed fields would put that rule in the layer that is
// not allowed to hold one (ADR-0005).
func (r ItemRepository) SetAttributes(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}

	bucket, err := optionalUUID(item.BucketID)
	if err != nil {
		return err
	}

	affected, err := queries.SetWorkItemAttributes(ctx, sqlc.SetWorkItemAttributesParams{
		Title:           item.Title,
		Amount:          optionalText(item.Amount),
		Notes:           optionalText(item.Notes),
		BucketID:        bucket,
		StartAt:         optionalTimestamp(item.StartAt),
		ContentLanguage: optionalText(item.ContentLanguage),
		UpdatedAt:       timestampOf(item.UpdatedAt),
		ID:              id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		// No title and no notes in the message: the error text reaches the log, and user content does not
		// go there (rule 10, ADR-0017).
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the attributes of %s: %w", item.ID, err))
	}
	if affected == 0 {
		// Either it is gone or somebody else moved it on, and a row belonging to another tenant is the same
		// answer: row level security removed it from the update's reach, and a caller must not be able to
		// tell that apart from a version that moved (multi-tenancy.md §2).
		return shared.ErrVersionConflict.
			WithDetail("items.version_conflict").
			WithParams(map[string]string{
				"item_id": item.ID.String(), "expected_version": strconv.Itoa(expectedVersion),
			})
	}
	return nil
}

// Neighbours returns the ranks either side of a position at one level.
func (r ItemRepository) Neighbours(
	ctx context.Context, level repository.Level, beforeID, movingID shared.ID,
) (string, string, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return "", "", err
	}

	collection, err := uuidOf(level.CollectionID)
	if err != nil {
		return "", "", err
	}
	parent, err := optionalUUID(level.ParentID)
	if err != nil {
		return "", "", err
	}
	before, err := optionalUUID(beforeID)
	if err != nil {
		return "", "", err
	}
	moving, err := optionalUUID(movingID)
	if err != nil {
		return "", "", err
	}

	row, err := queries.OrderKeyNeighbours(ctx, sqlc.OrderKeyNeighboursParams{
		CollectionID: collection,
		ParentID:     parent,
		MovingID:     moving,
		BeforeID:     before,
	})
	if err != nil {
		return "", "", shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the neighbours in %s: %w", level.CollectionID, err))
	}
	return row.PreviousKey, row.NextKey, nil
}

// SetOrderKey writes a new rank and the column for one item.
func (r ItemRepository) SetOrderKey(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	bucket, err := optionalUUID(item.BucketID)
	if err != nil {
		return err
	}

	affected, err := queries.SetWorkItemOrderKey(ctx, sqlc.SetWorkItemOrderKeyParams{
		OrderKey:  item.OrderKey,
		BucketID:  bucket,
		UpdatedAt: timestampOf(item.UpdatedAt),
		ID:        id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the rank of %s: %w", item.ID, err))
	}
	return versionConflictIfUntouched(affected, item.ID, expectedVersion)
}

var _ repository.ItemLevels = ItemRepository{}

// SetLevel writes an entry's level alone, a system level as NULL (data.md §4.2).
func (r ItemRepository) SetLevel(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	bucket, err := optionalUUID(item.BucketID)
	if err != nil {
		return err
	}
	affected, err := queries.SetWorkItemLevel(ctx, sqlc.SetWorkItemLevelParams{
		Level:     optionalText(work.StoredLevel(item.Level)),
		BucketID:  bucket,
		UpdatedAt: timestampOf(item.UpdatedAt),
		ID:        id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the level of %s: %w", item.ID, err))
	}
	return versionConflictIfUntouched(affected, item.ID, expectedVersion)
}

// ChildLevels answers the levels the entry's children stand on, each once.
func (r ItemRepository) ChildLevels(ctx context.Context, parentID shared.ID) ([]string, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuidOf(parentID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ChildLevels(ctx, id)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the levels under %s: %w", parentID, err))
	}
	levels := make([]string, 0, len(rows))
	for _, row := range rows {
		levels = append(levels, work.WorkItem{Type: work.ItemType(row.Type), Level: row.Level}.EffectiveLevel())
	}
	return levels, nil
}

// SubtreeShape answers the shape below item, item standing on level.
func (r ItemRepository) SubtreeShape(ctx context.Context, item work.WorkItem, level string) (work.Subtree, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return work.Subtree{}, err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return work.Subtree{}, err
	}
	rows, err := queries.SubtreeShape(ctx, sqlc.SubtreeShapeParams{ItemID: id, RootLevel: level})
	if err != nil {
		return work.Subtree{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the shape below %s: %w", item.ID, err))
	}
	shape := work.Subtree{Height: 1}
	for _, row := range rows {
		shape.Height = max(shape.Height, int(row.Depth)-item.Depth+1)
		shape.Links = append(shape.Links, work.SubtreeLink{
			Parent: row.ParentLevel, Child: row.Level, Direct: row.Direct, Run: int(row.Run), FromRoot: row.FromRoot,
		})
	}
	return shape, nil
}

// PartLevels answers the level of the entry's parent in another place and the parts' levels.
func (r ItemRepository) PartLevels(ctx context.Context, itemID shared.ID) (string, []string, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return "", nil, err
	}
	id, err := uuidOf(itemID)
	if err != nil {
		return "", nil, err
	}
	rows, err := queries.PartLevels(ctx, id)
	if err != nil {
		return "", nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the part-of levels of %s: %w", itemID, err))
	}
	var (
		partOf string
		parts  []string
	)
	for _, row := range rows {
		level := work.WorkItem{Type: work.ItemType(row.Type), Level: row.Level}.EffectiveLevel()
		if row.Parent {
			partOf = level
			continue
		}
		parts = append(parts, level)
	}
	return partOf, parts, nil
}

// SetAssignee writes the one person the entry is on, set or cleared, or reports a version conflict.
//
// The whole item is passed and the identifier read off it, as everywhere else in this adapter: the
// decision about what the row should say has already been taken, and an adapter handed the account
// alone would have to be trusted to put it on the right row.
func (r ItemRepository) SetAssignee(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	// The zero identifier is nobody, and reaches the column as NULL rather than as a zero UUID:
	// `assignee_id` is a nullable foreign key, and a row of zeroes would be a reference to an
	// account that cannot exist.
	assignee, err := optionalUUID(item.AssigneeID)
	if err != nil {
		return err
	}

	affected, err := queries.SetWorkItemAssignee(ctx, sqlc.SetWorkItemAssigneeParams{
		AssigneeID: assignee,
		UpdatedAt:  timestampOf(item.UpdatedAt),
		ID:         id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the assignee of %s: %w", item.ID, err))
	}
	return versionConflictIfUntouched(affected, item.ID, expectedVersion)
}

// SetDueDate writes the due trio, set or cleared whole, or reports a version conflict.
//
// The whole item is passed and the trio read off it, as SetAssignee does and for the same reason:
// the decision about what the row should say has already been taken, and the three columns travel
// together because none of them means anything alone.
func (r ItemRepository) SetDueDate(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}

	params := sqlc.SetWorkItemDueDateParams{
		UpdatedAt: timestampOf(item.UpdatedAt),
		ID:        id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	}
	if item.Due != nil {
		params.DueAt = timestampOf(item.Due.At)
		dateOnly := item.Due.DateOnly
		params.DueDateOnly = &dateOnly
		if item.Due.TimeZone != "" {
			zone := item.Due.TimeZone
			params.DueTimeZone = &zone
		}
	}

	affected, err := queries.SetWorkItemDueDate(ctx, params)
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the due date of %s: %w", item.ID, err))
	}
	return versionConflictIfUntouched(affected, item.ID, expectedVersion)
}

// SetCover writes the cover, set or cleared, or reports a version conflict. The consistency of
// the three columns is the table's CHECK (migration 0013); this only spells the domain's value
// out into them.
func (r ItemRepository) SetCover(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}

	params := sqlc.SetWorkItemCoverParams{
		UpdatedAt: timestampOf(item.UpdatedAt),
		ID:        id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	}
	if item.Cover != nil {
		kind := string(item.Cover.Kind)
		params.CoverKind = &kind
		if item.Cover.ColorToken != "" {
			token := item.Cover.ColorToken
			params.CoverColorToken = &token
		}
		mediaID, err := optionalUUID(item.Cover.MediaID)
		if err != nil {
			return err
		}
		params.CoverMediaID = mediaID
	}

	affected, err := queries.SetWorkItemCover(ctx, params)
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the cover of %s: %w", item.ID, err))
	}
	return versionConflictIfUntouched(affected, item.ID, expectedVersion)
}

// SetCustomField writes one key of the entry's custom field document.
//
// One key rather than the whole document: the row may hold values whose definitions were deleted -
// hidden from every read, but kept - and a write that replaced the document with what a read
// answered would erase them. The value travels as jsonb; nil (the key absent from the wanted
// state) removes it, which is the one spelling "cleared" has.
func (r ItemRepository) SetCustomField(
	ctx context.Context, item work.WorkItem, key string, definitionID shared.ID,
	expectedVersion int,
) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	definition, err := uuidOf(definitionID)
	if err != nil {
		return err
	}
	value, err := customValueOf(item.CustomFields, key)
	if err != nil {
		return err
	}

	affected, err := queries.SetWorkItemCustomField(ctx, sqlc.SetWorkItemCustomFieldParams{
		Value:        value,
		Key:          key,
		DefinitionID: definition,
		UpdatedAt:    timestampOf(item.UpdatedAt),
		ID:           id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing a custom field of %s: %w", item.ID, err))
	}
	return versionConflictIfUntouched(affected, item.ID, expectedVersion)
}

// customValueOf renders one key's value for the statement, nil when the wanted state does not
// carry it - which the statement reads as "remove the key".
func customValueOf(values map[string]any, key string) ([]byte, error) {
	value, held := values[key]
	if !held {
		return nil, nil
	}

	document, err := json.Marshal(value)
	if err != nil {
		// The value passed the domain's validation, so it has a JSON spelling. Reaching this is a
		// defect rather than input (security.md §9).
		return nil, shared.ErrInternal.WithDetail("items.custom_fields_unserialisable").WithCause(err)
	}
	return document, nil
}

// customFieldsFrom reads the document back. An absent or empty one is nil rather than an empty
// map: the domain treats the two as the same thing, and nil is the cheaper of them.
func customFieldsFrom(document []byte) (map[string]any, error) {
	if len(document) == 0 {
		return nil, nil
	}

	var values map[string]any
	if err := json.Unmarshal(document, &values); err != nil {
		return nil, shared.ErrInternal.WithDetail("items.custom_fields_unreadable").WithCause(err)
	}
	if len(values) == 0 {
		return nil, nil
	}
	return values, nil
}

// coverFrom maps the three stored columns back onto the domain's one value.
func coverFrom(kind, colorToken *string, mediaID pgtype.UUID) (*work.Cover, error) {
	if kind == nil {
		return nil, nil
	}
	media, err := optionalID(mediaID)
	if err != nil {
		return nil, err
	}
	token := ""
	if colorToken != nil {
		token = *colorToken
	}
	cover, err := work.NewCover(work.CoverKind(*kind), token, media)
	if err != nil {
		// The CHECK makes this unreachable; refusing is still better than serving a cover the
		// domain cannot express.
		return nil, err
	}
	return &cover, nil
}

// CountOpenByAssignee counts the open entries each of the given accounts carries, tenant-wide.
// What "open" means - and why an ancestor's archive is not consulted - is stated at the query.
func (r ItemRepository) CountOpenByAssignee(
	ctx context.Context, accounts []shared.ID,
) (map[shared.ID]int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}

	ids := make([]pgtype.UUID, 0, len(accounts))
	for _, account := range accounts {
		id, err := uuidOf(account)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	rows, err := queries.CountOpenItemsByAssignee(ctx, ids)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting open entries per assignee: %w", err))
	}

	load := make(map[shared.ID]int, len(rows))
	for _, row := range rows {
		account, err := idFrom(row.AssigneeID)
		if err != nil {
			return nil, err
		}
		load[account] = int(row.OpenItems)
	}
	return load, nil
}

// MoveSubtree rewrites the item's placement and its subtree's paths, and returns the subtree's size.
//
// Two statements in the order that matters. The placement carries the optimistic lock, so it runs first and a
// stale version stops the move before any path is rewritten. The subtree rewrite then cannot fail on a
// version, which is why it is safe to have no lock of its own: it is bounded by the path prefix of a row this
// transaction has already claimed.
//
// The moved item is written by the first statement and excluded from the second, so one move moves one version
// per row. Written the other way round - both statements matching the moved item - a single move would bump its
// version twice, which is an artefact of the split rather than anything a caller asked for.
func (r ItemRepository) MoveSubtree(
	ctx context.Context, move repository.Move,
) (int, []work.DroppedReference, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, nil, err
	}

	id, err := uuidOf(move.Item.ID)
	if err != nil {
		return 0, nil, err
	}
	parent, err := optionalUUID(move.TargetParentID)
	if err != nil {
		return 0, nil, err
	}
	collection, err := uuidOf(move.CollectionID)
	if err != nil {
		return 0, nil, err
	}

	// The moved item keeps its column only where the board did not change under it. A move to
	// another collection takes the item away from the board it was on, and a reference to a column
	// of the collection it left would be one nothing renders (I-W6).
	bucket, err := optionalUUID(move.BucketID)
	if err != nil {
		return 0, nil, err
	}

	// The references the destination cannot resolve, dropped and reported before anything moves
	// (I-W6). Before, because the subtree is found by the path it still has - and because the
	// placement statement below writes the moved item's own column, so a clear that ran after it
	// would have nothing left to report about the row a person actually dragged.
	dropped, err := r.clearForeignReferences(ctx, queries, move)
	if err != nil {
		return 0, nil, err
	}

	placed, err := queries.SetWorkItemPlacement(ctx, sqlc.SetWorkItemPlacementParams{
		ParentID:     parent,
		CollectionID: collection,
		BucketID:     bucket,
		Path:         move.NewPrefix,
		//nolint:gosec // G115: a depth is bounded by the profile's MaxDepth
		Depth:     int32(move.Item.Depth + move.DepthDelta),
		OrderKey:  move.OrderKey,
		Level:     optionalText(work.StoredLevel(move.Level)),
		UpdatedAt: timestampOf(move.UpdatedAt),
		ID:        id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(move.ExpectedVersion),
	})
	if err != nil {
		return 0, nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the placement of %s: %w", move.Item.ID, err))
	}
	if err := versionConflictIfUntouched(placed, move.Item.ID, move.ExpectedVersion); err != nil {
		return 0, nil, err
	}

	touched, err := queries.MoveWorkItemSubtree(ctx, sqlc.MoveWorkItemSubtreeParams{
		CollectionID: collection,
		NewPrefix:    move.NewPrefix,
		OldPrefix:    move.OldPrefix,
		//nolint:gosec // G115: a depth delta is bounded by the profile's MaxDepth
		DepthDelta: int32(move.DepthDelta),
		UpdatedAt:  timestampOf(move.UpdatedAt),
		ItemID:     id,
	})
	if err != nil {
		return 0, nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("rewriting the subtree of %s: %w", move.Item.ID, err))
	}
	// The count is the descendants, and the moved item is one more: the subtree statement excludes it, so
	// that one move moves one version per row. Zero descendants is an ordinary leaf and not a failure.
	return int(touched) + 1, dropped, nil
}

// clearForeignReferences drops what the destination collection does not define, and names it.
//
// Two statements rather than one, because they touch two tables - but neither is separable from the
// move: an entry that kept a label of the collection it left is a reference nothing renders, and one
// that kept a column is on a board it is not on (I-W6).
//
// The subtree is found by the path it still has, because this runs before the paths move. Neither
// statement moves a version: the move's own two statements bump every row in the subtree, and a
// second bump would make one move look like two.
func (r ItemRepository) clearForeignReferences(
	ctx context.Context, queries *sqlc.Queries, move repository.Move,
) ([]work.DroppedReference, error) {
	collection, err := uuidOf(move.CollectionID)
	if err != nil {
		return nil, err
	}

	labels, err := queries.ClearForeignSubtreeLabels(ctx, sqlc.ClearForeignSubtreeLabelsParams{
		PathPrefix:   move.OldPrefix,
		CollectionID: collection,
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("clearing the labels below %s: %w", move.Item.ID, err))
	}

	buckets, err := queries.ClearForeignSubtreeBuckets(ctx, sqlc.ClearForeignSubtreeBucketsParams{
		PathPrefix:   move.OldPrefix,
		CollectionID: collection,
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("clearing the buckets below %s: %w", move.Item.ID, err))
	}

	dropped := make([]work.DroppedReference, 0, len(labels)+len(buckets))
	for _, row := range labels {
		itemID, labelID, err := idPair(row.ItemID, row.LabelID)
		if err != nil {
			return nil, err
		}
		dropped = append(dropped, work.DroppedLabel(itemID, labelID))
	}
	for _, row := range buckets {
		itemID, bucketID, err := idPair(row.ID, row.BucketID)
		if err != nil {
			return nil, err
		}
		dropped = append(dropped, work.DroppedBucket(itemID, bucketID))
	}
	return dropped, nil
}

// idPair reads two identifiers of one row, so that the two loops above do not each carry four lines
// of error handling.
func idPair(left, right pgtype.UUID) (shared.ID, shared.ID, error) {
	first, err := idFrom(left)
	if err != nil {
		return "", "", err
	}
	second, err := idFrom(right)
	if err != nil {
		return "", "", err
	}
	return first, second, nil
}

// versionConflictIfUntouched turns an update that matched nothing into the answer a caller can act on.
//
// Either the row is gone or somebody else moved it on, and the second is the interesting one: read it again
// and reapply. It is also the answer when the row belongs to another tenant, because row level security
// removed it from the update's reach - and a caller must not be able to tell that apart from a version that
// moved (multi-tenancy.md §2).
func versionConflictIfUntouched(affected int64, id shared.ID, expectedVersion int) error {
	if affected != 0 {
		return nil
	}
	return shared.ErrVersionConflict.
		WithDetail("items.version_conflict").
		WithParams(map[string]string{
			"item_id": id.String(), "expected_version": strconv.Itoa(expectedVersion),
		})
}

// LastOrderKey returns the highest rank among a new item's siblings, or the empty string when it
// would be the first.
func (r ItemRepository) LastOrderKey(ctx context.Context, collectionID, parentID shared.ID) (string, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return "", err
	}

	collection, err := uuidOf(collectionID)
	if err != nil {
		return "", err
	}
	parent, err := optionalUUID(parentID)
	if err != nil {
		return "", err
	}

	key, err := queries.LastWorkItemOrderKey(ctx, sqlc.LastWorkItemOrderKeyParams{
		CollectionID: collection,
		ParentID:     parent,
	})
	if err != nil {
		if IsNoRows(err) {
			// An empty level, not a failure: the first item under a parent has nothing to sort
			// after.
			return "", nil
		}
		return "", shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the last item order key: %w", err))
	}
	return key, nil
}

// Insert writes the item.
//
// One uniqueness is translated and one deliberately is not. The identity: a client that minted
// its own (a CalDAV client's address) and presents one the workspace already holds
// has to hear "taken" rather than "database error", because it is the one thing it can act on -
// look the entry up and update it. The title is not: two items in one collection may
// share one. A shopping list with "milk" on it twice is a list somebody wrote that way, and a
// container's name is the thing that has to be unique because it is how a person navigates.
func (r ItemRepository) Insert(ctx context.Context, item work.WorkItem) (work.WorkItem, error) {
	if err := r.insert(ctx, &item); err != nil {
		return work.WorkItem{}, err
	}
	return item, nil
}

// insert writes the row and takes back what the store assigned.
func (r ItemRepository) insert(ctx context.Context, item *work.WorkItem) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}

	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	collection, err := uuidOf(item.CollectionID)
	if err != nil {
		return err
	}
	parent, err := optionalUUID(item.ParentID)
	if err != nil {
		return err
	}
	createdBy, err := uuidOf(item.CreatedBy)
	if err != nil {
		return err
	}

	bucket, err := optionalUUID(item.BucketID)
	if err != nil {
		return err
	}

	depth, err := columnDepth(item.Depth)
	if err != nil {
		return err
	}

	number, err := queries.InsertWorkItem(ctx, sqlc.InsertWorkItemParams{
		ID:              id,
		CollectionID:    collection,
		Type:            sqlc.ItemType(item.Type),
		ParentID:        parent,
		Path:            item.Path,
		Depth:           depth,
		Title:           item.Title,
		Amount:          optionalText(item.Amount),
		Notes:           optionalText(item.Notes),
		BucketID:        bucket,
		OrderKey:        item.OrderKey,
		StartAt:         optionalTimestamp(item.StartAt),
		ContentLanguage: optionalText(item.ContentLanguage),
		CalendarUid:     optionalText(item.CalendarUID),
		CreatedBy:       createdBy,
		CreatedAt:       timestampOf(item.CreatedAt),
		EntryType:       optionalText(item.EntryType),
		Status:          optionalText(item.Status),
		Level:           optionalText(work.StoredLevel(item.Level)),
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			switch pgErr.ConstraintName {
			case workItemPrimaryKey:
				return shared.ErrConflict.
					WithDetail("items.id_taken").
					WithFields(shared.FieldError{Path: "/id", Code: "items.id_taken"})
			case workItemCalendarUIDIndex:
				// The same answer for the same reason: a calendar client whose UID the
				// workspace already holds has an entry to look up, not an error to retry.
				return shared.ErrConflict.
					WithDetail("items.calendar_uid_taken").
					WithFields(shared.FieldError{Path: "/calendar_uid", Code: "items.calendar_uid_taken"})
			}
		}
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the work item: %w", err))
	}
	item.Number = int64Of(number)
	return nil
}

// Subtree reads everything below one entry, parents before their children.
//
// One row beyond the caller's limit is asked for, so that the caller can tell a subtree that fits
// from one that does not: the statement answering exactly `limit` rows says nothing about whether
// there is a row after them.
func (r ItemRepository) Subtree(
	ctx context.Context, item work.WorkItem, limit int,
) ([]work.WorkItem, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return nil, err
	}
	if limit < 0 || limit > math.MaxInt32-1 {
		return nil, shared.ErrInternal.
			WithDetail("items.subtree_limit_invalid").
			WithParams(map[string]string{"limit": strconv.Itoa(limit)})
	}

	rows, err := queries.SubtreeOfWorkItem(ctx, sqlc.SubtreeOfWorkItemParams{
		PathPrefix: item.Path,
		ItemID:     id,
		RowLimit:   int32(limit) + 1,
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the subtree of %s: %w", item.ID, err))
	}

	subtree := make([]work.WorkItem, 0, len(rows))
	for _, row := range rows {
		descendant, err := itemFrom(sqlc.FindWorkItemRow(row))
		if err != nil {
			return nil, err
		}
		subtree = append(subtree, descendant)
	}
	return subtree, nil
}

// InsertCopy writes an entry that carries another one's description.
func (r ItemRepository) InsertCopy(ctx context.Context, duplicate repository.Copy) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}

	item := duplicate.Item
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	collection, err := uuidOf(item.CollectionID)
	if err != nil {
		return err
	}
	parent, err := optionalUUID(item.ParentID)
	if err != nil {
		return err
	}
	bucket, err := optionalUUID(item.BucketID)
	if err != nil {
		return err
	}
	assignee, err := optionalUUID(item.AssigneeID)
	if err != nil {
		return err
	}
	createdBy, err := uuidOf(item.CreatedBy)
	if err != nil {
		return err
	}
	depth, err := columnDepth(item.Depth)
	if err != nil {
		return err
	}
	fields, refs, err := customDocumentsOf(duplicate)
	if err != nil {
		return err
	}

	params := sqlc.InsertWorkItemCopyParams{
		ID:              id,
		CollectionID:    collection,
		Type:            sqlc.ItemType(item.Type),
		ParentID:        parent,
		Path:            item.Path,
		Depth:           depth,
		Title:           item.Title,
		Amount:          optionalText(item.Amount),
		Notes:           optionalText(item.Notes),
		BucketID:        bucket,
		OrderKey:        item.OrderKey,
		AssigneeID:      assignee,
		StartAt:         optionalTimestamp(item.StartAt),
		CustomFields:    fields,
		CustomFieldRefs: refs,
		ContentLanguage: optionalText(item.ContentLanguage),
		EntryType:       optionalText(item.EntryType),
		Status:          optionalText(item.Status),
		Level:           optionalText(work.StoredLevel(item.Level)),
		CreatedBy:       createdBy,
		CreatedAt:       timestampOf(item.CreatedAt),
	}
	if item.Due != nil {
		params.DueAt = timestampOf(item.Due.At)
		dateOnly := item.Due.DateOnly
		params.DueDateOnly = &dateOnly
		if item.Due.TimeZone != "" {
			zone := item.Due.TimeZone
			params.DueTimeZone = &zone
		}
	}
	if item.ArchivedAt != nil {
		params.ArchivedAt = timestampOf(*item.ArchivedAt)
	}
	if item.Cover != nil {
		kind := string(item.Cover.Kind)
		params.CoverKind = &kind
		if item.Cover.ColorToken != "" {
			token := item.Cover.ColorToken
			params.CoverColorToken = &token
		}
		if params.CoverMediaID, err = optionalUUID(item.Cover.MediaID); err != nil {
			return err
		}
	}

	if err := queries.InsertWorkItemCopy(ctx, params); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the copy of the work item: %w", err))
	}
	return nil
}

// customDocumentsOf renders the copy's custom fields and the definitions they belong to as the two
// jsonb documents the row carries.
//
// A value whose definition the caller did not name is refused rather than written: the reference is
// what a read resolves a value through, and a value standing behind nothing would be invisible to
// every read while occupying the key. Both documents are always written, as `{}` for an
// entry carrying nothing, because the columns are NOT NULL.
func customDocumentsOf(duplicate repository.Copy) (fields, refs []byte, err error) {
	values := map[string]any{}
	references := map[string]string{}

	for key, value := range duplicate.Item.CustomFields {
		definition, named := duplicate.FieldDefinitions[key]
		if !named || definition.IsZero() {
			return nil, nil, shared.ErrInternal.
				WithDetail("items.custom_field_reference_missing").
				WithParams(map[string]string{"key": key})
		}
		values[key] = value
		references[key] = definition.String()
	}

	if fields, err = json.Marshal(values); err != nil {
		// Every value here passed the domain's validation, so it has a JSON spelling. Reaching
		// this is a defect rather than input (security.md §9).
		return nil, nil, shared.ErrInternal.WithDetail("items.custom_fields_unserialisable").WithCause(err)
	}
	if refs, err = json.Marshal(references); err != nil {
		return nil, nil, shared.ErrInternal.WithDetail("items.custom_fields_unserialisable").WithCause(err)
	}
	return fields, refs, nil
}

// columnDepth narrows the depth to the column's width.
//
// Refused rather than clamped, unlike the pool and batch sizes elsewhere in this package. Those
// are settings, where the nearest permitted value is the helpful answer; this is a derived value
// bounded by the capability profiles, so one that does not fit means the derivation is broken -
// and a clamped depth would write a row whose position is a lie.
func columnDepth(depth int) (int32, error) {
	if depth < 1 || depth > math.MaxInt32 {
		return 0, shared.ErrInternal.
			WithDetail("items.depth_inconsistent").
			WithParams(map[string]string{"depth": strconv.Itoa(depth)})
	}
	return int32(depth), nil
}

// dueFrom folds the three schedule columns back into the one value they store. The flag
// and the zone mean nothing without the instant, and the table's CHECK guarantees they are never
// stored without one - so a row with no instant answers no due date at all.
func dueFrom(at pgtype.Timestamptz, dateOnly bool, zone *string) *work.DueDate {
	instant := optionalTime(at)
	if instant == nil {
		return nil
	}
	return &work.DueDate{At: instant.UTC(), DateOnly: dateOnly, TimeZone: stringFrom(zone)}
}

// optionalTimestamp is timestampOf for an instant that may be absent: nil reaches the column as
// NULL rather than as the zero time, which would be a moment in the year one.
func optionalTimestamp(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}
	return timestampOf(*value)
}

func itemFrom(row sqlc.FindWorkItemRow) (work.WorkItem, error) {
	id, err := idFrom(row.ID)
	if err != nil {
		return work.WorkItem{}, err
	}
	partOf, err := optionalID(row.PartOfID)
	if err != nil {
		return work.WorkItem{}, err
	}
	tenantID, err := idFrom(row.TenantID)
	if err != nil {
		return work.WorkItem{}, err
	}
	collectionID, err := idFrom(row.CollectionID)
	if err != nil {
		return work.WorkItem{}, err
	}
	createdBy, err := idFrom(row.CreatedBy)
	if err != nil {
		return work.WorkItem{}, err
	}
	parentID, err := optionalID(row.ParentID)
	if err != nil {
		return work.WorkItem{}, err
	}
	completedBy, err := optionalID(row.CompletedBy)
	if err != nil {
		return work.WorkItem{}, err
	}
	trashBatchID, err := optionalID(row.TrashBatchID)
	if err != nil {
		return work.WorkItem{}, err
	}
	bucketID, err := optionalID(row.BucketID)
	if err != nil {
		return work.WorkItem{}, err
	}
	assigneeID, err := optionalID(row.AssigneeID)
	if err != nil {
		return work.WorkItem{}, err
	}
	cover, err := coverFrom(row.CoverKind, row.CoverColorToken, row.CoverMediaID)
	if err != nil {
		return work.WorkItem{}, err
	}
	customFields, err := customFieldsFrom(row.CustomFields)
	if err != nil {
		return work.WorkItem{}, err
	}
	recurrenceRuleID, err := optionalID(row.RecurrenceRuleID)
	if err != nil {
		return work.WorkItem{}, err
	}
	recurrenceSourceID, err := optionalID(row.RecurrenceSourceID)
	if err != nil {
		return work.WorkItem{}, err
	}

	originJumbleID, err := optionalID(row.OriginJumbleID)
	if err != nil {
		return work.WorkItem{}, err
	}

	return work.WorkItem{
		ID:           id,
		TenantID:     tenantID,
		CollectionID: collectionID,
		Type:         work.ItemType(row.Type),
		ParentID:     parentID,
		Path:         row.Path,
		Depth:        int(row.Depth),
		Title:        row.Title,
		Amount:       stringFrom(row.Amount),
		Notes:        stringFrom(row.Notes),
		Completion: work.Completion{
			IsCompleted: row.IsCompleted,
			CompletedAt: optionalTime(row.CompletedAt),
			CompletedBy: completedBy,
		},
		CompletionCount:    int(row.CompletionCount),
		BucketID:           bucketID,
		OrderKey:           row.OrderKey,
		AssigneeID:         assigneeID,
		StartAt:            optionalTime(row.StartAt),
		Due:                dueFrom(row.DueAt, row.DueDateOnly, row.DueTimeZone),
		Cover:              cover,
		CustomFields:       customFields,
		ContentLanguage:    stringFrom(row.ContentLanguage),
		CalendarUID:        stringFrom(row.CalendarUid),
		RecurrenceRuleID:   recurrenceRuleID,
		RecurrenceSourceID: recurrenceSourceID,
		OriginJumbleID:     originJumbleID,
		Retention:          retentionFrom(row),
		ArchivedAt:         optionalTime(row.ArchivedAt),
		DeletedAt:          optionalTime(row.DeletedAt),
		TrashBatchID:       trashBatchID,
		CreatedBy:          createdBy,
		CreatedAt:          timeFrom(row.CreatedAt),
		UpdatedAt:          timeFrom(row.UpdatedAt),
		Version:            int(row.Version),
		Number:             int64Of(row.Number),
		EntryType:          stringFrom(row.EntryType),
		Status:             stringFrom(row.Status),
		Level:              stringFrom(row.Level),
		PartOf:             partOf,
	}, nil
}

// retentionFrom is what a retention rule has announced about an entry, and nil while none has.
//
// Two shapes reach a client: a date and an action, which is an announcement, and an action and a
// reason with no date, which is an announcement something is holding back (migration 0041). An
// action with neither is a stage that has acted and a chain that has not announced its next one -
// nothing to say yet.
func retentionFrom(row sqlc.FindWorkItemRow) *work.RetentionState {
	if row.RetentionAction == nil {
		return nil
	}
	policyID, err := optionalID(row.RetentionRuleID)
	if err != nil {
		return nil
	}

	state := work.RetentionState{
		Action: *row.RetentionAction, PolicyID: policyID,
		BlockedBy: stringFrom(row.RetentionBlockedBy),
	}
	if at := optionalTime(row.RetentionPendingUntil); at != nil {
		state.EffectiveAt = *at
	}
	// An entry with neither a date nor a reason is one a stage has acted on and whose rule still
	// owns it - the chain's next stage has not announced anything yet, so there is nothing to say.
	if state.EffectiveAt.IsZero() && !state.RetentionBlocked() {
		return nil
	}
	return &state
}

// ClaimDueSoon takes the entries whose deadline has come within the lead and stamps them as
// announced, in one statement.
func (r ItemRepository) ClaimDueSoon(
	ctx context.Context, now, threshold time.Time, limit int,
) ([]repository.DueAnnouncement, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := queries.ClaimDueSoonItems(ctx, sqlc.ClaimDueSoonItemsParams{
		Now:       timestampOf(now),
		Threshold: timestampOf(threshold),
		//nolint:gosec // G115: the batch is this process's own constant, not a value from a request
		BatchSize: int32(limit),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("claiming the entries due soon: %w", err))
	}

	claimed := make([]repository.DueAnnouncement, 0, len(rows))
	for _, row := range rows {
		announcement, err := announcementFrom(
			row.ID, row.TenantID, row.CollectionID, row.DueAt, row.DueDateOnly, row.DueTimeZone)
		if err != nil {
			return nil, err
		}
		claimed = append(claimed, announcement)
	}
	return claimed, nil
}

// ClaimOverdue takes the entries whose deadline has passed with the work not done.
func (r ItemRepository) ClaimOverdue(
	ctx context.Context, now time.Time, limit int,
) ([]repository.DueAnnouncement, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := queries.ClaimOverdueItems(ctx, sqlc.ClaimOverdueItemsParams{
		Now: timestampOf(now),
		//nolint:gosec // G115: the batch is this process's own constant, not a value from a request
		BatchSize: int32(limit),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("claiming the overdue entries: %w", err))
	}

	claimed := make([]repository.DueAnnouncement, 0, len(rows))
	for _, row := range rows {
		announcement, err := announcementFrom(
			row.ID, row.TenantID, row.CollectionID, row.DueAt, row.DueDateOnly, row.DueTimeZone)
		if err != nil {
			return nil, err
		}
		claimed = append(claimed, announcement)
	}
	return claimed, nil
}

// NextDueAnnouncement answers when the tenant next owes an announcement.
func (r ItemRepository) NextDueAnnouncement(
	ctx context.Context, lead time.Duration,
) (*time.Time, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}

	next, err := queries.NextDueAnnouncement(ctx, lead.Seconds())
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the tenant's next announcement: %w", err))
	}
	return optionalTime(next), nil
}

// announcementFrom maps a claimed row onto what the announcement carries, through the same mapper
// every other read of the trio uses - so a scan and a read cannot disagree about what a due date
// is.
func announcementFrom(
	id, tenantID, collectionID pgtype.UUID, dueAt pgtype.Timestamptz,
	dateOnly bool, zone *string,
) (repository.DueAnnouncement, error) {
	itemID, err := idFrom(id)
	if err != nil {
		return repository.DueAnnouncement{}, err
	}
	tenant, err := idFrom(tenantID)
	if err != nil {
		return repository.DueAnnouncement{}, err
	}
	collection, err := idFrom(collectionID)
	if err != nil {
		return repository.DueAnnouncement{}, err
	}
	if !dueAt.Valid {
		return repository.DueAnnouncement{}, shared.ErrInternal.WithDetail("postgres.row_incoherent")
	}

	due := dueFrom(dueAt, dateOnly, zone)
	if due == nil {
		return repository.DueAnnouncement{}, shared.ErrInternal.
			WithDetail("postgres.row_incoherent").
			WithCause(fmt.Errorf("the due date of entry %s does not read as one", itemID))
	}

	return repository.DueAnnouncement{
		ItemID: itemID, TenantID: tenant, CollectionID: collection, Due: *due,
	}, nil
}

// RecordOrigin writes the provenance a conversion records: which jumble entry the item
// came from. Set exactly once - the guard is in the statement - and false reports that another
// conversion, or nothing, already owns the row.
func (r ItemRepository) RecordOrigin(ctx context.Context, itemID, entryID shared.ID) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}

	id, err := uuidOf(itemID)
	if err != nil {
		return false, err
	}
	origin, err := uuidOf(entryID)
	if err != nil {
		return false, err
	}

	changed, err := queries.SetWorkItemOrigin(ctx, sqlc.SetWorkItemOriginParams{
		ID: id, OriginJumbleID: origin,
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording the origin of item %s: %w", itemID, err))
	}
	return changed == 1, nil
}
