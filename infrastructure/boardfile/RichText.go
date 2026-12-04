// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"strconv"
	"strings"
	"unicode/utf8"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// richText is a rich text document as tldraw writes it (a tree of nodes, each a type, its text or
// its content, and its marks) read into a board's words (§2.4): bold, italic, struck through and a
// link kept as marks, paragraphs as lines, list items as bulleted or numbered lines of one level;
// anything else is its words, and rich says so (rich_text_plain). Words longer than a board keeps
// are cut while they are read, and cut says so (text_shortened).
type richText struct {
	words     string
	rich, cut bool
}

// richMost is the most of a node's words that is kept: a board keeps MaxTextLength characters of at
// most four bytes, beside their marks.
const richMost = 8 * domain.MaxTextLength

// richNode is a node being read; its children's words are kept as they are read.
type richNode struct {
	reader                      *richReader
	Type                        string
	Text                        string
	Start                       float64
	bold, italic, strike, other bool
	href                        string
	children                    []string
	// size is what the children's words take, a byte for each child beside its words.
	size int
}

// richReader reads one rich text: a node for each level, reused, so that a text of many nodes
// allocates only its words.
type richReader struct {
	levels    [domain.MaxNesting]richNode
	mark      richNode
	depth     int
	rich, cut bool
}

// readRichText reads a rich text document.
func readRichText(j *jsonStream) (richText, error) {
	reader := &richReader{}
	words, ok, err := reader.node(j)
	if err != nil || !ok {
		return richText{}, err
	}
	return richText{words: strings.TrimSpace(words), rich: reader.rich, cut: reader.cut}, nil
}

// node reads one node at the reader's depth and answers its words; false for null.
func (r *richReader) node(j *jsonStream) (string, bool, error) {
	if r.depth >= len(r.levels) {
		return "", false, domain.ConvertTooDeep()
	}
	n := &r.levels[r.depth]
	*n = richNode{reader: r, children: n.children[:0]}
	r.depth++
	ok, err := object(j, n, richMembers)
	r.depth--
	if err != nil || !ok {
		return "", ok, err
	}
	return r.cutAt(r.render(n)), true, nil
}

// cutAt keeps at most richMost bytes of words, on a character's boundary.
func (r *richReader) cutAt(words string) string {
	if len(words) <= richMost {
		return words
	}
	r.cut = true
	end := richMost
	for end > 0 && !utf8.RuneStart(words[end]) {
		end--
	}
	return words[:end]
}

// render writes a node's words from its children's.
func (r *richReader) render(n *richNode) string {
	switch n.Type {
	case "text":
		words := n.Text
		if n.href != "" {
			words = "[" + words + "](" + strings.NewReplacer("(", "%28", ")", "%29").Replace(n.href) + ")"
		}
		if n.other {
			r.rich = true
		}
		for _, mark := range []struct {
			on   bool
			sign string
		}{{n.bold, "**"}, {n.italic, "*"}, {n.strike, "~~"}} {
			if mark.on {
				words = mark.sign + words + mark.sign
			}
		}
		return words
	case "hardBreak":
		return "\n"
	case "paragraph":
		return strings.Join(n.children, "")
	case "heading":
		r.rich = true
		return strings.Join(n.children, "")
	case "bulletList", "orderedList":
		number := 1
		if n.Type == "orderedList" && n.Start >= 1 && n.Start < 1e9 {
			number = int(n.Start)
		}
		lines := make([]string, len(n.children))
		for i, item := range n.children {
			prefix := "- "
			if n.Type == "orderedList" {
				prefix = strconv.Itoa(number+i) + ". "
			}
			lines[i] = prefix + item
		}
		return strings.Join(lines, "\n")
	case "doc", "listItem":
		return strings.Join(n.children, "\n")
	}
	r.rich = true
	if n.Text != "" {
		return n.Text
	}
	return strings.Join(n.children, "\n")
}

var richMembers, richMarkMembers []member[richNode]

func init() {
	richMembers = []member[richNode]{
		lenientMember("type", func(n *richNode) *string { return &n.Type }),
		lenientMember("text", func(n *richNode) *string { return &n.Text }),
		{name: "attrs", read: func(j *jsonStream, n *richNode) error {
			_, err := object(j, n, richAttrMembers)
			return err
		}},
		{name: "marks", read: func(j *jsonStream, n *richNode) error {
			_, err := j.list(func() error {
				mark := &n.reader.mark
				*mark = richNode{}
				_, err := object(j, mark, richMarkMembers)
				switch mark.Type {
				case "bold":
					n.bold = true
				case "italic":
					n.italic = true
				case "strike":
					n.strike = true
				case "link":
					if domain.WebAddress(mark.href) {
						n.href = mark.href
					} else {
						n.other = true
					}
				default:
					n.other = true
				}
				return err
			})
			return err
		}},
		{name: "content", read: func(j *jsonStream, n *richNode) error {
			_, err := j.list(func() error {
				words, ok, err := n.reader.node(j)
				switch {
				case !ok:
				case n.size > richMost:
					n.reader.cut = true
				default:
					n.children = append(n.children, words)
					n.size += len(words) + 1
				}
				return err
			})
			return err
		}},
	}
	richMarkMembers = []member[richNode]{
		lenientMember("type", func(n *richNode) *string { return &n.Type }),
		{name: "attrs", read: func(j *jsonStream, n *richNode) error {
			_, err := object(j, n, richAttrMembers)
			return err
		}},
	}
}

var richAttrMembers = []member[richNode]{
	lenientMember("start", func(n *richNode) *float64 { return &n.Start }),
	lenientMember("href", func(n *richNode) *string { return &n.href }),
}
