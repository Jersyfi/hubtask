// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"io"
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// htmlWords writes an HTML label as a board's words (specification.md §2.4): bold, italic and
// struck through as their marks, a list item as a bulleted line, a paragraph or a break as a new
// line, every other tag left out. rich is whether a tag beyond those was left out, which the report
// names (rich_text_plain). Nothing the HTML names is fetched: the tokenizer only reads. A label is
// read to its first maxLabelHTML bytes; cut is whether it went on, and its words are then shortened
// (text_shortened), as the board keeps far fewer.
func htmlWords(fragment io.Reader) (words string, rich, cut bool) {
	limited := &io.LimitedReader{R: fragment, N: maxLabelHTML}
	tokenizer := html.NewTokenizer(limited)
	var out strings.Builder
	newLine := func() {
		if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.WriteByte('\n')
		}
	}
	skip := 0
	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			break
		}
		token := tokenizer.Token()
		switch kind {
		case html.TextToken:
			if skip == 0 {
				out.WriteString(spaces.ReplaceAllString(token.Data, " "))
			}
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			start := kind != html.EndTagToken
			switch token.Data {
			case "b", "strong":
				out.WriteString("**")
			case "i", "em":
				out.WriteString("*")
			case "s", "strike", "del":
				out.WriteString("~~")
			case "br":
				out.WriteByte('\n')
			case "p", "div", "ul", "ol", "html", "body", "head":
				newLine()
			case "li":
				if start {
					newLine()
					out.WriteString("- ")
				}
			case "script", "style":
				if start && kind == html.StartTagToken {
					skip++
				} else if !start && skip > 0 {
					skip--
				}
				rich = true
			default:
				rich = true
			}
		}
	}
	words = strings.TrimSpace(lineEdges.ReplaceAllString(out.String(), "\n"))
	if limited.N == 0 {
		var one [1]byte
		if n, _ := fragment.Read(one[:]); n > 0 {
			return strings.ToValidUTF8(words, ""), rich, true
		}
	}
	return words, rich, false
}

// maxLabelHTML is the most of a label's HTML that is read: a tokenizer holds a whole text in its
// buffer, several times its size, and a board keeps 2,000 characters of it.
const maxLabelHTML = 1 << 20

var (
	spaces    = regexp.MustCompile(`\s+`)
	lineEdges = regexp.MustCompile(` *\n *`)
)
