// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"strconv"
	"strings"
	"unicode/utf8"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// richText is a rich text document as tldraw writes it (a tree of nodes, each a type, its text or
// its content, and its marks) read into a board's words (§2.4): bold, italic, struck through and a
// link kept as marks, their words escaped as plain words, paragraphs as lines, list items as
// bulleted or numbered lines of one level; anything else is its words, and rich says so
// (rich_text_plain). Words longer than a board keeps
// are cut while they are read, and cut says so (text_shortened).
type richText struct {
	words     string
	rich, cut bool
}

// richMost is the most of a text's words that is kept: a board keeps MaxTextLength characters of at
// most four bytes, beside their marks.
const richMost = 8 * domain.MaxTextLength

// richNode is a node being read: where its words start in the reader's text, and where each of its
// children's words start.
type richNode struct {
	reader                      *richReader
	Type                        string
	Text                        string
	Start                       float64
	bold, italic, strike, other bool
	href                        string
	start                       int
	children                    []int
}

// childCost is the most a child is written with beside its words: an ordered list's prefix of up
// to nine digits, and a line's break. Counting it keeps a node of many empty children within
// richMost, and a list written in full.
const childCost = len("999999999. \n")

// richReader reads a document's rich texts: a node for each level, reused, and one text every node
// writes its words into, in the order they are read, at most richMost bytes of it. A node's type may
// come after its content, so the line breaks and list prefixes between its children are put in
// when the node ends, by moving its children's words within the text: no node's words are copied
// into a text of their own, however deep the nodes nest.
type richReader struct {
	levels    [domain.MaxNesting]richNode
	mark      richNode
	depth     int
	rich, cut bool
	text      []byte
	before    [24]byte
}

// readRichText reads a rich text document with the stream's reader.
func readRichText(j *jsonStream) (richText, error) {
	if j.rich == nil {
		j.rich = &richReader{}
	}
	r := j.rich
	r.depth, r.rich, r.cut, r.text = 0, false, false, r.text[:0]
	ok, err := r.node(j)
	if err != nil || !ok {
		return richText{}, err
	}
	// A shape is held until the file is read, so it holds no more words than a board keeps. A text
	// cut at richMost holds more characters than that, so a character cut there is left out too.
	// Only the characters ShortenText reads are copied: one past what a board keeps.
	text := bytes.TrimSpace(r.text)
	head, count := 0, 0
	for ; head < len(text) && count <= domain.MaxTextLength; count++ {
		_, size := utf8.DecodeRune(text[head:])
		head += size
	}
	words, shortened := domain.ShortenText(string(text[:head]))
	if shortened {
		words = strings.Clone(words)
	}
	return richText{words: words, rich: r.rich, cut: r.cut || shortened}, nil
}

// node reads one node at the reader's depth and writes its words; false for null.
func (r *richReader) node(j *jsonStream) (bool, error) {
	if r.depth >= len(r.levels) {
		return false, domain.ConvertTooDeep()
	}
	n := &r.levels[r.depth]
	*n = richNode{reader: r, children: n.children[:0], start: len(r.text)}
	r.depth++
	ok, err := object(j, n, richMembers)
	r.depth--
	if err != nil || !ok {
		return ok, err
	}
	r.finish(n)
	return true, nil
}

// write adds words to the text, as much of them as it still keeps.
func (r *richReader) write(words string) {
	if room := richMost - len(r.text); len(words) > room {
		r.cut = true
		words = words[:max(0, room)]
	}
	r.text = append(r.text, words...)
}

// finish writes what a node's type makes of it: a text's words with their marks, a break, or its
// children's words with what stands between them.
func (r *richReader) finish(n *richNode) {
	switch n.Type {
	case "text":
		r.text = r.text[:n.start]
		r.marked(n)
		return
	case "hardBreak":
		r.text = r.text[:n.start]
		r.write("\n")
		return
	case "paragraph":
		return
	case "heading":
		r.rich = true
		return
	case "bulletList", "orderedList", "doc", "listItem":
	default:
		r.rich = true
		if n.Text != "" {
			r.text = r.text[:n.start]
			r.write(domain.PlainWords(n.Text))
			return
		}
	}
	r.between(n)
}

// beforeChild answers what stands before a node's child: a line's break after the first, and a
// list item's prefix.
func (r *richReader) beforeChild(n *richNode, i int) []byte {
	into := r.before[:0]
	if i > 0 {
		into = append(into, '\n')
	}
	switch n.Type {
	case "bulletList":
		into = append(into, "- "...)
	case "orderedList":
		number := 1
		if n.Start >= 1 && n.Start < 1e9 {
			number = int(n.Start)
		}
		into = append(strconv.AppendInt(into, int64(number+i), 10), ". "...)
	}
	return into
}

// marked writes a text node's words escaped as plain words: a link's address escaped and its
// address its label where it has none (Html.go), its marks around it.
func (r *richReader) marked(n *richNode) {
	if n.other {
		r.rich = true
	}
	marks := []struct {
		on   bool
		sign string
	}{{n.strike, "~~"}, {n.italic, "*"}, {n.bold, "**"}}
	for _, mark := range marks {
		if mark.on {
			r.write(mark.sign)
		}
	}
	words := n.Text
	if len(words) > richMost {
		r.cut = true
		end := richMost
		for end > 0 && !utf8.RuneStart(words[end]) {
			end--
		}
		words = words[:end]
	}
	if n.href != "" {
		if strings.TrimSpace(words) == "" {
			words += n.href
		}
		r.write("[")
		r.write(domain.PlainWords(words))
		r.write("](")
		r.write(linkAddress(n.href))
		r.write(")")
	} else {
		r.write(domain.PlainWords(words))
	}
	for i := len(marks) - 1; i >= 0; i-- {
		if marks[i].on {
			r.write(marks[i].sign)
		}
	}
}

// between puts in what stands before each of a node's children, by moving the children's words
// within the text from the last to the first, and keeps the text within richMost.
func (r *richReader) between(n *richNode) {
	extra := 0
	for i := range n.children {
		extra += len(r.beforeChild(n, i))
	}
	if extra == 0 {
		return
	}
	end := len(r.text)
	// Grown by hand: the race detector's build compiles append(text, make(…)...) without its
	// optimisation, so that the room is allocated twice (security.md §7).
	if need := end + extra; need <= cap(r.text) {
		r.text = r.text[:need]
	} else {
		grown := make([]byte, need, need+need/4)
		copy(grown, r.text)
		r.text = grown
	}
	for i := len(n.children) - 1; i >= 0; i-- {
		at := n.children[i]
		inserted := r.beforeChild(n, i)
		copy(r.text[at+extra:], r.text[at:end])
		extra -= len(inserted)
		copy(r.text[at+extra:], inserted)
		end = at
	}
	if len(r.text) > richMost {
		r.cut = true
		r.text = r.text[:richMost]
	}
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
			r := n.reader
			_, err := j.list(func() error {
				at := len(r.text)
				taken := at-n.start+(len(n.children)+1)*childCost <= richMost
				ok, err := r.node(j)
				switch {
				case err != nil || !ok:
					r.text = r.text[:at]
				case !taken:
					r.text = r.text[:at]
					r.cut = true
				default:
					n.children = append(n.children, at)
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
