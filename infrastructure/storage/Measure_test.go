// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package storage

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"testing"

	port "github.com/Jersyfi/hubtask/core/port/storage"
)

// pngDeclaring is a PNG's signature and header chunk, declaring a size and nothing more.
func pngDeclaring(width, height uint32) []byte {
	header := make([]byte, 13)
	binary.BigEndian.PutUint32(header[0:], width)
	binary.BigEndian.PutUint32(header[4:], height)
	header[8], header[9] = 8, 2
	chunk := append([]byte("IHDR"), header...)
	out := append([]byte("\x89PNG\r\n\x1a\n"), 0, 0, 0, 13)
	out = append(out, chunk...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(chunk))
}

// jpegBehindExif is a JPEG whose EXIF segment of exif bytes comes before its size marker; a
// height or width of zero leaves the size marker out.
func jpegBehindExif(exif int, width, height uint16) []byte {
	out := []byte{0xff, 0xd8, 0xff, 0xe1}
	out = binary.BigEndian.AppendUint16(out, uint16(exif+2))
	out = append(out, []byte("Exif\x00\x00")...)
	out = append(out, make([]byte, exif-6)...)
	if width == 0 {
		return append(out, 0xff, 0xd9)
	}
	out = append(out, 0xff, 0xc0, 0x00, 0x11, 0x08)
	out = binary.BigEndian.AppendUint16(out, height)
	out = binary.BigEndian.AppendUint16(out, width)
	out = append(out, 0x03, 0x01, 0x22, 0x00, 0x02, 0x11, 0x01, 0x03, 0x11, 0x01)
	// The start of the scan, where a header reader without a JFIF segment stops.
	return append(out, 0xff, 0xda, 0x00, 0x0c, 0x03, 0x01, 0x00, 0x02, 0x11, 0x03, 0x11, 0x00, 0x3f, 0x00)
}

func riff(chunk string, data []byte) []byte {
	out := append([]byte("RIFF"), 0, 0, 0, 0)
	out = append(out, []byte("WEBP"+chunk)...)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(data)))
	out = append(out, data...)
	binary.LittleEndian.PutUint32(out[4:], uint32(len(out)-8))
	return out
}

func webpLossy(width, height uint16) []byte {
	data := []byte{0x10, 0x02, 0x00, 0x9d, 0x01, 0x2a}
	data = binary.LittleEndian.AppendUint16(data, width)
	data = binary.LittleEndian.AppendUint16(data, height)
	return riff("VP8 ", append(data, make([]byte, 8)...))
}

func webpLossless(width, height uint32) []byte {
	bits := (width - 1) | (height-1)<<14
	data := binary.LittleEndian.AppendUint32([]byte{0x2f}, bits)
	return riff("VP8L", append(data, make([]byte, 8)...))
}

func webpExtended(width, height uint32) []byte {
	data := []byte{0x10, 0, 0, 0}
	data = append(data, byte(width-1), byte((width-1)>>8), byte((width-1)>>16))
	data = append(data, byte(height-1), byte((height-1)>>8), byte((height-1)>>16))
	return riff("VP8X", data)
}

// tally counts what was read from it.
type tally struct {
	source *bytes.Reader
	read   int
}

func (c *tally) Read(p []byte) (int, error) {
	n, err := c.source.Read(p)
	c.read += n
	return n, err
}

// UC-INS-22 check 2: the size is read from the header of each of the four picture types, a JPEG's from behind
// its EXIF segment, and a declaration far past the bound is answered as it is.
func TestMeasureReadsTheSizeEveryPictureTypeDeclares(t *testing.T) {
	gif := []byte("GIF89a\x40\x01\xf0\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")
	for _, tc := range []struct {
		name    string
		content []byte
		want    port.Dimensions
	}{
		{"a PNG", pngDeclaring(640, 480), port.Dimensions{Width: 640, Height: 480}},
		{"a PNG declaring 100,000 x 100,000", pngDeclaring(100_000, 100_000), port.Dimensions{Width: 100_000, Height: 100_000}},
		{"a JPEG behind 600 bytes of EXIF", jpegBehindExif(600, 1024, 768), port.Dimensions{Width: 1024, Height: 768}},
		{"a JPEG behind 600 bytes of EXIF declaring its largest", jpegBehindExif(600, 65_535, 65_535), port.Dimensions{Width: 65_535, Height: 65_535}},
		{"a GIF", gif, port.Dimensions{Width: 320, Height: 240}},
		{"a lossy WebP (VP8)", webpLossy(800, 600), port.Dimensions{Width: 800, Height: 600}},
		{"a lossless WebP (VP8L)", webpLossless(1200, 900), port.Dimensions{Width: 1200, Height: 900}},
		{"an extended WebP (VP8X)", webpExtended(100_000, 70_000), port.Dimensions{Width: 100_000, Height: 70_000}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok, err := Measure(t.Context(), bytes.NewReader(tc.content), 5_000_000)
			if err != nil || !ok || got != tc.want {
				t.Errorf("measured %+v, %v, %v; want %+v", got, ok, err, tc.want)
			}
		})
	}
}

// The bound fails closed: a size that cannot be read is answered as unknown, and the reading never
// passes the limit.
func TestMeasureAnswersUnknownWhereNoSizeCanBeRead(t *testing.T) {
	for _, tc := range []struct {
		name    string
		content []byte
	}{
		{"a JPEG without a size marker", jpegBehindExif(600, 0, 0)},
		{"a video", append([]byte("\x00\x00\x00\x18ftypmp42"), make([]byte, 64)...)},
		{"a truncated WebP", webpLossy(800, 600)[:24]},
		{"nothing", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok, err := Measure(t.Context(), bytes.NewReader(tc.content), 5_000_000); ok || err != nil {
				t.Errorf("measured %+v, %v, %v; want unknown", got, ok, err)
			}
		})
	}

	far := &tally{source: bytes.NewReader(jpegBehindExif(60_000, 1024, 768))}
	if got, ok, err := Measure(t.Context(), far, 1_000); ok || err != nil {
		t.Errorf("a size marker past the limit was read: %+v, %v, %v", got, ok, err)
	}
	if far.read > 1_000 {
		t.Errorf("%d bytes were read with a limit of 1,000", far.read)
	}
}

// The reading stops when the confirmation's context ends (rule 7).
func TestMeasureStopsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, ok, err := Measure(ctx, bytes.NewReader(pngDeclaring(640, 480)), 5_000_000); ok || err == nil {
		t.Errorf("measured %v with an ended context, error %v", ok, err)
	}
}
