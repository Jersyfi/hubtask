// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"regexp"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/test/dbtest"
)

// beforeTheFiledNote is the last version without migration 0462.
const beforeTheFiledNote = 461

// Migration 0462 lets a jumble entry name the note it was filed as (specification "levels",
// contract §9): a nullable target_page_id, an entry written before it reading none, and a second
// run changing nothing. Run as the owner, neither superuser nor BYPASSRLS, as a managed database
// runs it.
func TestTheFiledNoteArrivesWithoutTouchingAnEntry(t *testing.T) {
	ctx := context.Background()
	const name = "jumble_target_page_migration"
	ownerDSN, _ := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, beforeTheFiledNote); err != nil {
		t.Fatalf("migrating to %d: %v", beforeTheFiledNote, err)
	}
	adminDSN := regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1")
	admin, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatalf("admin pool: %v", err)
	}
	defer admin.Close()

	tenant, entry := freshID(t).String(), freshID(t).String()
	if _, err := admin.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'filed-note', 'T')`, tenant); err != nil {
		t.Fatalf("seeding the tenant: %v", err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO jumble_entry (id, tenant_id, channel, raw_body)
	    VALUES ($2, $1, 'QUICK_CAPTURE', 'Before')`, tenant, entry); err != nil {
		t.Fatalf("seeding the entry: %v", err)
	}

	for run := 1; run <= 2; run++ {
		if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
			t.Fatalf("migrating, run %d: %v", run, err)
		}
	}

	var nullable string
	if err := admin.QueryRow(ctx, `SELECT is_nullable FROM information_schema.columns
	    WHERE table_name = 'jumble_entry' AND column_name = 'target_page_id'`).Scan(&nullable); err != nil {
		t.Fatalf("jumble_entry.target_page_id: %v", err)
	}
	if nullable != "YES" {
		t.Error("jumble_entry.target_page_id is not nullable")
	}
	var filed bool
	if err := admin.QueryRow(ctx, `SELECT target_page_id IS NOT NULL FROM jumble_entry WHERE id = $1`, entry).Scan(&filed); err != nil {
		t.Fatalf("reading the entry: %v", err)
	}
	if filed {
		t.Error("an entry written before the migration names a note")
	}
}
