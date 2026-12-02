// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"math"
	"slices"

	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// nativeFormat names Hubtask's own document (specification.md §2.9).
const nativeFormat = "hubtask.whiteboard"

// nativeDocument is the native file, version 1 or 2: ExportWhiteboard's answer, the clipboard's,
// and the board a package or an SVG carries.
type nativeDocument struct {
	Format   string          `json:"format"`
	Version  int             `json:"version"`
	Title    string          `json:"title"`
	Elements []nativeElement `json:"elements"`
	Files    []nativeFile    `json:"files"`
}

type nativeFile struct {
	MediaID     string `json:"media_id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	Path        string `json:"path"`
	SHA256      string `json:"sha256"`
}

// nativeElement is an object as the contract's WhiteboardElement writes it; null reads as absent.
type nativeElement struct {
	ID          string     `json:"id"`
	Kind        string     `json:"kind"`
	X           float64    `json:"x"`
	Y           float64    `json:"y"`
	Width       float64    `json:"width"`
	Height      float64    `json:"height"`
	Text        string     `json:"text"`
	ColorToken  string     `json:"color_token"`
	Locked      bool       `json:"locked"`
	Group       string     `json:"group"`
	Shape       string     `json:"shape"`
	StrokeToken string     `json:"stroke_token"`
	Fill        string     `json:"fill"`
	Rotation    float64    `json:"rotation"`
	TextSize    float64    `json:"text_size"`
	TextAlign   string     `json:"text_align"`
	StrokeWidth string     `json:"stroke_width"`
	StrokeStyle string     `json:"stroke_style"`
	From        string     `json:"from"`
	To          string     `json:"to"`
	Route       string     `json:"route"`
	Start       string     `json:"start"`
	End         string     `json:"end"`
	FromSide    string     `json:"from_side"`
	ToSide      string     `json:"to_side"`
	Target      *target    `json:"target"`
	Pen         string     `json:"pen"`
	Points      []float64  `json:"points"`
	URL         string     `json:"url"`
	MediaID     string     `json:"media_id"`
	Rows        float64    `json:"rows"`
	Cols        float64    `json:"cols"`
	Cells       [][]string `json:"cells"`
	Head        *bool      `json:"head"`
	ColWidths   []float64  `json:"col_widths"`
	Slide       float64    `json:"slide"`
}

type target struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Anchor string `json:"anchor"`
}

// nativeBounds are the bounds of a native document's lists, judged before it is decoded: the
// objects a board holds, a stroke's points, a table's rows, columns and widths, a board's files.
func nativeBounds(format domain.Format) []jsonBound {
	malformed := func(int) error { return domain.ConvertMalformed(format) }
	return []jsonBound{
		{key: "elements", most: domain.MaxElements, refuse: tooMany},
		{key: "points", most: 2 * domain.MaxStrokePoints, refuse: malformed},
		{key: "cells", most: domain.MaxTableRows, refuse: malformed},
		{key: "cells[]", most: domain.MaxTableCols, refuse: malformed},
		{key: "col_widths", most: domain.MaxTableCols, refuse: malformed},
		{key: "files", most: domain.MaxFiles, refuse: func(found int) error { return domain.ConvertTooManyFiles(found, domain.MaxFiles) }},
	}
}

// native reads a native file.
func (r *reading) native(data []byte) error {
	var document nativeDocument
	if err := decodeJSON(r.ctx, data, &document, domain.FormatNative, nativeBounds(domain.FormatNative)...); err != nil {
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
	for i, c := range title {
		if c == '\n' || c == '\r' {
			title = title[:i]
			break
		}
	}
	runes := []rune(domain.CleanWords(title))
	if len(runes) > domain.MaxTitleLength {
		runes = runes[:domain.MaxTitleLength]
	}
	return string(runes)
}
