// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TestExcalidrawIsRead holds one row per row of specification.md §6.4.3, read from a drawing written
// for the test from the format's published description.
func TestExcalidrawIsRead(t *testing.T) {
	converted := convert(t, source(fixture(t, "drawing.excalidraw")))
	if converted.Format != domain.FormatExcalidraw {
		t.Fatalf("read as %s", converted.Format)
	}
	at := byID(converted.Scene)
	if len(converted.Scene.Elements) != 16 {
		t.Fatalf("%d objects: %+v", len(converted.Scene.Elements), converted.Scene.Elements)
	}
	if first, second := converted.Scene.Elements[0], converted.Scene.Elements[1]; first.ID != "area" || second.ID != "magic" {
		t.Fatalf("frames first: %s, %s", first.ID, second.ID)
	}
	nearest := func(hex string, fill bool) shared.LabelToken { return colourOf(hex, fill).token }
	for _, tc := range []struct {
		row  string
		got  domain.Element
		want domain.Element
	}{
		{"rectangle, its label, its fill, its line, its group, locked", at["box"], domain.Element{
			ID: "box", Kind: domain.KindShape, Shape: domain.ShapeRectangle, Width: 200, Height: 100, Text: "Start", TextSize: 20,
			TextAlign: domain.AlignLeft, Colour: nearest("#ffc9c9", true), StrokeWidth: domain.StrokeMedium,
			StrokeStyle: domain.StrokeDashed, Locked: true, Group: "outer"}},
		{"rectangle with roundness, turned, without fill", at["soft"], domain.Element{
			ID: "soft", Kind: domain.KindShape, Shape: domain.ShapeRounded, X: 400, Width: 200, Height: 100, Rotation: 30,
			Fill: domain.FillNone, StrokeColour: shared.LabelTokenBlue, StrokeWidth: domain.StrokeThick, StrokeStyle: domain.StrokeSolid}},
		{"ellipse", at["oval"], domain.Element{
			ID: "oval", Kind: domain.KindShape, Shape: domain.ShapeEllipse, Y: 200, Width: 120, Height: 80,
			Colour: nearest("#b2f2bb", true), StrokeWidth: domain.StrokeThick, StrokeStyle: domain.StrokeDotted}},
		{"diamond", at["choice"], domain.Element{
			ID: "choice", Kind: domain.KindShape, Shape: domain.ShapeDiamond, X: 200, Y: 200, Width: 120, Height: 80,
			Fill: domain.FillNone, StrokeWidth: domain.StrokeThin, StrokeStyle: domain.StrokeSolid}},
		{"stickynote and its label", at["note"], domain.Element{
			ID: "note", Kind: domain.KindSticky, X: 400, Y: 200, Width: 160, Height: 160, Colour: nearest("#ffec99", true),
			Text: "Idea", TextSize: domain.MinTextSize, TextAlign: domain.AlignCenter}},
		{"text free", at["title"], domain.Element{
			ID: "title", Kind: domain.KindText, Y: -80, Width: 300, Height: 45, Colour: shared.LabelTokenRed,
			Text: "Plan for the week", TextSize: 36, TextAlign: domain.AlignRight}},
		{"arrow bound at both ends, curved, its label and heads", at["a1"], domain.Element{
			ID: "a1", Kind: domain.KindConnector, X: 200, Y: 50, Width: 200, From: "box", To: "soft", Route: domain.RouteCurved,
			Start: domain.HeadTriangle, End: domain.HeadArrow, Text: "then", TextSize: 16, StrokeWidth: domain.StrokeMedium,
			StrokeStyle: domain.StrokeSolid}},
		{"elbowed arrow with a free end", at["a2"], domain.Element{
			ID: "a2", Kind: domain.KindConnector, X: 60, Y: 280, Width: 140, Height: -40, From: "oval", Route: domain.RouteElbow,
			Start: domain.HeadNone, End: domain.HeadArrow, Colour: shared.LabelTokenGreen, StrokeWidth: domain.StrokeMedium,
			StrokeStyle: domain.StrokeSolid}},
		{"line of two points", at["rule"], domain.Element{
			ID: "rule", Kind: domain.KindConnector, Y: 400, Width: 300, Start: domain.HeadNone, End: domain.HeadNone,
			StrokeWidth: domain.StrokeMedium, StrokeStyle: domain.StrokeSolid}},
		{"image with its file", at["photo"], domain.Element{
			ID: "photo", Kind: domain.KindImage, X: 700, Width: 40, Height: 30, Media: "picture1"}},
		{"frame", at["area"], domain.Element{ID: "area", Kind: domain.KindFrame, X: -100, Y: -200, Width: 1000, Height: 800, Text: "Sprint"}},
		{"magicframe", at["magic"], domain.Element{ID: "magic", Kind: domain.KindFrame, X: 1000, Width: 300, Height: 200}},
		{"embeddable", at["video"], domain.Element{
			ID: "video", Kind: domain.KindLink, X: 1000, Y: 300, Width: 300, Height: 200, URL: "https://example.invalid/watch"}},
	} {
		t.Run(tc.row, func(t *testing.T) {
			if !tc.got.Equal(tc.want) {
				t.Fatalf("got\n%+v\nwant\n%+v", tc.got, tc.want)
			}
		})
	}
	if zigzag := at["zigzag"]; zigzag.Kind != domain.KindStroke || len(zigzag.Points) != 4 || zigzag.Pen != domain.PenPen ||
		zigzag.Width != 200 || zigzag.Height != 50 {
		t.Errorf("a line of more points is a stroke: %+v", zigzag)
	}
	if tri := at["tri"]; tri.Kind != domain.KindStroke || len(tri.Points) != 4 || tri.Points[3] != tri.Points[0] {
		t.Errorf("a polygon is a closed stroke: %+v", tri)
	}
	if scribble := at["scribble"]; scribble.Kind != domain.KindStroke || scribble.X != 590 || scribble.Y != 500 ||
		scribble.Width != 30 || scribble.Height != 20 || scribble.Points[0] != (domain.Point{X: 10, Y: 0}) ||
		scribble.Colour != shared.LabelTokenBlue {
		t.Errorf("freedraw's points are relative to its box: %+v", scribble)
	}
	if len(converted.Pictures) != 1 || converted.Pictures[0].Ref != "picture1" || converted.Pictures[0].ClaimedType != "image/png" {
		t.Errorf("pictures %+v", converted.Pictures)
	}
	want := map[domain.ReportCode]int{
		domain.ReportColourNearest: 7, domain.ReportFontDropped: 4, domain.ReportHandDrawnDropped: 2,
		domain.ReportFillStyleSolid: 1, domain.ReportOpacityDropped: 1, domain.ReportStrokeWidthNearest: 1,
		domain.ReportTextSizeClamped: 1, domain.ReportRoutePointsDropped: 1, domain.ReportHeadReplaced: 1,
		domain.ReportGroupFlattened: 1, domain.ReportLineAsStroke: 2, domain.ReportPressureDropped: 1,
		domain.ReportCropDropped: 1, domain.ReportEmbedLeftOut: 1, domain.ReportPictureUnreadable: 1,
		domain.ReportLinkOnObjectLeftOut: 1, domain.ReportUnknownElementLeftOut: 1,
	}
	if got := rows(converted.Report); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("report\n%v\nwant\n%v", got, want)
	}
	for _, row := range append(converted.Report.Approximated(), converted.Report.LeftOut()...) {
		switch row.Code {
		case domain.ReportHeadReplaced:
			if fmt.Sprint(row.Sources) != "[crowfoot_one]" {
				t.Errorf("head_replaced names %v", row.Sources)
			}
		case domain.ReportUnknownElementLeftOut:
			if fmt.Sprint(row.Sources) != "[selection]" {
				t.Errorf("unknown_element_left_out names %v", row.Sources)
			}
		case domain.ReportEmbedLeftOut:
			if fmt.Sprint(row.Sources) != "[iframe]" {
				t.Errorf("embed_left_out names %v", row.Sources)
			}
		}
	}
}

func TestExcalidrawsClipboardIsRead(t *testing.T) {
	inline := source([]byte(`{"type":"excalidraw/clipboard","elements":[` +
		`{"id":"r","type":"rectangle","x":10,"y":10,"width":50,"height":40,"strokeColor":"#1e1e1e","backgroundColor":"transparent"},` +
		`{"id":"t","type":"text","x":15,"y":15,"width":20,"height":20,"text":"Hi","containerId":"r","fontSize":20}],"files":{}}`))
	inline.Uploaded = false
	converted := convert(t, inline)
	if converted.Format != domain.FormatExcalidrawClipboard || len(converted.Scene.Elements) != 1 || converted.Scene.Elements[0].Text != "Hi" {
		t.Fatalf("got %s %+v", converted.Format, converted.Scene.Elements)
	}
}

// A freedraw of more points than a stroke holds is several strokes, each starting where the last
// ended; an arrow bound to something that made no object, or to another arrow, has a free end.
func TestExcalidrawsLongLinesAndLooseBindings(t *testing.T) {
	points := make([]string, 2500)
	for i := range points {
		points[i] = fmt.Sprintf("[%d,%d]", i, i%7)
	}
	content := `{"type":"excalidraw","elements":[` +
		`{"id":"f","type":"freedraw","x":0,"y":0,"points":[` + strings.Join(points, ",") + `]},` +
		`{"id":"i","type":"image","x":0,"y":0,"width":9,"height":9,"fileId":"none"},` +
		`{"id":"b","type":"arrow","x":0,"y":0,"points":[[0,0],[9,9]]},` +
		`{"id":"c","type":"arrow","x":0,"y":0,"points":[[0,0],[9,9]],"startBinding":{"elementId":"i"},"endBinding":{"elementId":"b"}}]}`
	converted := convert(t, source([]byte(content)))
	at := byID(converted.Scene)
	strokes := 0
	for _, e := range converted.Scene.Elements {
		if e.Kind == domain.KindStroke {
			strokes++
		}
	}
	if strokes != 3 || converted.Report.Count(domain.ReportStrokeSplit) != 1 || len(at["f"].Points) != domain.MaxStrokePoints {
		t.Fatalf("%d strokes, report %v", strokes, rows(converted.Report))
	}
	if c := at["c"]; c.From != "" || c.To != "" {
		t.Fatalf("ends %q %q, want both free", c.From, c.To)
	}
}

func TestExcalidrawPastTheBoardsBoundIsRefused(t *testing.T) {
	var content strings.Builder
	content.WriteString(`{"type":"excalidraw","elements":[`)
	for i := range domain.MaxElements + 1 {
		fmt.Fprintf(&content, `{"id":"r%d","type":"rectangle"},{"id":"d%d","type":"ellipse","isDeleted":true},`, i, i)
	}
	content.WriteString(`{"type":"selection"}]}`)
	got := refusal(t, source([]byte(content.String())))
	if got.DetailCode != "whiteboards.convert_too_many_elements" || got.Params["found"] != fmt.Sprint(domain.MaxElements+1) {
		t.Fatalf("got %v", got)
	}
}

// An arrow's, a line's and a freedraw's angle turns their points about the middle of their box, as
// Excalidraw draws them, so that nothing of the turn is lost; a frame cannot turn and is counted.
func TestExcalidrawsLinesKeepTheirTurn(t *testing.T) {
	content := `{"type":"excalidraw","elements":[` +
		`{"id":"a","type":"arrow","x":10,"y":20,"angle":1.5707963267948966,"points":[[0,0],[100,0]]},` +
		`{"id":"r","type":"line","x":10,"y":20,"angle":1.5707963267948966,"points":[[0,0],[100,0]]},` +
		`{"id":"b","type":"arrow","x":10,"y":20,"width":100,"height":0,"angle":1.5707963267948966},` +
		`{"id":"l","type":"line","x":10,"y":20,"angle":1.5707963267948966,"points":[[0,0],[100,0],[100,50]]},` +
		`{"id":"f","type":"freedraw","x":10,"y":20,"angle":1.5707963267948966,"points":[[0,0],[100,0],[100,50]]},` +
		`{"id":"s","type":"freedraw","x":10,"y":20,"angle":6.283185307179586,"points":[[0,0],[100,0]]},` +
		`{"id":"fr","type":"frame","x":0,"y":0,"width":9,"height":9,"angle":1}]}`
	converted := convert(t, source([]byte(content)))
	at := byID(converted.Scene)
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	for _, id := range []string{"a", "r", "b"} {
		if e := at[id]; e.Kind != domain.KindConnector || !near(e.X, 60) || !near(e.Y, -30) || !near(e.Width, 0) || !near(e.Height, 100) {
			t.Errorf("%s, a connector turned a quarter: %+v", id, e)
		}
	}
	want := []domain.Point{{X: 50, Y: 0}, {X: 50, Y: 100}, {X: 0, Y: 100}}
	for _, id := range []string{"l", "f"} {
		e := at[id]
		ok := e.Kind == domain.KindStroke && near(e.X, 35) && near(e.Y, -5) && near(e.Width, 50) && near(e.Height, 100) && len(e.Points) == 3
		for i := 0; ok && i < 3; i++ {
			ok = near(e.Points[i].X, want[i].X) && near(e.Points[i].Y, want[i].Y)
		}
		if !ok {
			t.Errorf("%s, a stroke turned a quarter: %+v", id, e)
		}
	}
	if s := at["s"]; s.X != 10 || s.Y != 20 || s.Width != 100 {
		t.Errorf("a whole turn is none: %+v", s)
	}
	if got := converted.Report.Count(domain.ReportRotationDropped); got != 1 {
		t.Errorf("rotation_dropped %d, want the frame's alone: %v", got, rows(converted.Report))
	}
}
