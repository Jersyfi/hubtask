// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"
	"math"
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// nativeFormat names Hubtask's own document (specification.md §2.9).
const nativeFormat = "hubtask.whiteboard"

// nativeDocument is the native file, version 1 or 2: ExportWhiteboard's answer, the clipboard's,
// and the board a package or an SVG carries.
type nativeDocument struct {
	Format   string
	Version  int
	Title    string
	Elements []nativeElement
	Files    []nativeFile
}

type nativeFile struct {
	MediaID     string
	Name        string
	ContentType string
	Path        string
	SHA256      string
}

// nativeElement is an object as the contract's WhiteboardElement writes it; null reads as absent.
type nativeElement struct {
	ID          string
	Kind        string
	X           float64
	Y           float64
	Width       float64
	Height      float64
	Text        string
	ColorToken  string
	Locked      bool
	Group       string
	Shape       string
	StrokeToken string
	Fill        string
	Rotation    float64
	TextSize    float64
	TextAlign   string
	StrokeWidth string
	StrokeStyle string
	From        string
	To          string
	Route       string
	Start       string
	End         string
	FromSide    string
	ToSide      string
	Target      *target
	Pen         string
	Points      []float64
	URL         string
	MediaID     string
	Rows        float64
	Cols        float64
	Cells       [][]string
	Head        *bool
	ColWidths   []float64
	Slide       float64
}

type target struct {
	Kind   string
	ID     string
	Anchor string
}

// readNative reads a native document, its lists counted against a board's bounds as they are read.
func readNative(ctx context.Context, data []byte, format domain.Format) (nativeDocument, error) {
	j := newJSONStream(ctx, data, format)
	var document nativeDocument
	if _, err := object(j, &document, nativeMembers); err != nil {
		return nativeDocument{}, err
	}
	return document, j.end()
}

var nativeMembers = []member[nativeDocument]{
	scalarMember("format", func(d *nativeDocument) *string { return &d.Format }),
	scalarMember("version", func(d *nativeDocument) *int { return &d.Version }),
	scalarMember("title", func(d *nativeDocument) *string { return &d.Title }),
	{name: "elements", read: func(j *jsonStream, d *nativeDocument) error {
		found := 0
		_, err := j.list(func() error {
			if found++; found > domain.MaxElements {
				return j.pass()
			}
			var e nativeElement
			_, err := object(j, &e, elementMembers)
			d.Elements = append(d.Elements, e)
			return err
		})
		if err == nil && found > domain.MaxElements {
			return tooMany(found)
		}
		return err
	}},
	{name: "files", read: func(j *jsonStream, d *nativeDocument) error {
		found := 0
		_, err := j.list(func() error {
			if found++; found > domain.MaxFiles {
				return j.pass()
			}
			var f nativeFile
			_, err := object(j, &f, fileMembers)
			d.Files = append(d.Files, f)
			return err
		})
		if err == nil && found > domain.MaxFiles {
			return domain.ConvertTooManyFiles(found, domain.MaxFiles)
		}
		return err
	}},
}

var fileMembers = []member[nativeFile]{
	scalarMember("media_id", func(f *nativeFile) *string { return &f.MediaID }),
	scalarMember("name", func(f *nativeFile) *string { return &f.Name }),
	scalarMember("content_type", func(f *nativeFile) *string { return &f.ContentType }),
	scalarMember("path", func(f *nativeFile) *string { return &f.Path }),
	scalarMember("sha256", func(f *nativeFile) *string { return &f.SHA256 }),
}

var targetMembers = []member[target]{
	scalarMember("kind", func(t *target) *string { return &t.Kind }),
	scalarMember("id", func(t *target) *string { return &t.ID }),
	scalarMember("anchor", func(t *target) *string { return &t.Anchor }),
}

// numbers reads a list of numbers of at most most members, each counted against the document's
// total; a present list is never nil.
func numbers(j *jsonStream, into *[]float64, most int) error {
	figures := j.figures[:0]
	ok, err := j.list(func() error {
		if len(figures) >= most {
			return j.malformed()
		}
		if j.numbers--; j.numbers < 0 {
			return j.tooLarge()
		}
		figures = append(figures, 0)
		return j.scalar(&figures[len(figures)-1])
	})
	if ok {
		*into = append(make([]float64, 0, len(figures)), figures...)
	}
	j.figures = figures
	return err
}

// cells reads a table's rows, at most MaxTableRows of at most MaxTableCols, each cell counted
// against the document's total; a present list is never nil.
func cells(j *jsonStream, e *nativeElement) error {
	ok, err := j.list(func() error {
		if len(e.Cells) >= domain.MaxTableRows {
			return j.malformed()
		}
		row := j.row[:0]
		ok, err := j.list(func() error {
			if len(row) >= domain.MaxTableCols {
				return j.malformed()
			}
			if j.cells--; j.cells < 0 {
				return j.tooLarge()
			}
			row = append(row, "")
			return j.scalar(&row[len(row)-1])
		})
		j.row = row
		if ok {
			e.Cells = append(e.Cells, append(make([]string, 0, len(row)), row...))
		} else {
			e.Cells = append(e.Cells, nil)
		}
		return err
	})
	if ok && e.Cells == nil {
		e.Cells = [][]string{}
	}
	return err
}

var elementMembers = []member[nativeElement]{
	scalarMember("id", func(e *nativeElement) *string { return &e.ID }),
	scalarMember("kind", func(e *nativeElement) *string { return &e.Kind }),
	scalarMember("x", func(e *nativeElement) *float64 { return &e.X }),
	scalarMember("y", func(e *nativeElement) *float64 { return &e.Y }),
	scalarMember("width", func(e *nativeElement) *float64 { return &e.Width }),
	scalarMember("height", func(e *nativeElement) *float64 { return &e.Height }),
	scalarMember("text", func(e *nativeElement) *string { return &e.Text }),
	scalarMember("color_token", func(e *nativeElement) *string { return &e.ColorToken }),
	scalarMember("locked", func(e *nativeElement) *bool { return &e.Locked }),
	scalarMember("group", func(e *nativeElement) *string { return &e.Group }),
	scalarMember("shape", func(e *nativeElement) *string { return &e.Shape }),
	scalarMember("stroke_token", func(e *nativeElement) *string { return &e.StrokeToken }),
	scalarMember("fill", func(e *nativeElement) *string { return &e.Fill }),
	scalarMember("rotation", func(e *nativeElement) *float64 { return &e.Rotation }),
	scalarMember("text_size", func(e *nativeElement) *float64 { return &e.TextSize }),
	scalarMember("text_align", func(e *nativeElement) *string { return &e.TextAlign }),
	scalarMember("stroke_width", func(e *nativeElement) *string { return &e.StrokeWidth }),
	scalarMember("stroke_style", func(e *nativeElement) *string { return &e.StrokeStyle }),
	scalarMember("from", func(e *nativeElement) *string { return &e.From }),
	scalarMember("to", func(e *nativeElement) *string { return &e.To }),
	scalarMember("route", func(e *nativeElement) *string { return &e.Route }),
	scalarMember("start", func(e *nativeElement) *string { return &e.Start }),
	scalarMember("end", func(e *nativeElement) *string { return &e.End }),
	scalarMember("from_side", func(e *nativeElement) *string { return &e.FromSide }),
	scalarMember("to_side", func(e *nativeElement) *string { return &e.ToSide }),
	{name: "target", read: func(j *jsonStream, e *nativeElement) error {
		var t target
		ok, err := object(j, &t, targetMembers)
		if ok {
			e.Target = &t
		}
		return err
	}},
	scalarMember("pen", func(e *nativeElement) *string { return &e.Pen }),
	{name: "points", read: func(j *jsonStream, e *nativeElement) error { return numbers(j, &e.Points, 2*domain.MaxStrokePoints) }},
	scalarMember("url", func(e *nativeElement) *string { return &e.URL }),
	scalarMember("media_id", func(e *nativeElement) *string { return &e.MediaID }),
	scalarMember("rows", func(e *nativeElement) *float64 { return &e.Rows }),
	scalarMember("cols", func(e *nativeElement) *float64 { return &e.Cols }),
	{name: "cells", read: cells},
	scalarMember("head", func(e *nativeElement) **bool { return &e.Head }),
	{name: "col_widths", read: func(j *jsonStream, e *nativeElement) error { return numbers(j, &e.ColWidths, domain.MaxTableCols) }},
	scalarMember("slide", func(e *nativeElement) *float64 { return &e.Slide }),
}

// native reads a native file.
func (r *reading) native(data []byte) error {
	document, err := readNative(r.ctx, data, domain.FormatNative)
	if err != nil {
		return err
	}
	return r.document(document, domain.FormatNative)
}

// document takes a native document's objects as they are, then judges them as a save would. An
// object of a kind this server does not know is left out, and a connector's end at it is freed.
func (r *reading) document(document nativeDocument, format domain.Format) error {
	if document.Format != nativeFormat {
		return domain.ConvertMalformed(format)
	}
	if document.Version != 1 && document.Version != 2 {
		return domain.ConvertUnsupported(string(format))
	}
	known := domain.Kinds()
	left := map[string]bool{}
	elements := make([]domain.Element, 0, len(document.Elements))
	for i, raw := range document.Elements {
		if i%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return err
			}
		}
		if !slices.Contains(known, raw.Kind) {
			r.report.AddSource(domain.ReportUnknownElementLeftOut, raw.Kind)
			left[raw.ID] = true
			continue
		}
		element, ok := r.nativeElement(raw)
		if !ok {
			return domain.ConvertMalformed(format)
		}
		elements = append(elements, element)
	}
	for i := range elements {
		if left[elements[i].From] {
			elements[i].From, elements[i].FromSide = "", ""
		}
		if left[elements[i].To] {
			elements[i].To, elements[i].ToSide = "", ""
		}
	}
	checked, err := domain.CheckScene(domain.Scene{Elements: elements}, r.source.Text)
	if err != nil {
		return domain.ConvertMalformed(format)
	}
	for _, e := range checked.Elements {
		r.ids.used[e.ID] = true
	}
	r.elements, r.title = checked.Elements, firstLine(document.Title)
	return nil
}

func (r *reading) nativeElement(raw nativeElement) (domain.Element, bool) {
	whole := func(value float64) (int, bool) {
		return int(value), value == math.Trunc(value) && math.Abs(value) <= math.MaxInt32
	}
	e := domain.Element{
		ID: raw.ID, Kind: domain.Kind(raw.Kind), X: raw.X, Y: raw.Y, Width: raw.Width, Height: raw.Height,
		Text: r.words(raw.Text, raw.ID), Colour: shared.LabelToken(raw.ColorToken), Locked: raw.Locked, Group: raw.Group,
		Shape: domain.Shape(raw.Shape), StrokeColour: shared.LabelToken(raw.StrokeToken), Fill: domain.Fill(raw.Fill),
		Rotation: raw.Rotation, TextAlign: domain.Align(raw.TextAlign), StrokeWidth: domain.StrokeWidth(raw.StrokeWidth),
		StrokeStyle: domain.StrokeStyle(raw.StrokeStyle), From: raw.From, To: raw.To, Route: domain.Route(raw.Route),
		Start: domain.Head(raw.Start), End: domain.Head(raw.End), FromSide: domain.Side(raw.FromSide),
		ToSide: domain.Side(raw.ToSide), Pen: domain.Pen(raw.Pen), URL: raw.URL, ColWidths: raw.ColWidths,
		NoHead: raw.Head != nil && !*raw.Head,
	}
	// A marker has no line style: one an older file carries is not read.
	if e.Kind == domain.KindStroke && e.Pen == domain.PenHighlighter {
		e.StrokeStyle = ""
	}
	var ok bool
	for _, member := range []struct {
		value float64
		into  *int
	}{{raw.TextSize, &e.TextSize}, {raw.Rows, &e.Rows}, {raw.Cols, &e.Cols}, {raw.Slide, &e.Slide}} {
		if *member.into, ok = whole(member.value); !ok {
			return domain.Element{}, false
		}
	}
	if len(raw.Points)%2 != 0 {
		return domain.Element{}, false
	}
	for i := 0; i+1 < len(raw.Points); i += 2 {
		e.Points = append(e.Points, domain.Point{X: raw.Points[i], Y: raw.Points[i+1]})
	}
	if raw.Cells != nil {
		e.Cells = make([][]string, len(raw.Cells))
		for row, cells := range raw.Cells {
			e.Cells[row] = make([]string, len(cells))
			for col, cell := range cells {
				e.Cells[row][col] = r.words(cell, raw.ID)
			}
		}
	}
	if raw.MediaID != "" {
		id, err := shared.ParseID(raw.MediaID)
		if err != nil {
			return domain.Element{}, false
		}
		e.Media = id
	}
	if raw.Target != nil {
		id, err := shared.ParseID(raw.Target.ID)
		if err != nil {
			return domain.Element{}, false
		}
		e.Target = reference.Reference{Kind: reference.Kind(raw.Target.Kind), ID: id, Anchor: raw.Target.Anchor}
	}
	return e, true
}

// firstLine is a title as a board holds it: its first line, at most 200 characters.
func firstLine(title string) string {
	if end := strings.IndexAny(title, "\r\n"); end >= 0 {
		title = title[:end]
	}
	return domain.FirstCharacters(domain.CleanWords(title), domain.MaxTitleLength)
}
