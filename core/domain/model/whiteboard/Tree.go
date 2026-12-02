// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"math"
	"unicode/utf8"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Tree is one node of an outline read from a file: its words, its colours and its children in
// reading order. ID names the shape it becomes; the reader gives every node one.
type Tree struct {
	ID       string
	Words    string
	Colour   shared.LabelToken
	Stroke   shared.LabelToken
	Children []Tree
}

// The measures of a laid-out tree (specification.md §6.4.9): a node's box is an estimate the client
// corrects, since only the client measures words.
const (
	treeNodeWidth  = 220
	treeNodeHeight = 56
	treeLineHeight = 20
	treeLineRunes  = 22
	treeMaxHeight  = 1000
	treeDepthStep  = 300
	treeLeafGap    = 24
	treeRootGap    = 80
	treeRootSize   = 18
	treeNodeSize   = DefaultTextSize
	treeFirstDepth = 0
)

// LayOutTree lays the outline out to the right: depth d at x = d × 300, leaves stacked in reading
// order 24 apart, a parent centred on its first and last child, several roots 80 apart one below
// the other. Each node becomes a SHAPE ROUNDED, each child is joined to its parent by a CURVED
// CONNECTOR from its RIGHT to the child's LEFT without heads. Levels below MaxOutlineDepth are
// attached at it, counted in the report (depth_flattened). mint names each connector. Linear in
// the nodes.
func LayOutTree(roots []Tree, report *Report, mint func() string) []Element {
	l := layout{report: report, mint: mint}
	top := 0.0
	for i := range roots {
		if i > 0 {
			top += treeRootGap
		}
		top = l.place(roots[i], treeFirstDepth, top, "")
	}
	return joined(append(l.shapes, l.links...))
}

type layout struct {
	shapes, links []Element
	report        *Report
	mint          func() string
}

// place lays a node and its subtree out from top down and answers the subtree's bottom.
func (l *layout) place(node Tree, depth int, top float64, parent string) float64 {
	height := nodeHeight(node.Words)
	children := node.Children
	if depth >= MaxOutlineDepth && len(children) > 0 {
		// The node keeps its place; its descendants follow it as siblings at the deepest level.
		hoisted := hoist(children, l.report)
		node.Children = nil
		bottom := l.place(node, depth, top, parent)
		for _, each := range hoisted {
			bottom = l.place(each, depth, bottom+treeLeafGap, parent)
		}
		return bottom
	}
	at := len(l.shapes)
	size := treeNodeSize
	if depth == treeFirstDepth {
		size = treeRootSize
	}
	l.shapes = append(l.shapes, Element{
		ID: node.ID, Kind: KindShape, Shape: ShapeRounded, X: float64(depth * treeDepthStep), Width: treeNodeWidth,
		Height: height, Text: node.Words, Colour: node.Colour, StrokeColour: node.Stroke, TextSize: size,
	})
	if len(children) == 0 {
		l.shapes[at].Y = top
		l.link(parent, node.ID)
		return top + height
	}
	childTop, first, last := top, 0.0, 0.0
	bottom := top
	for i, child := range children {
		if i > 0 {
			childTop = bottom + treeLeafGap
		}
		start := len(l.shapes)
		bottom = l.place(child, depth+1, childTop, node.ID)
		centre := l.shapes[start].Y + l.shapes[start].Height/2
		if i == 0 {
			first = centre
		}
		last = centre
	}
	y := (first+last)/2 - height/2
	if y < top {
		// A parent taller than its children's span: the subtree moves down so the parent starts at
		// top, and the next sibling follows the lower of the two.
		shift := top - y
		for i := at + 1; i < len(l.shapes); i++ {
			l.shapes[i].Y += shift
		}
		bottom += shift
		y = top
	}
	l.shapes[at].Y = y
	l.link(parent, node.ID)
	return math.Max(bottom, y+height)
}

// hoist answers a subtree's nodes in reading order, each without children, and counts each in the
// report. Each node is appended once to one list, so a chain costs no more than its nodes.
func hoist(children []Tree, report *Report) []Tree {
	var out []Tree
	var walk func(nodes []Tree)
	walk = func(nodes []Tree) {
		for _, child := range nodes {
			grand := child.Children
			child.Children = nil
			out = append(out, child)
			report.Add(ReportDepthFlattened, child.ID)
			walk(grand)
		}
	}
	walk(children)
	return out
}

func (l *layout) link(parent, child string) {
	if parent == "" {
		return
	}
	l.links = append(l.links, Element{
		ID: l.mint(), Kind: KindConnector, From: parent, To: child,
		FromSide: SideRight, ToSide: SideLeft, Route: RouteCurved, Start: HeadNone, End: HeadNone,
	})
}

// nodeHeight is 56 + 20 × (⌈runes / 22⌉ − 1), at least 56, at most 1,000.
func nodeHeight(words string) float64 {
	lines := int(math.Ceil(float64(utf8.RuneCountInString(words)) / treeLineRunes))
	height := float64(treeNodeHeight + treeLineHeight*(lines-1))
	return math.Min(math.Max(height, treeNodeHeight), treeMaxHeight)
}

// TreeNodes counts the nodes of an outline.
func TreeNodes(roots []Tree) int {
	count := 0
	for _, root := range roots {
		count += 1 + TreeNodes(root.Children)
	}
	return count
}

// joined places each connector of a laid-out tree between its ends: the parent's right side and
// the child's left side, at their middles.
func joined(elements []Element) []Element {
	at := map[string]Element{}
	for _, e := range elements {
		if e.Kind != KindConnector {
			at[e.ID] = e
		}
	}
	for i, e := range elements {
		if e.Kind != KindConnector {
			continue
		}
		from, okFrom := at[e.From]
		to, okTo := at[e.To]
		if !okFrom || !okTo {
			continue
		}
		elements[i].X, elements[i].Y = from.X+from.Width, from.Y+from.Height/2
		elements[i].Width, elements[i].Height = to.X-elements[i].X, to.Y+to.Height/2-elements[i].Y
	}
	return elements
}
