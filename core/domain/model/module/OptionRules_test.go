// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package module_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Insight is a whole product, without options.
func TestInsightIsAProductWithoutOptions(t *testing.T) {
	if !module.Insight.Valid() || len(module.Insight.Options()) != 0 {
		t.Fatalf("Insight: valid %v, options %v", module.Insight.Valid(), module.Insight.Options())
	}
}

// A flag option is in use where the nearest layer that stores the flag says true, unless a layer
// above the hubs locks it; false where nothing stores it; never with its product off.
func TestAFlagOptionResolvesByItsFlag(t *testing.T) {
	links := module.Option{Module: module.Knowledge, Key: "public_links", FlagKey: "knowledge.public_links"}
	if links.SettingKey() != "knowledge.public_links" || !links.IsFlag() {
		t.Fatalf("a flag option's key is %s", links.SettingKey())
	}
	at := func(level setting.Level, value bool, hold setting.Hold) setting.Layer {
		return setting.Layer{Level: level, Entries: map[setting.Key]setting.Entry{
			"knowledge.public_links": {Value: value, Hold: hold},
		}}
	}
	none := setting.Layer{Level: setting.LevelHub}
	cases := []struct {
		name      string
		productOn bool
		layers    []setting.Layer
		want      bool
	}{
		{"nothing stored", true, []setting.Layer{none}, false},
		{"the workspace allows", true, []setting.Layer{at(setting.LevelWorkspace, true, setting.HoldSet), none}, true},
		{"the hub narrows", true, []setting.Layer{at(setting.LevelWorkspace, true, setting.HoldSet), at(setting.LevelHub, false, setting.HoldSet)}, false},
		{"locked off above", true, []setting.Layer{at(setting.LevelInstance, false, setting.HoldLock), at(setting.LevelHub, true, setting.HoldSet)}, false},
		{"the product off", false, []setting.Layer{at(setting.LevelHub, true, setting.HoldSet)}, false},
	}
	for _, c := range cases {
		state := module.ResolveOption(links, c.productOn, c.layers...)
		if state.InUse != c.want {
			t.Errorf("%s: in use %v, want %v", c.name, state.InUse, c.want)
		}
	}
}

// A hub only narrows a flag option: it never opens what a level above keeps closed, for
// each of the three flags that open something to the world.
func TestAHubOnlyNarrowsAFlagOption(t *testing.T) {
	flags := []module.Option{
		{Module: module.ServiceDesk, Key: "public_forms", FlagKey: "servicedesk.public_forms"},
		{Module: module.Knowledge, Key: "public_links", FlagKey: "knowledge.public_links"},
		{Module: module.Goals, Key: "public_roadmaps", FlagKey: "goals.public_roadmaps"},
	}
	for _, flag := range flags {
		at := func(level setting.Level, value bool, hold setting.Hold) setting.Layer {
			return setting.Layer{Level: level, Entries: map[setting.Key]setting.Entry{flag.FlagKey: {Value: value, Hold: hold}}}
		}
		set := setting.HoldSet
		none := setting.Layer{Level: setting.LevelWorkspace}
		cases := []struct {
			name   string
			layers []setting.Layer
			want   bool
		}{
			{"the workspace off, the hub on", []setting.Layer{at(setting.LevelWorkspace, false, set), at(setting.LevelHub, true, set)}, false},
			{"nothing above, the hub on", []setting.Layer{none, at(setting.LevelHub, true, set)}, false},
			{"the plan off, the hub on", []setting.Layer{at(setting.LevelPlan, false, set), none, at(setting.LevelHub, true, set)}, false},
			{"the workspace on, the hub on", []setting.Layer{at(setting.LevelWorkspace, true, set), at(setting.LevelHub, true, set)}, true},
			{"the workspace on, the hub storing nothing", []setting.Layer{at(setting.LevelWorkspace, true, set), {Level: setting.LevelHub}}, true},
			{"the workspace on, the hub off", []setting.Layer{at(setting.LevelWorkspace, true, set), at(setting.LevelHub, false, set)}, false},
			{"the installation locks on, the hub off", []setting.Layer{at(setting.LevelInstance, true, setting.HoldLock), none, at(setting.LevelHub, false, set)}, true},
			{"a collection on under the hub off", []setting.Layer{at(setting.LevelWorkspace, true, set), at(setting.LevelHub, false, set), at(setting.LevelCollection, true, set)}, false},
		}
		for _, c := range cases {
			if got := module.ResolveOption(flag, true, c.layers...).InUse; got != c.want {
				t.Errorf("%s, %s: in use %v, want %v", flag.FlagKey, c.name, got, c.want)
			}
		}
		definition := flag.Definition()
		if definition.Kind != setting.KindFlag || definition.Key != flag.FlagKey || !definition.DecidedAt(setting.LevelHub) {
			t.Errorf("%s: its definition is %+v, want the flag's own with the hub", flag.FlagKey, definition)
		}
	}
}

// A hub and a collection store only ON and OFF; a collection only an option marked Collection,
// and ON only where its hub uses the option; AVAILABLE is a value above the hubs.
func TestCheckOptionWrite(t *testing.T) {
	approvals := module.Option{Module: module.Workflows, Key: "approvals"}
	releases := module.Option{Module: module.Planning, Key: "releases"}
	links := module.Option{Module: module.Knowledge, Key: "public_links", FlagKey: "knowledge.public_links"}
	perList := module.Option{Module: module.Workflows, Key: "per_list", Collection: true}
	cases := []struct {
		name       string
		option     module.Option
		level      setting.Level
		value      string
		inUseAtHub bool
		code       string
	}{
		{"available at the workspace", approvals, setting.LevelWorkspace, module.ValueAvailable, false, ""},
		{"available at a hub", approvals, setting.LevelHub, module.ValueAvailable, true, module.OptionValueInvalidCode},
		{"available for a flag", links, setting.LevelWorkspace, module.ValueAvailable, false, module.OptionValueInvalidCode},
		{"no value", approvals, setting.LevelHub, "MAYBE", true, module.OptionValueInvalidCode},
		{"off at a collection", perList, setting.LevelCollection, module.ValueOff, true, ""},
		{"on at a collection whose hub uses it", perList, setting.LevelCollection, module.ValueOn, true, ""},
		{"on at a collection whose hub does not", perList, setting.LevelCollection, module.ValueOn, false, module.OptionNotInHubCode},
		{"an option chosen per hub at a collection", releases, setting.LevelCollection, module.ValueOff, true, module.OptionHubOnlyCode},
		{"on at a hub", releases, setting.LevelHub, module.ValueOn, false, ""},
	}
	for _, c := range cases {
		err := module.CheckOptionWrite(c.option, c.level, c.value, c.inUseAtHub)
		var refusal *shared.Error
		switch {
		case c.code == "" && err != nil:
			t.Errorf("%s: refused %v", c.name, err)
		case c.code != "" && (!errors.As(err, &refusal) || refusal.DetailCode != c.code):
			t.Errorf("%s: %v, want %s", c.name, err, c.code)
		}
	}
}

// An option in use without the option or the product it needs is the state a switch may not
// leave behind.
func TestUnmetOptionNamesWhatAnOptionNeeds(t *testing.T) {
	estimates := module.OptionRef{Module: module.Planning, Option: "estimates"}
	sprints := module.OptionRef{Module: module.Planning, Option: "sprints"}
	articles := module.OptionRef{Module: module.Knowledge, Option: "help_articles"}
	desk := module.OptionRef{Module: module.ServiceDesk}
	catalogue := []module.Option{
		{Module: module.Planning, Key: estimates.Option},
		{Module: module.Planning, Key: sprints.Option, Needs: []module.OptionRef{estimates}},
		{Module: module.Knowledge, Key: articles.Option, Needs: []module.OptionRef{desk}},
	}
	cases := []struct {
		name         string
		on           module.Set
		inUse        []module.OptionRef
		option, need module.OptionRef
		unmet        bool
	}{
		{"sprints with estimates", module.Set{module.Planning}, []module.OptionRef{sprints, estimates}, module.OptionRef{}, module.OptionRef{}, false},
		{"sprints without estimates", module.Set{module.Planning}, []module.OptionRef{sprints}, sprints, estimates, true},
		{"help articles without the desk", module.Set{module.Knowledge}, []module.OptionRef{articles}, articles, desk, true},
		{"help articles with the desk", module.Set{module.Knowledge, module.ServiceDesk}, []module.OptionRef{articles, module.TypesForms}, module.OptionRef{}, module.OptionRef{}, false},
		{"an option of a product off", module.Set{}, []module.OptionRef{sprints}, module.OptionRef{}, module.OptionRef{}, false},
		{"the desk without types and forms", module.Set{module.Workflows, module.ServiceDesk}, nil, desk, module.TypesForms, true},
		{"the desk with types and forms", module.Set{module.Workflows, module.ServiceDesk}, []module.OptionRef{module.TypesForms}, module.OptionRef{}, module.OptionRef{}, false},
		{"types and forms left out without the desk", module.Set{module.Workflows}, nil, module.OptionRef{}, module.OptionRef{}, false},
	}
	for _, c := range cases {
		option, need, unmet := module.UnmetOption(catalogue, c.on, func(ref module.OptionRef) bool { return slices.Contains(c.inUse, ref) })
		if unmet != c.unmet || option != c.option || need != c.need {
			t.Errorf("%s: %v needs %v (%v), want %v needs %v (%v)", c.name, option, need, unmet, c.option, c.need, c.unmet)
		}
	}
}

// UnmetOptions answers every unmet need, so a write can be refused for the needs it leaves unmet
// alone and not for one that stood before it.
func TestUnmetOptionsAnswersEveryUnmetNeed(t *testing.T) {
	estimates := module.OptionRef{Module: module.Planning, Option: "estimates"}
	sprints := module.OptionRef{Module: module.Planning, Option: "sprints"}
	articles := module.OptionRef{Module: module.Knowledge, Option: "help_articles"}
	desk := module.OptionRef{Module: module.ServiceDesk}
	catalogue := []module.Option{
		{Module: module.Planning, Key: estimates.Option},
		{Module: module.Planning, Key: sprints.Option, Needs: []module.OptionRef{estimates}},
		{Module: module.Knowledge, Key: articles.Option, Needs: []module.OptionRef{desk}},
	}
	inUse := []module.OptionRef{sprints, articles}
	got := module.UnmetOptions(catalogue, module.Set{module.Planning, module.Knowledge},
		func(ref module.OptionRef) bool { return slices.Contains(inUse, ref) }, nil)
	want := []module.UnmetNeed{{Option: sprints, Needed: estimates}, {Option: articles, Needed: desk}}
	if !slices.Equal(got, want) {
		t.Errorf("the unmet needs are %v, want %v", got, want)
	}
}

// Drafts is the hub's own switch as it stood before it became an option:
// its definition is knowledge.DraftsDefinition, so a hub that stores
// true keeps drafts whatever the workspace stores, and a hub storing nothing has none.
func TestDraftsStayTheHubsOwnSwitch(t *testing.T) {
	drafts, known := module.LookupOption(module.Drafts)
	if !known || drafts.SettingKey() != knowledge.DraftsKey {
		t.Fatalf("drafts: known %v, key %s", known, drafts.SettingKey())
	}
	if !reflect.DeepEqual(drafts.Definition(), knowledge.DraftsDefinition()) {
		t.Fatalf("its definition is %+v, want the space's %+v", drafts.Definition(), knowledge.DraftsDefinition())
	}
	at := func(level setting.Level, value bool) setting.Layer {
		return setting.Layer{Level: level, Entries: map[setting.Key]setting.Entry{knowledge.DraftsKey: {Value: value, Hold: setting.HoldSet}}}
	}
	none := setting.Layer{Level: setting.LevelWorkspace}
	cases := []struct {
		name   string
		layers []setting.Layer
		want   bool
	}{
		{"the hub stores true, nothing above", []setting.Layer{none, at(setting.LevelHub, true)}, true},
		{"the hub stores true, the workspace false", []setting.Layer{at(setting.LevelWorkspace, false), at(setting.LevelHub, true)}, true},
		{"the hub stores nothing", []setting.Layer{none, {Level: setting.LevelHub}}, false},
		{"the hub stores false", []setting.Layer{none, at(setting.LevelHub, false)}, false},
	}
	for _, c := range cases {
		if got := module.ResolveOption(drafts, true, c.layers...).InUse; got != c.want {
			t.Errorf("%s: in use %v, want %v", c.name, got, c.want)
		}
	}
}
