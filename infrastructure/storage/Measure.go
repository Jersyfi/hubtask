// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package storage

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"image"
	_ "image/gif"  // registers the GIF header reader for image.DecodeConfig
	_ "image/jpeg" // registers the JPEG header reader
	_ "image/png"  // registers the PNG header reader
	"io"

	port "github.com/Jersyfi/hubtask/core/port/storage"
)

// webpHead is what a WebP's size needs: the RIFF header, the first chunk's header and the first
// bytes of its data.
const webpHead = 30

// Measure reads a picture's width and height from its header, never past limit, and stops when
// ctx ends. Not in Inspect: a JPEG's size marker follows its EXIF segment, well past the sniffing
// head, and Inspect serves every download.
func Measure(ctx context.Context, content io.Reader, limit int64) (port.Dimensions, bool, error) {
	if err := ctx.Err(); err != nil {
		return port.Dimensions{}, false, err
	}
	reader := bufio.NewReader(&contextReader{ctx: ctx, source: io.LimitReader(content, limit)})

	head, _ := reader.Peek(webpHead)
	if bytes.HasPrefix(head, []byte("RIFF")) && len(head) >= 12 && string(head[8:12]) == "WEBP" {
		size, ok := webpSize(head)
		return size, ok, ctx.Err()
	}
	config, _, err := image.DecodeConfig(reader)
	if err != nil {
		// Unknown, not an error: a format no reader knows, or a header cut off at the limit.
		return port.Dimensions{}, false, ctx.Err()
	}
	return port.Dimensions{Width: config.Width, Height: config.Height}, true, nil
}

// webpSize reads the canvas of a lossy (VP8), lossless (VP8L) or extended (VP8X) WebP.
func webpSize(head []byte) (port.Dimensions, bool) {
	if len(head) < webpHead {
		return port.Dimensions{}, false
	}
	data := head[20:]
	switch string(head[12:16]) {
	case "VP8 ":
		if data[3] != 0x9d || data[4] != 0x01 || data[5] != 0x2a {
			return port.Dimensions{}, false
		}
		return port.Dimensions{
			Width:  int(binary.LittleEndian.Uint16(data[6:]) & 0x3fff),
			Height: int(binary.LittleEndian.Uint16(data[8:]) & 0x3fff),
		}, true
	case "VP8L":
		if data[0] != 0x2f {
			return port.Dimensions{}, false
		}
		bits := binary.LittleEndian.Uint32(data[1:])
		return port.Dimensions{Width: int(bits&0x3fff) + 1, Height: int(bits>>14&0x3fff) + 1}, true
	case "VP8X":
		return port.Dimensions{Width: uint24(data[4:]) + 1, Height: uint24(data[7:]) + 1}, true
	}
	return port.Dimensions{}, false
}

func uint24(b []byte) int { return int(b[0]) | int(b[1])<<8 | int(b[2])<<16 }

// contextReader ends the reading once its context ends.
type contextReader struct {
	ctx    context.Context
	source io.Reader
}

func (c *contextReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.source.Read(p)
}
