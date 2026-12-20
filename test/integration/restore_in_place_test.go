// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// A restore in place writes the archive's content over the live workspace, but its address and
// state are the live workspace's: an archive taken before an address change would bring the old
// address back without the notices, and one taken while suspended would suspend it. Its version
// only rises, so whoever keeps the highest version keeps the restored state.
func TestARestoreInPlaceKeepsTheAddressAndStateAndRaisesTheVersion(t *testing.T) {
	ctx := context.Background()
	workspace := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO tenant (id, slug, display_name, status, version)
		VALUES ($1, $2, 'Live', 'ACTIVE', 7)`, workspace.String(), slugOf(workspace)); err != nil {
		t.Fatalf("seeding the workspace: %v", err)
	}

	archived := map[string]any{
		"id": workspace.String(), "slug": "the-old-address", "display_name": "Archived",
		"status": "SUSPENDED", "status_before_deletion": nil, "deleted_at": nil,
		"default_locale": "de", "default_time_zone": "Europe/Berlin", "settings": map[string]any{},
		"created_at": "2026-01-02T03:04:05Z", "updated_at": "2026-01-02T03:04:05Z", "version": 3,
	}
	if err := write(ctx, t, workspace, func(ctx context.Context) error {
		written, err := postgres.NewBackupImportRepository().Write(ctx, "tenant", archived, true)
		if err == nil && !written {
			t.Error("the restore in place wrote no row")
		}
		return err
	}); err != nil {
		t.Fatalf("restoring the workspace's row: %v", err)
	}

	var slug, name, status string
	var version int
	if err := adminPool(ctx, t).QueryRow(ctx,
		`SELECT slug, display_name, status::text, version FROM tenant WHERE id = $1`, workspace.String()).
		Scan(&slug, &name, &status, &version); err != nil {
		t.Fatalf("reading the workspace: %v", err)
	}
	if slug != slugOf(workspace) || status != "ACTIVE" {
		t.Errorf("the restore left address %q and state %s, want the live %q and ACTIVE", slug, status, slugOf(workspace))
	}
	if name != "Archived" {
		t.Errorf("the name is %q, want the archive's", name)
	}
	if version <= 7 {
		t.Errorf("the version is %d, want above the live 7", version)
	}
}
