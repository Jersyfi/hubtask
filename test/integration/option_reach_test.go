// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// ownHubLevelIn writes a TASK level of the hub's own and answers its key.
func ownHubLevelIn(ctx context.Context, t *testing.T, tenant, hub shared.ID) string {
	t.Helper()
	id := freshID(t)
	key := "hub_" + strings.ReplaceAll(id.String(), "-", "")[20:]
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.NewLevelRepository().Insert(ctx, work.LevelDefinition{
			ID: id, TenantID: tenant, HubID: hub, Key: key, Name: "Story", PluralName: "Stories", Icon: "task",
			Shape: work.ItemTask, Rank: "m", Standalone: true, CreatedAt: time.Now().UTC(),
		})
	}); err != nil {
		t.Fatalf("writing the hub's level %s: %v", key, err)
	}
	return key
}

// entryAt writes a task at a level in the collection and answers its id.
func entryAt(ctx context.Context, t *testing.T, tenant, author, collection shared.ID, level string) shared.ID {
	t.Helper()
	id := freshID(t)
	task := taskIn(tenant, author, collection, id, "Entry", "a0")
	task.Level = level
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, task)
		return err
	}); err != nil {
		t.Fatalf("writing an entry at %s: %v", level, err)
	}
	return id
}

func countOptionReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.OwnLevels, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what own levels hold: %v", err)
	}
	return counts
}

// CountOptionReach for own levels against a real database (UC-WRK-50 check 8, specification
// "levels", data §8.2), with its cross-tenant negative test (gate SG-3): at the workspace every own
// level that is not archived and every entry at an own level outside the trash; at a hub its own
// levels and the entries in its collections at an own level in force there; B's levels and entries
// never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnLevels(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	_, secondList := hubWithCollection(ctx, t, tenant, author)
	workspaceLevel := ownLevelIn(ctx, t, tenant)
	hubLevel := ownHubLevelIn(ctx, t, tenant, first)
	archived := ownHubLevelIn(ctx, t, tenant, first)
	if _, err := admin.Exec(ctx, `UPDATE level SET archived_at = now() WHERE tenant_id = $1 AND key = $2`, tenant.String(), archived); err != nil {
		t.Fatal(err)
	}
	entryAt(ctx, t, tenant, author, firstList, workspaceLevel)
	entryAt(ctx, t, tenant, author, firstList, hubLevel)
	entryAt(ctx, t, tenant, author, firstList, "")
	entryAt(ctx, t, tenant, author, secondList, workspaceLevel)
	trashed := entryAt(ctx, t, tenant, author, firstList, hubLevel)
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	foreignHub, foreignList := hubWithCollection(ctx, t, tenantB, authorB)
	entryAt(ctx, t, tenantB, authorB, foreignList, ownHubLevelIn(ctx, t, tenantB, foreignHub))

	if got, want := countOptionReach(ctx, t, tenant, ""), map[string]int{"levels": 2, "entries": 3}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countOptionReach(ctx, t, tenant, first), map[string]int{"levels": 1, "entries": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countOptionReach(ctx, t, tenantB, first), map[string]int{"levels": 0, "entries": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}
