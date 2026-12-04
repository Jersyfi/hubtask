// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"io"
	"regexp"
	"strings"

	"golang.org/x/net/html"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// htmlWords writes an HTML label as a board's words (specification.md §2.4): bold, italic and
// struck through as their marks, a link to an http or https address as a link, a list item as a
// bulleted line, a paragraph or a break as a new line, every other tag left out. rich is whether a tag beyond those was left out, which the report
// names (rich_text_plain). Nothing the HTML names is fetched: the tokenizer only reads. A label is
// read to its first maxLabelHTML bytes; cut is whether it went on, and its words are then shortened
// (text_shortened), as the board keeps far fewer, and keep no piece of a tag or escape cut there.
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
	// The link being written: where its label starts in out, and its address; -1 for none.
	link, address := -1, ""
	// The last token's text as written, and where it starts in out; -1 when the last was no text.
	lastText, lastRaw := -1, ""
	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			break
		}
		lastText = -1
		if kind == html.TextToken && skip == 0 {
			lastText, lastRaw = out.Len(), string(tokenizer.Raw())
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
			case "a":
				switch href := attribute(token, "href"); {
				case start && link < 0 && domain.WebAddress(href):
					link, address = out.Len(), href
					out.WriteByte('[')
				case !start && link >= 0:
					closeLink(&out, link, address)
					link = -1
				default:
					rich = true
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
	if link >= 0 {
		closeLink(&out, link, address)
	}
	if limited.N == 0 {
		var one [1]byte
		if n, _ := fragment.Read(one[:]); n > 0 {
			written := out.String()
			if lastText >= 0 {
				kept := html.UnescapeString(cutMarkup.ReplaceAllString(lastRaw, ""))
				written = written[:lastText] + spaces.ReplaceAllString(kept, " ")
			}
			return strings.ToValidUTF8(plainWords(written), ""), rich, true
		}
	}
	return plainWords(out.String()), rich, false
}

// closeLink ends a link whose label starts at link: its address after the label, written with `(`
// and `)` escaped, and the address as its label where it has none.
func closeLink(out *strings.Builder, link int, address string) {
	if strings.TrimSpace(out.String()[link+1:]) == "" {
		out.WriteString(address)
	}
	out.WriteString("](")
	out.WriteString(strings.NewReplacer("(", "%28", ")", "%29").Replace(address))
	out.WriteByte(')')
}

// attribute answers a tag's attribute by its name.
func attribute(token html.Token, name string) string {
	for _, a := range token.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

func plainWords(written string) string {
	return strings.TrimSpace(lineEdges.ReplaceAllString(written, "\n"))
}

// maxLabelHTML is the most of a label's HTML that is read: a tokenizer holds a whole text in its
// buffer, several times its size, and a board keeps 2,000 characters of it.
const maxLabelHTML = 1 << 20

var (
	spaces    = regexp.MustCompile(`\s+`)
	lineEdges = regexp.MustCompile(` *\n *`)
	// cutMarkup is the start of a tag or an escape at the end of a text cut at maxLabelHTML.
	cutMarkup = regexp.MustCompile(`(<[/!?]?[A-Za-z]*|&#?[A-Za-z0-9]*)$`)
)
