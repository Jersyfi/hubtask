// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"unicode"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// The measures of values and text on a board (§6.4.8).
const (
	columnWidth = 160
	rowHeight   = 40
	noteSize    = 160
	noteStep    = 180
	noteColumns = 10
)

var errNotValues = errors.New("boardfile: not RFC 4180 values")

// csvFields reads values by RFC 4180 as encoding/csv reads them with LazyQuotes off and every
// record as wide as the first, but field by field, so that no record is ever built. With use, each
// field is handed to it with its record's and its own index and whether it ends its record, a
// quoted one unescaped into a buffer the fields share; value is valid only during the call.
// Without, nothing is allocated. It answers the records and the first record's fields.
func csvFields(ctx context.Context, data []byte, use func(row, col int, value []byte, last bool)) (rows, width int, err error) {
	var buffer []byte
	for at, fields := 0, 0; at < len(data); rows++ {
		if n := lineEnd(data, at); n > 0 {
			at += n
			rows--
			continue
		}
		col := 0
		for last := false; !last; col++ {
			if fields++; fields%tick == 0 {
				if err := ctx.Err(); err != nil {
					return 0, 0, err
				}
			}
			var value []byte
			if at < len(data) && data[at] == '"' {
				buffer = buffer[:0]
				for at++; ; {
					quote := bytes.IndexByte(data[at:], '"')
					if quote < 0 {
						return 0, 0, errNotValues
					}
					if use != nil {
						buffer = appendLines(buffer, data[at:at+quote])
					}
					if at += quote + 1; at < len(data) && data[at] == '"' {
						if use != nil {
							buffer = append(buffer, '"')
						}
						at++
						continue
					}
					break
				}
				value = buffer
				switch n := lineEnd(data, at); {
				case at < len(data) && data[at] == ',':
					at++
				case n > 0 || at == len(data):
					at, last = at+n, true
				default:
					return 0, 0, errNotValues
				}
			} else {
				end := at + bytes.IndexAny(data[at:], ",\n")
				if end < at {
					end = len(data)
				}
				value = data[at:end]
				if end == len(data) || data[end] == '\n' {
					value, last = bytes.TrimSuffix(value, []byte("\r")), true
				}
				if bytes.IndexByte(value, '"') >= 0 {
					return 0, 0, errNotValues
				}
				at = min(end+1, len(data))
			}
			if width > 0 && col >= width {
				return 0, 0, errNotValues
			}
			if use != nil {
				use(rows, col, value, last)
			}
		}
		if width == 0 {
			width = col
		} else if col != width {
			return 0, 0, errNotValues
		}
	}
	return rows, width, nil
}

// lineEnd answers the length of the line's end at at: LF, CR LF, or a CR the data ends with; 0 for
// none.
func lineEnd(data []byte, at int) int {
	switch {
	case at >= len(data):
		return 0
	case data[at] == '\n':
		return 1
	case data[at] == '\r' && at+1 < len(data) && data[at+1] == '\n':
		return 2
	case data[at] == '\r' && at+1 == len(data):
		return 1
	}
	return 0
}

// appendLines appends a quoted field's bytes, each CR LF as LF, as a line's end reads.
func appendLines(buffer, part []byte) []byte {
	for {
		crlf := bytes.Index(part, []byte("\r\n"))
		if crlf < 0 {
			return append(buffer, part...)
		}
		buffer = append(append(buffer, part[:crlf]...), '\n')
		part = part[crlf+2:]
	}
}

// tsvFields reads tab-separated values line by line - LF, CR LF or CR ends a line - handing each
// field to use as csvFields does; a line of spaces alone is none. It answers the records.
func (r *reading) tsvFields(data []byte, use func(row, col int, value []byte, last bool)) (int, error) {
	rows := 0
	for at := 0; at < len(data); {
		end := at + bytes.IndexAny(data[at:], "\r\n")
		if end < at {
			end = len(data)
		}
		line := data[at:end]
		at = end + lineEnd(data, end)
		if end < len(data) && at == end {
			at++
		}
		if blank(line) {
			continue
		}
		if err := r.tick(rows); err != nil {
			return 0, err
		}
		for col := 0; ; col++ {
			tab := bytes.IndexByte(line, '\t')
			if tab < 0 {
				use(rows, col, line, true)
				break
			}
			use(rows, col, line[:tab], false)
			line = line[tab+1:]
		}
		rows++
	}
	return rows, nil
}

// blank reports whether words hold nothing but spaces and NUL, which a board's words drop.
func blank(words []byte) bool {
	return len(bytes.TrimFunc(words, func(c rune) bool { return c == 0 || unicode.IsSpace(c) })) == 0
}

// eachField hands each field of the values to use, in order (csvFields); it answers how many
// records there were.
func (r *reading) eachField(data []byte, use func(row, col int, value []byte, last bool)) (int, error) {
	if r.format == domain.FormatTSV {
		return r.tsvFields(data, use)
	}
	rows, _, err := csvFields(r.ctx, data, use)
	if errors.Is(err, errNotValues) {
		return 0, domain.ConvertMalformed(domain.FormatCSV)
	}
	return rows, err
}

// tick asks every so many records or lines whether the deadline passed.
func (r *reading) tick(n int) error {
	if n%tick == 0 {
		return r.ctx.Err()
	}
	return nil
}

// values reads CSV or TSV - a spreadsheet's clipboard is TSV - as a table, a note per row or a note
// per cell (§6.4.8). The head row is a table's head, and no note. Only what a board can hold is
// kept of the records; the rest is counted for the refusal.
func (r *reading) values(data []byte) error {
	switch r.source.ValuesAs {
	case domain.ValuesAsNotePerRow, domain.ValuesAsNotePerCell:
		return r.notes(data, r.source.ValuesAs == domain.ValuesAsNotePerCell)
	}
	return r.table(data)
}

func (r *reading) table(data []byte) error {
	id := r.ids.mint()
	var kept [][]string
	cols := 0
	rows, err := r.eachField(data, func(row, col int, value []byte, _ bool) {
		cols = max(cols, col+1)
		if row < domain.MaxTableRows && col < domain.MaxTableCols {
			if col == 0 {
				kept = append(kept, nil)
			}
			kept[row] = append(kept[row], r.plainWords(string(value), id))
		}
	})
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ConvertMalformed(r.format)
	}
	if rows > domain.MaxTableRows || cols > domain.MaxTableCols {
		return domain.ConvertTableTooLarge(rows, cols)
	}
	cells := make([][]string, len(kept))
	for i, record := range kept {
		cells[i] = make([]string, cols)
		copy(cells[i], record)
	}
	r.elements = []domain.Element{{
		ID: id, Kind: domain.KindTable, Rows: rows, Cols: cols, Cells: cells, NoHead: !r.source.HeadRow,
		Width: float64(columnWidth * cols), Height: float64(rowHeight * rows),
	}}
	return nil
}

// placed is a note's words and where in the grid it stands.
type placed struct {
	words    string
	row, col int
}

// notes makes a sticky note per row, or per cell, of the records after the head row where there is
// one; an empty row or cell makes none.
func (r *reading) notes(data []byte, perCell bool) error {
	var kept []placed
	var joined []byte
	found := 0
	keep := func(words string, row, col int) {
		if found++; found <= domain.MaxElements {
			kept = append(kept, placed{words: words, row: row, col: col})
		}
	}
	records, err := r.eachField(data, func(row, col int, value []byte, last bool) {
		if r.source.HeadRow {
			if row == 0 {
				return
			}
			row--
		}
		switch {
		case blank(value):
		case perCell:
			keep(string(value), row, col)
		default:
			joined = room(joined, len(value)+1)
			if len(joined) > 0 {
				joined = append(joined, '\n')
			}
			joined = append(joined, value...)
		}
		if last && len(joined) > 0 {
			keep(string(joined), row, 0)
			joined = joined[:0]
		}
	})
	if err != nil {
		return err
	}
	if records == 0 {
		return domain.ConvertMalformed(r.format)
	}
	if found > domain.MaxElements {
		return tooMany(found)
	}
	for i, note := range kept {
		if perCell {
			r.sticky(note.words, float64(note.col*noteStep), float64(note.row*noteStep))
		} else {
			r.sticky(note.words, float64(i%noteColumns*noteStep), float64(i/noteColumns*noteStep))
		}
	}
	return nil
}

// room answers b with room for n more bytes, doubled by hand as bytes.Buffer doubles it: the race
// detector's build compiles bytes.Buffer's append(b, make(…)...) without its optimisation, so that
// each doubling is allocated twice (security.md §7).
func room(b []byte, n int) []byte {
	if len(b)+n <= cap(b) {
		return b
	}
	grown := make([]byte, len(b), max(2*cap(b), len(b)+n))
	copy(grown, b)
	return grown
}

// notesInAGrid puts one sticky note per text in a grid of ten columns.
func (r *reading) notesInAGrid(notes []string) error {
	if len(notes) > domain.MaxElements {
		return tooMany(len(notes))
	}
	for i, words := range notes {
		if i%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return err
			}
		}
		r.sticky(words, float64(i%noteColumns*noteStep), float64(i/noteColumns*noteStep))
	}
	return nil
}

func (r *reading) sticky(words string, x, y float64) {
	id := r.ids.mint()
	r.elements = append(r.elements, domain.Element{
		ID: id, Kind: domain.KindSticky, X: x, Y: y, Width: noteSize, Height: noteSize, Text: r.plainWords(words, id),
	})
}

// plainText reads text as one sticky note per non-empty line (§6.4.8).
func (r *reading) plainText(data []byte) error {
	var notes []string
	found := 0
	for line := range strings.Lines(domain.CleanWords(string(data))) {
		words := strings.TrimSpace(line)
		if words == "" {
			continue
		}
		if err := r.tick(found); err != nil {
			return err
		}
		if found++; found <= domain.MaxElements {
			notes = append(notes, words)
		}
	}
	if found == 0 {
		return domain.ConvertMalformed(domain.FormatPlainText)
	}
	if found > domain.MaxElements {
		return tooMany(found)
	}
	return r.notesInAGrid(notes)
}
