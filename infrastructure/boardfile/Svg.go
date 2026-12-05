// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"strconv"
	"unicode/utf8"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// boardNamespace names the element that carries a board in Hubtask's SVG; a URN, so that nothing
// suggests an address to fetch (specification.md §2.9).
const boardNamespace = "urn:hubtask:whiteboard"

// svgBoard is what is read of an SVG: whether it carries a board, the board's text, and each
// `<image data-hubtask-id>`'s address by the id of the object it draws, the first of an id. Where the
// board is the root's first child, drawing is the rest of the file, not decoded and scanned only for
// the pictures the board names.
type svgBoard struct {
	found   bool
	encoded []byte
	hrefs   map[string]string
	drawing []byte
}

// errBoardRead ends the walk of a board-first SVG at the board's end.
var errBoardRead = errors.New("the carried board is read")

// readSvg walks an SVG without keeping its drawing: it finds the first `metadata/hubtask-board` in
// the board's namespace among the root's children, and with whole keeps the board's own text and the
// images' addresses. The board's text is refused the moment it passes what a document's bound
// allows. Where the board is the first child (the export's own shape, specification.md §2.9), only
// the document up to the board's end is decoded and held to the XML bounds.
func readSvg(ctx context.Context, data []byte, format domain.Format, whole bool) (svgBoard, error) {
	if declaresTypes(data) {
		return svgBoard{}, domain.ConvertUnsafe()
	}
	if end := boardFirst(data); end > 0 {
		out, err := walkSvg(ctx, data[:end], format, whole, true)
		if errors.Is(err, errBoardRead) && out.found {
			out.drawing = data[end:]
			return out, nil
		}
		if err != nil && !errors.Is(err, errBoardRead) {
			return out, err
		}
	}
	return walkSvg(ctx, data, format, whole, false)
}

// walkSvg is readSvg's walk; first stops it at the end of the root's first child.
func walkSvg(ctx context.Context, data []byte, format domain.Format, whole, first bool) (svgBoard, error) {
	out := svgBoard{hrefs: map[string]string{}}
	var declared [2][]xml.Attr
	rooted, inMetadata, reading := false, false, false
	err := walkXML(ctx, data, format, func(token xml.Token, depth int) error {
		switch t := token.(type) {
		case xml.StartElement:
			if whole && t.Name.Local == "image" {
				if id := attrOf(t.Attr, "data-hubtask-id"); id != "" {
					if _, seen := out.hrefs[id]; !seen {
						out.hrefs[id] = attrOf(t.Attr, "href")
					}
				}
			}
			switch depth {
			case 0:
				rooted, declared[0] = t.Name.Local == "svg", namespaces(t.Attr)
			case 1:
				inMetadata, declared[1] = rooted && t.Name.Local == "metadata", namespaces(t.Attr)
			case 2:
				if inMetadata && !out.found && t.Name.Local == "hubtask-board" &&
					spaceOf(t.Name.Space, t.Attr, declared[1], declared[0]) == boardNamespace {
					out.found, reading = true, whole
				}
			}
		case xml.EndElement:
			switch depth {
			case 1:
				inMetadata = false
				if first {
					return errBoardRead
				}
			case 2:
				reading = false
			}
		case xml.CharData:
			if reading && depth == 3 {
				out.encoded = append(out.encoded, t...)
				if int64(base64.StdEncoding.DecodedLen(len(out.encoded))) > domain.MaxDocumentYield+3 {
					return domain.ConvertTooLarge(domain.MaxDocumentYield)
				}
			}
		}
		return nil
	})
	return out, err
}

// boardFirst answers where the root's first child element ends when it is a `metadata` element,
// and 0 otherwise. It reads the markup as xmlBudget.take does, allocating nothing, so a drawing
// past the XML bounds costs nothing before the board is found.
func boardFirst(data []byte) int {
	depth, children := 0, 0
	for at := 0; ; {
		found := bytes.IndexByte(data[at:], '<')
		if found < 0 {
			return 0
		}
		at += found
		rest := data[at:]
		end := 0
		switch {
		case bytes.HasPrefix(rest, []byte("<!--")):
			end = past(rest, 4, "-->")
		case bytes.HasPrefix(rest, []byte("<![CDATA[")):
			end = past(rest, 9, "]]>")
		case bytes.HasPrefix(rest, []byte("<?")):
			end = past(rest, 2, "?>")
		case bytes.HasPrefix(rest, []byte("<!")):
			return 0
		case bytes.HasPrefix(rest, []byte("</")):
			end = past(rest, 2, ">")
			if depth--; end > 0 && depth == 1 {
				return at + end
			}
		default:
			_, end = startTag(rest)
			if end < 0 {
				return 0
			}
			closed := rest[end-2] == '/'
			if depth == 1 {
				if children++; children > 1 || closed || localName(rest[1:end]) != "metadata" {
					return 0
				}
			}
			if depth == 0 && closed {
				return 0
			}
			if !closed {
				depth++
			}
		}
		if end < 0 {
			return 0
		}
		at += end
	}
}

// localName is a tag's name without its prefix.
func localName(tag []byte) string {
	name := tag[:max(0, bytes.IndexAny(tag, " \t\r\n/>"))]
	if colon := bytes.LastIndexByte(name, ':'); colon >= 0 {
		name = name[colon+1:]
	}
	return string(name)
}

// pictureTags scans a board-first SVG's drawing for `image` tags, prefixed or not, whose
// `data-hubtask-id` names an id wanted, the first of an id, decoding nothing else: comments, sections
// and instructions are skipped as xmlBudget.take skips them, and nothing else of the drawing is
// trusted (specification.md §2.9). A tag is read from its own bytes, so the scan allocates only what it keeps: an
// image tag of more than MaxXMLAttributes attributes is refused as walkXML refuses it, and a kept tag
// longer than a picture of limit bytes can be is refused as dataPicture refuses the picture.
func pictureTags(ctx context.Context, drawing []byte, wanted map[string]bool, limit int64) (map[string]string, error) {
	hrefs := map[string]string{}
	most := (limit+2)/3*4 + tagSlack
	// An id is decoded only where it can name one wanted: no character's reference is longer than
	// referenceBytes, so a longer value is passed over without allocating.
	reach := 0
	for id := range wanted {
		reach = max(reach, referenceBytes*len(id))
	}
	for at, n := 0, 1; len(hrefs) < len(wanted); n++ {
		if n%tick == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		found := bytes.IndexByte(drawing[at:], '<')
		if found < 0 {
			break
		}
		at += found
		rest := drawing[at:]
		end := 1
		switch {
		case bytes.HasPrefix(rest, []byte("<!--")):
			end = past(rest, 4, "-->")
		case bytes.HasPrefix(rest, []byte("<![CDATA[")):
			end = past(rest, 9, "]]>")
		case bytes.HasPrefix(rest, []byte("<?")):
			end = past(rest, 2, "?>")
		case opensImage(rest):
			var attributes int
			attributes, end = startTag(rest)
			if attributes > domain.MaxXMLAttributes {
				return nil, domain.ConvertTooManyParts(domain.MaxXMLAttributes)
			}
			if end < 0 {
				break
			}
			rawID, rawHref, ok := pictureAttributes(rest[:end])
			if !ok || len(rawID) > reach {
				break
			}
			if bytes.IndexByte(rawID, '&') < 0 && !wanted[string(rawID)] {
				break
			}
			id, ok := unescaped(rawID)
			if _, seen := hrefs[id]; !ok || !wanted[id] || seen {
				break
			}
			if int64(end) > most {
				return nil, domain.ConvertTooLarge(limit)
			}
			if hrefs[id], ok = unescaped(rawHref); !ok {
				delete(hrefs, id)
			}
		}
		if end < 0 {
			break
		}
		at += end
	}
	return hrefs, nil
}

// referenceBytes is the longest a reference to one character is written, `&#x10FFFF;`.
const referenceBytes = 10

// tagSlack is what a kept image tag may hold beside its picture's address: its other attributes.
const tagSlack = 64 << 10

// opensImage reports whether markup opens a start tag whose local name is `image`. The name ends at
// the next `<` too, so that a scan of unclosed names stays linear.
func opensImage(markup []byte) bool {
	at := 1
	for at < len(markup) && !space(markup[at]) && markup[at] != '/' && markup[at] != '>' && markup[at] != '<' {
		at++
	}
	name := markup[1:at]
	if colon := bytes.LastIndexByte(name, ':'); colon >= 0 {
		name = name[colon+1:]
	}
	return string(name) == "image"
}

// pictureAttributes answers a start tag's `data-hubtask-id` and `href`, each by its local name and
// as written, from its bytes: ok is false for a tag without the id or not well formed as the strict
// decoder reads it — a name XML refuses, a value with a reference it does not know or a character it
// does not allow — which is passed over as a drawing's damage is.
func pictureAttributes(tag []byte) (id, href []byte, ok bool) {
	at := 1
	for at < len(tag) && !space(tag[at]) && tag[at] != '/' && tag[at] != '>' {
		at++
	}
	if local, named := localPart(tag[1:at]); !named || string(local) != "image" {
		return nil, nil, false
	}
	for {
		for at < len(tag) && space(tag[at]) {
			at++
		}
		if at >= len(tag) || tag[at] == '/' || tag[at] == '>' {
			break
		}
		from := at
		for at < len(tag) && !space(tag[at]) && tag[at] != '=' && tag[at] != '/' && tag[at] != '>' {
			at++
		}
		name := tag[from:at]
		for at < len(tag) && space(tag[at]) {
			at++
		}
		if at >= len(tag) || tag[at] != '=' || len(name) == 0 {
			return nil, nil, false
		}
		at++
		for at < len(tag) && space(tag[at]) {
			at++
		}
		if at >= len(tag) || (tag[at] != '"' && tag[at] != '\'') {
			return nil, nil, false
		}
		closing := bytes.IndexByte(tag[at+1:], tag[at])
		if closing < 0 {
			return nil, nil, false
		}
		value := tag[at+1 : at+1+closing]
		at += closing + 2
		name, named := localPart(name)
		if !named || !wellFormedValue(value) {
			return nil, nil, false
		}
		switch {
		case string(name) == "data-hubtask-id" && id == nil:
			id = value
		case string(name) == "href" && href == nil:
			href = value
		}
	}
	return id, href, id != nil
}

func space(b byte) bool { return b == ' ' || b == '\t' || b == '\r' || b == '\n' }

// unescaped answers an attribute's value as the strict decoder reads it: XML's five entities and
// character references replaced, ok false for any other reference. A value without one is not copied
// twice.
func unescaped(value []byte) (string, bool) {
	if bytes.IndexByte(value, '&') < 0 {
		return string(value), true
	}
	out := make([]byte, 0, len(value))
	for len(value) > 0 {
		amp := bytes.IndexByte(value, '&')
		if amp < 0 {
			out = append(out, value...)
			break
		}
		out = append(out, value[:amp]...)
		semi := bytes.IndexByte(value[amp:], ';')
		if semi < 0 {
			return "", false
		}
		name := value[amp+1 : amp+semi]
		value = value[amp+semi+1:]
		if r, ok := entity(name); ok {
			out = utf8.AppendRune(out, r)
			continue
		}
		r, ok := characterReference(name)
		if !ok {
			return "", false
		}
		out = utf8.AppendRune(out, r)
	}
	return string(out), true
}

// entity answers the character one of XML's five entities names.
func entity(name []byte) (rune, bool) {
	switch string(name) {
	case "lt":
		return '<', true
	case "gt":
		return '>', true
	case "amp":
		return '&', true
	case "apos":
		return '\'', true
	case "quot":
		return '"', true
	}
	return 0, false
}

// characterReference answers the character `#n` or `#xh` names, ok false for anything else or a
// character XML does not allow. It reads the bytes itself, so that checking a value allocates nothing.
func characterReference(name []byte) (rune, bool) {
	base, digits := rune(10), []byte(nil)
	switch {
	case bytes.HasPrefix(name, []byte("#x")):
		base, digits = 16, name[2:]
	case bytes.HasPrefix(name, []byte("#")):
		digits = name[1:]
	default:
		return 0, false
	}
	if len(digits) == 0 {
		return 0, false
	}
	var r rune
	for _, c := range digits {
		var d rune
		switch {
		case c >= '0' && c <= '9':
			d = rune(c - '0')
		case base == 16 && c >= 'a' && c <= 'f':
			d = rune(c-'a') + 10
		case base == 16 && c >= 'A' && c <= 'F':
			d = rune(c-'A') + 10
		default:
			return 0, false
		}
		if r = r*base + d; r > utf8.MaxRune {
			return 0, false
		}
	}
	return r, isXMLChar(r)
}

// wellFormedValue reports whether an attribute's value, as written, is one the strict decoder reads:
// no `<`, every reference one it knows, every character one XML allows.
func wellFormedValue(value []byte) bool {
	for at := 0; at < len(value); {
		c := value[at]
		switch {
		case c == '<':
			return false
		case c == '&':
			semi := bytes.IndexByte(value[at:], ';')
			if semi < 0 {
				return false
			}
			name := value[at+1 : at+semi]
			if _, ok := entity(name); !ok {
				if _, ok := characterReference(name); !ok {
					return false
				}
			}
			at += semi + 1
		case c < utf8.RuneSelf:
			if !isXMLChar(rune(c)) {
				return false
			}
			at++
		default:
			r, size := utf8.DecodeRune(value[at:])
			if r == utf8.RuneError && size == 1 || !isXMLChar(r) {
				return false
			}
			at += size
		}
	}
	return true
}

// localPart answers a name's local part as the strict decoder reads it, ok false for a name XML
// refuses: one that starts with a digit, `.` or `-`, holds a byte no name holds, or two colons. A
// colon at either end leaves the name whole, as the decoder leaves it.
func localPart(name []byte) ([]byte, bool) {
	if len(name) == 0 || name[0] < utf8.RuneSelf && (name[0] >= '0' && name[0] <= '9' || name[0] == '.' || name[0] == '-') {
		return nil, false
	}
	colon := -1
	for i, c := range name {
		if c >= utf8.RuneSelf || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '.' || c == '-' {
			continue
		}
		if c != ':' || colon >= 0 {
			return nil, false
		}
		colon = i
	}
	if colon <= 0 || colon == len(name)-1 {
		return name, true
	}
	return name[colon+1:], true
}

// isXMLChar reports whether XML allows a character in a document, as encoding/xml judges it.
func isXMLChar(r rune) bool {
	return r == 0x09 || r == 0x0A || r == 0x0D || r >= 0x20 && r <= 0xD7FF || r >= 0xE000 && r <= 0xFFFD || r >= 0x10000 && r <= 0x10FFFF
}

// namespaces answers the namespace declarations among an element's attributes.
func namespaces(attributes []xml.Attr) []xml.Attr {
	var out []xml.Attr
	for _, a := range attributes {
		if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
			out = append(out, a)
		}
	}
	return out
}

// spaceOf resolves a name's prefix by the declarations of its element and of those around it,
// innermost first; a prefix nothing declares stays as written, as xml.Decoder leaves it.
func spaceOf(prefix string, scopes ...[]xml.Attr) string {
	for _, declarations := range scopes {
		for _, a := range declarations {
			if (prefix == "" && a.Name.Space == "" && a.Name.Local == "xmlns") || (prefix != "" && a.Name.Space == "xmlns" && a.Name.Local == prefix) {
				return a.Value
			}
		}
	}
	return prefix
}

// svg reads the board an SVG of the whiteboard carries (§6.4.2): the native document from its
// metadata, each IMAGE's picture from the `<image data-hubtask-id>` of its id. An IMAGE without a
// readable picture keeps the file it named, which the use case judges as a native file's.
func (r *reading) svg(data []byte) error {
	carried, err := readSvg(r.ctx, data, domain.FormatNativeSvg, true)
	if err != nil {
		return err
	}
	if !carried.found {
		return domain.ConvertMalformed(domain.FormatNativeSvg)
	}
	encoded := bytes.TrimSpace(carried.encoded)
	raw := make([]byte, base64.StdEncoding.DecodedLen(len(encoded)))
	n, err := base64.StdEncoding.Decode(raw, encoded)
	if err != nil {
		return domain.ConvertMalformed(domain.FormatNativeSvg)
	}
	carried.encoded = nil
	document, err := readNative(r.ctx, raw[:n], domain.FormatNativeSvg)
	if err != nil {
		return err
	}
	if err := r.document(document, domain.FormatNativeSvg); err != nil {
		return err
	}
	if carried.drawing != nil {
		wanted := map[string]bool{}
		for _, e := range r.elements {
			if e.Kind == domain.KindImage {
				wanted[e.ID] = true
			}
		}
		if carried.hrefs, err = pictureTags(r.ctx, carried.drawing, wanted, r.source.MaxFileBytes); err != nil {
			return err
		}
	}
	all := newBudget(domain.MaxArchiveYield)
	for i, e := range r.elements {
		href, found := carried.hrefs[e.ID]
		if e.Kind != domain.KindImage || !found {
			continue
		}
		picture, ok, err := dataPicture(href, r.source.MaxFileBytes, all)
		if err != nil {
			return err
		}
		if !ok {
			r.report.Add(domain.ReportRemotePictureLeftOut, e.ID)
			continue
		}
		kind, isPicture := pictureType(picture)
		if !isPicture {
			r.report.Add(domain.ReportPictureUnreadable, e.ID)
			continue
		}
		ref := "picture" + strconv.Itoa(len(r.pictures)+1)
		r.pictures = append(r.pictures, repository.Picture{Ref: ref, Bytes: picture, ClaimedType: kind})
		r.elements[i].Media = shared.ID(ref)
	}
	return nil
}
