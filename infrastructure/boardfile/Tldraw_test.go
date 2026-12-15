// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TestTldrawIsRead holds one row per row of specification.md §6.4.5, read from a file written for
// the test from the format's published description.
func TestTldrawIsRead(t *testing.T) {
	converted := convert(t, source(fixture(t, "board.tldr")))
	if converted.Format != domain.FormatTldraw {
		t.Fatalf("read as %s", converted.Format)
	}
	at := byID(converted.Scene)
	if len(converted.Scene.Elements) != 19 || converted.Scene.Elements[0].ID != "area" {
		t.Fatalf("%d objects: %+v", len(converted.Scene.Elements), converted.Scene.Elements)
	}
	for _, tc := range []struct {
		row  string
		got  domain.Element
		want domain.Element
	}{
		{"geo rectangle, its rich text, colour, fill, dash, size, locked", at["box"], domain.Element{
			ID: "box", Kind: domain.KindShape, Shape: domain.ShapeRectangle, Width: 200, Height: 100, Locked: true,
			Text:         "**Plan** and [site](https://example.invalid/%28x%29)\n- *one*\n3. ~~deep~~\n- two",
			StrokeColour: shared.LabelTokenBlue, Colour: shared.LabelTokenBlue, StrokeStyle: domain.StrokeDashed,
			StrokeWidth: domain.StrokeThick, TextSize: 18, TextAlign: domain.AlignLeft}},
		{"geo ellipse without fill, size s", at["oval"], domain.Element{
			ID: "oval", Kind: domain.KindShape, Shape: domain.ShapeEllipse, Y: 200, Width: 120, Height: 80, Fill: domain.FillNone,
			StrokeWidth: domain.StrokeThin, TextSize: 12, TextAlign: domain.AlignCenter}},
		{"geo rhombus, fill semi, dotted", at["slant"], domain.Element{
			ID: "slant", Kind: domain.KindShape, Shape: domain.ShapeParallelogram, X: 200, Y: 200, Width: 120, Height: 80,
			StrokeColour: shared.LabelTokenLime, StrokeStyle: domain.StrokeDotted, StrokeWidth: domain.StrokeMedium, TextSize: 14}},
		{"geo oval, a hex colour, pattern, drawn, size xl", at["pill"], domain.Element{
			ID: "pill", Kind: domain.KindShape, Shape: domain.ShapePill, X: 400, Y: 200, Width: 120, Height: 60,
			StrokeColour: shared.LabelTokenRed, Colour: shared.LabelTokenRed, StrokeWidth: domain.StrokeThick, TextSize: 24}},
		{"geo heart", at["love"], domain.Element{
			ID: "love", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 600, Y: 200, Width: 80, Height: 80,
			StrokeColour: shared.LabelTokenRed, Colour: shared.LabelTokenRed, StrokeWidth: domain.StrokeMedium, TextSize: 14}},
		{"a turn about the top left made one about the middle", at["turned"], domain.Element{
			ID: "turned", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 225, Y: 25, Width: 100, Height: 50, Rotation: 90,
			Fill: domain.FillNone, StrokeWidth: domain.StrokeMedium, TextSize: 14}},
		{"note", at["note"], domain.Element{
			ID: "note", Kind: domain.KindSticky, X: 800, Width: 200, Height: 240, Colour: shared.LabelTokenAmber, Text: "Idea\nBig",
			TextSize: 14, TextAlign: domain.AlignCenter}},
		{"text of the older string", at["words"], domain.Element{
			ID: "words", Kind: domain.KindText, Y: -100, Width: 300, Height: 68, Colour: shared.LabelTokenRed,
			Text: "Hello\nthere", TextSize: 24, TextAlign: domain.AlignRight}},
		{"frame", at["area"], domain.Element{ID: "area", Kind: domain.KindFrame, X: 1000, Width: 500, Height: 400, Text: "Area"}},
		{"a shape in a frame, made absolute", at["inside"], domain.Element{
			ID: "inside", Kind: domain.KindShape, Shape: domain.ShapeTriangle, X: 1010, Y: 20, Width: 50, Height: 50,
			Fill: domain.FillNone, StrokeWidth: domain.StrokeMedium, TextSize: 14}},
		{"a group's shape", at["ga"], domain.Element{
			ID: "ga", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 100, Y: 600, Width: 40, Height: 40, Group: "g",
			Fill: domain.FillNone, StrokeWidth: domain.StrokeMedium, TextSize: 14}},
		{"a nested group's shape, in the outermost", at["gb"], domain.Element{
			ID: "gb", Kind: domain.KindShape, Shape: domain.ShapeRectangle, X: 160, Y: 605, Width: 40, Height: 40, Group: "g",
			Fill: domain.FillNone, StrokeWidth: domain.StrokeMedium, TextSize: 14}},
		{"image", at["photo"], domain.Element{ID: "photo", Kind: domain.KindImage, X: 400, Y: 800, Width: 40, Height: 30, Media: "picture1"}},
		{"bookmark", at["mark"], domain.Element{ID: "mark", Kind: domain.KindLink, X: 700, Y: 800, Width: 300, Height: 320, URL: "https://example.invalid/read"}},
		{"arrow with its bindings, bent, its heads and label", at["a1"], domain.Element{
			ID: "a1", Kind: domain.KindConnector, X: 200, Y: 50, Width: 600, From: "box", To: "note", Route: domain.RouteCurved,
			Start: domain.HeadBar, End: domain.HeadTriangle, Colour: shared.LabelTokenViolet, Text: "next", TextSize: 14,
			StrokeWidth: domain.StrokeMedium}},
		{"elbow arrow with free ends", at["a2"], domain.Element{
			ID: "a2", Kind: domain.KindConnector, X: 500, Y: 500, Width: 100, Height: 20, Route: domain.RouteElbow,
			Start: domain.HeadNone, End: domain.HeadArrow, Text: "old", TextSize: 24, StrokeWidth: domain.StrokeThick}},
	} {
		t.Run(tc.row, func(t *testing.T) {
			if !tc.got.Equal(tc.want) {
				t.Fatalf("got\n%+v\nwant\n%+v", tc.got, tc.want)
			}
		})
	}
	if pen := at["pen"]; pen.Kind != domain.KindStroke || pen.Pen != domain.PenPen || len(pen.Points) != 4 || pen.Y != 800 ||
		pen.Width != 20 || pen.Height != 30 || pen.Colour != shared.LabelTokenGreen || pen.StrokeWidth != domain.StrokeThin {
		t.Errorf("draw: %+v", pen)
	}
	if marker := at["marker"]; marker.Pen != domain.PenHighlighter || marker.Colour != shared.LabelTokenAmber || marker.StrokeStyle != "" {
		t.Errorf("highlight: %+v", marker)
	}
	if rule := at["rule"]; rule.Kind != domain.KindStroke || rule.Points[1] != (domain.Point{X: 100, Y: 50}) || rule.X != 200 {
		t.Errorf("line, its points by their index: %+v", rule)
	}
	want := map[domain.ReportCode]int{
		domain.ReportOutlineReplaced: 1, domain.ReportColourNearest: 1, domain.ReportHandDrawnDropped: 2,
		domain.ReportFillStyleSolid: 1, domain.ReportOpacityDropped: 1, domain.ReportRichTextPlain: 2,
		domain.ReportHeadReplaced: 1, domain.ReportGroupFlattened: 1, domain.ReportLineAsStroke: 1,
		domain.ReportEmbedLeftOut: 2, domain.ReportRemotePictureLeftOut: 1, domain.ReportUnknownElementLeftOut: 2,
	}
	if got := rows(converted.Report); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("report\n%v\nwant\n%v", got, want)
	}
	for _, row := range append(converted.Report.Approximated(), converted.Report.LeftOut()...) {
		if row.Code == domain.ReportUnknownElementLeftOut && fmt.Sprint(row.Sources) != "[draw custom-widget]" ||
			row.Code == domain.ReportEmbedLeftOut && fmt.Sprint(row.Sources) != "[video embed]" ||
			row.Code == domain.ReportOutlineReplaced && fmt.Sprint(row.Sources) != "[heart]" {
			t.Errorf("%s names %v", row.Code, row.Sources)
		}
	}
}

// A file of several pages puts each in a frame, side by side; a shape whose parent is no page or
// shape stands on the first.
func TestTldrawsPagesBecomeFrames(t *testing.T) {
	content := `{"tldrawFileFormatVersion":2,"records":[` +
		`{"typeName":"page","id":"page:b","name":"Second","index":"a2"},{"typeName":"page","id":"page:a","name":"First","index":"a1"},` +
		`{"typeName":"shape","id":"shape:x","type":"geo","parentId":"page:b","index":"a1","x":0,"y":0,"props":{"geo":"rectangle","w":10,"h":10}},` +
		`{"typeName":"shape","id":"shape:y","type":"geo","parentId":"page:a","index":"a1","x":0,"y":0,"props":{"geo":"rectangle","w":10,"h":10}},` +
		`{"typeName":"shape","id":"shape:z","type":"note","parentId":"page:gone","index":"a1","x":"not a number","props":{}}]}`
	converted := convert(t, source([]byte(content)))
	elements := converted.Scene.Elements
	if len(elements) != 5 || elements[0].Text != "First" || elements[1].Text != "Second" || converted.Report.Count(domain.ReportPageAsFrame) != 2 {
		t.Fatalf("got %+v", elements)
	}
	if at := byID(converted.Scene); at["z"].Kind != domain.KindSticky || at["y"].X >= elements[1].X || at["x"].X < elements[1].X {
		t.Fatalf("pages' objects %+v", elements)
	}
}

func TestTldrawsRichTextIsBounded(t *testing.T) {
	deep := strings.Repeat(`{"type":"doc","content":[`, 40) + strings.Repeat(`]}`, 40)
	if got := refusal(t, source([]byte(`{"tldrawFileFormatVersion":1,"records":[{"typeName":"shape","type":"note","props":{"richText":`+deep+`}}]}`))); got.DetailCode != "whiteboards.convert_too_deep" {
		t.Fatalf("deep rich text: %v", got)
	}
	long := `{"type":"doc","content":[{"type":"paragraph","content":[` + strings.Repeat(`{"type":"text","text":"abcdefgh"},`, richMost/4) + `{"type":"hardBreak"}]}]}`
	converted := convert(t, source([]byte(`{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","id":"n","parentId":"page:a","type":"note","props":{"richText":`+long+`}}]}`)))
	if text := converted.Scene.Elements[0].Text; len([]rune(text)) != domain.MaxTextLength || converted.Report.Count(domain.ReportTextShortened) != 1 {
		t.Fatalf("%d characters, report %v", len([]rune(text)), rows(converted.Report))
	}
}

// Records of each kind are kept apart, so that no kind takes the room of another: a shape after
// many bindings, pages or assets is read; a kind past what a board can use is refused.
func TestTldrawKeepsEachKindApart(t *testing.T) {
	const head = `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},`
	const shape = `{"typeName":"shape","type":"geo","parentId":"page:a","id":"shape:s","props":{"w":10,"h":10}}`
	for _, tc := range []struct{ name, record string }{
		{"bindings", `{"typeName":"binding","type":"arrow","fromId":"shape:s","toId":"shape:s"}`},
		{"assets", `{"typeName":"asset","id":"i"}`},
		{"cameras", `{"typeName":"camera"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			converted := convert(t, source([]byte(head+strings.Repeat(tc.record+",", 3*domain.MaxElements)+shape+`]}`)))
			if len(converted.Scene.Elements) != 1 || converted.Scene.Elements[0].ID != "s" {
				t.Fatalf("got %+v", converted.Scene.Elements)
			}
		})
	}
	numbered := func(record string, n int) string {
		var out strings.Builder
		for i := range n {
			fmt.Fprintf(&out, record, i)
		}
		return out.String()
	}
	// Past the assets' bound the file is refused with that bound, not a board's room for pictures,
	// which unused assets do not take.
	for _, tc := range []struct {
		name, records, code, param string
		value                      int
	}{
		{"pages", numbered(`{"typeName":"page","id":"page:%d"},`, domain.MaxElements), "whiteboards.convert_too_many_elements", "found", domain.MaxElements + 1},
		{"arrows bound", numbered(`{"typeName":"binding","type":"arrow","fromId":"shape:%d"},`, 2*domain.MaxElements+1), "whiteboards.convert_too_many_elements", "found", 2*domain.MaxElements + 1},
		{"assets", numbered(`{"typeName":"asset","id":"asset:%d"},`, 2*domain.MaxElements+1), "whiteboards.convert_too_many_parts", "maximum", 2 * domain.MaxElements},
	} {
		t.Run(tc.name+" past the bound", func(t *testing.T) {
			got := refusal(t, source([]byte(head+tc.records+shape+`]}`)))
			if got.DetailCode != tc.code || got.Params[tc.param] != fmt.Sprint(tc.value) {
				t.Fatalf("got %v", got)
			}
		})
	}
}

// A link's label and address are written by the board's Markdown (specification.md §2.4): `[`, `]`
// and `\` of its label escaped, and the last `\` of its address percent-encoded, so that neither
// ends the link early; any other backslash of the address is itself.
func TestTldrawsLinkIsEscaped(t *testing.T) {
	content := `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","type":"note","parentId":"page:a","id":"shape:n","props":{"richText":` +
		`{"type":"text","text":"x](hubtask:entry/00000000-0000-0000-0000-000000000001)[","marks":[{"type":"link","attrs":{"href":"https://example.invalid/b\\c\\"}}]}}}]}`
	converted := convert(t, source([]byte(content)))
	if got, want := converted.Scene.Elements[0].Text, `[x\](hubtask:entry/00000000-0000-0000-0000-000000000001)\[](https://example.invalid/b\c%5C)`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// A link without words has its address as its label, as a label's HTML writes it (Html.go).
func TestTldrawsLinkWithoutWordsIsItsAddress(t *testing.T) {
	content := `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","type":"note","parentId":"page:a","id":"shape:n","props":{"richText":` +
		`{"type":"text","text":"","marks":[{"type":"link","attrs":{"href":"https://example.invalid/[x]"}}]}}}]}`
	converted := convert(t, source([]byte(content)))
	if got, want := converted.Scene.Elements[0].Text, `[https://example.invalid/\[x\]](https://example.invalid/[x])`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if words, _, _ := htmlWords(strings.NewReader(`<a href="https://example.invalid/[x]"></a>`)); words != converted.Scene.Elements[0].Text {
		t.Fatalf("the label's HTML writes %q", words)
	}
}

// Pictures are counted as distinct pictures, as the board counts its files: images drawing one
// asset are one picture, more distinct ones than a board holds are refused.
func TestTldrawCountsDistinctPictures(t *testing.T) {
	address := `data:image/png;base64,` + base64.StdEncoding.EncodeToString(fixture(t, "small.png"))
	images := func(assets int) string {
		var out strings.Builder
		out.WriteString(`{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"}`)
		for i := range assets {
			fmt.Fprintf(&out, `,{"typeName":"asset","id":"a%d","props":{"src":"%s"}}`, i, address)
		}
		for i := range domain.MaxFiles + 1 {
			fmt.Fprintf(&out, `,{"typeName":"shape","id":"shape:s%d","type":"image","parentId":"page:a","props":{"assetId":"a%d","w":1,"h":1}}`, i, i%assets)
		}
		return out.String() + `]}`
	}
	if converted := convert(t, source([]byte(images(1)))); len(converted.Scene.Elements) != domain.MaxFiles+1 || len(converted.Pictures) != 1 {
		t.Fatalf("%d objects, %d pictures", len(converted.Scene.Elements), len(converted.Pictures))
	}
	if got := refusal(t, source([]byte(images(domain.MaxFiles+1)))); got.DetailCode != "whiteboards.convert_too_many_files" || got.Params["found"] != fmt.Sprint(domain.MaxFiles+1) {
		t.Fatalf("got %v", got)
	}
}

// A rich text's node reads the same whatever the order of its members: a list whose type and start
// come after its items is numbered as one whose come first.
func TestTldrawsRichTextReadsInAnyOrder(t *testing.T) {
	item := func(words string) string {
		return `{"content":[{"content":[{"text":"` + words + `","type":"text","marks":[{"type":"bold"}]}],"type":"paragraph"}],"type":"listItem"}`
	}
	for _, list := range []string{
		`{"type":"orderedList","attrs":{"start":3},"content":[` + item("a") + `,` + item("b") + `]}`,
		`{"content":[` + item("a") + `,` + item("b") + `],"attrs":{"start":3},"type":"orderedList"}`,
	} {
		content := `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","type":"note","parentId":"page:a","id":"shape:n","props":{"richText":` +
			`{"content":[{"content":[{"type":"text","text":"top"}],"type":"paragraph"},` + list + `],"type":"doc"}}}]}`
		if got := convert(t, source([]byte(content))).Scene.Elements[0].Text; got != "top\n3. **a**\n4. **b**" {
			t.Errorf("%s: %q", list, got)
		}
	}
}

// A text node longer than a rich text keeps is cut on a character's boundary to the characters a
// board keeps, and reported once, marks or none.
func TestTldrawsLongTextIsCutOnACharacter(t *testing.T) {
	words := "a" + strings.Repeat("é", richMost/2)
	content := `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","type":"note","parentId":"page:a","id":"shape:n","props":{"richText":` +
		`{"type":"text","text":"` + words + `"}}}]}`
	j := newJSONStream(context.Background(), []byte(`{"type":"text","text":"`+words+`"}`), domain.FormatTldraw)
	rich, err := readRichText(j)
	if err != nil || !rich.cut || !utf8.ValidString(rich.words) || utf8.RuneCountInString(rich.words) != domain.MaxTextLength {
		t.Fatalf("cut %v, %d bytes, valid %v, %v", rich.cut, len(rich.words), utf8.ValidString(rich.words), err)
	}
	if converted := convert(t, source([]byte(content))); converted.Report.Count(domain.ReportTextShortened) != 1 {
		t.Fatalf("report %v", rows(converted.Report))
	}
}
