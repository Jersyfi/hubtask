// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"slices"
	"strings"
	"testing"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TestValuesAreReadAsEncodingCSVReadsThem holds the field-by-field reader to the records and
// refusals of encoding/csv with LazyQuotes off and every record as wide as the first, over every
// short text of the characters that matter and many longer ones.
func TestValuesAreReadAsEncodingCSVReadsThem(t *testing.T) {
	alphabet := []byte{'a', ',', '"', '\n', '\r', ' '}
	var texts [][]byte
	var all func(prefix []byte, left int)
	all = func(prefix []byte, left int) {
		texts = append(texts, slices.Clone(prefix))
		if left == 0 {
			return
		}
		for _, c := range alphabet {
			all(append(prefix, c), left-1)
		}
	}
	all(nil, 7)
	seed := uint64(1)
	next := func(n int) int {
		seed = seed*6364136223846793005 + 1442695040888963407
		return int(seed>>33) % n
	}
	for range 200_000 {
		text := make([]byte, next(24))
		for i := range text {
			text[i] = alphabet[next(len(alphabet))]
		}
		texts = append(texts, text)
	}
	for _, text := range texts {
		reader := csv.NewReader(bytes.NewReader(text))
		want, wantErr := reader.ReadAll()
		var got [][]string
		rows, width, err := csvFields(context.Background(), text, func(row, col int, value []byte, last bool) {
			if col == 0 {
				got = append(got, nil)
			}
			got[row] = append(got[row], string(value))
		})
		if (err != nil) != (wantErr != nil) {
			t.Fatalf("%q: refused %v, encoding/csv %v", text, err, wantErr)
		}
		if err != nil {
			continue
		}
		if rows != len(want) || !slices.EqualFunc(got, want, slices.Equal[[]string]) || (rows > 0 && width != len(want[0])) {
			t.Fatalf("%q: read %q (%d records of %d), encoding/csv %q", text, got, rows, width, want)
		}
		if counted, _, _ := csvFields(context.Background(), text, nil); counted != rows {
			t.Fatalf("%q: counted %d records without reading them, %d with", text, counted, rows)
		}
	}
}

// TestValuesStayWithinTheirMemory holds text and values, recognised or named, to the memory of
// TestEveryReaderStaysWithinItsMemory however many lines, however wide a row and however long a
// quoted field: no record is built, and recognising values allocates nothing.
func TestValuesStayWithinTheirMemory(t *testing.T) {
	tooMany, tableTooLarge := "whiteboards.convert_too_many_elements", "whiteboards.convert_table_too_large"
	row := func(field string, n int) []byte { return append(bytes.Repeat([]byte(field), n), "a\n"...) }
	const size = 32 << 20
	lines := func(head, line string) []byte {
		var out bytes.Buffer
		out.WriteString(head)
		for out.Len() < size {
			out.WriteString(line)
		}
		return out.Bytes()
	}
	for _, tc := range []struct {
		name    string
		content []byte
		code    string
	}{
		{"one line", bytes.Repeat([]byte("ab "), size/3), ""},
		{"one line of wide characters", bytes.Repeat([]byte("é "), size/3), ""},
		{"one line of commas", bytes.Repeat([]byte("a, b "), size/5), ""},
		{"a line a note", lines("", "ab cd\n"), tooMany},
		{"lines ended CR LF", lines("", "ab cd\r\n"), tooMany},
		{"an item of many lines", lines("- item\n", "continuation\n"), ""},
		{"values", lines("", "a,b\n"), tableTooLarge},
		{"tab-separated values", lines("", "a\tb\n"), tableTooLarge},
		{"a row of 8 MiB of commas", append(bytes.Repeat([]byte(","), 8<<20), "\n,\n"...), ""},
		{"two rows of 2 Mi fields", append(row("a,", 2<<20), row("a,", 2<<20)...), tableTooLarge},
		{"a quoted field of 8 MiB", []byte(`"` + strings.Repeat("a", 8<<20) + `",b` + "\nc,d\n"), ""},
		{"a quoted field of 8 MiB of quotes", []byte(`"` + strings.Repeat(`""`, 4<<20) + `",b` + "\nc,d\n"), ""},
		{"tab-separated rows of 2 Mi fields", append(row("a\t", 2<<20), row("a\t", 2<<20)...), tableTooLarge},
	} {
		t.Run("recognised: "+tc.name, func(t *testing.T) { holdsItsMemory(t, source(tc.content), 0, tc.code) })
	}
	for _, tc := range []struct {
		name string
		as   domain.ValuesAs
		code string
	}{
		{"as a table", domain.ValuesAsTable, tableTooLarge},
		{"a note a row", domain.ValuesAsNotePerRow, ""},
		{"a note a cell", domain.ValuesAsNotePerCell, tooMany},
	} {
		t.Run("named: a row of 4 Mi fields, "+tc.name, func(t *testing.T) {
			s := source(row("a,", 4<<20))
			s.Format, s.ValuesAs, s.HeadRow = domain.FormatCSV, tc.as, false
			holdsItsMemory(t, s, 0, tc.code)
		})
	}
	t.Run("named: tab-separated, a row of 8 Mi tabs", func(t *testing.T) {
		s := source(bytes.Repeat([]byte("\t"), 8<<20))
		s.Format = domain.FormatTSV
		holdsItsMemory(t, s, 0, "whiteboards.convert_file_malformed")
	})
	t.Run("recognising allocates nothing", func(t *testing.T) {
		data := append(bytes.Repeat([]byte(`"a""b",`), 1<<20), "c\nd,e\n"...)
		if allocations := testing.AllocsPerRun(3, func() { _, _ = isCSV(context.Background(), data) }); allocations > 0 {
			t.Fatalf("recognising values allocated %.0f times", allocations)
		}
	})
}

// TestRecognisingStopsAtTheDeadline: the loops that recognise a text or a JSON document ask for
// the conversion's deadline as they go, so a large file past it is not recognised to its end.
func TestRecognisingStopsAtTheDeadline(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, tc := range []struct {
		name    string
		content []byte
	}{
		{"values", bytes.Repeat([]byte("a,b\n"), 1<<20)},
		{"tab-separated values", bytes.Repeat([]byte("a\tb\n"), 1<<20)},
		{"a text", bytes.Repeat([]byte("a line\n"), 1<<20)},
		{"a JSON document", many(`{`, `"a":0`, `}`, 4<<20)},
	} {
		if _, err := detect(ctx, tc.content); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: recognised past the deadline, answering %v", tc.name, err)
		}
	}
}
