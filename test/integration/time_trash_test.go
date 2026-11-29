// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/timekeeping"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/timekeeping"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// seedTimeRecord writes one record of a person's on an entry, with the kind of work it names.
func seedTimeRecord(ctx context.Context, t *testing.T, tenant, account, entry shared.ID, day timekeeping.Day, minutes int, note string) timekeeping.Record {
	t.Helper()
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	r := timekeeping.Record{
		ID: freshID(t), AccountID: account, EntryID: entry, WorkType: "development", Day: day,
		Minutes: minutes, Note: note, Billable: true, Source: timekeeping.SourceManual,
		CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	store := postgres.NewTimeRepository()
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.PutWorkType(ctx, freshID(t), timekeeping.WorkType{Key: "development", Name: "Development", Billable: true}, now); err != nil {
			return err
		}
		return store.InsertRecord(ctx, r)
	}); err != nil {
		t.Fatalf("seeding a time record: %v", err)
	}
	return r
}

// A trashed record leaves the read, the listing (which the export reads), the sums, the week, the
// corrections and the person's walk; it is listed in the one trash to its person alone and comes
// back by its restore.
func TestATrashedTimeRecordLeavesEverySumAndComesBack(t *testing.T) {
	ctx := context.Background()
	tenant, person := seedOwnTenant(ctx, t)
	_, collection, tasks := seedPlan(ctx, t, tenant)
	store := postgres.NewTimeRepository()
	day, _ := timekeeping.ParseDay("2026-11-24")
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	kept := seedTimeRecord(ctx, t, tenant, person, tasks[0], day, 30, "Kept")
	gone := seedTimeRecord(ctx, t, tenant, person, tasks[0], day, 90, "Trashed work")
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := store.TrashedRecord(ctx, gone.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("a record outside the trash read as trashed: %v", err)
		}
		return store.TrashRecord(ctx, gone.ID, 1, "", "", now)
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}
	week := repository.Filter{From: day - 1, To: day + 5, CollectionID: collection}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if _, err := store.FindRecord(ctx, gone.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the trashed record is read: %v", err)
		}
		if err := store.UpdateRecord(ctx, gone, 2); !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("the trashed record is changed: %v", err)
		}
		if placed, err := store.Records(ctx, week, 10); err != nil || len(placed) != 1 || placed[0].ID != kept.ID {
			t.Errorf("records = %+v %v, want the kept one alone", placed, err)
		}
		if lines, err := store.Lines(ctx, week, 10); err != nil || len(lines) != 1 || lines[0].Minutes != 30 {
			t.Errorf("lines = %+v %v, want 30 minutes", lines, err)
		}
		if on, err := store.MinutesOn(ctx, tasks[:1]); err != nil || on[tasks[0]] != 30 {
			t.Errorf("minutes on = %+v %v, want 30", on, err)
		}
		if minutes, err := store.WeekMinutes(ctx, person, day-1, day+5); err != nil || minutes != 30 {
			t.Errorf("week minutes = %d %v, want 30", minutes, err)
		}
		walked, err := postgres.NewSnapshotRepository().OwnTimeRecords(ctx, person, shared.ID(""), 50)
		if err != nil || len(walked) != 1 || walked[0].ID != kept.ID {
			t.Errorf("walk = %+v %v, want the kept one alone", walked, err)
		}
		found, err := store.TrashedRecord(ctx, gone.ID)
		if err != nil || found.Minutes != 90 || found.Version != 2 {
			t.Errorf("trashed record = %+v %v", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	listedTo := func(reader shared.ID) *work.TrashEntry {
		var page workrepo.TrashPage
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			page, err = trashRepo().List(ctx, workrepo.Page{Size: 50}, "", reader)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		for _, e := range page.Entries {
			if e.ID == gone.ID {
				return &e
			}
		}
		return nil
	}
	entry := listedTo(person)
	if entry == nil || entry.Kind != work.TrashTimeRecordKind || entry.Subtype != "TIME_RECORD" || entry.BatchID != gone.ID ||
		entry.Title != "Trashed work" || !entry.HubID.IsZero() || !entry.CollectionID.IsZero() || !entry.ParentID.IsZero() ||
		entry.DeletedBy.IsKnown() || entry.Version != 2 {
		t.Errorf("trash entry = %+v", entry)
	}
	if listedTo(freshID(t)) != nil {
		t.Error("somebody else is listed the person's trashed record")
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.RestoreRecord(ctx, gone.ID, now.Add(time.Minute))
	}); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		back, err := store.FindRecord(ctx, gone.ID)
		if err != nil || back.Version != 3 || back.Minutes != 90 {
			t.Errorf("restored = %+v %v", back, err)
		}
		if minutes, err := store.WeekMinutes(ctx, person, day-1, day+5); err != nil || minutes != 120 {
			t.Errorf("week minutes = %d %v, want 120", minutes, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.RestoreRecord(ctx, gone.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("restoring a record outside the trash: %v, want not found", err)
	}
}

// A trashed correction no longer adds to what the corrections of a record come to.
func TestATrashedCorrectionCountsNoMore(t *testing.T) {
	ctx := context.Background()
	tenant, person := seedOwnTenant(ctx, t)
	_, _, tasks := seedPlan(ctx, t, tenant)
	store := postgres.NewTimeRepository()
	day, _ := timekeeping.ParseDay("2026-11-24")
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	approved := seedTimeRecord(ctx, t, tenant, person, tasks[0], day-7, 60, "")
	correction := timekeeping.Record{
		ID: freshID(t), AccountID: person, EntryID: tasks[0], WorkType: "development", Day: day,
		Minutes: -30, Source: timekeeping.SourceCorrection, Corrects: approved.ID, CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := store.InsertRecord(ctx, correction); err != nil {
			return err
		}
		return store.TrashRecord(ctx, correction.ID, 1, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		corrected, err := store.CorrectedMinutes(ctx, person, approved.ID)
		if err == nil && corrected != 0 {
			t.Errorf("corrected = %d, want nothing of the trashed correction", corrected)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// The trash of a record, its read and its restore reach no record of another workspace (gate SG-3).
func TestTheTimeTrashCannotReachAnotherTenant(t *testing.T) {
	ctx := context.Background()
	tenant, person := seedOwnTenant(ctx, t)
	other, stranger := seedOwnTenant(ctx, t)
	_, _, tasks := seedPlan(ctx, t, tenant)
	store := postgres.NewTimeRepository()
	day, _ := timekeeping.ParseDay("2026-11-24")
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	r := seedTimeRecord(ctx, t, tenant, person, tasks[0], day, 45, "Mine")
	if err := write(ctx, t, other, func(ctx context.Context) error {
		return store.TrashRecord(ctx, r.ID, 1, "", "", now)
	}); !errors.Is(err, shared.ErrVersionConflict) {
		t.Errorf("another workspace trashes the record: %v", err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return store.TrashRecord(ctx, r.ID, 1, "", "", now)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		if _, err := store.TrashedRecord(ctx, r.ID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another workspace reads the trashed record: %v", err)
		}
		return store.RestoreRecord(ctx, r.ID, now)
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("another workspace restores the record: %v", err)
	}
	for _, reader := range []shared.ID{person, stranger} {
		var page workrepo.TrashPage
		if err := read(ctx, t, other, func(ctx context.Context) error {
			var err error
			page, err = trashRepo().List(ctx, workrepo.Page{Size: 200}, "", reader)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		for _, e := range page.Entries {
			if e.ID == r.ID {
				t.Fatal("another workspace's trash lists the record")
			}
		}
	}
}
