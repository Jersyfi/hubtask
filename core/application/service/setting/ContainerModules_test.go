// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A hub's and a collection's screens are drawn for the modules on at the hub (UC-INS-21 check 3):
// a module the workspace has on and the hub narrowed off is not listed there, for a collection of
// the hub either, while the workspace still lists it.
func TestTheModulesOnAtAHubAreWhatItsScreensAreDrawnFor(t *testing.T) {
	ctx := context.Background()
	modules, _, _ := fixture()
	set := settingservice.SetModule{Modules: modules}
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleCommand{Module: module.Planning, Switch: settingservice.SwitchOn}); err != nil {
		t.Fatal(err)
	}
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleCommand{Module: module.Planning, Switch: settingservice.SwitchOff, HubID: hub}); err != nil {
		t.Fatal(err)
	}

	read := settingservice.ListContainerModules{Modules: modules}
	for _, place := range []shared.ID{hub, list} {
		on, err := read.Execute(ctx, actor(), place)
		if err != nil {
			t.Fatalf("%s: %v", place, err)
		}
		if slices.Contains(on, module.Planning) {
			t.Errorf("%s lists PLANNING, which its hub has off", place)
		}
	}
	workspace, err := modules.On(ctx, actor(), "")
	if err != nil || !workspace.Has(module.Planning) {
		t.Errorf("the workspace lost PLANNING: %v, %v", workspace, err)
	}
}

// Whoever may not read the place learns nothing about its modules, and a place that does not exist
// is not found.
func TestTheModulesOnAtAPlaceNeedItsRead(t *testing.T) {
	ctx := context.Background()
	modules, _, _ := fixture()
	modules.Authorizer = authorizer{refuse: true}
	if _, err := (settingservice.ListContainerModules{Modules: modules}).Execute(ctx, actor(), hub); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a reader without READ was answered: %v", err)
	}
	modules.Authorizer = authorizer{}
	missing := shared.MustParseID("018f0000-0000-7000-8000-0000000000ee")
	if _, err := (settingservice.ListContainerModules{Modules: modules}).Execute(ctx, actor(), missing); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a missing place answered %v", err)
	}
}

// ModulesOn.options_on (contract §7.1): a hub names the options it uses, as `module.option`, and
// not one it leaves out; a product off at the hub names none of its options.
func TestThePlaceNamesTheOptionsInUseThere(t *testing.T) {
	ctx := context.Background()
	modules, store, _ := fixture()
	workflowsOn(store)
	store.rows[hubAt] = map[domain.Key]domain.Entry{
		ownLevelsKey:                   {Value: module.ValueOn, Hold: domain.HoldSet},
		"module.workflows.types_forms": {Value: module.ValueOff, Hold: domain.HoldSet},
	}
	read := settingservice.ListContainerModules{Modules: modules}.Descriptor()

	for _, place := range []shared.ID{hub, list} {
		out, err := read.Handler.Invoke(ctx, actor(), usecase.Input{"container_id": place.String()})
		if err != nil {
			t.Fatal(err)
		}
		if got := out["options_on"]; !slices.Equal(got.([]string), []string{"workflows.own_levels"}) {
			t.Errorf("%s names %v in use, want workflows.own_levels", place, got)
		}
	}
	store.rows[hubAt][module.Workflows.SettingKey()] = domain.Entry{Value: false, Hold: domain.HoldSet}
	out, err := read.Handler.Invoke(ctx, actor(), usecase.Input{"container_id": hub.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got := out["options_on"].([]string); len(got) != 0 {
		t.Errorf("a hub with Workflows off names %v in use", got)
	}
}

// The hub list's viewer reads the modules of every hub at once and answers each as the hub's own
// read does: a hub that narrowed one off lists it off, a hub that stores nothing the workspace's.
func TestTheHubsModulesReadTogetherAreEachHubsOwn(t *testing.T) {
	ctx := context.Background()
	modules, _, _ := fixture()
	second := shared.MustParseID("018f0000-0000-7000-8000-0000000000ef")
	set := settingservice.SetModule{Modules: modules}
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleCommand{Module: module.Planning, Switch: settingservice.SwitchOn}); err != nil {
		t.Fatal(err)
	}
	if _, err := set.Execute(ctx, actor(), settingservice.SetModuleCommand{Module: module.Planning, Switch: settingservice.SwitchOff, HubID: hub}); err != nil {
		t.Fatal(err)
	}
	read := settingservice.ListContainerModules{Modules: modules}
	alone, err := read.Execute(ctx, actor(), hub)
	if err != nil {
		t.Fatal(err)
	}
	together, err := modules.HubsOn(ctx, actor(), []shared.ID{hub, second})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(together[hub], alone) {
		t.Errorf("the hub read together lists %v, alone %v", together[hub], alone)
	}
	if slices.Contains(together[hub], module.Planning) || !slices.Contains(together[second], module.Planning) {
		t.Errorf("PLANNING: %v at the hub that narrowed it off, %v at the other", together[hub], together[second])
	}
}

// The layers above the workspace decide for the hubs read together too: a module the installation
// or the plan locks off is on at none, whatever the workspace switched, and one they set on without
// the workspace's word is on at each.
func TestTheInstallationAndThePlanDecideForTheHubsReadTogether(t *testing.T) {
	second := shared.MustParseID("018f0000-0000-7000-8000-0000000000ef")
	for _, level := range []domain.Level{domain.LevelInstance, domain.LevelPlan} {
		t.Run(string(level), func(t *testing.T) {
			ctx := context.Background()
			modules, store, _ := fixture()
			store.rows[workspaceAt] = map[domain.Key]domain.Entry{module.Planning.SettingKey(): {Value: true, Hold: domain.HoldSet}}
			above := store.instance
			if level == domain.LevelPlan {
				above = store.plan
			}
			above.Entries[module.Planning.SettingKey()] = domain.Entry{Value: false, Hold: domain.HoldLock}
			above.Entries[module.ServiceDesk.SettingKey()] = domain.Entry{Value: true, Hold: domain.HoldLock}

			together, err := modules.HubsOn(ctx, actor(), []shared.ID{hub, second})
			if err != nil {
				t.Fatal(err)
			}
			for _, at := range []shared.ID{hub, second} {
				if together[at].Has(module.Planning) || !together[at].Has(module.ServiceDesk) {
					t.Errorf("%s has %v on, want SERVICE_DESK and not PLANNING", at, together[at])
				}
			}
		})
	}
}
