// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// MaxPartOfChain bounds the walk upwards over tree parents and parents in other places together: a
// walk not ended by then counts as a loop (links.cycle).
const MaxPartOfChain = 30

// PartOfAllowed decides whether parent may become child's parent in another place (UC-WRK-48,
// D-10). chain is the walk upwards from parent - tree parents and parents in other places together,
// at most MaxPartOfChain steps -, ended reports whether it reached the top. The caller asked for
// READ on the parent first, so nothing here speaks of an entry the reader cannot see.
func PartOfAllowed(child, parent WorkItem, rank RankOrder, chain []shared.ID, ended bool) error {
	if !child.PartOf.IsZero() && child.PartOf != parent.ID {
		return shared.ErrConflict.WithDetail("links.cardinality")
	}
	if !child.ParentID.IsZero() {
		return shared.ErrConflict.WithDetail("links.part_of_has_parent")
	}
	if child.CollectionID == parent.CollectionID {
		return shared.ErrValidation.WithDetail("links.part_of_same_collection")
	}
	if child.ID == parent.ID || slices.Contains(chain, child.ID) || !ended {
		return shared.ErrConflict.WithDetail("links.cycle")
	}
	if !rank.Above(parent.EffectiveLevel(), child.EffectiveLevel()) {
		return partOfLevel(child.EffectiveLevel())
	}
	return nil
}

// RankHolds checks the rank both ways for an entry about to stand on level (decided, every path
// that changes a level): it still ranks below its parent in another place, whose level is partOf
// (empty for none), and still above every part naming it, whose levels are parts.
func RankHolds(level, partOf string, parts []string, rank RankOrder) error {
	if partOf != "" && !rank.Above(partOf, level) {
		return partOfLevel(level)
	}
	for _, part := range parts {
		if !rank.Above(level, part) {
			// A part may stand where the writer cannot read; its level is not named (T-36).
			return shared.ErrValidation.WithDetail("links.parts_rank_below").WithParams(map[string]string{"level": level})
		}
	}
	return nil
}

func partOfLevel(level string) error {
	return shared.ErrValidation.WithDetail("links.part_of_level").WithParams(map[string]string{"level": level})
}
