// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"io"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/net/html"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// htmlWords writes an HTML label as a board's words (specification.md §2.4): its words escaped as
// plain words, bold, italic and struck through as their marks, a link to an http or https address
// as a link, a list item as a bulleted line, a paragraph or a break as a new line, every other tag
// left out. rich is whether a tag beyond those was left out, which the report names
// (rich_text_plain). Nothing the HTML names is fetched: the tokenizer only reads. A label is
// read to its first maxLabelHTML bytes; cut is whether it went on, and its words are then shortened
// (text_shortened), as the board keeps far fewer, and keep no piece of a tag or escape cut there.
func htmlWords(fragment io.Reader) (words string, rich, cut bool) {
	limited := &io.LimitedReader{R: fragment, N: maxLabelHTML}
	tokenizer := html.NewTokenizer(limited)
	var out labelText
	newLine := func() {
		if out.Len() > 0 && !strings.HasSuffix(out.String(), "\n") {
			out.mark("\n")
		}
	}
	skip := 0
	// The link being written: where its label starts in out, its address, and how many links
	// inside it are open; -1 for none. A link inside a link is its words: its end closes nothing.
	link, address, inner := -1, "", 0
	// The last token's text as written and where it starts in out; -1 when the last was no text.
	// Its words are escaped as plain words when the label is whole, a link's brackets among them, so
	// a label cannot end its link.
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
				out.words(collapseSpaces(token.Data))
			}
		case html.StartTagToken, html.EndTagToken, html.SelfClosingTagToken:
			start := kind != html.EndTagToken
			switch token.Data {
			case "b", "strong":
				out.mark("**")
			case "i", "em":
				out.mark("*")
			case "s", "strike", "del":
				out.mark("~~")
			case "br":
				out.mark("\n")
			case "p", "div", "ul", "ol", "html", "body", "head":
				newLine()
			case "li":
				if start {
					newLine()
					out.mark("- ")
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
					out.mark("[")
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
			if lastText >= 0 {
				kept := html.UnescapeString(cutMarkup.ReplaceAllString(lastRaw, ""))
				out.cut(lastText)
				out.words(collapseSpaces(kept))
			}
			return strings.ToValidUTF8(out.escaped(), ""), rich, true
		}
	}
	return out.escaped(), rich, false
}

// labelText is a label's text as htmlWords writes it, its words as written and the marks around
// them, which bytes are words kept beside it: the words are escaped by whole lines at the end, so
// that a line's end and a list's mark are judged where they stand, not where a run ends.
type labelText struct {
	strings.Builder
	plain []bool
}

func (l *labelText) words(s string) { l.write(s, true) }
func (l *labelText) mark(s string)  { l.write(s, false) }

func (l *labelText) write(s string, plain bool) {
	l.WriteString(s)
	for range len(s) {
		l.plain = append(l.plain, plain)
	}
}

// cut keeps the first n bytes.
func (l *labelText) cut(n int) {
	kept := l.String()[:n]
	l.Reset()
	l.WriteString(kept)
	l.plain = l.plain[:n]
}

// escaped is the label's words: each line without the spaces at its edges, the text without the
// white space at its ends, then the words escaped by their lines (domain.PlainWordsAmong).
func (l *labelText) escaped() string {
	text := l.String()
	var trimmed strings.Builder
	var plain []bool
	for at := 0; at <= len(text); {
		end := strings.IndexByte(text[at:], '\n')
		if end < 0 {
			end = len(text)
		} else {
			end += at
		}
		from, to := at, end
		for from < to && text[from] == ' ' {
			from++
		}
		for to > from && text[to-1] == ' ' {
			to--
		}
		if at > 0 {
			trimmed.WriteByte('\n')
			plain = append(plain, false)
		}
		trimmed.WriteString(text[from:to])
		plain = append(plain, l.plain[from:to]...)
		at = end + 1
	}
	words := trimmed.String()
	start := len(words) - len(strings.TrimLeftFunc(words, unicode.IsSpace))
	end := len(strings.TrimRightFunc(words, unicode.IsSpace))
	if start >= end {
		return ""
	}
	return domain.PlainWordsAmong(words[start:end], plain[start:end])
}

// closeLink ends a link whose label starts at link: its address after the label, and the address
// as its label where it has none.
func closeLink(out *labelText, link int, address string) {
	if strings.TrimSpace(out.String()[link+1:]) == "" {
		out.words(address)
	}
	out.mark("](" + linkAddress(address) + ")")
}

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

// attribute answers a tag's attribute by its name.
func attribute(token html.Token, name string) string {
	for _, a := range token.Attr {
		if a.Key == name {
			return a.Val
		}
	}
	return ""
}

// maxLabelHTML is the most of a label's HTML that is read: a tokenizer holds a whole text in its
// buffer, several times its size, and a board keeps 2,000 characters of it.
const maxLabelHTML = 1 << 20

// cutMarkup is the start of a tag or an escape at the end of a text cut at maxLabelHTML.
var cutMarkup = regexp.MustCompile(`(<[/!?]?[A-Za-z]*|&#?[A-Za-z0-9]*)$`)

// collapseSpaces writes each run of `\s` (space, tab, line feed, form feed, carriage return) as one
// space. It is not package regexp, which runs once a text and takes its matcher from a sync.Pool
// that the race detector empties at random, so that each text would allocate one anew
// (security.md §7).
func collapseSpaces(text string) string {
	isSpace := func(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\r' }
	changes := false
	for i := 0; i < len(text) && !changes; i++ {
		changes = isSpace(text[i]) && (text[i] != ' ' || i+1 < len(text) && isSpace(text[i+1]))
	}
	if !changes {
		return text
	}
	var out strings.Builder
	out.Grow(len(text))
	for i := 0; i < len(text); i++ {
		if !isSpace(text[i]) {
			out.WriteByte(text[i])
			continue
		}
		out.WriteByte(' ')
		for i+1 < len(text) && isSpace(text[i+1]) {
			i++
		}
	}
	return out.String()
}
