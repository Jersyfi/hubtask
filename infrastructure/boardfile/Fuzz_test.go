// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"
	"encoding/base64"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// The fuzz tests of §6.8: whatever bytes arrive, a converter answers objects that are a valid
// scene once their pictures are stored, or a refusal of the conversion's own codes - never a
// panic, never an internal error. The seeds run in every `go test`; `go test -fuzz` explores.

// ownCodes are the refusals a converter may answer.
var ownCodes = map[string]bool{
	"whiteboards.convert_format_unknown": true, "whiteboards.convert_format_unsupported": true,
	"whiteboards.convert_source_kind": true, "whiteboards.convert_file_malformed": true,
	"whiteboards.convert_file_unsafe": true, "whiteboards.convert_too_large": true, "whiteboards.convert_too_many_parts": true,
	"whiteboards.convert_too_deep": true, "whiteboards.convert_too_many_elements": true,
	"whiteboards.convert_table_too_large": true, "whiteboards.convert_too_many_files": true,
}

// fuzzMemory keeps an input that allocates much from taking the machine's memory while the fuzzer
// explores; it asserts nothing about allocation, which TestEveryReaderStaysWithinItsMemory and
// TestValuesStayWithinTheirMemory measure.
const fuzzMemory = 256 << 20

func fuzzConvert(f *testing.F, format domain.Format, seeds ...[]byte) {
	for _, seed := range seeds {
		f.Add(seed)
	}
	previous := debug.SetMemoryLimit(fuzzMemory)
	f.Cleanup(func() { debug.SetMemoryLimit(previous) })
	f.Fuzz(func(t *testing.T, content []byte) {
		for _, named := range []domain.Format{"", format} {
			s := source(content)
			s.Format = named
			converted, err := New().Convert(context.Background(), s)
			if err != nil {
				if refusal := shared.AsError(err); !ownCodes[refusal.DetailCode] {
					t.Fatalf("refused with %v (%s)", err, refusal.DetailCode)
				}
				continue
			}
			if err := judged(converted); err != nil {
				t.Fatalf("%s made no valid scene: %v", converted.Format, err)
			}
		}
	})
}

// judged judges a conversion's objects as the use case does: placed within the board's bounds, each
// picture given an identifier.
func judged(converted repository.Converted) error {
	scene := withIDs(converted)
	var report domain.Report
	_, err := domain.CheckScene(domain.PlaceAt(scene, 0, 0, &report), asWritten{})
	return err
}

// withIDs answers a copy of the objects with an identifier for every picture.
func withIDs(converted repository.Converted) domain.Scene {
	refs := map[shared.ID]bool{repository.SourceRef: true}
	for _, picture := range converted.Pictures {
		refs[shared.ID(picture.Ref)] = true
	}
	scene := domain.Scene{Elements: slices.Clone(converted.Scene.Elements)}
	for i := range scene.Elements {
		if refs[scene.Elements[i].Media] {
			scene.Elements[i].Media = "0192f000-0000-7000-8000-0000000000ff"
		}
	}
	return scene
}

func FuzzNative(f *testing.F) {
	fuzzConvert(f, domain.FormatNative, fixture(f, "native-v1.json"), fixture(f, "native-v2.json"),
		[]byte(`{"format":"hubtask.whiteboard","version":2,"Elements":[{}],"elements":[],"elementſ":[{}],"elements":[{"id":"a"}]}`),
		[]byte(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"t","kind":"TABLE","Cells":[[""]],"cells":[["",""]],"points":[1,2],"Points":[3]}]}`))
}

func FuzzPackage(f *testing.F) {
	png := fixture(f, "small.png")
	document := fmt.Sprintf(packagedBoard, hashOf(png), hashOf(png), hashOf(png), hashOf(png))
	fuzzConvert(f, domain.FormatNativePackage, pack(f, document, map[string][]byte{"files/" + hashOf(png): png}))
}

func FuzzSvg(f *testing.F) {
	fuzzConvert(f, domain.FormatNativeSvg, fixture(f, "picture.svg"),
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">eyJmb3JtYXQiOiJodWJ0YXNrLndoaXRlYm9hcmQiLCJ2ZXJzaW9uIjoyLCJlbGVtZW50cyI6W119</hubtask-board></metadata></svg>`),
		// The board first, then a drawing the reader only scans for its pictures (D-05).
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard">`+
			base64.StdEncoding.EncodeToString([]byte(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"p","kind":"IMAGE","x":0,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a1"}]}`))+
			`</hubtask-board></metadata><!-- <image data-hubtask-id="p" href="x"/> --><g><image data-hubtask-id="p" href="data:,x"/><image data-hubtask-id="p" href="y"/></g></svg>`),
		// A drawing of image tags that are prefixed, escaped, broken or of many attributes.
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard">`+
			base64.StdEncoding.EncodeToString([]byte(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"p","kind":"IMAGE","x":0,"y":0,"width":4,"height":3,"media_id":"0192f000-0000-7000-8000-0000000000a1"}]}`))+
			`</hubtask-board></metadata><image a="" a="" a=""/><image broken data-hubtask-id="p"/><x:image data-hubtask-id='&#112;' x:href="data:,x"/><image`+strings.Repeat(` a=""`, 1001)+`/></svg><svg/>`))
}

func FuzzExcalidraw(f *testing.F) {
	fuzzConvert(f, domain.FormatExcalidraw, fixture(f, "drawing.excalidraw"),
		[]byte(`{"type":"excalidraw/clipboard","elements":[{"id":"t","type":"text","containerId":"t","text":"x"},{"type":"arrow","startBinding":{"elementId":"t"},"points":[[1e300,0],[-1e300,1]]}],"files":{"f":{"dataURL":"data:,"}}}`),
		[]byte(`{"type":"excalidraw","elements":[{"type":"line","polygon":true,"points":[[0,0]]},{"type":"image","fileId":"f","angle":-7},{"type":"freedraw","points":[]}],"files":{"f":{"dataURL":"https://example.invalid/x.png"},"f":{}}}`))
}

func FuzzDrawio(f *testing.F) {
	fuzzConvert(f, domain.FormatDrawio, fixture(f, "flow.drawio"),
		[]byte(`<mxfile><diagram name="a">`+compressed(f, smallModel)+`</diagram><diagram/></mxfile>`),
		[]byte(`<mxGraphModel><root><mxCell id="a" parent="b" vertex="1"/><mxCell id="b" parent="a" vertex="1"/><mxCell id="e" edge="1" source="e" target="a" parent="e"/><mxCell id="l" vertex="1" parent="e" style="shape=image;image=data:,"/></root></mxGraphModel>`))
}

func FuzzTldraw(f *testing.F) {
	fuzzConvert(f, domain.FormatTldraw, fixture(f, "board.tldr"),
		[]byte(`{"tldrawFileFormatVersion":1,"records":[{"typeName":"shape","id":"a","parentId":"b","type":"group","rotation":1e300},{"typeName":"shape","id":"b","parentId":"a","type":"arrow","props":{"start":{"boundShapeId":"b"}}},{"typeName":"shape","type":"line","props":{"points":[]}},{"typeName":"asset","id":"i","props":{"src":"data:,x"}},{"typeName":"shape","type":"image","props":{"assetId":"i","w":-5}}]}`))
}

func FuzzJsonCanvas(f *testing.F) {
	fuzzConvert(f, domain.FormatJSONCanvas, fixture(f, "project.canvas"),
		[]byte(`{"nodes":[{"id":"a","type":"text","x":1e300,"width":-1e300},{"id":"a","type":"group"}],"edges":[{"id":"a","fromNode":"a","toNode":"a","toEnd":"x"}]}`))
}

func FuzzMarkdown(f *testing.F) {
	fuzzConvert(f, domain.FormatMarkdown, fixture(f, "outline.md"), []byte(strings.Repeat("  ", 40)+"- deep\n# a\n"))
}

func FuzzOpml(f *testing.F) {
	fuzzConvert(f, domain.FormatOpml, fixture(f, "outline.opml"), fixture(f, "doctype.opml"), fixture(f, "remote.opml"))
}

func FuzzFreemind(f *testing.F) {
	fuzzConvert(f, domain.FormatFreemind, fixture(f, "mindmap.mm"))
}

func FuzzXmind(f *testing.F) {
	fuzzConvert(f, domain.FormatXmind, fixture(f, "mindmap.xmind"), fixture(f, "xmind8.xmind"),
		zipOf(f, xmindContent, []byte(`[{"rootTopic":{"id":"r","title":"r","children":{"Attached":[{}],"attached":[{"title":"a"}]},"notes":{"x":[]}},"Relationships":[{}]}]`)))
}

func FuzzValues(f *testing.F) {
	fuzzConvert(f, domain.FormatCSV, fixture(f, "values.csv"), fixture(f, "values.tsv"), fixture(f, "notes.txt"),
		[]byte("\"a\"\"b\r\nc\",d\r\n1,2\r"), []byte(strings.Repeat("a,", 30)+"a\n"+strings.Repeat("b,", 30)+"b\n"))
}

func FuzzDetect(f *testing.F) {
	fuzzConvert(f, "", fixture(f, "small.png"), fixture(f, "card.pdf"), fixture(f, "native-v1.json"), fixture(f, "outline.opml"),
		fixture(f, "mindmap.xmind"), fixture(f, "values.csv"), []byte{0xef, 0xbb, 0xbf, '{', '}'},
		[]byte(strings.Repeat(",", 64)+"\n,\n"), []byte(`{"Format":"hubtask.whiteboard","format":"x"}`))
}
