// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"testing/iotest"
)

// TestReadUpToReadsWhatIoReadAllReads holds readUpTo to io.ReadAll up to its limit, a byte at a
// time and across its chunks, and to the refusal one byte past it and the reader's own failure.
func TestReadUpToReadsWhatIoReadAllReads(t *testing.T) {
	const limit = 5000
	for _, size := range []int{0, 1, 511, 512, 513, 1280, limit} {
		data := bytes.Repeat([]byte("abcdefg"), size/7+1)[:size]
		for _, r := range []io.Reader{bytes.NewReader(data), iotest.OneByteReader(bytes.NewReader(data)), iotest.DataErrReader(bytes.NewReader(data))} {
			got, err := readUpTo(r, limit)
			if err != nil || !bytes.Equal(got, data) {
				t.Fatalf("%d bytes: read %d bytes, %v", size, len(got), err)
			}
		}
	}
	if _, err := readUpTo(bytes.NewReader(make([]byte, limit+1)), limit); !tooLarge(err) {
		t.Fatalf("a byte past the limit: %v", err)
	}
	broken := errors.New("broken")
	if _, err := readUpTo(io.MultiReader(bytes.NewReader(make([]byte, 900)), iotest.ErrReader(broken)), limit); !errors.Is(err, broken) {
		t.Fatalf("a failing reader: %v", err)
	}
	if _, err := readUpTo(iotest.ErrReader(io.ErrUnexpectedEOF), limit); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("a truncated stream: %v", err)
	}
}
