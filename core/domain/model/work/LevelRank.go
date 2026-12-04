// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"
	"strconv"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// KeyBetween mints a rank key strictly between two others; an empty one is no bound
// (service.OrderKeyBetween).
type KeyBetween func(previous, next string) (string, error)

// shapeDepth orders the shapes by what they carry: a level below carries no more than the one
// above, and nothing stands under a step (L-2).
func shapeDepth(shape ItemType) int {
	switch shape {
	case ItemTask:
		return 0
	case ItemWorkPackage:
		return 1
	default:
		return 2
	}
}

// RankOrder is a workspace's one rank order over its levels, the archived ones and every hub's own
// included (D-2). Only the level that moves gets a new key; no other changes.
type RankOrder struct {
	levels []LevelDefinition
}

// NewRankOrder orders the workspace's levels by rank key, byte by byte. Without rows it is the
// system levels.
func NewRankOrder(levels []LevelDefinition) RankOrder {
	if len(levels) == 0 {
		levels = SystemLevels()
	}
	ordered := slices.Clone(levels)
	slices.SortStableFunc(ordered, func(a, b LevelDefinition) int {
		switch {
		case a.Rank < b.Rank:
			return -1
		case a.Rank > b.Rank:
			return 1
		}
		return 0
	})
	return RankOrder{levels: ordered}
}

// Levels answers every level in rank order, archived ones included.
func (r RankOrder) Levels() []LevelDefinition { return slices.Clone(r.levels) }

// InUse answers the levels not archived, in rank order.
func (r RankOrder) InUse() []LevelDefinition {
	var out []LevelDefinition
	for _, l := range r.levels {
		if !l.Archived() {
			out = append(out, l)
		}
	}
	return out
}

// Find answers the level of a key.
func (r RankOrder) Find(key string) (LevelDefinition, bool) {
	i := slices.IndexFunc(r.levels, func(l LevelDefinition) bool { return l.Key == key })
	if i < 0 {
		return LevelDefinition{}, false
	}
	return r.levels[i], true
}

// Above reports whether level a ranks strictly higher than b. An unknown key ranks nowhere.
func (r RankOrder) Above(a, b string) bool {
	la, okA := r.Find(a)
	lb, okB := r.Find(b)
	return okA && okB && la.Rank < lb.Rank
}

// Position answers the level's place among the levels the reader may read, 0 highest, so a hub's
// own level the reader cannot see leaves no gap; -1 for a key it does not hold or cannot read.
func (r RankOrder) Position(key string, readable func(LevelDefinition) bool) int {
	position := 0
	for _, l := range r.levels {
		if readable != nil && !readable(l) {
			continue
		}
		if l.Key == key {
			return position
		}
		position++
	}
	return -1
}

// Seen turns a position counted among the levels in use a writer sees into one among every level
// in use: just above the seen level at that position, or just below the last seen one. key, the
// level that moves, counts in neither. A level the writer does not see keeps its place, and so does
// a level sent to the position it already holds.
func (r RankOrder) Seen(at int, key string, seen func(LevelDefinition) bool) int {
	inUse := r.InUse()
	if own := r.Position(key, func(l LevelDefinition) bool { return !l.Archived() && seen(l) }); own >= 0 && own == at {
		return slices.IndexFunc(inUse, func(l LevelDefinition) bool { return l.Key == key })
	}
	others := slices.DeleteFunc(inUse, func(l LevelDefinition) bool { return l.Key == key })
	counted, below := 0, 0
	for i, l := range others {
		if !seen(l) {
			continue
		}
		if counted >= at {
			return i
		}
		counted, below = counted+1, i+1
	}
	return below
}

// Insert places a new level at a position among the levels in use - above, between or below -
// and gives it a key between its new neighbours' (L-9). It checks the bounds: at most
// MaxWorkspaceLevels in use, and the installation's bound where tighter (levels.bound); at most
// MaxHubLevels of a hub's own.
func (r RankOrder) Insert(level LevelDefinition, at, bound int, between KeyBetween) (LevelDefinition, error) {
	if _, taken := r.Find(level.Key); taken {
		return LevelDefinition{}, r.KeyTaken(level.Key, level.HubID)
	}
	inUse := r.InUse()
	if err := checkLevelBounds(inUse, level.HubID, bound); err != nil {
		return LevelDefinition{}, err
	}
	placed, err := r.placeAt(inUse, level, at, between)
	if err != nil {
		return LevelDefinition{}, err
	}
	return placed, nil
}

// KeyTaken is the refusal of a new level whose key is held: levels.key_taken_in_hub where another
// hub's own level holds it, so a person learns why a key the workspace's list does not show is
// taken; levels.key_taken otherwise.
func (r RankOrder) KeyTaken(key string, hub shared.ID) error {
	code := "levels.key_taken"
	if held, found := r.Find(key); found && !held.HubID.IsZero() && held.HubID != hub {
		code = "levels.key_taken_in_hub"
	}
	return shared.ErrConflict.WithDetail(code).WithParams(map[string]string{"key": key})
}

// Planned answers the order with a level not yet made placed as Insert places it, its key and
// shape checked as its create checks them: a configuration document that creates a level and names
// it in a ladder is previewed in one step. Nothing is stored; r is unchanged.
func (r RankOrder) Planned(level LevelDefinition, at, bound int, between KeyBetween) (RankOrder, error) {
	if !levelKeyPattern.MatchString(level.Key) {
		return RankOrder{}, levelInvalid("/key", "levels.key_malformed")
	}
	if IsSystemLevelKey(level.Key) {
		return RankOrder{}, levelInvalid("/key", "levels.key_reserved")
	}
	if !level.Shape.Valid() {
		return RankOrder{}, levelInvalid("/shape", "levels.shape_order")
	}
	children, standalone, nests, board := level.Children, level.Standalone, level.Nests, level.Board
	checked, err := level.with(LevelChange{Children: &children, Standalone: &standalone, Nests: &nests, Board: &board}, nil)
	if err != nil {
		return RankOrder{}, err
	}
	placed, err := r.Insert(checked, at, bound, between)
	if err != nil {
		return RankOrder{}, err
	}
	return NewRankOrder(append(r.Levels(), placed)), nil
}

// Move gives a level a new position among the levels in use. A system level moves only among the
// levels of its shape (levels.system_rank).
func (r RankOrder) Move(key string, to int, between KeyBetween) (LevelDefinition, error) {
	level, ok := r.Find(key)
	if !ok {
		return LevelDefinition{}, shared.ErrNotFound.WithDetail("levels.not_found")
	}
	others := slices.DeleteFunc(r.InUse(), func(l LevelDefinition) bool { return l.Key == key })
	moved, err := r.placeAt(others, level, to, between)
	if err != nil {
		if level.System && shared.AsError(err) != nil && shared.AsError(err).DetailCode == "levels.shape_order" {
			return LevelDefinition{}, shared.ErrValidation.WithDetail("levels.system_rank").
				WithParams(map[string]string{"level": key})
		}
		return LevelDefinition{}, err
	}
	// The levels that name it as a child still have to rank above it, and those it names below.
	order := NewRankOrder(append(others, moved))
	for _, l := range order.InUse() {
		if err := order.CheckChildren(l); err != nil {
			return LevelDefinition{}, err
		}
	}
	return moved, nil
}

// Unarchive checks that a level taken out of the archive fits the bounds again.
func (r RankOrder) Unarchive(level LevelDefinition, bound int) error {
	others := slices.DeleteFunc(r.InUse(), func(l LevelDefinition) bool { return l.Key == level.Key })
	return checkLevelBounds(others, level.HubID, bound)
}

func (r RankOrder) placeAt(inUse []LevelDefinition, level LevelDefinition, at int, between KeyBetween) (LevelDefinition, error) {
	at = max(0, min(at, len(inUse)))
	sequence := slices.Insert(slices.Clone(inUse), at, level)
	for i := 1; i < len(sequence); i++ {
		if shapeDepth(sequence[i].Shape) < shapeDepth(sequence[i-1].Shape) {
			return LevelDefinition{}, shared.ErrValidation.WithDetail("levels.shape_order").
				WithParams(map[string]string{"level": sequence[i-1].Key, "child_level": sequence[i].Key})
		}
	}
	// The neighbours among every level, archived ones included, so no two keys coincide.
	var previous, next string
	if at > 0 {
		previous = inUse[at-1].Rank
	}
	if at < len(inUse) {
		next = inUse[at].Rank
	}
	for _, l := range r.levels {
		if l.Key == level.Key {
			continue
		}
		if l.Rank > previous && (next == "" || l.Rank < next) {
			// An archived level between the two neighbours: stay above it.
			next = l.Rank
			break
		}
	}
	key, err := between(previous, next)
	if err != nil {
		return LevelDefinition{}, err
	}
	placed := level
	placed.Rank = key
	order := NewRankOrder(append(slices.Clone(r.levelsWithout(level.Key)), placed))
	if err := order.CheckChildren(placed); err != nil {
		return LevelDefinition{}, err
	}
	return placed, nil
}

func (r RankOrder) levelsWithout(key string) []LevelDefinition {
	return slices.DeleteFunc(slices.Clone(r.levels), func(l LevelDefinition) bool { return l.Key == key })
}

// CheckChildren checks a level's children: each a level of the workspace (levels.unknown), of an
// equal or smaller shape (levels.shape_order), ranked below it (levels.rank_order).
func (r RankOrder) CheckChildren(level LevelDefinition) error {
	for _, key := range level.Children {
		child, ok := r.Find(key)
		if !ok {
			return shared.ErrValidation.WithDetail("levels.unknown").WithParams(map[string]string{"key": key})
		}
		if shapeDepth(child.Shape) < shapeDepth(level.Shape) || level.Shape == ItemActivity {
			return shared.ErrValidation.WithDetail("levels.shape_order").
				WithParams(map[string]string{"level": level.Key, "child_level": key})
		}
		if child.Rank <= level.Rank {
			return shared.ErrValidation.WithDetail("levels.rank_order").
				WithParams(map[string]string{"level": level.Key, "child_level": key})
		}
	}
	return nil
}

func checkLevelBounds(inUse []LevelDefinition, hub shared.ID, bound int) error {
	if len(inUse)+1 > MaxWorkspaceLevels {
		return shared.ErrConflict.WithDetail("levels.workspace_full").
			WithParams(map[string]string{"maximum": strconv.Itoa(MaxWorkspaceLevels)})
	}
	if bound > 0 && bound < MaxWorkspaceLevels && len(inUse)+1 > bound {
		return shared.ErrValidation.WithDetail("levels.bound").
			WithParams(map[string]string{"maximum": strconv.Itoa(bound)})
	}
	if hub.IsZero() {
		return nil
	}
	own := 0
	for _, l := range inUse {
		if l.HubID == hub {
			own++
		}
	}
	if own+1 > MaxHubLevels {
		return shared.ErrConflict.WithDetail("levels.hub_full").
			WithParams(map[string]string{"maximum": strconv.Itoa(MaxHubLevels)})
	}
	return nil
}
