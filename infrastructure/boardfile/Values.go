// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"encoding/csv"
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

// csvRecords reads RFC 4180 values strictly: quotes as the standard says them, every record as
// wide as the first.
func csvRecords(text string) ([][]string, error) {
	reader := csv.NewReader(strings.NewReader(text))
	reader.LazyQuotes = false
	reader.FieldsPerRecord = 0
	return reader.ReadAll()
}

// tsvRecords reads tab-separated values: no quoting, a record per non-empty line.
func tsvRecords(text string) [][]string {
	var out [][]string
	for _, line := range strings.Split(domain.CleanWords(text), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		out = append(out, strings.Split(line, "\t"))
	}
	return out
}

// values reads CSV or TSV - a spreadsheet's clipboard is TSV - as a table, a note per row or a note
// per cell (§6.4.8). The head row is a table's head, and no note.
func (r *reading) values(data []byte) error {
	var records [][]string
	if r.format == domain.FormatCSV {
		var err error
		if records, err = csvRecords(string(data)); err != nil || len(records) == 0 {
			return domain.ConvertMalformed(domain.FormatCSV)
		}
	} else if records = tsvRecords(string(data)); len(records) == 0 {
		return domain.ConvertMalformed(domain.FormatTSV)
	}
	switch r.source.ValuesAs {
	case domain.ValuesAsNotePerRow:
		return r.notesPerRow(records)
	case domain.ValuesAsNotePerCell:
		return r.notesPerCell(records)
	}
	return r.table(records)
}

func (r *reading) table(records [][]string) error {
	cols := 0
	for _, record := range records {
		cols = max(cols, len(record))
	}
	if len(records) > domain.MaxTableRows || cols > domain.MaxTableCols {
		return domain.ConvertTableTooLarge(len(records), cols)
	}
	id := r.ids.mint()
	cells := make([][]string, len(records))
	for i, record := range records {
		cells[i] = make([]string, cols)
		for c, value := range record {
			cells[i][c] = r.words(value, id)
		}
	}
	r.elements = []domain.Element{{
		ID: id, Kind: domain.KindTable, Rows: len(records), Cols: cols, Cells: cells, NoHead: !r.source.HeadRow,
		Width: float64(columnWidth * cols), Height: float64(rowHeight * len(records)),
	}}
	return nil
}

// body is the records a note is made of: without the head row where there is one.
func (r *reading) body(records [][]string) [][]string {
	if r.source.HeadRow && len(records) > 0 {
		return records[1:]
	}
	return records
}

func (r *reading) notesPerRow(records [][]string) error {
	var notes []string
	for _, record := range r.body(records) {
		var lines []string
		for _, value := range record {
			if strings.TrimSpace(value) != "" {
				lines = append(lines, value)
			}
		}
		if len(lines) > 0 {
			notes = append(notes, strings.Join(lines, "\n"))
		}
	}
	return r.notesInAGrid(notes)
}

func (r *reading) notesPerCell(records [][]string) error {
	body := r.body(records)
	count := 0
	for _, record := range body {
		for _, value := range record {
			if strings.TrimSpace(value) != "" {
				count++
			}
		}
	}
	if count > domain.MaxElements {
		return tooMany(count)
	}
	for row, record := range body {
		for col, value := range record {
			if strings.TrimSpace(value) == "" {
				continue
			}
			r.sticky(value, float64(col*noteStep), float64(row*noteStep))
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
	for _, line := range strings.Split(domain.CleanWords(string(data)), "\n") {
		if strings.TrimSpace(line) != "" {
			notes = append(notes, strings.TrimSpace(line))
		}
	}
	if len(notes) == 0 {
		return domain.ConvertMalformed(domain.FormatPlainText)
	}
	return r.notesInAGrid(notes)
}
