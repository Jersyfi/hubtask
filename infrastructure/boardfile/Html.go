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
	// The link being written: where its label starts in out, its address, and how many links
	// inside it are open; -1 for none. A link inside a link is its words: its end closes nothing.
	link, address, inner := -1, "", 0
	// The last token's text as written, where it starts in out, and whether it is a link's label;
	// -1 when the last was no text.
	lastText, lastRaw, lastLabel := -1, "", false
	for {
		kind := tokenizer.Next()
		if kind == html.ErrorToken {
			break
		}
		lastText = -1
		if kind == html.TextToken && skip == 0 {
			lastText, lastRaw, lastLabel = out.Len(), string(tokenizer.Raw()), link >= 0
		}
		token := tokenizer.Token()
		switch kind {
		case html.TextToken:
			if skip == 0 {
				out.WriteString(labelled(spaces.ReplaceAllString(token.Data, " "), link >= 0))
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
				case start && link >= 0:
					if kind == html.StartTagToken {
						inner++
					}
					rich = true
				case start && domain.WebAddress(href):
					link, address = out.Len(), href
					out.WriteByte('[')
				case !start && link >= 0 && inner > 0:
					inner--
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
				written = written[:lastText] + labelled(spaces.ReplaceAllString(kept, " "), lastLabel)
			}
			return strings.ToValidUTF8(plainWords(written), ""), rich, true
		}
	}
	return plainWords(out.String()), rich, false
}

// closeLink ends a link whose label starts at link: its address after the label, and the address
// as its label where it has none.
func closeLink(out *strings.Builder, link int, address string) {
	if strings.TrimSpace(out.String()[link+1:]) == "" {
		out.WriteString(linkLabel.Replace(address))
	}
	out.WriteString("](")
	out.WriteString(linkAddress(address))
	out.WriteByte(')')
}

// linkLabel escapes a link's label as the board's Markdown writes it (specification.md §2.4): `\`,
// `[` and `]`, so that its words cannot end it and start a link of their own.
var linkLabel = strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`)

// linkAddress writes a link's address as the board's writer does (specification.md §2.4): `(` and
// `)` as `%28` and `%29`. A backslash before neither is read as itself, so it stays, but a last one
// would escape the closing `)` and is written `%5C`.
func linkAddress(address string) string {
	written := strings.NewReplacer(`(`, `%28`, `)`, `%29`).Replace(address)
	if strings.HasSuffix(written, `\`) {
		written = written[:len(written)-1] + "%5C"
	}
	return written
}

// labelled answers words escaped as a link's label where they are one.
func labelled(words string, label bool) string {
	if label {
		return linkLabel.Replace(words)
	}
	return words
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
