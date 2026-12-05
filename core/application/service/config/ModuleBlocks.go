// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package config

import (
	"slices"
	"sort"
	"strings"

	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/config"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// optionsAttribute is a module block's options the place decides itself, by the option's key
// (contract §13). A flag option travels as its setting, never here.
const optionsAttribute = domain.OptionsAttribute

// moduleBlock is a module's block at the place whose own source is given: its switch, and the
// options that place stores, where it stores any.
func moduleBlock(row map[string]any, own string) (string, domain.Block) {
	state := "INHERIT"
	if text(row["source"]) == own {
		state = "OFF"
		if on, _ := row["on"].(bool); on {
			state = "ON"
		}
	}
	block := domain.Block{switchAttribute: state}
	options := map[string]any{}
	listed, _ := row[optionsAttribute].([]any)
	for _, raw := range listed {
		option, _ := raw.(map[string]any)
		if option == nil || text(option["kind"]) == "FLAG" || text(option["source"]) != own {
			continue
		}
		options[text(option["option"])] = text(option["value"])
	}
	if len(options) > 0 {
		block[optionsAttribute] = options
	}
	return strings.ToLower(text(row["module"])), block
}

// moduleOps writes a module's block: its switch where it changed, and each option whose value
// changed through setModuleOption, an option the block no longer names left to the level above.
// A switch on comes before the options it allows, a switch off after them. hub is empty at the
// workspace; row is the module's row there, whose options say what the place may store.
func moduleOps(change domain.BlockChange, hub string, row map[string]any) ([]operation, error) {
	if change.Op != domain.OpChange {
		return nil, refused("config.not_removable", change.Path(), nil)
	}
	product, err := module.Parse(strings.ToUpper(change.Key))
	if err != nil {
		return nil, refused("config.key_unknown", change.Path(), nil)
	}
	options, err := optionOps(change, product, hub, row)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(change.Fields, switchAttribute) {
		return options, nil
	}
	in := usecase.Input{"module": string(product), "switch": text(change.After[switchAttribute])}
	if hub != "" {
		in["hub_id"] = hub
	}
	switched := operation{UseCase: "SetModule", Path: change.Path(), Input: in}
	if text(change.After[switchAttribute]) == "ON" {
		return append([]operation{switched}, options...), nil
	}
	return append(options, switched), nil
}

// leavesOptionOut reports whether a module's block takes an option out of use: OFF where it was
// not, which hides what the option holds.
func leavesOptionOut(change domain.BlockChange) bool {
	before, _ := change.Before[optionsAttribute].(map[string]any)
	after, _ := change.After[optionsAttribute].(map[string]any)
	for key, value := range after {
		if text(value) == module.ValueOff && text(before[key]) != module.ValueOff {
			return true
		}
	}
	return false
}

func optionOps(change domain.BlockChange, product module.Key, hub string, row map[string]any) ([]operation, error) {
	before, _ := change.Before[optionsAttribute].(map[string]any)
	after, _ := change.After[optionsAttribute].(map[string]any)
	values := []string{module.ValueOn, module.ValueAvailable, module.ValueOff, settingservice.OptionInherit}
	if hub != "" {
		values = []string{module.ValueOn, module.ValueOff, settingservice.OptionInherit}
	}
	keys := make([]string, 0, len(before)+len(after))
	for key := range before {
		keys = append(keys, key)
	}
	for key := range after {
		if _, held := before[key]; !held {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	var ops []operation
	for _, key := range keys {
		field := "/" + optionsAttribute + "/" + key
		option, known := module.LookupOption(module.OptionRef{Module: product, Option: key})
		if !known || option.IsFlag() {
			params := map[string]string{"module": string(product), "option": key}
			return nil, shared.ErrValidation.WithDetail(module.OptionUnknownCode).
				WithFields(shared.FieldError{Path: field, Code: module.OptionUnknownCode, Params: params})
		}
		value := settingservice.OptionInherit
		if raw, held := after[key]; held {
			value = text(raw)
		}
		if !slices.Contains(values, value) {
			return nil, shared.ErrValidation.WithDetail(module.OptionValueInvalidCode).
				WithFields(shared.FieldError{Path: field, Code: module.OptionValueInvalidCode})
		}
		was := settingservice.OptionInherit
		if raw, held := before[key]; held {
			was = text(raw)
		}
		if value == was {
			continue
		}
		if err := heldAbove(optionRowOf(row, key), value, hub, field); err != nil {
			return nil, err
		}
		in := usecase.Input{"module": string(product), "option": key, "value": value}
		if hub != "" {
			in["hub_id"] = hub
		}
		ops = append(ops, operation{UseCase: settingservice.SetModuleOptionName, Path: change.Path(), Input: in})
	}
	return ops, nil
}

// optionRowOf is the option's row among the module's, nil where the read named none.
func optionRowOf(row map[string]any, key string) map[string]any {
	listed, _ := row[optionsAttribute].([]any)
	for _, raw := range listed {
		if option, _ := raw.(map[string]any); option != nil && text(option["option"]) == key {
			return option
		}
	}
	return nil
}

// heldAbove refuses a value the levels above leave the place no room for, with the code the
// option's write answers at the apply: a lock above, or a value outside what its row says the
// place may store. A row that says nothing about it refuses nothing.
func heldAbove(option map[string]any, value, hub, field string) error {
	storable, said := option["storable"].([]any)
	if !said || value == settingservice.OptionInherit {
		return nil
	}
	for _, each := range storable {
		if text(each) == value {
			return nil
		}
	}
	own := "WORKSPACE"
	if hub != "" {
		own = sourceHub
	}
	if by := text(option["locked_by"]); by != "" && by != own {
		return shared.ErrValidation.WithDetail("setting.locked").WithFields(shared.FieldError{
			Path: field, Code: "setting.locked", Params: map[string]string{"origin": by},
		})
	}
	return shared.ErrValidation.WithDetail("setting.not_allowed").
		WithFields(shared.FieldError{Path: field, Code: "setting.not_allowed"})
}
