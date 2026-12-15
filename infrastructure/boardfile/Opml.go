// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"encoding/xml"
	"strings"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// opml reads an OPML outline (§6.4.7): each `outline` of the body a node by its `text`, nested.
// HTML in a text is written as words (rich_text_plain); every other attribute is left out and
// named (data_left_out).
func (r *reading) opml(data []byte) error {
	root, err := readXML(r.ctx, data, domain.FormatOpml, r.opmlKeeps)
	if err != nil {
		return err
	}
	for _, head := range root.elements("head") {
		for _, title := range head.elements("title") {
			r.title = firstLine(textOf(title))
		}
	}
	sources := map[string]string{}
	var tree func(node *xmlNode) domain.Tree
	tree = func(node *xmlNode) domain.Tree {
		raw := node.attr("text")
		words, cut := escapedText(raw), false
		if strings.Contains(raw, "<") {
			plain, rich, shortened := htmlWords(strings.NewReader(raw))
			words, cut = plain, shortened
			if rich {
				r.report.Add(domain.ReportRichTextPlain)
			}
		}
		out := r.labelNode("", words, cut, sources)
		for _, child := range node.elements("outline") {
			out.Children = append(out.Children, tree(child))
		}
		return out
	}
	var roots []*xmlNode
	for _, body := range root.elements("body") {
		roots = append(roots, body.elements("outline")...)
	}
	if err := tooManyNodes(roots, "outline", ""); err != nil {
		return err
	}
	var trees []domain.Tree
	for _, outline := range roots {
		trees = append(trees, tree(outline))
	}
	if len(trees) == 0 {
		return domain.ConvertMalformed(domain.FormatOpml)
	}
	elements, err := r.outline(trees, nil, sources)
	r.elements = elements
	return err
}

// opmlKeeps keeps of an OPML what its reader reads: the head's title with all its text, and the
// outlines of the body with their `text`; every other attribute of an outline is named left out
// as it is read, in the order the outlines are walked after.
func (r *reading) opmlKeeps(open []*xmlNode, start xml.StartElement) *xmlNode {
	name := start.Name.Local
	if len(open) == 0 {
		if name != "opml" {
			return nil
		}
		return &xmlNode{Name: start.Name}
	}
	switch parent := open[len(open)-1]; {
	case parent.words:
		return &xmlNode{Name: start.Name, words: true}
	case len(open) == 1 && (name == "head" || name == "body"):
		return &xmlNode{Name: start.Name}
	case len(open) == 2 && parent.Name.Local == "head" && name == "title":
		return &xmlNode{Name: start.Name, words: true}
	case len(open) >= 2 && name == "outline" && (parent.Name.Local == "outline" || (len(open) == 2 && parent.Name.Local == "body")):
		for _, a := range start.Attr {
			if a.Name.Local != "text" {
				r.report.AddSource(domain.ReportDataLeftOut, a.Name.Local)
			}
		}
		return &xmlNode{Name: start.Name, Attr: only(start.Attr, "text")}
	}
	return nil
}

// textOf answers the text an element holds, its children's included.
func textOf(node *xmlNode) string {
	var out strings.Builder
	var walk func(n *xmlNode)
	walk = func(n *xmlNode) {
		out.WriteString(n.Text)
		for _, child := range n.Children {
			walk(child)
		}
	}
	walk(node)
	return out.String()
}
