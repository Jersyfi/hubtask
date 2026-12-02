// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"encoding/json"
	"strings"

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
		if values.Levels, values.Fields, values.EntryTypes, err = ladderFrom(ladder); err != nil {
			return domain.StructureValues{}, err
		}
	}
	for key, value := range raw {
		if key == ladderMember || key == boardPlacingMember {
			// board_placing is read-only: a client sending back what it read changes nothing.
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
			if err == nil {
				err = oldMemberKeys(key, values.Fields)
			}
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
			if err == nil {
				err = oldMemberKeys(key, values.EntryTypes)
			}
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

// boardPlacingMember is the ladder's read-only mark while a new board level is placed.
const boardPlacingMember = "board_placing"

// oldMemberKeys holds the old fields and entry_types members to the three shapes they were keyed
// by (contract.md §4): a level of the workspace's own is written in its rung of the ladder.
func oldMemberKeys[V any](member string, keyed map[domain.ItemType]V) error {
	for key := range keyed {
		if strings.ToUpper(string(key)) != string(key) {
			return shapeInvalid(member)
		}
	}
	return nil
}

// ladderFrom reads LadderLevel items, with what each rung carries and offers keyed by its level
// (D-4). A rung without children leaves them unsaid (nil): the domain gives it its level's. The
// fields and entry types are set where any rung names them, and then only for those rungs.
func ladderFrom(value any) ([]domain.Level, map[domain.ItemType]domain.LevelFields, map[domain.ItemType][]string, error) {
	items, held := value.([]any)
	if !held {
		return nil, nil, nil, shapeInvalid(ladderMember)
	}
	rungs := make([]domain.Level, 0, len(items))
	var fields map[domain.ItemType]domain.LevelFields
	var offered map[domain.ItemType][]string
	for _, item := range items {
		entry, held := item.(map[string]any)
		if !held {
			return nil, nil, nil, shapeInvalid(ladderMember)
		}
		var rung domain.Level
		var carried *domain.LevelFields
		var types []string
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
			case "plural_name":
				if field != nil {
					rung.PluralName, err = textFrom(field, ladderMember)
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
					return nil, nil, nil, shapeInvalid(ladderMember)
				}
				if key == "board" {
					rung.Board = flag
				} else {
					rung.Standalone = flag
				}
			case "nests":
				rung.Nests, err = countFrom(field)
			case "fields":
				var one map[domain.ItemType]domain.LevelFields
				if one, err = fieldsFrom(map[string]any{"": field}); err == nil {
					level := one[""]
					carried = &level
				}
			case "entry_types":
				if types, err = textsFrom(field, ladderMember); err == nil && types == nil {
					types = []string{}
				}
			default:
				return nil, nil, nil, shapeInvalid(ladderMember)
			}
			if err != nil {
				return nil, nil, nil, err
			}
		}
		if rung.Key == "" || rung.Type == "" {
			return nil, nil, nil, shapeInvalid(ladderMember)
		}
		if carried != nil {
			if fields == nil {
				fields = map[domain.ItemType]domain.LevelFields{}
			}
			fields[rung.SettingKey()] = *carried
		}
		if types != nil {
			if offered == nil {
				offered = map[domain.ItemType][]string{}
			}
			offered[rung.SettingKey()] = types
		}
		rungs = append(rungs, rung)
	}
	return rungs, fields, offered, nil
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
