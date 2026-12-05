// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"encoding/xml"
	"io"
	"strings"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// freemind reads a mind map of FreeMind or Freeplane (`.mm`, §6.4.7): each `node` by its `TEXT`, or
// its `richcontent TYPE="NODE"` written as words; an `arrowlink` an extra connector; `COLOR` and
// `BACKGROUND_COLOR` the nearest label colours. A note, an icon and a node set to the left are
// counted in the report.
func (r *reading) freemind(data []byte) error {
	root, err := readXML(r.ctx, data, domain.FormatFreemind, freemindKeeps)
	if err != nil {
		return err
	}
	sources := map[string]string{}
	var arrows []arrow
	var tree func(node *xmlNode) domain.Tree
	tree = func(node *xmlNode) domain.Tree {
		words, cut := escapedText(node.attr("TEXT")), false
		for _, rich := range node.elements("richcontent") {
			switch strings.ToUpper(rich.attr("TYPE")) {
			case "NODE":
				plain, isRich, shortened := htmlWords(&htmlOf{stack: []htmlFrame{{node: rich}}})
				words, cut = plain, shortened
				if isRich {
					r.report.Add(domain.ReportRichTextPlain)
				}
			default:
				r.report.Add(domain.ReportNodeNoteLeftOut)
			}
		}
		out := r.labelNode(node.attr("ID"), words, cut, sources)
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
			arrows = append(arrows, arrow{start: out.ID, to: link.attr("DESTINATION")})
		}
		for _, child := range node.elements("node") {
			out.Children = append(out.Children, tree(child))
		}
		return out
	}
	roots := root.elements("node")
	if err := tooManyNodes(roots, "node", "arrowlink"); err != nil {
		return err
	}
	var trees []domain.Tree
	for _, node := range roots {
		trees = append(trees, tree(node))
	}
	if len(trees) == 0 {
		return domain.ConvertMalformed(domain.FormatFreemind)
	}
	elements, err := r.outline(trees, arrows, sources)
	r.elements = elements
	return err
}

// freemindKeeps keeps of a mind map what its reader reads: the nodes with the attributes it reads,
// each node's rich content, with all inside it and its text where it is the node's words, its
// icons and its arrow links.
func freemindKeeps(open []*xmlNode, start xml.StartElement) *xmlNode {
	name := start.Name.Local
	if len(open) == 0 {
		if name != "map" {
			return nil
		}
		return &xmlNode{Name: start.Name}
	}
	parent := open[len(open)-1]
	switch {
	case parent.words:
		return &xmlNode{Name: start.Name, words: true}
	case name == "node" && (len(open) == 1 || parent.Name.Local == "node"):
		return &xmlNode{Name: start.Name, Attr: only(start.Attr, "TEXT", "ID", "BACKGROUND_COLOR", "COLOR", "POSITION")}
	case parent.Name.Local != "node" || len(open) == 1:
		return nil
	case name == "richcontent":
		kept := only(start.Attr, "TYPE")
		return &xmlNode{Name: start.Name, Attr: kept, words: strings.EqualFold(attrOf(kept, "TYPE"), "NODE")}
	case name == "icon":
		return &xmlNode{Name: start.Name}
	case name == "arrowlink":
		return &xmlNode{Name: start.Name, Attr: only(start.Attr, "DESTINATION")}
	}
	return nil
}

// htmlOf reads an element's content back as HTML for the label reader, its elements as tags and
// its text with `&` and `<` escaped, as the reader asks for it: only what is read of the HTML is
// ever written.
type htmlOf struct {
	stack []htmlFrame
	// pending is a tag or an escape not yet read; text the rest of a text being read.
	pending, text string
}

// htmlFrame is an element being read and the child to read next.
type htmlFrame struct {
	node *xmlNode
	next int
}

func (h *htmlOf) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		switch {
		case h.pending != "":
			copied := copy(p[n:], h.pending)
			h.pending, n = h.pending[copied:], n+copied
		case h.text != "":
			switch h.text[0] {
			case '&':
				h.pending, h.text = "&amp;", h.text[1:]
			case '<':
				h.pending, h.text = "&lt;", h.text[1:]
			default:
				plain := strings.IndexAny(h.text, "&<")
				if plain < 0 {
					plain = len(h.text)
				}
				copied := copy(p[n:], h.text[:plain])
				h.text, n = h.text[copied:], n+copied
			}
		case len(h.stack) == 0:
			if n == 0 {
				return 0, io.EOF
			}
			return n, nil
		default:
			top := &h.stack[len(h.stack)-1]
			if top.next == len(top.node.Children) {
				h.stack = h.stack[:len(h.stack)-1]
				if len(h.stack) > 0 {
					h.pending = "</" + top.node.Name.Local + ">"
				}
				continue
			}
			child := top.node.Children[top.next]
			top.next++
			if child.Name.Local == "" {
				h.text = child.Text
				continue
			}
			h.pending = "<" + child.Name.Local + ">"
			h.stack = append(h.stack, htmlFrame{node: child})
		}
	}
	return n, nil
}
