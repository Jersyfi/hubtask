// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"
	"time"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// storeAtCollection writes a value as the collection's own under the key.
func storeAtCollection(ctx context.Context, t *testing.T, tenant, collection shared.ID, key domain.Key, value string) {
	t.Helper()
	place := settingrepo.Place{Level: domain.LevelCollection, ScopeID: collection}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.SettingRepository{}.Put(ctx, freshID(t), place, key,
			domain.Entry{Value: value, Hold: domain.HoldSet}, time.Now().UTC())
	}); err != nil {
		t.Fatalf("storing %s at the collection: %v", key, err)
	}
}

func typesFormsKey(t *testing.T) domain.Key {
	t.Helper()
	option, known := module.LookupOption(module.TypesForms)
	if !known {
		t.Fatal("Types and forms is not in the catalogue")
	}
	return option.SettingKey()
}

// The form's write asks which collections leave out Types and forms (UC-WRK-50 check 16): the
// statement names the live collections that store OFF as their own, and none of another workspace.
func TestTheCollectionsLeavingOutAnOptionAreListed(t *testing.T) {
	ctx := context.Background()
	key := typesFormsKey(t)
	tenant, author := seedOwnTenant(ctx, t)
	hub, leaving := hubWithCollection(ctx, t, tenant, author)
	_, keeping := hubWithCollection(ctx, t, tenant, author)
	_, trashed := hubWithCollection(ctx, t, tenant, author)
	_, archived := hubWithCollection(ctx, t, tenant, author)
	storeAtCollection(ctx, t, tenant, leaving, key, module.ValueOff)
	storeAtCollection(ctx, t, tenant, keeping, key, module.ValueOn)
	storeAtCollection(ctx, t, tenant, trashed, key, module.ValueOff)
	storeAtCollection(ctx, t, tenant, archived, key, module.ValueOff)
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE container SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE container SET archived_at = now() WHERE id = $1`, archived.String()); err != nil {
		t.Fatal(err)
	}
	// A hub storing OFF is no collection.
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.SettingRepository{}.Put(ctx, freshID(t), settingrepo.Place{Level: domain.LevelHub, ScopeID: hub},
			key, domain.Entry{Value: module.ValueOff, Hold: domain.HoldSet}, time.Now().UTC())
	}); err != nil {
		t.Fatal(err)
	}
	other, otherAuthor := seedOwnTenant(ctx, t)
	_, strangers := hubWithCollection(ctx, t, other, otherAuthor)
	storeAtCollection(ctx, t, other, strangers, key, module.ValueOff)

	var listed []shared.ID
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		listed, err = postgres.SettingRepository{}.CollectionsStoring(ctx, key, module.ValueOff)
		return err
	}); err != nil {
		t.Fatalf("listing the collections: %v", err)
	}
	if !slices.Equal(listed, []shared.ID{leaving}) {
		t.Errorf("collections storing OFF = %v, want only %v", listed, leaving)
	}
}

// Another workspace's collection storing OFF is never listed, even asked from inside that
// workspace's own transaction for the key alone.
func TestTheCollectionsLeavingOutAnOptionStayInTheirWorkspace(t *testing.T) {
	ctx := context.Background()
	key := typesFormsKey(t)
	tenant, author := seedOwnTenant(ctx, t)
	_, mine := hubWithCollection(ctx, t, tenant, author)
	storeAtCollection(ctx, t, tenant, mine, key, module.ValueOff)
	other, _ := seedOwnTenant(ctx, t)

	var listed []shared.ID
	if err := read(ctx, t, other, func(ctx context.Context) error {
		var err error
		listed, err = postgres.SettingRepository{}.CollectionsStoring(ctx, key, module.ValueOff)
		return err
	}); err != nil {
		t.Fatalf("listing the collections: %v", err)
	}
	if len(listed) != 0 {
		t.Errorf("another workspace lists %v, want none", listed)
	}
}
