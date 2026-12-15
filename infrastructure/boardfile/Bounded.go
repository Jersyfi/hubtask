// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"net/http"
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// tick is how often a reader asks whether its deadline passed: every so many objects or tokens.
const tick = 1000

// tooLarge reports whether an error is the refusal of a bound.
func tooLarge(err error) bool {
	refusal := shared.AsError(err)
	return refusal != nil && refusal.DetailCode == "whiteboards.convert_too_large"
}

// readUpTo reads at most limit bytes; one byte more is the refusal, never a cut. It reads in
// growing chunks joined once at the end, as io.ReadAll does, but allocates each by make: the race
// detector's build compiles io.ReadAll's append(nil, make(…)...) without its optimisation, so
// that each chunk is allocated twice (security.md §7).
func readUpTo(r io.Reader, limit int64) ([]byte, error) {
	r = io.LimitReader(r, limit+1)
	var chunks [][]byte
	size := 0
	for next, done := 512, false; !done; next += next / 2 {
		chunk := make([]byte, next)
		n := 0
		for n < len(chunk) {
			read, err := r.Read(chunk[n:])
			n += read
			if errors.Is(err, io.EOF) {
				done = true
				break
			}
			if err != nil {
				return nil, err
			}
		}
		chunks, size = append(chunks, chunk[:n]), size+n
	}
	if int64(size) > limit {
		return nil, domain.ConvertTooLarge(limit)
	}
	if len(chunks) == 1 {
		return chunks[0], nil
	}
	data := make([]byte, 0, size)
	for _, chunk := range chunks {
		data = append(data, chunk...)
	}
	return data, nil
}

// xmlNode is an element of an XML document that a reader keeps, with only what it keeps of it, or,
// without a name, a run of its text.
type xmlNode struct {
	Name     xml.Name
	Attr     []xml.Attr
	Children []*xmlNode
	Text     string
	// words says whether the element's text is kept.
	words bool
}

// attr answers an attribute by its local name.
func (n *xmlNode) attr(local string) string { return attrOf(n.Attr, local) }

// attrOf answers an attribute among attributes by its local name.
func attrOf(attributes []xml.Attr, local string) string {
	for _, a := range attributes {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

// only answers the attributes of the local names given, in the order they stand.
func only(attributes []xml.Attr, locals ...string) []xml.Attr {
	var out []xml.Attr
	for _, a := range attributes {
		if slices.Contains(locals, a.Name.Local) {
			out = append(out, a)
		}
	}
	return out
}

// elements answers the element children of a name, all of them for an empty name.
func (n *xmlNode) elements(local string) []*xmlNode {
	var out []*xmlNode
	for _, child := range n.Children {
		if child.Name.Local != "" && (local == "" || child.Name.Local == local) {
			out = append(out, child)
		}
	}
	return out
}

// declaresTypes reports whether an XML document declares a document type or an entity anywhere,
// in any case: such a file is refused before it is parsed, so that no entity is ever expanded and
// nothing a declaration names is ever fetched.
func declaresTypes(data []byte) bool {
	for at := 0; ; at += 2 {
		found := bytes.Index(data[at:], []byte("<!"))
		if found < 0 {
			return false
		}
		at += found
		for _, name := range []string{"doctype", "entity"} {
			if rest := data[at+2:]; len(rest) >= len(name) && bytes.EqualFold(rest[:len(name)], []byte(name)) {
				return true
			}
		}
	}
}

// withinParts refuses a document of more than MaxXMLElements elements, MaxXMLParts parts or an
// element of more than MaxXMLAttributes attributes, counted as xml.Decoder meets them but without
// allocating, so that the decoder never builds what the bounds refuse: one start tag's attributes
// are built whole before it answers. With root it
// counts up to the first element's start. It stops at a declaration, which the reader refuses where
// it meets it.
func withinParts(data []byte, root bool) error { return newXMLBudget().take(data, root) }

// xmlBudget is what a file's XML documents may still hold of the elements and parts withinParts
// bounds: a file of several documents, such as draw.io's compressed diagrams, is held to the bounds
// as one.
type xmlBudget struct{ elements, parts int }

func newXMLBudget() *xmlBudget {
	return &xmlBudget{elements: domain.MaxXMLElements, parts: domain.MaxXMLParts}
}

// take counts a document as withinParts does against what is left, and takes what it holds.
func (b *xmlBudget) take(data []byte, root bool) error {
	elements, parts := 0, 0
	defer func() { b.elements, b.parts = b.elements-elements, b.parts-parts }()
	for at := 0; ; {
		found := bytes.IndexByte(data[at:], '<')
		if found < 0 {
			return nil
		}
		at += found
		rest := data[at:]
		end, element := 0, false
		switch {
		case bytes.HasPrefix(rest, []byte("<!--")):
			end = past(rest, 4, "-->")
		case bytes.HasPrefix(rest, []byte("<![CDATA[")):
			end = past(rest, 9, "]]>")
		case bytes.HasPrefix(rest, []byte("<?")):
			end = past(rest, 2, "?>")
		case bytes.HasPrefix(rest, []byte("<!")):
			return nil
		case bytes.HasPrefix(rest, []byte("</")):
			parts--
			end = past(rest, 2, ">")
		default:
			var attributes int
			attributes, end = startTag(rest)
			if attributes > domain.MaxXMLAttributes {
				return domain.ConvertTooManyParts(domain.MaxXMLAttributes)
			}
			elements, parts, element = elements+1, parts+attributes, true
		}
		parts++
		if elements > b.elements {
			return domain.ConvertTooManyParts(domain.MaxXMLElements)
		}
		if parts > b.parts {
			return domain.ConvertTooManyParts(domain.MaxXMLParts)
		}
		if end < 0 || (root && element) {
			return nil
		}
		at += end
	}
}

// past answers where markup opened by its first skip bytes ends, after its closing; -1 for none.
func past(markup []byte, skip int, closing string) int {
	found := bytes.Index(markup[skip:], []byte(closing))
	if found < 0 {
		return -1
	}
	return skip + found + len(closing)
}

// startTag counts a start tag's attributes, an `=` outside a quoted value each, and answers where
// the tag ends; -1 where it does not, its attributes counted all the same, since the decoder builds
// them before it fails.
func startTag(tag []byte) (attributes, end int) {
	for at := 1; at < len(tag); at++ {
		switch tag[at] {
		case '"', '\'':
			closing := bytes.IndexByte(tag[at+1:], tag[at])
			if closing < 0 {
				return attributes, -1
			}
			at += 1 + closing
		case '=':
			attributes++
		case '>':
			return attributes, at + 1
		}
	}
	return attributes, -1
}

// walkXML reads a document strictly, without an entity map beyond XML's own five, within §6.5's
// bounds: declarations refused, the parts counted before decoding, nesting past MaxNesting refused.
// It hands visit each element's start and end, at the depth the element stands, and each run of
// text inside the root, at the depth of the element holding it plus one. A token is valid only
// during its call. Names are as written: a reader that needs a name's space resolves it itself, so
// that no namespace map grows with the document.
func walkXML(ctx context.Context, data []byte, format domain.Format, visit func(token xml.Token, depth int) error) error {
	return walkXMLWithin(ctx, data, format, newXMLBudget(), visit)
}

// walkXMLWithin is walkXML with the document's parts taken from a file's budget.
func walkXMLWithin(ctx context.Context, data []byte, format domain.Format, budget *xmlBudget, visit func(token xml.Token, depth int) error) error {
	if declaresTypes(data) {
		return domain.ConvertUnsafe()
	}
	if err := budget.take(data, false); err != nil {
		return err
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	var open []xml.Name
	rooted := false
	for n := 1; ; n++ {
		if n%tick == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		token, err := decoder.RawToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return domain.ConvertMalformed(format)
		}
		switch t := token.(type) {
		case xml.StartElement:
			if len(open) == 0 {
				if rooted {
					return domain.ConvertMalformed(format)
				}
				rooted = true
			}
			if len(open) >= domain.MaxNesting {
				return domain.ConvertTooDeep()
			}
			if err := visit(t, len(open)); err != nil {
				return err
			}
			open = append(open, t.Name)
		case xml.EndElement:
			if len(open) == 0 || open[len(open)-1] != t.Name {
				return domain.ConvertMalformed(format)
			}
			open = open[:len(open)-1]
			if err := visit(t, len(open)); err != nil {
				return err
			}
		case xml.CharData:
			if len(open) > 0 {
				if err := visit(t, len(open)); err != nil {
					return err
				}
			}
		case xml.Directive:
			return domain.ConvertUnsafe()
		}
	}
	if !rooted || len(open) > 0 {
		return domain.ConvertMalformed(format)
	}
	return nil
}

// readXML reads a document by walkXML into the tree of what keep keeps: keep is asked of each
// element whose parent it kept, the root with no parent, and answers the node to keep, with the
// attributes it needs, or nil to leave the element and all inside it out. A kept element's text is
// kept where its node says so, adjacent runs joined into one.
func readXML(ctx context.Context, data []byte, format domain.Format, keep func(open []*xmlNode, start xml.StartElement) *xmlNode) (*xmlNode, error) {
	var root *xmlNode
	var open []*xmlNode
	var text strings.Builder
	left := 0
	flush := func() {
		if text.Len() > 0 {
			parent := open[len(open)-1]
			parent.Children = append(parent.Children, &xmlNode{Text: text.String()})
			text = strings.Builder{}
		}
	}
	err := walkXML(ctx, data, format, func(token xml.Token, _ int) error {
		switch t := token.(type) {
		case xml.StartElement:
			if left > 0 {
				left++
				return nil
			}
			if len(open) > 0 {
				flush()
			}
			node := keep(open, t)
			if node == nil {
				left = 1
				return nil
			}
			if len(open) == 0 {
				root = node
			} else {
				parent := open[len(open)-1]
				parent.Children = append(parent.Children, node)
			}
			open = append(open, node)
		case xml.EndElement:
			if left > 0 {
				left--
				return nil
			}
			flush()
			open = open[:len(open)-1]
		case xml.CharData:
			if left == 0 && open[len(open)-1].words {
				text.Write(t)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if root == nil {
		return nil, domain.ConvertMalformed(format)
	}
	return root, nil
}

// xmlRoot answers the local name of a document's root element without reading it whole; empty
// for no XML, and the refusal of a root whose start alone passes MaxXMLParts.
func xmlRoot(data []byte) (string, error) {
	if err := withinParts(data, true); err != nil {
		return "", err
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	for range tick {
		token, err := decoder.RawToken()
		if err != nil {
			return "", nil
		}
		if start, ok := token.(xml.StartElement); ok {
			return start.Name.Local, nil
		}
	}
	return "", nil
}

// openZip refuses an archive whose directory lists more than MaxZipEntries before the directory
// is read, then reads it. A name with `..` is no danger here: only entries of known names are ever
// opened, and nothing is written to a disk.
func openZip(data []byte, format domain.Format) (*zip.Reader, error) {
	if listed(data) > domain.MaxZipEntries {
		return nil, domain.ConvertTooManyParts(domain.MaxZipEntries)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, domain.ConvertMalformed(format)
	}
	return archive, nil
}

// The records of a ZIP's end (APPNOTE 4.3.12-4.3.16) and their least sizes.
var (
	directoryHeader = []byte("PK\x01\x02")
	directoryEnd    = []byte("PK\x05\x06")
	zip64End        = []byte("PK\x06\x06")
	zip64Locator    = []byte("PK\x06\x07")
)

const (
	directoryHeaderSize = 46
	directoryEndSize    = 22
	zip64EndSize        = 56
	zip64LocatorSize    = 20
)

// listed answers how many entries archive/zip will read from an archive, without reading them: it
// finds the end record and zip64's as that reader does, then counts the directory's headers at the
// two places the reader may read them - the offset taken from the base the end implies, and from
// the archive's start, where the reader falls back - and answers the larger, or the count the end
// claims where that is larger still, since the reader reserves room for it. It counts no further
// than one past MaxZipEntries; 0 for an end the reader refuses.
func listed(data []byte) int {
	end := endRecord(data)
	if end < 0 {
		return 0
	}
	record := data[end:]
	claimed := uint64(binary.LittleEndian.Uint16(record[10:]))
	size := uint64(binary.LittleEndian.Uint32(record[12:]))
	offset := uint64(binary.LittleEndian.Uint32(record[16:]))
	if claimed == 0xffff || size == 0xffffffff || offset == 0xffffffff {
		if at := zip64At(data, end); at >= 0 {
			if at > int64(len(data)-zip64EndSize) || !bytes.HasPrefix(data[at:], zip64End) {
				return 0
			}
			record = data[at:]
			claimed = binary.LittleEndian.Uint64(record[32:])
			size = binary.LittleEndian.Uint64(record[40:])
			offset = binary.LittleEndian.Uint64(record[48:])
			end = int(at)
		}
	}
	if size > math.MaxInt64 || offset > math.MaxInt64 {
		return 0
	}
	base := int64(end) - int64(size) - int64(offset)
	start := base + int64(offset)
	if start < 0 || start >= int64(len(data)) {
		return 0
	}
	count := headersAt(data, start)
	if base > 0 {
		count = max(count, headersAt(data, int64(offset)))
	}
	return max(count, int(min(claimed, domain.MaxZipEntries+1)))
}

// endRecord finds the end record as archive/zip does: the last signature in the archive's final
// KiB, else in its final 65 KiB, refused where the comment it names runs past the end.
func endRecord(data []byte) int {
	for _, window := range []int{1024, 65 * 1024} {
		window = min(window, len(data))
		block := data[len(data)-window:]
		for at := len(block) - directoryEndSize; at >= 0; at-- {
			if !bytes.HasPrefix(block[at:], directoryEnd) {
				continue
			}
			if comment := int(binary.LittleEndian.Uint16(block[at+directoryEndSize-2:])); at+directoryEndSize+comment > len(block) {
				return -1
			}
			return len(data) - window + at
		}
		if window == len(data) {
			break
		}
	}
	return -1
}

// zip64At answers where zip64's end record stands by the locator before the end record, as
// archive/zip reads it; -1 for none, and for a place past MaxInt64, which that reader ignores.
func zip64At(data []byte, end int) int64 {
	locator := end - zip64LocatorSize
	if locator < 0 || !bytes.HasPrefix(data[locator:], zip64Locator) ||
		binary.LittleEndian.Uint32(data[locator+4:]) != 0 || binary.LittleEndian.Uint32(data[locator+16:]) != 1 {
		return -1
	}
	at := binary.LittleEndian.Uint64(data[locator+8:])
	if at > math.MaxInt64 {
		return -1
	}
	return int64(at)
}

// headersAt counts the directory headers that stand one after another from at, as archive/zip
// reads them until one is not whole.
func headersAt(data []byte, at int64) int {
	if at < 0 || at > int64(len(data)) {
		return 0
	}
	count := 0
	for rest := data[at:]; count <= domain.MaxZipEntries && len(rest) >= directoryHeaderSize && bytes.HasPrefix(rest, directoryHeader); count++ {
		length := directoryHeaderSize + int(binary.LittleEndian.Uint16(rest[28:])) +
			int(binary.LittleEndian.Uint16(rest[30:])) + int(binary.LittleEndian.Uint16(rest[32:]))
		if length > len(rest) {
			break
		}
		rest = rest[length:]
	}
	return count
}

// zipEntries answers the entries of each name once; a name listed twice is malformed.
func zipEntries(archive *zip.Reader, format domain.Format) (map[string]*zip.File, error) {
	out := make(map[string]*zip.File, len(archive.File))
	for _, file := range archive.File {
		if _, seen := out[file.Name]; seen {
			return nil, domain.ConvertMalformed(format)
		}
		out[file.Name] = file
	}
	return out, nil
}

// budget is what a file may still yield in all, and the bound it was given.
type budget struct{ left, bound int64 }

func newBudget(bound int64) *budget { return &budget{left: bound, bound: bound} }

// take spends n of the budget, refusing past it.
func (b *budget) take(n int64) error {
	if n > b.left {
		return domain.ConvertTooLarge(b.bound)
	}
	b.left -= n
	return nil
}

// readEntry reads one entry through a bound of its own and the archive's, never trusting the size
// it declares; a refusal names the bound that was passed.
func readEntry(file *zip.File, limit int64, all *budget, format domain.Format) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, domain.ConvertMalformed(format)
	}
	defer func() { _ = reader.Close() }()
	data, err := readUpTo(reader, min(limit, all.left))
	if err != nil {
		if !tooLarge(err) {
			return nil, domain.ConvertMalformed(format)
		}
		if limit <= all.left {
			return nil, err
		}
		return nil, domain.ConvertTooLarge(all.bound)
	}
	return data, all.take(int64(len(data)))
}

// dataPicture decodes a picture's `data:` address within the bounds: each picture at most limit, all
// of them within the budget. ok is false for an address that is no `data:` one or no base64; the
// bytes are judged by sniffing, never by the type the address claims.
func dataPicture(address string, limit int64, all *budget) (data []byte, ok bool, err error) {
	if !strings.HasPrefix(strings.ToLower(address), "data:") {
		return nil, false, nil
	}
	head, payload, found := strings.Cut(address, ",")
	if !found || !strings.HasSuffix(strings.ToLower(head), ";base64") {
		return nil, false, nil
	}
	most := base64.StdEncoding.DecodedLen(len(payload))
	if int64(most) > limit+3 {
		return nil, false, domain.ConvertTooLarge(limit)
	}
	// Decoded into one buffer of the most the payload can yield, never grown and never a copy.
	data = make([]byte, most)
	n, err := io.ReadFull(base64.NewDecoder(base64.StdEncoding, strings.NewReader(payload)), data)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, false, nil
	}
	if int64(n) > limit {
		return nil, false, domain.ConvertTooLarge(limit)
	}
	return data[:n], true, all.take(int64(n))
}

// pictureType answers the type of a picture by its bytes: PNG, JPEG, GIF, WebP, or an SVG, an XML
// document whose root is `svg`; anything else is no picture.
func pictureType(data []byte) (string, bool) {
	head := data
	if len(head) > 512 {
		head = head[:512]
	}
	switch sniffed := http.DetectContentType(head); sniffed {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return sniffed, true
	}
	trimmed := bytes.TrimLeft(bytes.TrimPrefix(data, bom), " \t\r\n")
	if bytes.HasPrefix(trimmed, []byte("<")) && !declaresTypes(data) {
		if root, err := xmlRoot(trimmed); err == nil && root == "svg" {
			return "image/svg+xml", true
		}
	}
	return "", false
}

var bom = []byte{0xef, 0xbb, 0xbf}
