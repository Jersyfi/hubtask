// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard_test

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// UC-CNV-11 check 6: words over 2,000 characters are shortened, at a space near the bound where
// one stands.
func TestLongWordsAreShortenedAtASpaceNearTheBound(t *testing.T) {
	cases := []struct {
		name      string
		words     string
		want      int
		shortened bool
	}{
		{"within the bound", strings.Repeat("a", 2000), 2000, false},
		{"a space within the last hundred", strings.Repeat("a", 1950) + " " + strings.Repeat("b", 200), 1950, true},
		{"no space near the bound", strings.Repeat("a", 1800) + " " + strings.Repeat("b", 400), 2000, true},
		{"characters, not bytes", strings.Repeat("ä", 2001), 2000, true},
		{"a space of the last hundred, after wide characters", strings.Repeat("ä", 1990) + " " + strings.Repeat("ö", 20), 1990, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, shortened := whiteboard.ShortenText(c.words)
			if utf8.RuneCountInString(got) != c.want || shortened != c.shortened {
				t.Fatalf("got %d characters, shortened %v; want %d, %v", utf8.RuneCountInString(got), shortened, c.want, c.shortened)
			}
		})
	}
}

func TestAFilesWordsLoseNulAndCarriageReturns(t *testing.T) {
	if got := whiteboard.CleanWords("a\x00b\r\nc\rd\r\x00\ne"); got != "ab\nc\nd\ne" {
		t.Fatalf("got %q", got)
	}
}

func TestTheReportListsItsRowsInOrderOnce(t *testing.T) {
	var report whiteboard.Report
	report.Add(whiteboard.ReportEmbedLeftOut, "e1")
	report.Add(whiteboard.ReportColourNearest, "a", "a", "b")
	report.Add(whiteboard.ReportOutlineReplaced)
	report.AddSource(whiteboard.ReportUnknownElementLeftOut, "embeddable")
	report.AddSource(whiteboard.ReportUnknownElementLeftOut, "embeddable")
	approximated, left := report.Approximated(), report.LeftOut()
	if len(approximated) != 2 || approximated[0].Code != whiteboard.ReportOutlineReplaced || approximated[1].Code != whiteboard.ReportColourNearest {
		t.Fatalf("approximated %+v", approximated)
	}
	if approximated[1].Count != 1 || len(approximated[1].ElementIDs) != 2 {
		t.Fatalf("colour row %+v", approximated[1])
	}
	if len(left) != 2 || left[0].Code != whiteboard.ReportEmbedLeftOut || left[1].Count != 2 || len(left[1].Sources) != 1 {
		t.Fatalf("left out %+v", left)
	}
	var empty whiteboard.Report
	if empty.Approximated() == nil || len(empty.LeftOut()) != 0 {
		t.Fatal("an empty report answers empty lists")
	}
}

func TestAReportRowNamesAtMostAHundredObjects(t *testing.T) {
	var report whiteboard.Report
	for i := range 150 {
		report.Add(whiteboard.ReportTextShortened, "e"+strconv.Itoa(i))
	}
	row := report.Approximated()[0]
	if row.Count != 150 || len(row.ElementIDs) != 100 {
		t.Fatalf("row %d, %d ids", row.Count, len(row.ElementIDs))
	}
}

func TestAConversionIsPlacedAtItsPointAndHeldWithinTheBoard(t *testing.T) {
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "a", Kind: whiteboard.KindSticky, X: 100, Y: 50, Width: 10, Height: 10},
		{ID: "b", Kind: whiteboard.KindShape, X: 2_000_000, Y: 60, Width: 200_000, Height: math.NaN()},
		{ID: "c", Kind: whiteboard.KindStroke, X: 120, Y: 50, Width: 300_000, Height: 10, Points: []whiteboard.Point{{X: 0, Y: 0}, {X: 300_000, Y: 10}}},
	}}
	var report whiteboard.Report
	placed := whiteboard.PlaceAt(scene, 5, 7, &report)
	if a := placed.Elements[0]; a.X != 5 || a.Y != 7 {
		t.Fatalf("the top left object stands at %v,%v", a.X, a.Y)
	}
	b := placed.Elements[1]
	if b.X != whiteboard.MaxCoordinate || b.Width != whiteboard.MaxSize || b.Height != 0 {
		t.Fatalf("b %+v", b)
	}
	if c := placed.Elements[2]; c.Points[1].X != whiteboard.MaxSize {
		t.Fatalf("a stroke's points stay in its box: %+v", c.Points)
	}
	if report.Count(whiteboard.ReportPositionMoved) != 1 || report.Count(whiteboard.ReportSizeClamped) != 2 {
		t.Fatalf("moved %d, sized %d", report.Count(whiteboard.ReportPositionMoved), report.Count(whiteboard.ReportSizeClamped))
	}
}

func TestAConversionCountsItsObjectsByKind(t *testing.T) {
	scene := whiteboard.Scene{Elements: []whiteboard.Element{
		{ID: "a", Kind: whiteboard.KindShape}, {ID: "b", Kind: whiteboard.KindSticky}, {ID: "c", Kind: whiteboard.KindShape},
	}}
	got := scene.CountsByKind()
	if len(got) != 2 || got[0] != (whiteboard.KindCount{Kind: whiteboard.KindSticky, Count: 1}) || got[1].Count != 2 {
		t.Fatalf("got %+v", got)
	}
}

// A size refusal carries bytes and a count refusal a count, each under its own code, so a client
// names the unit by the code (D-02).
func TestASizeAndACountAreRefusedUnderTheirOwnCodes(t *testing.T) {
	for _, tc := range []struct {
		name          string
		err           error
		code, maximum string
	}{
		{"bytes", whiteboard.ConvertTooLarge(whiteboard.MaxArchiveYield), "whiteboards.convert_too_large", strconv.Itoa(whiteboard.MaxArchiveYield)},
		{"a count", whiteboard.ConvertTooManyParts(whiteboard.MaxXMLElements), "whiteboards.convert_too_many_parts", "200000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refusal := shared.AsError(tc.err)
			if refusal == nil || !errors.Is(tc.err, shared.ErrValidation) || refusal.DetailCode != tc.code || refusal.Params["maximum"] != tc.maximum || len(refusal.Params) != 1 {
				t.Errorf("got %v, want %s with maximum %s alone", tc.err, tc.code, tc.maximum)
			}
		})
	}
}

// plainSamples are a file's plain words and how they are stored, each read back as written by the
// client's own reader (packages/whiteboard/test/table.test.ts holds the same pairs).
var plainSamples = [][2]string{
	{"a*b*c", `a\*b\*c`},
	{"2*3*4 = 24", `2\*3\*4 = 24`},
	{"**Budget** draft", `\*\*Budget\*\* draft`},
	{"~~old~~ new", `\~\~old\~\~ new`},
	{"[x](https://example.org)", `\[x\](https://example.org)`},
	{"[](hubtask:entry/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)", `\[\](hubtask:entry/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)`},
	{"![](hubtask:view/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)", `!\[\](hubtask:view/0193a1b2-c3d4-7e5f-8a9b-0c1d2e3f4a5b)`},
	{"- not a list", `\- not a list`},
	{"1. first", `1\. first`},
	{"10. tenth", `10\. tenth`},
	{`C:\Users\me`, `C:\Users\me`},
	{`C:\temp\*.log`, `C:\temp\\\*.log`},
	{`ends with \`, `ends with \\`},
	{`\\server\share`, `\\\server\share`},
	{"snake_case_name", "snake_case_name"},
	{"_x_", "_x_"},
	{"`code`", "\\`code\\`"},
	{"<b>bold</b>", "<b>bold</b>"},
	{"# heading", "# heading"},
	{"a\n- b\n2. c", "a\n\\- b\n2\\. c"},
	{"price: 5 * 3 [EUR]", `price: 5 \* 3 \[EUR\]`},
	{"x (y) z", "x (y) z"},
}

func TestPlainWordsReadBackAsWritten(t *testing.T) {
	for _, sample := range plainSamples {
		if got := whiteboard.PlainWords(sample[0]); got != sample[1] {
			t.Errorf("%q is stored %q, want %q", sample[0], got, sample[1])
		}
	}
}

// Escaped words are written into room of their exact length, allocated once, so that a long text
// is not held twice while a buffer grown by doubling is copied.
func TestPlainWordsAllocateTheirTextOnce(t *testing.T) {
	for _, words := range []string{strings.Repeat("[{}],", 1<<16), strings.Repeat("- a\\\n", 1<<14), "*"} {
		if allocs := testing.AllocsPerRun(5, func() { _ = whiteboard.PlainWords(words) }); allocs != 1 {
			t.Errorf("%d bytes allocated %v times", len(words), allocs)
		}
	}
}

// A cut that would leave an escape's backslash alone at the end drops it, so the shortened words
// escape nothing that follows them.
func TestAShortenedTextKeepsNoHalfEscape(t *testing.T) {
	words := whiteboard.PlainWords(strings.Repeat("*", whiteboard.MaxTextLength))
	got, shortened := whiteboard.ShortenText(words)
	if !shortened || strings.HasSuffix(got, `\`) || utf8.RuneCountInString(got) > whiteboard.MaxTextLength {
		t.Fatalf("shortened %v to %d characters ending %q", shortened, utf8.RuneCountInString(got), got[len(got)-4:])
	}
	kept, _ := whiteboard.ShortenText(strings.Repeat("a", whiteboard.MaxTextLength-1) + `\\` + "b")
	if !strings.HasSuffix(kept, "a") {
		t.Errorf("a cut through an escaped backslash ends %q", kept[len(kept)-3:])
	}
}
