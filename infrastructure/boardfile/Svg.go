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
	"strings"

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

// pictureTags scans a board-first SVG's drawing for `<image data-hubtask-id>` tags of the ids wanted,
// the first of an id, without decoding anything else: comments, sections and instructions are
// skipped as xmlBudget.take skips them. What it keeps is bounded by the board, not by the drawing.
func pictureTags(ctx context.Context, drawing []byte, wanted map[string]bool) (map[string]string, error) {
	hrefs := map[string]string{}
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
		end := 0
		switch {
		case bytes.HasPrefix(rest, []byte("<!--")):
			end = past(rest, 4, "-->")
		case bytes.HasPrefix(rest, []byte("<![CDATA[")):
			end = past(rest, 9, "]]>")
		case bytes.HasPrefix(rest, []byte("<?")):
			end = past(rest, 2, "?>")
		case bytes.HasPrefix(rest, []byte("<image")) && len(rest) > len("<image") && strings.IndexByte(" \t\r\n/>", rest[len("<image")]) >= 0:
			_, end = startTag(rest)
			if end > 0 {
				keep(hrefs, rest[:end], wanted)
			}
		default:
			end = 1
		}
		if end < 0 {
			break
		}
		at += end
	}
	return hrefs, nil
}

// keep reads one image tag's attributes and keeps its address where its id is wanted and not kept
// yet. A tag that does not decode is passed over, as a drawing's damage is.
func keep(hrefs map[string]string, tag []byte, wanted map[string]bool) {
	decoder := xml.NewDecoder(bytes.NewReader(tag))
	decoder.Strict = true
	token, err := decoder.RawToken()
	start, ok := token.(xml.StartElement)
	if err != nil || !ok {
		return
	}
	id := attrOf(start.Attr, "data-hubtask-id")
	if _, seen := hrefs[id]; wanted[id] && !seen {
		hrefs[id] = attrOf(start.Attr, "href")
	}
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
		if carried.hrefs, err = pictureTags(r.ctx, carried.drawing, wanted); err != nil {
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
