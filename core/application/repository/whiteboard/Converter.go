// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"

	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// FileConverter reads a file into whiteboard objects (specification.md §6.1). It runs outside any
// transaction, fetches nothing, and answers a refusal of the conversion's own codes for a file it
// cannot or may not read; it checks ctx at least every 1,000 objects or tokens.
type FileConverter interface {
	Convert(ctx context.Context, source ConvertSource) (Converted, error)
}

// ConvertSource is a file's bytes and what was asked of them.
type ConvertSource struct {
	Content []byte
	// Format skips recognising the kind from the content; empty recognises it.
	Format domain.Format
	// Uploaded is whether the bytes are an upload rather than a text given inline: only an upload
	// may be a picture or a PDF.
	Uploaded bool
	ValuesAs domain.ValuesAs
	HeadRow  bool
	// MaxFileBytes bounds each file or picture the source carries: the installation's upload limit.
	MaxFileBytes int64
	Text         text.Normalizer
}

// Converted is what a file made: its objects in drawing order, the pictures and files it carried,
// and the report. An IMAGE or FILE whose bytes came with the file names its Picture's Ref as its
// media until the application stores them; one of PICTURE or PDF names SourceRef.
type Converted struct {
	Format   domain.Format
	Title    string
	Scene    domain.Scene
	Pictures []Picture
	Report   domain.Report
}

// SourceRef is the media an IMAGE or FILE names when it draws the converted upload itself.
const SourceRef = "source"

// Picture is the bytes of a picture or file a source carried, for the objects naming Ref.
type Picture struct {
	Ref         string
	Bytes       []byte
	ClaimedType string
	Name        string
}
