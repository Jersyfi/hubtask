// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

const (
	entryID = shared.ID("0190a000-0000-7000-8000-000000000001")
	boardID = shared.ID("0190a000-0000-7000-8000-000000000002")
)

func sticky(id string) whiteboard.Element {
	return whiteboard.Element{ID: id, Kind: whiteboard.KindSticky, X: 10, Y: 10, Width: 160, Height: 160, Text: "Idea"}
}

func stroke(id string, points ...whiteboard.Point) whiteboard.Element {
	return whiteboard.Element{ID: id, Kind: whiteboard.KindStroke, Pen: whiteboard.PenHighlighter, Width: 40, Height: 20, Points: points}
}

func detail(err error) string {
	var e *shared.Error
	if errors.As(err, &e) {
		return e.DetailCode
	}
	return ""
}

func TestCheckSceneJudgesEveryObject(t *testing.T) {
	card := whiteboard.Element{ID: "c", Kind: whiteboard.KindCard, Width: 240, Height: 120,
		Target: reference.Reference{Kind: reference.KindEntry, ID: entryID}}
	cases := []struct {
		name     string
		elements []whiteboard.Element
		want     string
	}{
		{"a sticky note, a shape, a connector between them, a frame and a card", []whiteboard.Element{
			sticky("a"), {ID: "b", Kind: whiteboard.KindShape, Shape: whiteboard.ShapeDiamond, Width: 80, Height: 80},
			{ID: "l", Kind: whiteboard.KindConnector, From: "a", To: "b", Route: whiteboard.RouteElbow},
			{ID: "f", Kind: whiteboard.KindFrame, Width: 1000, Height: 800, Text: "Start"}, card,
		}, ""},
		{"a free connector runs backwards", []whiteboard.Element{{ID: "l", Kind: whiteboard.KindConnector, Width: -40, Height: -10}}, ""},
		{"an identifier not shaped as an anchor", []whiteboard.Element{sticky("a b")}, "whiteboards.element_id_malformed"},
		{"two objects of one identifier", []whiteboard.Element{sticky("a"), sticky("a")}, "whiteboards.element_id_duplicate"},
		{"an unknown kind", []whiteboard.Element{{ID: "a", Kind: "PEN"}}, "whiteboards.element_kind_unknown"},
		{"an unknown outline", []whiteboard.Element{{ID: "a", Kind: whiteboard.KindShape, Shape: "BLOB"}}, "whiteboards.element_shape_unknown"},
		{"a position beyond the board", []whiteboard.Element{{ID: "a", Kind: whiteboard.KindText, X: 2e6}}, "whiteboards.element_out_of_bounds"},
		{"not a number", []whiteboard.Element{{ID: "a", Kind: whiteboard.KindText, Y: math.NaN()}}, "whiteboards.element_out_of_bounds"},
		{"a sticky note of negative width", []whiteboard.Element{{ID: "a", Kind: whiteboard.KindSticky, Width: -1}}, "whiteboards.element_size_invalid"},
		{"a colour that is no label token", []whiteboard.Element{{ID: "a", Kind: whiteboard.KindSticky, Colour: "#ff0000"}}, "whiteboards.element_colour_unknown"},
		{"too many words", []whiteboard.Element{{ID: "a", Kind: whiteboard.KindSticky, Text: strings.Repeat("x", 2001)}}, "whiteboards.element_text_too_long"},
		{"a connector to nothing on the board", []whiteboard.Element{sticky("a"), {ID: "l", Kind: whiteboard.KindConnector, From: "a", To: "z"}}, "whiteboards.connector_end_unknown"},
		{"a connector to a connector", []whiteboard.Element{
			sticky("a"), {ID: "l", Kind: whiteboard.KindConnector, From: "a"}, {ID: "m", Kind: whiteboard.KindConnector, From: "l"},
		}, "whiteboards.connector_end_unknown"},
		{"an unknown route", []whiteboard.Element{{ID: "l", Kind: whiteboard.KindConnector, Route: "ZIGZAG"}}, "whiteboards.connector_route_unknown"},
		{"a card of a hub", []whiteboard.Element{{ID: "c", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindHub, ID: entryID}}}, "whiteboards.card_target_unsupported"},
		{"a card of no entry", []whiteboard.Element{{ID: "c", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindEntry}}}, "whiteboards.card_target_malformed"},
		{"a stroke with the highlighter", []whiteboard.Element{stroke("s", whiteboard.Point{X: 0, Y: 0}, whiteboard.Point{X: 40, Y: 20})}, ""},
		{"a stroke of no point", []whiteboard.Element{{ID: "s", Kind: whiteboard.KindStroke, Width: 10, Height: 10}}, "whiteboards.stroke_points_invalid"},
		{"a stroke's point outside its box", []whiteboard.Element{stroke("s", whiteboard.Point{X: 41, Y: 0})}, "whiteboards.stroke_points_invalid"},
		{"a stroke of too many points", []whiteboard.Element{stroke("s", make([]whiteboard.Point, whiteboard.MaxStrokePoints+1)...)}, "whiteboards.stroke_points_invalid"},
		{"an unknown pen", []whiteboard.Element{{ID: "s", Kind: whiteboard.KindStroke, Pen: "CRAYON", Points: []whiteboard.Point{{}}}}, "whiteboards.stroke_pen_unknown"},
		{"a web link", []whiteboard.Element{{ID: "w", Kind: whiteboard.KindLink, Width: 240, Height: 80, URL: "https://example.org/a?b=c"}}, ""},
		{"a link to a script", []whiteboard.Element{{ID: "w", Kind: whiteboard.KindLink, URL: "javascript:alert(1)"}}, "whiteboards.link_url_invalid"},
		{"a link without a host", []whiteboard.Element{{ID: "w", Kind: whiteboard.KindLink, URL: "https:///x"}}, "whiteboards.link_url_invalid"},
		{"a group's name not shaped as an identifier", []whiteboard.Element{{ID: "a", Kind: whiteboard.KindSticky, Group: "a b"}}, "whiteboards.element_group_malformed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := whiteboard.CheckScene(whiteboard.Scene{Elements: tc.elements}, nil)
			if got := detail(err); got != tc.want {
				t.Fatalf("detail = %q, want %q (err %v)", got, tc.want, err)
			}
		})
	}
}

func TestCheckSceneBoundsTheBoard(t *testing.T) {
	elements := make([]whiteboard.Element, whiteboard.MaxElements+1)
	for i := range elements {
		elements[i] = whiteboard.Element{ID: "e" + strings.Repeat("x", i%3) + string(rune('a'+i%26)) + itoa(i), Kind: whiteboard.KindText}
	}
	if _, err := whiteboard.CheckScene(whiteboard.Scene{Elements: elements}, nil); detail(err) != "whiteboards.too_many_elements" {
		t.Fatalf("err = %v, want too_many_elements", err)
	}
	if _, err := whiteboard.CheckScene(whiteboard.Scene{Elements: elements[:whiteboard.MaxElements]}, nil); err != nil {
		t.Fatalf("a full board is refused: %v", err)
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var digits []byte
	for ; i > 0; i /= 10 {
		digits = append([]byte{byte('0' + i%10)}, digits...)
	}
	return string(digits)
}

func TestCheckSceneKeepsOnlyWhatAKindDraws(t *testing.T) {
	scene, err := whiteboard.CheckScene(whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "a", Kind: whiteboard.KindSticky, Shape: whiteboard.ShapeDiamond, Route: whiteboard.RouteCurved, From: "b",
			Target: reference.Reference{Kind: reference.KindEntry, ID: entryID}},
		{ID: "b", Kind: whiteboard.KindShape},
		{ID: "l", Kind: whiteboard.KindConnector, From: "a", To: "b"},
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	a, b, l := scene.Elements[0], scene.Elements[1], scene.Elements[2]
	if a.Shape != "" || a.Route != "" || a.From != "" || a.Target != (reference.Reference{}) {
		t.Fatalf("a sticky note kept another kind's members: %+v", a)
	}
	if b.Shape != whiteboard.ShapeRectangle {
		t.Fatalf("a shape without an outline is %q, want a rectangle", b.Shape)
	}
	if l.Route != whiteboard.RouteStraight || l.Start != whiteboard.HeadNone || l.End != whiteboard.HeadArrow {
		t.Fatalf("a connector's defaults: %+v", l)
	}
	drawn, err := whiteboard.CheckScene(whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "s", Kind: whiteboard.KindStroke, Width: 10, Height: 10, Text: "x", URL: "https://example.org", Points: []whiteboard.Point{{X: 1, Y: 1}}},
		{ID: "w", Kind: whiteboard.KindLink, URL: "https://example.org", Pen: whiteboard.PenPen, Points: []whiteboard.Point{{}}, Group: "g1"},
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	s, w := drawn.Elements[0], drawn.Elements[1]
	if s.Pen != whiteboard.PenPen || s.Text != "" || s.URL != "" {
		t.Fatalf("a stroke kept another kind's members or lost its pen: %+v", s)
	}
	if w.Pen != "" || w.Points != nil || w.Group != "g1" {
		t.Fatalf("a link kept a stroke's members or lost its group: %+v", w)
	}
	if !drawn.Equal(drawn) || drawn.Equal(whiteboard.Scene{Elements: []whiteboard.Element{s, s}}) {
		t.Fatal("scenes compare wrongly")
	}
}

func TestReferencesNameCardsAndLinksOnce(t *testing.T) {
	other := shared.ID("0190a000-0000-7000-8000-000000000003")
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "s", Kind: whiteboard.KindSticky, Text: "see [it](hubtask:entry/" + entryID.String() + ") and [page](hubtask:page/" + other.String() + ")"},
		{ID: "c", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindEntry, ID: entryID}},
		{ID: "t", Kind: whiteboard.KindText, Text: "[me](hubtask:whiteboard/" + boardID.String() + ")"},
	}}
	found := scene.References(boardID)
	if len(found) != 2 {
		t.Fatalf("found %d references, want the entry and the page: %+v", len(found), found)
	}
	if found[0].Reference.ID != entryID || found[0].Strength != reference.Card {
		t.Fatalf("the entry is drawn as %+v, want its card", found[0])
	}
	if found[1].Reference.Kind != reference.KindPage || found[1].Strength != reference.Mention {
		t.Fatalf("the page is %+v, want a mention", found[1])
	}
	if cards := scene.Cards(); len(cards) != 1 || cards[0] != entryID {
		t.Fatalf("cards = %v", cards)
	}
	trashed := time.Now()
	if refs := (whiteboard.Board{ID: boardID, Scene: scene, DeletedAt: &trashed}).References(); refs != nil {
		t.Fatalf("a trashed board points at %v", refs)
	}
}

func TestWithinAFrame(t *testing.T) {
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "f", Kind: whiteboard.KindFrame, X: 0, Y: 0, Width: 500, Height: 500},
		{ID: "in", Kind: whiteboard.KindSticky, X: 10, Y: 10, Width: 100, Height: 100},
		{ID: "out", Kind: whiteboard.KindSticky, X: 600, Y: 10, Width: 100, Height: 100},
		{ID: "edge", Kind: whiteboard.KindSticky, X: 450, Y: 10, Width: 100, Height: 100},
		{ID: "l1", Kind: whiteboard.KindConnector, From: "in", To: "f"},
		{ID: "l2", Kind: whiteboard.KindConnector, From: "in", To: "out"},
	}}
	frame, ok := scene.Frame("f")
	if !ok {
		t.Fatal("the frame is not found")
	}
	if _, ok := scene.Frame("in"); ok {
		t.Fatal("a sticky note is found as a frame")
	}
	var ids []string
	for _, element := range scene.Within(frame).Elements {
		ids = append(ids, element.ID)
	}
	if strings.Join(ids, ",") != "f,in,l1" {
		t.Fatalf("within the frame: %v", ids)
	}
}

// A connector with a free end is within a frame when that end's point is: an arrow drawn inside a
// frame is exported with it, one running out of it is not.
func TestAFreeArrowInsideAFrameIsWithinIt(t *testing.T) {
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "f", Kind: whiteboard.KindFrame, X: 0, Y: 0, Width: 500, Height: 500},
		{ID: "in", Kind: whiteboard.KindSticky, X: 10, Y: 10, Width: 100, Height: 100},
		{ID: "free", Kind: whiteboard.KindConnector, X: 50, Y: 300, Width: 200, Height: -100},
		{ID: "half", Kind: whiteboard.KindConnector, From: "in", X: 0, Y: 0, Width: 400, Height: 400},
		{ID: "away", Kind: whiteboard.KindConnector, X: 50, Y: 300, Width: 600, Height: 0},
		{ID: "outward", Kind: whiteboard.KindConnector, From: "in", X: 0, Y: 0, Width: 900, Height: 0},
	}}
	frame, _ := scene.Frame("f")
	var ids []string
	for _, element := range scene.Within(frame).Elements {
		ids = append(ids, element.ID)
	}
	if strings.Join(ids, ",") != "f,in,free,half" {
		t.Fatalf("within the frame: %v", ids)
	}
}

// UC-CNV-12 check 1: objects leaving the board for a template leave out what private mode covers
// for the person who saves, with the connectors tied to it; their own covered objects go along
// with their words; no cover is kept; the board's own scene is not changed.
func TestUncoveredLeavesOutWhatIsCoveredForTheViewer(t *testing.T) {
	const anna, bert, carl = shared.ID("0190a000-0000-7000-8000-0000000000a1"), shared.ID("0190a000-0000-7000-8000-0000000000b1"), shared.ID("0190a000-0000-7000-8000-0000000000c1")
	covered := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "open", Kind: whiteboard.KindSticky, Text: "Open"},
		{ID: "mine", Kind: whiteboard.KindSticky, Text: "Anna's", CoveredBy: anna},
		{ID: "his", Kind: whiteboard.KindSticky, Text: "Bert's", CoveredBy: bert},
		{ID: "tie", Kind: whiteboard.KindConnector, From: "open", To: "his"},
		{ID: "keep", Kind: whiteboard.KindConnector, From: "open", To: "mine"},
	}}
	plain := whiteboard.Scene{Elements: []whiteboard.Element{sticky("a"), sticky("b")}}
	cases := []struct {
		name   string
		scene  whiteboard.Scene
		viewer shared.ID
		want   string
		away   int
	}{
		{"the saver keeps their own and drops another's with its connector", covered, anna, "open,mine,keep", 1},
		{"the other maker keeps theirs", covered, bert, "open,his,tie", 1},
		{"a third person keeps no covered object", covered, carl, "open", 2},
		{"a scene without covers is kept whole", plain, anna, "a,b", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, away := tc.scene.Uncovered(tc.viewer)
			var ids []string
			for _, element := range got.Elements {
				ids = append(ids, element.ID)
				if !element.CoveredBy.IsZero() {
					t.Errorf("%s kept its cover", element.ID)
				}
			}
			if strings.Join(ids, ",") != tc.want || away != tc.away {
				t.Fatalf("kept %v, %d left out; want %s, %d", ids, away, tc.want, tc.away)
			}
		})
	}
	if covered.Elements[1].CoveredBy != anna || covered.Elements[2].CoveredBy != bert {
		t.Fatalf("the board's own scene lost a cover: %+v", covered.Elements)
	}
}

func TestBoardChanged(t *testing.T) {
	now := time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)
	board, err := whiteboard.NewBoard(whiteboard.NewBoardInput{
		ID: boardID, TenantID: entryID, HubID: entryID, Title: "  Retro  ", CreatedBy: entryID, Now: now,
	})
	if err != nil || board.Title != "Retro" {
		t.Fatalf("board %+v, err %v", board, err)
	}
	same := "Retro"
	if _, fields, _ := board.Changed(whiteboard.Change{Title: &same, Scene: &whiteboard.Scene{}}, entryID, now, nil); len(fields) != 0 {
		t.Fatalf("an unchanged board changed %v", fields)
	}
	scene := whiteboard.Scene{Elements: []whiteboard.Element{sticky("a")}}
	next, fields, err := board.Changed(whiteboard.Change{Scene: &scene}, entryID, now.Add(time.Minute), nil)
	if err != nil || len(fields) != 1 || fields[0] != whiteboard.FieldScene || !next.UpdatedAt.After(now) {
		t.Fatalf("fields %v, err %v", fields, err)
	}
	empty := " "
	if _, _, err := board.Changed(whiteboard.Change{Title: &empty}, entryID, now, nil); detail(err) != "whiteboards.title_empty" {
		t.Fatalf("an empty title: %v", err)
	}
}

// UC-CNV-08 check 1: an image and a file name the uploaded object they draw; another kind keeps
// none, and the board answers each object once.
func TestImagesAndFilesNameTheirMedia(t *testing.T) {
	const picture = shared.ID("0190a000-0000-7000-8000-000000000003")
	scene, err := whiteboard.CheckScene(whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "i", Kind: whiteboard.KindImage, Width: 320, Height: 200, Media: picture},
		{ID: "f", Kind: whiteboard.KindFile, Width: 240, Height: 80, Media: picture, Text: "Plan"},
		{ID: "a", Kind: whiteboard.KindSticky, Media: picture},
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if scene.Elements[2].Media != "" {
		t.Fatalf("a sticky note kept a media object: %+v", scene.Elements[2])
	}
	if got := scene.Media(); len(got) != 1 || got[0] != picture {
		t.Fatalf("media %v", got)
	}
	_, err = whiteboard.CheckScene(whiteboard.Scene{Elements: []whiteboard.Element{{ID: "i", Kind: whiteboard.KindImage}}}, nil)
	if detail(err) != "whiteboards.media_missing" {
		t.Fatalf("an image without its object: %v", err)
	}
}

// specification §7.1: a template's office files are copies; the objects that draw one name the copy,
// every other object and the scene they came from stay as they were.
func TestWithMediaNamesTheCopies(t *testing.T) {
	const offer, copied, picture = shared.ID("0190a000-0000-7000-8000-000000000011"), shared.ID("0190a000-0000-7000-8000-000000000012"), shared.ID("0190a000-0000-7000-8000-000000000013")
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "f", Kind: whiteboard.KindFile, Media: offer, Text: "Offer"},
		{ID: "again", Kind: whiteboard.KindFile, Media: offer, Text: "Offer"},
		{ID: "i", Kind: whiteboard.KindImage, Media: picture},
		sticky("n"),
	}}
	cases := []struct {
		name string
		to   map[shared.ID]shared.ID
		want []shared.ID
	}{
		{"an office file copied", map[shared.ID]shared.ID{offer: copied}, []shared.ID{copied, copied, picture, ""}},
		{"nothing copied", nil, []shared.ID{offer, offer, picture, ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := scene.WithMedia(tc.to)
			for i, element := range got.Elements {
				if element.Media != tc.want[i] {
					t.Errorf("%s names %q, want %q", element.ID, element.Media, tc.want[i])
				}
			}
		})
	}
	if scene.Elements[0].Media != offer {
		t.Fatal("the scene it came from changed")
	}
}

// UC-CNV-01 check 24: a scene up to 4 MiB as stored is accepted; one byte more is refused with
// both sizes.
func TestCheckSceneSizeHoldsTheLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		size int
		want string
	}{
		{"empty", 2, ""},
		{"at the limit", whiteboard.MaxSceneBytes, ""},
		{"one byte over", whiteboard.MaxSceneBytes + 1, "whiteboards.scene_too_large"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := whiteboard.CheckSceneSize(tc.size)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("refused %d bytes: %v", tc.size, err)
				}
				return
			}
			coded := shared.AsError(err)
			if !errors.Is(err, shared.ErrValidation) || coded.DetailCode != tc.want ||
				coded.Params["maximum"] != "4194304" || coded.Params["size"] != "4194305" {
				t.Errorf("answered %v, want %s with maximum and size", err, tc.want)
			}
		})
	}
}

// TestAFullTableIsJudgedWithoutAnAllocationPerCell: judging a table of 100 rows of 20 cells
// allocates its rows and words once, never a refusal's parameters for a cell that is valid - a
// board of hundreds of full tables, read from a file or saved, stays within its memory.
func TestAFullTableIsJudgedWithoutAnAllocationPerCell(t *testing.T) {
	cells := make([][]string, whiteboard.MaxTableRows)
	for r := range cells {
		cells[r] = make([]string, whiteboard.MaxTableCols)
		for c := range cells[r] {
			cells[r][c] = "cell"
		}
	}
	scene := whiteboard.Scene{Elements: []whiteboard.Element{{
		ID: "t", Kind: whiteboard.KindTable, Width: 3200, Height: 4000,
		Rows: whiteboard.MaxTableRows, Cols: whiteboard.MaxTableCols, Cells: cells,
	}}}
	if _, err := whiteboard.CheckScene(scene, asWritten{}); err != nil {
		t.Fatal(err)
	}
	allocations := testing.AllocsPerRun(10, func() { _, _ = whiteboard.CheckScene(scene, asWritten{}) })
	if most := float64(2 * whiteboard.MaxTableRows); allocations > most {
		t.Fatalf("judging a full table allocated %.0f times; the bound is %.0f", allocations, most)
	}
}

// D-06: a link's address writes the characters it would hide as a browser writes them, so U+202E
// cannot turn the address around and a line break cannot split it.
func TestALinkShowsTheCharactersItHides(t *testing.T) {
	for _, tc := range []struct{ address, want string }{
		{"https://example.org/\u202efdp.exe", "https://example.org/%E2%80%AEfdp.exe"},
		{"https://example.org/a\u2028b", "https://example.org/a%E2%80%A8b"},
		{"https://example.org/a\u0085b", "https://example.org/a%C2%85b"},
		{"https://example.org/a\u00a0b", "https://example.org/a%C2%A0b"},
		{"https://example.org/a b?c=\u200b#d\te", "https://example.org/a%20b?c=%E2%80%8B#d%09e"},
		{"https://bücher.example/straße", "https://bücher.example/straße"},
		{"https://example.org/report.pdf", "https://example.org/report.pdf"},
	} {
		got, ok := whiteboard.NormalWebAddress(tc.address)
		if !ok || got != tc.want {
			t.Errorf("%q: %q %v, want %q", tc.address, got, ok, tc.want)
		}
	}
}

// A browser refuses some of these in a host and silently drops others (`exa\u200bmple.org` opens
// example.org), so a host holding one is refused, not encoded.
func TestALinksHostHoldsNoInvisibleCharacter(t *testing.T) {
	for _, address := range []string{"https://exa\u200bmple.org/", "https://example.org\u202e/x", "https://exa\u00a0mple.org", "https://exa mple.org/"} {
		link := whiteboard.Element{ID: "w", Kind: whiteboard.KindLink, Width: 240, Height: 80, URL: address}
		if _, err := whiteboard.CheckScene(whiteboard.Scene{Elements: []whiteboard.Element{link}}, nil); detail(err) != "whiteboards.link_url_invalid" {
			t.Errorf("%q: %v, want link_url_invalid", address, err)
		}
	}
}

// A board that already holds such an address saves again: it is stored encoded, not refused.
func TestASavedBoardWithSuchALinkStillSaves(t *testing.T) {
	link := whiteboard.Element{ID: "w", Kind: whiteboard.KindLink, Width: 240, Height: 80, URL: "https://example.org/\u202efdp.exe"}
	checked, err := whiteboard.CheckScene(whiteboard.Scene{Elements: []whiteboard.Element{link}}, nil)
	if err != nil || checked.Elements[0].URL != "https://example.org/%E2%80%AEfdp.exe" {
		t.Fatalf("%v %+v", err, checked.Elements)
	}
	again, err := whiteboard.CheckScene(checked, nil)
	if err != nil || again.Elements[0].URL != checked.Elements[0].URL {
		t.Fatalf("saving it again: %v %+v", err, again.Elements)
	}
}
