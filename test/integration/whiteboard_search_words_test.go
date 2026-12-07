// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	repository "github.com/Jersyfi/hubtask/core/application/repository/search"
	"github.com/Jersyfi/hubtask/core/application/service/search"
	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

// boardWithWords writes a board of a hub whose scene holds a note and a table, the words given in
// each; 0452's trigger fills its words as on any save.
func boardWithWords(ctx context.Context, t *testing.T, tenant, hub shared.ID, title, note, cell string) shared.ID {
	t.Helper()
	id := freshID(t)
	scene := fmt.Sprintf(`[{"id":"n1","kind":"STICKY","x":0,"y":0,"width":160,"height":160,"text":%q},`+
		`{"id":"t1","kind":"TABLE","x":0,"y":300,"width":400,"height":80,"rows":2,"cols":2,"cells":[["Was","Wer"],[%q,"Jana"]]}]`, note, cell)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO whiteboard (id, tenant_id, hub_id, title, scene, created_by, created_at, updated_by, updated_at, order_key)
		VALUES ($1, $2, $3, $4, $5::jsonb, $6, now(), $6, now(), 'a0')`,
		id.String(), tenant.String(), hub.String(), title, scene, authorA.String()); err != nil {
		t.Fatalf("seeding a board: %v", err)
	}
	return id
}

func boardIDsOf(rows []repository.Row) []shared.ID {
	out := make([]shared.ID, len(rows))
	for i, row := range rows {
		out[i] = row.ID
	}
	return out
}

// UC-CNV-01 check 25 against PostgreSQL, the store's half: a board is found by a word of a note
// and of a table's cell, by prefix, with the passage round the hit, in its hub; every word asked
// is required; a word taken off the board, a board in the trash and the workspace next door find
// nothing (specification.md §3.4, §8.1).
func TestTheWordsOnABoardAreNotFoundFromTheWorkspaceNextDoor(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	noted, celled := "zn"+strings.ToLower(freshName(t)[:6]), "zc"+strings.ToLower(freshName(t)[:6])
	hub, _ := hubWithCollection(ctx, t, tenantA, authorA)
	other, _ := hubWithCollection(ctx, t, tenantA, authorA)
	board := boardWithWords(ctx, t, tenantA, hub, "Retro", "We ran the "+noted+"spective long", celled+" eine Stunde früher")
	trashed := boardWithWords(ctx, t, tenantA, hub, "Old retro", "the "+noted+"spective of last year", "-")
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE whiteboard SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	// The same words in the workspace next door, on a board of its own.
	hubB, _ := hubWithCollection(ctx, t, tenantB, authorB)
	boardB := boardWithWords(ctx, t, tenantB, hubB, "Retro", "We ran the "+noted+"spective long", celled)

	words := postgres.NewSearchNamesRepository().WhiteboardWords
	ask := func(terms []string, hubID shared.ID) repository.Ask {
		return repository.Ask{Terms: terms, HubID: hubID, Batch: 10}
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		for _, term := range []string{noted, celled} {
			rows, err := words(ctx, ask([]string{term}, shared.ID("")))
			if err != nil {
				return err
			}
			if !slices.Equal(boardIDsOf(rows), []shared.ID{board}) {
				t.Fatalf("%q found %+v, want the one living board", term, rows)
			}
			if rows[0].HubID != hub || rows[0].Title != "Retro" {
				t.Errorf("the hit %+v lacks its place or its title", rows[0])
			}
			passages, err := postgres.NewSearchNamesRepository().WhiteboardPassages(ctx, []shared.ID{board, trashed}, []string{term})
			if err != nil {
				return err
			}
			if len(passages) != 1 || !strings.Contains(strings.ToLower(passages[board]), "«"+term) {
				t.Errorf("passages %q, want the living board's alone, round %q", passages, term)
			}
		}
		if rows, err := words(ctx, ask([]string{noted}, hub)); err != nil || len(rows) != 1 {
			t.Errorf("narrowed to its hub it found %+v, %v", rows, err)
		}
		if rows, err := words(ctx, ask([]string{noted}, other)); err != nil || len(rows) != 0 {
			t.Errorf("narrowed to another hub it found %+v, %v", rows, err)
		}
		if rows, err := words(ctx, ask([]string{noted, celled}, shared.ID(""))); err != nil || len(rows) != 1 {
			t.Errorf("two words of the board found %+v, %v", rows, err)
		}
		if rows, err := words(ctx, ask([]string{noted, "nowhereheld"}, shared.ID(""))); err != nil || len(rows) != 0 {
			t.Errorf("a word not held still found %+v, %v", rows, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		rows, err := words(ctx, ask([]string{noted}, shared.ID("")))
		if err != nil {
			return err
		}
		if !slices.Equal(boardIDsOf(rows), []shared.ID{boardB}) {
			t.Errorf("the workspace next door found %+v, want its own board alone", rows)
		}
		passages, err := postgres.NewSearchNamesRepository().WhiteboardPassages(ctx, []shared.ID{board}, []string{noted})
		if err != nil || len(passages) != 0 {
			t.Errorf("the workspace next door read the passage of a board not its own: %q, %v", passages, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// The words follow the scene: a save that takes the note's words off leaves the cell's.
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE whiteboard SET scene = jsonb_set(scene, '{0,text}', '"Pairing"') WHERE id = $1`, board.String()); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		if rows, err := words(ctx, ask([]string{noted}, shared.ID(""))); err != nil || len(rows) != 0 {
			t.Errorf("a word taken off the board still found %+v, %v", rows, err)
		}
		if rows, err := words(ctx, ask([]string{celled}, shared.ID(""))); err != nil || len(rows) != 1 {
			t.Errorf("the cell's word kept on the board found %+v, %v", rows, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-CNV-01 check 25 against PostgreSQL, the use case's half: the search as the reader asks it,
// through the real permission question. The workspace's owner, who holds nothing on a private
// hub, finds a board of a shared hub by its words and not the private hub's with the same words;
// the private hub's member finds both (specification.md §8.1, ADR-0073).
func TestTheWordsOnABoardAreFoundByWhoeverMayReadItsHub(t *testing.T) {
	ctx := context.Background()
	w := seedPrivateWorld(ctx, t)
	word := "zp" + strings.ToLower(freshName(t)[:6])
	private := boardWithWords(ctx, t, tenantA, w.hub, "Private plan", "the "+word+" stays here", "-")
	open := boardWithWords(ctx, t, tenantA, w.sharedHub, "Shared plan", "the "+word+" goes round", "-")
	finder := whiteboardservice.Finder{
		Studio: whiteboardservice.Studio{UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Reader: realAuthoriser(ctx, t)},
		Names:  postgres.NewSearchNamesRepository(),
	}
	cases := []struct {
		name string
		who  shared.ID
		want map[string]bool
	}{
		{"the workspace's owner, outside the private hub", w.administrator, map[string]bool{open.String(): true}},
		{"the private hub's member", w.member, map[string]bool{open.String(): true, private.String(): true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			found, err := finder.Find(ctx, reader(tenantA, c.who), search.Question{Terms: []string{word}, Size: 5})
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, hit := range found.Hits {
				got[hit.ID.String()] = true
				if !strings.Contains(hit.Snippet, "«") {
					t.Errorf("the hit %+v carries no passage", hit)
				}
			}
			if found.Count != len(c.want) || len(got) != len(c.want) {
				t.Fatalf("found %+v, want %v", found, c.want)
			}
			for id := range c.want {
				if !got[id] {
					t.Errorf("did not find %s: %+v", id, found)
				}
			}
		})
	}
}

// The measurement of specification.md §10.4: over 2,000 boards of 1,000 notes each a search by a
// board's words answers under 200 ms, as the finder asks it: SearchWhiteboardWords filling its
// batch with a word every board holds, then the passages of a page of five.
func TestTheWordsSearchAnswersInTime(t *testing.T) {
	ctx := context.Background()
	pool, _ := databaseMigratedTo(ctx, t, "whiteboard_words_in_time", 453)
	const boards, notes = 2000, 1000
	var scene strings.Builder
	scene.WriteString("[")
	for i := 0; i < notes; i++ {
		if i > 0 {
			scene.WriteString(",")
		}
		fmt.Fprintf(&scene, `{"id":"n%019d","kind":"STICKY","x":12345.6,"y":7890.1,"width":160,"height":160,"text":"Book the train early and ask the team who joins in spring %d","color_token":"amber"}`, i, i)
	}
	scene.WriteString("]")
	var tenant string
	if err := pool.QueryRow(ctx, `
		WITH t AS (
		  INSERT INTO tenant (id, slug, display_name) VALUES (gen_random_uuid(), 'words-in-time', 'Words in time') RETURNING id
		), h AS (
		  INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		  SELECT gen_random_uuid(), t.id, 'HUB', 'Hub', 'a0', gen_random_uuid() FROM t RETURNING id, tenant_id, created_by
		), b AS (
		  INSERT INTO whiteboard (id, tenant_id, hub_id, title, scene, created_by, created_at, updated_by, updated_at, order_key)
		  SELECT gen_random_uuid(), h.tenant_id, h.id, 'Board ' || g, $1::jsonb, h.created_by, now(), h.created_by, now() - g * interval '1 second', 'm' || g
		  FROM h, generate_series(1, $2) AS g RETURNING tenant_id
		)
		SELECT DISTINCT tenant_id::text FROM b`, scene.String(), boards).Scan(&tenant); err != nil {
		t.Fatalf("seeding the boards: %v", err)
	}
	if _, err := pool.Exec(ctx, `ANALYZE whiteboard`); err != nil {
		t.Fatal(err)
	}
	inTx := func(fn func(q *sqlc.Queries)) time.Duration {
		t.Helper()
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant); err != nil {
			t.Fatal(err)
		}
		started := time.Now()
		fn(sqlc.New(tx))
		return time.Since(started)
	}
	// A search as the finder asks it: the candidates, then the passages of the page shown.
	asked := func(terms []string, page int) (time.Duration, int) {
		t.Helper()
		var found int
		took := inTx(func(q *sqlc.Queries) {
			rows, err := q.SearchWhiteboardWords(ctx, sqlc.SearchWhiteboardWordsParams{Terms: terms, Batch: search.Scan})
			if err != nil {
				t.Fatal(err)
			}
			found = len(rows)
			ids := make([]pgtype.UUID, 0, page)
			for _, row := range rows[:min(page, len(rows))] {
				ids = append(ids, row.ID)
			}
			passages, err := q.WhiteboardWordPassages(ctx, sqlc.WhiteboardWordPassagesParams{Terms: terms, Ids: ids})
			if err != nil || len(passages) != len(ids) {
				t.Fatalf("%d passages for %d boards, %v", len(passages), len(ids), err)
			}
		})
		return took, found
	}
	for _, c := range []struct {
		name  string
		terms []string
		page  int
		rows  int
		bound time.Duration
	}{
		{"a word every board holds, a page of 5", []string{"train"}, 5, search.Scan, 200 * time.Millisecond},
		{"a word no board holds", []string{"submarine"}, 5, 0, 200 * time.Millisecond},
		// The search's largest page, measured and not bound: a passage reads a board's 60,000 characters.
		{"a word every board holds, a page of 25", []string{"train"}, 25, search.Scan, 0},
	} {
		best := time.Duration(1 << 62)
		for range 3 {
			took, rows := asked(c.terms, c.page)
			if rows != c.rows {
				t.Fatalf("%s: %d rows, want %d", c.name, rows, c.rows)
			}
			best = min(best, took)
		}
		t.Logf("%s: best of three %v over %d boards of %d notes", c.name, best, boards, notes)
		if c.bound > 0 && best >= c.bound {
			t.Errorf("%s took %v, want under %v", c.name, best, c.bound)
		}
	}
}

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
