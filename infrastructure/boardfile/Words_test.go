// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"slices"
	"strings"
	"testing"
)

// plainLabels are a file's words that would read as marks, a link or a list, and how a board stores
// them so they read as written (specification.md §2.4).
var plainLabels = [][2]string{
	{"a*b*c", `a\*b\*c`},
	{"- x", `\- x`},
	{"[x](https://example.org)", `\[x\](https://example.org)`},
	{"~~old~~", `\~\~old\~\~`},
}

// texts answers the words of a converted file's objects, its tree nodes and table cells included.
func texts(t *testing.T, s []byte) []string {
	t.Helper()
	var out []string
	for _, e := range convert(t, source(s)).Scene.Elements {
		if e.Text != "" {
			out = append(out, e.Text)
		}
		for _, row := range e.Cells {
			out = append(out, row...)
		}
	}
	return out
}

// Every format whose words are not Markdown stores them escaped, so a file's `a*b*c` stays `a*b*c`.
func TestAFilesPlainWordsArriveEscaped(t *testing.T) {
	for _, label := range plainLabels {
		raw, stored := label[0], label[1]
		attr := strings.NewReplacer(`&`, `&amp;`, `"`, `&quot;`, `<`, `&lt;`).Replace(raw)
		quoted := strings.ReplaceAll(raw, `"`, `\"`)
		for _, tc := range []struct {
			format string
			file   string
		}{
			{"excalidraw text", `{"type":"excalidraw","version":2,"elements":[{"type":"text","id":"t","x":0,"y":0,"width":100,"height":20,"text":"` + quoted + `"}]}`},
			{"excalidraw frame", `{"type":"excalidraw","version":2,"elements":[{"type":"frame","id":"f","x":0,"y":0,"width":100,"height":100,"name":"` + quoted + `"}]}`},
			{"drawio label", `<mxfile><diagram name="p"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="2" value="` + attr + `" vertex="1" parent="1"><mxGeometry width="100" height="40" as="geometry"/></mxCell></root></mxGraphModel></diagram></mxfile>`},
			{"drawio html label", `<mxfile><diagram name="p"><mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/><mxCell id="2" value="` + strings.ReplaceAll(`<b>`+raw+`</b>`, "<", "&lt;") + `" style="html=1;" vertex="1" parent="1"><mxGeometry width="100" height="40" as="geometry"/></mxCell></root></mxGraphModel></diagram></mxfile>`},
			{"tldraw rich text", `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","type":"note","parentId":"page:a","id":"shape:n","props":{"richText":{"type":"text","text":"` + quoted + `"}}}]}`},
			{"tldraw frame", `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","type":"frame","parentId":"page:a","id":"shape:f","props":{"w":100,"h":100,"name":"` + quoted + `"}}]}`},
			{"json canvas group", `{"nodes":[{"id":"g","type":"group","label":"` + quoted + `","x":0,"y":0,"width":100,"height":100}]}`},
			{"json canvas edge", `{"nodes":[{"id":"a","type":"text","text":"a","x":0,"y":0,"width":10,"height":10},{"id":"b","type":"text","text":"b","x":50,"y":0,"width":10,"height":10}],"edges":[{"id":"e","fromNode":"a","toNode":"b","label":"` + quoted + `"}]}`},
			{"opml", `<opml version="2.0"><head><title>t</title></head><body><outline text="` + attr + `"/></body></opml>`},
			{"freemind", `<map version="1.0.1"><node TEXT="` + attr + `"/></map>`},
			{"plain text", "note\n" + raw + "\n"},
			{"values", "head,more\n\"" + raw + "\",b\n"},
		} {
			if tc.format == "plain text" && strings.HasPrefix(raw, "- ") {
				continue // a line starting "- " makes a text file a Markdown list (§6.2)
			}
			if got := texts(t, []byte(tc.file)); !slices.Contains(got, stored) && !slices.Contains(got, "**"+stored+"**") {
				t.Errorf("%s: %q is stored as %q, want %q", tc.format, raw, got, stored)
			}
		}
		xmind := zipOf(t, xmindContent, []byte(`[{"title":"`+quoted+`","rootTopic":{"id":"r","title":"`+quoted+`"}},{"title":"s","rootTopic":{"id":"q","title":"q"}}]`))
		if got := texts(t, xmind); strings.Count(strings.Join(got, "\n"), stored) != 2 {
			t.Errorf("xmind: %q is stored as %q, want %q for the sheet and its topic", raw, got, stored)
		}
	}
}

// The formats whose words mean Markdown keep their marks: a Markdown list, a JSON Canvas text node
// and the board's own file.
func TestMarkdownWordsKeepTheirMarks(t *testing.T) {
	for _, tc := range []struct {
		format, file, stored string
	}{
		{"markdown list", "- **b** and *c*\n", "**b** and *c*"},
		{"json canvas text", `{"nodes":[{"id":"a","type":"text","text":"**b**","x":0,"y":0,"width":10,"height":10}]}`, "**b**"},
		{"native", `{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"n","kind":"STICKY","x":0,"y":0,"width":10,"height":10,"text":"**b**"}]}`, "**b**"},
	} {
		if got := texts(t, []byte(tc.file)); !slices.Contains(got, tc.stored) {
			t.Errorf("%s: stored as %q, want %q", tc.format, got, tc.stored)
		}
	}
}

// A run of words inside HTML or rich text is escaped before its marks are written around it, so a
// bold run holding `*` keeps its bold.
func TestARunsWordsAreEscapedInsideItsMarks(t *testing.T) {
	if words, _, _ := htmlWords(strings.NewReader(`<b>a*b</b> <i>c\</i>`)); words != `**a\*b** *c\\*` {
		t.Errorf("html: %q", words)
	}
	content := `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},{"typeName":"shape","type":"note","parentId":"page:a","id":"shape:n","props":{"richText":` +
		`{"type":"paragraph","content":[{"type":"text","text":"a*b","marks":[{"type":"bold"}]},{"type":"text","text":" [x]","marks":[{"type":"link","attrs":{"href":"https://example.org/"}}]}]}}}]}`
	if got := convert(t, source([]byte(content))).Scene.Elements[0].Text; got != `**a\*b**[ \[x\]](https://example.org/)` {
		t.Errorf("rich text: %q", got)
	}
}

// A label's words are escaped by its lines, not by its runs: a backslash a line's end leaves last is
// escaped, and a list's mark written across two runs is escaped too.
func TestALabelsWordsAreEscapedByTheirLines(t *testing.T) {
	for html, want := range map[string]string{
		`<p>a\ </p><p>b</p>`:        "a\\\\\nb",
		`a\ <br>b`:                  "a\\\\\nb",
		`<b>a\ </b>`:                `**a\ **`,
		`1<span>. x</span>`:         `1\. x`,
		`-<span> x</span>`:          `\- x`,
		`<p>x</p>1<span>. y</span>`: "x\n1\\. y",
		`<li>1. x</li>`:             `- 1\. x`,
		`<li>a</li>`:                `- a`,
		`<b>1. x</b>`:               `**1\. x**`,
	} {
		if words, _, _ := htmlWords(strings.NewReader(html)); words != want {
			t.Errorf("%s: %q, want %q", html, words, want)
		}
	}
}
