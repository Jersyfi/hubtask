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
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// A trashed dashboard is gone from the list, the read, the sync's snapshot and the search, is in the
// one trash keyed on itself, and comes back by its restore (trash and restore of every object,
// concept §7.3).
func TestATrashedDashboardLeavesTheReadsAndARestoreBringsItBack(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	d := goal.Dashboard{ID: freshID(t), OwnerID: author, Name: "Quarterly figures", Sharing: goal.SharingScope}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertDashboard(ctx, d, now); err != nil {
			return err
		}
		if _, err := store.TrashedDashboard(ctx, d.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("a dashboard outside the trash read as trashed: %v", err)
		}
		return store.TrashDashboard(ctx, d.ID, 1, "", "", now)
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := store.Dashboard(ctx, d.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed dashboard is read: %v", err)
		}
		if listed, err := store.Dashboards(ctx, 50); err != nil || len(listed) != 0 {
			t.Errorf("dashboards = %+v %v, want none", listed, err)
		}
		if snap, err := postgres.NewSnapshotRepository().Dashboards(ctx, shared.ID(""), 50); err != nil || len(snap) != 0 {
			t.Errorf("snapshot = %+v %v, want none", snap, err)
		}
		if hits, err := postgres.NewSearchNamesRepository().Dashboards(ctx, searchrepo.Ask{Terms: []string{"quarterly"}, Batch: 10}); err != nil || len(hits) != 0 {
			t.Errorf("search = %+v %v, want none", hits, err)
		}
		found, err := store.TrashedDashboard(ctx, d.ID)
		if err != nil || found.Name != d.Name {
			t.Errorf("trashed dashboard = %+v %v", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var entry *work.TrashEntry
	for _, e := range listTrash(ctx, t, tenant, repository.Page{Size: 50}).Entries {
		if e.ID == d.ID {
			x := e
			entry = &x
		}
	}
	if entry == nil || entry.Kind != work.TrashDashboardKind || entry.Subtype != "DASHBOARD" || entry.BatchID != d.ID ||
		entry.Title != d.Name || !entry.HubID.IsZero() || entry.DeletedBy.IsKnown() || entry.Version != 2 {
		t.Errorf("trash entry = %+v", entry)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.RestoreDashboard(ctx, d.ID, now.Add(time.Minute))
	}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		back, err := store.Dashboard(ctx, d.ID)
		if err != nil || back.Version != 3 {
			t.Errorf("restored = %+v %v", back, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.RestoreDashboard(ctx, d.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("restoring a dashboard outside the trash: %v, want not found", err)
	}
}

// A trashed private dashboard is listed in the trash to its owner alone, as it is seen outside it.
func TestATrashedPrivateDashboardIsListedToItsOwnerAlone(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	d := goal.Dashboard{ID: freshID(t), OwnerID: author, Name: "Only mine", Sharing: goal.SharingPrivate}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertDashboard(ctx, d, now); err != nil {
			return err
		}
		return store.TrashDashboard(ctx, d.ID, 1, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	listed := func(reader shared.ID) bool {
		var page repository.TrashPage
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			page, err = trashRepo().List(ctx, repository.Page{Size: 50}, "", reader)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		for _, e := range page.Entries {
			if e.ID == d.ID {
				return true
			}
		}
		return false
	}
	if !listed(author) {
		t.Error("the owner does not find their trashed private dashboard")
	}
	if listed(freshID(t)) {
		t.Error("somebody else is listed the trashed private dashboard")
	}
}

// The trash, the read of a trashed dashboard and the restore reach no dashboard of another
// workspace (gate SG-3).
func TestTheDashboardTrashCannotReachAnotherTenant(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	d := goal.Dashboard{ID: freshID(t), OwnerID: author, Name: "Mine", Sharing: goal.SharingPrivate}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.InsertDashboard(ctx, d, now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		return store.TrashDashboard(ctx, d.ID, 1, "", "", now)
	}); err == nil {
		t.Error("another workspace trashes the dashboard")
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.TrashDashboard(ctx, d.ID, 1, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		if _, err := store.TrashedDashboard(ctx, d.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace reads the trashed dashboard: %v", err)
		}
		return store.RestoreDashboard(ctx, d.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("another workspace restores the dashboard: %v", err)
	}
	for _, e := range listTrash(ctx, t, other, repository.Page{Size: 200}).Entries {
		if e.ID == d.ID {
			t.Fatal("another workspace's trash lists the dashboard")
		}
	}
}

// The erasure of a person takes their private dashboard from the trash too: personal data stays no
// longer in the trash than outside it (data-protection.md §4).
func TestTheErasureTakesATrashedPrivateDashboard(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	store := postgres.NewGoalRepository()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	d := goal.Dashboard{ID: freshID(t), OwnerID: author, Name: "Private", Sharing: goal.SharingPrivate}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertDashboard(ctx, d, now); err != nil {
			return err
		}
		if err := store.TrashDashboard(ctx, d.ID, 1, "", "", now); err != nil {
			return err
		}
		_, err := privacyRepo().DiscardArrangements(ctx, author)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := store.TrashedDashboard(ctx, d.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the erased person's trashed private dashboard stays: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
