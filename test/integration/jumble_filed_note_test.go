// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A filing settles the entry with the note it became, which reads back on the entry; another
// workspace neither settles nor reads it. The entry's own workspace is held by row level security,
// whatever the statement names.
func TestAFiledEntryNamesItsNoteInsideItsWorkspace(t *testing.T) {
	ctx := context.Background()
	tenant, _ := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	entry := seedJumbleEntry(ctx, t, tenant, nil)
	note := freshID(t)

	filed, err := entry.FileAsNote(note, time.Now().UTC().Truncate(time.Microsecond))
	if err != nil {
		t.Fatalf("filing: %v", err)
	}
	var settled bool
	if err := write(ctx, t, other, func(ctx context.Context) error {
		var err error
		settled, err = jumbleRepo().Settle(ctx, filed)
		return err
	}); err != nil {
		t.Fatalf("settling as the other workspace: %v", err)
	}
	if settled {
		t.Error("another workspace settled the entry")
	}
	if err := read(ctx, t, other, func(ctx context.Context) error {
		_, err := jumbleRepo().Find(ctx, entry.ID)
		return err
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("Find across the boundary answered %v, want not found", err)
	}

	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		settled, err = jumbleRepo().Settle(ctx, filed)
		return err
	}); err != nil || !settled {
		t.Fatalf("settling: %v, %v", settled, err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		stored, err := jumbleRepo().Find(ctx, entry.ID)
		if err != nil {
			return err
		}
		if stored.TargetPageID != note || !stored.TargetItemID.IsZero() {
			t.Errorf("the stored entry names page %q and item %q", stored.TargetPageID, stored.TargetItemID)
		}
		return nil
	}); err != nil {
		t.Fatalf("reading: %v", err)
	}
}
