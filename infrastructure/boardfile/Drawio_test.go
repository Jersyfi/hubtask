// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"testing"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TestDrawioIsRead holds one row per row of specification.md §6.4.4, read from a diagram written for
// the test from the format's published description.
func TestDrawioIsRead(t *testing.T) {
	converted := convert(t, source(fixture(t, "flow.drawio")))
	if converted.Format != domain.FormatDrawio || converted.Title != "Flow" {
		t.Fatalf("read as %s %q", converted.Format, converted.Title)
	}
	at := byID(converted.Scene)
	if len(converted.Scene.Elements) != 17 || converted.Scene.Elements[0].ID != "lane" {
		t.Fatalf("%d objects, the first %s: %+v", len(converted.Scene.Elements), converted.Scene.Elements[0].ID, converted.Scene.Elements)
	}
	for _, tc := range []struct {
		row  string
		got  domain.Element
		want domain.Element
	}{
		{"rounded with arcSize 50, its size and colours", at["start"], domain.Element{
			ID: "start", Kind: domain.KindShape, Shape: domain.ShapePill, X: 40, Y: 40, Width: 120, Height: 40, Text: "Start",
			TextSize: 16, Colour: colourOf("#dae8fc", true).token, StrokeColour: colourOf("#6c8ebf", false).token}},
		{"rounded, its HTML, its line", at["step"], domain.Element{
			ID: "step", Kind: domain.KindShape, Shape: domain.ShapeRounded, X: 40, Y: 140, Width: 120, Height: 60,
			Text: "**Check** the [doc](https://example.invalid/doc)\nnow", TextAlign: domain.AlignLeft,
			StrokeWidth: domain.StrokeThick, StrokeStyle: domain.StrokeDotted}},
		{"rhombus without fill, turned", at["ask"], domain.Element{
			ID: "ask", Kind: domain.KindShape, Shape: domain.ShapeDiamond, X: 40, Y: 260, Width: 120, Height: 80, Text: "OK?",
			Fill: domain.FillNone, Rotation: 45}},
		{"ellipse, its size clamped", at["oval"], domain.Element{
			ID: "oval", Kind: domain.KindShape, Shape: domain.ShapeEllipse, X: 260, Y: 260, Width: 80, Height: 80, Text: "End",
			TextSize: domain.MinTextSize}},
		{"triangle", at["tri"], domain.Element{ID: "tri", Kind: domain.KindShape, Shape: domain.ShapeTriangle, X: 400, Y: 40, Width: 60, Height: 80}},
		{"cylinder on another layer", at["db"], domain.Element{
			ID: "db", Kind: domain.KindShape, Shape: domain.ShapeCylinder, X: 400, Y: 160, Width: 60, Height: 80, Text: "Store"}},
		{"a stencil", at["aws"], domain.Element{
			ID: "aws", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 500, Y: 160, Width: 60, Height: 60, Text: "Bucket",
			Colour: colourOf("#277116", true).token}},
		{"text", at["label"], domain.Element{
			ID: "label", Kind: domain.KindText, X: 40, Y: 400, Width: 100, Height: 30, Text: "A note", TextAlign: domain.AlignCenter,
			Colour: colourOf("#d6b656", false).token}},
		{"swimlane", at["lane"], domain.Element{
			ID: "lane", Kind: domain.KindFrame, X: 600, Y: 40, Width: 300, Height: 200, Text: "Team", Colour: colourOf("#f8cecc", true).token}},
		{"a cell inside a swimlane, made absolute", at["inLane"], domain.Element{
			ID: "inLane", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 620, Y: 80, Width: 100, Height: 40, Text: "Inside"}},
		{"a group's cell", at["ga"], domain.Element{
			ID: "ga", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 40, Y: 500, Width: 80, Height: 40, Text: "A", Group: "g"}},
		{"a nested group's cell, in the outermost", at["gb"], domain.Element{
			ID: "gb", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 150, Y: 510, Width: 80, Height: 40, Text: "B", Group: "g"}},
		{"an image of a data address", at["pic"], domain.Element{ID: "pic", Kind: domain.KindImage, X: 300, Y: 400, Width: 40, Height: 30, Media: "picture1"}},
		{"an edge between vertices, elbowed, its heads and label", at["e1"], domain.Element{
			ID: "e1", Kind: domain.KindConnector, X: 100, Y: 60, Width: 0, Height: 110, From: "start", To: "step",
			Route: domain.RouteElbow, Start: domain.HeadCircle, End: domain.HeadTriangle, Text: "go", Colour: colourOf("#82b366", false).token}},
		{"a curved edge, a head replaced", at["e2"], domain.Element{
			ID: "e2", Kind: domain.KindConnector, X: 100, Y: 300, Width: 200, Height: 0, From: "ask", To: "oval",
			Route: domain.RouteCurved, Start: domain.HeadBar, End: domain.HeadArrow, Text: "yes"}},
		{"an edge with a free end", at["e3"], domain.Element{
			ID: "e3", Kind: domain.KindConnector, X: 300, Y: 300, Width: 200, Height: 0, From: "oval",
			Route: domain.RouteStraight, Start: domain.HeadNone, End: domain.HeadNone}},
		{"an object's cell, its label the value", at["obj"], domain.Element{
			ID: "obj", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 200, Y: 40, Width: 100, Height: 40, Text: "Owner"}},
	} {
		t.Run(tc.row, func(t *testing.T) {
			if !tc.got.Equal(tc.want) {
				t.Fatalf("got\n%+v\nwant\n%+v", tc.got, tc.want)
			}
		})
	}
	got := rows(converted.Report)
	for code, want := range map[domain.ReportCode]int{
		domain.ReportOutlineReplaced: 1, domain.ReportOpacityDropped: 1, domain.ReportStrokeWidthNearest: 1,
		domain.ReportTextSizeClamped: 1, domain.ReportRichTextPlain: 1, domain.ReportRoutePointsDropped: 1,
		domain.ReportHeadReplaced: 1, domain.ReportGroupFlattened: 1, domain.ReportContainerAsFrame: 1,
		domain.ReportLayerFlattened: 1, domain.ReportRemotePictureLeftOut: 1, domain.ReportDataLeftOut: 2,
	} {
		if got[code] != want {
			t.Errorf("%s counted %d, want %d (report %v)", code, got[code], want, got)
		}
	}
	for _, row := range append(converted.Report.Approximated(), converted.Report.LeftOut()...) {
		if row.Code == domain.ReportOutlineReplaced && fmt.Sprint(row.Sources) != "[mxgraph.aws4.bucket]" ||
			row.Code == domain.ReportDataLeftOut && fmt.Sprint(row.Sources) != "[owner tags]" ||
			row.Code == domain.ReportHeadReplaced && fmt.Sprint(row.Sources) != "[ERmany]" {
			t.Errorf("%s names %v", row.Code, row.Sources)
		}
	}
}

// compressed writes a diagram's model as draw.io compresses it: percent-encoded, raw DEFLATE,
// base64.
func compressed(t testing.TB, model string) string {
	t.Helper()
	return deflated(t, strings.ReplaceAll(url.QueryEscape(model), "+", "%20"))
}

// deflated is a model as a diagram's text without its percent escapes, as long inflated as it is.
func deflated(t testing.TB, model string) string {
	t.Helper()
	var deflated bytes.Buffer
	writer, _ := flate.NewWriter(&deflated, flate.BestCompression)
	_, _ = writer.Write([]byte(model))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(deflated.Bytes())
}

const smallModel = `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>` +
	`<mxCell id="a" value="Ä &amp; b" style="ellipse;" vertex="1" parent="1"><mxGeometry x="10" y="20" width="80" height="40" as="geometry"/></mxCell>` +
	`</root></mxGraphModel>`

func TestACompressedDrawioIsRead(t *testing.T) {
	content := `<mxfile><diagram name="Packed">` + compressed(t, smallModel) + `</diagram></mxfile>`
	converted := convert(t, source([]byte(content)))
	if a := byID(converted.Scene)["a"]; converted.Format != domain.FormatDrawio || a.Text != "Ä & b" || a.Shape != domain.ShapeEllipse || a.X != 10 {
		t.Fatalf("got %s %+v", converted.Format, converted.Scene.Elements)
	}
	if got := refusal(t, source([]byte(`<mxfile><diagram>`+compressed(t, `<!DOCTYPE x>`+smallModel)+`</diagram></mxfile>`))); got.DetailCode != "whiteboards.convert_file_unsafe" {
		t.Fatalf("a compressed model declaring a type: %v", got)
	}
	if got := refusal(t, source([]byte(`<mxfile><diagram>not base64!</diagram></mxfile>`))); got.DetailCode != "whiteboards.convert_file_malformed" {
		t.Fatalf("a model that does not decode: %v", got)
	}
}

// TestACompressedDrawioIsBoundedByWhatItInflatesTo: a diagram inflating past 16 MiB, and diagrams
// inflating past 32 MiB together, are refused with the bound they pass, within the memory every
// reader is held to for what it read and inflated.
func TestACompressedDrawioIsBoundedByWhatItInflatesTo(t *testing.T) {
	if !alone(t) {
		return
	}
	filler := strings.Repeat("a", 10<<20)
	big := `<mxGraphModel>` + strings.Repeat("a", domain.MaxDocumentYield) + `</mxGraphModel>`
	for _, tc := range []struct {
		name    string
		content string
		maximum int
	}{
		{"one diagram", `<mxfile><diagram>` + compressed(t, big) + `</diagram></mxfile>`, domain.MaxDocumentYield},
		{"diagrams together", `<mxfile>` + strings.Repeat(`<diagram>`+compressed(t, `<mxGraphModel>`+filler+`</mxGraphModel>`)+`</diagram>`, 4) + `</mxfile>`, domain.MaxDrawingsYield},
	} {
		t.Run(tc.name, func(t *testing.T) {
			total, got := allocated(source([]byte(tc.content)))
			if got == nil || got.DetailCode != "whiteboards.convert_too_large" || got.Params["maximum"] != fmt.Sprint(tc.maximum) {
				t.Fatalf("answered %v", got)
			}
			if limit := byRule.total*uint64(len(tc.content)+tc.maximum) + 2*sceneHeap; total > limit {
				t.Fatalf("allocated %d MiB; the bound is %d MiB", total>>20, limit>>20)
			}
			t.Logf("refused after allocating %d MiB", total>>20)
		})
	}
}

// TestDrawiosDiagramsShareTheXMLBounds: the bounds on an XML document's elements and parts hold for
// the whole file, its compressed diagrams together, so that diagrams each within them are refused
// once their sum passes, within the memory every reader is held to for what it read and inflated.
func TestDrawiosDiagramsShareTheXMLBounds(t *testing.T) {
	if !alone(t) {
		return
	}
	for _, tc := range []struct {
		name, unit string
		each       int
		maximum    int
	}{
		{"elements", `<a/>`, domain.MaxXMLElements - 1_000, domain.MaxXMLElements},
		{"parts", `<a b="" c="" d="" e="" f=""/>`, domain.MaxXMLParts / 6, domain.MaxXMLParts},
	} {
		t.Run(tc.name, func(t *testing.T) {
			model := `<mxGraphModel><root>` + strings.Repeat(tc.unit, tc.each) + `</root></mxGraphModel>`
			if withinParts([]byte(model), false) != nil {
				t.Fatal("one diagram passes the bounds alone; the case needs each within them")
			}
			diagrams := domain.MaxDrawingsYield / len(model)
			content := `<mxfile>` + strings.Repeat(`<diagram>`+deflated(t, model)+`</diagram>`, diagrams) + `</mxfile>`
			total, got := allocated(source([]byte(content)))
			if got == nil || got.DetailCode != "whiteboards.convert_too_many_parts" || got.Params["maximum"] != fmt.Sprint(tc.maximum) {
				t.Fatalf("%d diagrams answered %v", diagrams, got)
			}
			if limit := byRule.total*uint64(len(content)+2*len(model)) + 2*sceneHeap; total > limit {
				t.Fatalf("allocated %d MiB; the bound is %d MiB", total>>20, limit>>20)
			}
			t.Logf("%d diagrams of %d KiB refused after allocating %d MiB", diagrams, len(model)>>10, total>>20)
		})
	}
}

func TestDrawiosPagesBecomeFrames(t *testing.T) {
	content := `<mxfile><diagram name="One">` + compressed(t, smallModel) + `</diagram>` +
		`<diagram name="Two"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>` +
		`<mxCell id="a" value="again" vertex="1" parent="1"><mxGeometry x="500" y="500" width="100" height="50" as="geometry"/></mxCell>` +
		`</root></mxGraphModel></diagram></mxfile>`
	converted := convert(t, source([]byte(content)))
	elements := converted.Scene.Elements
	if len(elements) != 4 || elements[0].Kind != domain.KindFrame || elements[1].Kind != domain.KindFrame ||
		elements[0].Text != "One" || elements[1].Text != "Two" || converted.Report.Count(domain.ReportPageAsFrame) != 2 {
		t.Fatalf("got %+v, report %v", elements, rows(converted.Report))
	}
	one, two := elements[0], elements[1]
	if two.X != one.X+one.Width+pageGap || two.Y != one.Y || converted.Title != "" {
		t.Fatalf("frames %+v %+v, title %q", one, two, converted.Title)
	}
	if first, second := elements[2], elements[3]; first.ID != "a" || second.ID == "a" || second.X != two.X+sheetMargin || second.Y != two.Y+sheetMargin {
		t.Fatalf("pages' objects %+v %+v", first, second)
	}
}

// Each diagram of a file of several is a frame, so it counts against the board's bound with the
// cells' objects; a file past it is refused with all it holds.
func TestDrawiosDiagramsCountAsObjects(t *testing.T) {
	cells := strings.Repeat(`<mxCell vertex="1" parent="1"/>`, domain.MaxElements-1)
	for _, tc := range []struct {
		name, content string
		found         int
	}{
		{"empty diagrams", `<mxfile>` + strings.Repeat(`<diagram/>`, 3*domain.MaxElements) + `</mxfile>`, 3 * domain.MaxElements},
		{"two diagrams beside the cells", `<mxfile><diagram><mxGraphModel><root>` + cells + `</root></mxGraphModel></diagram><diagram/></mxfile>`, domain.MaxElements + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := refusal(t, source([]byte(tc.content)))
			if got.DetailCode != "whiteboards.convert_too_many_elements" || got.Params["found"] != fmt.Sprint(tc.found) {
				t.Fatalf("got %v", got)
			}
		})
	}
	one := `<mxfile><diagram><mxGraphModel><root>` + cells + `<mxCell vertex="1" parent="1"/></root></mxGraphModel></diagram></mxfile>`
	if converted := convert(t, source([]byte(one))); len(converted.Scene.Elements) != domain.MaxElements {
		t.Fatalf("one diagram of the most objects: %d", len(converted.Scene.Elements))
	}
}

// TestACompressedDrawioStaysWithinItsMemory reads diagrams that inflate to the most a diagram
// yields, held to the memory every reader is held to for what it read and inflated: many cells,
// refused for their number, and one cell's words.
func TestACompressedDrawioStaysWithinItsMemory(t *testing.T) {
	if !alone(t) {
		return
	}
	const head, tail = `<mxGraphModel><root>`, `</root></mxGraphModel>`
	for _, tc := range []struct {
		name, unit, code string
	}{
		{"cells", `<mxCell vertex="1" parent="1"/>`, "whiteboards.convert_too_many_elements"},
		{"a cell's words", `x`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var model strings.Builder
			model.WriteString(head)
			if tc.code == "" {
				model.WriteString(`<mxCell vertex="1" parent="1" value="`)
			}
			for model.Len() < domain.MaxDocumentYield/3-64 {
				model.WriteString(tc.unit)
			}
			if tc.code == "" {
				model.WriteString(`"/>`)
			}
			model.WriteString(tail)
			content := []byte(`<mxfile><diagram>` + compressed(t, model.String()) + `</diagram></mxfile>`)
			holdsItsMemory(t, source(content), model.Len(), tc.code, byRule)
		})
	}
}

// Pictures are counted as distinct pictures, as the board counts its files: image cells of one
// address are one picture, more distinct ones than a board holds are refused.
func TestDrawioCountsDistinctPictures(t *testing.T) {
	payload := base64.StdEncoding.EncodeToString(fixture(t, "small.png"))
	images := func(addresses int) string {
		var out strings.Builder
		out.WriteString(`<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>`)
		for i := range domain.MaxFiles + 1 {
			// A distinct address of the same picture: base64 ignores a new line.
			address := "data:image/png," + payload + strings.Repeat("&#10;", i%addresses)
			fmt.Fprintf(&out, `<mxCell id="c%d" vertex="1" parent="1" style="shape=image;image=%s"><mxGeometry width="1" height="1" as="geometry"/></mxCell>`, i, address)
		}
		return out.String() + `</root></mxGraphModel>`
	}
	if converted := convert(t, source([]byte(images(1)))); len(converted.Scene.Elements) != domain.MaxFiles+1 || len(converted.Pictures) != 1 {
		t.Fatalf("%d objects, %d pictures", len(converted.Scene.Elements), len(converted.Pictures))
	}
	if got := refusal(t, source([]byte(images(domain.MaxFiles+1)))); got.DetailCode != "whiteboards.convert_too_many_files" || got.Params["found"] != fmt.Sprint(domain.MaxFiles+1) {
		t.Fatalf("got %v", got)
	}
}
