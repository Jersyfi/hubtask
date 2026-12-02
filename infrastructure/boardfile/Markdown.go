// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"regexp"
	"strings"
	"unicode/utf8"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

var (
	heading  = regexp.MustCompile(`^(#{1,6})[ \t]+(.*)$`)
	listItem = regexp.MustCompile(`^([ \t]*)(?:[-*+]|\d+\.)[ \t]+(.*)$`)
)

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
		if match := heading.FindStringSubmatch(line); match != nil {
			headingRank = len(match[1])
			add(&markdownNode{words: strings.TrimSpace(match[2]), rank: headingRank})
			nodes++
			continue
		}
		if match := listItem.FindStringSubmatch(line); match != nil {
			indent := strings.Count(match[1], "\t") + strings.Count(match[1], " ")/2
			add(&markdownNode{words: strings.TrimSpace(match[2]), rank: headingRank + 1 + indent})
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
