// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	lifecycle "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/timekeeping"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// The retention pass and the emptied trash reach a trashed goal, dashboard, sprint, release and
// time record past the cutoff, each with the place a hold names it by, and delete them for good;
// another workspace's pass reads and removes none of them, and one not yet due stays (TRASH,
// data-retention.md §3).
func TestTheOtherKindsAreDeletedForGoodAfterTheTrashPeriod(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	hub, collection, tasks := seedPlan(ctx, t, tenant)
	goals := postgres.NewGoalRepository()
	planningRepo := postgres.NewPlanningRepository()
	times := postgres.NewTimeRepository()
	trashedAt := time.Now().UTC().Add(-time.Hour)
	day, _ := timekeeping.ParseDay("2026-11-24")
	period := goal.Period{ID: freshID(t), Name: "Q1", StartOn: 20454, EndOn: 20543}
	g := goal.Goal{ID: freshID(t), PeriodID: period.ID, HubID: hub, Title: "Gone goal", OwnerID: author, Status: goal.StatusNone}
	d := goal.Dashboard{ID: freshID(t), OwnerID: author, Name: "Gone dashboard", Sharing: goal.SharingPrivate}
	s := plannedSprint(t, tenant, collection, "Gone sprint", trashedAt)
	r := plannedRelease(t, tenant, hub, "Gone release", trashedAt)
	record := seedTimeRecord(ctx, t, tenant, author, tasks[0], day, 30, "Gone")
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := goals.InsertPeriod(ctx, period, author, trashedAt); err != nil {
			return err
		}
		if err := goals.InsertGoal(ctx, g, author, trashedAt); err != nil {
			return err
		}
		if err := goals.TrashGoal(ctx, g, 1, "", "", trashedAt); err != nil {
			return err
		}
		if err := goals.InsertDashboard(ctx, d, trashedAt); err != nil {
			return err
		}
		if err := goals.TrashDashboard(ctx, d.ID, 1, "", "", trashedAt); err != nil {
			return err
		}
		if err := planningRepo.Sprints().Insert(ctx, s); err != nil {
			return err
		}
		if err := planningRepo.Sprints().Trash(ctx, s.ID, "", "", trashedAt); err != nil {
			return err
		}
		if err := planningRepo.Releases().Insert(ctx, r); err != nil {
			return err
		}
		if err := planningRepo.Releases().Trash(ctx, r.ID, "", "", trashedAt); err != nil {
			return err
		}
		return times.TrashRecord(ctx, record.ID, 1, "", "", trashedAt)
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}
	trash := postgres.DocumentTrash{}
	due := trashedAt.Add(time.Minute)
	if err := write(ctx, t, other, func(ctx context.Context) error {
		expired, err := trash.Expired(ctx, due, nil, 100)
		if err != nil || len(expired) != 0 {
			t.Errorf("another workspace read %d trashed rows (%v)", len(expired), err)
		}
		n, err := trash.Remove(ctx, []lifecycle.TrashedDocument{
			{Entity: "goal", ID: g.ID}, {Entity: "dashboard", ID: d.ID}, {Entity: "sprint", ID: s.ID},
			{Entity: "release", ID: r.ID}, {Entity: "time_record", ID: record.ID},
		}, due)
		if err != nil || n != 0 {
			t.Errorf("another workspace removed %d (%v)", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if early, err := trash.Expired(ctx, trashedAt.Add(-time.Minute), nil, 100); err != nil || len(early) != 0 {
			t.Errorf("rows not yet due were read: %+v %v", early, err)
		}
		expired, err := trash.Expired(ctx, due, nil, 100)
		if err != nil {
			return err
		}
		byID := map[shared.ID]lifecycle.TrashedDocument{}
		for _, e := range expired {
			byID[e.ID] = e
		}
		want := map[shared.ID]lifecycle.TrashedDocument{
			g.ID:      {Entity: "goal", ID: g.ID, HubID: hub, Told: true},
			d.ID:      {Entity: "dashboard", ID: d.ID, Told: true, PersonID: author},
			s.ID:      {Entity: "sprint", ID: s.ID, HubID: hub, CollectionID: collection, Told: true},
			r.ID:      {Entity: "release", ID: r.ID, HubID: hub, Told: true},
			record.ID: {Entity: "time_record", ID: record.ID, HubID: hub, CollectionID: collection, Contributors: []shared.ID{author}, Told: true, PersonID: author},
		}
		if len(expired) != len(want) {
			t.Errorf("expired = %+v, want the five", expired)
		}
		for id, w := range want {
			e := byID[id]
			if e.Entity != w.Entity || e.HubID != w.HubID || e.CollectionID != w.CollectionID || !e.Told || e.PersonID != w.PersonID ||
				len(e.Contributors) != len(w.Contributors) || (len(w.Contributors) == 1 && e.Contributors[0] != w.Contributors[0]) {
				t.Errorf("expired %s = %+v, want %+v", w.Entity, e, w)
			}
		}
		n, err := trash.Remove(ctx, expired, due)
		if err != nil || n != 5 {
			t.Errorf("removed %d (%v), want 5", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := goals.TrashedGoal(ctx, g.ID); err == nil {
			t.Error("the goal is still there")
		}
		if _, err := goals.TrashedDashboard(ctx, d.ID); err == nil {
			t.Error("the dashboard is still there")
		}
		if _, err := planningRepo.Sprints().Trashed(ctx, s.ID); err == nil {
			t.Error("the sprint is still there")
		}
		if _, err := planningRepo.Releases().Trashed(ctx, r.ID); err == nil {
			t.Error("the release is still there")
		}
		if _, err := times.TrashedRecord(ctx, record.ID); err == nil {
			t.Error("the time record is still there")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
