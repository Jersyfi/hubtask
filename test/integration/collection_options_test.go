// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	servicedeskservice "github.com/Jersyfi/hubtask/core/application/service/servicedesk"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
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

// UC-WRK-50 check 16 through the registry against PostgreSQL: with the desk on, a collection
// leaves out Types and forms while none of its types reaches the portal, and may not once one
// does (module.needed). Another workspace's portal type changes nothing here.
func TestACollectionLeavesOutTypesAndFormsUntilATypeReachesThePortal(t *testing.T) {
	ctx := context.Background()
	registry := optionsRegistry(t, func(modules *settingservice.Modules) {
		modules.PortalTypes = servicedeskservice.PortalOffer{EntryTypes: postgres.NewEntryTypeRepository()}
	})
	deskWith := func() (shared.ID, func(string) error) {
		tenant, author := seedOwnTenant(ctx, t)
		actor := withScopes(appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant, AccountID: author})
		invokeOption(ctx, t, registry, actor, settingservice.SetModuleName, usecase.Input{"module": "WORKFLOWS", "switch": "ON"})
		invokeOption(ctx, t, registry, actor, settingservice.SetModuleName, usecase.Input{"module": "SERVICE_DESK", "switch": "ON"})
		_, collection := hubWithCollection(ctx, t, tenant, author)
		leave := func(value string) error {
			_, err := registry.Invoke(ctx, settingservice.SetModuleOptionName, actor, usecase.Input{
				"module": "WORKFLOWS", "option": "types_forms", "value": value, "collection_id": collection.String(),
			})
			return err
		}
		return tenant, leave
	}
	tenant, leave := deskWith()
	if err := leave("OFF"); err != nil {
		t.Fatalf("leaving Types and forms out where no type reaches the portal: %v", err)
	}
	if err := leave(settingservice.OptionInherit); err != nil {
		t.Fatalf("leaving Types and forms to the hub: %v", err)
	}

	incident, err := work.NewEntryType(work.NewEntryTypeInput{
		ID: freshID(t), TenantID: tenant, Key: "incident", Level: work.ItemTask, Name: "Incident",
		Icon: "bug", ColorToken: "red", Behaviours: work.EntryBehaviours{Completable: true},
		Now: created, Text: text.Composing{},
	})
	if err != nil {
		t.Fatal(err)
	}
	form, err := work.NewForm(work.Form{Channels: []work.FormChannelRule{{Channel: work.ChannelPortal}}}, text.Composing{})
	if err != nil {
		t.Fatal(err)
	}
	incident, _ = incident.WithForm(form, created)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.NewEntryTypeRepository().Insert(ctx, incident)
	}); err != nil {
		t.Fatalf("storing a type the portal offers: %v", err)
	}
	var refusal *shared.Error
	if err := leave("OFF"); !errors.As(err, &refusal) || refusal.DetailCode != "module.needed" {
		t.Errorf("leaving Types and forms out where a type reaches the portal: %v, want module.needed", err)
	}

	_, strangers := deskWith()
	if err := strangers("OFF"); err != nil {
		t.Errorf("another workspace's portal type refused this collection's Types and forms: %v", err)
	}
}
