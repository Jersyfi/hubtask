// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/shared/concurrency"
)

// allocated answers the bytes a conversion allocated in all, and its refusal.
func allocated(s repository.ConvertSource) (uint64, *shared.Error) {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	_, err := New().Convert(context.Background(), s)
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc, shared.AsError(err)
}

// many repeats a member until the document is about size bytes long.
func many(head, member, tail string, size int) []byte {
	var out bytes.Buffer
	out.WriteString(head)
	for out.Len() < size {
		out.WriteString(member)
		out.WriteByte(',')
	}
	out.WriteString(member)
	out.WriteString(tail)
	return out.Bytes()
}

func zipOf(t testing.TB, name string, data []byte) []byte {
	t.Helper()
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	entry, _ := writer.Create(name)
	_, _ = entry.Write(data)
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// TestAnItemOfManyLinesIsReadInLinearTime: each line of text under an item joins its words; eight
// MiB of such lines are read within a second a MiB, well inside the conversion's deadline.
func TestAnItemOfManyLinesIsReadInLinearTime(t *testing.T) {
	const size = 8 << 20
	var text bytes.Buffer
	text.WriteString("- item\n")
	for text.Len() < size {
		text.WriteString("continuation\n")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	start := time.Now()
	converted, err := New().Convert(ctx, source(text.Bytes()))
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("after %v: %v", elapsed, err)
	}
	if limit := time.Duration(size>>20) * time.Second; elapsed > limit {
		t.Fatalf("read in %v; the bound is %v", elapsed, limit)
	}
	if len(converted.Scene.Elements) != 1 || converted.Report.Count(domain.ReportTextShortened) != 1 ||
		!strings.HasPrefix(converted.Scene.Elements[0].Text, "item continuation continuation") {
		t.Fatalf("one node of shortened words: %d objects, report %+v", len(converted.Scene.Elements), converted.Report.LeftOut())
	}
}

// stored is an archive of n empty stored entries.
func stored(t *testing.T, n int) []byte {
	t.Helper()
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for i := range n {
		if _, err := writer.CreateRaw(&zip.FileHeader{Name: strconv.Itoa(i), Method: zip.Store}); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// endless is an archive of n entries whose only end is a plain record claiming n modulo 65,536
// entries in a directory of no bytes, at the offset where the directory stands: archive/zip takes
// the base the record implies, finds a header at the offset from the start, and reads from there.
func endless(t *testing.T, n int) []byte {
	t.Helper()
	data := stored(t, n)
	var offset uint64
	if record := bytes.LastIndex(data, zip64End); record >= 0 {
		offset = binary.LittleEndian.Uint64(data[record+48:])
		data = data[:record]
	} else {
		end := bytes.LastIndex(data, directoryEnd)
		offset = uint64(binary.LittleEndian.Uint32(data[end+16:]))
		data = data[:end]
	}
	end := make([]byte, directoryEndSize)
	copy(end, directoryEnd)
	binary.LittleEndian.PutUint16(end[8:], uint16(n))
	binary.LittleEndian.PutUint16(end[10:], uint16(n))
	binary.LittleEndian.PutUint32(end[16:], uint32(offset))
	return append(data, end...)
}

// TestAnArchiveOfTooManyEntriesIsRefusedBeforeItsDirectoryIsRead: the entries are counted where
// archive/zip reads them, whatever the archive's end claims and wherever it says the directory
// stands, zip64's too; an honest archive behind a stub of its own is read.
func TestAnArchiveOfTooManyEntriesIsRefusedBeforeItsDirectoryIsRead(t *testing.T) {
	claimingOne := stored(t, domain.MaxZipEntries+1)
	end := bytes.LastIndex(claimingOne, directoryEnd)
	claimingOne[end+8], claimingOne[end+9], claimingOne[end+10], claimingOne[end+11] = 1, 0, 1, 0
	sizeless := stored(t, domain.MaxZipEntries+1)
	end = bytes.LastIndex(sizeless, directoryEnd)
	binary.LittleEndian.PutUint32(sizeless[end+12:], 0)
	for _, tc := range []struct {
		name    string
		content []byte
	}{
		{"many", stored(t, 200_000)},
		{"an end claiming one", claimingOne},
		{"zip64", stored(t, 1<<16+1)},
		{"an end naming a directory of no bytes", sizeless},
		{"an end of no zip64 claiming the count modulo 65,536", endless(t, 200_000)},
		{"an end claiming the count modulo 65,536 of a few more than the bound", endless(t, domain.MaxZipEntries+5)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if read, err := zip.NewReader(bytes.NewReader(tc.content), int64(len(tc.content))); err == nil && len(read.File) <= domain.MaxZipEntries {
				t.Fatalf("archive/zip reads %d entries; the case needs more than the bound", len(read.File))
			}
			total, got := allocated(source(tc.content))
			if got == nil || got.DetailCode != "whiteboards.convert_too_large" || got.Params["maximum"] != strconv.Itoa(domain.MaxZipEntries) {
				t.Fatalf("answered %v", got)
			}
			if limit := uint64(1 << 20); total > limit {
				t.Fatalf("allocated %d KiB for %d KiB; the bound is %d KiB", total>>10, len(tc.content)>>10, limit>>10)
			}
		})
	}
	t.Run("an honest archive behind a stub", func(t *testing.T) {
		board := zipOf(t, packageBoard, []byte(`{"format":"hubtask.whiteboard","version":2,"elements":[]}`))
		named := source(append(bytes.Repeat([]byte{0x90}, 4096), board...))
		named.Format = domain.FormatNativePackage
		if _, err := New().Convert(context.Background(), named); err != nil {
			t.Fatalf("refused %v", err)
		}
	})
}

// The memory a conversion may take, §6.5's reasoning made a number: per byte read (the source and
// what an archive or a carried board yields) the source, a reader's buffer, a copy and the words it
// yields; and the structures of the fullest board the document's totals let through, read and
// judged (sceneHeap: 699 full tables or 1,048 full strokes measured 80-95 MiB). At the largest
// upload, 64 MiB, the peak is at most 4 × 64 + 128 = 384 MiB, the figure §6.5 grants the worst
// conversion: with one at a time, a 1 GiB server (`mem_limit: 1g`) keeps the rest. What a
// conversion allocates in all is held to a multiple too, so that a collection is not what keeps
// the peak down.
const (
	peakPerByte  = 4
	totalPerByte = 8
	sceneHeap    = 128 << 20
)

// measure converts and answers what the conversion allocated in all, the most heap it held at
// once above where it started, sampled every millisecond, and its refusal.
func measure(s repository.ConvertSource) (total, peak uint64, refusal *shared.Error) {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var highest atomic.Uint64
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	concurrency.Go(ctx, "memory-sampler", func(ctx context.Context) {
		defer close(done)
		var m runtime.MemStats
		for {
			runtime.ReadMemStats(&m)
			highest.Store(max(highest.Load(), m.HeapInuse))
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Millisecond):
			}
		}
	})
	_, err := New().Convert(context.Background(), s)
	stop()
	<-done
	runtime.ReadMemStats(&after)
	if top := max(highest.Load(), after.HeapInuse); top > before.HeapInuse {
		peak = top - before.HeapInuse
	}
	return after.TotalAlloc - before.TotalAlloc, peak, shared.AsError(err)
}

// carried wraps a native document as the board an SVG of the whiteboard carries.
func carried(board []byte) []byte {
	return []byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard">` +
		base64.StdEncoding.EncodeToString(board) + `</hubtask-board></metadata></svg>`)
}

// atEveryBound is a native document of n objects, each at its own bounds and every total passed:
// a table's 100 rows of 20 cells and 20 widths, or a stroke's 1,000 points.
func atEveryBound(n int, kind string) []byte {
	var member string
	switch kind {
	case "TABLE":
		row := "[" + strings.Repeat(`"",`, domain.MaxTableCols-1) + `""]`
		widths := "[" + strings.Repeat("160,", domain.MaxTableCols-1) + "160]"
		member = `"x":0,"y":0,"width":3200,"height":4000,"rows":100,"cols":20,"cells":[` +
			strings.Repeat(row+",", domain.MaxTableRows-1) + row + `],"col_widths":` + widths
	default:
		member = `"x":0,"y":0,"width":10,"height":10,"points":[` + strings.Repeat("1,", 2*domain.MaxStrokePoints-1) + "1]"
	}
	var out bytes.Buffer
	out.WriteString(`{"format":"hubtask.whiteboard","version":2,"elements":[`)
	for i := range n {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, `{"id":"e%d","kind":"%s",%s}`, i, kind, member)
	}
	out.WriteString(`]}`)
	return out.Bytes()
}

// TestEveryReaderStaysWithinItsMemory holds every JSON reader to the memory above, measured as the
// peak heap and the allocation in all, over the shapes that grew one before: a list under a member
// name in another case or folded (`ſ` is an `s` to a case-insensitive decoder), a member given
// twice, objects each inside their own bounds and together past what a board stores.
func TestEveryReaderStaysWithinItsMemory(t *testing.T) {
	const size = 2 << 20
	const native = `{"format":"hubtask.whiteboard","version":2,`
	list := func(key, member string) []byte { return many(native+`"`+key+`":[`, member, `]}`, size) }
	inElement := func(kind, key, member string) []byte {
		return many(native+`"elements":[{"id":"a","kind":"`+kind+`","x":0,"y":0,"width":9,"height":9,"`+key+`":[`, member, `]}]}`, size)
	}
	twice := func(first, second string) []byte {
		return many(native+`"`+first+`":[],"`+second+`":[`, `{}`, `]}`, size)
	}
	topics := func(key string) []byte {
		return many(`[{"rootTopic":{"id":"r","title":"r","children":{"`+key+`":[`, `{}`, `]}}}]`, size)
	}
	related := func(key string) []byte {
		return many(`[{"rootTopic":{"id":"r","title":"r"},"`+key+`":[`, `{}`, `]}]`, size)
	}
	tooMany, tooLarge, malformed := "whiteboards.convert_too_many_elements", "whiteboards.convert_too_large", "whiteboards.convert_file_malformed"
	type shape struct {
		name    string
		content []byte
		yields  int
		code    string
	}
	documents := []struct {
		name    string
		content []byte
		code    string
	}{
		{"elements", list("elements", "{}"), tooMany},
		{"Elements", list("Elements", "{}"), ""},
		{"ELEMENTS", list("ELEMENTS", "{}"), ""},
		{"elementſ", list("elementſ", "{}"), ""},
		{"elements twice", twice("elements", "elements"), ""},
		{"elements then Elements", twice("elements", "Elements"), ""},
		{"a stroke's points", inElement("STROKE", "points", "0"), malformed},
		{"a stroke's Points", inElement("STROKE", "Points", "0"), malformed},
		{"a table's row of cells", many(native+`"elements":[{"id":"a","kind":"TABLE","cells":[[`, `""`, `]]}]}`, size), malformed},
		{"a table's Cells", many(native+`"elements":[{"id":"a","kind":"TABLE","Cells":[[`, `""`, `]]}]}`, size), malformed},
		{"a table's rows under cElls", inElement("TABLE", "cElls", `[""]`), malformed},
		{"an unknown member of numbers", inElement("STICKY", "zz", "0"), ""},
		{"an unknown member of lists", inElement("STICKY", "zz", "[[[]]]"), ""},
		{"files", list("files", "{}"), "whiteboards.convert_too_many_files"},
		{"Files", list("Files", "{}"), ""},
		{"strokes each within their bounds", atEveryBound(1200, "STROKE"), tooLarge},
		{"tables each within their bounds", atEveryBound(1000, "TABLE"), tooLarge},
		{"strokes within the totals", atEveryBound(mostNumbers/(2*domain.MaxStrokePoints), "STROKE"), ""},
		{"tables within the totals", atEveryBound(mostCells/(domain.MaxTableRows*domain.MaxTableCols), "TABLE"), ""},
	}
	type reader struct {
		name    string
		wrap    func([]byte) []byte
		yielded bool
	}
	readers := []reader{
		{"native", func(b []byte) []byte { return b }, false},
		{"package", func(b []byte) []byte { return zipOf(t, packageBoard, b) }, true},
		{"SVG", carried, true},
	}
	var cases []shape
	for _, r := range readers {
		for _, d := range documents {
			yields := 0
			if r.yielded {
				yields = len(d.content)
			}
			cases = append(cases, shape{r.name + ": " + d.name, r.wrap(d.content), yields, d.code})
		}
	}
	xmind := func(name string, document []byte, code string) shape {
		return shape{"XMind: " + name, zipOf(t, xmindContent, document), len(document), code}
	}
	cases = append(cases,
		shape{"native: 5,000 tables of 100 rows of 20 cells", atEveryBound(domain.MaxElements, "TABLE"), 0, tooLarge},
		shape{"native: a note's words of 8 MiB", []byte(native + `"elements":[{"id":"a","kind":"STICKY","x":0,"y":0,"width":9,"height":9,"text":"` + strings.Repeat("a ", 4<<20) + `"}]}`), 0, ""},
		xmind("attached", topics("attached"), tooMany),
		xmind("Attached", topics("Attached"), ""),
		xmind("detached", topics("detached"), tooMany),
		xmind("relationships", related("relationships"), tooMany),
		xmind("Relationships", related("Relationships"), ""),
		xmind("sheets", many(`[`, `{}`, `]`, size), tooMany),
		xmind("markers", many(`[{"rootTopic":{"id":"r","title":"r","markers":[`, `{}`, `]}}]`, size), ""),
		xmind("notes", many(`[{"rootTopic":{"id":"r","title":"r","notes":[`, `{}`, `]}}]`, size), ""),
		shape{"detected: a JSON whose unknown member comes first", many(`{"zz":[`, `[{}]`, `],"format":"x"}`, size), 0, ""},
	)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { holdsItsMemory(t, source(tc.content), tc.yields, tc.code) })
	}
}

// holdsItsMemory converts and holds the answer to code, "" for a conversion, and the memory to the
// bounds above of the bytes read: the source and what an archive or a carried board yields.
func holdsItsMemory(t *testing.T, s repository.ConvertSource, yields int, code string) {
	t.Helper()
	total, peak, got := measure(s)
	if answered := ""; got != nil {
		answered = got.DetailCode
		if answered != code {
			t.Errorf("answered %v, want %q", got, code)
		}
	} else if code != "" {
		t.Errorf("converted, want %s", code)
	}
	read := uint64(len(s.Content) + yields)
	t.Logf("%d KiB read: peak %d MiB, %d MiB in all", read>>10, peak>>20, total>>20)
	if limit := peakPerByte*read + sceneHeap; peak > limit {
		t.Errorf("held %d MiB at once for %d KiB read; the bound is %d MiB", peak>>20, read>>10, limit>>20)
	}
	if limit := totalPerByte*read + 2*sceneHeap; total > limit {
		t.Errorf("allocated %d MiB in all for %d KiB read; the bound is %d MiB", total>>20, read>>10, limit>>20)
	}
}
