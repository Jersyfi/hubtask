// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"image"
	_ "image/gif"  // registers GIF for DecodeConfig
	_ "image/jpeg" // registers JPEG for DecodeConfig
	_ "image/png"  // registers PNG for DecodeConfig
	"math"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// The sizes of a picture or a PDF on the board where the server reads no size (§6.4.10): the
// client keeps a picture's proportions when it draws it.
const (
	pictureLongest = 800
	pictureWidth   = 320
	pictureHeight  = 200
)

// picture reads an uploaded picture as one IMAGE of that upload: PNG, JPEG and GIF at their size,
// scaled to at most 800 on the longer side; WebP and SVG at 320 × 200. Another SVG is a picture,
// never made editable.
func (r *reading) picture(data []byte) error {
	kind, ok := pictureType(data)
	if !ok {
		return domain.ConvertMalformed(domain.FormatPicture)
	}
	width, height := float64(pictureWidth), float64(pictureHeight)
	if kind != "image/webp" && kind != "image/svg+xml" {
		config, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || config.Width < 1 || config.Height < 1 {
			return domain.ConvertMalformed(domain.FormatPicture)
		}
		scale := math.Min(1, pictureLongest/float64(max(config.Width, config.Height)))
		width, height = math.Max(1, math.Round(float64(config.Width)*scale)), math.Max(1, math.Round(float64(config.Height)*scale))
	}
	r.elements = []domain.Element{{
		ID: r.ids.mint(), Kind: domain.KindImage, Width: width, Height: height, Media: repository.SourceRef,
	}}
	return nil
}

// pdf reads an uploaded PDF as one FILE of that upload; its pages are drawn by the screen
// (pdf_pages_left_out).
func (r *reading) pdf(data []byte) error {
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return domain.ConvertMalformed(domain.FormatPDF)
	}
	id := r.ids.mint()
	r.elements = []domain.Element{{
		ID: id, Kind: domain.KindFile, Width: pictureWidth, Height: pictureHeight, Media: repository.SourceRef,
	}}
	r.report.Add(domain.ReportPdfPagesLeftOut, id)
	return nil
}
