// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"
	"strconv"

	"github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// MaxLadderLevels is how many levels one place's ladder works with (L-1).
const MaxLadderLevels = 8

// MaxLadderKey is the installation's and a plan's bound on a ladder's length (levels.bound),
// never above MaxLadderLevels.
var MaxLadderKey = StructureKey("max_ladder")

// MaxLadderDefinition is that bound's catalogue entry: a count the installation sets or locks, a
// plan only lowers.
func MaxLadderDefinition() setting.Definition {
	minimum, maximum := 1, MaxLadderLevels
	return setting.Definition{
		Key: MaxLadderKey, Kind: setting.KindCount, Minimum: &minimum, Maximum: &maximum,
		Levels:   []setting.Level{setting.LevelInstance, setting.LevelPlan},
		Lockable: true, May: setting.MayTighten, Default: MaxLadderLevels,
		Writers: map[setting.Level]string{setting.LevelInstance: "admin:instance", setting.LevelPlan: "admin:instance"},
		Tightens: func(inForce, proposed any) bool {
			above, _ := inForce.(int)
			below, isCount := proposed.(int)
			return isCount && below <= above
		},
	}
}

// MaxLadder answers the bound in force from the installation's and the plan's layers, held to the
// declaration's range.
func MaxLadder(layers ...setting.Layer) int {
	definition := MaxLadderDefinition()
	bound, _ := setting.Resolve(definition, layers...).Effective.(int)
	return max(*definition.Minimum, min(bound, *definition.Maximum))
}

// IsLadder reports whether rungs are a ladder rather than an old value: a rung names its level.
func IsLadder(rungs []Level) bool {
	return slices.ContainsFunc(rungs, func(l Level) bool { return l.Key != "" })
}

// OwnLevels reports whether a ladder names a level that is not one of the system levels - a level
// of the workspace's own, which needs the option Own levels where the ladder is used.
func OwnLevels(rungs []Level) bool {
	return slices.ContainsFunc(rungs, func(l Level) bool { return !IsSystemLevelKey(l.LevelKey()) })
}

// WithLevels answers the bound with the workspace's levels and the installation's bound on a
// ladder's length, which a ladder is judged and read against. A bound without them judges against
// the system levels and MaxLadderLevels.
func (b StructureBound) WithLevels(rank RankOrder, maxLadder int) StructureBound {
	b.rank = rank
	b.maxLadder = maxLadder
	return b
}

// Rank answers the workspace's rank order the bound judges ladders against.
func (b StructureBound) Rank() RankOrder {
	if len(b.rank.levels) == 0 {
		return NewRankOrder(nil)
	}
	return b.rank
}

func (b StructureBound) ladderBound() int {
	if b.maxLadder > 0 && b.maxLadder < MaxLadderLevels {
		return b.maxLadder
	}
	return MaxLadderLevels
}

// ReadLadder answers a stored or resolved value as a ladder, every rung complete. An old value's
// rung reads as its shape's system level, with that level's answers held to the ladder's levels
// (D-3): a workspace that changed nothing works with the three system levels as before. A system
// level's placement never changes (LevelChange.TouchesPlacement), so Hubtask's own answer is the
// workspace's.
func ReadLadder(rungs []Level) []Level {
	keys := make(map[string]bool, len(rungs))
	for _, rung := range rungs {
		keys[rung.LevelKey()] = true
	}
	ladder := make([]Level, 0, len(rungs))
	old := !IsLadder(rungs)
	for _, rung := range rungs {
		if old {
			definition := systemLevel(rung.Type)
			rung.Key = definition.Key
			rung.Children = within(definition.Children, keys)
			rung.Standalone, rung.Nests, rung.Board = definition.Standalone, definition.Nests, definition.Board
		}
		if rung.Children == nil {
			rung.Children = []string{}
		}
		ladder = append(ladder, rung)
	}
	if old && len(ladder) > 0 {
		if !slices.ContainsFunc(ladder, func(l Level) bool { return l.Standalone }) {
			ladder[0].Standalone = true
		}
		if !slices.ContainsFunc(ladder, func(l Level) bool { return l.Board }) {
			if i := slices.IndexFunc(ladder, func(l Level) bool { return l.Type == ItemTask }); i >= 0 {
				ladder[i].Board = true
			}
		}
	}
	return ladder
}

func systemLevel(shape ItemType) LevelDefinition {
	for _, level := range SystemLevels() {
		if level.Shape == shape {
			return level
		}
	}
	return LevelDefinition{Key: SystemLevelKey(shape), Shape: shape}
}

func within(children []string, keys map[string]bool) []string {
	kept := []string{}
	for _, child := range children {
		if keys[child] {
			kept = append(kept, child)
		}
	}
	return kept
}

// validateLadder holds a ladder to L-1, L-2, L-4 to L-6 and the workspace's rank (D-3): one to
// eight levels of the workspace, each once and in rank order; children of the ladder, of an equal
// or smaller shape and ranked below; at least one standing alone, the first where none says so;
// exactly one board level, of shape TASK. A rung that leaves its children unsaid takes its level's.
func (b StructureBound) validateLadder(rungs []Level, form text.Normalizer) ([]Level, error) {
	rank := b.Rank()
	if bound := b.ladderBound(); len(rungs) == 0 || len(rungs) > bound {
		return nil, ladderInvalid("levels.ladder_too_long", map[string]string{"maximum": strconv.Itoa(bound)})
	}
	keys := make(map[string]bool, len(rungs))
	definitions := make([]LevelDefinition, 0, len(rungs))
	ladder := make([]Level, 0, len(rungs))
	for i, rung := range rungs {
		key := rung.LevelKey()
		definition, found := rank.Find(key)
		if !found || definition.Archived() {
			return nil, ladderInvalid("levels.unknown", map[string]string{"key": key})
		}
		if rung.Type != "" && rung.Type != definition.Shape {
			return nil, ladderInvalid("levels.fixed", map[string]string{"level": key})
		}
		if _, held := b.profiles[definition.Shape]; !held {
			return nil, widens(SettingLevels, definition.Shape, "")
		}
		if keys[key] || rung.Nests < 0 || rung.Nests > MaxLevelNests {
			return nil, settingInvalid(string(SettingLevels), definition.Shape)
		}
		if i > 0 && !rank.Above(definitions[i-1].Key, key) {
			return nil, ladderInvalid("levels.rank_order",
				map[string]string{"level": key, "child_level": definitions[i-1].Key})
		}
		name, err := levelName(definition.Shape, rung.Name, form)
		if err != nil {
			return nil, err
		}
		pluralName, err := levelName(definition.Shape, rung.PluralName, form)
		if err != nil {
			return nil, err
		}
		doneName, err := levelName(definition.Shape, rung.DoneName, form)
		if err != nil {
			return nil, err
		}
		keys[key] = true
		definitions = append(definitions, definition)
		ladder = append(ladder, Level{
			Type: definition.Shape, Key: key, Name: name, PluralName: pluralName, DoneName: doneName,
			Children: rung.Children, Standalone: rung.Standalone, Nests: rung.Nests, Board: rung.Board,
		})
	}

	boards, boardShaped := 0, true
	for i := range ladder {
		children := ladder[i].Children
		if children == nil {
			children = within(definitions[i].Children, keys)
		}
		unique := make([]string, 0, len(children))
		for _, child := range children {
			if !keys[child] {
				return nil, ladderInvalid("levels.unknown", map[string]string{"key": child})
			}
			if !slices.Contains(unique, child) {
				unique = append(unique, child)
			}
		}
		check := definitions[i]
		check.Children = unique
		if err := rank.CheckChildren(check); err != nil {
			return nil, err
		}
		ladder[i].Children = unique
		if ladder[i].Board {
			boards++
			boardShaped = boardShaped && ladder[i].Type == ItemTask
		}
	}
	if boards != 1 || !boardShaped {
		return nil, ladderInvalid("structure.board_level_invalid", nil)
	}
	if !slices.ContainsFunc(ladder, func(l Level) bool { return l.Standalone }) {
		ladder[0].Standalone = true
	}
	return ladder, nil
}

// LadderAt checks that a ladder names only levels a place can use: the workspace's and, at a hub
// or a collection, that hub's own (levels.unknown). Another hub's level does not exist there.
func (b StructureBound) LadderAt(rungs []Level, hub shared.ID) error {
	rank := b.Rank()
	for _, rung := range rungs {
		definition, found := rank.Find(rung.LevelKey())
		if found && !definition.HubID.IsZero() && definition.HubID != hub {
			return ladderInvalid("levels.unknown", map[string]string{"key": rung.LevelKey()})
		}
	}
	return nil
}

func ladderInvalid(code string, params map[string]string) error {
	return shared.ErrValidation.WithDetail(code).WithParams(params).
		WithFields(shared.FieldError{Path: "/settings/ladder", Code: code, Params: params})
}
