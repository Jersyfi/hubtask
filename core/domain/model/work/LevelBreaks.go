// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// LevelPair is a parent's level over a child's as two entries name them: a shape and a level key,
// empty for the shape's system level (D-8).
type LevelPair struct {
	ChildShape  ItemType
	ChildLevel  string
	ParentShape ItemType
	ParentLevel string
}

// PartsBroken is how many entries of one collection a change of rank would put above their
// parent in another place: counted by the child's collection, so a reader counts only the
// entries they may read (T-36).
type PartsBroken struct {
	HubID, CollectionID shared.ID
	Count               int
}

// names answers the spellings an entry on the level carries: a system level is its key, or none.
func (l LevelDefinition) names() []string {
	if l.System {
		return []string{"", l.Key}
	}
	return []string{l.Key}
}

// Inverted answers the pairs of levels this order ranks one above the other and the order after a
// change does not: an entry with a parent in another place on such a pair would break the rank
// (L-8, levels.rank_breaks_parents).
func (r RankOrder) Inverted(after RankOrder) []LevelPair {
	var pairs []LevelPair
	for _, parent := range r.levels {
		for _, child := range r.levels {
			if parent.Key == child.Key || !r.Above(parent.Key, child.Key) || after.Above(parent.Key, child.Key) {
				continue
			}
			for _, childName := range child.names() {
				for _, parentName := range parent.names() {
					pairs = append(pairs, LevelPair{
						ChildShape: child.Shape, ChildLevel: childName, ParentShape: parent.Shape, ParentLevel: parentName,
					})
				}
			}
		}
	}
	return pairs
}

// LadderRung is a stored ladder's rung as the check of a rank reads it: the level and the levels
// it lists under itself.
type LadderRung struct {
	Level    string
	Children []string
}

// StoredLadder is one ladder a structure layer or a preset stores.
type StoredLadder struct {
	Rungs []LadderRung
	// Place is the container whose structure holds it: its id, hub and type; zero for the
	// workspace's ladder and a preset's.
	Place Container
}

// Breaks reports whether the ladder would no longer stand under this order: its rungs out of rank
// order, or a rung listing one ranked above it. A level the order does not hold is not judged.
func (r RankOrder) Breaks(ladder StoredLadder) bool {
	for i, rung := range ladder.Rungs {
		if i > 0 && r.Above(rung.Level, ladder.Rungs[i-1].Level) {
			return true
		}
		for _, child := range rung.Children {
			if r.Above(child, rung.Level) {
				return true
			}
		}
	}
	return false
}

// MaxLevelsKey is the installation's and a plan's bound on the levels a workspace uses
// (levels.bound), never above MaxWorkspaceLevels.
var MaxLevelsKey = StructureKey("max_levels")

// MaxLevelsDefinition is the bound's catalogue entry: a count the installation sets or locks, a
// plan only lowers.
func MaxLevelsDefinition() setting.Definition {
	minimum, maximum := len(SystemLevels()), MaxWorkspaceLevels
	return setting.Definition{
		Key: MaxLevelsKey, Kind: setting.KindCount, Minimum: &minimum, Maximum: &maximum,
		Levels:   []setting.Level{setting.LevelInstance, setting.LevelPlan},
		Lockable: true, May: setting.MayTighten, Default: MaxWorkspaceLevels,
		Writers: map[setting.Level]string{setting.LevelInstance: "admin:instance", setting.LevelPlan: "admin:instance"},
		Tightens: func(inForce, proposed any) bool {
			above, _ := inForce.(int)
			below, isCount := proposed.(int)
			return isCount && below <= above
		},
	}
}

// MaxLevels answers the bound in force from the installation's and the plan's layers, held to the
// declaration's range.
func MaxLevels(layers ...setting.Layer) int {
	definition := MaxLevelsDefinition()
	bound, _ := setting.Resolve(definition, layers...).Effective.(int)
	return max(*definition.Minimum, min(bound, *definition.Maximum))
}
