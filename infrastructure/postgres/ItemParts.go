// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

// Lock holds the entry's row until the transaction ends.
func (r ItemRepository) Lock(ctx context.Context, itemID shared.ID) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(itemID)
	if err != nil {
		return err
	}
	if _, err := queries.LockWorkItem(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return shared.ErrNotFound.WithDetail("items.not_found")
		}
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("locking %s: %w", itemID, err))
	}
	return nil
}

// Chain walks upwards from an entry over tree parents and parents in other places together.
func (r ItemRepository) Chain(ctx context.Context, from shared.ID) ([]shared.ID, bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, false, err
	}
	id, err := uuidOf(from)
	if err != nil {
		return nil, false, err
	}
	rows, err := queries.PartOfChain(ctx, id)
	if err != nil {
		return nil, false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("walking up from %s: %w", from, err))
	}
	chain := make([]shared.ID, 0, len(rows))
	ended := false
	for _, row := range rows {
		step, err := idFrom(row.ID)
		if err != nil {
			return nil, false, err
		}
		chain = append(chain, step)
		ended = row.Top
	}
	return chain, ended, nil
}

// SetPartOf writes the entry's parent in another place alone.
func (r ItemRepository) SetPartOf(ctx context.Context, item work.WorkItem, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(item.ID)
	if err != nil {
		return err
	}
	partOf, err := optionalUUID(item.PartOf)
	if err != nil {
		return err
	}
	affected, err := queries.SetWorkItemPartOf(ctx, sqlc.SetWorkItemPartOfParams{
		PartOfID:  partOf,
		UpdatedAt: timestampOf(item.UpdatedAt),
		ID:        id,
		//nolint:gosec // G115: a version is a row counter, bounded by the number of updates a row has had
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("writing the parent in another place of %s: %w", item.ID, err))
	}
	return versionConflictIfUntouched(affected, item.ID, expectedVersion)
}

// ChildProgress counts each entry's children, readable bounding them where it is not nil.
func (r ItemRepository) ChildProgress(ctx context.Context, ids, readable []shared.ID) (map[shared.ID]work.Progress, error) {
	counted := map[shared.ID]work.Progress{}
	if len(ids) == 0 || (readable != nil && len(readable) == 0) {
		return counted, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	bound, err := uuidsOf(readable)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ChildProgress(ctx, sqlc.ChildProgressParams{Ids: keys, Readable: bound})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting the children of %d entries: %w", len(ids), err))
	}
	for _, row := range rows {
		parent, err := idFrom(row.ParentID)
		if err != nil {
			return nil, err
		}
		counted[parent] = work.Progress{Done: int(row.Done), Total: int(row.Total)}
	}
	return counted, nil
}

// PartProgress counts the parts naming each entry, per collection.
func (r ItemRepository) PartProgress(ctx context.Context, ids []shared.ID) ([]repository.PartCount, error) {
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
	rows, err := queries.PartProgress(ctx, keys)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting the parts of %d entries: %w", len(ids), err))
	}
	counts := make([]repository.PartCount, 0, len(rows))
	for _, row := range rows {
		parent, err := idFrom(row.PartOfID)
		if err != nil {
			return nil, err
		}
		collection, err := idFrom(row.CollectionID)
		if err != nil {
			return nil, err
		}
		counts = append(counts, repository.PartCount{
			PartOf: parent, CollectionID: collection,
			Progress: work.Progress{Done: int(row.Done), Total: int(row.Total)},
		})
	}
	return counts, nil
}

// ListParts answers a page of the parts naming one entry in the collections named.
func (r ItemRepository) ListParts(
	ctx context.Context, parentID shared.ID, collections []shared.ID, page repository.Page,
) (repository.ItemPage, error) {
	if len(collections) == 0 {
		return repository.ItemPage{Items: []work.WorkItem{}}, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return repository.ItemPage{}, err
	}
	parent, err := uuidOf(parentID)
	if err != nil {
		return repository.ItemPage{}, err
	}
	keys, err := uuidsOf(collections)
	if err != nil {
		return repository.ItemPage{}, err
	}
	from, err := cursorAfter(r.cursors, page.Cursor)
	if err != nil {
		return repository.ItemPage{}, err
	}
	rows, err := queries.ListWorkItemParts(ctx, sqlc.ListWorkItemPartsParams{
		PartOfID: parent, Collections: keys,
		CursorOrderKey: from.sortKey, CursorID: from.id, PageSize: pageProbe(page.Size),
	})
	if err != nil {
		return repository.ItemPage{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("listing the parts of %s: %w", parentID, err))
	}
	out := repository.ItemPage{Items: make([]work.WorkItem, 0, len(rows))}
	for _, row := range rows {
		item, err := itemFrom(sqlc.FindWorkItemRow(row))
		if err != nil {
			return repository.ItemPage{}, err
		}
		out.Items = append(out.Items, item)
	}
	out.Items, out.Info = pageOf(out.Items, page.Size, r.cursors, func(last work.WorkItem) security.Position {
		return security.At(last.OrderKey, last.ID)
	})
	return out, nil
}

// ClearPartsOfPurged clears the parent in another place of the parts naming entries about to go.
func (r TrashRepository) ClearPartsOfPurged(ctx context.Context, ids []shared.ID, at time.Time) ([]repository.ClearedPart, error) {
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
	rows, err := queries.ClearPartsOfPurged(ctx, sqlc.ClearPartsOfPurgedParams{UpdatedAt: timestampOf(at), Ids: keys})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("clearing the parts of %d entries: %w", len(ids), err))
	}
	cleared := make([]repository.ClearedPart, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		was, err := idFrom(row.WasPartOfID)
		if err != nil {
			return nil, err
		}
		cleared = append(cleared, repository.ClearedPart{ID: id, Was: was})
	}
	return cleared, nil
}

// DescendantFigures adds up, for each of ids, what lies below it as the reader may read it.
func (r ItemRepository) DescendantFigures(
	ctx context.Context, ids, whole, readable []shared.ID, keys []string,
) (map[shared.ID]repository.DescendantFigure, error) {
	figures := map[shared.ID]repository.DescendantFigure{}
	if len(ids) == 0 || (len(whole) == 0 && len(readable) == 0) {
		return figures, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	anchors, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	collections, err := uuidsOf(whole)
	if err != nil {
		return nil, err
	}
	shown, err := uuidsOf(readable)
	if err != nil {
		return nil, err
	}
	if collections == nil {
		collections = []pgtype.UUID{}
	}
	if shown == nil {
		shown = []pgtype.UUID{}
	}
	if keys == nil {
		keys = []string{}
	}
	rows, err := queries.DescendantFigures(ctx, sqlc.DescendantFiguresParams{
		Whole: collections, Readable: shown, Keys: keys, Ids: anchors,
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("adding up below %d entries: %w", len(ids), err))
	}
	for _, row := range rows {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		figure := figures[id]
		if row.Whole {
			figure.Truncated = int(row.Below) > view.MaxRollupDescendants
			figure.StartMin, figure.StartMax = optionalTime(row.MinStart), optionalTime(row.MaxStart)
			figure.DueMin, figure.DueMax = optionalTime(row.MinDue), optionalTime(row.MaxDue)
		} else if row.Valued > 0 {
			var keyed repository.KeyFigure
			for _, figured := range []struct {
				into  **string
				value pgtype.Numeric
			}{{&keyed.Sum, row.SumNum}, {&keyed.Min, row.MinNum}, {&keyed.Max, row.MaxNum}} {
				spelled, err := decimalOf(figured.value)
				if err != nil {
					return nil, queryFailed("reading a figure below an entry", err)
				}
				*figured.into = &spelled
			}
			if figure.Keys == nil {
				figure.Keys = map[string]repository.KeyFigure{}
			}
			figure.Keys[row.Key] = keyed
		}
		figures[id] = figure
	}
	return figures, nil
}

// decimalOf spells a numeric as the database does, never through a float.
func decimalOf(value pgtype.Numeric) (string, error) {
	text, err := value.Value()
	if err != nil {
		return "", err
	}
	spelled, ok := text.(string)
	if !ok {
		return "", fmt.Errorf("a numeric spelled as %T", text)
	}
	return spelled, nil
}
