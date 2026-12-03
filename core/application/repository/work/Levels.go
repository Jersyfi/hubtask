// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Levels stores a workspace's levels (UC-WRK-47). A workspace without a level of its own has no
// row; its system levels are the domain's (work.SystemLevels) until the first level of its own
// writes their rows.
type Levels interface {
	// List returns the workspace's rows in rank order, archived ones included.
	List(ctx context.Context) ([]work.LevelDefinition, error)

	// Find returns the row of a key, or ErrNotFound.
	Find(ctx context.Context, key string) (work.LevelDefinition, error)

	// LockVocabulary takes the workspace's vocabulary lock, which every write of a level or an
	// entry type takes before it checks a key or a bound.
	LockVocabulary(ctx context.Context) error

	// KeyTaken reports whether a level or an entry type of the workspace holds the key.
	KeyTaken(ctx context.Context, key string) (bool, error)

	// Insert writes a new row; a key taken comes back as `levels.key_taken`.
	Insert(ctx context.Context, level work.LevelDefinition) error

	// InsertSystemLevels writes the system rows a workspace does not hold yet.
	InsertSystemLevels(ctx context.Context, levels []work.LevelDefinition, now time.Time) error

	// Update writes a row whole, or reports a version conflict.
	Update(ctx context.Context, level work.LevelDefinition, expectedVersion int) error

	// Delete removes a level of the workspace's own; a missing one is ErrNotFound.
	Delete(ctx context.Context, key string) error

	// InUse reports whether an entry (trashed ones included), an entry type, a stored ladder or a
	// saved view names the level.
	InUse(ctx context.Context, key string) (bool, error)

	// InLadder reports whether a stored ladder names the level.
	InLadder(ctx context.Context, key string) (bool, error)

	// OfHubInCollection reports whether an entry of the collection, trashed ones included, or the
	// collection's own ladder names a level of the hub's own.
	OfHubInCollection(ctx context.Context, collection, hub shared.ID) (bool, error)

	// Ladders answers every stored ladder of the workspace: its structure's, its containers' and
	// its presets', each with the container that holds it.
	Ladders(ctx context.Context) ([]work.StoredLadder, error)

	// CountPartsBrokenByRank counts, per collection, the living entries whose parent in another
	// place stands on one of the pairs of levels.
	CountPartsBrokenByRank(ctx context.Context, pairs []work.LevelPair) ([]work.PartsBroken, error)
}
