// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/timekeeping"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// A goal, a dashboard, a sprint, a release and a time record name who trashed them, as a page does:
// the one trash answers the person, a restore from an archive keeps the pair, a restore from the
// trash clears it, and another workspace lists none of them (gate SG-3).
func TestTheOtherKindsNameWhoTrashedThem(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, stranger := seedOwnTenant(ctx, t)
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
		if err := goals.TrashGoal(ctx, g, 1, author, shared.ActorUser, trashedAt); err != nil {
			return err
		}
		if err := goals.InsertDashboard(ctx, d, trashedAt); err != nil {
			return err
		}
		if err := goals.TrashDashboard(ctx, d.ID, 1, author, shared.ActorUser, trashedAt); err != nil {
			return err
		}
		if err := planningRepo.Sprints().Insert(ctx, s); err != nil {
			return err
		}
		if err := planningRepo.Sprints().Trash(ctx, s.ID, author, shared.ActorUser, trashedAt); err != nil {
			return err
		}
		if err := planningRepo.Releases().Insert(ctx, r); err != nil {
			return err
		}
		if err := planningRepo.Releases().Trash(ctx, r.ID, author, shared.ActorUser, trashedAt); err != nil {
			return err
		}
		return times.TrashRecord(ctx, record.ID, 1, author, shared.ActorUser, trashedAt)
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}

	objects := map[shared.ID]string{g.ID: "goal", d.ID: "dashboard", s.ID: "sprint", r.ID: "release", record.ID: "time_record"}
	listed := func(of, reader shared.ID) map[shared.ID]work.TrashEntry {
		var page repository.TrashPage
		if err := read(ctx, t, of, func(ctx context.Context) error {
			var err error
			page, err = trashRepo().List(ctx, repository.Page{Size: 200}, "", reader)
			return err
		}); err != nil {
			t.Fatalf("reading the trash: %v", err)
		}
		out := map[shared.ID]work.TrashEntry{}
		for _, entry := range page.Entries {
			if _, ours := objects[entry.ID]; ours {
				out[entry.ID] = entry
			}
		}
		return out
	}
	mine := listed(tenant, author)
	for id, table := range objects {
		if by := mine[id].DeletedBy; by.Kind != shared.ActorUser || by.ID != author {
			t.Errorf("the %s is listed as trashed by %+v, want its author", table, by)
		}
	}
	if theirs := listed(other, stranger); len(theirs) != 0 {
		t.Errorf("another workspace lists %d of them", len(theirs))
	}

	for id, table := range objects {
		row := exportedRowOf(ctx, t, tenant, table, id)
		if row["deleted_by_type"] != string(shared.ActorUser) || row["deleted_by_id"] != author.String() {
			t.Errorf("the %s is exported trashed by %v %v", table, row["deleted_by_type"], row["deleted_by_id"])
		}
		row["deleted_by_id"] = freshID(t).String()
		if err := write(ctx, t, tenant, func(ctx context.Context) error {
			_, err := importRepo().Write(ctx, table, row, true)
			return err
		}); err != nil {
			t.Fatalf("restoring the %s from the archive: %v", table, err)
		}
		if back := exportedRowOf(ctx, t, tenant, table, id); back["deleted_by_id"] != row["deleted_by_id"] {
			t.Errorf("the %s came back from the archive trashed by %v, want %v", table, back["deleted_by_id"], row["deleted_by_id"])
		}
	}

	restoredAt := trashedAt.Add(time.Minute)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := goals.RestoreGoal(ctx, g.ID, restoredAt); err != nil {
			return err
		}
		if err := goals.RestoreDashboard(ctx, d.ID, restoredAt); err != nil {
			return err
		}
		if err := planningRepo.Sprints().Restore(ctx, s.ID, restoredAt); err != nil {
			return err
		}
		if err := planningRepo.Releases().Restore(ctx, r.ID, restoredAt); err != nil {
			return err
		}
		return times.RestoreRecord(ctx, record.ID, restoredAt)
	}); err != nil {
		t.Fatalf("restoring: %v", err)
	}
	for id, table := range objects {
		row := exportedRowOf(ctx, t, tenant, table, id)
		if row["deleted_by_type"] != nil || row["deleted_by_id"] != nil {
			t.Errorf("a restored %s still names who trashed it: %v %v", table, row["deleted_by_type"], row["deleted_by_id"])
		}
	}
}
