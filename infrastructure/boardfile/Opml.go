// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"strings"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// opml reads an OPML outline (§6.4.7): each `outline` of the body a node by its `text`, nested.
// HTML in a text is written as words (rich_text_plain); every other attribute is left out and
// named (data_left_out).
func (r *reading) opml(data []byte) error {
	root, err := readXML(r.ctx, data, domain.FormatOpml)
	if err != nil {
		return err
	}
	if root.Name.Local != "opml" {
		return domain.ConvertMalformed(domain.FormatOpml)
	}
	for _, head := range root.elements("head") {
		for _, title := range head.elements("title") {
			r.title = firstLine(textOf(title))
		}
	}
	sources := map[string]string{}
	var tree func(node *xmlNode) domain.Tree
	tree = func(node *xmlNode) domain.Tree {
		words, cut := node.attr("text"), false
		if strings.Contains(words, "<") {
			plain, rich, shortened := htmlWords(strings.NewReader(words))
			words, cut = plain, shortened
			if rich {
				r.report.Add(domain.ReportRichTextPlain)
			}
		}
		out := r.labelNode("", words, cut, sources)
		for _, a := range node.Attr {
			if a.Name.Local != "text" {
				r.report.AddSource(domain.ReportDataLeftOut, a.Name.Local)
			}
		}
		for _, child := range node.elements("outline") {
			out.Children = append(out.Children, tree(child))
		}
		return out
	}
	var trees []domain.Tree
	for _, body := range root.elements("body") {
		for _, outline := range body.elements("outline") {
			trees = append(trees, tree(outline))
		}
	}
	if len(trees) == 0 {
		return domain.ConvertMalformed(domain.FormatOpml)
	}
	elements, err := r.outline(trees, nil, sources)
	r.elements = elements
	return err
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
