// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// asWritten is a normaliser that leaves words as they are; the fixtures are in normal form C.
type asWritten struct{}

func (asWritten) NFC(text string) string  { return text }
func (asWritten) NFKC(text string) string { return text }

const uploadLimit = 64 << 20

func source(content []byte) repository.ConvertSource {
	return repository.ConvertSource{Content: content, Uploaded: true, HeadRow: true, MaxFileBytes: uploadLimit, Text: asWritten{}}
}

func fixture(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func convert(t *testing.T, s repository.ConvertSource) repository.Converted {
	t.Helper()
	converted, err := New().Convert(context.Background(), s)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if err := judged(converted); err != nil {
		t.Fatalf("the result is no valid scene: %v", err)
	}
	return converted
}

func refusal(t *testing.T, s repository.ConvertSource) *shared.Error {
	t.Helper()
	_, err := New().Convert(context.Background(), s)
	if err == nil {
		t.Fatal("converted; want a refusal")
	}
	return shared.AsError(err)
}

func byID(scene domain.Scene) map[string]domain.Element {
	out := map[string]domain.Element{}
	for _, e := range scene.Elements {
		out[e.ID] = e
	}
	return out
}

func rows(report domain.Report) map[domain.ReportCode]int {
	out := map[domain.ReportCode]int{}
	for _, row := range append(report.Approximated(), report.LeftOut()...) {
		out[row.Code] = row.Count
	}
	return out
}

func TestNativeVersionOneAndTwoAreRead(t *testing.T) {
	one := convert(t, source(fixture(t, "native-v1.json")))
	at := byID(one.Scene)
	if one.Format != domain.FormatNative || one.Title != "Retro" || len(one.Scene.Elements) != 4 {
		t.Fatalf("version 1: %s %q %d", one.Format, one.Title, len(one.Scene.Elements))
	}
	if at["n1"].Colour != shared.LabelTokenAmber || at["s1"].Shape != domain.ShapeDiamond || at["c1"].From != "n1" || at["c1"].Route != domain.RouteElbow {
		t.Fatalf("version 1 members: %+v", one.Scene.Elements)
	}
	if at["p1"].Media != "0192f000-0000-7000-8000-0000000000aa" || one.Scene.Version() != 1 {
		t.Fatalf("a picture keeps its file: %+v", at["p1"])
	}

	two := convert(t, source(fixture(t, "native-v2.json")))
	at = byID(two.Scene)
	s := at["s1"]
	if s.Shape != domain.ShapeHexagon || s.StrokeColour != shared.LabelTokenBlue || s.Fill != domain.FillNone || s.Rotation != 15 ||
		s.TextSize != 24 || s.TextAlign != domain.AlignLeft || s.StrokeWidth != domain.StrokeThick || s.StrokeStyle != domain.StrokeDashed {
		t.Fatalf("a shape of version 2: %+v", s)
	}
	if table := at["t1"]; table.Rows != 2 || table.Cols != 2 || table.Cells[1][0] != "Ana" || table.ColWidths[1] != 220 {
		t.Fatalf("table %+v", table)
	}
	if c := at["c1"]; c.FromSide != domain.SideRight || c.Start != domain.HeadCircle || c.End != domain.HeadTriangle {
		t.Fatalf("connector %+v", c)
	}
	if at["f1"].Slide != 1 || at["k1"].Points[1] != (domain.Point{X: 40, Y: 20}) {
		t.Fatalf("frame or stroke: %+v %+v", at["f1"], at["k1"])
	}
	// A marker has no line style: one an older file carries is not read.
	if k := at["k2"]; k.Pen != domain.PenHighlighter || k.StrokeStyle != "" {
		t.Fatalf("a marker keeps a line style: %+v", k)
	}
	if _, kept := at["w1"]; kept || at["c2"].From != "" || at["c2"].To != "s1" {
		t.Fatalf("an unknown kind is left out and frees its connector's end: %+v", at["c2"])
	}
	if got := two.Report.LeftOut(); len(got) != 1 || got[0].Code != domain.ReportUnknownElementLeftOut || got[0].Sources[0] != "WIDGET" {
		t.Fatalf("report %+v", got)
	}
}

// pack writes a package as specification.md §2.9 describes it.
func pack(t testing.TB, document string, entries map[string][]byte) []byte {
	t.Helper()
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	board, _ := writer.Create(packageBoard)
	_, _ = board.Write([]byte(document))
	for name, data := range entries {
		entry, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = entry.Write(data)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func hashOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

const packagedBoard = `{"format":"hubtask.whiteboard","version":2,"title":"Moved","elements":[
 {"id":"a","kind":"IMAGE","x":0,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a1"},
 {"id":"b","kind":"IMAGE","x":10,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a1"},
 {"id":"c","kind":"FILE","x":20,"y":0,"width":100,"height":60,"media_id":"0192f000-0000-7000-8000-0000000000a2"}],
 "files":[{"media_id":"0192f000-0000-7000-8000-0000000000a1","name":"week.png","content_type":"image/png","byte_size":73,"path":"files/%s","sha256":"%s"},
          {"media_id":"0192f000-0000-7000-8000-0000000000a2","name":"plan.pdf","content_type":"application/pdf","byte_size":69,"path":"files/%s","sha256":"%s"}]}`

func TestAPackageIsReadWithItsPictures(t *testing.T) {
	png, pdf := fixture(t, "small.png"), fixture(t, "card.pdf")
	document := fmt.Sprintf(packagedBoard, hashOf(png), hashOf(png), hashOf(pdf), hashOf(pdf))
	converted := convert(t, source(pack(t, document, map[string][]byte{
		"files/" + hashOf(png): png, "files/" + hashOf(pdf): pdf, "../outside.txt": []byte("x"), "notes.txt": []byte("y"),
	})))
	if converted.Format != domain.FormatNativePackage || converted.Title != "Moved" || len(converted.Pictures) != 2 {
		t.Fatalf("%s %q, %d pictures", converted.Format, converted.Title, len(converted.Pictures))
	}
	at := byID(converted.Scene)
	first := converted.Pictures[0]
	if at["a"].Media != shared.ID(first.Ref) || at["b"].Media != shared.ID(first.Ref) || !bytes.Equal(first.Bytes, png) ||
		first.ClaimedType != "image/png" || first.Name != "week.png" {
		t.Fatalf("one picture for both objects: %+v / %+v %+v", first.Ref, at["a"], at["b"])
	}
	if at["c"].Media != shared.ID(converted.Pictures[1].Ref) {
		t.Fatalf("the file card names its file: %+v", at["c"])
	}
	if got := rows(converted.Report); got[domain.ReportPackageEntryLeftOut] != 2 {
		t.Fatalf("entries left out: %+v", got)
	}
}

func TestAPackagesDamagedFileIsLeftOut(t *testing.T) {
	png, pdf := fixture(t, "small.png"), fixture(t, "card.pdf")
	document := fmt.Sprintf(packagedBoard, hashOf(png), hashOf(png), hashOf(pdf), hashOf(pdf))
	converted := convert(t, source(pack(t, document, map[string][]byte{
		"files/" + hashOf(png): append([]byte{}, pdf...), "files/" + hashOf(pdf): pdf,
	})))
	if len(converted.Pictures) != 1 || byID(converted.Scene)["a"].Media != "0192f000-0000-7000-8000-0000000000a1" {
		t.Fatalf("the damaged picture is not carried: %+v", converted.Pictures)
	}
	left := converted.Report.LeftOut()
	if len(left) != 1 || left[0].Code != domain.ReportFileDamaged || len(left[0].ElementIDs) != 2 {
		t.Fatalf("report %+v", left)
	}
}

func TestAPackageOfTooManyEntriesIsRefused(t *testing.T) {
	entries := map[string][]byte{}
	for i := range domain.MaxPackageEntries {
		entries[fmt.Sprintf("extra/%d", i)] = nil
	}
	if got := refusal(t, source(pack(t, `{"format":"hubtask.whiteboard","version":2,"elements":[]}`, entries))); got.DetailCode != "whiteboards.convert_too_many_parts" {
		t.Fatalf("got %v", got)
	}
}

// UC-CNV-11 check 7: an archive is bounded by what it yields.
func TestAZipIsBoundedByWhatItYields(t *testing.T) {
	// A board whose entry declares a few bytes and inflates past the bound of a package's board.
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	board, _ := writer.Create(packageBoard)
	_, _ = board.Write([]byte(`{"format":"hubtask.whiteboard","version":2,"title":"`))
	_, _ = board.Write(bytes.Repeat([]byte("a"), domain.MaxDocumentYield))
	_, _ = board.Write([]byte(`","elements":[]}`))
	_ = writer.Close()
	data := out.Bytes()
	if len(data) > 1<<20 {
		t.Fatalf("the bomb is %d bytes; it should be small", len(data))
	}
	if got := refusal(t, source(data)); got.DetailCode != "whiteboards.convert_too_large" {
		t.Fatalf("got %v", got)
	}

	// A file entry larger than a file may be, though its central directory claims it small.
	png := fixture(t, "small.png")
	document := fmt.Sprintf(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"a","kind":"IMAGE","x":0,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a1"}],
	 "files":[{"media_id":"0192f000-0000-7000-8000-0000000000a1","path":"files/%s"}]}`, hashOf(png))
	small := source(pack(t, document, map[string][]byte{"files/" + hashOf(png): png}))
	small.MaxFileBytes = 10
	if got := refusal(t, small); got.DetailCode != "whiteboards.convert_too_large" {
		t.Fatalf("got %v", got)
	}

	// A nested ZIP is a file's bytes, never opened.
	inner := pack(t, `{"format":"hubtask.whiteboard","version":2,"elements":[]}`, nil)
	document = fmt.Sprintf(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"z","kind":"FILE","x":0,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a3"}],
	 "files":[{"media_id":"0192f000-0000-7000-8000-0000000000a3","path":"files/%s"}]}`, hashOf(inner))
	nested := convert(t, source(pack(t, document, map[string][]byte{"files/" + hashOf(inner): inner})))
	if len(nested.Pictures) != 1 || nested.Pictures[0].ClaimedType != "application/zip" {
		t.Fatalf("nested %+v", nested.Pictures)
	}
}

func TestHubtasksOwnSvgIsReadAsItsBoard(t *testing.T) {
	png := fixture(t, "small.png")
	document := `{"format":"hubtask.whiteboard","version":2,"title":"Drawn","elements":[
	 {"id":"n","kind":"STICKY","x":0,"y":0,"width":160,"height":160,"text":"Hi"},
	 {"id":"p","kind":"IMAGE","x":200,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a1"},
	 {"id":"q","kind":"IMAGE","x":300,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a2"},
	 {"id":"r","kind":"IMAGE","x":400,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a3"}]}`
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">` +
		base64.StdEncoding.EncodeToString([]byte(document)) + `</hubtask-board></metadata>` +
		`<g transform="rotate(10)"><image href="data:image/png;base64,` + base64.StdEncoding.EncodeToString(png) + `" data-hubtask-id="p"/></g>` +
		`<image href="data:image/png;base64,` + base64.StdEncoding.EncodeToString([]byte("<html>not a picture</html>")) + `" data-hubtask-id="q"/>` +
		`<image href="https://example.invalid/r.png" data-hubtask-id="r"/></svg>`
	converted := convert(t, source([]byte(svg)))
	at := byID(converted.Scene)
	if converted.Format != domain.FormatNativeSvg || converted.Title != "Drawn" || at["n"].Text != "Hi" {
		t.Fatalf("%s %q %+v", converted.Format, converted.Title, at["n"])
	}
	if len(converted.Pictures) != 1 || at["p"].Media != shared.ID(converted.Pictures[0].Ref) || !bytes.Equal(converted.Pictures[0].Bytes, png) {
		t.Fatalf("the picture comes from its image: %+v", converted.Pictures)
	}
	if got := rows(converted.Report); got[domain.ReportPictureUnreadable] != 1 || got[domain.ReportRemotePictureLeftOut] != 1 {
		t.Fatalf("report %+v", got)
	}
	if at["q"].Media != "0192f000-0000-7000-8000-0000000000a2" {
		t.Fatalf("a picture not carried keeps its file: %+v", at["q"])
	}
}

// boardFirstSvg is the export's own shape (specification.md §2.9): the board as the root's first
// child, then the drawing.
func boardFirstSvg(document, drawing string) []byte {
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">` +
		base64.StdEncoding.EncodeToString([]byte(document)) + `</hubtask-board></metadata>` + drawing + `</svg>`)
}

const pictureBoard = `{"format":"hubtask.whiteboard","version":2,"elements":[
 {"id":"n","kind":"STICKY","x":0,"y":0,"width":160,"height":160,"text":"Hi"},
 {"id":"p","kind":"IMAGE","x":200,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a1"}]}`

// D-05: a full board's own SVG, its drawing past the XML element bound, comes back: the board read
// to its end, the drawing scanned only for the pictures the board names.
func TestAFullBoardsSvgComesBack(t *testing.T) {
	png := fixture(t, "small.png")
	drawing := strings.Repeat(`<text><tspan>a</tspan></text>`, domain.MaxXMLElements) +
		`<image href="data:image/png;base64,` + base64.StdEncoding.EncodeToString(png) + `" data-hubtask-id="p"/>`
	converted := convert(t, source(boardFirstSvg(pictureBoard, drawing)))
	at := byID(converted.Scene)
	if converted.Format != domain.FormatNativeSvg || at["n"].Text != "Hi" {
		t.Fatalf("read as %s, the note %+v", converted.Format, at["n"])
	}
	if len(converted.Pictures) != 1 || at["p"].Media != shared.ID(converted.Pictures[0].Ref) || !bytes.Equal(converted.Pictures[0].Bytes, png) {
		t.Fatalf("the picture comes from its image: %+v", converted.Pictures)
	}
}

// An image written with a prefix is found by its local name, as the walk of a board not first finds it.
func TestAPrefixedPictureTagIsRead(t *testing.T) {
	png := fixture(t, "small.png")
	converted := convert(t, source(boardFirstSvg(pictureBoard,
		`<svg:image xmlns:svg="http://www.w3.org/2000/svg" svg:href="data:image/png;base64,`+base64.StdEncoding.EncodeToString(png)+`" data-hubtask-id="p"/>`)))
	if len(converted.Pictures) != 1 || !bytes.Equal(converted.Pictures[0].Bytes, png) {
		t.Fatalf("a prefixed picture was not read: %+v", converted.Pictures)
	}
}

// An escaped id and address are read as the decoder reads them; a tag that is not well formed is
// passed over, as a drawing's damage is.
func TestAPictureTagIsReadAsXML(t *testing.T) {
	broken := base64.StdEncoding.EncodeToString(fixture(t, "small.png"))
	wellFormed := fixture(t, "picture.png")
	converted := convert(t, source(boardFirstSvg(pictureBoard,
		`<image href="data:image/png;base64,`+broken+`" data-hubtask-id="p" broken/>`+
			`<image href='&#x64;ata:image/png;base64,`+base64.StdEncoding.EncodeToString(wellFormed)+`' data-hubtask-id = '&#112;'/>`)))
	if len(converted.Pictures) != 1 || !bytes.Equal(converted.Pictures[0].Bytes, wellFormed) {
		t.Fatalf("the second, well-formed tag gives the picture: %+v", converted.Pictures)
	}
	if byID(converted.Scene)["p"].Media != shared.ID(converted.Pictures[0].Ref) {
		t.Fatalf("the picture belongs to the id written with a reference: %+v", byID(converted.Scene)["p"])
	}
}

func TestAPictureTagInACommentIsNotRead(t *testing.T) {
	png := base64.StdEncoding.EncodeToString(fixture(t, "small.png"))
	converted := convert(t, source(boardFirstSvg(pictureBoard,
		`<!-- <image href="data:image/png;base64,`+png+`" data-hubtask-id="p"/> --><![CDATA[<image href="data:image/png;base64,`+png+`" data-hubtask-id="p"/>]]>`)))
	if len(converted.Pictures) != 0 || byID(converted.Scene)["p"].Media != "0192f000-0000-7000-8000-0000000000a1" {
		t.Fatalf("a commented picture was read: %+v", converted.Pictures)
	}
}

func TestAPictureOfAnIdTheBoardDoesNotNameIsNotKept(t *testing.T) {
	png := base64.StdEncoding.EncodeToString(fixture(t, "small.png"))
	converted := convert(t, source(boardFirstSvg(pictureBoard, `<image href="data:image/png;base64,`+png+`" data-hubtask-id="z"/>`)))
	if len(converted.Pictures) != 0 {
		t.Fatalf("a picture the board does not name was kept: %+v", converted.Pictures)
	}
}

func TestADeclarationAfterTheBoardIsStillRefused(t *testing.T) {
	for _, drawing := range []string{`<!DOCTYPE svg>`, `<!ENTITY x "y">`} {
		if got := refusal(t, source(boardFirstSvg(pictureBoard, drawing))); got.DetailCode != "whiteboards.convert_file_unsafe" {
			t.Errorf("%s after the board answered %v, want convert_file_unsafe", drawing, got)
		}
	}
}

// UC-CNV-11 check 4: an outline becomes a tree of shapes joined by connectors, laid out to the right.
func TestMarkdownListsBecomeTrees(t *testing.T) {
	converted := convert(t, source(fixture(t, "outline.md")))
	var shapes, links []domain.Element
	for _, e := range converted.Scene.Elements {
		if e.Kind == domain.KindShape {
			shapes = append(shapes, e)
		} else {
			links = append(links, e)
		}
	}
	words := make([]string, len(shapes))
	for i, s := range shapes {
		words[i] = s.Text
	}
	want := "Launch|Product|Pricing with a second line|Packaging|Marketing|Site|Risks|Late hiring"
	if strings.Join(words, "|") != want || len(links) != len(shapes)-1 {
		t.Fatalf("got %q, %d connectors", strings.Join(words, "|"), len(links))
	}
	at := byID(converted.Scene)
	parentOf := map[string]string{}
	for _, link := range links {
		parentOf[at[link.To].Text] = at[link.From].Text
	}
	for child, parent := range map[string]string{"Pricing with a second line": "Product", "Site": "Marketing", "Risks": "Launch", "Late hiring": "Risks"} {
		if parentOf[child] != parent {
			t.Errorf("%s under %q, want %q", child, parentOf[child], parent)
		}
	}
	if shapes[0].X != 0 || shapes[1].X != 300 || shapes[2].X != 600 {
		t.Fatalf("laid out to the right: %v %v %v", shapes[0].X, shapes[1].X, shapes[2].X)
	}
}

func TestOpmlIsRead(t *testing.T) {
	converted := convert(t, source(fixture(t, "outline.opml")))
	var words []string
	for _, e := range converted.Scene.Elements {
		if e.Kind == domain.KindShape {
			words = append(words, e.Text)
		}
	}
	if converted.Format != domain.FormatOpml || converted.Title != "Reading list" || strings.Join(words, "|") != "Books|**Dune** again|Solaris|Articles" {
		t.Fatalf("%s %q %q", converted.Format, converted.Title, words)
	}
	got := rows(converted.Report)
	if got[domain.ReportRichTextPlain] != 1 || got[domain.ReportDataLeftOut] != 1 {
		t.Fatalf("report %+v", got)
	}
}

func TestFreemindIsRead(t *testing.T) {
	converted := convert(t, source(fixture(t, "mindmap.mm")))
	at := byID(converted.Scene)
	root, train, hotel := at["ID_root"], at["ID_a"], at["ID_b"]
	if root.Text != "Trip" || train.Text != "Train" || hotel.Text != "**Hotel** by the *sea*" {
		t.Fatalf("words %q %q %q", root.Text, train.Text, hotel.Text)
	}
	if root.Colour != shared.LabelTokenRed || root.StrokeColour != shared.LabelTokenBlue {
		t.Fatalf("colours %+v", root)
	}
	var dashed int
	for _, e := range converted.Scene.Elements {
		if e.Kind == domain.KindConnector && e.StrokeStyle == domain.StrokeDashed && e.From == "ID_a" && e.To == "ID_b" && e.End == domain.HeadArrow {
			dashed++
		}
	}
	if dashed != 1 {
		t.Fatal("the arrow link is a dashed connector with an arrow")
	}
	got := rows(converted.Report)
	for code, want := range map[domain.ReportCode]int{
		domain.ReportNodeNoteLeftOut: 1, domain.ReportIconLeftOut: 1, domain.ReportLayoutRedone: 1, domain.ReportColourNearest: 2,
	} {
		if got[code] != want {
			t.Errorf("%s: %d, want %d", code, got[code], want)
		}
	}
}

// An arrow link starts at the node that holds it, whether or not that node carries an ID: only
// its destination is named by one.
func TestAFreemindArrowFromANodeWithoutAnIDIsDrawn(t *testing.T) {
	converted := convert(t, source([]byte(`<map><node TEXT="Trip"><node TEXT="Train" ID="train"/><node TEXT="Budget"><arrowlink DESTINATION="train"/></node></node></map>`)))
	var budget string
	for _, e := range converted.Scene.Elements {
		if e.Kind == domain.KindShape && e.Text == "Budget" {
			budget = e.ID
		}
	}
	for _, e := range converted.Scene.Elements {
		if e.Kind == domain.KindConnector && e.StrokeStyle == domain.StrokeDashed && e.From == budget && e.To == "train" {
			return
		}
	}
	t.Fatalf("no dashed connector from Budget to Train: %+v", converted.Scene.Elements)
}

func TestXmindIsRead(t *testing.T) {
	converted := convert(t, source(fixture(t, "mindmap.xmind")))
	var frames, words []string
	for _, e := range converted.Scene.Elements {
		switch e.Kind {
		case domain.KindFrame:
			frames = append(frames, e.Text)
		case domain.KindShape:
			words = append(words, e.Text)
		}
	}
	if converted.Format != domain.FormatXmind || strings.Join(frames, "|") != "Ideas|Tasks" || strings.Join(words, "|") != "Garden|Tomatoes|Herbs|Later|Week|Dig" {
		t.Fatalf("%s frames %q words %q", converted.Format, frames, words)
	}
	at := byID(converted.Scene)
	if at["root2"].Y <= at["d1"].Y+at["d1"].Height {
		t.Fatalf("the second sheet stands below the first: %+v", at["root2"])
	}
	got := rows(converted.Report)
	for code, want := range map[domain.ReportCode]int{
		domain.ReportNodeNoteLeftOut: 1, domain.ReportIconLeftOut: 2, domain.ReportPageAsFrame: 2,
	} {
		if got[code] != want {
			t.Errorf("%s: %d, want %d", code, got[code], want)
		}
	}
}

func TestXmindEightIsUnsupported(t *testing.T) {
	if got := refusal(t, source(fixture(t, "xmind8.xmind"))); got.DetailCode != "whiteboards.convert_format_unsupported" || got.Params["format"] != "XMIND_8" {
		t.Fatalf("got %v %v", got, got.Params)
	}
}

// §6.2: a ZIP is a package only by its `hubtask-board.json` entry. One whose directory cannot be
// read (a damaged archive, or the local header alone) names none, so it is another ZIP, never a
// Hubtask package that cannot be read.
func TestAZipWithoutADirectoryIsAnotherZip(t *testing.T) {
	headerOnly := append([]byte("PK\x03\x04"), make([]byte, 200)...)
	if got := refusal(t, source(headerOnly)); got.DetailCode != "whiteboards.convert_format_unsupported" || got.Params["format"] != "ZIP" {
		t.Fatalf("got %v %v", got, got.Params)
	}
}

// UC-CNV-11 check 4: values become a table, a note per row or a note per cell, as chosen.
func TestValuesBecomeATableOrNotes(t *testing.T) {
	csv := fixture(t, "values.csv")
	table := convert(t, source(csv)).Scene.Elements
	if len(table) != 1 || table[0].Kind != domain.KindTable || table[0].Rows != 3 || table[0].Cols != 3 ||
		table[0].Cells[1][1] != "Web, App" || table[0].Width != 480 || table[0].Height != 120 || table[0].NoHead {
		t.Fatalf("table %+v", table)
	}
	noHead := source(csv)
	noHead.HeadRow = false
	if got := convert(t, noHead).Scene.Elements[0]; !got.NoHead {
		t.Fatal("a table without a head row says so")
	}
	perRow := source(csv)
	perRow.ValuesAs = domain.ValuesAsNotePerRow
	notes := convert(t, perRow).Scene.Elements
	if len(notes) != 2 || notes[0].Text != "Ana\nWeb, App\nyes" || notes[1].X != 180 {
		t.Fatalf("notes per row %+v", notes)
	}
	perCell := source(fixture(t, "values.tsv"))
	perCell.ValuesAs = domain.ValuesAsNotePerCell
	converted := convert(t, perCell)
	cells := converted.Scene.Elements
	if converted.Format != domain.FormatTSV || len(cells) != 3 || cells[1].X != 180 || cells[2].Y != 180 {
		t.Fatalf("notes per cell %+v", cells)
	}
	var wide strings.Builder
	for range 101 {
		wide.WriteString("a,b\n")
	}
	if got := refusal(t, source([]byte(wide.String()))); got.DetailCode != "whiteboards.convert_table_too_large" || got.Params["rows"] != "101" {
		t.Fatalf("got %v %v", got, got.Params)
	}
}

func TestPlainTextBecomesNotes(t *testing.T) {
	converted := convert(t, source(fixture(t, "notes.txt")))
	notes := converted.Scene.Elements
	if converted.Format != domain.FormatPlainText || len(notes) != 3 || notes[2].Text != "Plan the week" || notes[1].X != 180 {
		t.Fatalf("%s %+v", converted.Format, notes)
	}
	var many strings.Builder
	for i := range 5001 {
		fmt.Fprintf(&many, "note %d\n", i)
	}
	if got := refusal(t, source([]byte(many.String()))); got.DetailCode != "whiteboards.convert_too_many_elements" || got.Params["found"] != "5001" {
		t.Fatalf("got %v %v", got, got.Params)
	}
}

// UC-CNV-11 check 6: words over 2,000 characters are shortened and named in the report.
func TestLongWordsAreShortenedAndReported(t *testing.T) {
	converted := convert(t, source([]byte(strings.Repeat("x", 2100)+"\nshort\n")))
	if len([]rune(converted.Scene.Elements[0].Text)) != 2000 {
		t.Fatal("the long note is shortened")
	}
	row := converted.Report.Approximated()[0]
	if row.Code != domain.ReportTextShortened || row.Count != 1 || row.ElementIDs[0] != converted.Scene.Elements[0].ID {
		t.Fatalf("row %+v", row)
	}
}

func TestAPictureBecomesItsImage(t *testing.T) {
	big := convert(t, source(fixture(t, "picture.png"))).Scene.Elements[0]
	if big.Kind != domain.KindImage || big.Width != 800 || big.Height != 200 || big.Media != repository.SourceRef {
		t.Fatalf("big %+v", big)
	}
	small := convert(t, source(fixture(t, "small.png"))).Scene.Elements[0]
	if small.Width != 4 || small.Height != 3 {
		t.Fatalf("small %+v", small)
	}
	svg := convert(t, source(fixture(t, "picture.svg")))
	if svg.Format != domain.FormatPicture || svg.Scene.Elements[0].Width != 320 {
		t.Fatalf("another SVG is a picture: %+v", svg)
	}
	inline := source(fixture(t, "picture.svg"))
	inline.Uploaded = false
	if got := refusal(t, inline); got.DetailCode != "whiteboards.convert_source_kind" {
		t.Fatalf("a picture given as text: %v", got)
	}
}

func TestAPdfBecomesItsCard(t *testing.T) {
	converted := convert(t, source(fixture(t, "card.pdf")))
	card := converted.Scene.Elements[0]
	if converted.Format != domain.FormatPDF || card.Kind != domain.KindFile || card.Media != repository.SourceRef ||
		converted.Report.LeftOut()[0].Code != domain.ReportPdfPagesLeftOut {
		t.Fatalf("%+v %+v", card, converted.Report.LeftOut())
	}
}

// D-04: a drawing cut off or damaged is recognised by the top-level members read before it stopped,
// as XML by its root, and refused as malformed naming its format; a text that does not begin like a
// drawing stays text (UC-CNV-11 check 2).
func TestADamagedDrawingIsRefusedAsItsFormat(t *testing.T) {
	for _, tc := range []struct {
		file   string
		format domain.Format
	}{
		{"excalidraw-cut-67.excalidraw", domain.FormatExcalidraw},
		{"excalidraw-cut-76.excalidraw", domain.FormatExcalidraw},
		{"excalidraw-cut-4000.excalidraw", domain.FormatExcalidraw},
		{"tldraw-cut-4000.tldr", domain.FormatTldraw},
		{"canvas-cut-68.canvas", domain.FormatJSONCanvas},
		{"canvas-cut-500.canvas", domain.FormatJSONCanvas},
	} {
		t.Run(tc.file, func(t *testing.T) {
			got := refusal(t, source(fixture(t, "damaged/"+tc.file)))
			if got.DetailCode != "whiteboards.convert_file_malformed" || got.Params["format"] != string(tc.format) {
				t.Errorf("answered %v, want convert_file_malformed of %s", got, tc.format)
			}
		})
	}
	for _, file := range []string{
		"text-starting-brace.txt", "markdown-details.md", "text-with-json-inside.txt", "html-fragment.txt",
		"code-snippet.txt", "package.json", "json-cut-in-key.json", "json-other-cut.json",
	} {
		t.Run(file, func(t *testing.T) {
			if got := convert(t, source(fixture(t, "damaged/"+file))); got.Format != domain.FormatPlainText {
				t.Errorf("read as %s, want plain text", got.Format)
			}
		})
	}
}

func TestTheKindIsRecognisedFromTheContent(t *testing.T) {
	png, pdf := fixture(t, "small.png"), fixture(t, "card.pdf")
	cases := []struct {
		name    string
		content []byte
		want    domain.Format
		refused string
	}{
		{"a package", pack(t, `{"format":"hubtask.whiteboard","version":2,"elements":[]}`, nil), domain.FormatNativePackage, ""},
		{"an XMind file", fixture(t, "mindmap.xmind"), domain.FormatXmind, ""},
		{"XMind 8", fixture(t, "xmind8.xmind"), "", "whiteboards.convert_format_unsupported"},
		{"another ZIP", func() []byte {
			var out bytes.Buffer
			w := zip.NewWriter(&out)
			_, _ = w.Create("readme.txt")
			_ = w.Close()
			return out.Bytes()
		}(), "", "whiteboards.convert_format_unsupported"},
		{"a PDF", pdf, domain.FormatPDF, ""},
		{"a PNG", png, domain.FormatPicture, ""},
		{"the native file after a BOM", append([]byte{0xef, 0xbb, 0xbf}, fixture(t, "native-v1.json")...), domain.FormatNative, ""},
		{"Excalidraw", []byte(`{"type":"excalidraw","elements":[]}`), domain.FormatExcalidraw, ""},
		{"Excalidraw's clipboard", []byte(`{"type":"excalidraw/clipboard","elements":[]}`), domain.FormatExcalidrawClipboard, ""},
		{"tldraw", []byte(`{"tldrawFileFormatVersion":1,"records":[]}`), domain.FormatTldraw, ""},
		{"JSON Canvas", []byte(`{"nodes":[],"edges":[]}`), domain.FormatJSONCanvas, ""},
		{"a DOCTYPE", fixture(t, "doctype.opml"), "", "whiteboards.convert_file_unsafe"},
		{"draw.io", []byte(`<mxfile><diagram/></mxfile>`), domain.FormatDrawio, ""},
		{"OPML", fixture(t, "outline.opml"), domain.FormatOpml, ""},
		{"FreeMind", fixture(t, "mindmap.mm"), domain.FormatFreemind, ""},
		{"another SVG", fixture(t, "picture.svg"), domain.FormatPicture, ""},
		{"TSV", fixture(t, "values.tsv"), domain.FormatTSV, ""},
		{"CSV", fixture(t, "values.csv"), domain.FormatCSV, ""},
		{"Markdown", fixture(t, "outline.md"), domain.FormatMarkdown, ""},
		{"plain text", fixture(t, "notes.txt"), domain.FormatPlainText, ""},
		{"no text", []byte{0xff, 0xfe, 0x00, 0x81}, "", "whiteboards.convert_format_unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			converted, err := New().Convert(context.Background(), source(c.content))
			if c.refused != "" {
				if got := shared.AsError(err); err == nil || got.DetailCode != c.refused {
					t.Fatalf("got %v, want %s", err, c.refused)
				}
				return
			}
			if err != nil || converted.Format != c.want {
				t.Fatalf("got %s, %v; want %s", converted.Format, err, c.want)
			}
		})
	}
}

func TestAFormatNamedIsHeldToItsContent(t *testing.T) {
	named := source(fixture(t, "outline.md"))
	named.Format = domain.FormatOpml
	if got := refusal(t, named); got.DetailCode != "whiteboards.convert_file_malformed" || got.Params["format"] != "OPML" {
		t.Fatalf("got %v", got)
	}
	named = source(fixture(t, "values.csv"))
	named.Format = domain.FormatPlainText
	if converted := convert(t, named); len(converted.Scene.Elements) != 3 {
		t.Fatal("a format named skips recognising the kind")
	}
}

// UC-CNV-11 check 7: an XML file that declares a document type or an entity is refused unsafe.
func TestADoctypeIsRefused(t *testing.T) {
	for _, content := range []string{
		string(fixture(t, "doctype.opml")),
		`<map><!doctype x><node TEXT="a"/></map>`,
		`<?xml version="1.0"?><!ENTITY x SYSTEM "file:///etc/passwd"><opml/>`,
	} {
		named := source([]byte(content))
		if got := refusal(t, named); got.DetailCode != "whiteboards.convert_file_unsafe" {
			t.Fatalf("%q: got %v", content, got)
		}
		named.Format = domain.FormatFreemind
		if got := refusal(t, named); got.DetailCode != "whiteboards.convert_file_unsafe" {
			t.Fatalf("named %q: got %v", content, got)
		}
	}
	if got := refusal(t, source([]byte(`<opml><body><outline text="&undefined;"/></body></opml>`))); got.DetailCode != "whiteboards.convert_file_malformed" {
		t.Fatalf("an entity XML does not define: %v", got)
	}
}

// TestADeclarationIsLookedForWithoutACopy: an XML document's declarations are found in any case
// without a lowered copy of the document, which a carried board's megabytes made twice.
func TestADeclarationIsLookedForWithoutACopy(t *testing.T) {
	for _, tc := range []struct {
		text  string
		found bool
	}{
		{"<!DOCTYPE x>", true}, {"<!doctype x>", true}, {"<!EnTiTy x>", true}, {"a <! entity", false},
		{"<!-- doctype -->", false}, {"<!", false}, {"<!DOCTYP", false}, {"<<!ENTITY", true},
	} {
		if got := declaresTypes([]byte(tc.text)); got != tc.found {
			t.Errorf("%q: found %v", tc.text, got)
		}
	}
	data := bytes.Repeat([]byte("<!-- a --><svg/>"), 1<<16)
	if allocations := testing.AllocsPerRun(3, func() { declaresTypes(data) }); allocations > 0 {
		t.Fatalf("looking allocated %.0f times", allocations)
	}
}

func TestDeepNestingIsRefused(t *testing.T) {
	deepJSON := `{"format":"hubtask.whiteboard","version":2,"elements":` + strings.Repeat("[", 70) + strings.Repeat("]", 70) + `}`
	named := source([]byte(deepJSON))
	named.Format = domain.FormatNative
	if got := refusal(t, named); got.DetailCode != "whiteboards.convert_too_deep" {
		t.Fatalf("JSON: %v", got)
	}
	deepXML := `<opml><body>` + strings.Repeat(`<outline text="a">`, 70) + strings.Repeat(`</outline>`, 70) + `</body></opml>`
	if got := refusal(t, source([]byte(deepXML))); got.DetailCode != "whiteboards.convert_too_deep" {
		t.Fatalf("XML: %v", got)
	}
}

// TestAnXMLDocumentPastItsPartsIsRefusedBeforeItIsRead: an element of more attributes than
// MaxXMLAttributes, a document of more parts than MaxXMLParts or of more elements than
// MaxXMLElements is refused by its count, wherever it is read, before the decoder builds a part of
// it; comments, instructions and sections count, and a root of too many attributes is refused while
// the document is recognised.
func TestAnXMLDocumentPastItsPartsIsRefusedBeforeItIsRead(t *testing.T) {
	if !alone(t) {
		return
	}
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">`
	attributes := strings.Repeat(` a=""`, domain.MaxXMLAttributes+1)
	for _, tc := range []struct {
		name    string
		content string
		format  domain.Format
		maximum int
	}{
		{"an element's attributes", svg + `<g` + attributes + `/></svg>`, "", domain.MaxXMLAttributes},
		{"a root's attributes", `<svg` + attributes + `/>`, "", domain.MaxXMLAttributes},
		{"a root's attributes, not closed", `<opml` + attributes, "", domain.MaxXMLAttributes},
		{"an outline's attributes", `<opml><body><outline` + attributes + `/></body></opml>`, domain.FormatOpml, domain.MaxXMLAttributes},
		{"a node's attributes", `<map><node` + attributes + `/></map>`, domain.FormatFreemind, domain.MaxXMLAttributes},
		{"comments", svg + strings.Repeat(`x<!---->`, domain.MaxXMLParts) + `</svg>`, "", domain.MaxXMLParts},
		{"instructions", `<map>` + strings.Repeat(`<?a?>`, domain.MaxXMLParts) + `</map>`, domain.FormatFreemind, domain.MaxXMLParts},
		{"sections", `<opml>` + strings.Repeat(`<![CDATA[x]]>`, domain.MaxXMLParts) + `</opml>`, domain.FormatOpml, domain.MaxXMLParts},
		{"attributes of many elements", svg + strings.Repeat(`<g`+strings.Repeat(` a=""`, 10)+`/>`, domain.MaxXMLParts/11+1) + `</svg>`, domain.FormatNativeSvg, domain.MaxXMLParts},
		{"elements", svg + strings.Repeat(`<g/>`, domain.MaxXMLElements) + `</svg>`, "", domain.MaxXMLElements},
	} {
		t.Run(tc.name, func(t *testing.T) {
			named := source([]byte(tc.content))
			named.Format = tc.format
			total, got := allocated(named)
			if got == nil || got.DetailCode != "whiteboards.convert_too_many_parts" || got.Params["maximum"] != strconv.Itoa(tc.maximum) {
				t.Fatalf("answered %v", got)
			}
			if limit := uint64(1 << 20); total > limit {
				t.Fatalf("allocated %d KiB before refusing", total>>10)
			}
		})
	}
	t.Run("at the bounds", func(t *testing.T) {
		content := svg + `<g` + strings.Repeat(` a=""`, domain.MaxXMLAttributes) + `/>` +
			strings.Repeat(`<!---->`, domain.MaxXMLParts-domain.MaxXMLAttributes-3) + `</svg>`
		if converted := convert(t, source([]byte(content))); converted.Format != domain.FormatPicture {
			t.Fatalf("read as %s", converted.Format)
		}
	})
}

// TestABoardIsFoundByItsNamespaceWhereverItIsDeclared: the board an SVG carries is found by the
// namespace its name resolves to, declared on itself, on the metadata or on the root, by a prefix
// or as the default; a prefix that names another space, or none, is no board.
func TestABoardIsFoundByItsNamespaceWhereverItIsDeclared(t *testing.T) {
	board := base64.StdEncoding.EncodeToString([]byte(`{"format":"hubtask.whiteboard","version":2,"elements":[]}`))
	for _, tc := range []struct {
		name, root, metadata, element string
		format                        domain.Format
	}{
		{"by default on itself", ``, ``, `hubtask-board xmlns="urn:hubtask:whiteboard"`, domain.FormatNativeSvg},
		{"by a prefix on the metadata", ``, ` xmlns:h="urn:hubtask:whiteboard"`, `h:hubtask-board`, domain.FormatNativeSvg},
		{"by a prefix on the root", ` xmlns:h="urn:hubtask:whiteboard"`, ``, `h:hubtask-board`, domain.FormatNativeSvg},
		{"by a prefix declared again inside", ` xmlns:h="urn:hubtask:whiteboard"`, ` xmlns:h="urn:other"`, `h:hubtask-board`, domain.FormatPicture},
		{"by the drawing's default", ``, ``, `hubtask-board`, domain.FormatPicture},
		{"by a prefix nothing declares", ``, ``, `h:hubtask-board`, domain.FormatPicture},
	} {
		t.Run(tc.name, func(t *testing.T) {
			name, _, _ := strings.Cut(tc.element, " ")
			content := `<svg xmlns="http://www.w3.org/2000/svg"` + tc.root + `><metadata` + tc.metadata + `><` + tc.element + `>` +
				board + `</` + name + `></metadata></svg>`
			if converted := convert(t, source([]byte(content))); converted.Format != tc.format {
				t.Fatalf("read as %s, want %s", converted.Format, tc.format)
			}
		})
	}
}

// TestALabelIsReadToItsFirstMebibyte: a label's HTML past maxLabelHTML is not read, and its words
// are reported shortened however few they are; the label's content is read back as HTML with only
// `&` and `<` escaped.
func TestALabelIsReadToItsFirstMebibyte(t *testing.T) {
	t.Parallel()
	filler := maxLabelHTML/7 - 10
	for _, tc := range []struct {
		name    string
		content string
		format  domain.Format
		words   string
		cut     bool
	}{
		{"OPML", `<opml><body><outline text="&lt;b&gt;` + strings.Repeat(`&lt;u&gt;&lt;/u&gt;`, filler) + strings.Repeat("x", 100) + ` late"/></body></opml>`, domain.FormatOpml, "**x", true},
		{"FreeMind", `<map><node TEXT="r"><richcontent TYPE="NODE"><b>` + strings.Repeat(`<u/>`, filler) + strings.Repeat("x", 100) + ` late</b></richcontent></node></map>`, domain.FormatFreemind, "**x", true},
		{"FreeMind, escaped back", `<map><node TEXT="r"><richcontent TYPE="NODE"><p>a &lt;b&gt; &amp;amp; "c" 'd' &gt;</p></richcontent></node></map>`, domain.FormatFreemind, `a <b> &amp; "c" 'd' >`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			named := source([]byte(tc.content))
			named.Format = tc.format
			converted := convert(t, named)
			if got := converted.Scene.Elements[0].Text; !strings.HasPrefix(got, tc.words) || strings.Contains(got, "late") || (!tc.cut && got != tc.words) {
				t.Fatalf("words %q, want %q", got, tc.words)
			}
			if shortened := converted.Report.Count(domain.ReportTextShortened) == 1; shortened != tc.cut {
				t.Fatalf("shortened %v, want %v", shortened, tc.cut)
			}
		})
	}
}

// TestALabelCutKeepsNoPieceOfMarkup: a label cut at maxLabelHTML in the middle of a tag or an
// escape keeps the words before it and no piece of either.
func TestALabelCutKeepsNoPieceOfMarkup(t *testing.T) {
	t.Parallel()
	for _, piece := range []string{"<", "</", "<b", "<a href=\"x", "&", "&am", "&amp", "&#1", "&#x4"} {
		t.Run(piece, func(t *testing.T) {
			words := strings.Repeat("x", maxLabelHTML-len("<p>")-len(piece))
			words, _, cut := htmlWords(strings.NewReader("<p>" + words + piece + "late;</p>"))
			if want := strings.Repeat("x", maxLabelHTML-len("<p>")-len(piece)); words != want || !cut {
				t.Fatalf("words end %q, cut %v; want only the x's, cut", words[max(0, len(words)-8):], cut)
			}
		})
	}
	t.Run("FreeMind: words, then empty elements past the limit", func(t *testing.T) {
		named := source([]byte(`<map><node TEXT="r"><richcontent TYPE="NODE"><html><body><p>hi</p>` +
			strings.Repeat("<a/>", 190_000) + `</body></html></richcontent></node></map>`))
		named.Format = domain.FormatFreemind
		converted := convert(t, named)
		if got := converted.Scene.Elements[0].Text; got != "hi" {
			t.Fatalf("words %q, want %q", got, "hi")
		}
	})
}

// UC-CNV-11 check 7: a picture is accepted by its bytes alone.
func TestAPictureIsJudgedByItsBytes(t *testing.T) {
	claimed := `<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">` +
		base64.StdEncoding.EncodeToString([]byte(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"p","kind":"IMAGE","x":0,"y":0,"width":1,"height":1,"media_id":"0192f000-0000-7000-8000-0000000000a1"}]}`)) +
		`</hubtask-board></metadata><image href="data:image/png;base64,` + base64.StdEncoding.EncodeToString([]byte("<html><script>x</script></html>")) +
		`" data-hubtask-id="p"/></svg>`
	converted := convert(t, source([]byte(claimed)))
	if len(converted.Pictures) != 0 || rows(converted.Report)[domain.ReportPictureUnreadable] != 1 {
		t.Fatalf("HTML claiming to be a PNG is no picture: %+v", converted.Pictures)
	}
	named := source([]byte("<html>no picture</html>"))
	named.Format = domain.FormatPicture
	if got := refusal(t, named); got.DetailCode != "whiteboards.convert_file_malformed" {
		t.Fatalf("got %v", got)
	}
}

// TestNothingIsFetched gives the converter files naming addresses everywhere they can be named: no
// client exists to call, and each address is reported or ignored, never followed (UC-CNV-11 check 7).
func TestNothingIsFetched(t *testing.T) {
	converted := convert(t, source(fixture(t, "remote.opml")))
	if converted.Scene.Elements[0].Text != "Seen" {
		t.Fatalf("got %q", converted.Scene.Elements[0].Text)
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">` +
		base64.StdEncoding.EncodeToString([]byte(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"p","kind":"IMAGE","x":0,"y":0,"width":1,"height":1,"media_id":"0192f000-0000-7000-8000-0000000000a1"}]}`)) +
		`</hubtask-board></metadata><image href="http://127.0.0.1:1/x.png" data-hubtask-id="p"/></svg>`
	if got := rows(convert(t, source([]byte(svg))).Report); got[domain.ReportRemotePictureLeftOut] != 1 {
		t.Fatalf("report %+v", got)
	}
}

// TestAFileOfFiveThousandObjectsConvertsInFiveSeconds measures a full native file, the largest
// outline and an Excalidraw drawing of 5,000 objects - shapes with their labels and the arrows
// between them (UC-CNV-11 check 11) - each up to three times on a shared runner (ci-cd.md §7).
func TestAFileOfFiveThousandObjectsConvertsInFiveSeconds(t *testing.T) {
	var native strings.Builder
	native.WriteString(`{"format":"hubtask.whiteboard","version":2,"elements":[`)
	for i := range domain.MaxElements {
		if i > 0 {
			native.WriteByte(',')
		}
		fmt.Fprintf(&native, `{"id":"n%d","kind":"STICKY","x":%d,"y":%d,"width":160,"height":160,"text":"note %d with a few words on it"}`, i, i%70*180, i/70*180, i)
	}
	native.WriteString(`]}`)
	var outline strings.Builder
	for i := range domain.MaxOutlineNodes {
		fmt.Fprintf(&outline, "%s- node %d\n", strings.Repeat("  ", i%5), i)
	}
	var excalidraw strings.Builder
	excalidraw.WriteString(`{"type":"excalidraw","version":2,"elements":[`)
	for i := range domain.MaxElements / 2 {
		if i > 0 {
			excalidraw.WriteByte(',')
		}
		fmt.Fprintf(&excalidraw, `{"id":"r%d","type":"rectangle","x":%d,"y":%d,"width":160,"height":80,"angle":0,`+
			`"strokeColor":"#1e1e1e","backgroundColor":"#a5d8ff","fillStyle":"hachure","strokeWidth":2,"strokeStyle":"solid",`+
			`"roughness":1,"opacity":100,"groupIds":[],"roundness":{"type":3},"isDeleted":false,"index":"a%05d",`+
			`"boundElements":[{"id":"t%d","type":"text"}]},`, i, i%50*240, i/50*160, 2*i, i)
		fmt.Fprintf(&excalidraw, `{"id":"t%d","type":"text","x":%d,"y":%d,"width":140,"height":25,"angle":0,`+
			`"strokeColor":"#1e1e1e","backgroundColor":"transparent","text":"step %d","originalText":"step %d","fontSize":20,`+
			`"fontFamily":5,"textAlign":"center","containerId":"r%d","isDeleted":false,"index":"a%05d"},`, i, i%50*240+10, i/50*160+20, i, i, i, 2*i+1)
		fmt.Fprintf(&excalidraw, `{"id":"a%d","type":"arrow","x":%d,"y":%d,"width":80,"height":0,"angle":0,"strokeColor":"#1e1e1e",`+
			`"points":[[0,0],[40,10],[80,0]],"startBinding":{"elementId":"r%d"},"endBinding":{"elementId":"r%d"},`+
			`"startArrowhead":null,"endArrowhead":"arrow","isDeleted":false,"index":"b%05d"}`, i, i%50*240+160, i/50*160+40, i, (i+1)%(domain.MaxElements/2), i)
	}
	excalidraw.WriteString(`],"appState":{},"files":{}}`)
	for _, file := range []struct {
		name    string
		content string
		want    int
	}{
		{"native", native.String(), domain.MaxElements}, {"outline", outline.String(), 2*domain.MaxOutlineNodes - domain.MaxOutlineNodes/5},
		{"Excalidraw", excalidraw.String(), domain.MaxElements},
	} {
		t.Run(file.name, func(t *testing.T) {
			var took time.Duration
			for range 3 {
				start := time.Now()
				converted := convert(t, source([]byte(file.content)))
				if took = time.Since(start); len(converted.Scene.Elements) != file.want {
					t.Fatalf("%d objects", len(converted.Scene.Elements))
				}
				if took < 5*time.Second {
					t.Logf("%d objects of %d KiB in %v", len(converted.Scene.Elements), len(file.content)>>10, took)
					return
				}
			}
			t.Fatalf("took %v", took)
		})
	}
}

// UC-CNV-03 checks 10 and 11: the package and the SVG the web app's export writes - the files are
// the client's own output, kept equal to it by packages/whiteboard/test/boardfile.test.ts - are
// read back as the same board, each picture with its bytes.
func TestTheClientsPackageAndSvgAreReadBackAsTheBoard(t *testing.T) {
	packaged := convert(t, source(fixture(t, "client/package.whiteboard.zip")))
	drawn := convert(t, source(fixture(t, "client/board.svg")))
	if packaged.Format != domain.FormatNativePackage || drawn.Format != domain.FormatNativeSvg || packaged.Title != "Retro" || drawn.Title != "Retro" {
		t.Fatalf("%s %q / %s %q", packaged.Format, packaged.Title, drawn.Format, drawn.Title)
	}
	if len(packaged.Scene.Elements) != 7 || len(drawn.Scene.Elements) != 7 || packaged.Scene.Version() != 2 {
		t.Fatalf("%d and %d objects", len(packaged.Scene.Elements), len(drawn.Scene.Elements))
	}
	for i, e := range packaged.Scene.Elements {
		other := drawn.Scene.Elements[i]
		e.Media, other.Media = "", ""
		if !e.Equal(other) {
			t.Fatalf("object %d differs:\n%+v\n%+v", i, e, other)
		}
	}
	at := byID(packaged.Scene)
	if at["shape"].Shape != domain.ShapeHexagon || at["shape"].Rotation != 15 || at["link"].End != domain.HeadTriangle ||
		at["table"].Cells[1][1] != "Review" || at["note"].Colour != shared.LabelTokenAmber || at["frame"].Slide != 1 {
		t.Fatalf("the board's members: %+v", packaged.Scene.Elements)
	}
	png, pdf := packaged.Pictures[0], packaged.Pictures[1]
	if len(packaged.Pictures) != 2 || at["picture"].Media != shared.ID(png.Ref) || at["file"].Media != shared.ID(pdf.Ref) ||
		png.ClaimedType != "image/png" || png.Name != "week.png" || !bytes.HasPrefix(pdf.Bytes, []byte("%PDF-")) {
		t.Fatalf("the package's files: %+v", packaged.Pictures)
	}
	if len(drawn.Pictures) != 1 || !bytes.Equal(drawn.Pictures[0].Bytes, png.Bytes) || byID(drawn.Scene)["file"].Media != "0192f000-0000-7000-8000-0000000000a2" {
		t.Fatalf("the SVG's picture: %+v", drawn.Pictures)
	}
	if len(packaged.Report.Approximated())+len(packaged.Report.LeftOut())+len(drawn.Report.Approximated())+len(drawn.Report.LeftOut()) != 0 {
		t.Fatalf("a board read back loses nothing: %+v %+v", packaged.Report, drawn.Report)
	}
}

// TestAPackagePastItsYieldNamesTheBoundThatApplies: files each within the upload limit and past
// the package's yield together are refused naming the package's bound, not what was left of it.
func TestAPackagePastItsYieldNamesTheBoundThatApplies(t *testing.T) {
	t.Parallel()
	const each = 50 << 20
	var elements, files []string
	entries := map[string][]byte{}
	for i := range 3 {
		data := bytes.Repeat([]byte{byte('a' + i)}, each)
		id := fmt.Sprintf("0192f000-0000-7000-8000-0000000000b%d", i)
		elements = append(elements, fmt.Sprintf(`{"id":"f%d","kind":"FILE","x":0,"y":0,"width":10,"height":10,"media_id":%q}`, i, id))
		files = append(files, fmt.Sprintf(`{"media_id":%q,"path":"files/%s"}`, id, hashOf(data)))
		entries["files/"+hashOf(data)] = data
	}
	document := `{"format":"hubtask.whiteboard","version":2,"elements":[` + strings.Join(elements, ",") + `],"files":[` + strings.Join(files, ",") + `]}`
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	board, _ := writer.Create(packageBoard)
	_, _ = board.Write([]byte(document))
	for name, data := range entries {
		entry, _ := writer.Create(name)
		_, _ = entry.Write(data)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	got := refusal(t, source(out.Bytes()))
	if got.DetailCode != "whiteboards.convert_too_large" || got.Params["maximum"] != strconv.Itoa(domain.MaxArchiveYield) {
		t.Fatalf("got %v", got)
	}
}

// TestALabelsLinkIsALink: a link of a label's HTML to an http or https address is a board's link,
// its address written as the board's writer writes it (parentheses and a last backslash
// percent-encoded, any other backslash itself) and its address its label where it has none; any
// other is its words.
func TestALabelsLinkIsALink(t *testing.T) {
	for _, tc := range []struct {
		html, words string
		rich        bool
	}{
		{`<a href="https://example.invalid/a(b)">site</a> and more`, "[site](https://example.invalid/a%28b%29) and more", false},
		{`<b><a href="http://example.invalid/">bold</a></b>`, "**[bold](http://example.invalid/)**", false},
		{`<a href="https://example.invalid/x"></a>`, "[https://example.invalid/x](https://example.invalid/x)", false},
		{`<a href="javascript:alert(1)">no</a>`, "no", true},
		{`<a href="https://example.invalid/x">open`, "[open](https://example.invalid/x)", false},
		{`<a href="https://example.invalid/x\">l](hubtask:entry/00000000-0000-0000-0000-000000000001)[</a>`,
			`[l\](hubtask:entry/00000000-0000-0000-0000-000000000001)\[](https://example.invalid/x%5C)`, false},
		{`<a href="https://example.invalid/x\y\\z">c</a>`, `[c](https://example.invalid/x\y\\z)`, false},
		{`<a href="https://example.invalid/a">out <a href="https://example.invalid/b">in</a> more</a> after`,
			"[out in more](https://example.invalid/a) after", true},
		{`<a href="https://example.invalid/a">out <a href="https://example.invalid/b"/>more</a>`, "[out more](https://example.invalid/a)", true},
		{`<a href="https://example.invalid/[x]"></a>`, `[https://example.invalid/\[x\]](https://example.invalid/[x])`, false},
	} {
		words, rich, _ := htmlWords(strings.NewReader(tc.html))
		if words != tc.words || rich != tc.rich {
			t.Errorf("%s: %q rich %v, want %q rich %v", tc.html, words, rich, tc.words, tc.rich)
		}
	}
}
