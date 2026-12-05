// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	auditrepo "github.com/Jersyfi/hubtask/core/application/repository/audit"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	goalservice "github.com/Jersyfi/hubtask/core/application/service/goal"
	knowledgeservice "github.com/Jersyfi/hubtask/core/application/service/knowledge"
	planningservice "github.com/Jersyfi/hubtask/core/application/service/planning"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// openGate permits everything, so only the database can refuse.
type openGate struct{}

func (openGate) Authorize(context.Context, appshared.ActorContext, access.Request) error { return nil }
func (openGate) Permits(context.Context, appshared.ActorContext, access.Request) (bool, error) {
	return true, nil
}
func (openGate) Permitted(_ context.Context, _ appshared.ActorContext, _ access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i := range out {
		out[i] = true
	}
	return out, nil
}

// historyTrail records what a history asked of the trail.
type historyTrail struct {
	auditrepo.Trail
	asked int
}

func (h *historyTrail) Query(context.Context, auditrepo.Filter) (auditrepo.RecordPage, error) {
	h.asked++
	return auditrepo.RecordPage{}, nil
}

// The five histories are refused where their object's read is, by the database alone: with every
// permission granted, another workspace and the trash still answer not found, and the trail is
// not asked (gate SG-3; trash and restore of every object, concept §7.3).
func TestTheHistoriesCannotReachAnotherTenantOrTheTrash(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, stranger := seedOwnTenant(ctx, t)
	hub, collection, _ := seedPlan(ctx, t, tenant)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	goals, plans, pages := postgres.NewGoalRepository(), postgres.NewPlanningRepository(), postgres.NewPageRepository()
	period := goal.Period{ID: freshID(t), Name: "Q1", StartOn: 20454, EndOn: 20543}
	g := goal.Goal{ID: freshID(t), PeriodID: period.ID, HubID: hub, Title: "Ship", OwnerID: author, Status: goal.StatusNone}
	d := goal.Dashboard{ID: freshID(t), HubID: hub, OwnerID: author, Name: "Figures", Sharing: goal.SharingScope}
	s, r := plannedSprint(t, tenant, collection, "Sprint", now), plannedRelease(t, tenant, hub, "4.2", now)
	post, published := freshID(t), now.Add(-time.Hour)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := goals.InsertPeriod(ctx, period, author, now); err != nil {
			return err
		}
		if err := goals.InsertGoal(ctx, g, author, now); err != nil {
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
		if err := pages.Insert(ctx, knowledge.Page{
			ID: post, HubID: hub, Title: "News", Body: "What changed", OrderKey: "z0",
			CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
		}); err != nil {
			return err
		}
		return postgres.NewPostRepository().Insert(ctx, knowledge.Post{
			PageID: post, HubID: hub, Template: knowledge.PostReleaseNote, PublishAt: &published,
			PublishedAt: &published, Audience: knowledge.AudienceHub,
		})
	}); err != nil {
		t.Fatal(err)
	}

	unitOfWork, gate, asked := postgres.NewUnitOfWork(appPool(ctx, t)), openGate{}, &historyTrail{}
	objects := trail.ObjectHistory{Trail: asked}
	steward := goalservice.Steward{
		Store: goals, Containers: containerRepo(), Authorizer: gate, Reader: gate, UnitOfWork: unitOfWork,
		Clock: portclock.Fixed(now),
	}
	planner := planningservice.Planner{
		Sprints: plans.Sprints(), Releases: plans.Releases(), Containers: containerRepo(),
		Authorizer: gate, Reader: gate, UnitOfWork: unitOfWork, Clock: portclock.Fixed(now),
	}
	space := knowledgeservice.Space{
		Pages: pages, Containers: containerRepo(), Authorizer: gate, Reader: gate, UnitOfWork: unitOfWork,
		Clock: portclock.Fixed(now), Posting: knowledgeservice.Posting{Posts: postgres.NewPostRepository()},
	}
	histories := map[string]func(appshared.ActorContext) error{
		"goal": func(a appshared.ActorContext) error {
			_, err := goalservice.ListGoalHistory{Steward: steward, History: objects}.Execute(ctx, a, g.ID, "", 0)
			return err
		},
		"dashboard": func(a appshared.ActorContext) error {
			_, err := goalservice.ListDashboardHistory{Steward: steward, History: objects}.Execute(ctx, a, d.ID, "", 0)
			return err
		},
		"sprint": func(a appshared.ActorContext) error {
			_, err := planningservice.ListSprintHistory{Planner: planner, History: objects}.Execute(ctx, a, s.ID, "", 0)
			return err
		},
		"release": func(a appshared.ActorContext) error {
			_, err := planningservice.ListReleaseHistory{Planner: planner, History: objects}.Execute(ctx, a, r.ID, "", 0)
			return err
		},
		"post": func(a appshared.ActorContext) error {
			_, err := knowledgeservice.ListPostHistory{Space: space, History: objects}.Execute(ctx, a, post, "", 0)
			return err
		},
	}
	own := actorIn(tenant, author, "items:read", "containers:read")
	for kind, history := range histories {
		if err := history(own); err != nil {
			t.Errorf("the %s's own workspace did not read its history: %v", kind, err)
		}
	}
	if asked.asked != len(histories) {
		t.Fatalf("the trail was asked %d times, want once per kind", asked.asked)
	}

	foreign := actorIn(other, stranger, "items:read", "containers:read")
	for kind, history := range histories {
		if err := history(foreign); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace read the %s's history: %v", kind, err)
		}
	}

	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := goals.TrashGoal(ctx, g, 1, "", "", now); err != nil {
			return err
		}
		if err := goals.TrashDashboard(ctx, d.ID, 1, "", "", now); err != nil {
			return err
		}
		if err := plans.Sprints().Trash(ctx, s.ID, "", "", now); err != nil {
			return err
		}
		if err := plans.Releases().Trash(ctx, r.ID, "", "", now); err != nil {
			return err
		}
		_, err := pages.Trash(ctx, post, author, shared.ActorUser, now)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for kind, history := range histories {
		if err := history(own); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed %s's history was read: %v", kind, err)
		}
	}
	if asked.asked != len(histories) {
		t.Errorf("the trail was asked %d times, want only for the reads before", asked.asked)
	}
}
