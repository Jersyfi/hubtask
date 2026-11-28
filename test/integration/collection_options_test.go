// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// approvalsAt answers whether Approvals is in use at a hub or a collection, read through the
// registry.
func approvalsAt(ctx context.Context, t *testing.T, registry *usecase.Registry, actor appshared.ActorContext, in usecase.Input) bool {
	t.Helper()
	in["module"] = "WORKFLOWS"
	out := invokeOption(ctx, t, registry, actor, settingservice.ListModuleOptionsName, in)
	for _, row := range out["data"].([]usecase.Output) {
		if row["option"] == "approvals" {
			on, _ := row["on"].(bool)
			return on
		}
	}
	t.Fatal("approvals missing")
	return false
}

// UC-WRK-50 check 7 through the registry against PostgreSQL: a collection leaves out an option
// marked collection that its hub uses, while the hub keeps it, and never uses one its hub does not
// (module.option_not_in_hub); leaving it to the hub again gives it the hub's answer. Another
// workspace's actor neither reads nor writes the collection's options.
func TestACollectionLeavesOutAnOptionItsHubUses(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	actor := withScopes(appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant, AccountID: author})
	registry := optionsRegistry(t)
	invokeOption(ctx, t, registry, actor, settingservice.SetModuleName, usecase.Input{"module": "WORKFLOWS", "switch": "ON"})
	hub, collection := hubWithCollection(ctx, t, tenant, author)
	atHub := func() usecase.Input { return usecase.Input{"hub_id": hub.String()} }
	atCollection := func() usecase.Input { return usecase.Input{"collection_id": collection.String()} }
	write := func(value string, in usecase.Input) error {
		in["module"], in["option"], in["value"] = "WORKFLOWS", "approvals", value
		_, err := registry.Invoke(ctx, settingservice.SetModuleOptionName, actor, in)
		return err
	}

	if err := write("ON", atHub()); err != nil {
		t.Fatalf("Approvals at the hub: %v", err)
	}
	if !approvalsAt(ctx, t, registry, actor, atCollection()) {
		t.Fatal("the collection does not take the hub's Approvals")
	}
	if err := write("OFF", atCollection()); err != nil {
		t.Fatalf("leaving Approvals out at the collection: %v", err)
	}
	if approvalsAt(ctx, t, registry, actor, atCollection()) {
		t.Error("the collection that left Approvals out still uses it")
	}
	if !approvalsAt(ctx, t, registry, actor, atHub()) {
		t.Error("the hub lost Approvals with its collection")
	}

	if err := write("OFF", atHub()); err != nil {
		t.Fatalf("leaving Approvals out at the hub: %v", err)
	}
	var refusal *shared.Error
	if err := write("ON", atCollection()); !errors.As(err, &refusal) || refusal.DetailCode != "module.option_not_in_hub" {
		t.Errorf("a collection taking an option its hub leaves out: %v, want module.option_not_in_hub", err)
	}
	if err := write("ON", atHub()); err != nil {
		t.Fatalf("Approvals at the hub again: %v", err)
	}
	if err := write(settingservice.OptionInherit, atCollection()); err != nil {
		t.Fatalf("leaving Approvals to the hub: %v", err)
	}
	if !approvalsAt(ctx, t, registry, actor, atCollection()) {
		t.Error("the collection left to its hub does not use the hub's Approvals")
	}

	stranger, strangerAuthor := seedOwnTenant(ctx, t)
	other := withScopes(appshared.ActorContext{Kind: appshared.ActorUser, TenantID: stranger, AccountID: strangerAuthor})
	in := atCollection()
	in["module"] = "WORKFLOWS"
	if _, err := registry.Invoke(ctx, settingservice.ListModuleOptionsName, other, in); err == nil {
		t.Error("another workspace read the collection's options")
	}
	in = atCollection()
	in["module"], in["option"], in["value"] = "WORKFLOWS", "approvals", "OFF"
	if _, err := registry.Invoke(ctx, settingservice.SetModuleOptionName, other, in); err == nil {
		t.Error("another workspace wrote the collection's option")
	}
	if !approvalsAt(ctx, t, registry, actor, atCollection()) {
		t.Error("another workspace's write reached the collection")
	}
}
