// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"encoding/json"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// structureValuesFrom reads the settings a write sends, in the contract's words (StructureSettings),
// as every channel delivers them: a decoded JSON document. Only the shape is read here - an unknown
// key or a value of the wrong kind is refused - and what the values may be is the domain's to judge
// (StructureBound.Validate). A null is refused rather than read as "inherit": resetting a setting is
// asked for by name, in `reset`.
func structureValuesFrom(raw map[string]any) (domain.StructureValues, error) {
	var values domain.StructureValues
	if ladder, sent := raw[ladderMember]; sent {
		// The ladder is the levels setting whole; the old members beside it would say it twice.
		for _, old := range []domain.StructureSetting{domain.SettingLevels, domain.SettingFields, domain.SettingEntryTypes} {
			if _, both := raw[string(old)]; both {
				return domain.StructureValues{}, ladderRequired()
			}
		}
		var err error
		if values.Levels, err = ladderFrom(ladder); err != nil {
			return domain.StructureValues{}, err
		}
	}
	for key, value := range raw {
		if key == ladderMember {
			continue
		}
		setting, err := domain.ParseStructureSetting(key)
		if err != nil {
			return domain.StructureValues{}, shapeInvalid(key)
		}
		switch setting {
		case domain.SettingLevels:
			values.Levels, err = levelsFrom(value)
		case domain.SettingFields:
			values.Fields, err = fieldsFrom(value)
		case domain.SettingViews:
			values.Views, err = viewsFrom(value)
		case domain.SettingCounts:
			values.Counts, err = countsFrom(value)
		case domain.SettingCompletion:
			var text string
			text, err = textFrom(value, key)
			values.Completion = domain.CompletionPolicy(text)
		case domain.SettingCapture:
			var tokens []string
			tokens, err = textsFrom(value, key)
			values.Capture = make([]domain.CaptureToken, 0, len(tokens))
			for _, token := range tokens {
				values.Capture = append(values.Capture, domain.CaptureToken(token))
			}
		case domain.SettingCelebration:
			var text string
			text, err = textFrom(value, key)
			values.Celebration = domain.CelebrationStyle(text)
		case domain.SettingAutomation:
			var behaviours []string
			behaviours, err = textsFrom(value, key)
			values.Automation = make([]domain.AutomationBehaviour, 0, len(behaviours))
			for _, behaviour := range behaviours {
				values.Automation = append(values.Automation, domain.AutomationBehaviour(behaviour))
			}
		case domain.SettingEntryTypes:
			values.EntryTypes, err = entryTypesFrom(value)
		}
		if err != nil {
			return domain.StructureValues{}, err
		}
	}
	return values, nil
}

// settingsResetFrom reads the settings a write resets to the layer above.
func settingsResetFrom(in usecase.Input) ([]domain.StructureSetting, error) {
	names, err := in.StringList("reset")
	if err != nil {
		return nil, err
	}
	reset := make([]domain.StructureSetting, 0, len(names))
	for _, name := range names {
		setting, err := domain.ParseStructureSetting(name)
		if err != nil {
			return nil, shapeInvalid("reset")
		}
		reset = append(reset, setting)
	}
	return reset, nil
}

func levelsFrom(value any) ([]domain.Level, error) {
	items, held := value.([]any)
	if !held {
		return nil, shapeInvalid(string(domain.SettingLevels))
	}
	levels := make([]domain.Level, 0, len(items))
	for _, item := range items {
		entry, held := item.(map[string]any)
		if !held {
			return nil, shapeInvalid(string(domain.SettingLevels))
		}
		itemType, err := textFrom(entry["type"], string(domain.SettingLevels))
		if err != nil {
			return nil, err
		}
		level := domain.Level{Type: domain.ItemType(itemType)}
		if name, present := entry["name"]; present && name != nil {
			if level.Name, err = textFrom(name, string(domain.SettingLevels)); err != nil {
				return nil, err
			}
		}
		if name, present := entry["done_name"]; present && name != nil {
			if level.DoneName, err = textFrom(name, string(domain.SettingLevels)); err != nil {
				return nil, err
			}
		}
		for key := range entry {
			if key != "type" && key != "name" && key != "done_name" {
				return nil, shapeInvalid(string(domain.SettingLevels))
			}
		}
		levels = append(levels, level)
	}
	return levels, nil
}

func fieldsFrom(value any) (map[domain.ItemType]domain.LevelFields, error) {
	entries, held := value.(map[string]any)
	if !held {
		return nil, shapeInvalid(string(domain.SettingFields))
	}
	fields := make(map[domain.ItemType]domain.LevelFields, len(entries))
	for itemType, entry := range entries {
		level, held := entry.(map[string]any)
		if !held {
			return nil, shapeInvalid(string(domain.SettingFields))
		}
		for key := range level {
			if key != "capabilities" && key != "categories" {
				return nil, shapeInvalid(string(domain.SettingFields))
			}
		}
		capabilities, err := textsFrom(level["capabilities"], string(domain.SettingFields))
		if err != nil {
			return nil, err
		}
		carried := make([]domain.Capability, 0, len(capabilities))
		for _, capability := range capabilities {
			carried = append(carried, domain.Capability(capability))
		}
		fields[domain.ItemType(itemType)] = domain.LevelFields{Capabilities: carried}
		if raw, present := level["categories"]; present && raw != nil {
			ids, err := textsFrom(raw, string(domain.SettingFields))
			if err != nil {
				return nil, err
			}
			categories := make([]shared.ID, 0, len(ids))
			for _, id := range ids {
				categories = append(categories, shared.ID(id))
			}
			fields[domain.ItemType(itemType)] = domain.LevelFields{Capabilities: carried, Categories: categories}
		}
	}
	return fields, nil
}

func entryTypesFrom(value any) (map[domain.ItemType][]string, error) {
	entries, held := value.(map[string]any)
	if !held {
		return nil, shapeInvalid(string(domain.SettingEntryTypes))
	}
	offered := make(map[domain.ItemType][]string, len(entries))
	for level, raw := range entries {
		keys, err := textsFrom(raw, string(domain.SettingEntryTypes))
		if err != nil {
			return nil, err
		}
		offered[domain.ItemType(level)] = keys
	}
	return offered, nil
}

func viewsFrom(value any) (*domain.Views, error) {
	entry, held := value.(map[string]any)
	if !held || len(entry) != 2 {
		return nil, shapeInvalid(string(domain.SettingViews))
	}
	offered, err := textsFrom(entry["offered"], string(domain.SettingViews))
	if err != nil {
		return nil, err
	}
	fallback, err := textFrom(entry["default"], string(domain.SettingViews))
	if err != nil {
		return nil, err
	}
	views := &domain.Views{Default: domain.ViewLayout(fallback)}
	for _, layout := range offered {
		views.Offered = append(views.Offered, domain.ViewLayout(layout))
	}
	return views, nil
}

func countsFrom(value any) (*domain.Counts, error) {
	entry, held := value.(map[string]any)
	if !held {
		return nil, shapeInvalid(string(domain.SettingCounts))
	}
	figure, err := textFrom(entry["figure"], string(domain.SettingCounts))
	if err != nil {
		return nil, err
	}
	counts := &domain.Counts{Figure: domain.Figure(figure)}
	for key, field := range entry {
		switch key {
		case "figure":
		case "field_key":
			if field != nil {
				if counts.FieldKey, err = textFrom(field, string(domain.SettingCounts)); err != nil {
					return nil, err
				}
			}
		default:
			return nil, shapeInvalid(string(domain.SettingCounts))
		}
	}
	return counts, nil
}

func textFrom(value any, setting string) (string, error) {
	text, held := value.(string)
	if !held {
		return "", shapeInvalid(setting)
	}
	return text, nil
}

func textsFrom(value any, setting string) ([]string, error) {
	switch list := value.(type) {
	case []string:
		return list, nil
	case []any:
		texts := make([]string, 0, len(list))
		for _, item := range list {
			text, held := item.(string)
			if !held {
				return nil, shapeInvalid(setting)
			}
			texts = append(texts, text)
		}
		return texts, nil
	}
	return nil, shapeInvalid(setting)
}

func shapeInvalid(setting string) error {
	return shared.ErrValidation.
		WithDetail("structure.setting_invalid").
		WithParams(map[string]string{"setting": setting}).
		WithFields(shared.FieldError{Path: "/settings/" + setting, Code: "structure.setting_invalid"})
}

// ladderMember is the contract's member for the levels setting as a ladder (contract.md §4).
const ladderMember = "ladder"

// ladderRequired refuses the old members where the ladder has to be written (C-3).
func ladderRequired() error {
	return shared.ErrConflict.WithDetail("structure.ladder_required").
		WithFields(shared.FieldError{Path: "/settings/levels", Code: "structure.ladder_required"})
}

// ladderFrom reads LadderLevel items. A rung without children leaves them unsaid (nil): the
// domain gives it its level's.
func ladderFrom(value any) ([]domain.Level, error) {
	items, held := value.([]any)
	if !held {
		return nil, shapeInvalid(ladderMember)
	}
	rungs := make([]domain.Level, 0, len(items))
	for _, item := range items {
		entry, held := item.(map[string]any)
		if !held {
			return nil, shapeInvalid(ladderMember)
		}
		var rung domain.Level
		var err error
		for key, field := range entry {
			switch key {
			case "key":
				rung.Key, err = textFrom(field, ladderMember)
			case "shape":
				var shape string
				shape, err = textFrom(field, ladderMember)
				rung.Type = domain.ItemType(shape)
			case "name":
				if field != nil {
					rung.Name, err = textFrom(field, ladderMember)
				}
			case "done_name":
				if field != nil {
					rung.DoneName, err = textFrom(field, ladderMember)
				}
			case "children":
				rung.Children, err = textsFrom(field, ladderMember)
				if rung.Children == nil {
					rung.Children = []string{}
				}
			case "standalone", "board":
				flag, isFlag := field.(bool)
				if !isFlag {
					return nil, shapeInvalid(ladderMember)
				}
				if key == "board" {
					rung.Board = flag
				} else {
					rung.Standalone = flag
				}
			case "nests":
				rung.Nests, err = countFrom(field)
			default:
				return nil, shapeInvalid(ladderMember)
			}
			if err != nil {
				return nil, err
			}
		}
		if rung.Key == "" || rung.Type == "" {
			return nil, shapeInvalid(ladderMember)
		}
		rungs = append(rungs, rung)
	}
	return rungs, nil
}

func countFrom(value any) (int, error) {
	switch number := value.(type) {
	case int:
		return number, nil
	case int64:
		return int(number), nil
	case float64:
		if number == float64(int(number)) {
			return int(number), nil
		}
	case json.Number:
		if count, err := number.Int64(); err == nil {
			return int(count), nil
		}
	}
	return 0, shapeInvalid(ladderMember)
}
