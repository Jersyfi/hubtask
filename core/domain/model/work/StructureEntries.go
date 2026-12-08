// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"slices"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Offered is what a collection offers its entries: the levels and the fields of its structure in
// force, held to the installation's bound (domain-model.md §2). An entry of a level it does not
// offer, and a value of a field it does not offer, stay stored and are hidden: every read marks
// them, and writing them is refused ("narrowing hides, it never deletes").
//
// One value answers both the mark and the refusal, so that what a read says is hidden is exactly
// what a write is refused for (P-05).
type Offered struct {
	bound  StructureBound
	levels map[ItemType]bool
	fields map[ItemType][]Capability
	// entryTypes are the type keys each level offers; a level absent offers every type.
	entryTypes map[ItemType][]string
	// ladder is the levels in force, top first.
	ladder []Level
}

// NewOffered reads the levels and fields out of a collection's structure in force.
func NewOffered(bound StructureBound, effective EffectiveStructure) Offered {
	offered := Offered{
		bound:  bound,
		levels: make(map[ItemType]bool, len(effective.Values.Levels)),
		fields: make(map[ItemType][]Capability, len(effective.Values.Fields)),
	}
	for _, level := range effective.Values.Levels {
		offered.levels[level.Type] = true
	}
	for itemType, level := range effective.Values.Fields {
		offered.fields[itemType] = slices.Clone(level.Capabilities)
	}
	offered.entryTypes = cloneEntryTypes(effective.Values.EntryTypes)
	offered.ladder = slices.Clone(effective.Values.Levels)
	return offered
}

// OnBoardLevel answers the task-shaped types among types that stand on the ladder's board level -
// its first board rung, else the system task's -, in their order.
func (o Offered) OnBoardLevel(types []string) []string {
	board := SystemLevelKey(ItemTask)
	for _, rung := range o.ladder {
		if rung.Board {
			board = rung.LevelKey()
			break
		}
	}
	var on []string
	for _, key := range types {
		if slices.Contains(o.LevelsOfType(ItemTask, key), board) {
			on = append(on, key)
		}
	}
	return on
}

// LevelsOfType answers the keys of the ladder's levels of shape an entry of the type may stand on,
// top first: a level naming the type, or one naming none where no other level of the shape names
// it. A shape without a level on the ladder stands on its system level.
func (o Offered) LevelsOfType(shape ItemType, key string) []string {
	var rungs []Level
	named := false
	for _, rung := range o.ladder {
		if rung.Type != shape {
			continue
		}
		rungs = append(rungs, rung)
		named = named || slices.Contains(o.entryTypes[rung.SettingKey()], key)
	}
	if len(rungs) == 0 {
		rungs = []Level{{Type: shape}}
		named = slices.Contains(o.entryTypes[shape], key)
	}
	var levels []string
	for _, rung := range rungs {
		keys, held := o.entryTypes[rung.SettingKey()]
		if held && slices.Contains(keys, key) || !held && !named {
			levels = append(levels, rung.LevelKey())
		}
	}
	return levels
}

// EntryTypesOn answers the type keys an entry of shape on level is offered, in order, or nil where
// it is offered every type (D-4): read by the level's setting key, so a level of the workspace's
// own never takes its shape's list. An empty level is its shape's system level.
func (o Offered) EntryTypesOn(shape ItemType, level string) []string {
	return slices.Clone(o.entryTypes[Level{Type: shape, Key: level}.SettingKey()])
}

// fieldsOn answers the fields an entry of shape on level carries here, and whether the value
// decides them: a level of the workspace's own left unsaid carries its shape's (FieldsOf).
func (o Offered) fieldsOn(shape ItemType, level string) ([]Capability, bool) {
	if fields, decided := o.fields[Level{Type: shape, Key: level}.SettingKey()]; decided {
		return fields, true
	}
	fields, decided := o.fields[shape]
	return fields, decided
}

// OfferedByBound offers everything the bound holds: Hubtask's default, the behaviour from before
// a collection had settings.
func OfferedByBound(bound StructureBound) Offered {
	return NewOffered(bound, EffectiveStructure{Values: bound.Default()})
}

// HidesALevel reports whether any level the bound holds is not offered. Where none is, no entry can
// be hidden by its chain, and the levels above an entry need not be read.
func (o Offered) HidesALevel() bool {
	for _, itemType := range o.bound.Types() {
		if !o.levels[itemType] {
			return true
		}
	}
	return false
}

// EntryHidden is what a read says an entry's collection hides of it.
type EntryHidden struct {
	// Level is true when the entry's own level, or the level of any entry above it, is not
	// offered.
	Level bool
	// Capabilities are the type's capabilities the installation carries and the collection does
	// not offer, in the bound's order. They depend on the type and the collection, never on
	// whether this entry holds a value: they are what a write is refused for.
	Capabilities []Capability
	// Below counts the live entries under a shown entry that its level, or a level between, hides
	// (UC-WRK-24 check 4: nobody believes them lost). Zero for an entry hidden itself.
	Below int
}

// HidesAnyOf reports whether an entry is hidden whose own type and the types between it and a
// shown entry above are these, in any order: the question a count of what lies below asks.
func (o Offered) HidesAnyOf(types []ItemType) bool {
	if len(types) == 0 {
		return false
	}
	return o.levelHidden(types[0], types[1:])
}

// levelHidden reports whether the type, or any type on its ancestor chain, is not offered. A type
// the bound does not hold is not the structure's question: the installation refuses it as before.
func (o Offered) levelHidden(itemType ItemType, ancestors []ItemType) bool {
	for _, each := range append([]ItemType{itemType}, ancestors...) {
		if _, held := o.bound.Profile(each); !held {
			continue
		}
		if !o.levels[each] {
			return true
		}
	}
	return false
}

// Counted answers the types whose entries their own level does not hide: every offered level and
// every type the bound does not hold. An entry is shown exactly where its type and the type of
// every entry above it are among them, which is how a statement over an entry's path asks Hidden's
// level question (a collection's figure, domain-model.md §2).
func (o Offered) Counted() []ItemType {
	counted := []ItemType{}
	for _, itemType := range ItemTypes() {
		if !o.levelHidden(itemType, nil) {
			counted = append(counted, itemType)
		}
	}
	return counted
}

// Hidden answers the mark of an entry of this type under these ancestors.
func (o Offered) Hidden(itemType ItemType, level string, ancestors []ItemType) EntryHidden {
	return EntryHidden{
		Level:        o.levelHidden(itemType, ancestors),
		Capabilities: o.hiddenCapabilities(itemType, level),
	}
}

func (o Offered) hiddenCapabilities(itemType ItemType, level string) []Capability {
	profile, held := o.bound.Profile(itemType)
	if !held {
		return []Capability{}
	}
	offered, decided := o.fieldsOn(itemType, level)
	hidden := []Capability{}
	if !decided {
		return hidden
	}
	for _, capability := range profile.Capabilities {
		if capability == CapabilityCompletion {
			continue
		}
		if !slices.Contains(offered, capability) {
			hidden = append(hidden, capability)
		}
	}
	return hidden
}

// RequireLevel refuses a write on an entry whose level, or an ancestor's, the collection does not
// offer. The path is the request field to mark, empty where the entry as a whole is meant.
func (o Offered) RequireLevel(itemType ItemType, ancestors []ItemType, path string) error {
	if !o.levelHidden(itemType, ancestors) {
		return nil
	}
	refusal := shared.ErrCapabilityNotSupported.
		WithDetail("items.level_hidden").
		WithParams(map[string]string{"item_type": string(itemType)})
	if path != "" {
		refusal = refusal.WithFields(shared.FieldError{Path: path, Code: "items.level_hidden"})
	}
	return refusal
}

// Narrow is the profile a writer gates with in this collection: the profile in force, with the
// capabilities the collection hides moved out of Capabilities into Hidden. Require then refuses
// them as hidden rather than as unsupported, and the history keeps its form (HistoryIsCompact
// reads both).
func (o Offered) Narrow(profile CapabilityProfile, level string) CapabilityProfile {
	offered, decided := o.fieldsOn(profile.Type, level)
	if !decided {
		return profile
	}
	narrowed := profile
	narrowed.Capabilities = make([]Capability, 0, len(profile.Capabilities))
	narrowed.Hidden = slices.Clone(profile.Hidden)
	for _, capability := range profile.Capabilities {
		if capability == CapabilityCompletion || slices.Contains(offered, capability) {
			narrowed.Capabilities = append(narrowed.Capabilities, capability)
			continue
		}
		narrowed.Hidden = append(narrowed.Hidden, capability)
	}
	return narrowed
}
