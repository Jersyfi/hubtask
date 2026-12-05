// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// canvasColours are JSON Canvas's preset colours as label colours (§6.4.6, §6.4.0 step 1).
var canvasColours = map[string]shared.LabelToken{
	"1": shared.LabelTokenRed, "2": shared.LabelTokenOrange, "3": shared.LabelTokenAmber,
	"4": shared.LabelTokenGreen, "5": shared.LabelTokenTeal, "6": shared.LabelTokenViolet,
}

// canvasDocument is a JSON Canvas: its nodes that make an object and its edges, kept up to the most
// a board holds, how many objects they make, and the item being read. A node that makes nothing is
// reported as it is read and not kept. Where an edge names such a node, the document is read a
// second time for those nodes' middles only (wanted, middles).
type canvasDocument struct {
	nodes, edges []canvasItem
	found        int
	scratch      canvasItem
	report       domain.Report
	leftOut      bool
	wanted       map[string]bool
	middles      map[string]box
}

// box is a node's middle.
type box struct{ x, y float64 }

func (c canvasItem) middle() box {
	return box{coordinate(c.X) + max(0, coordinate(c.Width))/2, coordinate(c.Y) + max(0, coordinate(c.Height))/2}
}

// canvasItem is a node or an edge with only what is read of it.
type canvasItem struct {
	ID, Type, Text, File, URL, Label, Background, Color string
	FromNode, ToNode, FromSide, ToSide, FromEnd, ToEnd  string
	X, Y, Width, Height                                 float64
}

var canvasMembers = []member[canvasDocument]{
	{name: "nodes", read: func(j *jsonStream, d *canvasDocument) error { return d.items(j, &d.nodes) }},
	{name: "edges", read: func(j *jsonStream, d *canvasDocument) error { return d.items(j, &d.edges) }},
}

// items reads a list of nodes or edges into the scratch item, keeping at most as many as a board
// holds objects: a node of a type that makes nothing is reported at once and not kept.
func (d *canvasDocument) items(j *jsonStream, into *[]canvasItem) error {
	_, err := j.list(func() error {
		d.scratch = canvasItem{}
		if _, err := object(j, &d.scratch, canvasItemMembers); err != nil {
			return err
		}
		if into == &d.nodes && !slices.Contains(canvasObjects, d.scratch.Type) {
			d.leftOut = true
			if d.scratch.Type == "file" {
				d.report.AddSource(domain.ReportVaultFileLeftOut, d.scratch.Type)
			} else {
				d.report.AddSource(domain.ReportUnknownElementLeftOut, d.scratch.Type)
			}
			return nil
		}
		if d.found++; d.found <= domain.MaxElements {
			*into = append(*into, d.scratch)
		}
		return nil
	})
	return err
}

// leftOutMiddles reads the nodes again for the middle of each node left out that an edge names,
// the first of each id, so that an edge to it is free there.
func (d *canvasDocument) leftOutMiddles(j *jsonStream) error {
	_, err := j.list(func() error {
		d.scratch = canvasItem{}
		if _, err := object(j, &d.scratch, canvasItemMembers); err != nil {
			return err
		}
		if _, taken := d.middles[d.scratch.ID]; d.wanted[d.scratch.ID] && !taken {
			d.middles[d.scratch.ID] = d.scratch.middle()
		}
		return nil
	})
	return err
}

// canvasObjects are the node types that make an object.
var canvasObjects = []string{"text", "link", "group"}

var canvasItemMembers = []member[canvasItem]{
	scalarMember("id", func(c *canvasItem) *string { return &c.ID }),
	scalarMember("type", func(c *canvasItem) *string { return &c.Type }),
	scalarMember("text", func(c *canvasItem) *string { return &c.Text }),
	scalarMember("file", func(c *canvasItem) *string { return &c.File }),
	scalarMember("url", func(c *canvasItem) *string { return &c.URL }),
	scalarMember("label", func(c *canvasItem) *string { return &c.Label }),
	scalarMember("background", func(c *canvasItem) *string { return &c.Background }),
	scalarMember("color", func(c *canvasItem) *string { return &c.Color }),
	scalarMember("fromNode", func(c *canvasItem) *string { return &c.FromNode }),
	scalarMember("toNode", func(c *canvasItem) *string { return &c.ToNode }),
	scalarMember("fromSide", func(c *canvasItem) *string { return &c.FromSide }),
	scalarMember("toSide", func(c *canvasItem) *string { return &c.ToSide }),
	scalarMember("fromEnd", func(c *canvasItem) *string { return &c.FromEnd }),
	scalarMember("toEnd", func(c *canvasItem) *string { return &c.ToEnd }),
	scalarMember("x", func(c *canvasItem) *float64 { return &c.X }),
	scalarMember("y", func(c *canvasItem) *float64 { return &c.Y }),
	scalarMember("width", func(c *canvasItem) *float64 { return &c.Width }),
	scalarMember("height", func(c *canvasItem) *float64 { return &c.Height }),
}

var canvasSides = map[string]domain.Side{
	"top": domain.SideTop, "right": domain.SideRight, "bottom": domain.SideBottom, "left": domain.SideLeft,
}

// jsonCanvas reads a JSON Canvas (§6.4.6): text nodes as notes, links, groups as frames, edges as
// connectors; a file of the vault is not in the upload and is left out.
func (r *reading) jsonCanvas(data []byte) error {
	j := newJSONStream(r.ctx, data, domain.FormatJSONCanvas)
	var document canvasDocument
	if ok, err := object(j, &document, canvasMembers); err != nil {
		return err
	} else if !ok {
		return domain.ConvertMalformed(domain.FormatJSONCanvas)
	}
	if err := j.end(); err != nil {
		return err
	}
	if document.found > domain.MaxElements {
		return tooMany(document.found)
	}
	r.report.Merge(document.report)
	middle := map[string]box{}
	idOf := map[string]string{}
	var out []domain.Element
	for i, node := range document.nodes {
		if i%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return err
			}
		}
		x, y, width, height := coordinate(node.X), coordinate(node.Y), max(0, coordinate(node.Width)), max(0, coordinate(node.Height))
		if _, seen := middle[node.ID]; !seen {
			middle[node.ID] = node.middle()
		}
		e := domain.Element{X: x, Y: y, Width: width, Height: height}
		switch node.Type {
		case "text":
			e.Kind = domain.KindSticky
		case "link":
			if !domain.WebAddress(node.URL) {
				r.report.AddSource(domain.ReportEmbedLeftOut, node.Type)
				continue
			}
			e.Kind, e.URL = domain.KindLink, node.URL
		case "group":
			e.Kind = domain.KindFrame
		}
		e.ID = r.ids.take(node.ID)
		if _, seen := idOf[node.ID]; !seen {
			idOf[node.ID] = e.ID
		}
		switch e.Kind {
		case domain.KindSticky:
			e.Text = r.words(node.Text, e.ID)
		case domain.KindFrame:
			e.Text = r.plainWords(node.Label, e.ID)
			if node.Background != "" {
				r.report.Add(domain.ReportRemotePictureLeftOut, e.ID)
			}
		}
		e.Colour = r.named(canvasColours, node.Color, e.Kind != domain.KindLink, e.ID).token
		out = append(out, e)
	}
	if err := r.canvasMiddles(data, &document, middle); err != nil {
		return err
	}
	for i, edge := range document.edges {
		if i%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return err
			}
		}
		from, to := middle[edge.FromNode], middle[edge.ToNode]
		e := domain.Element{
			ID: r.ids.take(edge.ID), Kind: domain.KindConnector, X: from.x, Y: from.y, Width: to.x - from.x, Height: to.y - from.y,
			From: idOf[edge.FromNode], To: idOf[edge.ToNode], FromSide: canvasSides[edge.FromSide], ToSide: canvasSides[edge.ToSide],
		}
		e.Start, e.End = r.canvasEnd(edge.FromEnd, domain.HeadNone), r.canvasEnd(edge.ToEnd, domain.HeadArrow)
		e.Text = r.plainWords(edge.Label, e.ID)
		e.Colour = r.named(canvasColours, edge.Color, false, e.ID).token
		out = append(out, e)
	}
	r.elements = framesFirst(attachedOnly(out))
	return nil
}

// canvasMiddles finds the middles of the nodes left out that the edges name and no node kept has,
// reading the document's nodes a second time where there are any.
func (r *reading) canvasMiddles(data []byte, document *canvasDocument, middle map[string]box) error {
	if !document.leftOut {
		return nil
	}
	document.wanted, document.middles = map[string]bool{}, map[string]box{}
	for _, edge := range document.edges {
		for _, end := range []string{edge.FromNode, edge.ToNode} {
			if _, kept := middle[end]; !kept {
				document.wanted[end] = true
			}
		}
	}
	if len(document.wanted) == 0 {
		return nil
	}
	j := newJSONStream(r.ctx, data, domain.FormatJSONCanvas)
	members := []member[canvasDocument]{{name: "nodes", read: func(j *jsonStream, d *canvasDocument) error { return d.leftOutMiddles(j) }}}
	if _, err := object(j, document, members); err != nil {
		return err
	}
	for id, at := range document.middles {
		middle[id] = at
	}
	return nil
}

// canvasEnd is an edge's end: none or an arrow, absent its default; another is an arrow, counted.
func (r *reading) canvasEnd(end string, absent domain.Head) domain.Head {
	switch strings.ToLower(end) {
	case "":
		return absent
	case "none":
		return domain.HeadNone
	case "arrow":
		return domain.HeadArrow
	}
	r.report.AddSource(domain.ReportHeadReplaced, end)
	return domain.HeadArrow
}
