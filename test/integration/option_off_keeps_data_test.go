// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	planningservice "github.com/Jersyfi/hubtask/core/application/service/planning"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/text"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// releasesCatalogueFor wires the option operations and a hub's releases behind the option gate,
// with the real module settings and authorizer, so Releases is judged at the hub as the server
// judges it.
func releasesCatalogueFor(ctx context.Context, t *testing.T) *usecase.Registry {
	t.Helper()
	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	fixed := portclock.Fixed(created)
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	hybrid, err := clockadapter.NewHybridClock(fixed, "server-integration")
	if err != nil {
		t.Fatalf("building the clock: %v", err)
	}
	sink := postgres.NewAuditSink(ids)
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork, Audit: sink, Clock: fixed,
	}
	modules := settingservice.Modules{
		Settings: postgres.SettingRepository{}, Containers: containerRepo(), Authorizer: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, Epochs: postgres.NewEpochRepository(),
		Hold: postgres.NewConfigRepository(), Changes: postgres.NewChangeLog(), HLC: hybrid,
		Hubs: postgres.SettingRepository{},
	}
	store := postgres.NewPlanningRepository()
	planner := planningservice.Planner{
		Plans: store, Releases: store.Releases(), Containers: containerRepo(), Items: itemRepo(),
		Authorizer: authorizer, Reader: authorizer, Options: modules, Audit: sink, UnitOfWork: unitOfWork,
		Clock: fixed, IDs: ids, Text: text.Composing{}, Changes: postgres.NewChangeLog(), HLC: hybrid,
	}
	gate := settingservice.ModuleGate{Modules: modules, Items: itemRepo(), Objects: map[string]settingservice.GateObject{
		"release_id": func(ctx context.Context, id shared.ID) (shared.ID, error) {
			found, err := store.Releases().Find(ctx, id)
			return found.HubID, err
		},
	}}
	registry, err := usecase.NewRegistry(gate.Wrap(nil),
		settingservice.SetModule{Modules: modules}.Descriptor(),
		settingservice.SetModuleOption{Modules: modules}.Descriptor(),
		planningservice.CreateRelease{Planner: planner}.Descriptor(),
		planningservice.ListReleases{Planner: planner}.Descriptor(),
		planningservice.ReadRelease{Planner: planner}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

// UC-WRK-50 check 8 against PostgreSQL: a hub that leaves Releases out keeps its releases - the
// rows stay, every read is refused module.option_off - and switched on again it answers each of
// them as before. Own levels is not the option here: a level is the base's and stays listed
// (application.md §3.1). Another workspace reads none of the hub's releases, on or off.
func TestAnOptionLeftOutHidesWhatItHoldsAndDeletesNothing(t *testing.T) {
	ctx := context.Background()
	registry := releasesCatalogueFor(ctx, t)
	tenant, owner, hub, _ := levelsWorkspace(ctx, t)
	owner.Scopes = append(owner.Scopes, "workspace:read")
	invokeOption(ctx, t, registry, owner, settingservice.SetModuleName, usecase.Input{"module": "PLANNING", "switch": "ON"})
	invokeOption(ctx, t, registry, owner, settingservice.SetModuleName, usecase.Input{"module": "PLANNING", "switch": "ON", "hub_id": hub.String()})
	releases := func(value string) {
		invokeOption(ctx, t, registry, owner, settingservice.SetModuleOptionName, usecase.Input{
			"module": "PLANNING", "option": "releases", "value": value, "hub_id": hub.String(),
		})
	}
	releases("ON")
	made := invokeOption(ctx, t, registry, owner, planningservice.CreateReleaseName, usecase.Input{
		"hub_id": hub.String(), "name": "2.4", "release_on": "2026-12-01",
	})
	release, _ := made["id"].(string)
	listed := func(actor appshared.ActorContext) ([]usecase.Output, error) {
		out, err := registry.Invoke(ctx, planningservice.ListReleasesName, actor, usecase.Input{"hub_id": hub.String()})
		if err != nil {
			return nil, err
		}
		return out["data"].([]usecase.Output), nil
	}
	if rows, err := listed(owner); err != nil || len(rows) != 1 {
		t.Fatalf("the hub's releases with Releases in use: %v %v", rows, err)
	}

	releases("OFF")
	var refusal *shared.Error
	if _, err := listed(owner); !errors.As(err, &refusal) || refusal.DetailCode != module.OptionOffCode {
		t.Errorf("listing releases where Releases is left out: %v, want %s", err, module.OptionOffCode)
	}
	if _, err := registry.Invoke(ctx, planningservice.ReadReleaseName, owner, usecase.Input{"release_id": release}); !errors.As(err, &refusal) ||
		refusal.DetailCode != module.OptionOffCode {
		t.Errorf("reading a release where Releases is left out: %v, want %s", err, module.OptionOffCode)
	}
	var kept int
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT count(*) FROM release WHERE tenant_id = $1 AND hub_id = $2`,
		tenant.String(), hub.String()).Scan(&kept); err != nil {
		t.Fatal(err)
	}
	if kept != 1 {
		t.Errorf("leaving Releases out kept %d releases, want 1", kept)
	}

	releases("ON")
	rows, err := listed(owner)
	if err != nil || len(rows) != 1 || rows[0]["id"] != release || rows[0]["name"] != "2.4" {
		t.Errorf("the hub's releases with Releases in use again: %v %v", rows, err)
	}
	if read, err := registry.Invoke(ctx, planningservice.ReadReleaseName, owner, usecase.Input{"release_id": release}); err != nil ||
		read["name"] != "2.4" {
		t.Errorf("reading the release with Releases in use again: %v %v", read, err)
	}

	_, stranger, _, _ := levelsWorkspace(ctx, t)
	if rows, err := listed(stranger); err == nil {
		t.Errorf("another workspace listed the hub's releases: %v", rows)
	}
	if read, err := registry.Invoke(ctx, planningservice.ReadReleaseName, stranger, usecase.Input{"release_id": release}); err == nil {
		t.Errorf("another workspace read the hub's release: %v", read)
	}
}
