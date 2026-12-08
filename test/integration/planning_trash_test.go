// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	searchrepo "github.com/Jersyfi/hubtask/core/application/repository/search"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

func plannedSprint(t *testing.T, tenant, collection shared.ID, name string, now time.Time) planning.Sprint {
	t.Helper()
	start := planning.DayFrom(2026, time.December, 7)
	s, err := planning.NewSprint(planning.NewSprintInput{
		ID: freshID(t), TenantID: tenant, CollectionID: collection, Now: now,
		Fields: planning.SprintFields{Name: name, Goal: "Ship it", StartOn: start, EndOn: start + 13},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func plannedRelease(t *testing.T, tenant, hub shared.ID, name string, now time.Time) planning.Release {
	t.Helper()
	r, err := planning.NewRelease(planning.NewReleaseInput{
		ID: freshID(t), TenantID: tenant, HubID: hub, Now: now,
		Fields: planning.ReleaseFields{Name: name, ReleaseOn: planning.DayFrom(2026, time.December, 21)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func trashEntryOf(ctx context.Context, t *testing.T, tenant, id shared.ID) *work.TrashEntry {
	t.Helper()
	for _, e := range listTrash(ctx, t, tenant, repository.Page{Size: 200}).Entries {
		if e.ID == id {
			return &e
		}
	}
	return nil
}

// A trashed sprint ends its open memberships, is gone from the read, the lock, the list, the sync's
// snapshot and the search, is in the one trash under its collection, and comes back planned without
// entries; a running sprint is not trashed (trash and restore of every object, concept §7.3).
func TestATrashedSprintLeavesTheReadsAndComesBackWithoutEntries(t *testing.T) {
	ctx := context.Background()
	tenant, _ := seedOwnTenant(ctx, t)
	hub, collection, tasks := seedPlan(ctx, t, tenant)
	sprints := postgres.NewPlanningRepository().Sprints()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	s, running := plannedSprint(t, tenant, collection, "Trashed sprint", now), plannedSprint(t, tenant, collection, "Running", now)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for _, x := range []planning.Sprint{s, running} {
			if err := sprints.Insert(ctx, x); err != nil {
				return err
			}
		}
		if err := sprints.Add(ctx, s.ID, tasks[0], now, false); err != nil {
			return err
		}
		started := running
		started.State, started.StartedAt = planning.SprintActive, &now
		if err := sprints.Update(ctx, started, running.Version); err != nil {
			return err
		}
		if _, err := sprints.Trashed(ctx, s.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("a sprint outside the trash read as trashed: %v", err)
		}
		return sprints.Trash(ctx, s.ID, "", "", now)
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return sprints.Trash(ctx, running.ID, "", "", now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a running sprint was trashed: %v", err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := sprints.Find(ctx, s.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed sprint is read: %v", err)
		}
		if _, err := sprints.Lock(ctx, s.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed sprint is locked: %v", err)
		}
		if listed, err := sprints.List(ctx, collection, "", 50); err != nil || len(listed) != 1 || listed[0].ID != running.ID {
			t.Errorf("sprints = %+v %v, want the running one alone", listed, err)
		}
		if open, err := sprints.OpenMemberships(ctx, tasks[:1]); err != nil || len(open) != 0 {
			t.Errorf("open memberships = %+v %v, want none", open, err)
		}
		snap, err := postgres.NewSnapshotRepository().Sprints(ctx, shared.ID(""), 50)
		if err != nil || len(snap) != 1 || snap[0].ID != running.ID {
			t.Errorf("snapshot = %+v %v, want the running one alone", snap, err)
		}
		if hits, err := postgres.NewSearchNamesRepository().Sprints(ctx, searchrepo.Ask{Terms: []string{"trashed"}, Batch: 10}); err != nil || len(hits) != 0 {
			t.Errorf("search = %+v %v, want none", hits, err)
		}
		found, err := sprints.Trashed(ctx, s.ID)
		if err != nil || found.Name != s.Name || found.State != planning.SprintPlanned {
			t.Errorf("trashed sprint = %+v %v", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	entry := trashEntryOf(ctx, t, tenant, s.ID)
	if entry == nil || entry.Kind != work.TrashSprintKind || entry.Subtype != "SPRINT" || entry.BatchID != s.ID ||
		entry.Title != s.Name || entry.HubID != hub || entry.CollectionID != collection || !entry.ParentID.IsZero() ||
		entry.DeletedBy.IsKnown() || entry.Version != 2 {
		t.Errorf("trash entry = %+v", entry)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return sprints.Restore(ctx, s.ID, now.Add(time.Minute))
	}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		back, err := sprints.Find(ctx, s.ID)
		if err != nil || back.Version != 3 || back.State != planning.SprintPlanned {
			t.Errorf("restored = %+v %v", back, err)
		}
		if open, err := sprints.OpenMemberships(ctx, tasks[:1]); err != nil || len(open) != 0 {
			t.Errorf("the restored sprint holds = %+v %v, want none", open, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return sprints.Restore(ctx, s.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("restoring a sprint outside the trash: %v, want not found", err)
	}
}

// A trashed release frees its entries, is gone from the read, the lock, the list, the sync's
// snapshot and the search, is in the one trash under its hub, and comes back planned without
// entries; a released one is not trashed.
func TestATrashedReleaseLeavesTheReadsAndComesBackWithoutEntries(t *testing.T) {
	ctx := context.Background()
	tenant, _ := seedOwnTenant(ctx, t)
	hub, _, tasks := seedPlan(ctx, t, tenant)
	releases := postgres.NewPlanningRepository().Releases()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	r, shipped := plannedRelease(t, tenant, hub, "Trashed release", now), plannedRelease(t, tenant, hub, "Shipped", now)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for _, x := range []planning.Release{r, shipped} {
			if err := releases.Insert(ctx, x); err != nil {
				return err
			}
		}
		if err := releases.Add(ctx, r.ID, tasks[0], now); err != nil {
			return err
		}
		out := shipped
		_ = out.Release(shared.ID(""), now)
		if err := releases.Update(ctx, out, shipped.Version); err != nil {
			return err
		}
		if _, err := releases.Trashed(ctx, r.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("a release outside the trash read as trashed: %v", err)
		}
		return releases.Trash(ctx, r.ID, "", "", now)
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return releases.Trash(ctx, shipped.ID, "", "", now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a released release was trashed: %v", err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := releases.Find(ctx, r.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed release is read: %v", err)
		}
		if _, err := releases.Lock(ctx, r.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed release is locked: %v", err)
		}
		if listed, err := releases.List(ctx, hub, "", 50); err != nil || len(listed) != 1 || listed[0].ID != shipped.ID {
			t.Errorf("releases = %+v %v, want the shipped one alone", listed, err)
		}
		if of, err := releases.Of(ctx, tasks[:1]); err != nil || len(of) != 0 {
			t.Errorf("the entry's release = %+v %v, want none", of, err)
		}
		snap, err := postgres.NewSnapshotRepository().Releases(ctx, shared.ID(""), 50)
		if err != nil || len(snap) != 1 || snap[0].ID != shipped.ID {
			t.Errorf("snapshot = %+v %v, want the shipped one alone", snap, err)
		}
		if hits, err := postgres.NewSearchNamesRepository().Releases(ctx, searchrepo.Ask{Terms: []string{"trashed"}, Batch: 10}); err != nil || len(hits) != 0 {
			t.Errorf("search = %+v %v, want none", hits, err)
		}
		found, err := releases.Trashed(ctx, r.ID)
		if err != nil || found.Name != r.Name || found.State != planning.ReleasePlanned {
			t.Errorf("trashed release = %+v %v", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	entry := trashEntryOf(ctx, t, tenant, r.ID)
	if entry == nil || entry.Kind != work.TrashReleaseKind || entry.Subtype != "RELEASE" || entry.BatchID != r.ID ||
		entry.Title != r.Name || entry.HubID != hub || !entry.CollectionID.IsZero() || !entry.ParentID.IsZero() ||
		entry.DeletedBy.IsKnown() || entry.Version != 2 {
		t.Errorf("trash entry = %+v", entry)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return releases.Restore(ctx, r.ID, now.Add(time.Minute))
	}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		back, err := releases.Find(ctx, r.ID)
		if err != nil || back.Version != 3 || back.State != planning.ReleasePlanned {
			t.Errorf("restored = %+v %v", back, err)
		}
		if n, err := releases.Count(ctx, r.ID); err != nil || n != 0 {
			t.Errorf("the restored release holds %d %v, want none", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return releases.Restore(ctx, r.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("restoring a release outside the trash: %v, want not found", err)
	}
}

// The trash, the read of a trashed sprint or release and the restore reach none of another
// workspace (gate SG-3).
func TestThePlanningTrashCannotReachAnotherTenant(t *testing.T) {
	ctx := context.Background()
	tenant, _ := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	hub, collection, _ := seedPlan(ctx, t, tenant)
	repo := postgres.NewPlanningRepository()
	sprints, releases := repo.Sprints(), repo.Releases()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	s, r := plannedSprint(t, tenant, collection, "Mine", now), plannedRelease(t, tenant, hub, "Mine", now)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := sprints.Insert(ctx, s); err != nil {
			return err
		}
		return releases.Insert(ctx, r)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		return sprints.Trash(ctx, s.ID, "", "", now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("another workspace trashes the sprint: %v", err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		return releases.Trash(ctx, r.ID, "", "", now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("another workspace trashes the release: %v", err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := sprints.Trash(ctx, s.ID, "", "", now); err != nil {
			return err
		}
		return releases.Trash(ctx, r.ID, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		if _, err := sprints.Trashed(ctx, s.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace reads the trashed sprint: %v", err)
		}
		if _, err := releases.Trashed(ctx, r.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace reads the trashed release: %v", err)
		}
		if err := sprints.Restore(ctx, s.ID, now); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace restores the sprint: %v", err)
		}
		if err := releases.Restore(ctx, r.ID, now); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace restores the release: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if trashEntryOf(ctx, t, other, s.ID) != nil || trashEntryOf(ctx, t, other, r.ID) != nil {
		t.Error("another workspace's trash lists the sprint or the release")
	}
}
