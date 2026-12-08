// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

var (
	workspaceAt = settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: tenant}
	hubAt       = settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}
)

func optionRow(t *testing.T, rows []settingservice.OptionRow, ref module.OptionRef) settingservice.OptionRow {
	t.Helper()
	for _, row := range rows {
		if row.Option.Ref() == ref {
			return row
		}
	}
	t.Fatalf("%s missing", ref)
	return settingservice.OptionRow{}
}

func switchOption(value string, hubID, collectionID shared.ID) settingservice.SetModuleOptionCommand {
	return settingservice.SetModuleOptionCommand{Option: module.OwnLevels, Value: value, HubID: hubID, CollectionID: collectionID}
}

func workflowsOn(store *memorySettings) {
	store.rows[workspaceAt] = map[domain.Key]domain.Entry{
		module.Workflows.SettingKey(): {Value: true, Hold: domain.HoldSet},
	}
}

// The options of a product at the workspace and a hub (contract §7.2): at the workspace an option
// allowed is in use; a hub uses it where it is on there.
func TestTheOptionsOfAProductAreListedAtThePlace(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	read := settingservice.ListModuleOptions{Modules: modules}

	rows, err := read.Execute(ctx, actor(), module.Workflows, "", "")
	if err != nil {
		t.Fatal(err)
	}
	row := optionRow(t, rows, module.OwnLevels)
	if !row.InUse || row.Resolution.Effective != module.ValueAvailable || row.Resolution.Source != domain.LevelDefault {
		t.Errorf("own levels at the workspace = %+v, want allowed, in use, AVAILABLE by default", row)
	}
	if rows, err = read.Execute(ctx, actor(), module.Workflows, hub, ""); err != nil {
		t.Fatal(err)
	}
	if optionRow(t, rows, module.OwnLevels).InUse {
		t.Error("a hub that stores nothing uses an option outside the standard set")
	}
	if rows, err = read.Execute(ctx, actor(), module.Posts, "", ""); err != nil || len(rows) != 0 {
		t.Errorf("a product without options answers %v, %v", rows, err)
	}
	if output := settingservice.OptionsOutput([]settingservice.OptionRow{row})["data"].([]usecase.Output); len(output) != 1 ||
		output[0]["setting"] != string(ownLevelsKey) || output[0]["kind"] != "CHOICE" || output[0]["on"] != true {
		t.Errorf("the row reads %v", output)
	}
}

// UC-WRK-50 checks 6 and 9: a hub adds or leaves out an option inside what is allowed above, and
// every refusal names its reason.
func TestAHubAddsOrLeavesOutAnOption(t *testing.T) {
	ctx := context.Background()
	modules, store, sink := fixture()
	set := settingservice.SetModuleOption{Modules: modules}

	if _, err := set.Execute(ctx, actor(), switchOption(module.ValueOn, hub, "")); !refusedWith(err, module.OffCode) {
		t.Errorf("an option where the product is off = %v, want module.off", err)
	}
	workflowsOn(store)
	rows, err := set.Execute(ctx, actor(), switchOption(module.ValueOn, hub, ""))
	if err != nil {
		t.Fatal(err)
	}
	if row := optionRow(t, rows, module.OwnLevels); !row.InUse || row.Resolution.Source != domain.LevelHub {
		t.Errorf("own levels after the hub added it = %+v", row)
	}
	if rows, err = set.Execute(ctx, actor(), switchOption(module.ValueOff, hub, "")); err != nil || optionRow(t, rows, module.OwnLevels).InUse {
		t.Errorf("own levels after the hub left it out = %v, %v", rows, err)
	}
	if _, err = set.Execute(ctx, actor(), switchOption(settingservice.OptionInherit, hub, "")); err != nil {
		t.Fatal(err)
	}
	if _, held := store.rows[hubAt][ownLevelsKey]; held {
		t.Error("INHERIT kept the hub's own value")
	}

	refusals := []struct {
		name string
		cmd  settingservice.SetModuleOptionCommand
		code string
	}{
		{"AVAILABLE at a hub", switchOption(module.ValueAvailable, hub, ""), module.OptionValueInvalidCode},
		{"a value no option takes", switchOption("MAYBE", hub, ""), module.OptionValueInvalidCode},
		{"a collection, for an option each hub chooses", switchOption(module.ValueOff, "", list), module.OptionHubOnlyCode},
		{"a collection leaving it to its hub, all the same", switchOption(settingservice.OptionInherit, "", list), module.OptionHubOnlyCode},
		{"an option the product does not have", settingservice.SetModuleOptionCommand{
			Option: module.OptionRef{Module: module.Workflows, Option: "nothing"}, Value: module.ValueOn,
		}, module.OptionUnknownCode},
		{"hubs named with a hub's write", settingservice.SetModuleOptionCommand{
			Option: module.OwnLevels, Value: module.ValueOn, HubID: hub, HubIDs: []shared.ID{hub},
		}, "module.hubs_with_on_only"},
	}
	for _, refusal := range refusals {
		if _, err := set.Execute(ctx, actor(), refusal.cmd); !refusedWith(err, refusal.code) {
			t.Errorf("%s = %v, want %s", refusal.name, err, refusal.code)
		}
	}

	// Not allowed at the workspace: a hub never adds it.
	if _, err = set.Execute(ctx, actor(), switchOption(module.ValueOff, "", "")); err != nil {
		t.Fatal(err)
	}
	if _, err = set.Execute(ctx, actor(), switchOption(module.ValueOn, hub, "")); !refusedWith(err, "setting.not_allowed") {
		t.Errorf("a hub adding what the workspace does not allow = %v, want setting.not_allowed", err)
	}
	// A plan's lock holds at the workspace.
	store.plan.Entries[ownLevelsKey] = domain.Entry{Value: module.ValueOn, Hold: domain.HoldLock}
	if _, err = set.Execute(ctx, actor(), switchOption(module.ValueAvailable, "", "")); !refusedWith(err, "setting.locked") {
		t.Errorf("a workspace's write under a plan's lock = %v, want setting.locked", err)
	}

	for _, entry := range sink.entries {
		if entry.Action != settingservice.ModuleOptionSwitchedAction || entry.ActorID != lena {
			t.Errorf("trail entry %+v", entry)
		}
	}
	if len(sink.entries) != 4 {
		t.Errorf("the trail holds %d entries, want one per write, 4", len(sink.entries))
	}
}

// UC-WRK-50 check 10: the workspace changes a product's standard set; a hub adding the product
// afterwards gets the changed set, and no hub using it changes - each keeps what it had as its own.
func TestAStandardSetReachesOnlyTheHubsThatAddTheProductLater(t *testing.T) {
	ctx := context.Background()
	modules, store, sink := fixture()
	workflowsOn(store)
	using := shared.MustParseID("018f0000-0000-7000-8000-000000000011")
	without := shared.MustParseID("018f0000-0000-7000-8000-000000000012")
	decided := shared.MustParseID("018f0000-0000-7000-8000-000000000013")
	store.hubs = []shared.ID{using, without, decided}
	store.rows[settingrepo.Place{Level: domain.LevelHub, ScopeID: without}] = map[domain.Key]domain.Entry{
		module.Workflows.SettingKey(): {Value: false, Hold: domain.HoldSet},
	}
	store.rows[settingrepo.Place{Level: domain.LevelHub, ScopeID: decided}] = map[domain.Key]domain.Entry{
		ownLevelsKey: {Value: module.ValueOn, Hold: domain.HoldSet},
	}
	set := settingservice.SetModuleOption{Modules: modules}

	if _, err := set.Execute(ctx, actor(), switchOption(module.ValueOn, "", "")); err != nil {
		t.Fatal(err)
	}
	stored := func(id shared.ID) any {
		return store.rows[settingrepo.Place{Level: domain.LevelHub, ScopeID: id}][ownLevelsKey].Value
	}
	if stored(using) != module.ValueOff {
		t.Errorf("the hub using Workflows stores %v, want what it had, OFF", stored(using))
	}
	if stored(without) != nil || stored(decided) != module.ValueOn {
		t.Errorf("a hub without the product or with its own value was written: %v, %v", stored(without), stored(decided))
	}
	// The hub made afterwards is the fixture's own, unknown to the store's list.
	rows, err := settingservice.ListModuleOptions{Modules: modules}.Execute(ctx, actor(), module.Workflows, hub, "")
	if err != nil {
		t.Fatal(err)
	}
	if !optionRow(t, rows, module.OwnLevels).InUse {
		t.Error("a hub made after the change does not get the changed standard set")
	}
	if last := sink.entries[len(sink.entries)-1]; len(last.Changes) < 2 {
		t.Errorf("the trail does not count the hubs kept: %+v", last.Changes)
	}

	// A write that leaves what a hub storing nothing uses unchanged writes no hub.
	store.hubs = append(store.hubs, shared.MustParseID("018f0000-0000-7000-8000-000000000014"))
	if _, err := set.Execute(ctx, actor(), switchOption(module.ValueOn, "", "")); err != nil {
		t.Fatal(err)
	}
	if stored(store.hubs[3]) != nil {
		t.Error("an unchanged standard set wrote a hub")
	}

	// The hubs named get the option as well.
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleOptionCommand{
		Option: module.OwnLevels, Value: module.ValueAvailable, HubIDs: []shared.ID{hub},
	}); err != nil {
		t.Fatal(err)
	}
	if got := store.rows[hubAt][ownLevelsKey].Value; got != module.ValueOn {
		t.Errorf("the hub named stores %v, want ON", got)
	}
}

// UC-WRK-50 check 6: a hub adding a product gets the workspace's standard set of its options as its
// own, so a later change of the set leaves it as it was.
func TestAHubAddingAProductKeepsTheStandardSetItGot(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	store.rows[workspaceAt][ownLevelsKey] = domain.Entry{Value: module.ValueOn, Hold: domain.HoldSet}
	store.hubs = []shared.ID{hub}
	switchModule := settingservice.SetModule{Modules: modules}

	if _, err := switchModule.Execute(ctx, actor(), settingservice.SetModuleCommand{
		Module: module.Workflows, Switch: settingservice.SwitchOn, HubID: hub,
	}); err != nil {
		t.Fatal(err)
	}
	if got := store.rows[hubAt][ownLevelsKey].Value; got != module.ValueOn {
		t.Fatalf("the hub stores %v for own levels, want the standard set's ON", got)
	}
	if _, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), switchOption(module.ValueAvailable, "", "")); err != nil {
		t.Fatal(err)
	}
	rows, err := settingservice.ListModuleOptions{Modules: modules}.Execute(ctx, actor(), module.Workflows, hub, "")
	if err != nil {
		t.Fatal(err)
	}
	if !optionRow(t, rows, module.OwnLevels).InUse {
		t.Error("a change of the standard set reached a hub that had added the product")
	}

	// The chosen hubs of a workspace's switch get the set as well.
	chosen := shared.MustParseID("018f0000-0000-7000-8000-000000000021")
	store.rows[workspaceAt] = map[domain.Key]domain.Entry{ownLevelsKey: {Value: module.ValueOn, Hold: domain.HoldSet}}
	store.hubs = append(store.hubs, chosen)
	modules.Containers = everyHub{}
	if _, err := (settingservice.SetModule{Modules: modules}).Execute(ctx, actor(), settingservice.SetModuleCommand{
		Module: module.Workflows, Switch: settingservice.SwitchOn, HubIDs: []shared.ID{chosen},
	}); err != nil {
		t.Fatal(err)
	}
	if got := store.rows[settingrepo.Place{Level: domain.LevelHub, ScopeID: chosen}][ownLevelsKey].Value; got != module.ValueOn {
		t.Errorf("a chosen hub stores %v for own levels, want ON", got)
	}
}

// A module's read lists its options at the place (contract §7.1, ModuleState.options): a hub that
// stores own levels on answers it in use there, and a product without options an empty list.
func TestAModulesReadListsItsOptions(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	store.rows[hubAt] = map[domain.Key]domain.Entry{ownLevelsKey: {Value: module.ValueOn, Hold: domain.HoldSet}}

	out, err := settingservice.ListModules{Modules: modules}.Descriptor().Handler.Invoke(ctx, actor(), usecase.Input{"hub_id": hub.String()})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range out["modules"].([]usecase.Output) {
		options := row["options"].([]usecase.Output)
		switch row["module"] {
		case string(module.Workflows):
			own := map[string]usecase.Output{}
			for _, option := range options {
				own[option["option"].(string)] = option
			}
			if len(options) != len(module.Workflows.Options()) || own[module.OwnLevels.Option]["on"] != true ||
				own[module.OwnLevels.Option]["source"] != string(domain.LevelHub) {
				t.Errorf("Workflows' options at the hub read %v", options)
			}
		case string(module.Posts):
			if len(options) != 0 {
				t.Errorf("Posts lists options %v", options)
			}
		}
	}
}

// UC-WRK-50 check 6: the desk needs Types and forms. Switching the desk on in a hub adds it there,
// even where the workspace keeps it out of the standard set; a hub using the desk may not leave it
// out (`module.needed`); and where the workspace does not allow it, the desk is not switched on.
func TestTheDeskAddsTypesAndFormsAndKeepsIt(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	typesForms := module.TypesForms
	typesKey := domain.Key("module.workflows.types_forms")
	store.rows[workspaceAt][typesKey] = domain.Entry{Value: module.ValueAvailable, Hold: domain.HoldSet}
	store.rows[workspaceAt][module.ServiceDesk.SettingKey()] = domain.Entry{Value: true, Hold: domain.HoldSet}
	store.hubs = []shared.ID{hub}
	switchModule := settingservice.SetModule{Modules: modules}

	if _, err := switchModule.Execute(ctx, actor(), settingservice.SetModuleCommand{
		Module: module.ServiceDesk, Switch: settingservice.SwitchOn, HubID: hub,
	}); err != nil {
		t.Fatal(err)
	}
	if got := store.rows[hubAt][typesKey].Value; got != module.ValueOn {
		t.Fatalf("the hub stores %v for types and forms, want ON with the desk", got)
	}
	_, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(),
		settingservice.SetModuleOptionCommand{Option: typesForms, Value: module.ValueOff, HubID: hub})
	var refusal *shared.Error
	if !refusedWith(err, "module.needed") || !errors.As(err, &refusal) ||
		refusal.Params["module"] != "workflows.types_forms" || refusal.Params["needed_by"] != "SERVICE_DESK" {
		t.Errorf("leaving types and forms out beside the desk = %v, want module.needed by SERVICE_DESK", err)
	}

	other := shared.MustParseID("018f0000-0000-7000-8000-000000000022")
	store.hubs = append(store.hubs, other)
	modules.Containers = everyHub{}
	store.rows[workspaceAt][typesKey] = domain.Entry{Value: module.ValueOff, Hold: domain.HoldSet}
	if _, err := (settingservice.SetModule{Modules: modules}).Execute(ctx, actor(), settingservice.SetModuleCommand{
		Module: module.ServiceDesk, Switch: settingservice.SwitchOn, HubID: other,
	}); !refusedWith(err, module.OptionOffCode) {
		t.Errorf("the desk where types and forms is not allowed = %v, want module.option_off", err)
	}
}

// permissionGate refuses the permissions it names and admits every other.
type permissionGate struct{ refuse map[string]bool }

func (g permissionGate) Authorize(_ context.Context, _ appshared.ActorContext, request access.Request) error {
	if g.refuse[string(request.Permission)] {
		return shared.ErrForbidden
	}
	return nil
}

// A flag option opens something to the world: at the workspace setModuleOption asks the flag's own
// writer (MANAGE_MEMBERS) beside STRUCTURE, an agent never switches it, and a hub's true where the
// workspace keeps it closed is refused.
func TestAFlagOptionIsSwitchedByWhoMayOpenIt(t *testing.T) {
	ctx := context.Background()
	desk := func() (settingservice.Modules, *memorySettings) {
		modules, store, _ := fixture()
		for _, at := range []settingrepo.Place{workspaceAt, hubAt} {
			store.rows[at] = map[domain.Key]domain.Entry{
				module.ServiceDesk.SettingKey(): {Value: true, Hold: domain.HoldSet},
				module.Workflows.SettingKey():   {Value: true, Hold: domain.HoldSet},
			}
		}
		return modules, store
	}
	forms := func(value string, hubID shared.ID) settingservice.SetModuleOptionCommand {
		return settingservice.SetModuleOptionCommand{Option: module.PublicForms, Value: value, HubID: hubID}
	}

	modules, store := desk()
	modules.Authorizer = permissionGate{refuse: map[string]bool{"MANAGE_MEMBERS": true}}
	if _, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), forms(module.ValueOn, "")); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("STRUCTURE alone switched public forms on at the workspace: %v", err)
	}
	if _, held := store.rows[workspaceAt]["servicedesk.public_forms"]; held {
		t.Error("the refused switch was stored")
	}

	modules, _ = desk()
	agent := actor()
	agent.Kind = appshared.ActorAIAgent
	if _, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, agent, forms(module.ValueOn, "")); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("an agent switched public forms on: %v", err)
	}

	modules, store = desk()
	if _, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), forms(module.ValueOn, hub)); err == nil {
		t.Error("a hub opened public forms the workspace keeps closed")
	}
	if _, held := store.rows[hubAt]["servicedesk.public_forms"]; held {
		t.Error("the hub's refused true was stored")
	}

	modules, store = desk()
	rows, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), forms(module.ValueOn, ""))
	if err != nil {
		t.Fatal(err)
	}
	if got := store.rows[workspaceAt]["servicedesk.public_forms"].Value; got != true {
		t.Errorf("the workspace stores %v, want true", got)
	}
	if row := optionRow(t, rows, module.PublicForms); !row.InUse || row.Resolution.Effective != true {
		t.Errorf("public forms at the workspace = %+v, want in use", row)
	}
	rows, err = (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), forms(module.ValueOff, hub))
	if err != nil {
		t.Fatal(err)
	}
	if row := optionRow(t, rows, module.PublicForms); row.InUse || store.rows[hubAt]["servicedesk.public_forms"].Value != false {
		t.Errorf("the hub's narrowing = %+v, want out of use and false stored", row)
	}
}

// waiting is how many drafts wait in each hub's space.
type waiting map[shared.ID]int

func (w waiting) Pending(_ context.Context, hubID shared.ID) (int, error) { return w[hubID], nil }

// Drafts is decided as the flag it was (domain-model.md §2): a hub switches it on with nothing
// stored above, the workspace stores none, and a hub leaves it only once no draft waits, as
// SetSpaceDrafts does (UC-DOC-15).
func TestDraftsLeaveAHubOnlyOnceNoDraftWaits(t *testing.T) {
	ctx := context.Background()
	wiki := func(pending int) (settingservice.Modules, *memorySettings) {
		modules, store, _ := fixture()
		for _, at := range []settingrepo.Place{workspaceAt, hubAt} {
			store.rows[at] = map[domain.Key]domain.Entry{module.Knowledge.SettingKey(): {Value: true, Hold: domain.HoldSet}}
		}
		modules.Drafts = waiting{hub: pending}
		return modules, store
	}
	drafts := func(value string, hubID shared.ID) settingservice.SetModuleOptionCommand {
		return settingservice.SetModuleOptionCommand{Option: module.Drafts, Value: value, HubID: hubID}
	}

	modules, store := wiki(0)
	rows, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), drafts(module.ValueOn, hub))
	if err != nil {
		t.Fatal(err)
	}
	if got := store.rows[hubAt]["knowledge.drafts"].Value; got != true || !optionRow(t, rows, module.Drafts).InUse {
		t.Errorf("the hub stores %v, in use %v; want true and in use", got, optionRow(t, rows, module.Drafts).InUse)
	}
	if _, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), drafts(module.ValueOn, "")); err == nil {
		t.Error("the workspace stored drafts, which each hub decides alone")
	}

	for _, value := range []string{module.ValueOff, settingservice.OptionInherit} {
		modules, store = wiki(2)
		store.rows[hubAt]["knowledge.drafts"] = domain.Entry{Value: true, Hold: domain.HoldSet}
		_, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), drafts(value, hub))
		if !refusedWith(err, "pages.drafts_pending") {
			t.Errorf("%s with two drafts waiting = %v, want pages.drafts_pending", value, err)
		}
		if got := store.rows[hubAt]["knowledge.drafts"].Value; got != true {
			t.Errorf("%s: the hub stores %v after the refusal, want true", value, got)
		}
	}
	modules, store = wiki(0)
	store.rows[hubAt]["knowledge.drafts"] = domain.Entry{Value: true, Hold: domain.HoldSet}
	if _, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), drafts(module.ValueOff, hub)); err != nil {
		t.Fatalf("leaving drafts with none waiting: %v", err)
	}
	if got := store.rows[hubAt]["knowledge.drafts"].Value; got != false {
		t.Errorf("the hub stores %v, want false", got)
	}
}

// portalTypes answers whether a collection's types carry a portal channel.
type portalTypes map[shared.ID]bool

func (p portalTypes) OffersThroughPortal(_ context.Context, collection work.Container) (bool, error) {
	return p[collection.ID], nil
}

// UC-WRK-50 check 16: with the desk on, a collection leaves out Types and forms unless its types
// carry a portal channel; there leaving it out is refused (module.needed), as at the hub.
func TestACollectionLeavesOutTypesAndFormsUnlessItsTypesReachThePortal(t *testing.T) {
	ctx := context.Background()
	typesKey := domain.Key("module.workflows.types_forms")
	leaveOut := settingservice.SetModuleOptionCommand{Option: module.TypesForms, Value: module.ValueOff, CollectionID: list}
	for _, c := range []struct {
		name   string
		portal bool
		want   string
	}{
		{"no type of the collection reaches the portal", false, ""},
		{"a type of the collection reaches the portal", true, "module.needed"},
	} {
		t.Run(c.name, func(t *testing.T) {
			modules, store, _ := fixture()
			workflowsOn(store)
			store.rows[workspaceAt][module.ServiceDesk.SettingKey()] = domain.Entry{Value: true, Hold: domain.HoldSet}
			store.rows[hubAt] = map[domain.Key]domain.Entry{typesKey: {Value: module.ValueOn, Hold: domain.HoldSet}}
			modules.PortalTypes = portalTypes{list: c.portal}

			_, err := (settingservice.SetModuleOption{Modules: modules}).Execute(ctx, actor(), leaveOut)
			if c.want == "" && err != nil {
				t.Errorf("leaving types and forms out = %v, want it left out", err)
			}
			if c.want != "" && !refusedWith(err, c.want) {
				t.Errorf("leaving types and forms out = %v, want %s", err, c.want)
			}
		})
	}
}

// A write is refused for a need it leaves unmet, not for one that stood before it: at the workspace
// Help articles is in use wherever the Wiki is allowed, so with the desk off its need stands unmet,
// and a template switching Planning's options on there was refused module.needed for it.
func TestAnOptionWriteIsNotRefusedForANeedThatStoodBefore(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	store.rows[workspaceAt][module.Knowledge.SettingKey()] = domain.Entry{Value: true, Hold: domain.HoldSet}
	store.rows[workspaceAt][module.Planning.SettingKey()] = domain.Entry{Value: true, Hold: domain.HoldSet}
	store.rows[workspaceAt][module.ServiceDesk.SettingKey()] = domain.Entry{Value: false, Hold: domain.HoldSet}
	set := settingservice.SetModuleOption{Modules: modules}
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleOptionCommand{
		Option: module.OptionRef{Module: module.Planning, Option: "estimates"}, Value: module.ValueOn,
	}); err != nil {
		t.Fatalf("estimates on beside help articles without the desk = %v, want it written", err)
	}
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleOptionCommand{
		Option: module.OptionRef{Module: module.Planning, Option: "sprints"}, Value: module.ValueOn,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleOptionCommand{
		Option: module.OptionRef{Module: module.Planning, Option: "estimates"}, Value: module.ValueOff,
	}); !refusedWith(err, "module.needed") {
		t.Errorf("estimates off under sprints = %v, want module.needed", err)
	}
}

// UC-WRK-50 check 17: a flag each hub decides alone - the Wiki's Drafts - says so in its row, so a
// hub's switch is never greyed for a workspace's decision nobody took; an option the workspace
// decides does not.
func TestAnOptionEachHubDecidesAloneSaysSo(t *testing.T) {
	drafts, found := module.LookupOption(module.Drafts)
	if !found {
		t.Fatal("the Wiki's drafts are not in the catalogue")
	}
	sprints, found := module.LookupOption(module.OptionRef{Module: module.Planning, Option: "sprints"})
	if !found {
		t.Fatal("Planning's sprints are not in the catalogue")
	}
	if out := settingservice.OptionOutput(settingservice.OptionRow{Option: drafts}); out["hub_alone"] != true {
		t.Errorf("drafts answered hub_alone %v", out["hub_alone"])
	}
	if out := settingservice.OptionOutput(settingservice.OptionRow{Option: sprints}); out["hub_alone"] != false {
		t.Errorf("sprints answered hub_alone %v", out["hub_alone"])
	}
}

// Contract §7.1, ModuleOption.storable: each option's row says what the place may store under the
// levels above, so a configuration plan refuses what the option's write would - a hub under the
// workspace's OFF only OFF, a hub under its lock nothing, the workspace all three.
func TestAnOptionsRowSaysWhatThePlaceMayStore(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	store.rows[workspaceAt][ownLevelsKey] = domain.Entry{Value: module.ValueOff, Hold: domain.HoldSet}
	store.rows[workspaceAt][domain.Key("module.workflows.approvals")] = domain.Entry{Value: module.ValueOn, Hold: domain.HoldLock}
	read := settingservice.ListModuleOptions{Modules: modules}

	rows, err := read.Execute(ctx, actor(), module.Workflows, hub, "")
	if err != nil {
		t.Fatal(err)
	}
	out := settingservice.OptionsOutput(rows)["data"].([]usecase.Output)
	storable := map[string]any{}
	for _, row := range out {
		storable[row["option"].(string)] = row["storable"]
	}
	if got := storable["own_levels"]; !slices.Equal(got.([]string), []string{module.ValueOff}) {
		t.Errorf("under the workspace's OFF a hub may store %v, want OFF alone", got)
	}
	if got := storable["approvals"]; len(got.([]string)) != 0 {
		t.Errorf("under the workspace's lock a hub may store %v, want nothing", got)
	}
	if rows, err = read.Execute(ctx, actor(), module.Workflows, "", ""); err != nil {
		t.Fatal(err)
	}
	if got := optionRow(t, rows, module.OwnLevels).Storable; !slices.Equal(got, []string{module.ValueOn, module.ValueAvailable, module.ValueOff}) {
		t.Errorf("the workspace may store %v, want ON, AVAILABLE and OFF", got)
	}
}
