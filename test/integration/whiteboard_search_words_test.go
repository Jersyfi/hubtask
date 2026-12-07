// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/test/dbtest"
)

// Migration 0456 (known-traps.md, the covered words): the words search reads leave out an object
// private mode covers, a table's cells included, for every pod's saves; a board that held a
// covered object before the migration loses those words in it, keeping its other words; once
// revealed, the words are there again.
func TestACoveredObjectsWordsAreFoundByNobody(t *testing.T) {
	ctx := context.Background()
	pool, dsn := databaseMigratedTo(ctx, t, "whiteboard_words_uncovered", 455)
	const scene = `[{"id":"n1","kind":"STICKY","x":0,"y":0,"width":160,"height":160,"text":"open zebra"},` +
		`{"id":"n2","kind":"STICKY","x":200,"y":0,"width":160,"height":160,"text":"secret walrus","covered_by":"0193a0c0-0000-7000-8000-00000000aaaa"},` +
		`{"id":"t1","kind":"TABLE","x":0,"y":300,"width":400,"height":80,"rows":1,"cols":1,"cells":[["hidden narwhal"]],"covered_by":"0193a0c0-0000-7000-8000-00000000aaaa"}]`
	insert := func(slug string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `
			WITH t AS (
			  INSERT INTO tenant (id, slug, display_name) VALUES (gen_random_uuid(), $2, 'Covered') RETURNING id
			), h AS (
			  INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
			  SELECT gen_random_uuid(), t.id, 'HUB', 'Hub', 'a0', gen_random_uuid() FROM t RETURNING id, tenant_id, created_by
			)
			INSERT INTO whiteboard (id, tenant_id, hub_id, title, scene, created_by, created_at, updated_by, updated_at, order_key)
			SELECT gen_random_uuid(), h.tenant_id, h.id, 'Board ' || $2, $1::jsonb, h.created_by, now(), h.created_by, now(), 'a0' FROM h`, scene, slug); err != nil {
			t.Fatalf("seeding a board: %v", err)
		}
	}
	words := func(slug string) string {
		t.Helper()
		var w string
		if err := pool.QueryRow(ctx, `SELECT w.search_words FROM whiteboard w JOIN tenant t ON t.id = w.tenant_id WHERE t.slug = $1`, slug).Scan(&w); err != nil {
			t.Fatal(err)
		}
		return w
	}
	found := func(slug, word string) bool {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM whiteboard w JOIN tenant t ON t.id = w.tenant_id
			WHERE t.slug = $1 AND w.search_document @@ hubtask_prefix_query(ARRAY[$2])`, slug, word).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n == 1
	}
	insert("before")
	if w := words("before"); !strings.Contains(w, "walrus") {
		t.Fatalf("before 0456 the covered words were expected in the words, got %q", w)
	}
	if err := dbtest.MigrateTo(ctx, dsn, 456); err != nil {
		t.Fatalf("migrating to 0456: %v", err)
	}
	insert("after")
	for _, slug := range []string{"before", "after"} {
		if !found(slug, "zebra") || found(slug, "walrus") || found(slug, "narwhal") {
			t.Errorf("%s 0456: words %q - the open note is to be found, the covered note and cell not", slug, words(slug))
		}
	}
	// Revealed: the scene is saved without its covers, and the words come back.
	if _, err := pool.Exec(ctx, `UPDATE whiteboard w SET scene = (SELECT jsonb_agg(e - 'covered_by') FROM jsonb_array_elements(w.scene) AS e)
		FROM tenant t WHERE t.id = w.tenant_id AND t.slug = 'after'`); err != nil {
		t.Fatal(err)
	}
	if !found("after", "walrus") || !found("after", "narwhal") {
		t.Errorf("revealed, the words %q do not hold the note's and the cell's", words("after"))
	}
}
