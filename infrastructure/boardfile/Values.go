// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"strings"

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

// csvReader reads RFC 4180 values strictly: quotes as the standard says them, every record as wide
// as the first.
func csvReader(source io.Reader) *csv.Reader {
	reader := csv.NewReader(source)
	reader.LazyQuotes = false
	reader.FieldsPerRecord = 0
	return reader
}

// eachRecord hands each record of the values to use, in order; a record is valid only during the
// call. It answers how many there were.
func (r *reading) eachRecord(data []byte, use func(record []string)) (int, error) {
	count := 0
	if r.format == domain.FormatCSV {
		reader := csvReader(bytes.NewReader(data))
		reader.ReuseRecord = true
		for ; ; count++ {
			record, err := reader.Read()
			if errors.Is(err, io.EOF) {
				return count, nil
			}
			if err != nil {
				return 0, domain.ConvertMalformed(domain.FormatCSV)
			}
			if err := r.tick(count); err != nil {
				return 0, err
			}
			use(record)
		}
	}
	var fields []string
	for line := range strings.Lines(domain.CleanWords(string(data))) {
		line = strings.TrimSuffix(line, "\n")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if err := r.tick(count); err != nil {
			return 0, err
		}
		fields = fields[:0]
		for field := range strings.SplitSeq(line, "\t") {
			fields = append(fields, field)
		}
		use(fields)
		count++
	}
	return count, nil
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
	var kept [][]string
	cols := 0
	rows, err := r.eachRecord(data, func(record []string) {
		cols = max(cols, len(record))
		if len(kept) < domain.MaxTableRows {
			kept = append(kept, slices.Clone(record))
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
	id := r.ids.mint()
	cells := make([][]string, len(kept))
	for i, record := range kept {
		cells[i] = make([]string, cols)
		for c, value := range record {
			cells[i][c] = r.words(value, id)
		}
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
	found, index := 0, 0
	records, err := r.eachRecord(data, func(record []string) {
		row := index
		index++
		if r.source.HeadRow {
			if row == 0 {
				return
			}
			row--
		}
		keep := func(words string, col int) {
			if found++; found <= domain.MaxElements {
				kept = append(kept, placed{words: words, row: row, col: col})
			}
		}
		if perCell {
			for col, value := range record {
				if strings.TrimSpace(value) != "" {
					keep(value, col)
				}
			}
			return
		}
		var lines []string
		for _, value := range record {
			if strings.TrimSpace(value) != "" {
				lines = append(lines, value)
			}
		}
		if len(lines) > 0 {
			keep(strings.Join(lines, "\n"), 0)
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
		ID: id, Kind: domain.KindSticky, X: x, Y: y, Width: noteSize, Height: noteSize, Text: r.words(words, id),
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
