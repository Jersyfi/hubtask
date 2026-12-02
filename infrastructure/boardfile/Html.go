// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// htmlWords writes an HTML label as a board's words (specification.md §2.4): bold, italic and
// struck through as their marks, a list item as a bulleted line, a paragraph or a break as a new
// line, every other tag left out. rich is whether a tag beyond those was left out, which the report
// names (rich_text_plain). Nothing the HTML names is fetched: the tokenizer only reads.
func htmlWords(fragment string) (words string, rich bool) {
	tokenizer := html.NewTokenizer(strings.NewReader(fragment))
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
	return strings.TrimSpace(lineEdges.ReplaceAllString(out.String(), "\n")), rich
}

var (
	spaces    = regexp.MustCompile(`\s+`)
	lineEdges = regexp.MustCompile(` *\n *`)
)
