// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"
	"fmt"
	"runtime/debug"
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
	"whiteboards.convert_file_unsafe": true, "whiteboards.convert_too_large": true,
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
			scene := withIDs(converted)
			if _, err := domain.CheckScene(scene, asWritten{}); err != nil {
				t.Fatalf("%s made no valid scene: %v", converted.Format, err)
			}
		}
	})
}

// withIDs gives every picture an identifier, as the use case does before it judges the scene.
func withIDs(converted repository.Converted) domain.Scene {
	refs := map[shared.ID]bool{repository.SourceRef: true}
	for _, picture := range converted.Pictures {
		refs[shared.ID(picture.Ref)] = true
	}
	scene := converted.Scene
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
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard" version="2">eyJmb3JtYXQiOiJodWJ0YXNrLndoaXRlYm9hcmQiLCJ2ZXJzaW9uIjoyLCJlbGVtZW50cyI6W119</hubtask-board></metadata></svg>`))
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
