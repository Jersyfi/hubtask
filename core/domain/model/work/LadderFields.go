// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The fields and entry_types settings are keyed by level (D-4). A system level is keyed by its
// shape - TASK, WORK_PACKAGE, ACTIVITY - as every value stored before levels existed is, so that
// an old value, an old lock key and an old client read unchanged; a level of the workspace's own
// is keyed by its key. The two spellings cannot meet: a level key is lower case, a shape upper.

// SettingKey is the key the fields and entry_types settings hold this rung's level under.
func (l Level) SettingKey() ItemType {
	key := l.LevelKey()
	if key == SystemLevelKey(l.Type) {
		return l.Type
	}
	return ItemType(key)
}

// FieldsOf answers what a rung's level carries here. A level of the workspace's own that this
// value leaves unsaid carries what its shape's system level carries: a level only narrows its
// shape (P-07).
func (v StructureValues) FieldsOf(l Level) (LevelFields, bool) {
	if fields, held := v.Fields[l.SettingKey()]; held {
		return fields, true
	}
	fields, held := v.Fields[l.Type]
	return fields, held
}

// EntryTypesOf answers the entry types a rung's level offers here, or false where every type of
// that level is offered. A level of the workspace's own never takes its shape's list: the types
// named there are the system level's.
func (v StructureValues) EntryTypesOf(l Level) ([]string, bool) {
	keys, held := v.EntryTypes[l.SettingKey()]
	return keys, held
}

// levelShape answers the shape a fields or entry_types key stands for and its profile under the
// bound: a shape the bound holds, or a level of the workspace's own in the bound's rank whose
// shape it holds. A system level spelled by its key is not a setting key: it is spelled by its
// shape.
func (b StructureBound) levelShape(key ItemType) (LevelDefinition, CapabilityProfile, bool) {
	if profile, held := b.profiles[key]; held {
		return systemLevel(key), profile, true
	}
	if IsSystemLevelKey(string(key)) {
		return LevelDefinition{}, CapabilityProfile{}, false
	}
	definition, found := b.Rank().Find(string(key))
	if !found {
		return LevelDefinition{}, CapabilityProfile{}, false
	}
	profile, held := b.profiles[definition.Shape]
	return definition, profile, held
}

// settingLevel judges a key a write names in the fields or entry_types setting: a shape, or a
// level's shape, the bound does not hold asks for more than the installation offers
// (structure.widens); a level key no level of the workspace has, one archived, or a system level
// spelled by its key is levels.unknown.
func (b StructureBound) settingLevel(setting StructureSetting, key ItemType) (CapabilityProfile, error) {
	definition, profile, held := b.levelShape(key)
	switch {
	case held && !definition.Archived():
		return profile, nil
	case !levelKeyPattern.MatchString(string(key)) || (definition.Key != "" && !held):
		return CapabilityProfile{}, widens(setting, key, "")
	}
	params := map[string]string{"key": string(key)}
	return CapabilityProfile{}, shared.ErrValidation.WithDetail("levels.unknown").WithParams(params).
		WithFields(shared.FieldError{Path: "/settings/" + string(setting), Code: "levels.unknown", Params: params})
}

// clipLevelFields holds one level's stored fields to its shape's profile; completion stays.
func clipLevelFields(profile CapabilityProfile, level LevelFields) LevelFields {
	kept := make([]Capability, 0, len(level.Capabilities))
	for _, capability := range profile.Capabilities {
		if slices.Contains(level.Capabilities, capability) || capability == CapabilityCompletion {
			kept = append(kept, capability)
		}
	}
	return LevelFields{Capabilities: kept, Categories: categoriesBeside(kept, level.Categories)}
}

// ownLevelProfile answers the profile of a key that names a level of the workspace's own the
// bound knows, archived or not: what Clip keeps beside the shapes, since a stored value is never
// refused on read.
func (b StructureBound) ownLevelProfile(key ItemType) (CapabilityProfile, bool) {
	if _, shape := b.profiles[key]; shape {
		return CapabilityProfile{}, false
	}
	_, profile, held := b.levelShape(key)
	return profile, held
}

// LevelsAt checks that a value names only levels a place can use, in its ladder and in the keys of
// its fields and entry types: the workspace's and, at a hub or a collection, that hub's own
// (levels.unknown). Another hub's level does not exist there.
func (b StructureBound) LevelsAt(values StructureValues, hub shared.ID) error {
	if err := b.LadderAt(values.Levels, hub); err != nil {
		return err
	}
	keys := make([]Level, 0, len(values.Fields)+len(values.EntryTypes))
	for key := range values.Fields {
		keys = append(keys, Level{Key: string(key)})
	}
	for key := range values.EntryTypes {
		keys = append(keys, Level{Key: string(key)})
	}
	return b.LadderAt(keys, hub)
}
