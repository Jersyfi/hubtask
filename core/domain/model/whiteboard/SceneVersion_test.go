// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard_test

import (
	"math"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

const pageID = shared.ID("0190a000-0000-7000-8000-000000000004")

// asWritten keeps words as they were written, so that bytes outside ASCII reach the rules.
type asWritten struct{}

func (asWritten) NFC(s string) string  { return s }
func (asWritten) NFKC(s string) string { return s }

func table(id string, rows, cols int) whiteboard.Element {
	cells := make([][]string, rows)
	for r := range cells {
		cells[r] = make([]string, cols)
	}
	return whiteboard.Element{ID: id, Kind: whiteboard.KindTable, Width: 480, Height: 120, Rows: rows, Cols: cols, Cells: cells}
}

// everyKind is one object of each kind with every member of version 2 it carries set to a value
// that is not its default (specification §2.8).
func everyKind() []whiteboard.Element {
	grid := table("tb1", 2, 2)
	grid.Cells = [][]string{{"Risk", "Owner"}, {"Late API", "**Ana**"}}
	grid.ColWidths, grid.NoHead, grid.TextSize, grid.TextAlign, grid.Colour = []float64{160, 320}, true, 18, whiteboard.AlignRight, "slate"
	return []whiteboard.Element{
		{ID: "n1", Kind: whiteboard.KindSticky, Width: 160, Height: 160, Text: "Ship the **beta**", Colour: "amber",
			Rotation: 30, TextSize: 24, TextAlign: whiteboard.AlignCenter},
		{ID: "s1", Kind: whiteboard.KindShape, X: 200, Width: 160, Height: 100, Text: "Decide", Shape: whiteboard.ShapeCylinder,
			StrokeColour: "blue", StrokeWidth: whiteboard.StrokeThick, StrokeStyle: whiteboard.StrokeDotted, Fill: whiteboard.FillNone,
			Rotation: 90, TextSize: 18, TextAlign: whiteboard.AlignRight},
		{ID: "t1", Kind: whiteboard.KindText, Y: 200, Width: 240, Height: 48, Text: "Q3 plan", Rotation: 15, TextSize: 24,
			TextAlign: whiteboard.AlignRight},
		{ID: "c1", Kind: whiteboard.KindConnector, Text: "yes", From: "n1", To: "s1", FromSide: whiteboard.SideRight,
			ToSide: whiteboard.SideLeft, Route: whiteboard.RouteElbow, Start: whiteboard.HeadCircle, End: whiteboard.HeadTriangle,
			StrokeWidth: whiteboard.StrokeThin, StrokeStyle: whiteboard.StrokeDashed, TextSize: 12},
		{ID: "f1", Kind: whiteboard.KindFrame, X: -40, Y: -80, Width: 800, Height: 560, Text: "Sprint", Colour: "teal",
			StrokeWidth: whiteboard.StrokeMedium, StrokeStyle: whiteboard.StrokeDashed, TextSize: 20, Slide: 1},
		{ID: "k1", Kind: whiteboard.KindCard, X: 400, Width: 260, Height: 112,
			Target: reference.Reference{Kind: reference.KindWhiteboard, ID: boardID, Anchor: "f1"}},
		{ID: "k2", Kind: whiteboard.KindCard, X: 700, Width: 260, Height: 112, Target: reference.Reference{Kind: reference.KindPage, ID: pageID}},
		{ID: "p1", Kind: whiteboard.KindStroke, X: 10, Y: 300, Width: 80, Height: 20, Colour: "red", Pen: whiteboard.PenPen,
			StrokeWidth: whiteboard.StrokeThick, StrokeStyle: whiteboard.StrokeDotted, Points: []whiteboard.Point{{X: 0, Y: 0}, {X: 80, Y: 5}}},
		{ID: "i1", Kind: whiteboard.KindImage, X: 300, Y: 400, Width: 320, Height: 180, Text: "Last week", Rotation: 45,
			Media: shared.ID("0190a000-0000-7000-8000-000000000005")},
		grid,
	}
}

// UC-CNV-01 checks 15-19: every member of version 2 a kind carries is kept as it was sent.
func TestCheckSceneKeepsEveryVersionTwoMember(t *testing.T) {
	sent := everyKind()
	scene, err := whiteboard.CheckScene(whiteboard.Scene{Elements: sent}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, element := range scene.Elements {
		if !element.Equal(sent[i]) {
			t.Errorf("%s changed:\n got %+v\nwant %+v", sent[i].ID, element, sent[i])
		}
	}
	if scene.Version() != 2 {
		t.Fatalf("version = %d, want 2", scene.Version())
	}
}

// One row per code of specification §2.7, each at its member's path.
func TestCheckSceneRefusesEachBadVersionTwoMember(t *testing.T) {
	note := func(change func(*whiteboard.Element)) []whiteboard.Element {
		e := sticky("a")
		change(&e)
		return []whiteboard.Element{e}
	}
	shape := func(change func(*whiteboard.Element)) []whiteboard.Element {
		e := whiteboard.Element{ID: "s", Kind: whiteboard.KindShape, Width: 80, Height: 80}
		change(&e)
		return []whiteboard.Element{e}
	}
	connector := func(change func(*whiteboard.Element)) []whiteboard.Element {
		e := whiteboard.Element{ID: "l", Kind: whiteboard.KindConnector, From: "a"}
		change(&e)
		return []whiteboard.Element{sticky("a"), e}
	}
	grid := func(change func(*whiteboard.Element)) []whiteboard.Element {
		e := table("t", 2, 3)
		change(&e)
		return []whiteboard.Element{e}
	}
	cases := []struct {
		name     string
		elements []whiteboard.Element
		code     string
		path     string
		params   map[string]string
	}{
		{"a rotation of a full turn", note(func(e *whiteboard.Element) { e.Rotation = 360 }), "whiteboards.element_rotation_invalid", "/elements/0/rotation", nil},
		{"a negative rotation", note(func(e *whiteboard.Element) { e.Rotation = -1 }), "whiteboards.element_rotation_invalid", "/elements/0/rotation", nil},
		{"a rotation that is not a number", note(func(e *whiteboard.Element) { e.Rotation = math.NaN() }), "whiteboards.element_rotation_invalid", "/elements/0/rotation", nil},
		{"a text below the smallest size", note(func(e *whiteboard.Element) { e.TextSize = 11 }), "whiteboards.element_text_size_invalid", "/elements/0/text_size",
			map[string]string{"minimum": "12", "maximum": "144"}},
		{"a text above the largest size", note(func(e *whiteboard.Element) { e.TextSize = 145 }), "whiteboards.element_text_size_invalid", "/elements/0/text_size", nil},
		{"an unknown alignment", note(func(e *whiteboard.Element) { e.TextAlign = "JUSTIFY" }), "whiteboards.element_align_unknown", "/elements/0/text_align", nil},
		{"an unknown line width", shape(func(e *whiteboard.Element) { e.StrokeWidth = "HAIRLINE" }), "whiteboards.element_stroke_unknown", "/elements/0/stroke_width", nil},
		{"an unknown line style", shape(func(e *whiteboard.Element) { e.StrokeStyle = "WAVY" }), "whiteboards.element_stroke_unknown", "/elements/0/stroke_style", nil},
		{"an outline colour that is no label token", shape(func(e *whiteboard.Element) { e.StrokeColour = "#000" }), "whiteboards.element_colour_unknown", "/elements/0/stroke_token", nil},
		{"an unknown fill", shape(func(e *whiteboard.Element) { e.Fill = "HATCHED" }), "whiteboards.element_fill_unknown", "/elements/0/fill", nil},
		{"an unknown outline", shape(func(e *whiteboard.Element) { e.Shape = "HEART" }), "whiteboards.element_shape_unknown", "/elements/0/shape", nil},
		{"an unknown head", connector(func(e *whiteboard.Element) { e.End = "SQUARE" }), "whiteboards.connector_head_unknown", "/elements/1", nil},
		{"an unknown side", connector(func(e *whiteboard.Element) { e.FromSide = "MIDDLE" }), "whiteboards.connector_side_unknown", "/elements/1/from_side", nil},
		{"a table of no row", grid(func(e *whiteboard.Element) { e.Rows, e.Cells = 0, nil }), "whiteboards.table_shape_invalid", "/elements/0/rows",
			map[string]string{"max_rows": "100", "max_cols": "20"}},
		{"a table of 101 rows", []whiteboard.Element{table("t", 101, 1)}, "whiteboards.table_shape_invalid", "/elements/0/rows", nil},
		{"a table of no column", grid(func(e *whiteboard.Element) { e.Cols = 0 }), "whiteboards.table_shape_invalid", "/elements/0/cols", nil},
		{"a table of 21 columns", []whiteboard.Element{table("t", 1, 21)}, "whiteboards.table_shape_invalid", "/elements/0/cols", nil},
		{"a table missing a row of cells", grid(func(e *whiteboard.Element) { e.Cells = e.Cells[:1] }), "whiteboards.table_shape_invalid", "/elements/0/cells", nil},
		{"a row of cells too short", grid(func(e *whiteboard.Element) { e.Cells[1] = e.Cells[1][:2] }), "whiteboards.table_shape_invalid", "/elements/0/cells", nil},
		{"column widths for another table", grid(func(e *whiteboard.Element) { e.ColWidths = []float64{100, 100} }), "whiteboards.table_shape_invalid", "/elements/0/col_widths", nil},
		{"a column too narrow", grid(func(e *whiteboard.Element) { e.ColWidths = []float64{100, 23, 100} }), "whiteboards.table_shape_invalid", "/elements/0/col_widths", nil},
		{"a cell of too many words", grid(func(e *whiteboard.Element) { e.Cells[1][2] = strings.Repeat("x", 2001) }), "whiteboards.table_cell_too_long", "/elements/0/cells",
			map[string]string{"maximum": "2000", "row": "2", "col": "3"}},
		{"a cell holding a NUL", grid(func(e *whiteboard.Element) { e.Cells[0][1] = "a\x00b" }), "whiteboards.table_cell_malformed", "/elements/0/cells",
			map[string]string{"row": "1", "col": "2"}},
		{"a cell that is no UTF-8", grid(func(e *whiteboard.Element) { e.Cells[0][0] = "\xff" }), "whiteboards.table_cell_malformed", "/elements/0/cells", nil},
		{"a slide of zero is absent, a negative one refused", []whiteboard.Element{{ID: "f", Kind: whiteboard.KindFrame, Width: 10, Height: 10, Slide: -1}},
			"whiteboards.frame_slide_invalid", "/elements/0/slide", nil},
		{"a slide past the board's objects", []whiteboard.Element{{ID: "f", Kind: whiteboard.KindFrame, Width: 10, Height: 10, Slide: 5001}},
			"whiteboards.frame_slide_invalid", "/elements/0/slide", nil},
		{"a card of a hub", []whiteboard.Element{{ID: "c", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindHub, ID: entryID}}},
			"whiteboards.card_target_unsupported", "/elements/0/target", nil},
		{"a frame's anchor not shaped as an identifier", []whiteboard.Element{{ID: "c", Kind: whiteboard.KindCard,
			Target: reference.Reference{Kind: reference.KindWhiteboard, ID: boardID, Anchor: "a frame"}}}, "whiteboards.card_anchor_malformed", "/elements/0/target/anchor", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := whiteboard.CheckScene(whiteboard.Scene{Elements: tc.elements}, asWritten{})
			coded := shared.AsError(err)
			if coded == nil || coded.DetailCode != tc.code {
				t.Fatalf("answered %v, want %s", err, tc.code)
			}
			if len(coded.Fields) != 1 || coded.Fields[0].Path != tc.path {
				t.Errorf("fields = %+v, want the path %s", coded.Fields, tc.path)
			}
			for key, want := range tc.params {
				if coded.Params[key] != want {
					t.Errorf("param %s = %q, want %q", key, coded.Params[key], want)
				}
			}
		})
	}
}

// A member a kind does not carry is cleared, and a member equal to its kind's default is written
// as absent, so the stored form leaves it out.
func TestCheckSceneClearsWhatAKindDoesNotCarry(t *testing.T) {
	scene, err := whiteboard.CheckScene(whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "a", Kind: whiteboard.KindSticky, Width: 10, Height: 10, StrokeColour: "blue", StrokeWidth: whiteboard.StrokeThick,
			Fill: whiteboard.FillNone, FromSide: whiteboard.SideTop, Rows: 2, Cols: 2, Cells: [][]string{{"a", "b"}}, Slide: 3,
			TextSize: 14, TextAlign: whiteboard.AlignLeft},
		{ID: "l", Kind: whiteboard.KindConnector, To: "a", FromSide: whiteboard.SideTop, ToSide: whiteboard.SideBottom, Rotation: 90,
			TextAlign: whiteboard.AlignRight, StrokeWidth: whiteboard.StrokeMedium, StrokeStyle: whiteboard.StrokeSolid},
		{ID: "s", Kind: whiteboard.KindShape, Width: 10, Height: 10, Fill: whiteboard.FillSolid, TextAlign: whiteboard.AlignCenter,
			StrokeWidth: whiteboard.StrokeThin},
		{ID: "k", Kind: whiteboard.KindCard, Rotation: 10, TextSize: 20,
			Target: reference.Reference{Kind: reference.KindEntry, ID: entryID, Anchor: "f1"}},
		{ID: "i", Kind: whiteboard.KindImage, Width: 10, Height: 10, Media: pageID, TextSize: 24, StrokeStyle: whiteboard.StrokeDashed},
		{ID: "t", Kind: whiteboard.KindTable, Width: 100, Height: 40, Rows: 1, Cols: 1, Cells: [][]string{{"x"}}, Text: "stray",
			Rotation: 10, Slide: 2, CoveredBy: pageID},
		{ID: "n", Kind: whiteboard.KindSticky, Width: 10, Height: 10, CoveredBy: pageID},
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	a, l, s, k, i, tb := scene.Elements[0], scene.Elements[1], scene.Elements[2], scene.Elements[3], scene.Elements[4], scene.Elements[5]
	if a.StrokeColour != "" || a.StrokeWidth != "" || a.Fill != "" || a.FromSide != "" || a.Rows != 0 || a.Cells != nil ||
		a.Slide != 0 || a.TextSize != 0 || a.TextAlign != "" {
		t.Errorf("a sticky note kept what it does not carry or a default: %+v", a)
	}
	if l.FromSide != "" || l.ToSide != whiteboard.SideBottom || l.Rotation != 0 || l.TextAlign != "" || l.StrokeWidth != "" || l.StrokeStyle != "" {
		t.Errorf("a connector kept a free end's side, a rotation, an alignment or a default: %+v", l)
	}
	if s.Fill != "" || s.TextAlign != "" || s.StrokeWidth != "" {
		t.Errorf("a shape kept its defaults as values: %+v", s)
	}
	if k.Rotation != 0 || k.TextSize != 0 || k.Target.Anchor != "" {
		t.Errorf("a card of an entry kept a rotation, a size or an anchor: %+v", k)
	}
	if i.TextSize != 0 || i.StrokeStyle != "" {
		t.Errorf("a picture kept a text size or a line: %+v", i)
	}
	if tb.Text != "" || tb.Rotation != 0 || tb.Slide != 0 || tb.CoveredBy != "" {
		t.Errorf("a table kept a text, a rotation, a slide or a cover: %+v", tb)
	}
	if n := scene.Elements[6]; n.CoveredBy != pageID {
		t.Errorf("a sticky note lost its cover: %+v", n)
	}
}

// The version is derived from what the scene holds, not kept: one object of version 2 makes it 2,
// and removing it, or setting its member back to the default, makes it 1 again.
func TestASceneKnowsItsVersion(t *testing.T) {
	first := []whiteboard.Element{
		sticky("a"), {ID: "s", Kind: whiteboard.KindShape, Shape: whiteboard.ShapeTriangle},
		{ID: "l", Kind: whiteboard.KindConnector, Start: whiteboard.HeadArrow, End: whiteboard.HeadNone},
		{ID: "k", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindEntry, ID: entryID}},
		{ID: "f", Kind: whiteboard.KindFrame, TextSize: 14, StrokeWidth: whiteboard.StrokeThin, StrokeStyle: whiteboard.StrokeSolid},
		{ID: "p", Kind: whiteboard.KindStroke, StrokeWidth: whiteboard.StrokeMedium},
		{ID: "x", Kind: whiteboard.KindShape, Fill: whiteboard.FillSolid, TextAlign: whiteboard.AlignCenter},
	}
	if got := (whiteboard.Scene{Elements: first}).Version(); got != 1 {
		t.Fatalf("a scene of version 1 answers %d", got)
	}
	if got := (whiteboard.Scene{}).Version(); got != 1 {
		t.Fatalf("an empty scene answers %d", got)
	}
	for _, tc := range []struct {
		name   string
		object whiteboard.Element
	}{
		{"a table", table("t", 1, 1)},
		{"an outline of version 2", whiteboard.Element{ID: "v", Kind: whiteboard.KindShape, Shape: whiteboard.ShapeStar}},
		{"a head of version 2", whiteboard.Element{ID: "v", Kind: whiteboard.KindConnector, End: whiteboard.HeadBar}},
		{"a card of a page", whiteboard.Element{ID: "v", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindPage, ID: pageID}}},
		{"a card of a board's frame", whiteboard.Element{ID: "v", Kind: whiteboard.KindCard,
			Target: reference.Reference{Kind: reference.KindWhiteboard, ID: boardID, Anchor: "f"}}},
		{"an outline colour", whiteboard.Element{ID: "v", Kind: whiteboard.KindShape, StrokeColour: "blue"}},
		{"a line width", whiteboard.Element{ID: "v", Kind: whiteboard.KindFrame, StrokeWidth: whiteboard.StrokeThick}},
		{"a line style", whiteboard.Element{ID: "v", Kind: whiteboard.KindStroke, StrokeStyle: whiteboard.StrokeDotted}},
		{"no fill", whiteboard.Element{ID: "v", Kind: whiteboard.KindShape, Fill: whiteboard.FillNone}},
		{"a rotation", whiteboard.Element{ID: "v", Kind: whiteboard.KindText, Rotation: 15}},
		{"a text size", whiteboard.Element{ID: "v", Kind: whiteboard.KindSticky, TextSize: 24}},
		{"an alignment", whiteboard.Element{ID: "v", Kind: whiteboard.KindSticky, TextAlign: whiteboard.AlignRight}},
		{"a side", whiteboard.Element{ID: "v", Kind: whiteboard.KindConnector, From: "a", FromSide: whiteboard.SideTop}},
		{"a slide", whiteboard.Element{ID: "v", Kind: whiteboard.KindFrame, Slide: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scene := whiteboard.Scene{Elements: append(append([]whiteboard.Element{}, first...), tc.object)}
			if got := scene.Version(); got != 2 {
				t.Errorf("version = %d, want 2", got)
			}
			scene.Elements = scene.Elements[:len(first)]
			if got := scene.Version(); got != 1 {
				t.Errorf("without it, version = %d, want 1", got)
			}
		})
	}
}

// UC-CNV-02 check 10: a card of a page, of a board and of one of a board's frames is kept, and
// is a reference with its anchor; a card of the board's own frame points at it, the board itself
// without a frame does not.
func TestACardOfAPageOrABoardIsKept(t *testing.T) {
	cards := []whiteboard.Element{
		{ID: "p", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindPage, ID: pageID}},
		{ID: "b", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindWhiteboard, ID: entryID}},
		{ID: "f", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindWhiteboard, ID: boardID, Anchor: "frame-1"}},
		{ID: "s", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindWhiteboard, ID: boardID}},
	}
	scene, err := whiteboard.CheckScene(whiteboard.Scene{Elements: cards}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, card := range scene.Elements {
		if card.Target != cards[i].Target {
			t.Errorf("card %s draws %+v, want %+v", card.ID, card.Target, cards[i].Target)
		}
	}
	found := scene.References(boardID)
	if len(found) != 3 || found[2].Reference.Anchor != "frame-1" || found[2].Strength != reference.Card {
		t.Fatalf("references = %+v, want the page, the other board and this board's frame", found)
	}
	if len(scene.Cards()) != 0 {
		t.Fatalf("cards of entries = %v, want none", scene.Cards())
	}
}

// A table's cells are words: their references are found as an object's text's are.
func TestATablesCellsArePointedAtAsWords(t *testing.T) {
	grid := table("t", 1, 2)
	grid.Cells[0][1] = "see [it](hubtask:entry/" + entryID.String() + ")"
	found := whiteboard.Scene{Elements: []whiteboard.Element{grid}}.References(boardID)
	if len(found) != 1 || found[0].Reference.ID != entryID {
		t.Fatalf("references = %+v, want the entry a cell names", found)
	}
}
