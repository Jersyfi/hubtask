// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// optionsRegistry is the module and option operations on one registry against the database.
func optionsRegistry(t *testing.T, wire ...func(*settingservice.Modules)) *usecase.Registry {
	t.Helper()
	ctx := context.Background()
	fixed := portclock.Fixed(created)
	ids := clockadapter.NewUUIDv7(fixed)
	hybrid, err := clockadapter.NewHybridClock(fixed, "server-integration")
	if err != nil {
		t.Fatalf("building the clock: %v", err)
	}
	modules := settingservice.Modules{
		Settings: postgres.SettingRepository{}, Containers: containerRepo(), Authorizer: allowAll{},
		Audit: postgres.NewAuditSink(ids), UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Clock: fixed, IDs: ids,
		Epochs: postgres.NewEpochRepository(), Hold: postgres.NewConfigRepository(),
		Changes: postgres.NewChangeLog(), HLC: hybrid, Hubs: postgres.SettingRepository{},
	}
	for _, w := range wire {
		w(&modules)
	}
	registry, err := usecase.NewRegistry(nil,
		settingservice.ListModules{Modules: modules}.Descriptor(),
		settingservice.SetModule{Modules: modules}.Descriptor(),
		settingservice.ListModuleOptions{Modules: modules}.Descriptor(),
		settingservice.SetModuleOption{Modules: modules}.Descriptor(),
		settingservice.SetModuleStandardSet{Modules: modules}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

func invokeOption(ctx context.Context, t *testing.T, registry *usecase.Registry, actor appshared.ActorContext, name string, in usecase.Input) usecase.Output {
	t.Helper()
	out, err := registry.Invoke(ctx, name, actor, in)
	if err != nil {
		t.Fatalf("%s %v: %v", name, in, err)
	}
	return out
}

// ownLevelsAtHub answers whether own levels is in use at the hub, read through the registry.
func ownLevelsAtHub(ctx context.Context, t *testing.T, registry *usecase.Registry, actor appshared.ActorContext, hub shared.ID) bool {
	t.Helper()
	out := invokeOption(ctx, t, registry, actor, settingservice.ListModuleOptionsName,
		usecase.Input{"module": "WORKFLOWS", "hub_id": hub.String()})
	for _, row := range out["data"].([]usecase.Output) {
		if row["option"] == "own_levels" {
			on, _ := row["on"].(bool)
			return on
		}
	}
	t.Fatal("own levels missing")
	return false
}

// UC-WRK-50 check 10 through the registry against PostgreSQL: the workspace's administrator saves
// a product's standard set; a hub switching the product on afterwards gets the changed set, and no
// hub using the product changes - neither one that switched it on itself nor one that inherits it.
// The workspace's count of hubs using the product (ModuleState.hubs_using) counts both.
func TestAChangedStandardSetReachesOnlyHubsAddingTheProductAfterwards(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	actor := withScopes(appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant, AccountID: author})
	registry := optionsRegistry(t)

	// The hubs are made after the workspace's switch, so each starts with Workflows on.
	invokeOption(ctx, t, registry, actor, settingservice.SetModuleName, usecase.Input{"module": "WORKFLOWS", "switch": "ON"})
	inheriting, _ := hubWithCollection(ctx, t, tenant, author)
	switched, _ := hubWithCollection(ctx, t, tenant, author)
	later, _ := hubWithCollection(ctx, t, tenant, author)
	invokeOption(ctx, t, registry, actor, settingservice.SetModuleName, usecase.Input{"module": "WORKFLOWS", "switch": "OFF", "hub_id": later.String()})
	invokeOption(ctx, t, registry, actor, settingservice.SetModuleName, usecase.Input{"module": "WORKFLOWS", "switch": "ON", "hub_id": switched.String()})
	for _, hub := range []shared.ID{inheriting, switched} {
		if ownLevelsAtHub(ctx, t, registry, actor, hub) {
			t.Fatalf("the hub %s uses own levels before the standard set holds it", hub)
		}
	}

	invokeOption(ctx, t, registry, actor, settingservice.SetModuleStandardSetName,
		usecase.Input{"module": "WORKFLOWS", "options": map[string]any{"own_levels": "ON"}})
	for _, hub := range []shared.ID{inheriting, switched} {
		if ownLevelsAtHub(ctx, t, registry, actor, hub) {
			t.Errorf("the hub %s, which used Workflows before the save, changed with the standard set", hub)
		}
	}
	invokeOption(ctx, t, registry, actor, settingservice.SetModuleName, usecase.Input{"module": "WORKFLOWS", "switch": "ON", "hub_id": later.String()})
	if !ownLevelsAtHub(ctx, t, registry, actor, later) {
		t.Error("the hub switching Workflows on after the save did not get the changed standard set")
	}

	out := invokeOption(ctx, t, registry, actor, settingservice.ListModulesName, usecase.Input{})
	for _, row := range out["modules"].([]usecase.Output) {
		if row["module"] == "WORKFLOWS" && row["hubs_using"] != 3 {
			t.Errorf("the workspace counts %v hubs using Workflows, want 3", row["hubs_using"])
		}
	}
}
