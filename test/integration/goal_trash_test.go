// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	goalrepo "github.com/Jersyfi/hubtask/core/application/repository/goal"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// A trashed goal is gone from every read of its workspace and the goals under it stand under its
// parent; restored, it stands where it stood, at the top when its parent went meanwhile
// (specification "levels", application §4: trash and restore of every object).
func TestATrashedGoalLeavesTheReadsAndARestoreBringsItBack(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	period := goal.Period{ID: freshID(t), Name: "Q1", StartOn: 20454, EndOn: 20543}
	top := goal.Goal{ID: freshID(t), PeriodID: period.ID, Title: "Top", OwnerID: author, Status: goal.StatusNone}
	middle := goal.Goal{ID: freshID(t), PeriodID: period.ID, ParentID: top.ID, Title: "Middle", Status: goal.StatusNone}
	below := goal.Goal{ID: freshID(t), PeriodID: period.ID, ParentID: middle.ID, Title: "Below", Status: goal.StatusNone}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertPeriod(ctx, period, author, now); err != nil {
			return err
		}
		for _, g := range []goal.Goal{top, middle, below} {
			if err := store.InsertGoal(ctx, g, author, now); err != nil {
				return err
			}
		}
		return store.TrashGoal(ctx, middle, 1, "", "", now)
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := store.Goal(ctx, middle.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed goal is read: %v", err)
		}
		listed, err := store.Goals(ctx, goalrepo.GoalFilter{Max: 10})
		if err != nil || len(listed) != 2 {
			t.Errorf("goals = %+v %v, want the two outside the trash", listed, err)
		}
		if moved, err := store.Goal(ctx, below.ID); err != nil || moved.ParentID != top.ID {
			t.Errorf("the goal under it = %+v %v, want it under the trashed goal's parent", moved, err)
		}
		if count, err := store.CountGoals(ctx); err != nil || count != 2 {
			t.Errorf("count = %d %v, want 2", count, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.TrashGoal(ctx, top, 1, "", "", now); err != nil {
			return err
		}
		return store.RestoreGoal(ctx, middle.ID, now.Add(time.Minute))
	}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		back, err := store.Goal(ctx, middle.ID)
		if err != nil || !back.ParentID.IsZero() {
			t.Errorf("restored = %+v %v, want it at the top: its parent is in the trash", back, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.RestoreGoal(ctx, middle.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("restoring a goal outside the trash: %v, want not found", err)
	}
}

// The trash and the restore reach no goal of another workspace (gate SG-3).
func TestTheGoalTrashCannotReachAnotherTenant(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	period := goal.Period{ID: freshID(t), Name: "Q1", StartOn: 20454, EndOn: 20543}
	g := goal.Goal{ID: freshID(t), PeriodID: period.ID, Title: "Mine", OwnerID: author, Status: goal.StatusNone}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertPeriod(ctx, period, author, now); err != nil {
			return err
		}
		return store.InsertGoal(ctx, g, author, now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		return store.TrashGoal(ctx, g, 1, "", "", now)
	}); err == nil {
		t.Error("another workspace trashes the goal")
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := store.Goal(ctx, g.ID); err != nil {
			return err
		}
		return store.TrashGoal(ctx, g, 1, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		return store.RestoreGoal(ctx, g.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("another workspace restores the goal: %v", err)
	}
}

// A trashed goal is read as such for its restore, and a goal outside the trash is not found there.
func TestATrashedGoalIsFoundForItsRestore(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	period := goal.Period{ID: freshID(t), Name: "Q1", StartOn: 20454, EndOn: 20543}
	g := goal.Goal{ID: freshID(t), PeriodID: period.ID, Title: "Trashed", OwnerID: author, Status: goal.StatusNone}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertPeriod(ctx, period, author, now); err != nil {
			return err
		}
		if err := store.InsertGoal(ctx, g, author, now); err != nil {
			return err
		}
		if _, err := store.TrashedGoal(ctx, g.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("a goal outside the trash read as trashed: %v", err)
		}
		return store.TrashGoal(ctx, g, 1, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		found, err := store.TrashedGoal(ctx, g.ID)
		if err != nil || found.Title != "Trashed" || found.PeriodID != period.ID {
			t.Errorf("trashed goal = %+v %v", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, other, func(ctx context.Context) error {
		if _, err := store.TrashedGoal(ctx, g.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace reads the trashed goal: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A trashed goal is a deletion of its own in the one trash, keyed on itself, at its hub and under
// its parent, with nobody named as who trashed it; another workspace's trash does not list it.
func TestATrashedGoalIsInTheOneTrash(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	period := goal.Period{ID: freshID(t), Name: "Q1", StartOn: 20454, EndOn: 20543}
	top := goal.Goal{ID: freshID(t), PeriodID: period.ID, Title: "Top", OwnerID: author, Status: goal.StatusNone}
	g := goal.Goal{ID: freshID(t), PeriodID: period.ID, ParentID: top.ID, Title: "Listed", OwnerID: author, Status: goal.StatusNone}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertPeriod(ctx, period, author, now); err != nil {
			return err
		}
		for _, x := range []goal.Goal{top, g} {
			if err := store.InsertGoal(ctx, x, author, now); err != nil {
				return err
			}
		}
		return store.TrashGoal(ctx, g, 1, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	var found *work.TrashEntry
	for _, entry := range listTrash(ctx, t, tenant, repository.Page{Size: 50}).Entries {
		if entry.ID == g.ID {
			e := entry
			found = &e
		}
	}
	if found == nil {
		t.Fatal("the trashed goal is not in the trash")
	}
	if found.Kind != work.TrashGoalKind || found.Subtype != "GOAL" || found.BatchID != g.ID ||
		found.Title != "Listed" || found.ParentID != top.ID || !found.HubID.IsZero() || found.DeletedBy.IsKnown() ||
		!found.DeletedAt.Equal(now) || found.Version != 2 {
		t.Errorf("entry = %+v", *found)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		members, err := trashRepo().BatchMembers(ctx, []shared.ID{g.ID})
		if err != nil || len(members) != 1 || members[0].Kind != work.TrashGoalKind || members[0].ID != g.ID {
			t.Errorf("members = %+v %v", members, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, entry := range listTrash(ctx, t, other, repository.Page{Size: 200}).Entries {
		if entry.ID == g.ID {
			t.Fatal("another workspace's trash lists the goal")
		}
	}
}
