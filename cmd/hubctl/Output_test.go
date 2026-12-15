// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	openapitypes "github.com/oapi-codegen/runtime/types"
)

func emitter(asJSON bool) (*CLI, *bytes.Buffer, *bytes.Buffer) {
	var out, errOut bytes.Buffer
	return &CLI{Streams: Streams{Out: &out, Err: &errOut}, JSON: asJSON}, &out, &errOut
}

// The property a script depends on: one document on standard output and nothing else on it.
func TestJSONOutputIsOneDocumentAndNothingElse(t *testing.T) {
	cli, out, errOut := emitter(true)
	payload := map[string]any{"data": []any{map[string]any{"id": "01J8", "name": "Hub"}}}

	if err := cli.Emit(payload, Table{Columns: []string{"id"}, Rows: [][]string{{"01J8"}}}); err != nil {
		t.Fatalf("emitting: %v", err)
	}
	if errOut.Len() != 0 {
		t.Errorf("standard error carried %q", errOut.String())
	}

	decoder := json.NewDecoder(strings.NewReader(out.String()))
	var first any
	if err := decoder.Decode(&first); err != nil {
		t.Fatalf("the output is not a JSON document: %v", err)
	}
	var second any
	if err := decoder.Decode(&second); err == nil {
		t.Error("a second document followed the first")
	}
	if !strings.HasSuffix(out.String(), "\n") {
		t.Error("the document is not terminated by a newline")
	}
}

func TestTableOutputAlignsAndShoutsItsHeader(t *testing.T) {
	cli, out, _ := emitter(false)

	if err := cli.Emit(nil, Table{
		Columns: []string{"id", "name"},
		Rows:    [][]string{{"01J8", "Hub"}, {"01J9", "A much longer name"}},
	}); err != nil {
		t.Fatalf("emitting: %v", err)
	}

	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("%d lines, want a header and two rows: %q", len(lines), out.String())
	}
	if !strings.HasPrefix(lines[0], "ID") || !strings.Contains(lines[0], "NAME") {
		t.Errorf("header %q", lines[0])
	}
	if strings.Index(lines[1], "Hub") != strings.Index(lines[2], "A much longer name") {
		t.Errorf("the second column is not aligned:\n%s", out.String())
	}
}

// An empty table still says which columns it would have had. A blank screen reads like a command
// that did not run.
func TestAnEmptyTableStillHasItsHeader(t *testing.T) {
	cli, out, _ := emitter(false)
	if err := cli.Emit(nil, Table{Columns: []string{"id", "title"}}); err != nil {
		t.Fatalf("emitting: %v", err)
	}
	if !strings.Contains(out.String(), "TITLE") {
		t.Errorf("output %q", out.String())
	}
}

func TestTheTableHelpersRenderAbsenceAsADash(t *testing.T) {
	empty := ""
	filled := "value"
	yes := true
	no := false
	identifier := openapitypes.UUID{}

	for _, tc := range []struct {
		name string
		got  string
		want string
	}{
		{"an absent identifier", id(nil), "-"},
		{"an identifier", id(&identifier), identifier.String()},
		{"an absent string", text(nil), "-"},
		{"an empty string", text(&empty), "-"},
		{"a string", text(&filled), "value"},
		{"an absent flag", yesNo(nil), "-"},
		{"a set flag", yesNo(&yes), "yes"},
		{"an unset flag", yesNo(&no), "no"},
		{"an absent instant", shortTime(nil), "-"},
		{"the zero instant", shortTime(&time.Time{}), "-"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Errorf("%q, want %q", tc.got, tc.want)
			}
		})
	}
}

func TestAnInstantIsShownInTheReadersOwnTimeZone(t *testing.T) {
	instant := time.Date(2026, 8, 20, 14, 30, 0, 0, time.UTC)
	want := instant.Local().Format("2006-01-02 15:04")
	if got := shortTime(&instant); got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// A board's words may hold control characters, as a person typed or a file carried them; a table
// shows them escaped, so that none reaches the terminal as a command or breaks a row.
func TestTableOutputEscapesControlCharacters(t *testing.T) {
	cli, out, _ := emitter(false)
	if err := cli.Emit(nil, Table{Columns: []string{"title"}, Rows: [][]string{{"a\x1b[2Jb\tc\nd\x7fe\u0085f"}}}); err != nil {
		t.Fatalf("emitting: %v", err)
	}
	if strings.ContainsAny(out.String(), "\x1b\t\x7f\u0085") || strings.Count(out.String(), "\n") != 2 {
		t.Fatalf("a control character reached the terminal: %q", out.String())
	}
	if !strings.Contains(out.String(), `a\x1b[2Jb\tc\nd\x7fe\u0085f`) {
		t.Fatalf("the words are not shown escaped: %q", out.String())
	}
}

// A bidirectional override or isolate, or a character of no width, would let words read in a
// terminal other than they are stored (a name shown reversed, two names alike); a table shows them
// escaped too.
func TestTableOutputEscapesFormatCharacters(t *testing.T) {
	cli, out, _ := emitter(false)
	words := "a\u202eb\u202ac\u200bd\u200fe\u2066f\u2069g\u061ch\ufeffi"
	if err := cli.Emit(nil, Table{Columns: []string{"title"}, Rows: [][]string{{words}}}); err != nil {
		t.Fatalf("emitting: %v", err)
	}
	if strings.ContainsAny(out.String(), "\u202e\u202a\u200b\u200f\u2066\u2069\u061c\ufeff") {
		t.Fatalf("a format character reached the terminal: %q", out.String())
	}
	if !strings.Contains(out.String(), `a\u202eb\u202ac\u200bd\u200fe\u2066f\u2069g\u061ch\ufeffi`) {
		t.Fatalf("the words are not shown escaped: %q", out.String())
	}
}

// A line or paragraph separator and every other format character (a joiner, an invisible operator,
// the Mongolian vowel separator, a soft hyphen, an interlinear annotation, a tag) are as unseen as
// the characters above. One beyond U+FFFF is written with eight digits, so that the digit after it
// is never read into it; a backslash is escaped as well, so that a cell holding the text of an
// escape never reads like the character it names.
func TestEscapedCellsReadOneWayOnly(t *testing.T) {
	for _, tc := range []struct{ cell, want string }{
		{"a\u2028b\u2029c", `a\u2028b\u2029c`},
		{"a\u2060b\u2061c\u2062d\u2063e\u2064f", `a\u2060b\u2061c\u2062d\u2063e\u2064f`},
		{"a\u180eb\u00adc", `a\u180eb\u00adc`},
		{"a\u206ab\u206fc", `a\u206ab\u206fc`},
		{"a\ufff9b\ufffbc", `a\ufff9b\ufffbc`},
		{"a\U000e0001b\U000e0020c\U000e007f1", `a\U000e0001b\U000e0020c\U000e007f1`},
		{`a\tb`, `a\\tb`},
		{"a\tb", `a\tb`},
		{`a\u202eb`, `a\\u202eb`},
		{`a\b`, `a\\b`},
		{"plain words", "plain words"},
	} {
		if got := escaped(tc.cell); got != tc.want {
			t.Errorf("escaped(%q) = %q, want %q", tc.cell, got, tc.want)
		}
	}
}
