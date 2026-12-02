// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"encoding/json"
	"errors"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// xmindContent is the entry of an XMind file (version Zen and later) that holds its sheets.
const xmindContent = "content.json"

type xmindSheet struct {
	Title         string        `json:"title"`
	RootTopic     *xmindTopic   `json:"rootTopic"`
	Relationships []xmindLinked `json:"relationships"`
}

type xmindTopic struct {
	ID       string          `json:"id"`
	Title    string          `json:"title"`
	Children xmindChildren   `json:"children"`
	Notes    json.RawMessage `json:"notes"`
	Markers  members         `json:"markers"`
	Labels   members         `json:"labels"`
}

type xmindChildren struct {
	Attached []xmindTopic `json:"attached"`
	Detached []xmindTopic `json:"detached"`
}

type xmindLinked struct {
	End1ID string `json:"end1Id"`
	End2ID string `json:"end2Id"`
}

// xmindBounds hold an XMind file's lists before it is decoded: its sheets and topics to an
// outline's nodes, each node making a shape and a connector, its relationships to a board's
// objects.
var xmindBounds = []jsonBound{
	{key: "", most: domain.MaxOutlineNodes, refuse: tooMany},
	{key: "attached", most: domain.MaxOutlineNodes, total: true, refuse: func(found int) error { return tooMany(2 * found) }},
	{key: "detached", most: domain.MaxOutlineNodes, total: true, refuse: func(found int) error { return tooMany(2 * found) }},
	{key: "relationships", most: domain.MaxElements, total: true, refuse: tooMany},
}

var errNoList = errors.New("boardfile: no list")

// members is how many members a list holds, counted without decoding them: XMind's markers and
// labels are only counted (icon_left_out).
type members int

func (m *members) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*m = 0
		return nil
	}
	if data[0] != '[' {
		return errNoList
	}
	inner := bytes.TrimSpace(data[1 : len(data)-1])
	if len(inner) == 0 {
		*m = 0
		return nil
	}
	depth, quoted, escaped, count := 0, false, false, 1
	for _, c := range inner {
		switch {
		case escaped:
			escaped = false
		case quoted:
			escaped, quoted = c == '\\', c != '"'
		case c == '"':
			quoted = true
		case c == '[' || c == '{':
			depth++
		case c == ']' || c == '}':
			depth--
		case c == ',' && depth == 0:
			count++
		}
	}
	*m = members(count)
	return nil
}

// The frames that hold the sheets of a file of several, around their trees.
const (
	sheetMargin = 40
	sheetGap    = 80
)

// xmind reads an XMind file (§6.4.7): each sheet's root topic and its attached children, its
// detached ones as roots of their own, its relationships as extra connectors. A file of several
// sheets puts each in a frame named by its title, one below the other (page_as_frame).
func (r *reading) xmind(data []byte) error {
	archive, err := openZip(data, domain.FormatXmind)
	if err != nil {
		return err
	}
	entries, err := zipEntries(archive, domain.FormatXmind)
	if err != nil {
		return err
	}
	entry := entries[xmindContent]
	if entry == nil {
		return domain.ConvertMalformed(domain.FormatXmind)
	}
	raw, err := readEntry(entry, domain.MaxDocumentYield, &budget{left: domain.MaxDocumentYield}, domain.FormatXmind)
	if err != nil {
		return err
	}
	var sheets []xmindSheet
	if err := decodeJSON(r.ctx, raw, &sheets, domain.FormatXmind, xmindBounds...); err != nil {
		return err
	}
	var all []domain.Element
	top := 0.0
	for i, sheet := range sheets {
		if sheet.RootTopic == nil {
			return domain.ConvertMalformed(domain.FormatXmind)
		}
		sources := map[string]string{}
		var tree func(topic xmindTopic) domain.Tree
		tree = func(topic xmindTopic) domain.Tree {
			out := r.node(topic.ID, topic.Title, sources)
			if len(topic.Notes) > 0 && string(topic.Notes) != "null" {
				r.report.Add(domain.ReportNodeNoteLeftOut, out.ID)
			}
			r.report.AddMany(domain.ReportIconLeftOut, int(topic.Markers+topic.Labels), out.ID)
			for _, child := range topic.Children.Attached {
				out.Children = append(out.Children, tree(child))
			}
			return out
		}
		roots := []domain.Tree{tree(*sheet.RootTopic)}
		for _, detached := range sheet.RootTopic.Children.Detached {
			roots = append(roots, tree(detached))
		}
		arrows := make([]arrow, 0, len(sheet.Relationships))
		for _, link := range sheet.Relationships {
			arrows = append(arrows, arrow{from: link.End1ID, to: link.End2ID})
		}
		elements, err := r.outline(roots, arrows, sources)
		if err != nil {
			return err
		}
		if len(sheets) > 1 {
			elements = r.inFrame(elements, r.words(sheet.Title, ""), top)
			if i == 0 {
				r.report.AddMany(domain.ReportPageAsFrame, len(sheets))
			}
			_, _, _, bottom, _ := domain.Scene{Elements: elements}.Bounds()
			top = bottom + sheetGap
		}
		if len(all)+len(elements) > domain.MaxElements {
			return tooMany(len(all) + len(elements))
		}
		all = append(all, elements...)
	}
	if len(all) == 0 {
		return domain.ConvertMalformed(domain.FormatXmind)
	}
	r.elements = all
	if len(sheets) == 1 {
		r.title = firstLine(sheets[0].Title)
	}
	return nil
}

// inFrame moves a sheet's objects to stand from top down and puts a frame named by the sheet
// around them, first in drawing order so that it lies beneath.
func (r *reading) inFrame(elements []domain.Element, name string, top float64) []domain.Element {
	left, upper, right, bottom, _ := domain.Scene{Elements: elements}.Bounds()
	dy := top + sheetMargin - upper
	for i := range elements {
		elements[i].X += sheetMargin - left
		elements[i].Y += dy
	}
	frame := domain.Element{
		ID: r.ids.mint(), Kind: domain.KindFrame, X: 0, Y: top, Text: name,
		Width: right - left + 2*sheetMargin, Height: bottom - upper + 2*sheetMargin,
	}
	return append([]domain.Element{frame}, elements...)
}
