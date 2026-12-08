// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// structureValuesOutput is the StructureSettings schema: the settings these values decide, in the
// contract's words. Every channel - REST, MCP, an automation result and the change log - answers
// this one shape.
func structureValuesOutput(values domain.StructureValues) map[string]any {
	out := map[string]any{}
	for _, setting := range values.Decided() {
		out[string(setting)] = structureSettingOutput(setting, values)
	}
	if values.Levels != nil {
		out[ladderMember] = ladderOutput(values)
		out[boardPlacingMember] = values.BoardPlacing
	}
	return out
}

// ladderOutput is the LadderLevel items of a value's ladder (contract.md §4), each with what it
// carries where the value decides the fields, and the types it offers where it narrows them.
func ladderOutput(values domain.StructureValues) []any {
	ladder := domain.ReadLadder(values.Levels)
	rungs := make([]any, 0, len(ladder))
	for _, rung := range ladder {
		children := make([]any, 0, len(rung.Children))
		for _, child := range rung.Children {
			children = append(children, child)
		}
		entry := map[string]any{
			"key": rung.Key, "shape": string(rung.Type), "name": nil, "plural_name": nil, "done_name": nil,
			"children": children, "standalone": rung.Standalone, "nests": rung.Nests, "board": rung.Board,
		}
		if rung.Name != "" {
			entry["name"] = rung.Name
		}
		if rung.PluralName != "" {
			entry["plural_name"] = rung.PluralName
		}
		if rung.DoneName != "" {
			entry["done_name"] = rung.DoneName
		}
		if fields, held := values.FieldsOf(rung); held {
			entry["fields"] = levelFieldsOutput(fields)
		}
		if keys, held := values.EntryTypesOf(rung); held {
			entry["entry_types"] = textsOutput(keys)
		}
		rungs = append(rungs, entry)
	}
	return rungs
}

// structureSettingOutput is one setting's value as the contract spells it.
func structureSettingOutput(setting domain.StructureSetting, values domain.StructureValues) any {
	switch setting {
	case domain.SettingLevels:
		// The old member shows the ladder's system levels only, keyed and shaped as before (C-3).
		levels := make([]any, 0, len(values.Levels))
		for _, level := range values.Levels {
			if !domain.IsSystemLevelKey(level.LevelKey()) || level.LevelKey() != domain.SystemLevelKey(level.Type) {
				continue
			}
			entry := map[string]any{"type": string(level.Type), "name": nil, "done_name": nil}
			if level.Name != "" {
				entry["name"] = level.Name
			}
			if level.DoneName != "" {
				entry["done_name"] = level.DoneName
			}
			levels = append(levels, entry)
		}
		return levels
	case domain.SettingFields:
		// The old members show the system levels only, keyed by their shapes (C-3); a level of the
		// workspace's own is in its rung of the ladder.
		fields := make(map[string]any, len(values.Fields))
		for itemType, level := range values.Fields {
			if itemType.Valid() {
				fields[string(itemType)] = levelFieldsOutput(level)
			}
		}
		return fields
	case domain.SettingViews:
		if values.Views == nil {
			return nil
		}
		offered := make([]any, 0, len(values.Views.Offered))
		for _, layout := range values.Views.Offered {
			offered = append(offered, string(layout))
		}
		return map[string]any{"offered": offered, "default": string(values.Views.Default)}
	case domain.SettingCounts:
		if values.Counts == nil {
			return nil
		}
		counts := map[string]any{"figure": string(values.Counts.Figure), "field_key": nil}
		if values.Counts.FieldKey != "" {
			counts["field_key"] = values.Counts.FieldKey
		}
		return counts
	case domain.SettingCompletion:
		return string(values.Completion)
	case domain.SettingCapture:
		tokens := make([]any, 0, len(values.Capture))
		for _, token := range values.Capture {
			tokens = append(tokens, string(token))
		}
		return tokens
	case domain.SettingCelebration:
		return string(values.Celebration)
	case domain.SettingAutomation:
		behaviours := make([]any, 0, len(values.Automation))
		for _, behaviour := range values.Automation {
			behaviours = append(behaviours, string(behaviour))
		}
		return behaviours
	case domain.SettingEntryTypes:
		offered := make(map[string]any, len(values.EntryTypes))
		for level, keys := range values.EntryTypes {
			if level.Valid() {
				offered[string(level)] = textsOutput(keys)
			}
		}
		return offered
	}
	return nil
}

// presetOutput is the Preset schema.
func presetOutput(preset domain.Preset) usecase.Output {
	out := usecase.Output{
		"origin":   string(preset.Origin),
		"settings": structureValuesOutput(preset.Values),
	}
	if preset.Origin == domain.PresetOriginHubtask {
		out["key"] = string(preset.Key)
		return out
	}
	out["id"] = preset.ID.String()
	out["name"] = preset.Name
	out["version"] = preset.Version
	return out
}

// effectiveStructureOutput is the EffectiveStructure schema.
func effectiveStructureOutput(effective domain.EffectiveStructure) map[string]any {
	sources := make(map[string]any, len(domain.StructureSettingNames()))
	for _, setting := range domain.StructureSettingNames() {
		sources[string(setting)] = string(effective.SourceOf(setting))
	}
	locks := make(map[string]any, len(effective.Locks))
	for key, lock := range effective.Locks {
		var by any
		if !lock.LockedBy.IsZero() {
			by = lock.LockedBy.String()
		}
		locks[string(key)] = map[string]any{"origin": string(lock.Origin), "locked_by": by}
	}
	preset, presetID := keySplit(effective.Preset)
	var clipped any
	if clip := effective.CountsClipped; clip != nil {
		clipped = map[string]any{
			"from":   structureSettingOutput(domain.SettingCounts, domain.StructureValues{Counts: &clip.From}),
			"reason": string(clip.Reason),
		}
	}
	return map[string]any{
		"preset":         preset,
		"preset_id":      presetID,
		"settings":       structureValuesOutput(effective.Values),
		"sources":        sources,
		"locks":          locks,
		"counts_clipped": clipped,
	}
}

// workspaceStructureOutput is the WorkspaceStructure schema: what the workspace resolves to, and the
// preset a new hub starts from.
func workspaceStructureOutput(effective domain.EffectiveStructure, workspace domain.WorkspaceStructure) map[string]any {
	out := effectiveStructureOutput(effective)
	out["default_preset"], out["default_preset_id"] = keySplit(workspace.DefaultPreset)
	return out
}

func levelFieldsOutput(level domain.LevelFields) map[string]any {
	capabilities := make([]any, 0, len(level.Capabilities))
	for _, capability := range level.Capabilities {
		capabilities = append(capabilities, string(capability))
	}
	categories := make([]any, 0, len(level.Categories))
	for _, category := range level.Categories {
		categories = append(categories, category.String())
	}
	return map[string]any{"capabilities": capabilities, "categories": categories}
}

func textsOutput(texts []string) []any {
	listed := make([]any, 0, len(texts))
	for _, text := range texts {
		listed = append(listed, text)
	}
	return listed
}
