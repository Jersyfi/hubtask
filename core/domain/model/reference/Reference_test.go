// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package reference_test

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var (
	entry = shared.MustParseID("0192f000-0000-7000-8000-0000000002a1")
	view  = shared.MustParseID("0192f000-0000-7000-8000-0000000002a2")
)

func TestNewRefusesAReferenceOfNoShape(t *testing.T) {
	cases := []struct {
		name   string
		kind   reference.Kind
		id     shared.ID
		anchor string
		code   string
	}{
		{"an unknown kind", "SPREADSHEET", entry, "", "references.kind_unknown"},
		{"no identifier", reference.KindEntry, "", "", "references.id_required"},
		{"an anchor with a space", reference.KindEntry, entry, "a b", "references.anchor_malformed"},
		{"an anchor too long", reference.KindEntry, entry, strings.Repeat("a", 65), "references.anchor_malformed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := reference.New(tc.kind, tc.id, tc.anchor)
			var typed *shared.Error
			if !errors.As(err, &typed) || typed.DetailCode != tc.code {
				t.Errorf("refused with %v, want %s", err, tc.code)
			}
		})
	}
	if ref, err := reference.New(reference.KindPage, entry, "intro"); err != nil || ref.Address() != "hubtask:page/"+entry.String()+"#intro" {
		t.Errorf("a later module's kind is a valid reference: %+v, %v", ref, err)
	}
}

// P-19, UC-PLN-01 check 7: a mention, a card and a live view are one reference at three strengths,
// read from the text that holds them.
func TestExtractReadsTheThreeStrengths(t *testing.T) {
	text := "See [the bug](hubtask:entry/" + entry.String() + ") and the board " +
		"![](hubtask:view/" + view.String() + "#done). Again: ![card](hubtask:entry/" + entry.String() + "). " +
		"Not a reference: hubtask:entry/" + entry.String() + " and [x](hubtask:spreadsheet/" + entry.String() + ")."
	found := reference.Extract(text)
	if len(found) != 2 {
		t.Fatalf("found %+v", found)
	}
	if found[0].Reference.Kind != reference.KindEntry || found[0].Reference.ID != entry || found[0].Strength != reference.Card {
		t.Errorf("the entry, drawn once as a mention and once as a card, is a card: %+v", found[0])
	}
	if found[1].Reference.Kind != reference.KindView || found[1].Reference.Anchor != "done" || found[1].Strength != reference.Embed {
		t.Errorf("a view in place is a live view: %+v", found[1])
	}
	if reference.Extract("no references here") != nil {
		t.Error("a text without an address holds references")
	}
}

func TestExtractStopsAtItsBound(t *testing.T) {
	var b strings.Builder
	for i := 0; i < reference.MaxPerText+10; i++ {
		id := shared.MustParseID("0192f000-0000-7000-8000-" + strings.Repeat("0", 8) + pad(i))
		b.WriteString("[x](" + reference.Reference{Kind: reference.KindEntry, ID: id}.Address() + ") ")
	}
	if got := len(reference.Extract(b.String())); got != reference.MaxPerText {
		t.Errorf("extracted %d references, want %d", got, reference.MaxPerText)
	}
}

func pad(i int) string {
	const digits = "0123456789"
	out := []byte{'0', '0', '0', '0'}
	for p := 3; p >= 0; p-- {
		out[p] = digits[i%10]
		i /= 10
	}
	return string(out)
}

// escapedTexts are texts as a person or a file writes them, escaped by the board's writer, and the
// references the board's reader draws in each (specification.md §2.4); entry_references_of holds
// these twelve and four of a label's bound (test/integration/whiteboard_words_test.go).
var escapedTexts = []struct {
	text string
	want []string
}{
	{"[](hubtask:entry/" + entry.String() + ")", []string{"ENTRY/" + entry.String() + "#/MENTION"}},
	{"![](hubtask:view/" + view.String() + ")", []string{"VIEW/" + view.String() + "#/EMBED"}},
	{`[\](hubtask:entry/` + entry.String() + `)`, nil},
	{`\[](hubtask:entry/` + entry.String() + `)`, nil},
	{`\[\](hubtask:entry/` + entry.String() + `)`, nil},
	{`\\[](hubtask:entry/` + entry.String() + `)`, []string{"ENTRY/" + entry.String() + "#/MENTION"}},
	{"[](hubtask:entry/" + entry.String() + ")[](hubtask:view/" + view.String() + ")",
		[]string{"ENTRY/" + entry.String() + "#/MENTION", "VIEW/" + view.String() + "#/MENTION"}},
	{`[a\]b](hubtask:page/` + entry.String() + `#intro)`, []string{"PAGE/" + entry.String() + "#intro/MENTION"}},
	{`[x\](hubtask:entry/` + entry.String() + `)`, nil},
	// A backslash escapes any one character, a line end too.
	{"[a\\\nb](hubtask:entry/" + entry.String() + ")", []string{"ENTRY/" + entry.String() + "#/MENTION"}},
	{"[a\\\rb](hubtask:entry/" + entry.String() + ")", []string{"ENTRY/" + entry.String() + "#/MENTION"}},
	{"[a\\\u2028b](hubtask:entry/" + entry.String() + ")", []string{"ENTRY/" + entry.String() + "#/MENTION"}},
}

func TestAnEscapedBracketMakesNoReference(t *testing.T) {
	for _, tc := range escapedTexts {
		var got []string
		for _, f := range reference.Extract(tc.text) {
			got = append(got, string(f.Reference.Kind)+"/"+f.Reference.ID.String()+"#"+f.Reference.Anchor+"/"+string(f.Strength))
		}
		if strings.Join(got, " ") != strings.Join(tc.want, " ") {
			t.Errorf("%s: found %q, want %q", tc.text, got, tc.want)
		}
	}
}

// boundedGrammar is the grammar with MaxLabelLength written into it, as the trigger and the web app
// write it: Extract, which applies the bound after an unbounded match, finds what it finds.
var boundedGrammar = regexp.MustCompile("\\\\[*_~`\\[\\]()\\\\-]|" +
	`(!?)\[((?:[^\]\\]|\\(?s:.)){0,` + strconv.Itoa(reference.MaxLabelLength) + `})\]\(hubtask:([a-z]+)/([0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12})(?:#([A-Za-z0-9_-]{1,64}))?\)`)

func bounded(text string) []string {
	var keys []string
	inPlace := map[string]bool{}
	for _, m := range boundedGrammar.FindAllStringSubmatch(text, -1) {
		if m[3] == "" || !reference.Kind(strings.ToUpper(m[3])).Valid() {
			continue
		}
		key := strings.ToUpper(m[3]) + "/" + strings.ToLower(m[4]) + "#" + m[5] + "/"
		if _, seen := inPlace[key]; !seen {
			keys = append(keys, key)
		}
		inPlace[key] = inPlace[key] || m[1] == "!"
	}
	for i, key := range keys {
		if inPlace[key] {
			keys[i] += "!"
		}
	}
	return keys
}

func extracted(text string) []string {
	var out []string
	for _, f := range reference.Extract(text) {
		bang := ""
		if f.Strength != reference.Mention {
			bang = "!"
		}
		out = append(out, string(f.Reference.Kind)+"/"+f.Reference.ID.String()+"#"+f.Reference.Anchor+"/"+bang)
	}
	return out
}

// A label longer than MaxLabelLength makes no reference, and a shorter one inside it does, as the
// bounded grammar reads them.
func TestALabelPastItsBoundMakesNoReference(t *testing.T) {
	address := "](hubtask:entry/" + entry.String() + ")"
	at := strings.Repeat("a", reference.MaxLabelLength)
	texts := map[string]int{
		"[" + at + address:       1,
		"[" + at + "b" + address: 0,
		"[" + strings.Repeat(`\x`, reference.MaxLabelLength) + address:  1,
		"[" + strings.Repeat("ä", reference.MaxLabelLength+1) + address: 0,
		"[" + at + "[" + strings.Repeat("b", 9) + address:               1,
		"![" + at + "!![" + strings.Repeat("b", 9) + address:            1,
		"[" + at + `\[` + strings.Repeat("b", 9) + address:              0,
		"[" + at + `\![` + strings.Repeat("b", 9) + address:             1,
		"[" + at + `\\[` + strings.Repeat("b", 9) + address:             1,
		strings.Repeat("[", 3*reference.MaxLabelLength) + address:       1,
		strings.Repeat(`[\`, 3*reference.MaxLabelLength) + address:      0,
	}
	for text, want := range texts {
		got, oracle := extracted(text), bounded(text)
		if len(got) != want || strings.Join(got, " ") != strings.Join(oracle, " ") {
			t.Errorf("%.40q…: Extract %q, the bounded grammar %q, want %d", text, got, oracle, want)
		}
	}
	// Texts of the characters that matter, as long as the bound and more; without `]` but in an
	// address, labels pass the bound.
	state := uint32(1)
	for _, mix := range []struct {
		alphabet []rune
		every    uint32
	}{{[]rune("[]\\!a\nä"), 20}, {[]rune("[\\!a\nä"), 700}} {
		for range 200 {
			var b strings.Builder
			for b.Len() < 4*reference.MaxLabelLength {
				state = state*1664525 + 1013904223
				if (state>>8)%mix.every == 0 {
					b.WriteString(address)
					continue
				}
				b.WriteRune(mix.alphabet[int(state>>16)%len(mix.alphabet)])
			}
			text := b.String()
			if got, oracle := extracted(text), bounded(text); strings.Join(got, " ") != strings.Join(oracle, " ") {
				t.Fatalf("%q: Extract %q, the bounded grammar %q", text, got, oracle)
			}
		}
	}
}

// A text of brackets is read in linear time: four times the brackets take about four times as long,
// where a search that read each bracket's label to the text's end takes sixteen; the bar of eight
// leaves twice the room either way. The text holds a reference, so that its labels past the bound
// are searched on (shortLabel). Each size is judged by its best of five runs, taken in turn, so
// that a loaded machine slows both alike. Written into
// RE2's pattern, the bound took 13.9 s for 1 MiB; the ceiling of 5 s holds that.
func TestExtractReadsBracketsInLinearTime(t *testing.T) {
	address := "](hubtask:entry/" + entry.String() + ")"
	small, large := strings.Repeat("[", 1<<18)+address, strings.Repeat("[", 1<<20)+address
	took := func(text string) time.Duration {
		start := time.Now()
		reference.Extract(text)
		return time.Since(start)
	}
	bestSmall, bestLarge := time.Duration(1<<62), time.Duration(1<<62)
	for range 5 {
		bestSmall, bestLarge = min(bestSmall, took(small)), min(bestLarge, took(large))
	}
	if bestLarge > 8*bestSmall || bestLarge > 5*time.Second {
		t.Errorf("1 MiB of brackets took %v, a quarter of it %v", bestLarge, bestSmall)
	}
}
