// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"html"
	"strings"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// freemind reads a mind map of FreeMind or Freeplane (`.mm`, §6.4.7): each `node` by its `TEXT`, or
// its `richcontent TYPE="NODE"` written as words; an `arrowlink` an extra connector; `COLOR` and
// `BACKGROUND_COLOR` the nearest label colours. A note, an icon and a node set to the left are
// counted in the report.
func (r *reading) freemind(data []byte) error {
	root, err := readXML(r.ctx, data, domain.FormatFreemind)
	if err != nil {
		return err
	}
	if root.Name.Local != "map" {
		return domain.ConvertMalformed(domain.FormatFreemind)
	}
	sources := map[string]string{}
	var arrows []arrow
	var tree func(node *xmlNode) domain.Tree
	tree = func(node *xmlNode) domain.Tree {
		words := node.attr("TEXT")
		for _, rich := range node.elements("richcontent") {
			switch strings.ToUpper(rich.attr("TYPE")) {
			case "NODE":
				plain, isRich := htmlWords(xmlAsHTML(rich))
				words = plain
				if isRich {
					r.report.Add(domain.ReportRichTextPlain)
				}
			default:
				r.report.Add(domain.ReportNodeNoteLeftOut)
			}
		}
		out := r.node(node.attr("ID"), words, sources)
		if paper := colourOf(node.attr("BACKGROUND_COLOR"), true); paper.token != "" || paper.approximated {
			out.Colour = paper.token
			r.report.Add(domain.ReportColourNearest, out.ID)
		}
		if ink := colourOf(node.attr("COLOR"), false); ink.token != "" {
			out.Stroke = ink.token
			r.report.Add(domain.ReportColourNearest, out.ID)
		}
		if strings.EqualFold(node.attr("POSITION"), "left") {
			r.report.Add(domain.ReportLayoutRedone, out.ID)
		}
		r.report.AddMany(domain.ReportIconLeftOut, len(node.elements("icon")), out.ID)
		for _, link := range node.elements("arrowlink") {
			arrows = append(arrows, arrow{from: node.attr("ID"), to: link.attr("DESTINATION")})
		}
		for _, child := range node.elements("node") {
			out.Children = append(out.Children, tree(child))
		}
		return out
	}
	var trees []domain.Tree
	for _, node := range root.elements("node") {
		trees = append(trees, tree(node))
	}
	if len(trees) == 0 {
		return domain.ConvertMalformed(domain.FormatFreemind)
	}
	elements, err := r.outline(trees, arrows, sources)
	r.elements = elements
	return err
}

// xmlAsHTML writes an element's content back as HTML for the label reader; its text escaped.
func xmlAsHTML(node *xmlNode) string {
	var out strings.Builder
	var walk func(n *xmlNode)
	walk = func(n *xmlNode) {
		if n.Name.Local == "" {
			out.WriteString(html.EscapeString(n.Text))
			return
		}
		out.WriteString("<" + n.Name.Local + ">")
		for _, child := range n.Children {
			walk(child)
		}
		out.WriteString("</" + n.Name.Local + ">")
	}
	for _, child := range node.Children {
		walk(child)
	}
	return out.String()
}
