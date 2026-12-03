// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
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

// readUpTo reads at most limit bytes; one byte more is the refusal, never a cut.
func readUpTo(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, domain.ConvertTooLarge(limit)
	}
	return data, nil
}

// jsonBound bounds the members of the arrays a document lists under one name: each array alone,
// or with total every such array together. key is the member's name, `[]` after it for an array
// within that array, empty for the document's own array.
type jsonBound struct {
	key    string
	most   int
	total  bool
	refuse func(found int) error
}

// decodeJSON walks the document's tokens first, refusing nesting past MaxNesting and an array past
// its bound before anything is unmarshalled, then decodes it into v; a document that does not
// decode is malformed. Only what v names is ever allocated, so the bounds hold the decoded objects
// to the number a board holds; a member v does not name is skipped by the decoder.
func decodeJSON(ctx context.Context, data []byte, v any, format domain.Format, bounds ...jsonBound) error {
	if err := walkJSON(ctx, data, format, bounds); err != nil {
		return err
	}
	if err := json.Unmarshal(data, v); err != nil {
		return domain.ConvertMalformed(format)
	}
	return nil
}

// jsonFrame is an open object or array of the walk: an array's name and members so far, or
// whether an object's next string is a member's name.
type jsonFrame struct {
	array   bool
	key     string
	members int
	naming  bool
}

func walkJSON(ctx context.Context, data []byte, format domain.Format, bounds []jsonBound) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	var open []jsonFrame
	key := ""
	largest, total := make([]int, len(bounds)), make([]int, len(bounds))
	for tokens := 1; ; tokens++ {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return domain.ConvertMalformed(format)
		}
		if tokens%tick == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if delim, ok := token.(json.Delim); ok && (delim == '}' || delim == ']') {
			closed := open[len(open)-1]
			open = open[:len(open)-1]
			for i, bound := range bounds {
				if closed.array && closed.key == bound.key {
					largest[i] = max(largest[i], closed.members)
					total[i] += closed.members
				}
			}
			continue
		}
		name := ""
		if n := len(open); n > 0 {
			parent := &open[n-1]
			if parent.naming {
				key, _ = token.(string)
				parent.naming = false
				continue
			}
			if parent.array {
				parent.members++
				name = parent.key + "[]"
			} else {
				parent.naming = true
				name = key
			}
		}
		if delim, ok := token.(json.Delim); ok {
			if len(open) >= domain.MaxNesting {
				return domain.ConvertTooDeep()
			}
			open = append(open, jsonFrame{array: delim == '[', key: name, naming: delim == '{'})
		}
	}
	for i, bound := range bounds {
		found := largest[i]
		if bound.total {
			found = total[i]
		}
		if found > bound.most {
			return bound.refuse(found)
		}
	}
	return nil
}

// xmlNode is an element of an XML document read within bounds, or, without a name, a run of its
// text.
type xmlNode struct {
	Name     xml.Name
	Attr     []xml.Attr
	Children []*xmlNode
	Text     string
}

// attr answers an attribute by its local name.
func (n *xmlNode) attr(local string) string {
	for _, a := range n.Attr {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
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

// readXML parses a document strictly, without an entity map beyond XML's own five, refusing
// declarations, nesting past MaxNesting and more than MaxXMLElements elements.
func readXML(ctx context.Context, data []byte, format domain.Format) (*xmlNode, error) {
	if declaresTypes(data) {
		return nil, domain.ConvertUnsafe()
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	var root *xmlNode
	var open []*xmlNode
	count := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, domain.ConvertMalformed(format)
		}
		switch t := token.(type) {
		case xml.StartElement:
			if count++; count > domain.MaxXMLElements {
				return nil, domain.ConvertTooLarge(domain.MaxXMLElements)
			}
			if count%tick == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			if len(open) >= domain.MaxNesting {
				return nil, domain.ConvertTooDeep()
			}
			node := &xmlNode{Name: t.Name, Attr: t.Copy().Attr}
			if len(open) == 0 {
				if root != nil {
					return nil, domain.ConvertMalformed(format)
				}
				root = node
			} else {
				parent := open[len(open)-1]
				parent.Children = append(parent.Children, node)
			}
			open = append(open, node)
		case xml.EndElement:
			open = open[:len(open)-1]
		case xml.CharData:
			if len(open) > 0 {
				parent := open[len(open)-1]
				parent.Children = append(parent.Children, &xmlNode{Text: string(t)})
			}
		case xml.Directive:
			return nil, domain.ConvertUnsafe()
		}
	}
	if root == nil {
		return nil, domain.ConvertMalformed(format)
	}
	return root, nil
}

// xmlRoot answers the local name and namespace of a document's root element without reading it
// whole; empty for no XML.
func xmlRoot(data []byte) xml.Name {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	for range tick {
		token, err := decoder.Token()
		if err != nil {
			return xml.Name{}
		}
		if start, ok := token.(xml.StartElement); ok {
			return start.Name
		}
	}
	return xml.Name{}
}

// openZip refuses an archive whose directory lists more than MaxZipEntries before the directory
// is read, then reads it. A name with `..` is no danger here: only entries of known names are ever
// opened, and nothing is written to a disk.
func openZip(data []byte, format domain.Format) (*zip.Reader, error) {
	if listed(data) > domain.MaxZipEntries {
		return nil, domain.ConvertTooLarge(domain.MaxZipEntries)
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
	zip64LocatorSize    = 20
)

// listed counts the headers of an archive's directory where they stand, without reading them: the
// end record names the directory's size, zip64's where it says the end record cannot, and the
// directory lies just before them. The count the end record claims is never trusted, since the
// reader reads every header the directory holds. 0 for no end record, which the reader refuses.
func listed(data []byte) int {
	end := bytes.LastIndex(data[max(0, len(data)-directoryEndSize-0xffff):], directoryEnd)
	if end < 0 {
		return 0
	}
	end += max(0, len(data)-directoryEndSize-0xffff)
	if end+directoryEndSize > len(data) {
		return 0
	}
	size, before := uint64(binary.LittleEndian.Uint32(data[end+12:])), end
	if locator := end - zip64LocatorSize; locator >= 0 && bytes.HasPrefix(data[locator:], zip64Locator) {
		record := binary.LittleEndian.Uint64(data[locator+8:])
		if record > uint64(locator) || !bytes.HasPrefix(data[record:], zip64End) || record+56 > uint64(len(data)) {
			return 0
		}
		size, before = binary.LittleEndian.Uint64(data[record+40:]), int(record) //nolint:gosec // G115: record is at most locator, an int
	}
	if size > uint64(before) {
		return 0
	}
	count := 0
	//nolint:gosec // G115: size is at most before, an int
	for at := before - int(size); at+directoryHeaderSize <= before && bytes.HasPrefix(data[at:], directoryHeader); count++ {
		if count > domain.MaxZipEntries {
			break
		}
		at += directoryHeaderSize + int(binary.LittleEndian.Uint16(data[at+28:])) +
			int(binary.LittleEndian.Uint16(data[at+30:])) + int(binary.LittleEndian.Uint16(data[at+32:]))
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
	if int64(base64.StdEncoding.DecodedLen(len(payload))) > limit+3 {
		return nil, false, domain.ConvertTooLarge(limit)
	}
	data, err = readUpTo(base64.NewDecoder(base64.StdEncoding, strings.NewReader(payload)), limit)
	if err != nil {
		if tooLarge(err) {
			return nil, false, err
		}
		return nil, false, nil
	}
	return data, true, all.take(int64(len(data)))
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
	if bytes.HasPrefix(trimmed, []byte("<")) && !declaresTypes(data) && xmlRoot(trimmed).Local == "svg" {
		return "image/svg+xml", true
	}
	return "", false
}

var bom = []byte{0xef, 0xbb, 0xbf}
