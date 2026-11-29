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

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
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

// The backfill of migration 0452 measured: the words of boards of 1,000 notes each written anew
// as the migration's UPDATE writes them, the time logged per board.
func TestTheWordsBackfillIsMeasured(t *testing.T) {
	ctx := context.Background()
	hub, _, _ := seedBoard(ctx, t)
	const boards, notes = 200, 1000
	var scene strings.Builder
	scene.WriteString("[")
	for i := 0; i < notes; i++ {
		if i > 0 {
			scene.WriteString(",")
		}
		fmt.Fprintf(&scene, `{"id":"n%019d","kind":"STICKY","x":12345.6,"y":7890.1,"width":160,"height":160,"text":"Book the train early and ask the team who joins in spring %d","color_token":"amber"}`, i, i)
	}
	scene.WriteString("]")
	pool := adminPool(ctx, t)
	if _, err := pool.Exec(ctx, `INSERT INTO whiteboard (id, tenant_id, hub_id, title, scene, created_by, created_at, updated_by, updated_at, order_key)
		SELECT gen_random_uuid(), $1, $2, 'Measured ' || g, $3::jsonb, $4, now(), $4, now(), 'm' || g FROM generate_series(1, $5) AS g`,
		tenantA.String(), hub.String(), scene.String(), authorA.String(), boards); err != nil {
		t.Fatalf("seeding the boards: %v", err)
	}
	began := time.Now()
	if _, err := pool.Exec(ctx, `UPDATE whiteboard SET
		search_words = whiteboard_words_of(scene),
		search_document = setweight(to_tsvector('simple', title), 'A') || setweight(to_tsvector('simple', whiteboard_words_of(scene)), 'B')
		WHERE hub_id = $1`, hub.String()); err != nil {
		t.Fatal(err)
	}
	took := time.Since(began)
	t.Logf("the backfill of %d boards of %d notes took %v, %v a board", boards, notes, took, took/boards)
}
