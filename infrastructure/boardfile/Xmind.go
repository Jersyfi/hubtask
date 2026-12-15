// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"context"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// xmindContent is the entry of an XMind file (version Zen and later) that holds its sheets.
const xmindContent = "content.json"

type xmindSheet struct {
	Title         string
	RootTopic     *xmindTopic
	Relationships []xmindLinked
}

// xmindTopic is a topic; its notes are only noticed and its markers and labels only counted
// (node_note_left_out, icon_left_out).
type xmindTopic struct {
	ID, Title       string
	Children        xmindChildren
	Noted           bool
	Markers, Labels int
}

type xmindChildren struct {
	Attached, Detached []xmindTopic
}

type xmindLinked struct {
	End1ID, End2ID string
}

// readXmind reads content.json: its sheets to an outline's nodes, every topic of every sheet to the
// nodes of one outline, each making a shape and a connector, its relationships to a board's objects.
func readXmind(ctx context.Context, data []byte) ([]xmindSheet, error) {
	j := newJSONStream(ctx, data, domain.FormatXmind)
	var sheets []xmindSheet
	if _, err := j.list(func() error {
		if len(sheets) >= domain.MaxOutlineNodes {
			return tooMany(len(sheets) + 1)
		}
		var sheet xmindSheet
		_, err := object(j, &sheet, sheetMembers)
		sheets = append(sheets, sheet)
		return err
	}); err != nil {
		return nil, err
	}
	return sheets, j.end()
}

var sheetMembers = []member[xmindSheet]{
	scalarMember("title", func(s *xmindSheet) *string { return &s.Title }),
	{name: "rootTopic", read: func(j *jsonStream, s *xmindSheet) error {
		var root xmindTopic
		ok, err := readTopic(j, &root)
		if ok {
			s.RootTopic = &root
		}
		return err
	}},
	{name: "relationships", read: func(j *jsonStream, s *xmindSheet) error {
		_, err := j.list(func() error {
			if j.links--; j.links < 0 {
				return tooMany(domain.MaxElements + 1)
			}
			var link xmindLinked
			_, err := object(j, &link, linkMembers)
			s.Relationships = append(s.Relationships, link)
			return err
		})
		return err
	}},
}

var linkMembers = []member[xmindLinked]{
	scalarMember("end1Id", func(l *xmindLinked) *string { return &l.End1ID }),
	scalarMember("end2Id", func(l *xmindLinked) *string { return &l.End2ID }),
}

// readTopic reads a topic and the topics under it, each counted against an outline's nodes.
func readTopic(j *jsonStream, into *xmindTopic) (bool, error) {
	if j.topics--; j.topics < 0 {
		return false, tooMany(2 * (domain.MaxOutlineNodes + 1))
	}
	return object(j, into, topicMembers())
}

// topicMembers are a topic's members; a function, since a topic's children are topics again.
func topicMembers() []member[xmindTopic] {
	return []member[xmindTopic]{
		scalarMember("id", func(t *xmindTopic) *string { return &t.ID }),
		scalarMember("title", func(t *xmindTopic) *string { return &t.Title }),
		{name: "children", read: func(j *jsonStream, t *xmindTopic) error {
			_, err := object(j, &t.Children, childrenMembers())
			return err
		}},
		{name: "notes", read: func(j *jsonStream, t *xmindTopic) error {
			notes, err := j.scan()
			t.Noted = !notes.null
			return err
		}},
		{name: "markers", read: func(j *jsonStream, t *xmindTopic) error { return j.counted(&t.Markers) }},
		{name: "labels", read: func(j *jsonStream, t *xmindTopic) error { return j.counted(&t.Labels) }},
	}
}

func childrenMembers() []member[xmindChildren] {
	topics := func(at func(*xmindChildren) *[]xmindTopic) func(*jsonStream, *xmindChildren) error {
		return func(j *jsonStream, c *xmindChildren) error {
			into := at(c)
			_, err := j.list(func() error {
				var topic xmindTopic
				_, err := readTopic(j, &topic)
				*into = append(*into, topic)
				return err
			})
			return err
		}
	}
	return []member[xmindChildren]{
		{name: "attached", read: topics(func(c *xmindChildren) *[]xmindTopic { return &c.Attached })},
		{name: "detached", read: topics(func(c *xmindChildren) *[]xmindTopic { return &c.Detached })},
	}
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
	raw, err := readEntry(entry, domain.MaxDocumentYield, newBudget(domain.MaxDocumentYield), domain.FormatXmind)
	if err != nil {
		return err
	}
	sheets, err := readXmind(r.ctx, raw)
	if err != nil {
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
			out := r.node(topic.ID, escapedText(topic.Title), sources)
			if topic.Noted {
				r.report.Add(domain.ReportNodeNoteLeftOut, out.ID)
			}
			r.report.AddMany(domain.ReportIconLeftOut, topic.Markers+topic.Labels, out.ID)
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
			elements = r.inFrame(elements, r.plainWords(sheet.Title, ""), top)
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
