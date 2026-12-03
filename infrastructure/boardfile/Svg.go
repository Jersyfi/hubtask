// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"encoding/base64"
	"strconv"
	"strings"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// boardNamespace names the element that carries a board in Hubtask's SVG; a URN, so that nothing
// suggests an address to fetch (specification.md §2.9).
const boardNamespace = "urn:hubtask:whiteboard"

// boardOf finds `metadata/hubtask-board` in the board's namespace among the root's children.
func boardOf(root *xmlNode) *xmlNode {
	if root.Name.Local != "svg" {
		return nil
	}
	for _, metadata := range root.elements("metadata") {
		for _, board := range metadata.elements("hubtask-board") {
			if board.Name.Space == boardNamespace {
				return board
			}
		}
	}
	return nil
}

// svg reads the board an SVG of the whiteboard carries (§6.4.2): the native document from its
// metadata, each IMAGE's picture from the `<image data-hubtask-id>` of its id. An IMAGE without a
// readable picture keeps the file it named, which the use case judges as a native file's.
func (r *reading) svg(data []byte) error {
	root, err := readXML(r.ctx, data, domain.FormatNativeSvg)
	if err != nil {
		return err
	}
	board := boardOf(root)
	if board == nil {
		return domain.ConvertMalformed(domain.FormatNativeSvg)
	}
	encoded := ""
	if len(board.Children) == 1 {
		encoded = board.Children[0].Text
	} else {
		var joined strings.Builder
		for _, child := range board.Children {
			joined.WriteString(child.Text)
		}
		encoded = joined.String()
	}
	if int64(base64.StdEncoding.DecodedLen(len(encoded))) > domain.MaxDocumentYield+3 {
		return domain.ConvertTooLarge(domain.MaxDocumentYield)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return domain.ConvertMalformed(domain.FormatNativeSvg)
	}
	document, err := readNative(r.ctx, raw, domain.FormatNativeSvg)
	if err != nil {
		return err
	}
	if err := r.document(document, domain.FormatNativeSvg); err != nil {
		return err
	}
	hrefs := map[string]string{}
	collectImages(root, hrefs)
	all := newBudget(domain.MaxArchiveYield)
	for i, e := range r.elements {
		href, found := hrefs[e.ID]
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

// collectImages finds every `<image>` that names the object it draws, by that object's id.
func collectImages(node *xmlNode, hrefs map[string]string) {
	if node.Name.Local == "image" {
		if id := node.attr("data-hubtask-id"); id != "" {
			if _, seen := hrefs[id]; !seen {
				hrefs[id] = node.attr("href")
			}
		}
	}
	for _, child := range node.Children {
		if child.Name.Local != "" {
			collectImages(child, hrefs)
		}
	}
}
