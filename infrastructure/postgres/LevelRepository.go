// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// levelKeyIndex is the unique constraint a taken key violates (migration 0451).
const levelKeyIndex = "level_key_uq"

// LevelRepository stores a workspace's levels (UC-WRK-47), through the transaction the unit of
// work opened, so row level security decides whose rows it sees (rule 3).
type LevelRepository struct{}

// NewLevelRepository builds the repository.
func NewLevelRepository() LevelRepository { return LevelRepository{} }

// List returns the workspace's rows in rank order.
func (r LevelRepository) List(ctx context.Context) ([]work.LevelDefinition, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListLevels(ctx)
	if err != nil {
		return nil, levelError(err, "listing the levels")
	}
	levels := make([]work.LevelDefinition, 0, len(rows))
	for _, row := range rows {
		level, err := levelFrom(row)
		if err != nil {
			return nil, err
		}
		levels = append(levels, level)
	}
	return levels, nil
}

// Find returns the row of a key; another tenant's row reads as missing (multi-tenancy.md §2).
func (r LevelRepository) Find(ctx context.Context, key string) (work.LevelDefinition, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return work.LevelDefinition{}, err
	}
	row, err := queries.FindLevel(ctx, key)
	if err != nil {
		if IsNoRows(err) {
			return work.LevelDefinition{}, shared.ErrNotFound.WithDetail("levels.not_found")
		}
		return work.LevelDefinition{}, levelError(err, "reading the level")
	}
	return levelFrom(row)
}

// LockVocabulary takes the workspace's row for update.
func (r LevelRepository) LockVocabulary(ctx context.Context) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	if err := queries.LockWorkspaceVocabulary(ctx); err != nil {
		return levelError(err, "taking the vocabulary lock")
	}
	return nil
}

// KeyTaken reports whether a level or an entry type holds the key.
func (r LevelRepository) KeyTaken(ctx context.Context, key string) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	taken, err := queries.VocabularyKeyTaken(ctx, key)
	if err != nil {
		return false, levelError(err, "asking whether the key is taken")
	}
	return taken, nil
}

// Insert writes a new row.
func (r LevelRepository) Insert(ctx context.Context, level work.LevelDefinition) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(level.ID)
	if err != nil {
		return err
	}
	hub, err := optionalUUID(level.HubID)
	if err != nil {
		return err
	}
	translations, err := levelTranslationsColumn(level.Translations)
	if err != nil {
		return err
	}
	err = queries.InsertLevel(ctx, sqlc.InsertLevelParams{
		ID: id, HubID: hub, Key: level.Key, System: level.System, Shape: string(level.Shape),
		Name: level.Name, PluralName: level.PluralName, Translations: translations, Icon: level.Icon,
		RankKey: level.Rank, Children: nonNil(level.Children), Standalone: level.Standalone,
		//nolint:gosec // G115: nests is 0-11, held by the domain and a CHECK
		Nests: int16(level.Nests), Board: level.Board,
		ArchivedAt: optionalTimestamp(level.ArchivedAt), CreatedAt: timestampOf(level.CreatedAt),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == levelKeyIndex {
		return shared.ErrConflict.WithDetail("levels.key_taken").WithParams(map[string]string{"key": level.Key})
	}
	if err != nil {
		return levelError(err, "writing the level")
	}
	return nil
}

// InsertSystemLevels writes the system rows the workspace does not hold yet.
func (r LevelRepository) InsertSystemLevels(ctx context.Context, levels []work.LevelDefinition, now time.Time) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	for _, level := range levels {
		id, err := uuidOf(level.ID)
		if err != nil {
			return err
		}
		if err := queries.InsertSystemLevel(ctx, sqlc.InsertSystemLevelParams{
			ID: id, Key: level.Key, Shape: string(level.Shape), Icon: level.Icon, RankKey: level.Rank,
			Children: nonNil(level.Children), Standalone: level.Standalone, Board: level.Board,
			CreatedAt: timestampOf(now),
		}); err != nil {
			return levelError(err, "writing the system levels")
		}
	}
	return nil
}

// Update writes a row whole under the optimistic lock.
func (r LevelRepository) Update(ctx context.Context, level work.LevelDefinition, expectedVersion int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	translations, err := levelTranslationsColumn(level.Translations)
	if err != nil {
		return err
	}
	affected, err := queries.UpdateLevel(ctx, sqlc.UpdateLevelParams{
		Name: level.Name, PluralName: level.PluralName, Translations: translations, Icon: level.Icon,
		RankKey: level.Rank, Children: nonNil(level.Children), Standalone: level.Standalone,
		//nolint:gosec // G115: as Insert
		Nests: int16(level.Nests), Board: level.Board, ArchivedAt: optionalTimestamp(level.ArchivedAt),
		UpdatedAt: timestampOf(level.UpdatedAt), Key: level.Key,
		//nolint:gosec // G115: a version is a row counter
		ExpectedVersion: int32(expectedVersion),
	})
	if err != nil {
		return levelError(err, "updating the level")
	}
	if affected == 0 {
		return shared.ErrVersionConflict.WithDetail("levels.version_conflict").
			WithParams(map[string]string{"key": level.Key, "expected_version": strconv.Itoa(expectedVersion)})
	}
	return nil
}

// Delete removes a level of the workspace's own; the reference refuses one an entry still names.
func (r LevelRepository) Delete(ctx context.Context, key string) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	affected, err := queries.DeleteLevel(ctx, key)
	if err != nil {
		if isForeignKeyViolation(err) {
			return shared.ErrConflict.WithDetail("levels.in_use").WithParams(map[string]string{"level": key})
		}
		return levelError(err, "deleting the level")
	}
	if affected == 0 {
		return shared.ErrNotFound.WithDetail("levels.not_found")
	}
	return nil
}

// InUse reports whether anything names the level.
func (r LevelRepository) InUse(ctx context.Context, key string) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	inUse, err := queries.LevelInUse(ctx, key)
	if err != nil {
		return false, levelError(err, "asking whether the level is in use")
	}
	return inUse, nil
}

// OfHubInCollection reports whether the collection's entries or its own ladder name a level of
// the hub's own.
func (r LevelRepository) OfHubInCollection(ctx context.Context, collection, hub shared.ID) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	collectionKey, err := uuidOf(collection)
	if err != nil {
		return false, err
	}
	hubKey, err := uuidOf(hub)
	if err != nil {
		return false, err
	}
	bound, err := queries.LevelOfHubInCollection(ctx, sqlc.LevelOfHubInCollectionParams{
		CollectionID: collectionKey, HubID: hubKey,
	})
	if err != nil {
		return false, levelError(err, "asking whether the collection names a level of its hub")
	}
	return bound, nil
}

// InLadder reports whether a stored ladder names the level.
func (r LevelRepository) InLadder(ctx context.Context, key string) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	inLadder, err := queries.LevelInLadder(ctx, key)
	if err != nil {
		return false, levelError(err, "asking whether a ladder names the level")
	}
	return inLadder, nil
}

// ladderRungDocument is a stored rung as the check of a rank reads it: an old rung names only its
// shape and stands for the shape's system level.
type ladderRungDocument struct {
	Type     string   `json:"type"`
	Key      string   `json:"key,omitempty"`
	Children []string `json:"children,omitempty"`
}

// Ladders answers every stored ladder of the workspace with the container that holds it.
func (r LevelRepository) Ladders(ctx context.Context) ([]work.StoredLadder, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListLadders(ctx)
	if err != nil {
		return nil, levelError(err, "reading the stored ladders")
	}
	ladders := make([]work.StoredLadder, 0, len(rows))
	for _, row := range rows {
		var rungs []ladderRungDocument
		if err := json.Unmarshal(row.Ladder, &rungs); err != nil {
			return nil, fmt.Errorf("reading a stored ladder: %w", err)
		}
		place, err := optionalID(row.ContainerID)
		if err != nil {
			return nil, err
		}
		hub, err := optionalID(row.ParentID)
		if err != nil {
			return nil, err
		}
		ladder := work.StoredLadder{
			Rungs: make([]work.LadderRung, 0, len(rungs)),
			Place: work.Container{ID: place, ParentID: hub, Type: work.ContainerType(row.ContainerType)},
		}
		for _, rung := range rungs {
			key := rung.Key
			if key == "" {
				key = work.SystemLevelKey(work.ItemType(rung.Type))
			}
			ladder.Rungs = append(ladder.Rungs, work.LadderRung{Level: key, Children: rung.Children})
		}
		ladders = append(ladders, ladder)
	}
	return ladders, nil
}

// CountPartsBrokenByRank counts, per collection, the living entries whose parent in another place
// stands on one of the pairs.
func (r LevelRepository) CountPartsBrokenByRank(ctx context.Context, pairs []work.LevelPair) ([]work.PartsBroken, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	bound := make([]string, 0, len(pairs))
	for _, pair := range pairs {
		bound = append(bound, string(pair.ChildShape)+":"+pair.ChildLevel+">"+string(pair.ParentShape)+":"+pair.ParentLevel)
	}
	rows, err := queries.CountPartsBrokenByRank(ctx, bound)
	if err != nil {
		return nil, levelError(err, "counting the parents a rank would break")
	}
	counts := make([]work.PartsBroken, 0, len(rows))
	for _, row := range rows {
		collection, err := idFrom(row.CollectionID)
		if err != nil {
			return nil, err
		}
		hub, err := optionalID(row.HubID)
		if err != nil {
			return nil, err
		}
		counts = append(counts, work.PartsBroken{CollectionID: collection, HubID: hub, Count: int(row.Broken)})
	}
	return counts, nil
}

type levelTextColumn struct {
	Name       string `json:"name,omitempty"`
	PluralName string `json:"plural_name,omitempty"`
}

func levelTranslationsColumn(translations map[string]work.LevelText) ([]byte, error) {
	column := make(map[string]levelTextColumn, len(translations))
	for tag, words := range translations {
		column[tag] = levelTextColumn{Name: words.Name, PluralName: words.PluralName}
	}
	out, err := json.Marshal(column)
	if err != nil {
		return nil, levelError(err, "encoding a level's translations")
	}
	return out, nil
}

func levelFrom(row sqlc.Level) (work.LevelDefinition, error) {
	id, err := idFrom(row.ID)
	if err != nil {
		return work.LevelDefinition{}, err
	}
	tenantID, err := idFrom(row.TenantID)
	if err != nil {
		return work.LevelDefinition{}, err
	}
	hub, err := optionalID(row.HubID)
	if err != nil {
		return work.LevelDefinition{}, err
	}
	var column map[string]levelTextColumn
	if err := json.Unmarshal(row.Translations, &column); err != nil {
		return work.LevelDefinition{}, levelError(err, "reading a level's translations")
	}
	translations := make(map[string]work.LevelText, len(column))
	for tag, words := range column {
		translations[tag] = work.LevelText{Name: words.Name, PluralName: words.PluralName}
	}
	return work.LevelDefinition{
		ID: id, TenantID: tenantID, HubID: hub, Key: row.Key, System: row.System,
		Shape: work.ItemType(row.Shape), Name: row.Name, PluralName: row.PluralName,
		Translations: translations, Icon: row.Icon, Rank: row.RankKey, Children: row.Children,
		Standalone: row.Standalone, Nests: int(row.Nests), Board: row.Board,
		ArchivedAt: optionalTime(row.ArchivedAt), CreatedAt: timeFrom(row.CreatedAt),
		UpdatedAt: timeFrom(row.UpdatedAt), Version: int(row.Version),
	}, nil
}

func levelError(err error, what string) error {
	return shared.ErrUnavailable.WithDetail("postgres.query_failed").WithCause(fmt.Errorf("%s: %w", what, err))
}
