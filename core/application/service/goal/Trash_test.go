// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

import (
	"errors"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// trashed creates a goal in the hub and puts it in the trash.
func trashed(t *testing.T, s Steward, hub shared.ID) string {
	t.Helper()
	g := ok(t, CreateGoal{s}.Descriptor(), ana, usecase.Input{"period_id": period(t, s), "hub_id": hub.String(), "title": "Ship"})
	ok(t, DeleteGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": g.String("id"), "expected_version": 1})
	return g.String("id")
}

// A trashed goal comes back as a goal, is read again, tells the devices by an upsert and leaves an
// audit entry (trash and restore of every object, concept §7.3).
func TestARestoredGoalComesBackAndTellsTheDevices(t *testing.T) {
	s, store, _, _ := newSteward(t)
	log := &changes{}
	s.Changes, s.HLC = log, stamps{}
	id := trashed(t, s, hubA)
	if store.trashedBy != ana {
		t.Errorf("the goal is trashed by %s, want the caller", store.trashedBy)
	}
	if _, err := call(t, ReadGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": id}); code(err) != "goals.not_found" {
		t.Fatalf("a trashed goal is read: %v", err)
	}
	back := ok(t, RestoreGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": id})
	if back.String("id") != id || back.String("title") != "Ship" {
		t.Fatalf("restored = %v", back)
	}
	ok(t, ReadGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": id})
	last := log.recorded[len(log.recorded)-1]
	if last.Entity != GoalEntity || last.Op != "UPSERT" || last.EntityID.String() != id || last.ContainerID != hubA {
		t.Errorf("the last change = %+v, want the goal's upsert under its hub", last)
	}
	entries := s.Audit.(*sink).entries
	if a := entries[len(entries)-1]; a.Action != GoalRestoredAction || a.TargetID.String() != id {
		t.Errorf("the audit entry = %+v", a)
	}
	if _, err := call(t, RestoreGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": id}); code(err) != "goals.not_found" {
		t.Errorf("restoring a goal outside the trash: %v", err)
	}
}

// A goal of a hub the caller cannot reach is not found in the trash either, and nothing comes back.
func TestRestoringAGoalNeedsWriteAtItsPlace(t *testing.T) {
	s, store, _, _ := newSteward(t)
	id := trashed(t, s, secret)
	if _, err := call(t, RestoreGoal{s}.Descriptor(), ben, usecase.Input{"goal_id": id}); code(err) != "goals.not_found" {
		t.Fatalf("Ben restores a goal of the secret hub: %v", err)
	}
	if _, held := store.trashed[shared.MustParseID(id)]; !held {
		t.Error("the goal left the trash")
	}
}

// The workspace's ceiling holds for a restore as for a new goal.
func TestARestorePastTheCeilingIsRefused(t *testing.T) {
	s, store, _, _ := newSteward(t)
	id := trashed(t, s, hubA)
	p := ""
	for k := range store.periods {
		p = k.String()
	}
	fill(t, store, p, maxGoals)
	if _, err := call(t, RestoreGoal{s}.Descriptor(), ana, usecase.Input{"goal_id": id}); code(err) != "goals.limit" {
		t.Fatalf("a restore past the ceiling: %v", err)
	}
	if _, held := store.trashed[shared.MustParseID(id)]; !held {
		t.Error("the goal left the trash")
	}
}

// A trashed dashboard leaves the list and the read, comes back by its restore with an upsert to
// the devices and an audit entry, and only to who may change it: its owner for a private one.
func TestARestoredDashboardComesBackToWhoMayChangeIt(t *testing.T) {
	s, store, _, _ := newSteward(t)
	log := &changes{}
	s.Changes, s.HLC = log, stamps{}
	d := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Mine", "hub_id": hubA.String()})
	id := d.String("id")
	ok(t, DeleteDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": id, "expected_version": 1})
	if store.trashedBy != ana {
		t.Errorf("the dashboard is trashed by %s, want the caller", store.trashedBy)
	}
	if listed := ok(t, ListDashboards{s}.Descriptor(), ana, usecase.Input{}); len(listed["data"].([]usecase.Output)) != 0 {
		t.Fatalf("a trashed dashboard is listed: %v", listed)
	}
	if _, err := call(t, ReadDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": id}); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("a trashed dashboard is read: %v", err)
	}
	if _, err := call(t, RestoreDashboard{s}.Descriptor(), ben, usecase.Input{"dashboard_id": id}); code(err) != "dashboards.not_found" {
		t.Fatalf("Ben restores Ana's private dashboard: %v", err)
	}
	if _, held := store.trashedDashboards[shared.MustParseID(id)]; !held {
		t.Fatal("the dashboard left the trash")
	}
	back := ok(t, RestoreDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": id})
	if back.String("id") != id || back.String("name") != "Mine" {
		t.Fatalf("restored = %v", back)
	}
	ok(t, ReadDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": id})
	last := log.recorded[len(log.recorded)-1]
	if last.Entity != DashboardEntity || last.Op != "UPSERT" || last.EntityID.String() != id || last.ContainerID != hubA {
		t.Errorf("the last change = %+v, want the dashboard's upsert under its hub", last)
	}
	entries := s.Audit.(*sink).entries
	if a := entries[len(entries)-1]; a.Action != DashboardRestoredAction || a.TargetID.String() != id {
		t.Errorf("the audit entry = %+v", a)
	}
	if _, err := call(t, RestoreDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": id}); code(err) != "dashboards.not_found" {
		t.Errorf("restoring a dashboard outside the trash: %v", err)
	}
}

// A restore writes: a reader of the goal's hub without WRITE_ITEMS there is refused, and the goal
// stays in the trash.
func TestRestoringAGoalNeedsWriteItems(t *testing.T) {
	s, store, _, _ := newSteward(t)
	id := trashed(t, s, hubA)
	if _, err := call(t, RestoreGoal{s}.Descriptor(), reader, usecase.Input{"goal_id": id}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("a reader restored a goal: %v", err)
	}
	if _, held := store.trashed[shared.MustParseID(id)]; !held {
		t.Error("the goal left the trash")
	}
}

// A dashboard shared with its place comes back only with STRUCTURE there, as it changes: a reader
// of the place who sees it in the trash is refused, and it stays there.
func TestRestoringASharedDashboardNeedsStructure(t *testing.T) {
	s, store, _, _ := newSteward(t)
	d := ok(t, CreateDashboard{s}.Descriptor(), admin, usecase.Input{"name": "Ours", "hub_id": hubA.String(), "sharing": "SCOPE"})
	id := d.String("id")
	ok(t, DeleteDashboard{s}.Descriptor(), admin, usecase.Input{"dashboard_id": id, "expected_version": 1})
	if _, err := call(t, RestoreDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": id}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("Ana restored a shared dashboard without STRUCTURE: %v", err)
	}
	if _, held := store.trashedDashboards[shared.MustParseID(id)]; !held {
		t.Fatal("the dashboard left the trash")
	}
	ok(t, RestoreDashboard{s}.Descriptor(), admin, usecase.Input{"dashboard_id": id})
}
