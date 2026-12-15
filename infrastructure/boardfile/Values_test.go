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

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TestValuesAreReadAsEncodingCSVReadsThem holds the field-by-field reader to the records and
// refusals of encoding/csv with LazyQuotes off and every record as wide as the first, over every
// short text of the characters that matter and many longer ones.
func TestValuesAreReadAsEncodingCSVReadsThem(t *testing.T) {
	t.Parallel()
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
// quoted field: no record is built. Each shape is read at two sizes (small, large), and what it
// takes beyond is held to the rule's multiple of the bytes beyond, in a process of its own (alone).
func TestValuesStayWithinTheirMemory(t *testing.T) {
	t.Parallel()
	tooMany, tableTooLarge := "whiteboards.convert_too_many_elements", "whiteboards.convert_table_too_large"
	row := func(field string, n int) []byte { return append(bytes.Repeat([]byte(field), n), "a\n"...) }
	lines := func(head, line string) func(int) []byte {
		return func(size int) []byte {
			var out bytes.Buffer
			out.WriteString(head)
			for out.Len() < size {
				out.WriteString(line)
			}
			return out.Bytes()
		}
	}
	named := func(format domain.Format, as domain.ValuesAs, content func(int) []byte) func(int) repository.ConvertSource {
		return func(size int) repository.ConvertSource {
			s := source(content(size))
			s.Format, s.ValuesAs, s.HeadRow = format, as, false
			return s
		}
	}
	recognised := func(content func(int) []byte) func(int) repository.ConvertSource {
		return func(size int) repository.ConvertSource { return source(content(size)) }
	}
	for _, tc := range []struct {
		name    string
		content func(size int) repository.ConvertSource
		code    string
	}{
		{"recognised: one line", recognised(func(size int) []byte { return bytes.Repeat([]byte("ab "), size/3) }), ""},
		{"recognised: one line of wide characters", recognised(func(size int) []byte { return bytes.Repeat([]byte("é "), size/3) }), ""},
		{"recognised: one line of commas", recognised(func(size int) []byte { return bytes.Repeat([]byte("a, b "), size/5) }), ""},
		{"recognised: a line a note", recognised(lines("", "ab cd\n")), tooMany},
		{"recognised: lines ended CR LF", recognised(lines("", "ab cd\r\n")), tooMany},
		{"recognised: an item of many lines", recognised(lines("- item\n", "continuation\n")), ""},
		{"recognised: values", recognised(lines("", "a,b\n")), tableTooLarge},
		{"recognised: tab-separated values", recognised(lines("", "a\tb\n")), tableTooLarge},
		{"recognised: a row of commas", recognised(func(size int) []byte { return append(bytes.Repeat([]byte(","), size), "\n,\n"...) }), ""},
		{"recognised: two rows of many fields", recognised(func(size int) []byte { return append(row("a,", size/4), row("a,", size/4)...) }), tableTooLarge},
		{"recognised: a quoted field", recognised(func(size int) []byte { return []byte(`"` + strings.Repeat("a", size) + `",b` + "\nc,d\n") }), ""},
		{"recognised: a quoted field of quotes", recognised(func(size int) []byte { return []byte(`"` + strings.Repeat(`""`, size/2) + `",b` + "\nc,d\n") }), ""},
		{"recognised: tab-separated rows of many fields", recognised(func(size int) []byte { return append(row("a\t", size/4), row("a\t", size/4)...) }), tableTooLarge},
		{"named: a row of many fields, as a table", named(domain.FormatCSV, domain.ValuesAsTable, func(size int) []byte { return row("a,", size/2) }), tableTooLarge},
		{"named: a row of many fields, a note a row", named(domain.FormatCSV, domain.ValuesAsNotePerRow, func(size int) []byte { return row("a,", size/2) }), ""},
		{"named: a row of many fields, a note a cell", named(domain.FormatCSV, domain.ValuesAsNotePerCell, func(size int) []byte { return row("a,", size/2) }), tooMany},
		{"named: tab-separated, a row of tabs", func(size int) repository.ConvertSource {
			s := source(bytes.Repeat([]byte("\t"), size))
			s.Format = domain.FormatTSV
			return s
		}, "whiteboards.convert_file_malformed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !alone(t) {
				return
			}
			first, second := tc.content(small), tc.content(large)
			total, peak, read := holdsItsMemory(t, first, 0, tc.code, byRule)
			totalAfter, peakAfter, readAfter := holdsItsMemory(t, second, 0, tc.code, byRule)
			heldGrownBy(t, first, second, peak, peakAfter, readAfter-read, byRule.held)
			grownBy(t, "allocated in all", total, totalAfter, readAfter-read, byRule.total)
		})
	}
}

// TestRecognisingValuesAllocatesNothing: recognising values builds no record. It runs alone, not
// beside TestValuesStayWithinTheirMemory, since it counts the whole process's allocations.
func TestRecognisingValuesAllocatesNothing(t *testing.T) {
	data := append(bytes.Repeat([]byte(`"a""b",`), 1<<20), "c\nd,e\n"...)
	if allocations := testing.AllocsPerRun(3, func() { _, _ = isCSV(context.Background(), data) }); allocations > 0 {
		t.Fatalf("recognising values allocated %.0f times", allocations)
	}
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
