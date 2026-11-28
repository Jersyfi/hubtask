// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// A plan's entries carry their shape and stored level, which the sprint backlog keeps the board's
// level by: an entry on an own level answers its key, one on the system task answers none, a work
// package its own shape. Another workspace reads none of them.
func TestAPlansEntriesCarryTheirLevel(t *testing.T) {
	ctx := context.Background()
	collectionB := collectionFor(ctx, t, tenantB, authorB)
	own := ownLevelIn(ctx, t, tenantB)
	storyID, plainID, packID := freshID(t), freshID(t), freshID(t)
	story := taskIn(tenantB, authorB, collectionB, storyID, "Story", "a0")
	story.Level = own
	plain := taskIn(tenantB, authorB, collectionB, plainID, "Plain", "a1")
	pack := taskIn(tenantB, authorB, collectionB, packID, "Pack", "a0")
	pack.Type, pack.ParentID, pack.Path, pack.Depth = work.ItemWorkPackage, plainID, plain.ChildPath(packID), 2
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{story, plain, pack} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	plans := postgres.NewPlanningRepository()
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		entries, err := plans.Entries(ctx, collectionB, 100)
		if err != nil {
			return err
		}
		got := map[string]string{}
		for _, e := range entries {
			got[e.ID.String()] = string(e.Type) + "/" + e.Level
		}
		want := map[string]string{
			storyID.String(): "TASK/" + own, plainID.String(): "TASK/", packID.String(): "WORK_PACKAGE/",
		}
		for id, shape := range want {
			if got[id] != shape {
				t.Errorf("entry %s answered %q, want %q", id, got[id], shape)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		if entries, err := plans.Entries(ctx, collectionB, 100); err != nil || len(entries) != 0 {
			t.Errorf("another workspace read %d entries (%v)", len(entries), err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
