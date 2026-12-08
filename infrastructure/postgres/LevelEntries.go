// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"fmt"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

var _ repository.LevelEntries = ItemRepository{}

// CountLevelInCollection answers, per level, the collection's live entries and how many have one below.
func (r ItemRepository) CountLevelInCollection(ctx context.Context, collectionID shared.ID) ([]repository.LevelCount, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	collection, err := uuidOf(collectionID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.CountLevelInCollection(ctx, collection)
	if err != nil {
		return nil, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting the levels of %s: %w", collectionID, err))
	}
	counts := make([]repository.LevelCount, 0, len(rows))
	for _, row := range rows {
		shape := work.ItemType(row.Type)
		counts = append(counts, repository.LevelCount{
			Shape: shape, Level: work.WorkItem{Type: shape, Level: row.Level}.EffectiveLevel(),
			Entries: int(row.Entries), WithChildren: int(row.WithChildren),
		})
	}
	return counts, nil
}

// LevelLinksInCollection answers what the live entries of one level in the collection are linked to.
func (r ItemRepository) LevelLinksInCollection(
	ctx context.Context, collectionID shared.ID, shape work.ItemType, level string,
) (work.LevelLinks, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return work.LevelLinks{}, err
	}
	collection, err := uuidOf(collectionID)
	if err != nil {
		return work.LevelLinks{}, err
	}
	rows, err := queries.LevelLinksInCollection(ctx, sqlc.LevelLinksInCollectionParams{
		CollectionID: collection, Shape: sqlc.ItemType(shape), FromLevel: work.StoredLevel(level),
	})
	if err != nil {
		return work.LevelLinks{}, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the links of a level in %s: %w", collectionID, err))
	}
	var links work.LevelLinks
	for _, row := range rows {
		linked := work.WorkItem{Type: work.ItemType(row.Type), Level: row.Level}.EffectiveLevel()
		switch row.Kind {
		case "CHILD":
			links.Children = append(links.Children, linked)
		case "PARENT":
			links.Parents = append(links.Parents, linked)
		case "ROOT":
			links.Standalone = true
		case "PART_OF":
			links.PartOf = append(links.PartOf, linked)
		case "PART":
			links.Parts = append(links.Parts, linked)
		}
	}
	return links, nil
}

// LevelRunInCollection answers the longest run on the landing levels that holds a moving entry.
func (r ItemRepository) LevelRunInCollection(
	ctx context.Context, collectionID shared.ID, shape work.ItemType, landing, moving []string,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	collection, err := uuidOf(collectionID)
	if err != nil {
		return 0, err
	}
	stored := func(levels []string) []string {
		out := make([]string, 0, len(levels))
		for _, level := range levels {
			out = append(out, work.StoredLevel(level))
		}
		return out
	}
	run, err := queries.LevelRunInCollection(ctx, sqlc.LevelRunInCollectionParams{
		CollectionID: collection, Shape: sqlc.ItemType(shape), Landing: stored(landing), Moving: stored(moving),
	})
	if err != nil {
		return 0, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the runs of a level in %s: %w", collectionID, err))
	}
	return int(run), nil
}

// MoveLevelEntries moves one batch of a level's live entries in the collection to another level.
func (r ItemRepository) MoveLevelEntries(
	ctx context.Context, collectionID shared.ID, shape work.ItemType, from, to string, limit int, at time.Time,
) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	collection, err := uuidOf(collectionID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.MoveLevelEntries(ctx, sqlc.MoveLevelEntriesParams{
		ToLevel: optionalText(work.StoredLevel(to)), UpdatedAt: timestampOf(at), CollectionID: collection,
		Shape: sqlc.ItemType(shape), FromLevel: work.StoredLevel(from), BatchSize: batchSize(limit),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("moving the entries of a level in %s: %w", collectionID, err))
	}
	moved := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		moved = append(moved, id)
	}
	return moved, nil
}
