// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// A trashed dashboard not shared with its place is its owner's alone, as a time record is its
// person's: the trash reads it with its owner, so emptying the trash takes it only for them and
// leaves it to the trash period for anybody else. One shared with its place names no owner, and
// another workspace's pass reads none of them.
func TestATrashedDashboardNamesItsOwnerUnlessSharedWithItsPlace(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	colleague := seedAccount(ctx, t, tenant)
	hub, _, _ := seedPlan(ctx, t, tenant)
	goals := postgres.NewGoalRepository()
	trashedAt := time.Now().UTC().Add(-time.Hour)
	dashboards := map[string]goal.Dashboard{
		"shared":  {ID: freshID(t), HubID: hub, OwnerID: author, Name: "Shared", Sharing: goal.SharingScope},
		"private": {ID: freshID(t), HubID: hub, OwnerID: colleague, Name: "Private", Sharing: goal.SharingPrivate},
		"groups":  {ID: freshID(t), HubID: hub, OwnerID: colleague, Name: "Groups", Sharing: goal.SharingGroups, GroupIDs: []shared.ID{freshID(t)}},
	}
	want := map[shared.ID]shared.ID{
		dashboards["shared"].ID: "", dashboards["private"].ID: colleague, dashboards["groups"].ID: colleague,
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for _, d := range dashboards {
			if err := goals.InsertDashboard(ctx, d, trashedAt); err != nil {
				return err
			}
			if err := goals.TrashDashboard(ctx, d.ID, 1, "", "", trashedAt); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("trash: %v", err)
	}
	trash := postgres.DocumentTrash{}
	due := trashedAt.Add(time.Minute)
	if err := write(ctx, t, other, func(ctx context.Context) error {
		if expired, err := trash.Expired(ctx, due, nil, 100); err != nil || len(expired) != 0 {
			t.Errorf("another workspace read %d trashed rows (%v)", len(expired), err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		expired, err := trash.Expired(ctx, due, nil, 100)
		if err != nil {
			return err
		}
		if len(expired) != len(want) {
			t.Errorf("expired = %+v, want the three dashboards", expired)
		}
		for _, e := range expired {
			if owner, ok := want[e.ID]; !ok || e.PersonID != owner {
				t.Errorf("expired %+v, want its person %q", e, owner)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
