// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package module_test

import (
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func layer(level setting.Level, value string, hold setting.Hold) setting.Layer {
	entries := map[setting.Key]setting.Entry{}
	if value != "" {
		entries["module.workflows.own_levels"] = setting.Entry{Value: value, Hold: hold}
		entries["module.workflows.forms"] = setting.Entry{Value: value, Hold: hold}
	}
	return setting.Layer{Level: level, Entries: entries}
}

// The resolution of specification "levels", application §3.2, row by row.
func TestAnOptionResolvesAtItsPlace(t *testing.T) {
	ownLevels, _ := module.LookupOption(module.OwnLevels)
	standardPerList := module.Option{Module: module.Workflows, Key: "forms", Standard: true, Collection: true}
	set, lock := setting.HoldSet, setting.HoldLock
	none := setting.Layer{}
	at := func(instance, plan, workspace setting.Layer, below ...setting.Layer) []setting.Layer {
		instance.Level, plan.Level, workspace.Level = setting.LevelInstance, setting.LevelPlan, setting.LevelWorkspace
		return append([]setting.Layer{instance, plan, workspace}, below...)
	}
	cases := []struct {
		name      string
		option    module.Option
		productOn bool
		layers    []setting.Layer
		inUse     bool
		code      string
	}{
		{"1: the product off is module.off", ownLevels, false, at(none, none, none, layer(setting.LevelHub, "ON", set)), false, module.OffCode},
		{"2: OFF above refuses whatever the hub stores", ownLevels, true,
			at(none, layer(setting.LevelPlan, "OFF", set), none, layer(setting.LevelHub, "ON", set)), false, module.OptionOffCode},
		{"2: OFF at the workspace refuses at the workspace", ownLevels, true,
			at(none, none, layer(setting.LevelWorkspace, "OFF", set)), false, module.OptionOffCode},
		{"3: ON locked above wins over the hub's OFF", ownLevels, true,
			at(layer(setting.LevelInstance, "ON", lock), none, none, layer(setting.LevelHub, "OFF", set)), true, ""},
		{"4: the hub's ON over AVAILABLE above", ownLevels, true,
			at(none, none, layer(setting.LevelWorkspace, "AVAILABLE", set), layer(setting.LevelHub, "ON", set)), true, ""},
		{"4: the hub's OFF over ON above", ownLevels, true,
			at(none, none, layer(setting.LevelWorkspace, "ON", set), layer(setting.LevelHub, "OFF", set)), false, module.OptionOffCode},
		{"5: the nearest above decides, ON", ownLevels, true,
			at(layer(setting.LevelInstance, "AVAILABLE", set), none, layer(setting.LevelWorkspace, "ON", set), layer(setting.LevelHub, "", set)), true, ""},
		{"5: the nearest above decides, AVAILABLE", ownLevels, true,
			at(layer(setting.LevelInstance, "ON", set), layer(setting.LevelPlan, "AVAILABLE", set), none, layer(setting.LevelHub, "", set)), false, module.OptionOffCode},
		{"5: nothing stored is Hubtask's default, off for own levels", ownLevels, true,
			at(none, none, none, layer(setting.LevelHub, "", set)), false, module.OptionOffCode},
		{"5: nothing stored is Hubtask's default, on for a standard option", standardPerList, true,
			at(none, none, none, layer(setting.LevelHub, "", set)), true, ""},
		{"6: the collection's OFF narrows", standardPerList, true,
			at(none, none, none, layer(setting.LevelHub, "", set), layer(setting.LevelCollection, "OFF", set)), false, module.OptionOffCode},
		{"6: the collection's ON does not widen the hub's OFF", standardPerList, true,
			at(none, none, none, layer(setting.LevelHub, "OFF", set), layer(setting.LevelCollection, "ON", set)), false, module.OptionOffCode},
		{"6: a collection storing nothing has the hub's answer", standardPerList, true,
			at(none, none, none, layer(setting.LevelHub, "ON", set), layer(setting.LevelCollection, "", set)), true, ""},
		{"7: at the workspace, allowed is in use", ownLevels, true,
			at(none, none, layer(setting.LevelWorkspace, "AVAILABLE", set)), true, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			state := module.ResolveOption(c.option, c.productOn, c.layers...)
			if state.InUse != c.inUse || state.Code != c.code {
				t.Fatalf("in use %v code %q, want %v %q", state.InUse, state.Code, c.inUse, c.code)
			}
			err := state.Require()
			var refusal *shared.Error
			if c.inUse != (err == nil) || (err != nil && (!errors.As(err, &refusal) || refusal.DetailCode != c.code)) {
				t.Fatalf("Require: %v", err)
			}
		})
	}
}

func TestAnOptionIsAChoiceOfTheCatalogue(t *testing.T) {
	for _, option := range module.Options() {
		definition := option.Definition()
		if err := definition.Validate(); err != nil {
			t.Fatalf("%s: %v", option.SettingKey(), err)
		}
		if definition.DecidedAt(setting.LevelCollection) != option.Collection {
			t.Errorf("%s: a collection decides it %v, want %v", option.SettingKey(), !option.Collection, option.Collection)
		}
		if _, held := module.OfSettingKey(option.SettingKey()); held {
			t.Errorf("%s reads as a module's switch", option.SettingKey())
		}
	}
	own, held := module.LookupOption(module.OwnLevels)
	if !held || own.SettingKey() != "module.workflows.own_levels" || own.Standard || own.Collection {
		t.Fatalf("own levels: %+v", own)
	}
	if module.OwnLevels.String() != "workflows.own_levels" {
		t.Errorf("spelled %q", module.OwnLevels.String())
	}
}

func TestAnOptionOffIsRefusedWithItsName(t *testing.T) {
	err := module.OptionRefusal(module.OwnLevels, module.OptionOffCode)
	var refusal *shared.Error
	if !errors.As(err, &refusal) || !errors.Is(err, shared.ErrForbidden) ||
		refusal.Params["module"] != "WORKFLOWS" || refusal.Params["option"] != "own_levels" {
		t.Fatalf("%v", err)
	}
}
