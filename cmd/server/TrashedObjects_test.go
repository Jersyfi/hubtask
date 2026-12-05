// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package main

import (
	"context"
	"errors"
	"testing"
	"time"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	goalservice "github.com/Jersyfi/hubtask/core/application/service/goal"
	planningservice "github.com/Jersyfi/hubtask/core/application/service/planning"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/secret"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/security"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

// permitAll grants every permission, so that only the module gate and the database decide.
type permitAll struct{}

func (permitAll) Authorize(context.Context, appshared.ActorContext, access.Request) error { return nil }
func (permitAll) Permits(context.Context, appshared.ActorContext, access.Request) (bool, error) {
	return true, nil
}
func (permitAll) Permitted(_ context.Context, _ appshared.ActorContext, _ access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i := range out {
		out[i] = true
	}
	return out, nil
}

// trashedFixture is one hub's goal, dashboard, sprint and release, each put in the trash.
type trashedFixture struct {
	goal, dashboard, sprint, release shared.ID
}

// The restores and a history reach the trash through the composition root's trashedObjects,
// against PostgreSQL: the gate judges each trashed object at its own hub or collection, so it comes
// back where its product and option are in use and is refused where its hub has them off, and a
// trashed sprint's history is not found rather than refused as a place nobody found (concept §7.3;
// UC-INS-21).
func TestTheGateFindsTheTrashedObjectsInTheDatabase(t *testing.T) {
	ctx := context.Background()
	admin, pool := dbtest.AdminPool(ctx, t), dbtest.AppPool(ctx, t)
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	tenant, person := ids.NewID(), ids.NewID()
	if _, err := admin.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, $2)`,
		tenant.String(), "own-"+tenant.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Own')`,
		person.String(), tenant.String()); err != nil {
		t.Fatal(err)
	}
	unitOfWork := postgres.NewUnitOfWork(pool)
	write := func(fn func(context.Context) error) {
		t.Helper()
		if err := unitOfWork.Within(ctx, persistence.Scope{TenantID: tenant}, fn); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	goals, plans, settings := postgres.NewGoalRepository(), postgres.NewPlanningRepository(), postgres.SettingRepository{}
	put := func(ctx context.Context, place settingrepo.Place, key domain.Key, value any) error {
		return settings.Put(ctx, ids.NewID(), place, key, domain.Entry{Value: value, Hold: domain.HoldSet}, now)
	}
	option := func(ref module.OptionRef) domain.Key {
		found, _ := module.LookupOption(ref)
		return found.SettingKey()
	}
	workspace := settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: tenant}
	write(func(ctx context.Context) error {
		for _, key := range []domain.Key{module.Planning.SettingKey(), module.Goals.SettingKey(), module.Insight.SettingKey()} {
			if err := put(ctx, workspace, key, true); err != nil {
				return err
			}
		}
		for _, key := range []domain.Key{option(module.Sprints), option(module.Releases)} {
			if err := put(ctx, workspace, key, module.ValueOn); err != nil {
				return err
			}
		}
		return nil
	})

	seed := func(off bool) trashedFixture {
		t.Helper()
		hub, collection := ids.NewID(), ids.NewID()
		if _, err := admin.Exec(ctx, `INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
			VALUES ($1, $2, 'HUB', $3, 'a0', $4)`, hub.String(), tenant.String(), "Hub "+hub.String(), person.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by)
			VALUES ($1, $2, 'COLLECTION', $3, $4, 'a0', $5)`,
			collection.String(), tenant.String(), hub.String(), "List "+collection.String(), person.String()); err != nil {
			t.Fatal(err)
		}
		period := goal.Period{ID: ids.NewID(), Name: "Q1", StartOn: 20454, EndOn: 20543}
		g := goal.Goal{ID: ids.NewID(), PeriodID: period.ID, HubID: hub, Title: "Ship", OwnerID: person, Status: goal.StatusNone}
		d := goal.Dashboard{ID: ids.NewID(), HubID: hub, OwnerID: person, Name: "Figures", Sharing: goal.SharingScope}
		start := planning.DayFrom(2026, time.December, 7)
		s, err := planning.NewSprint(planning.NewSprintInput{
			ID: ids.NewID(), TenantID: tenant, CollectionID: collection, Now: now,
			Fields: planning.SprintFields{Name: "Sprint", Goal: "Ship it", StartOn: start, EndOn: start + 13},
		})
		if err != nil {
			t.Fatal(err)
		}
		r, err := planning.NewRelease(planning.NewReleaseInput{
			ID: ids.NewID(), TenantID: tenant, HubID: hub, Now: now,
			Fields: planning.ReleaseFields{Name: "4.2", ReleaseOn: planning.DayFrom(2026, time.December, 21)},
		})
		if err != nil {
			t.Fatal(err)
		}
		write(func(ctx context.Context) error {
			if off {
				at := settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}
				for key, value := range map[domain.Key]any{
					module.Goals.SettingKey(): false, module.Insight.SettingKey(): false,
					option(module.Sprints): module.ValueOff, option(module.Releases): module.ValueOff,
				} {
					if err := put(ctx, at, key, value); err != nil {
						return err
					}
				}
			}
			if err := goals.InsertPeriod(ctx, period, person, now); err != nil {
				return err
			}
			if err := goals.InsertGoal(ctx, g, person, now); err != nil {
				return err
			}
			if err := goals.InsertDashboard(ctx, d, now); err != nil {
				return err
			}
			if err := plans.Sprints().Insert(ctx, s); err != nil {
				return err
			}
			if err := plans.Releases().Insert(ctx, r); err != nil {
				return err
			}
			if err := goals.TrashGoal(ctx, g, 1, "", "", now); err != nil {
				return err
			}
			if err := goals.TrashDashboard(ctx, d.ID, 1, "", "", now); err != nil {
				return err
			}
			if err := plans.Sprints().Trash(ctx, s.ID, "", "", now); err != nil {
				return err
			}
			return plans.Releases().Trash(ctx, r.ID, "", "", now)
		})
		return trashedFixture{goal: g.ID, dashboard: d.ID, sprint: s.ID, release: r.ID}
	}
	on, off := seed(false), seed(true)

	containers := postgres.NewContainerRepository(security.NewCursorCodec(secret.New("trashed objects test secret")))
	gate := settingservice.ModuleGate{
		Modules: settingservice.Modules{Settings: settings, Containers: containers, UnitOfWork: unitOfWork},
		Objects: moduleObjects(nil), Trashed: trashedObjects(),
	}
	sink, clock := postgres.NewAuditSink(ids), portclock.Fixed(now)
	steward := goalservice.Steward{
		Store: goals, Containers: containers, Authorizer: permitAll{}, Reader: permitAll{},
		Audit: sink, UnitOfWork: unitOfWork, Clock: clock, IDs: ids,
	}
	planner := planningservice.Planner{
		Sprints: plans.Sprints(), Releases: plans.Releases(), Containers: containers,
		Authorizer: permitAll{}, Reader: permitAll{}, Audit: sink, UnitOfWork: unitOfWork, Clock: clock,
	}
	registry, err := usecase.NewRegistry(gate.Wrap(nil),
		goalservice.RestoreGoal{Steward: steward}.Descriptor(),
		goalservice.RestoreDashboard{Steward: steward}.Descriptor(),
		planningservice.RestoreSprint{Planner: planner}.Descriptor(),
		planningservice.RestoreRelease{Planner: planner}.Descriptor(),
		planningservice.ListSprintHistory{Planner: planner, History: trail.ObjectHistory{}}.Descriptor(),
	)
	if err != nil {
		t.Fatal(err)
	}
	actor := appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: tenant, AccountID: person, AccountName: "Own",
		Scopes: []string{"items:read", "items:write", "containers:read", "containers:write"},
		Locale: "en", TimeZone: "UTC",
	}
	detail := func(err error) string {
		var refusal *shared.Error
		if errors.As(err, &refusal) {
			return refusal.DetailCode
		}
		if err != nil {
			return err.Error()
		}
		return ""
	}

	if _, err := registry.Invoke(ctx, planningservice.ListSprintHistoryName, actor,
		usecase.Input{"sprint_id": on.sprint.String()}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a trashed sprint's history answered %q, want not found", detail(err))
	}
	for _, tc := range []struct {
		name  string
		where trashedFixture
		want  map[string]string
	}{
		{"where everything is in use", on, map[string]string{
			goalservice.RestoreGoalName: "", goalservice.RestoreDashboardName: "",
			planningservice.RestoreSprintName: "", planningservice.RestoreReleaseName: "",
		}},
		{"where the hub has each off", off, map[string]string{
			goalservice.RestoreGoalName: module.OffCode, goalservice.RestoreDashboardName: module.OffCode,
			planningservice.RestoreSprintName: module.OptionOffCode, planningservice.RestoreReleaseName: module.OptionOffCode,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inputs := map[string]usecase.Input{
				goalservice.RestoreGoalName:        {"goal_id": tc.where.goal.String()},
				goalservice.RestoreDashboardName:   {"dashboard_id": tc.where.dashboard.String()},
				planningservice.RestoreSprintName:  {"sprint_id": tc.where.sprint.String()},
				planningservice.RestoreReleaseName: {"release_id": tc.where.release.String()},
			}
			for name, in := range inputs {
				_, err := registry.Invoke(ctx, name, actor, in)
				if got := detail(err); got != tc.want[name] {
					t.Errorf("%s answered %q, want %q", name, got, tc.want[name])
				}
			}
		})
	}
}
