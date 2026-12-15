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
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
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
			if got == nil || got.DetailCode != "whiteboards.convert_too_many_parts" || got.Params["maximum"] != strconv.Itoa(domain.MaxZipEntries) {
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
const sceneHeap = 128 << 20

// perByte is what a reader may hold at once and allocate in all per byte it reads.
type perByte struct{ held, total uint64 }

// byRule is the rule's multiple.
var byRule = perByte{held: 4, total: 8}

// measure converts and answers what the conversion allocated in all, the most heap it kept at once
// above where it started, and its refusal. The collector runs each time the heap grows by a tenth
// and stops the world while it marks and sweeps, on one processor (alone), so that what it finds
// live is what the conversion keeps, at the same points in every run: a slice grown by more than a
// tenth of the heap is collected while its old array is still held. A sampled peak met such
// moments or not with the machine's load. The collector's trace counts in whole mebibytes.
func measure(t *testing.T, s repository.ConvertSource) (total, held uint64, refusal *shared.Error) {
	t.Helper()
	trace := os.Getenv(gcTrace)
	if trace == "" {
		t.Fatal("a measurement runs in a process of its own (alone)")
	}
	defer debug.SetGCPercent(debug.SetGCPercent(10))
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	converted, err := New().Convert(context.Background(), s)
	// The last collection holds what the conversion answers.
	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(converted)
	base, top, traced := collected(trace, before.NumGC, after.NumGC)
	if traced != nil {
		t.Fatal(traced)
	}
	if top > base {
		held = (top - base) << 20
	}
	return after.TotalAlloc - before.TotalAlloc, held, shared.AsError(err)
}

// gcTrace names, in a process started by alone, the file its standard error is written to.
const gcTrace = "BOARDFILE_GC_TRACE"

// live is a collection's line of the collector's trace (runtime, GODEBUG gctrace): its number, and
// the heap at its start, at its end and live, in mebibytes.
var live = regexp.MustCompile(`^gc (\d+) @.* \d+->\d+->(\d+) MB,`)

// collected answers, in mebibytes, the heap live at the collection first and the most live at the
// collections after it up to last. The runtime may still be writing the last line when the
// collection has returned, so the trace is read until it holds it.
func collected(trace string, first, last uint32) (base, top uint64, err error) {
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(time.Millisecond) {
		data, err := os.ReadFile(trace)
		if err != nil {
			return 0, 0, err
		}
		started, seen := false, false
		for line := range strings.Lines(string(data)) {
			match := live.FindStringSubmatch(line)
			if match == nil || !strings.HasSuffix(line, "\n") {
				continue
			}
			number, _ := strconv.ParseUint(match[1], 10, 32)
			mebibytes, _ := strconv.ParseUint(match[2], 10, 64)
			switch n := uint32(number); {
			case n == first:
				base, started = mebibytes, true
			case n > first && n <= last:
				top, seen = max(top, mebibytes), seen || n == last
			}
		}
		if started && seen {
			return base, top, nil
		}
	}
	return 0, 0, fmt.Errorf("collections %d to %d not traced in %s", first, last, trace)
}

// isolated names, in a process started by alone, the one test it is to run.
const isolated = "BOARDFILE_MEMORY_TEST"

// side bounds the processes alone runs at once to the processors, and to twelve. The tests that
// measure in such processes run in parallel with each other, after the tests that run alone, so
// that their processes share the processors.
var side = make(chan struct{}, min(12, runtime.GOMAXPROCS(0)))

// plainDir holds the test binary plain builds, removed when the tests end (TestMain).
var plainDir string

// plain answers the test binary a measurement runs in: this one when it is built as a server is,
// else this package's tests built so, once. The race detector and coverage counters change what
// a conversion allocates and slow it some twenty-five times (known-traps.md, "A memory test green
// without -race"); the server runs neither, and gate-unit builds with both.
var plain = sync.OnceValues(func() (string, error) {
	instrumented := testing.CoverMode() != ""
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "-race" && setting.Value == "true" {
				instrumented = true
			}
		}
	}
	if !instrumented {
		return os.Args[0], nil
	}
	dir, err := os.MkdirTemp("", "boardfile-memory-")
	if err != nil {
		return "", err
	}
	plainDir = dir
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	binary := filepath.Join(dir, "boardfile.test")
	build := exec.CommandContext(ctx, "go", "test", "-c", "-race=false", "-cover=false", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building the tests without instrumentation: %w\n%s", err, out)
	}
	return binary, nil
})

func TestMain(m *testing.M) {
	code := m.Run()
	if plainDir != "" {
		_ = os.RemoveAll(plainDir)
	}
	os.Exit(code)
}

// alone runs a test in a test process of its own, built as plain answers, and answers true in that
// process; in the one that started it, it judges the process's outcome and answers false. What a
// conversion allocates and holds is read from the process's own totals, so a measurement needs a
// process to itself. Its standard error is a file, where the collector traces each collection
// (measure).
func alone(t *testing.T) bool {
	t.Helper()
	if os.Getenv(isolated) == t.Name() {
		return true
	}
	t.Parallel()
	binary, err := plain()
	if err != nil {
		t.Fatal(err)
	}
	side <- struct{}{}
	defer func() { <-side }()
	path := strings.Split(t.Name(), "/")
	for i, name := range path {
		path[i] = "^" + regexp.QuoteMeta(name) + "$"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	trace, err := os.Create(filepath.Join(t.TempDir(), "stderr"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = trace.Close() }()
	var out bytes.Buffer
	run := exec.CommandContext(ctx, binary, "-test.run="+strings.Join(path, "/"), "-test.count=1", "-test.v")
	run.Stdout, run.Stderr = &out, trace
	// With a second processor the conversion runs on where marking ran out of work, and what it
	// allocates meanwhile counts as live: by run, with the machine's load.
	godebug := strings.Trim(os.Getenv("GODEBUG")+",gctrace=1,gcstoptheworld=2", ",")
	run.Env = append(os.Environ(), isolated+"="+t.Name(), gcTrace+"="+trace.Name(), "GODEBUG="+godebug, "GOMAXPROCS=1")
	err = run.Run()
	if err != nil || !bytes.Contains(out.Bytes(), []byte("--- PASS: "+t.Name())) {
		stderr, _ := os.ReadFile(trace.Name())
		var said strings.Builder
		for line := range strings.Lines(string(stderr)) {
			if !live.MatchString(line) {
				said.WriteString(line)
			}
		}
		t.Errorf("in a process of its own: %v\n%s%s", err, out.String(), said.String())
		return false
	}
	for line := range strings.Lines(out.String()) {
		if strings.Contains(line, " read: ") || strings.Contains(line, "--- PASS: "+t.Name()) {
			t.Log(strings.TrimSpace(line))
		}
	}
	return false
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

// TestEveryReaderStaysWithinItsMemory holds every reader of JSON, and of a document an archive or an
// SVG carries, to the memory above, measured as the peak heap and the allocation in all, over the
// shapes that grew one before: a list under a member name in another case or folded (`ſ` is an `s`
// to a case-insensitive decoder), a member given twice, objects each inside their own bounds and
// together past what a board stores. Each shape is read at two sizes, and what it takes beyond the
// smaller is held to the same multiple of the bytes beyond it, so that a reader growing per byte
// faster than the bound fails however much the fixed allowance leaves room at one size. The larger
// is four times the smaller, so that a buffer grown by doubling stands at the same share of each;
// where the larger would add fewer bytes read than the sizes differ by, as when a shape's fixed part
// is longer than the smaller size, the second read is that difference past the first.
// Sizes are compared by the bytes read, an archive's and what it yields together.
// Each shape is measured in a process of its own (alone).
func TestEveryReaderStaysWithinItsMemory(t *testing.T) {
	t.Parallel()
	for _, tc := range jsonShapes(t, domain.MaxDocumentYield-1<<20) {
		t.Run(tc.name, func(t *testing.T) {
			if !alone(t) {
				return
			}
			first, yields := tc.content(small)
			total, peak, read := holdsItsMemory(t, source(first), yields, tc.code, byRule)
			second, yields := tc.content(large)
			if len(second)+yields < int(read)+large-small {
				second, yields = tc.content(int(read) + large - small)
			}
			if bytes.Equal(first, second) {
				return
			}
			totalAfter, peakAfter, readAfter := holdsItsMemory(t, source(second), yields, tc.code, byRule)
			grownBy(t, "held at once", peak, peakAfter, readAfter-read, byRule.held)
			grownBy(t, "allocated in all", total, totalAfter, readAfter-read, byRule.total)
		})
	}
}

// shape is a JSON document that once grew a reader, as many bytes long as it is asked to be; yields
// is what an archive or a carried board yields of it.
type shape struct {
	name    string
	content func(size int) (content []byte, yields int)
	code    string
}

// jsonShapes are the hostile JSON documents, read natively, from a package, from an SVG, as XMind
// and through detection; large is the size of a picture of the most a document yields.
func jsonShapes(t *testing.T, large int) []shape {
	const native = `{"format":"hubtask.whiteboard","version":2,`
	list := func(key, member string) func(int) []byte {
		return func(size int) []byte { return many(native+`"`+key+`":[`, member, `]}`, size) }
	}
	inElement := func(kind, key, member string) func(int) []byte {
		return func(size int) []byte {
			return many(native+`"elements":[{"id":"a","kind":"`+kind+`","x":0,"y":0,"width":9,"height":9,"`+key+`":[`, member, `]}]}`, size)
		}
	}
	twice := func(first, second string) func(int) []byte {
		return func(size int) []byte { return many(native+`"`+first+`":[],"`+second+`":[`, `{}`, `]}`, size) }
	}
	topics := func(key string) func(int) []byte {
		return func(size int) []byte {
			return many(`[{"rootTopic":{"id":"r","title":"r","children":{"`+key+`":[`, `{}`, `]}}}]`, size)
		}
	}
	related := func(key string) func(int) []byte {
		return func(size int) []byte {
			return many(`[{"rootTopic":{"id":"r","title":"r"},"`+key+`":[`, `{}`, `]}]`, size)
		}
	}
	sized := func(head, member, tail string) func(int) []byte {
		return func(size int) []byte { return many(head, member, tail, size) }
	}
	// A head of n units, megabytes for a list at the totals, is built only when the shape is read:
	// what every shape held would raise the heap each measurement starts from.
	pastTotals := func(head, unit string, n int, member, tail string) func(int) []byte {
		return func(size int) []byte { return many(head+strings.Repeat(unit, n), member, tail, size) }
	}
	fixed := func(content func() []byte) func(int) []byte { return func(int) []byte { return content() } }
	tooMany, tooLarge, malformed := "whiteboards.convert_too_many_elements", "whiteboards.convert_too_large", "whiteboards.convert_file_malformed"
	const excalidraw = `{"type":"excalidraw",`
	const tldraw = `{"tldrawFileFormatVersion":1,"records":[{"typeName":"page","id":"page:a"},`
	const canvas = `{"nodes":[`
	documents := []struct {
		name    string
		content func(int) []byte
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
		{"a table's row of cells", sized(native+`"elements":[{"id":"a","kind":"TABLE","cells":[[`, `""`, `]]}]}`), malformed},
		{"a table's Cells", sized(native+`"elements":[{"id":"a","kind":"TABLE","Cells":[[`, `""`, `]]}]}`), malformed},
		{"a table's rows under cElls", inElement("TABLE", "cElls", `[""]`), malformed},
		{"an unknown member of numbers", inElement("STICKY", "zz", "0"), ""},
		{"an unknown member of lists", inElement("STICKY", "zz", "[[[]]]"), ""},
		// A number other than 0 is boxed by each token that reads it: an unknown member scanned at a time.
		{"unknown members of whole numbers", sized(native+`"elements":[{"id":"a","kind":"STICKY","x":0,"y":0,"width":9,"height":9,`, `"":1`, `}]}`), ""},
		{"unknown members of fractions", sized(native+`"elements":[{"id":"a","kind":"STICKY","x":0,"y":0,"width":9,"height":9,`, `"":-0.5`, `}]}`), ""},
		{"files", list("files", "{}"), "whiteboards.convert_too_many_files"},
		{"Files", list("Files", "{}"), ""},
		{"strokes each within their bounds", fixed(func() []byte { return atEveryBound(1200, "STROKE") }), tooLarge},
		{"tables each within their bounds", fixed(func() []byte { return atEveryBound(1000, "TABLE") }), tooLarge},
		{"strokes within the totals", fixed(func() []byte { return atEveryBound(mostNumbers/(2*domain.MaxStrokePoints), "STROKE") }), ""},
		{"tables within the totals", fixed(func() []byte { return atEveryBound(mostCells/(domain.MaxTableRows*domain.MaxTableCols), "TABLE") }), ""},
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
	alone := func(content func(int) []byte) func(int) ([]byte, int) {
		return func(size int) ([]byte, int) { return content(size), 0 }
	}
	var cases []shape
	for _, r := range readers {
		for _, d := range documents {
			cases = append(cases, shape{r.name + ": " + d.name, func(size int) ([]byte, int) {
				document := d.content(size)
				if !r.yielded {
					return r.wrap(document), 0
				}
				return r.wrap(document), len(document)
			}, d.code})
		}
	}
	xmind := func(name string, document func(int) []byte, code string) shape {
		return shape{"XMind: " + name, func(size int) ([]byte, int) {
			content := document(size)
			return zipOf(t, xmindContent, content), len(content)
		}, code}
	}
	cases = append(cases,
		shape{"native: 5,000 tables of 100 rows of 20 cells", alone(fixed(func() []byte { return atEveryBound(domain.MaxElements, "TABLE") })), tooLarge},
		shape{"native: a note's words of 8 MiB", alone(fixed(func() []byte {
			return []byte(native + `"elements":[{"id":"a","kind":"STICKY","x":0,"y":0,"width":9,"height":9,"text":"` + strings.Repeat("a ", 4<<20) + `"}]}`)
		})), ""},
		xmind("attached", topics("attached"), tooMany),
		xmind("Attached", topics("Attached"), ""),
		xmind("detached", topics("detached"), tooMany),
		xmind("relationships", related("relationships"), tooMany),
		xmind("Relationships", related("Relationships"), ""),
		xmind("sheets", sized(`[`, `{}`, `]`), tooMany),
		xmind("markers", sized(`[{"rootTopic":{"id":"r","title":"r","markers":[`, `{}`, `]}}]`), ""),
		xmind("notes", sized(`[{"rootTopic":{"id":"r","title":"r","notes":[`, `{}`, `]}}]`), ""),
		shape{"detected: a JSON whose unknown member comes first", alone(sized(`{"zz":[`, `[{}]`, `],"format":"x"}`)), ""},
		shape{"detected: a JSON whose unknown member comes first, just past a doubling", alone(pastDoubling(sized(`{"zz":[`, `[{}]`, `],"format":"x"}`))), ""},
		shape{"Excalidraw: elements of nothing", alone(sized(excalidraw+`"elements":[`, `{}`, `]}`)), ""},
		shape{"Excalidraw: Elements", alone(sized(excalidraw+`"Elements":[`, `{"type":"rectangle"}`, `]}`)), ""},
		shape{"Excalidraw: rectangles", alone(sized(excalidraw+`"elements":[`, `{"type":"rectangle"}`, `]}`)), tooMany},
		shape{"Excalidraw: labels", alone(sized(excalidraw+`"elements":[`, `{"type":"text","containerId":"x"}`, `]}`)), tooMany},
		shape{"Excalidraw: deleted rectangles", alone(sized(excalidraw+`"elements":[`, `{"type":"rectangle","isDeleted":true}`, `]}`)), ""},
		shape{"Excalidraw: a freedraw's points within the totals", alone(fixed(func() []byte {
			return []byte(excalidraw + `"elements":[{"type":"freedraw","points":[` + strings.Repeat("[1,1],", mostNumbers/2-1) + `[1,1]]}]}`)
		})), ""},
		shape{"Excalidraw: a freedraw's points past the totals", alone(pastTotals(excalidraw+`"elements":[{"type":"freedraw","points":[`,
			"[1,1],", mostNumbers/2, `[1,1]`, `]}]}`)), tooLarge},
		shape{"Excalidraw: a pair's members past the totals", alone(pastTotals(excalidraw+`"elements":[{"type":"freedraw","points":[[`,
			"1,", mostNumbers, `1`, `]]}]}`)), tooLarge},
		// An empty pair is a point all the same, so it costs the numbers of one.
		shape{"Excalidraw: a freedraw's empty pairs within the totals", alone(fixed(func() []byte {
			return []byte(excalidraw + `"elements":[{"type":"freedraw","points":[` + strings.Repeat("[],", mostNumbers/2-1) + `[]]}]}`)
		})), ""},
		shape{"Excalidraw: a freedraw's empty pairs past the totals", alone(pastTotals(excalidraw+`"elements":[{"type":"freedraw","points":[`,
			"[],", mostNumbers/2, `[]`, `]}]}`)), tooLarge},
		shape{"Excalidraw: freedraws of empty pairs", alone(pastTotals(excalidraw+`"elements":[`,
			`{"type":"freedraw","points":[`+strings.Repeat("[],", 999)+`[]]},`, mostNumbers/2000+1,
			`{"type":"freedraw","points":[[]]}`, `]}`)), tooLarge},
		shape{"Excalidraw: group names", alone(sized(excalidraw+`"elements":[{"type":"rectangle","groupIds":[`, `"g"`, `]}]}`)), ""},
		shape{"Excalidraw: a file's name given again", alone(sized(excalidraw+`"elements":[],"files":{`, `"f":{"dataURL":"x"}`, `}}`)), ""},
		shape{"Excalidraw: files", alone(numberedJSON(excalidraw+`"elements":[],"files":{`, `"f%d":{}`, `}}`)), "whiteboards.convert_too_many_files"},
		// One string of the largest size a carried document yields: the decoder's buffer grows by
		// doubling while it reads one value, so the shape is held to the bound at that size alone.
		shape{"tldraw: records of nothing", alone(sized(tldraw, `{}`, `]}`)), ""},
		shape{"tldraw: Records", alone(sized(`{"tldrawFileFormatVersion":1,"Records":[`, `{"typeName":"shape","type":"geo"}`, `]}`)), ""},
		shape{"tldraw: shapes", alone(sized(tldraw, `{"typeName":"shape","type":"geo"}`, `]}`)), tooMany},
		shape{"tldraw: cameras", alone(sized(tldraw, `{"typeName":"camera"}`, `]}`)), ""},
		shape{"tldraw: shapes of the wrong kinds", alone(sized(tldraw, `{"typeName":1,"x":"a","props":{"w":"b"}}`, `]}`)), ""},
		shape{"tldraw: a drawing's points past the totals", alone(pastTotals(tldraw+`{"typeName":"shape","type":"draw","props":{"segments":[{"points":[`,
			`{"x":1},`, mostNumbers/2, `{"x":1}`, `]}]}}]}`)), tooLarge},
		shape{"tldraw: a drawing's empty points within the totals", alone(fixed(func() []byte {
			return []byte(tldraw + `{"typeName":"shape","parentId":"page:a","type":"draw","props":{"segments":[{"points":[` +
				strings.Repeat("{},", mostNumbers/2-1) + `{}]}]}}]}`)
		})), ""},
		shape{"tldraw: a line's empty points by id within the totals", alone(fixed(func() []byte {
			return numberedJSON(tldraw+`{"typeName":"shape","parentId":"page:a","type":"line","props":{"points":{`, `"%d":{}`, `}}}]}`)(3 << 20)
		})), ""},
		shape{"tldraw: a line's points by id past the totals", alone(pastTotals(tldraw+`{"typeName":"shape","type":"line","props":{"points":{`,
			`"a":{"x":1},`, mostNumbers/2, `"a":{"x":1}`, `}}}]}`)), tooLarge},
		shape{"tldraw: rich text of many nodes", alone(sized(tldraw+`{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":{"type":"doc","content":[`,
			`{}`, `]}}}]}`)), ""},
		shape{"tldraw: rich text of many words", alone(sized(tldraw+`{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":{"type":"doc","content":[{"type":"paragraph","content":[`,
			`{"type":"text","text":"words"}`, `]}]}}}]}`)), ""},
		shape{"tldraw: marks", alone(sized(tldraw+`{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":{"type":"text","text":"a","marks":[`,
			`{"type":"bold"}`, `]}}}]}`)), ""},
		shape{"tldraw: notes of ordered lists of empty items", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			`{"type":"orderedList","attrs":{"start":999999999},"content":[`+strings.Repeat(`{},`, 16_100)+`{}]}}}`, `]}`)), ""},
		// The most items a note's list keeps: each costs childCost of richMost, so each note writes its
		// whole text of prefixes.
		shape{"tldraw: notes of ordered lists of the most empty items kept", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			`{"type":"orderedList","attrs":{"start":999999999},"content":[`+strings.Repeat(`{},`, richMost/childCost-1)+`{}]}}}`, `]}`)), ""},
		shape{"tldraw: notes of ordered lists of the most empty items kept, just past a doubling", alone(pastDoubling(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			`{"type":"orderedList","attrs":{"start":999999999},"content":[`+strings.Repeat(`{},`, richMost/childCost-1)+`{}]}}}`, `]}`))), ""},
		shape{"tldraw: notes of bullet lists of empty items", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			`{"type":"bulletList","content":[`+strings.Repeat(`{},`, 16_100)+`{}]}}}`, `]}`)), ""},
		shape{"tldraw: notes of empty rich text", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":{}}}`, `]}`)), tooMany},
		shape{"tldraw: notes of deep lists of long words", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			strings.Repeat(`{"type":"bulletList","content":[`, 29)+`{"type":"text","text":"`+strings.Repeat("ab", richMost)+`"}`+strings.Repeat(`]}`, 29)+`}}`, `]}`)), ""},
		shape{"tldraw: notes of deep lists of long words, members after content", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			strings.Repeat(`{"content":[`, 29)+`{"type":"text","text":"`+strings.Repeat("ab", richMost)+`"}`+strings.Repeat(`],"type":"orderedList"}`, 29)+`}}`, `]}`)), ""},
		shape{"tldraw: notes of marked texts", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			`{"type":"paragraph","content":[`+strings.Repeat(`{"type":"text","text":"a","marks":[{"type":"bold"},{"type":"italic"},{"type":"strike"}]},`, 2_000)+`{}]}}}`, `]}`)), ""},
		shape{"tldraw: notes of a long marked text", alone(sized(tldraw, `{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":`+
			`{"type":"text","text":"`+strings.Repeat("a", 60_000)+`","marks":[{"type":"bold"},{"type":"italic"},{"type":"strike"},{"type":"link","attrs":{"href":"https://a.example/"}}]}}}`, `]}`)), ""},
		shape{"tldraw: nested lists", alone(sized(tldraw+`{"typeName":"shape","parentId":"page:a","type":"note","props":{"richText":{"type":"doc","content":[`,
			strings.Repeat(`{"type":"bulletList","content":[`, 20)+`{"type":"text","text":"x"}`+strings.Repeat(`]}`, 20), `]}}}]}`)), ""},
		shape{"JSON Canvas: nodes of nothing", alone(sized(canvas, `{}`, `]}`)), ""},
		shape{"JSON Canvas: Nodes", alone(sized(`{"Nodes":[`, `{"type":"text"}`, `]}`)), ""},
		shape{"JSON Canvas: notes", alone(sized(canvas, `{"type":"text"}`, `]}`)), tooMany},
		shape{"JSON Canvas: files", alone(sized(canvas, `{"type":"file"}`, `]}`)), ""},
		shape{"JSON Canvas: files an edge names, read twice", alone(numberedJSON(`{"edges":[{"fromNode":"f1","toNode":"f2"}],"nodes":[`, `{"id":"f%d","type":"file"}`, `]}`)), ""},
		shape{"JSON Canvas: unknown nodes of distinct types", alone(numberedJSON(canvas, `{"type":"t%d"}`, `]}`)), ""},
		shape{"tldraw: bindings of distinct arrows", alone(numberedJSON(tldraw, `{"typeName":"binding","type":"arrow","fromId":"%d","props":{"terminal":"end"}}`, `]}`)), tooMany},
		shape{"tldraw: assets", alone(numberedJSON(tldraw, `{"typeName":"asset","id":"%d"}`, `]}`)), "whiteboards.convert_too_many_parts"},
		shape{"tldraw: pages", alone(numberedJSON(tldraw, `{"typeName":"page","id":"%d"}`, `]}`)), tooMany},
		shape{"JSON Canvas: edges", alone(sized(canvas+`],"edges":[`, `{}`, `]}`)), tooMany},
		shape{"JSON Canvas: a note's words", alone(sized(canvas+`{"type":"text","text":"`, `ab`, `"}]}`)), ""},
		shape{"tldraw: a picture of the most a document yields", alone(fixed(func() []byte {
			return []byte(tldraw + `{"typeName":"shape","parentId":"page:a","type":"image","props":{"assetId":"i"}},` +
				`{"typeName":"asset","id":"i","props":{"src":"data:image/png;base64,` + strings.Repeat("AAAA", large/4) + `"}}]}`)
		})), ""},
		shape{"Excalidraw: a picture of the most a document yields", alone(fixed(func() []byte {
			return []byte(excalidraw + `"elements":[{"id":"i","type":"image","fileId":"f"}],"files":{"f":{"dataURL":"data:image/png;base64,` +
				strings.Repeat("AAAA", large/4) + `"}}}`)
		})), ""},
	)
	return cases
}

// pastDoubling reads a shape just past the doubling above the size it is asked for (just past 2
// and 8 MiB), where a buffer grown by doubling is twice what it holds.
func pastDoubling(content func(int) []byte) func(int) []byte {
	return func(size int) []byte { return content(size/7*8 + 64<<10) }
}

// numberedJSON repeats a member with a number of its own, separated by commas, until the document
// is about size bytes long.
func numberedJSON(head, member, tail string) func(int) []byte {
	return func(size int) []byte {
		var out bytes.Buffer
		out.WriteString(head)
		for i := 0; out.Len() < size; i++ {
			if i > 0 {
				out.WriteByte(',')
			}
			fmt.Fprintf(&out, member, i)
		}
		out.WriteString(tail)
		return out.Bytes()
	}
}

// TestEveryXMLReaderStaysWithinItsMemory holds the readers of SVG, OPML and FreeMind to the memory
// above. A part of a document (an element, an attribute, a comment, an instruction, a section)
// costs the decoder more than the rule's multiple of its bytes however short it is, so what bounds
// that cost is MaxXMLParts: a shape whose parts grow with its size is read with the most parts the
// bounds let through and held to the rule there, and just past the bounds it is refused before it
// is read. A shape whose parts do not grow, one value of the whole size, is read at both sizes,
// and what it takes beyond is held to the rule's multiple of the bytes beyond. Each shape is
// measured in a process of its own (alone).
func TestEveryXMLReaderStaysWithinItsMemory(t *testing.T) {
	t.Parallel()
	for _, x := range xmlShapes() {
		t.Run(x.name, func(t *testing.T) {
			if !alone(t) {
				return
			}
			if most, past, grows := mostLetThrough(x.content); grows {
				holdsItsMemory(t, source(x.content(most)), 0, x.code, byRule)
				total, got := allocated(source(x.content(past)))
				if got == nil || got.DetailCode != "whiteboards.convert_too_many_parts" || total > 1<<20 {
					t.Errorf("at %d KiB answered %v after allocating %d KiB; want a refusal before it is read", past>>10, got, total>>10)
				}
				return
			}
			// Of the whole size: small is past the mebibyte a label is read to, so what cutting it takes
			// is paid at both sizes and does not count as growth.
			total, peak, read := holdsItsMemory(t, source(x.content(small)), 0, x.code, byRule)
			totalAfter, peakAfter, readAfter := holdsItsMemory(t, source(x.content(large)), 0, x.code, byRule)
			grownBy(t, "held at once", peak, peakAfter, readAfter-read, byRule.held)
			grownBy(t, "allocated in all", total, totalAfter, readAfter-read, byRule.total)
		})
	}
}

// D-05: a full board's own SVG, its drawing past the XML bounds (about 900,000 elements at 30 MiB),
// is converted within the rule: the board is decoded to its end and the drawing only scanned, so
// what the reader takes beyond the board grows with the drawing's bytes at most by the rule's
// multiple.
func TestAFullBoardsSvgStaysWithinItsMemory(t *testing.T) {
	if !alone(t) {
		return
	}
	notes := make([]string, domain.MaxElements)
	for i := range notes {
		notes[i] = fmt.Sprintf(`{"id":"n%d","kind":"STICKY","x":0,"y":0,"width":160,"height":160,"text":"%s"}`, i, strings.Repeat("w", 800))
	}
	board := `{"format":"hubtask.whiteboard","version":2,"elements":[` + strings.Join(notes, ",") + `]}`
	head := `<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard">` +
		base64.StdEncoding.EncodeToString([]byte(board)) + `</hubtask-board></metadata>`
	drawing := func(size int) []byte {
		var out bytes.Buffer
		out.WriteString(head)
		for out.Len() < size {
			out.WriteString(`<tspan x="1">some word</tspan> `)
		}
		out.WriteString(`</svg>`)
		return out.Bytes()
	}
	const most, middle = 30 << 20, 16 << 20
	if withinParts(drawing(middle), false) == nil {
		t.Fatal("the drawing passes the XML bounds; the case needs one past them")
	}
	total, peak, read := holdsItsMemory(t, source(drawing(middle)), len(board), "", byRule)
	totalAfter, peakAfter, readAfter := holdsItsMemory(t, source(drawing(most)), len(board), "", byRule)
	grownBy(t, "held at once", peak, peakAfter, readAfter-read, byRule.held)
	grownBy(t, "allocated in all", total, totalAfter, readAfter-read, byRule.total)
}

// largestLetThrough is past the size at which every shape whose parts grow passes the bounds
// (draw.io's named diagrams, at about 16 MiB, the last): a shape the bounds let through further,
// such as cells of a thousand-key style each, is read as one whose parts do not grow.
const largestLetThrough = 24 << 20

// mostLetThrough answers, to 16 KiB, the largest size of a shape the bounds let through and a size
// past them, and whether its parts grow with its size at all. They grow in step with it, so the
// search starts at the 16 KiB around where two smaller sizes point, and widens only if the bounds
// do not fall inside: each look reads the whole document.
func mostLetThrough(content func(int) []byte) (most, past int, grows bool) {
	const step = 256 << 10
	elements, parts := counted(content(step))
	moreElements, moreParts := counted(content(2 * step))
	if moreElements == elements && moreParts == parts {
		return 0, 0, false
	}
	beyond := 1 << 30
	if moreElements > elements {
		beyond = (domain.MaxXMLElements - moreElements) * step / (moreElements - elements)
	}
	if moreParts > parts {
		beyond = min(beyond, (domain.MaxXMLParts-moreParts)*step/(moreParts-parts))
	}
	guess := 2*step + beyond
	if guess > largestLetThrough {
		return 0, 0, false
	}
	low, high := guess-8<<10, guess+8<<10
	for low > 0 && withinParts(content(low), false) != nil {
		low /= 2
	}
	for withinParts(content(high), false) == nil {
		high *= 2
	}
	for high-low > 16<<10 {
		middle := (low + high) / 2
		if withinParts(content(middle), false) == nil {
			low = middle
		} else {
			high = middle
		}
	}
	return low, high, true
}

// counted answers the elements and parts withinParts counts of a document; of a board-first SVG
// only the board, since its drawing is only scanned (D-05).
func counted(data []byte) (elements, parts int) {
	if end := boardFirst(data); end > 0 {
		data = data[:end]
	}
	budget := newXMLBudget()
	_ = budget.take(data, false)
	return domain.MaxXMLElements - budget.elements, domain.MaxXMLParts - budget.parts
}

// small and large are the two sizes a shape is read at: the larger four times the smaller, so that
// a buffer grown by doubling stands at the same share of each, an eighth below a doubling. Just
// past a doubling such a buffer is twice what it holds: encoding/json's decoder holds a value it
// decodes whole, or a long string, in one, so that JSON Canvas files an edge names, read twice,
// allocated 9.42 bytes a byte just past 2 MiB (7.73 at 7 MiB) and a JSON Canvas note's words 8.94
// (5.57), past the rule's multiple. Shapes whose cost past a doubling is the reader's own are read
// there too (pastDoubling). At 1.75 MiB every shape reaches the count it is refused past and a
// label's cut at a mebibyte, and 5.25 MiB more read leave the one byte a byte grownBy allows more
// above what a measurement in whole mebibytes rounds at both sizes.
const small, large = 1792 << 10, 7168 << 10

// grownBy holds what a reader took more at the larger size to perByte times the bytes it read more,
// and one byte a byte more for what a measurement rounds: a reader two bytes a byte past the bound
// fails.
func grownBy(t *testing.T, what string, before, after, more uint64, perByte uint64) {
	t.Helper()
	if after > before && after-before > (perByte+1)*more {
		t.Errorf("%s %d KiB more for %d KiB more read; the bound is %d × the bytes", what, (after-before)>>10, more>>10, perByte)
	}
}

// xmlShape is an XML document that once grew a reader, as many bytes long as it is asked to be.
type xmlShape struct {
	name    string
	content func(size int) []byte
	code    string
}

// xmlShapes are the hostile XML documents, each read through detection: an SVG, the board one
// carries, OPML and FreeMind.
func xmlShapes() []xmlShape {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">`
	const board = svg + `<metadata><hubtask-board xmlns="urn:hubtask:whiteboard">`
	const opml = `<?xml version="1.0"?><opml version="2.0"><head><title>t</title></head><body>`
	const freemind = `<map version="1.0.1"><node TEXT="r">`
	const drawio, drawioEnd = `<mxfile><diagram><mxGraphModel><root>`, `</root></mxGraphModel></diagram></mxfile>`
	repeated := func(head, unit, tail string) func(int) []byte {
		return func(size int) []byte {
			var out bytes.Buffer
			out.WriteString(head)
			for out.Len() < size {
				out.WriteString(unit)
			}
			out.WriteString(tail)
			return out.Bytes()
		}
	}
	numbered := func(head, unit, tail string) func(int) []byte {
		return func(size int) []byte {
			var out bytes.Buffer
			out.WriteString(head)
			for i := 0; out.Len() < size; i++ {
				fmt.Fprintf(&out, unit, i)
			}
			out.WriteString(tail)
			return out.Bytes()
		}
	}
	whole := func(head, unit, tail string) func(int) []byte {
		return func(size int) []byte { return []byte(head + strings.Repeat(unit, size/len(unit)) + tail) }
	}
	thousand := strings.Repeat(` a=""`, domain.MaxXMLAttributes)
	var declarations strings.Builder
	for i := range domain.MaxXMLAttributes {
		fmt.Fprintf(&declarations, ` xmlns:p%d=""`, i)
	}
	var named strings.Builder
	for i := range domain.MaxXMLAttributes - 1 {
		fmt.Fprintf(&named, ` b%d=""`, i)
	}
	var keys strings.Builder
	for i := range 1500 {
		fmt.Fprintf(&keys, "k%d=;", i)
	}
	distinctKeys := keys.String()
	emptyBoard := base64.StdEncoding.EncodeToString([]byte(`{"format":"hubtask.whiteboard","version":2,"elements":[]}`))
	// A board naming an IMAGE the drawing does not provide, so that the drawing is scanned whole.
	imageBoard := board + base64.StdEncoding.EncodeToString([]byte(pictureBoard)) + "</hubtask-board></metadata>"
	malformed, tooMany := "whiteboards.convert_file_malformed", "whiteboards.convert_too_many_elements"
	return []xmlShape{
		{"SVG: text split by comments", repeated(svg, "x<!---->", "</svg>"), ""},
		{"SVG: text split by instructions", repeated(svg, "x<?a?>", "</svg>"), ""},
		{"SVG: character data sections", repeated(svg, "<![CDATA[x]]>", "</svg>"), ""},
		{"SVG: references", repeated(svg, "&lt;&#60;", "</svg>"), ""},
		{"SVG: elements of the most attributes", repeated(svg, "<g"+thousand+"/>", "</svg>"), ""},
		{"SVG: elements of twenty attributes", repeated(svg, "<g"+strings.Repeat(` a=""`, 20)+"/>", "</svg>"), ""},
		{"SVG: elements of the most namespace declarations", repeated(svg, "<g"+declarations.String()+"/>", "</svg>"), ""},
		{"SVG: an attribute's value of the whole size", whole(svg+`<g a="`, "v", `"/></svg>`), ""},
		{"SVG: a name of the whole size", whole(svg+`<g`, "v", `/></svg>`), ""},
		{"SVG: a text of the whole size", whole(svg, "v", `</svg>`), ""},
		{"SVG: a carried board split by comments", repeated(board, "e<!---->", "</hubtask-board></metadata></svg>"), malformed},
		{"SVG: a carried board and many images", numbered(board+emptyBoard+"</hubtask-board></metadata>", `<image data-hubtask-id="i%d" href="x"/>`, "</svg>"), ""},
		{"SVG: a carried board and one image of every attribute", repeated(imageBoard+"<image", ` a=""`, "/></svg>"), "whiteboards.convert_too_many_parts"},
		{"SVG: a carried board and empty images", repeated(imageBoard, "<image/>", "</svg>"), ""},
		{"SVG: a carried board and images of escaped ids", repeated(imageBoard, `<image data-hubtask-id="&#113;" href="&lt;"/>`, "</svg>"), ""},
		{"SVG: a drawing past the bounds, the board last", repeated(svg, "<tspan/>", `<metadata><hubtask-board xmlns="urn:hubtask:whiteboard">`+emptyBoard+"</hubtask-board></metadata></svg>"), ""},
		{"OPML: text split by comments", repeated(opml, "x<!---->", "</body></opml>"), malformed},
		{"OPML: a title split by comments", repeated(`<opml><head><title>`, "x<!---->", `</title></head><body><outline text="a"/></body></opml>`), ""},
		{"OPML: outlines of the most attributes", repeated(opml, `<outline text="a"`+thousand[5:]+`/>`, "</body></opml>"), ""},
		{"OPML: outlines of the most named attributes", repeated(opml, `<outline text="a"`+named.String()+`/>`, "</body></opml>"), ""},
		{"OPML: an outline's HTML of the whole size", whole(opml+`<outline text="&lt;b&gt;`, "x ", `"/></body></opml>`), ""},
		{"OPML: many outlines", repeated(opml, `<outline text="abcde"/>`, "</body></opml>"), tooMany},
		{"FreeMind: a node's text split by comments", repeated(freemind, "x<!---->", "</node></map>"), ""},
		{"FreeMind: nodes of the most attributes", repeated(freemind, `<node TEXT="a"`+thousand[5:]+`/>`, "</node></map>"), ""},
		{"FreeMind: a node's TEXT of the whole size", whole(freemind+`<node TEXT="`, "x ", `"/></node></map>`), ""},
		{"FreeMind: rich content of quotes", whole(freemind+`<richcontent TYPE="NODE"><html><body>`, `"`, `</body></html></richcontent></node></map>`), ""},
		{"FreeMind: rich content split by comments", repeated(freemind+`<richcontent TYPE="NODE"><html><body>`, "x<!---->", `</body></html></richcontent></node></map>`), ""},
		{"FreeMind: many icons", repeated(freemind, `<icon BUILTIN="xyzab"/>`, "</node></map>"), ""},
		{"draw.io: cells", repeated(drawio, `<mxCell vertex="1" parent="1"/>`, drawioEnd), tooMany},
		{"draw.io: cells of no kind", repeated(drawio, `<mxCell parent="0"/>`, drawioEnd), tooMany},
		{"draw.io: cells of the most attributes", repeated(drawio, `<mxCell`+thousand+`/>`, drawioEnd), ""},
		{"draw.io: objects of the most named attributes", repeated(drawio, `<object id="o"`+named.String()+`/>`, drawioEnd), ""},
		{"draw.io: a cell's HTML of the whole size", whole(drawio+`<mxCell vertex="1" parent="1" style="html=1" value="&lt;b&gt;`, "x ", `"/>`+drawioEnd), ""},
		{"draw.io: a style of the whole size", whole(drawio+`<mxCell vertex="1" parent="1" style="`, "a=b;", `"/>`+drawioEnd), ""},
		{"draw.io: a style of distinct keys", numbered(drawio+`<mxCell vertex="1" parent="1" style="`, `k%d=;`, `"/>`+drawioEnd), ""},
		{"draw.io: cells of styles of distinct keys", repeated(drawio, `<mxCell vertex="1" parent="1" style="`+distinctKeys+`"/>`, drawioEnd), ""},
		{"draw.io: an edge's points", whole(drawio+`<mxCell edge="1" parent="1"><mxGeometry><Array as="points">`, "<mxPoint/>", `</Array></mxGeometry></mxCell>`+drawioEnd), ""},
		{"draw.io: diagrams", repeated(`<mxfile>`, `<diagram/>`, `</mxfile>`), tooMany},
		{"draw.io: named diagrams", repeated(`<mxfile>`, `<diagram name="`+strings.Repeat("n", 64)+`"/>`, `</mxfile>`), tooMany},
		{"draw.io: diagrams of a model each", repeated(`<mxfile>`, `<diagram><mxGraphModel/></diagram>`, `</mxfile>`), tooMany},
		{"draw.io: a diagram's text of the whole size", whole(`<mxfile><diagram>`, "A", `</diagram></mxfile>`), malformed},
		{"a document type of the whole size", whole(`<!DOCTYPE svg [<!-- `, "v", ` -->]>`+svg+`</svg>`), "whiteboards.convert_file_unsafe"},
	}
}

// holdsItsMemory converts and holds the answer to code, "" for a conversion, and the memory to the
// bounds above of the bytes read: the source and what an archive or a carried board yields. It
// answers what it measured and the bytes read.
func holdsItsMemory(t *testing.T, s repository.ConvertSource, yields int, code string, bound perByte) (total, peak, read uint64) {
	t.Helper()
	total, peak, got := measure(t, s)
	if answered := ""; got != nil {
		answered = got.DetailCode
		if answered != code {
			t.Errorf("answered %v, want %q", got, code)
		}
	} else if code != "" {
		t.Errorf("converted, want %s", code)
	}
	read = uint64(len(s.Content) + yields)
	t.Logf("%d KiB read: peak %d KiB, %d KiB in all", read>>10, peak>>10, total>>10)
	if limit := bound.held*read + sceneHeap; peak > limit {
		t.Errorf("held %d MiB at once for %d KiB read; the bound is %d MiB", peak>>20, read>>10, limit>>20)
	}
	if limit := bound.total*read + 2*sceneHeap; total > limit {
		t.Errorf("allocated %d MiB in all for %d KiB read; the bound is %d MiB", total>>20, read>>10, limit>>20)
	}
	return total, peak, read
}
