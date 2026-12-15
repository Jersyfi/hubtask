// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// arrow is an extra connector of an outline between two of its nodes, by their source ids: a mind
// map's arrow link or relationship, drawn dashed with an arrow (§6.4.7). start names the start's
// object where the source names it by no id: a FreeMind link is written inside its start.
type arrow struct{ from, to, start string }

// outline turns trees read from a file into objects: laid out to the right (§6.4.9), each node a
// rounded shape, each child joined to its parent, each arrow an extra connector. It refuses an
// outline of more nodes than MaxOutlineNodes, or of more objects than a board holds, with the
// number it would make.
func (r *reading) outline(roots []domain.Tree, arrows []arrow, sources map[string]string) ([]domain.Element, error) {
	nodes := domain.TreeNodes(roots)
	if found := 2*nodes - len(roots) + len(arrows); nodes > domain.MaxOutlineNodes || found > domain.MaxElements {
		return nil, tooMany(found)
	}
	elements := domain.LayOutTree(roots, &r.report, r.ids.mint)
	for _, a := range arrows {
		from, to := sources[a.from], sources[a.to]
		if a.start != "" {
			from = a.start
		}
		if from == "" || to == "" || from == to {
			continue
		}
		elements = append(elements, domain.Element{
			ID: r.ids.mint(), Kind: domain.KindConnector, From: from, To: to, Route: domain.RouteCurved,
			StrokeStyle: domain.StrokeDashed, Start: domain.HeadNone, End: domain.HeadArrow,
		})
	}
	return placeArrows(elements), nil
}

// tooManyNodes refuses, before a tree is built of them, the kept nodes of a source past
// MaxOutlineNodes, with the number of objects outline would answer: roots and each node's children
// by their name, arrows by theirs where the source has any.
func tooManyNodes(roots []*xmlNode, child, arrow string) error {
	nodes, arrows := 0, 0
	var count func(node *xmlNode)
	count = func(node *xmlNode) {
		nodes++
		if arrow != "" {
			arrows += len(node.elements(arrow))
		}
		for _, c := range node.elements(child) {
			count(c)
		}
	}
	for _, root := range roots {
		count(root)
	}
	if nodes > domain.MaxOutlineNodes {
		return tooMany(2*nodes - len(roots) + arrows)
	}
	return nil
}

// placeArrows draws each extra connector from its start's middle to its end's.
func placeArrows(elements []domain.Element) []domain.Element {
	at := map[string]domain.Element{}
	for _, e := range elements {
		if e.Kind != domain.KindConnector {
			at[e.ID] = e
		}
	}
	for i, e := range elements {
		if e.Kind != domain.KindConnector || e.FromSide != "" {
			continue
		}
		from, to := at[e.From], at[e.To]
		elements[i].X, elements[i].Y = from.X+from.Width/2, from.Y+from.Height/2
		elements[i].Width, elements[i].Height = to.X+to.Width/2-elements[i].X, to.Y+to.Height/2-elements[i].Y
	}
	return elements
}

// labelNode makes a tree node whose words were read from a label's HTML, shortened where the label
// was cut, whatever its words' length.
func (r *reading) labelNode(sourceID, words string, cut bool, sources map[string]string) domain.Tree {
	before := r.report.Count(domain.ReportTextShortened)
	out := r.node(sourceID, words, sources)
	if cut && r.report.Count(domain.ReportTextShortened) == before {
		r.report.Add(domain.ReportTextShortened, out.ID)
	}
	return out
}

// node makes a tree node of a source's node: its id kept where it may be, its words a board's.
func (r *reading) node(sourceID, words string, sources map[string]string) domain.Tree {
	id := r.ids.take(sourceID)
	if sourceID != "" {
		sources[sourceID] = id
	}
	return domain.Tree{ID: id, Words: r.words(words, id)}
}
