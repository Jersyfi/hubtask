// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// The key is the test's own: the hub level is shared by every test of the package.
const usingKey domain.Key = "module.hubs_using_test"

func countHubs(ctx context.Context, t *testing.T, tenant shared.ID) settingrepo.HubCount {
	t.Helper()
	var counts map[domain.Key]settingrepo.HubCount
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.SettingRepository{}.CountHubs(ctx, []domain.Key{usingKey})
		return err
	}); err != nil {
		t.Fatalf("counting the hubs: %v", err)
	}
	return counts[usingKey]
}

// CountHubsUsingModules against a real database (ModuleState.hubs_using, specification "levels",
// data §8.2), with its cross-tenant negative test (gate SG-3): A's live hubs are counted by what
// they store under the key, an archived and a trashed hub not at all, and B's hubs and B's rows
// under the same key never.
func TestCountHubsCountsOnlyTheCallersLiveHubs(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	admin := adminPool(ctx, t)
	clean := func() {
		if _, err := admin.Exec(ctx, `DELETE FROM setting_value WHERE key = $1`, string(usingKey)); err != nil {
			t.Errorf("removing the test's values: %v", err)
		}
	}
	clean()
	t.Cleanup(clean)
	live := func(tenant shared.ID) int {
		t.Helper()
		var hubs int
		if err := admin.QueryRow(ctx, `SELECT count(*) FROM container WHERE tenant_id = $1 AND type = 'HUB'
			AND deleted_at IS NULL AND archived_at IS NULL`, tenant.String()).Scan(&hubs); err != nil {
			t.Fatal(err)
		}
		return hubs
	}

	on, _ := hubWithCollection(ctx, t, tenantA, authorA)
	off, _ := hubWithCollection(ctx, t, tenantA, authorA)
	hubWithCollection(ctx, t, tenantA, authorA)
	archived, _ := hubWithCollection(ctx, t, tenantA, authorA)
	trashed, _ := hubWithCollection(ctx, t, tenantA, authorA)
	foreign, _ := hubWithCollection(ctx, t, tenantB, authorB)
	foreignOff, _ := hubWithCollection(ctx, t, tenantB, authorB)
	for _, hub := range []shared.ID{archived, trashed} {
		storeFlag(ctx, t, tenantA, hub, usingKey, true)
	}
	if _, err := admin.Exec(ctx, `UPDATE container SET archived_at = now() WHERE id = $1`, archived.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `UPDATE container SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	storeFlag(ctx, t, tenantA, on, usingKey, true)
	storeFlag(ctx, t, tenantA, off, usingKey, false)
	storeFlag(ctx, t, tenantB, foreign, usingKey, true)
	storeFlag(ctx, t, tenantB, foreignOff, usingKey, false)
	storeFlag(ctx, t, tenantB, freshID(t), usingKey, true)

	if got, want := countHubs(ctx, t, tenantA), (settingrepo.HubCount{StoredOn: 1, StoredOff: 1, Hubs: live(tenantA)}); got != want {
		t.Errorf("A's hubs count %+v, want %+v", got, want)
	}
	if got, want := countHubs(ctx, t, tenantB), (settingrepo.HubCount{StoredOn: 1, StoredOff: 1, Hubs: live(tenantB)}); got != want {
		t.Errorf("B's hubs count %+v, want %+v: a row of B's that names no hub counts nothing, and A's rows none", got, want)
	}
}
