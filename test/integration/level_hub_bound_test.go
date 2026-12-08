// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// The repository test and the cross-tenant negative test for LevelRepository.OfHubInCollection
// (data.md §10): B's collection names a level of its hub's own, first by its ladder, then by an
// entry; a collection of another hub names none; A, naming B's collection and hub, finds nothing.
func TestACollectionNamesItsHubsOwnLevelOnlyInItsTenant(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantB, authorB)
	other := collectionFor(ctx, t, tenantB, authorB)
	levels := postgres.NewLevelRepository()
	var hub shared.ID
	key := "hubepic_" + strings.ReplaceAll(freshID(t).String(), "-", "")[20:]
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := containerRepo().Find(ctx, collection)
		if err != nil {
			return err
		}
		hub = found.ParentID
		return levels.Insert(ctx, domain.LevelDefinition{
			ID: freshID(t), TenantID: tenantB, HubID: hub, Key: key, Name: "Epic", PluralName: "Epics",
			Icon: "task", Shape: domain.ItemTask, Rank: "Z2", Children: []string{"task"}, Standalone: true,
			CreatedAt: time.Now().UTC(),
		})
	}); err != nil {
		t.Fatalf("writing B's hub level: %v", err)
	}
	bound := func(tenant, collection shared.ID) bool {
		t.Helper()
		var answer bool
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			answer, err = levels.OfHubInCollection(ctx, collection, hub)
			return err
		}); err != nil {
			t.Fatalf("asking: %v", err)
		}
		return answer
	}
	if bound(tenantB, collection) {
		t.Errorf("a collection naming no level of the hub is bound")
	}

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := containerRepo().Find(ctx, collection)
		if err != nil {
			return err
		}
		found.Structure.Values.Levels = []domain.Level{
			{Type: domain.ItemTask, Key: key, Children: []string{"task"}, Standalone: true},
			{Type: domain.ItemTask, Key: "task", Children: []string{"work_package", "activity"}, Standalone: true, Board: true},
			{Type: domain.ItemWorkPackage, Key: "work_package", Children: []string{"activity"}},
			{Type: domain.ItemActivity, Key: "activity", Children: []string{}},
		}
		return postgres.NewStructureRepository().SetContainerStructure(ctx, found, found.Version)
	}); err != nil {
		t.Fatalf("laddering: %v", err)
	}
	if !bound(tenantB, collection) {
		t.Errorf("a ladder naming the hub's level is not bound")
	}
	if bound(tenantB, other) {
		t.Errorf("another collection is bound")
	}
	if bound(tenantA, collection) {
		t.Errorf("A found B's collection bound")
	}

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		entry := taskIn(tenantB, authorB, other, freshID(t), "On the hub's level", "a0")
		if _, err := itemRepo().Insert(ctx, entry); err != nil {
			return err
		}
		entry.Level = key
		return itemRepo().SetLevel(ctx, entry, 1)
	}); err != nil {
		t.Fatalf("writing the entry: %v", err)
	}
	if !bound(tenantB, other) {
		t.Errorf("an entry on the hub's level does not bind its collection")
	}
	if bound(tenantA, other) {
		t.Errorf("A found B's entry")
	}
}
