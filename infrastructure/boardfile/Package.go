// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strconv"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// The names of a package's entries (specification.md §2.9).
const packageBoard = "hubtask-board.json"

var packageFile = regexp.MustCompile(`^files/[0-9a-f]{64}$`)

// pack reads a native package: the board, and each file it lists from its entry, judged by its
// hash. Every other entry is left out and counted; only the entries the board names are opened.
func (r *reading) pack(data []byte) error {
	archive, err := openZip(data, domain.FormatNativePackage)
	if err != nil {
		return err
	}
	if len(archive.File) > domain.MaxPackageEntries {
		return domain.ConvertTooLarge(domain.MaxPackageEntries)
	}
	entries, err := zipEntries(archive, domain.FormatNativePackage)
	if err != nil {
		return err
	}
	board := entries[packageBoard]
	if board == nil {
		return domain.ConvertMalformed(domain.FormatNativePackage)
	}
	all := &budget{left: domain.MaxArchiveYield}
	raw, err := readEntry(board, domain.MaxDocumentYield, all, domain.FormatNativePackage)
	if err != nil {
		return err
	}
	var document nativeDocument
	if err := decodeJSON(r.ctx, raw, &document, domain.FormatNativePackage, nativeBounds(domain.FormatNativePackage)...); err != nil {
		return err
	}
	if err := r.document(document, domain.FormatNativePackage); err != nil {
		return err
	}
	used := map[string]bool{packageBoard: true}
	refs := map[shared.ID]string{}
	for _, file := range document.Files {
		if err := r.ctx.Err(); err != nil {
			return err
		}
		id, err := shared.ParseID(file.MediaID)
		if err != nil || !packageFile.MatchString(file.Path) {
			return domain.ConvertMalformed(domain.FormatNativePackage)
		}
		entry := entries[file.Path]
		if entry == nil || refs[id] != "" {
			continue
		}
		used[file.Path] = true
		bytes, err := readEntry(entry, r.source.MaxFileBytes, all, domain.FormatNativePackage)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(bytes)
		if hex.EncodeToString(sum[:]) != file.Path[len("files/"):] || (file.SHA256 != "" && file.SHA256 != file.Path[len("files/"):]) {
			r.report.Add(domain.ReportFileDamaged, r.naming(id)...)
			continue
		}
		ref := "file" + strconv.Itoa(len(r.pictures)+1)
		refs[id] = ref
		r.pictures = append(r.pictures, repository.Picture{
			Ref: ref, Bytes: bytes, ClaimedType: sniffedType(bytes), Name: firstLine(file.Name),
		})
	}
	for i := range r.elements {
		if ref := refs[r.elements[i].Media]; ref != "" {
			r.elements[i].Media = shared.ID(ref)
		}
	}
	for _, file := range archive.File {
		if !used[file.Name] {
			r.report.Add(domain.ReportPackageEntryLeftOut)
		}
	}
	return nil
}

// naming answers the objects that draw a media object.
func (r *reading) naming(media shared.ID) []string {
	var out []string
	for _, e := range r.elements {
		if e.Media == media {
			out = append(out, e.ID)
		}
	}
	return out
}
