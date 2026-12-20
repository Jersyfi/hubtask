// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"strings"
	"unicode/utf8"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// The line shapes below are read by hand, not by package regexp: it runs once a line, and its
// matcher's state comes from a sync.Pool, which the race detector empties at random, so that every
// line would then allocate 32 KiB anew (security.md §7).

// heading reads `#{1,6}[ \t]+` and answers the number of hashes and the words after.
func heading(line string) (rank int, words string, ok bool) {
	for rank < len(line) && line[rank] == '#' {
		rank++
	}
	if rank == 0 || rank > 6 {
		return 0, "", false
	}
	words, ok = afterBlanks(line[rank:])
	return rank, words, ok
}

// listItem reads `[ \t]*` and a marker, `-`, `*`, `+` or digits and a dot, then `[ \t]+`, and
// answers the indentation and the words after.
func listItem(line string) (indent, words string, ok bool) {
	rest := strings.TrimLeft(line, " \t")
	indent = line[:len(line)-len(rest)]
	switch digits := leadingDigits(rest); {
	case rest == "":
		return "", "", false
	case rest[0] == '-' || rest[0] == '*' || rest[0] == '+':
		rest = rest[1:]
	case digits > 0 && digits < len(rest) && rest[digits] == '.':
		rest = rest[digits+1:]
	default:
		return "", "", false
	}
	words, ok = afterBlanks(rest)
	return indent, words, ok
}

// numberedLine reads `[0-9]+\. `, a numbered item as detection knows it.
func numberedLine(line []byte) bool {
	digits := leadingDigits(string(line))
	return digits > 0 && len(line) > digits+1 && line[digits] == '.' && line[digits+1] == ' '
}

// leadingDigits answers how many ASCII digits the text starts with.
func leadingDigits(text string) int {
	n := 0
	for n < len(text) && text[n] >= '0' && text[n] <= '9' {
		n++
	}
	return n
}

// afterBlanks answers the text after at least one space or tab.
func afterBlanks(text string) (string, bool) {
	rest := strings.TrimLeft(text, " \t")
	return rest, len(rest) < len(text)
}

// markdownNode is a node while the outline is read: its rank orders it under the nodes above.
type markdownNode struct {
	words    string
	more     []string
	size     int
	rank     int
	children []*markdownNode
}

// join adds a line's words; past the bytes MaxTextLength characters can take, a line is shortened
// away anyway, and only the shortening is still to be reported.
func (n *markdownNode) join(words string) {
	if n.size <= utf8.UTFMax*domain.MaxTextLength {
		n.more = append(n.more, words)
		n.size += len(words) + 1
	}
}

// text is the node's words, its lines' joined by a space.
func (n *markdownNode) text() string {
	if n.words == "" && len(n.more) > 0 {
		return strings.Join(n.more, " ")
	}
	return strings.Join(append([]string{n.words}, n.more...), " ")
}

// markdown reads a Markdown outline (§6.4.7): a heading opens a level, list items nest by their
// indentation - two spaces or one tab a level - under the last heading, and a line of text under
// an item joins its words.
func (r *reading) markdown(data []byte) error {
	var roots []*markdownNode
	var open []*markdownNode
	headingRank := 0
	add := func(node *markdownNode) {
		for len(open) > 0 && open[len(open)-1].rank >= node.rank {
			open = open[:len(open)-1]
		}
		if len(open) == 0 {
			roots = append(roots, node)
		} else {
			parent := open[len(open)-1]
			parent.children = append(parent.children, node)
		}
		open = append(open, node)
	}
	nodes := 0
	i := 0
	for line := range strings.Lines(domain.CleanWords(string(data))) {
		line = strings.TrimSuffix(line, "\n")
		if i++; i%tick == 0 {
			if err := r.ctx.Err(); err != nil {
				return err
			}
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		if nodes > domain.MaxOutlineNodes {
			return tooMany(2*nodes - 1)
		}
		if rank, words, ok := heading(line); ok {
			headingRank = rank
			add(&markdownNode{words: strings.TrimSpace(words), rank: headingRank})
			nodes++
			continue
		}
		if blanks, words, ok := listItem(line); ok {
			indent := strings.Count(blanks, "\t") + strings.Count(blanks, " ")/2
			add(&markdownNode{words: strings.TrimSpace(words), rank: headingRank + 1 + indent})
			nodes++
			continue
		}
		if len(open) > 0 {
			open[len(open)-1].join(strings.TrimSpace(line))
			continue
		}
		add(&markdownNode{words: strings.TrimSpace(line), rank: headingRank + 1})
		nodes++
	}
	if len(roots) == 0 {
		return domain.ConvertMalformed(domain.FormatMarkdown)
	}
	sources := map[string]string{}
	var tree func(node *markdownNode) domain.Tree
	tree = func(node *markdownNode) domain.Tree {
		out := r.node("", node.text(), sources)
		for _, child := range node.children {
			out.Children = append(out.Children, tree(child))
		}
		return out
	}
	trees := make([]domain.Tree, len(roots))
	for i, root := range roots {
		trees[i] = tree(root)
	}
	elements, err := r.outline(trees, nil, sources)
	r.elements = elements
	return err
}
