// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// UC-CNV-01 checks 15-19: one object of every kind, each member of version 2 it carries set,
// comes back from the stored form as it went in.
func TestEveryMemberSurvivesEncodeAndDecode(t *testing.T) {
	board := shared.ID("0190a000-0000-7000-8000-000000000002")
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "n1", Kind: whiteboard.KindSticky, Width: 160, Height: 160, Text: "Ship the **beta**", Colour: "amber", Rotation: 30.5,
			TextSize: 24, TextAlign: whiteboard.AlignCenter, Group: "g1", Locked: true, CoveredBy: board},
		{ID: "s1", Kind: whiteboard.KindShape, X: 200, Width: 160, Height: 100, Text: "Decide", Shape: whiteboard.ShapeCylinder,
			StrokeColour: "blue", StrokeWidth: whiteboard.StrokeThick, StrokeStyle: whiteboard.StrokeDotted, Fill: whiteboard.FillNone,
			Rotation: 90, TextSize: 18, TextAlign: whiteboard.AlignRight},
		{ID: "t1", Kind: whiteboard.KindText, Y: 200, Width: 240, Height: 48, Text: "Q3 plan", Rotation: 15, TextSize: 144},
		{ID: "c1", Kind: whiteboard.KindConnector, Text: "yes", From: "n1", To: "s1", FromSide: whiteboard.SideRight,
			ToSide: whiteboard.SideLeft, Route: whiteboard.RouteElbow, Start: whiteboard.HeadCircle, End: whiteboard.HeadTriangle,
			StrokeWidth: whiteboard.StrokeThin, StrokeStyle: whiteboard.StrokeDashed, TextSize: 12},
		{ID: "f1", Kind: whiteboard.KindFrame, X: -40, Y: -80, Width: 800, Height: 560, Text: "Sprint", Colour: "teal",
			StrokeWidth: whiteboard.StrokeMedium, StrokeStyle: whiteboard.StrokeDashed, TextSize: 20, Slide: 3},
		{ID: "k1", Kind: whiteboard.KindCard, X: 400, Width: 260, Height: 112,
			Target: reference.Reference{Kind: reference.KindWhiteboard, ID: board, Anchor: "f1"}},
		{ID: "k2", Kind: whiteboard.KindCard, Width: 260, Height: 112, Target: reference.Reference{Kind: reference.KindPage, ID: board}},
		{ID: "p1", Kind: whiteboard.KindStroke, Width: 80, Height: 20, Colour: "red", Pen: whiteboard.PenHighlighter,
			StrokeWidth: whiteboard.StrokeThick, StrokeStyle: whiteboard.StrokeDotted, Points: []whiteboard.Point{{X: 0, Y: 0}, {X: 80, Y: 5}}},
		{ID: "l1", Kind: whiteboard.KindLink, Width: 280, Height: 72, URL: "https://example.org/brief"},
		{ID: "i1", Kind: whiteboard.KindImage, Width: 320, Height: 180, Text: "Last week", Rotation: 45, Media: board},
		{ID: "d1", Kind: whiteboard.KindFile, Width: 240, Height: 184, Media: board},
		{ID: "tb1", Kind: whiteboard.KindTable, Y: 700, Width: 480, Height: 120, Colour: "slate", TextSize: 16,
			TextAlign: whiteboard.AlignCenter, Rows: 2, Cols: 2, NoHead: true, ColWidths: []float64{160, 320},
			Cells: [][]string{{"Risk", "Owner"}, {"Late API", ""}}},
		{ID: "tb2", Kind: whiteboard.KindTable, Width: 100, Height: 40, Rows: 1, Cols: 1, Cells: [][]string{{"x"}}},
	}}
	raw, err := EncodeScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	back, err := DecodeScene(raw)
	if err != nil {
		t.Fatal(err)
	}
	for i, element := range back.Elements {
		if !element.Equal(scene.Elements[i]) {
			t.Errorf("%s:\n got %+v\nwant %+v", element.ID, element, scene.Elements[i])
		}
	}
	if back.Version() != 2 {
		t.Errorf("the scene read back is of version %d, want 2", back.Version())
	}
}

// A scene of version 1 is stored byte for byte as before version 2 existed: no member of version 2
// is written, so a board saved by the client of today stays as it was.
func TestAVersionOneSceneIsStoredAsBefore(t *testing.T) {
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "a", Kind: whiteboard.KindSticky, X: 1.5, Width: 160, Height: 160, Text: "Idea", Colour: "amber"},
		{ID: "b", Kind: whiteboard.KindShape, Width: 80, Height: 80, Shape: whiteboard.ShapeDiamond},
		{ID: "l", Kind: whiteboard.KindConnector, From: "a", To: "b", Route: whiteboard.RouteStraight, Start: whiteboard.HeadNone,
			End: whiteboard.HeadArrow},
		{ID: "c", Kind: whiteboard.KindCard, Target: reference.Reference{Kind: reference.KindEntry, ID: "0190a000-0000-7000-8000-000000000001"}},
	}}
	raw, err := EncodeScene(scene)
	if err != nil {
		t.Fatal(err)
	}
	const want = `[{"id":"a","kind":"STICKY","x":1.5,"y":0,"width":160,"height":160,"text":"Idea","color_token":"amber"},` +
		`{"id":"b","kind":"SHAPE","x":0,"y":0,"width":80,"height":80,"shape":"DIAMOND"},` +
		`{"id":"l","kind":"CONNECTOR","x":0,"y":0,"width":0,"height":0,"from":"a","to":"b","route":"STRAIGHT","start":"NONE","end":"ARROW"},` +
		`{"id":"c","kind":"CARD","x":0,"y":0,"width":0,"height":0,"target":{"kind":"ENTRY","id":"0190a000-0000-7000-8000-000000000001"}}]`
	if string(raw) != want {
		t.Fatalf("stored\n%s\nwant\n%s", raw, want)
	}
	back, err := DecodeScene(raw)
	if err != nil || !back.Equal(scene) || back.Version() != 1 {
		t.Fatalf("read back %+v (version %d), %v", back, back.Version(), err)
	}
}
