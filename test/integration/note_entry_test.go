// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// UC-DOC-19 check 6: an entry made from a note and a note written about an entry each point at the
// other, and the database's triggers keep the reference both ways from the texts the two use cases
// write (reference.Link): an entry's notes pointing at a note, a note's body pointing at an entry.
// A text that stops pointing takes its reference with it; neither object turns into the other.
func TestTheTriggersKeepTheReferencesOfANoteAndAnEntry(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	hub, collection := seedHubWithCollection(ctx, t, tenant, author)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	pages := postgres.NewPageRepository()
	source, about, entry := freshID(t), freshID(t), freshID(t)

	toNote := reference.Reference{Kind: reference.KindPage, ID: source}.Link("Minutes")
	toEntry := reference.Reference{Kind: reference.KindEntry, ID: entry}.Link("Book the room") + "\n"
	asTenant(ctx, t, tenant, func(_ *sqlc.Queries, tx pgx.Tx) {
		if _, err := tx.Exec(ctx, `
			INSERT INTO work_item (id, tenant_id, collection_id, type, path, depth, title, notes, order_key, created_by)
			VALUES ($1, $2, $3, 'TASK', $6, 1, 'Book the room', $4, 'a0', $5)`,
			entry.String(), tenant.String(), collection.ID.String(), toNote+"\n\nthe text", author.String(),
			"/"+entry.String()+"/"); err != nil {
			t.Fatalf("writing the entry: %v", err)
		}
	})
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for id, body := range map[shared.ID]string{source: "agreed", about: toEntry} {
			if err := pages.Insert(ctx, knowledge.Page{
				ID: id, HubID: hub.ID, Title: "Note", Body: body, OrderKey: "a0",
				CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	entryPoints, notePoints := referencesOfNoteAndEntry(ctx, t, tenant, entry, about)
	if entryPoints != source.String() {
		t.Errorf("the entry's notes point at %q, want the note %s", entryPoints, source)
	}
	if notePoints != entry.String() {
		t.Errorf("the note's body points at %q, want the entry %s", notePoints, entry)
	}

	// The texts stop pointing: each reference goes with its text.
	asTenant(ctx, t, tenant, func(_ *sqlc.Queries, tx pgx.Tx) {
		if _, err := tx.Exec(ctx, `UPDATE work_item SET notes = 'the text' WHERE id = $1`, entry.String()); err != nil {
			t.Fatalf("changing the notes: %v", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE page SET body = 'nothing' WHERE id = $1`, about.String()); err != nil {
			t.Fatalf("changing the body: %v", err)
		}
	})
	entryPoints, notePoints = referencesOfNoteAndEntry(ctx, t, tenant, entry, about)
	if entryPoints != "" || notePoints != "" {
		t.Errorf("after the texts changed the entry points at %q and the note at %q, want nothing", entryPoints, notePoints)
	}
}

// referencesOfNoteAndEntry answers the page an entry's notes point at and the entry a note's body
// points at, as the triggers stored them.
func referencesOfNoteAndEntry(ctx context.Context, t *testing.T, tenant, entry, page shared.ID) (string, string) {
	t.Helper()
	var fromEntry, fromNote string
	asTenant(ctx, t, tenant, func(_ *sqlc.Queries, tx pgx.Tx) {
		if err := tx.QueryRow(ctx, `
			SELECT coalesce(string_agg(target_id::text, ','), '') FROM entry_reference
			WHERE source_kind = 'ENTRY' AND source_id = $1 AND target_kind = 'PAGE'`, entry.String()).Scan(&fromEntry); err != nil {
			t.Fatalf("reading the entry's references: %v", err)
		}
		if err := tx.QueryRow(ctx, `
			SELECT coalesce(string_agg(target_id::text, ','), '') FROM page_reference
			WHERE page_id = $1 AND target_kind = 'ENTRY'`, page.String()).Scan(&fromNote); err != nil {
			t.Fatalf("reading the note's references: %v", err)
		}
	})
	return fromEntry, fromNote
}
