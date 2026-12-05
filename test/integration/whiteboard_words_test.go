// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

// everyKindOn is one object of every kind with each member of version 2 it carries set; the card
// names a frame of the board itself and a cell names an entry.
func everyKindOn(board, entry, picture shared.ID) whiteboard.Scene {
	return whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "n1", Kind: whiteboard.KindSticky, Width: 160, Height: 160, Text: "Ship the **beta**", Colour: shared.LabelTokenAmber,
			Rotation: 30, TextSize: 24, TextAlign: whiteboard.AlignCenter},
		{ID: "s1", Kind: whiteboard.KindShape, X: 200, Width: 160, Height: 100, Text: "Decide", Shape: whiteboard.ShapeCylinder,
			StrokeColour: shared.LabelTokenBlue, StrokeWidth: whiteboard.StrokeThick, StrokeStyle: whiteboard.StrokeDotted,
			Fill: whiteboard.FillNone, Rotation: 90, TextSize: 18, TextAlign: whiteboard.AlignRight},
		{ID: "t1", Kind: whiteboard.KindText, Y: 200, Width: 240, Height: 48, Text: "Q3 plan", Rotation: 15, TextSize: 144},
		{ID: "c1", Kind: whiteboard.KindConnector, Text: "yes", From: "n1", To: "s1", FromSide: whiteboard.SideRight,
			ToSide: whiteboard.SideLeft, Route: whiteboard.RouteElbow, Start: whiteboard.HeadCircle, End: whiteboard.HeadTriangle,
			StrokeStyle: whiteboard.StrokeDashed, TextSize: 12},
		{ID: "f1", Kind: whiteboard.KindFrame, X: -40, Y: -80, Width: 800, Height: 560, Text: "Sprint", Colour: shared.LabelTokenTeal,
			StrokeWidth: whiteboard.StrokeMedium, TextSize: 20, Slide: 1},
		{ID: "k1", Kind: whiteboard.KindCard, X: 400, Width: 260, Height: 112,
			Target: reference.Reference{Kind: reference.KindWhiteboard, ID: board, Anchor: "f1"}},
		{ID: "k2", Kind: whiteboard.KindCard, X: 700, Width: 260, Height: 112, Target: reference.Reference{Kind: reference.KindPage, ID: entry}},
		{ID: "p1", Kind: whiteboard.KindStroke, Width: 80, Height: 20, Pen: whiteboard.PenPen, StrokeWidth: whiteboard.StrokeThick,
			Points: []whiteboard.Point{{X: 0, Y: 0}, {X: 80, Y: 5}}},
		{ID: "i1", Kind: whiteboard.KindImage, Y: 400, Width: 320, Height: 180, Text: "Last week", Rotation: 45, Media: picture},
		{ID: "tb1", Kind: whiteboard.KindTable, Y: 700, Width: 480, Height: 120, TextSize: 16, Rows: 2, Cols: 2, NoHead: true,
			ColWidths: []float64{160, 320}, Cells: [][]string{{"Risk", "Owner"}, {"Late retrospective", "[it](hubtask:entry/" + entry.String() + ")"}}},
	}}
}

// UC-CNV-01 checks 15-19 and UC-CNV-02 check 10, against PostgreSQL: a board of every kind is read
// as it was written; a card of one of its own frames is a reference with its anchor, a table's
// cell is read for its links, and the words of the cells are the board's words (migration 0452).
func TestABoardOfEveryKindIsReadAsItWasWritten(t *testing.T) {
	ctx := context.Background()
	hub, board, entry := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	scene := everyKindOn(board, entry, freshID(t))
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		current, err := repo.Find(ctx, board)
		if err != nil {
			return err
		}
		current.Scene = scene
		return repo.Update(ctx, current, current.Version)
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		got, err := repo.Find(ctx, board)
		if err != nil {
			return err
		}
		if !got.Scene.Equal(scene) || got.Scene.Version() != 2 {
			t.Errorf("read back of version %d:\n got %+v\nwant %+v", got.Scene.Version(), got.Scene, scene)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_reference
		WHERE whiteboard_id = $1 AND target_kind = 'WHITEBOARD' AND target_id = $1 AND anchor = 'f1' AND strength = 'CARD'`, board.String()); rows != 1 {
		t.Errorf("%d references to the board's own frame, want its card's one", rows)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_reference
		WHERE whiteboard_id = $1 AND target_kind = 'ENTRY' AND target_id = $2`, board.String(), entry.String()); rows != 1 {
		t.Errorf("%d references to the entry a cell names, want 1", rows)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_reference
		WHERE whiteboard_id = $1 AND target_kind = 'PAGE' AND target_id = $2 AND strength = 'CARD'`, board.String(), entry.String()); rows != 1 {
		t.Errorf("%d references to the page card, want 1", rows)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard WHERE id = $1 AND hub_id = $2
		AND position('Late retrospective' IN search_words) > 0 AND position('Q3 plan' IN search_words) > 0
		AND search_document @@ to_tsquery('simple', 'retro:*')`, board.String(), hub.String()); rows != 1 {
		t.Error("the board's words do not hold its texts and its cells, or are not found by a prefix")
	}
}

// The rule of specification §3.3 for the words' bound: the trigger's bound of distinct words, and
// twice it, measured as a tsvector against PostgreSQL's limit of 1 MB.
func TestTheWordsOfAFullBoardFitTheIndex(t *testing.T) {
	ctx := context.Background()
	for _, bound := range []int{262144, 524288} {
		var words strings.Builder
		for i := 0; words.Len() < bound; i++ {
			words.WriteString("w" + strconv.FormatInt(int64(i), 36) + " ")
		}
		text := words.String()[:bound]
		var size int
		err := adminPool(ctx, t).QueryRow(ctx, `SELECT pg_column_size(to_tsvector('simple', $1::text))`, text).Scan(&size)
		t.Logf("%d characters of distinct words: tsvector of %d bytes, %v", bound, size, err)
		if bound == 262144 && (err != nil || size >= 1<<20) {
			t.Errorf("the trigger's bound of %d characters gives a tsvector of %d bytes (%v), over the 1 MB limit", bound, size, err)
		}
	}
}

// Migration 0453's backfill over boards written before 0452's trigger (specification §3.3): their
// words are empty, the walk is stopped in its second batch as a killed process would stop it, and
// the second run resumes after the last batch committed, fills every board's words and leaves no
// ledger row. The time of the second run is logged per board, boards of 1,000 notes each.
func TestTheWordsBackfillFillsTheBoardsWrittenBefore(t *testing.T) {
	ctx := context.Background()
	pool, dsn := databaseMigratedTo(ctx, t, "whiteboard_words_backfill", 452)
	const boards, notes = 401, 1000
	var scene strings.Builder
	scene.WriteString("[")
	for i := 0; i < notes; i++ {
		if i > 0 {
			scene.WriteString(",")
		}
		fmt.Fprintf(&scene, `{"id":"n%019d","kind":"STICKY","x":12345.6,"y":7890.1,"width":160,"height":160,"text":"Book the train early and ask the team who joins in spring %d","color_token":"amber"}`, i, i)
	}
	scene.WriteString("]")
	if _, err := pool.Exec(ctx, `
		WITH t AS (
		  INSERT INTO tenant (id, slug, display_name) VALUES (gen_random_uuid(), 'words-backfill', 'Words backfill') RETURNING id
		), h AS (
		  INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		  SELECT gen_random_uuid(), t.id, 'HUB', 'Hub', 'a0', gen_random_uuid() FROM t RETURNING id, tenant_id, created_by
		)
		INSERT INTO whiteboard (id, tenant_id, hub_id, title, scene, created_by, created_at, updated_by, updated_at, order_key)
		SELECT gen_random_uuid(), h.tenant_id, h.id, 'Board ' || g, $1::jsonb, h.created_by, now(), h.created_by, now(), 'm' || g
		FROM h, generate_series(1, $2) AS g`, scene.String(), boards); err != nil {
		t.Fatalf("seeding the boards: %v", err)
	}
	// 0452's trigger filled their words already; the backfill is for boards written before it.
	if _, err := pool.Exec(ctx, `UPDATE whiteboard SET search_words = '', search_document = NULL`); err != nil {
		t.Fatal(err)
	}

	var first, last, stop string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM whiteboard ORDER BY id LIMIT 1`).Scan(&first); err != nil {
		t.Fatal(err)
	}
	// The 200th board ends the walk's first batch of 200; the 201st begins its second.
	if err := pool.QueryRow(ctx, `SELECT id::text FROM whiteboard ORDER BY id OFFSET 199 LIMIT 1`).Scan(&last); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id::text FROM whiteboard ORDER BY id OFFSET 200 LIMIT 1`).Scan(&stop); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`CREATE FUNCTION stop_the_walk() RETURNS trigger LANGUAGE plpgsql AS $$
		 BEGIN
		   IF NEW.id = '` + stop + `' THEN RAISE EXCEPTION 'the walk is stopped here'; END IF;
		   RETURN NEW;
		 END $$`,
		`CREATE TRIGGER stop_the_walk BEFORE UPDATE ON whiteboard FOR EACH ROW EXECUTE FUNCTION stop_the_walk()`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("stopping the walk: %v", err)
		}
	}
	if err := dbtest.MigrateTo(ctx, dsn, 453); err == nil {
		t.Fatal("the stopped walk reported success")
	}
	var position string
	if err := pool.QueryRow(ctx, `SELECT position FROM migration_cursor WHERE name = '0453_whiteboard_search_index'`).Scan(&position); err != nil || position != last {
		t.Fatalf("the stopped walk left the position %q (%v), want the first batch's last board %s", position, err, last)
	}
	if done := wordsFilled(ctx, t, pool); done != 200 {
		t.Fatalf("the first batch filled the words of %d boards, want 200", done)
	}

	// What the first run committed is not done again: the first board's words, taken away now,
	// stay away when the walk resumes after the position.
	for _, statement := range []string{
		`DROP TRIGGER stop_the_walk ON whiteboard`,
		`DROP FUNCTION stop_the_walk()`,
		`UPDATE whiteboard SET search_words = '', search_document = NULL WHERE id = '` + first + `'`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}
	began := time.Now()
	if err := dbtest.MigrateTo(ctx, dsn, 453); err != nil {
		t.Fatalf("the second run failed: %v", err)
	}
	took := time.Since(began)
	t.Logf("the second run filled %d boards of %d notes in %v, %v a board, the index included", boards-200, notes, took, took/(boards-200))

	if done := wordsFilled(ctx, t, pool); done != boards-1 {
		t.Errorf("%d of %d boards have their words after the second run, want all but the one taken away", done, boards)
	}
	var found, left int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM whiteboard
		WHERE search_document @@ to_tsquery('simple', 'board:* & train:*')`).Scan(&found); err != nil || found != boards-1 {
		t.Errorf("%d boards are found by their title and their words (%v), want %d", found, err, boards-1)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM migration_cursor`).Scan(&left); err != nil || left != 0 {
		t.Errorf("the finished walk left %d ledger rows (%v)", left, err)
	}
}

// wordsFilled counts the boards whose words are the words of their scene.
func wordsFilled(ctx context.Context, t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM whiteboard
		WHERE search_words <> '' AND search_words = whiteboard_words_of(scene) AND search_document IS NOT NULL`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// escapedReferenceTexts are texts as a person or a file writes them, escaped by the board's
// writer, and the references the board's reader draws in each (specification.md §2.4), as
// reference.Extract reads them (core/domain/model/reference/Reference_test.go holds the first twelve).
func escapedReferenceTexts(a, b shared.ID) []struct {
	text string
	want []string
} {
	return []struct {
		text string
		want []string
	}{
		{"[](hubtask:entry/" + a.String() + ")", []string{"ENTRY/" + a.String() + "#/MENTION"}},
		{"![](hubtask:view/" + b.String() + ")", []string{"VIEW/" + b.String() + "#/EMBED"}},
		{`[\](hubtask:entry/` + a.String() + `)`, nil},
		{`\[](hubtask:entry/` + a.String() + `)`, nil},
		{`\[\](hubtask:entry/` + a.String() + `)`, nil},
		{`\\[](hubtask:entry/` + a.String() + `)`, []string{"ENTRY/" + a.String() + "#/MENTION"}},
		{"[](hubtask:entry/" + a.String() + ")[](hubtask:view/" + b.String() + ")",
			[]string{"ENTRY/" + a.String() + "#/MENTION", "VIEW/" + b.String() + "#/MENTION"}},
		{`[a\]b](hubtask:page/` + a.String() + `#intro)`, []string{"PAGE/" + a.String() + "#intro/MENTION"}},
		{`[x\](hubtask:entry/` + a.String() + `)`, nil},
		{"[a\\\nb](hubtask:entry/" + a.String() + ")", []string{"ENTRY/" + a.String() + "#/MENTION"}},
		{"[a\\\rb](hubtask:entry/" + a.String() + ")", []string{"ENTRY/" + a.String() + "#/MENTION"}},
		{"[a\\\u2028b](hubtask:entry/" + a.String() + ")", []string{"ENTRY/" + a.String() + "#/MENTION"}},
		// A label holds at most reference.MaxLabelLength units; a shorter one inside a longer counts.
		{"[" + strings.Repeat("ä", reference.MaxLabelLength) + "](hubtask:entry/" + a.String() + ")", []string{"ENTRY/" + a.String() + "#/MENTION"}},
		{"[" + strings.Repeat("ä", reference.MaxLabelLength+1) + "](hubtask:entry/" + a.String() + ")", nil},
		{"[" + strings.Repeat(`\]`, reference.MaxLabelLength) + "](hubtask:entry/" + a.String() + ")", []string{"ENTRY/" + a.String() + "#/MENTION"}},
		{strings.Repeat("[", 3*reference.MaxLabelLength) + "](hubtask:entry/" + a.String() + ")", []string{"ENTRY/" + a.String() + "#/MENTION"}},
	}
}

// PostgreSQL's regular expressions are not Go's: the trigger's grammar (migration 0455) finds in
// each of the sixteen texts what reference.Extract finds, and a board and a page holding them keep
// exactly those references.
func TestTheTriggerSkipsAnEscapedReference(t *testing.T) {
	ctx := context.Background()
	admin := adminPool(ctx, t)
	a, b := freshID(t), freshID(t)
	texts := escapedReferenceTexts(a, b)
	for _, tc := range texts {
		var extracted []string
		for _, f := range reference.Extract(tc.text) {
			extracted = append(extracted, string(f.Reference.Kind)+"/"+f.Reference.ID.String()+"#"+f.Reference.Anchor+"/"+string(f.Strength))
		}
		var found []string
		rows, err := admin.Query(ctx, `SELECT target_kind || '/' || target_id || '#' || anchor || '/' || strength
			FROM entry_references_of($1) ORDER BY 1`, tc.text)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var each string
			if err := rows.Scan(&each); err != nil {
				t.Fatal(err)
			}
			found = append(found, each)
		}
		rows.Close()
		if strings.Join(found, " ") != strings.Join(tc.want, " ") || strings.Join(extracted, " ") != strings.Join(tc.want, " ") {
			t.Errorf("%s: the trigger finds %q, reference.Extract %q, want %q", tc.text, found, extracted, tc.want)
		}
	}

	_, board, _ := seedBoard(ctx, t)
	repo := postgres.NewWhiteboardRepository()
	var body []string
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		current, err := repo.Find(ctx, board)
		if err != nil {
			return err
		}
		current.Scene = whiteboard.Scene{}
		for i, tc := range texts {
			current.Scene.Elements = append(current.Scene.Elements, whiteboard.Element{
				ID: "n" + strconv.Itoa(i), Kind: whiteboard.KindSticky, X: float64(200 * i), Width: 160, Height: 160, Text: tc.text,
			})
			body = append(body, tc.text)
		}
		return repo.Update(ctx, current, current.Version)
	}); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, tc := range texts {
		for _, w := range tc.want {
			want[w] = true
		}
	}
	// The board and the page each keep one row per object and anchor, the strongest drawing winning:
	// the entry as a mention, the view as an embed, the page with its anchor.
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_reference WHERE whiteboard_id = $1`, board.String()); rows != 3 {
		t.Errorf("the board keeps %d references, want 3 of %v", rows, want)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_reference WHERE whiteboard_id = $1
		AND ((target_kind = 'ENTRY' AND target_id = $2 AND strength = 'MENTION') OR (target_kind = 'VIEW' AND target_id = $3 AND strength = 'EMBED')
		  OR (target_kind = 'PAGE' AND target_id = $2 AND anchor = 'intro'))`, board.String(), a.String(), b.String()); rows != 3 {
		t.Errorf("the board keeps %d of the references drawn, want 3", rows)
	}

	_, page, _ := seedSpace(ctx, t)
	if _, err := admin.Exec(ctx, `UPDATE page SET body = $1 WHERE id = $2`, strings.Join(body, "\n"), page.String()); err != nil {
		t.Fatal(err)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM page_reference WHERE page_id = $1`, page.String()); rows != 3 {
		t.Errorf("the page keeps %d references, want 3", rows)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM page_reference WHERE page_id = $1
		AND ((target_kind = 'ENTRY' AND target_id = $2 AND strength = 'MENTION') OR (target_kind = 'VIEW' AND target_id = $3 AND strength = 'EMBED')
		  OR (target_kind = 'PAGE' AND target_id = $2 AND anchor = 'intro'))`, page.String(), a.String(), b.String()); rows != 3 {
		t.Errorf("the page keeps %d of the references drawn, want 3", rows)
	}
}
