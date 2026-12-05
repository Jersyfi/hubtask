// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"unicode/utf8"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// Converter is the port's reader: it recognises a file's kind from its content (§6.2) and reads
// it with the reader of that kind.
type Converter struct{}

// New answers the converter.
func New() Converter { return Converter{} }

var _ repository.FileConverter = Converter{}

// Convert reads the source.
func (Converter) Convert(ctx context.Context, source repository.ConvertSource) (repository.Converted, error) {
	data := bytes.TrimPrefix(source.Content, bom)
	format := source.Format
	if format == "" {
		detected, err := detect(ctx, data)
		if err != nil {
			return repository.Converted{}, err
		}
		format = detected
	}
	if (format == domain.FormatPicture || format == domain.FormatPDF) && !source.Uploaded {
		return repository.Converted{}, shared.ErrValidation.WithDetail("whiteboards.convert_source_kind").
			WithParams(map[string]string{"format": string(format)})
	}
	if textual(format) && !utf8.Valid(data) {
		return repository.Converted{}, domain.ConvertMalformed(format)
	}
	r := &reading{ctx: ctx, source: source, format: format, ids: newIDs()}
	var err error
	switch format {
	case domain.FormatNative:
		err = r.native(data)
	case domain.FormatNativePackage:
		err = r.pack(data)
	case domain.FormatNativeSvg:
		err = r.svg(data)
	case domain.FormatMarkdown:
		err = r.markdown(data)
	case domain.FormatOpml:
		err = r.opml(data)
	case domain.FormatFreemind:
		err = r.freemind(data)
	case domain.FormatXmind:
		err = r.xmind(data)
	case domain.FormatExcalidraw, domain.FormatExcalidrawClipboard:
		err = r.excalidraw(data, format)
	case domain.FormatDrawio:
		err = r.drawio(data)
	case domain.FormatTldraw:
		err = r.tldraw(data)
	case domain.FormatJSONCanvas:
		err = r.jsonCanvas(data)
	case domain.FormatCSV, domain.FormatTSV:
		err = r.values(data)
	case domain.FormatPlainText:
		err = r.plainText(data)
	case domain.FormatPicture:
		err = r.picture(data)
	case domain.FormatPDF:
		err = r.pdf(data)
	default:
		err = domain.ConvertUnsupported(string(format))
	}
	if err != nil {
		return repository.Converted{}, err
	}
	return repository.Converted{
		Format: format, Title: r.title, Scene: domain.Scene{Elements: r.elements}, Pictures: r.pictures, Report: r.report,
	}, nil
}

// textual reports whether a format is read as text, which must be UTF-8.
func textual(format domain.Format) bool {
	return format == domain.FormatMarkdown || format == domain.FormatCSV || format == domain.FormatTSV || format == domain.FormatPlainText
}

// reading is one conversion under way: what it has made so far.
type reading struct {
	ctx      context.Context
	source   repository.ConvertSource
	format   domain.Format
	ids      *ids
	title    string
	elements []domain.Element
	pictures []repository.Picture
	report   domain.Report
}

// words brings a file's words to a board's: NUL out, LF only, at most 2,000 characters
// (text_shortened, naming the object).
func (r *reading) words(raw, elementID string) string {
	cleaned, shortened := domain.ShortenText(domain.CleanWords(raw))
	if shortened {
		r.report.Add(domain.ReportTextShortened, elementID)
	}
	return cleaned
}

// plainWords brings a file's words that are not Markdown to a board's, escaped so they read as
// written (specification.md §2.4).
func (r *reading) plainWords(raw, elementID string) string {
	return r.words(escapedText(raw), elementID)
}

// escapedText escapes a file's words that are not Markdown, cleaned first so each line is its own.
func escapedText(raw string) string {
	return domain.PlainWords(domain.CleanWords(raw))
}

// tooMany refuses a file that makes more objects than a board holds.
func tooMany(found int) error {
	return domain.ConvertTooManyElements(found, domain.MaxElements)
}

// detect recognises a file's kind from its first bytes and, for JSON and XML, its top level, in
// §6.2's order; the first that matches decides.
func detect(ctx context.Context, data []byte) (domain.Format, error) {
	switch {
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return detectZip(data)
	case bytes.HasPrefix(data, []byte("%PDF-")):
		return domain.FormatPDF, nil
	}
	if _, ok := pictureType(data); ok && !bytes.HasPrefix(bytes.TrimLeft(data, " \t\r\n"), []byte("<")) {
		return domain.FormatPicture, nil
	}
	trimmed := bytes.TrimLeft(data, " \t\r\n")
	if bytes.HasPrefix(trimmed, []byte("{")) {
		format, ok, err := detectJSON(ctx, trimmed)
		if ok || err != nil {
			return format, err
		}
	}
	if bytes.HasPrefix(trimmed, []byte("<")) {
		if declaresTypes(data) {
			return "", domain.ConvertUnsafe()
		}
		if format, ok, err := detectXML(ctx, trimmed); err != nil || ok {
			return format, err
		}
	}
	if !utf8.Valid(data) {
		return "", domain.ConvertUnknown()
	}
	return detectText(ctx, data)
}

func detectZip(data []byte) (domain.Format, error) {
	archive, err := openZip(data, domain.FormatNativePackage)
	// A directory that cannot be read names no `hubtask-board.json`: another ZIP (§6.2).
	if refusal := shared.AsError(err); refusal != nil && refusal.DetailCode == "whiteboards.convert_file_malformed" {
		return "", domain.ConvertUnsupported("ZIP")
	}
	if err != nil {
		return "", err
	}
	entries, err := zipEntries(archive, domain.FormatNativePackage)
	if err != nil {
		return "", err
	}
	switch {
	case entries[packageBoard] != nil:
		return domain.FormatNativePackage, nil
	case entries[xmindContent] != nil:
		return domain.FormatXmind, nil
	case entries["content.xml"] != nil:
		return "", domain.ConvertUnsupported("XMIND_8")
	}
	return "", domain.ConvertUnsupported("ZIP")
}

// detectJSON reads the top level only, without decoding a member it does not judge, its names
// matched exactly as the readers match them; a document that is not JSON is left to the rows after.
func detectJSON(ctx context.Context, data []byte) (domain.Format, bool, error) {
	var top topLevel
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return "", false, nil
	}
	// A document that stops reading is judged by the top level read before it stopped, as XML by
	// its root, so a cut drawing is its format's and refused as malformed by its reader.
	whole := true
	for n := 1; whole && decoder.More(); n++ {
		if n%tick == 0 {
			if err := ctx.Err(); err != nil {
				return "", false, err
			}
		}
		token, err := decoder.Token()
		if err != nil {
			whole = false
			break
		}
		var into json.Unmarshaler = &scanned{}
		switch token {
		case "format":
			into = &top.format
		case "type":
			into, top.typed = &top.kind, true
		case "tldrawFileFormatVersion":
			top.tldraw = true
		case "nodes":
			into, top.nodes = &top.nodes, list{present: true, array: startsList(data[decoder.InputOffset():])}
		case "edges":
			into, top.edges = &top.edges, list{present: true, array: startsList(data[decoder.InputOffset():])}
		}
		whole = decoder.Decode(into) == nil
	}
	if token, err := decoder.Token(); whole && err == nil && token == json.Delim('}') {
		if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
			// A whole object with more after it is no document of a format.
			return "", false, nil
		}
	}
	switch {
	case top.format == nativeFormat:
		return domain.FormatNative, true, nil
	case top.kind == "excalidraw":
		return domain.FormatExcalidraw, true, nil
	case top.kind == "excalidraw/clipboard":
		return domain.FormatExcalidrawClipboard, true, nil
	case top.tldraw:
		return domain.FormatTldraw, true, nil
	case top.nodes.array && (!top.edges.present || top.edges.array) && !top.typed:
		return domain.FormatJSONCanvas, true, nil
	}
	return "", false, nil
}

// startsList reports whether a member's value, past its colon, starts as a list.
func startsList(rest []byte) bool {
	rest = bytes.TrimLeft(rest, " \t\r\n:")
	return len(rest) > 0 && rest[0] == '['
}

// topLevel is what detection judges of a JSON document's top level.
type topLevel struct {
	format, kind  text
	typed, tldraw bool
	nodes, edges  list
}

// text is a member's string, empty for a value of another kind.
type text string

func (t *text) UnmarshalJSON(data []byte) error {
	var value string
	if json.Unmarshal(data, &value) == nil {
		*t = text(value)
	}
	return nil
}

// list records whether a member is a list, without decoding it.
type list struct{ present, array bool }

func (l *list) UnmarshalJSON(data []byte) error {
	l.array = data[0] == '['
	return nil
}

func detectXML(ctx context.Context, data []byte) (domain.Format, bool, error) {
	root, err := xmlRoot(data)
	if err != nil {
		return "", false, err
	}
	switch root {
	case "mxfile", "mxGraphModel":
		return domain.FormatDrawio, true, nil
	case "opml":
		return domain.FormatOpml, true, nil
	case "map":
		return domain.FormatFreemind, true, nil
	case "svg":
		carried, err := readSvg(ctx, data, domain.FormatPicture, false)
		if err != nil {
			return "", false, err
		}
		if carried.found {
			return domain.FormatNativeSvg, true, nil
		}
		return domain.FormatPicture, true, nil
	}
	return "", false, nil
}

var numbered = regexp.MustCompile(`^\d+\. `)

// detectText tells values, a Markdown outline and plain text apart, reading the lines where they
// stand and keeping nothing.
func detectText(ctx context.Context, data []byte) (domain.Format, error) {
	if tsv, err := isTSV(ctx, data); tsv || err != nil {
		return domain.FormatTSV, err
	}
	if csv, err := isCSV(ctx, data); csv || err != nil {
		return domain.FormatCSV, err
	}
	n := 0
	for line := range bytes.Lines(data) {
		if n++; n%tick == 0 {
			if err := ctx.Err(); err != nil {
				return "", err
			}
		}
		if bytes.HasPrefix(line, []byte("#")) || bytes.HasPrefix(line, []byte("- ")) || bytes.HasPrefix(line, []byte("* ")) ||
			bytes.HasPrefix(line, []byte("+ ")) || numbered.Match(line) {
			return domain.FormatMarkdown, nil
		}
	}
	return domain.FormatPlainText, nil
}

// isTSV: at least two lines, every non-empty one with the same number, at least one, of tabs.
func isTSV(ctx context.Context, data []byte) (bool, error) {
	tabs, filled := -1, 0
	for line := range bytes.Lines(data) {
		if !filledLine(line) {
			continue
		}
		if filled++; filled%tick == 0 {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		count := bytes.Count(line, []byte("\t"))
		if count == 0 || (tabs >= 0 && count != tabs) {
			return false, nil
		}
		tabs = count
	}
	return filled >= 2, nil
}

// filledLine reports whether a line holds a character other than a space, a tab or a line's end.
func filledLine(line []byte) bool {
	for _, c := range line {
		switch c {
		case ' ', '\t', '\n', '\f', '\r':
		default:
			return true
		}
	}
	return false
}

// isCSV: values by RFC 4180 throughout, at least two records of at least two fields, read in one
// pass that allocates nothing. Text without a comma, or of one line, is none, and is not read.
func isCSV(ctx context.Context, data []byte) (bool, error) {
	if !bytes.ContainsRune(data, ',') || !bytes.ContainsRune(bytes.TrimRight(data, "\r\n"), '\n') {
		return false, nil
	}
	rows, width, err := csvFields(ctx, data, nil)
	if errors.Is(err, errNotValues) {
		return false, nil
	}
	return rows >= 2 && width >= 2, err
}

// ids gives each object an identifier: the source's own where it is shaped as one and not taken,
// else `cv` and a counter.
type ids struct {
	used map[string]bool
	n    int
}

func newIDs() *ids { return &ids{used: map[string]bool{}} }

var elementID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// take answers the source's identifier when it may be kept, else a minted one.
func (i *ids) take(source string) string {
	if elementID.MatchString(source) && !i.used[source] {
		i.used[source] = true
		return source
	}
	return i.mint()
}

// mint answers a fresh identifier.
func (i *ids) mint() string {
	for {
		i.n++
		id := "cv" + strconv.Itoa(i.n)
		if !i.used[id] {
			i.used[id] = true
			return id
		}
	}
}

// sniffedType is the type a picture's bytes say they are, for the store to hold against its own.
func sniffedType(data []byte) string {
	if kind, ok := pictureType(data); ok {
		return kind
	}
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	return http.DetectContentType(head)
}
