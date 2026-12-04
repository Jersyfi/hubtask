// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/xml"
	"strconv"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// boardNamespace names the element that carries a board in Hubtask's SVG; a URN, so that nothing
// suggests an address to fetch (specification.md §2.9).
const boardNamespace = "urn:hubtask:whiteboard"

// svgBoard is what is read of an SVG: whether it carries a board, the board's text, and each
// `<image data-hubtask-id>`'s address by the id of the object it draws, the first of an id.
type svgBoard struct {
	found   bool
	encoded []byte
	hrefs   map[string]string
}

// readSvg walks an SVG without keeping its drawing: it finds the first `metadata/hubtask-board` in
// the board's namespace among the root's children, and with whole keeps the board's own text and the
// images' addresses. The board's text is refused the moment it passes what a document's bound
// allows.
func readSvg(ctx context.Context, data []byte, format domain.Format, whole bool) (svgBoard, error) {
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
