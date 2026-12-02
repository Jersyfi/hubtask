// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package boardfile

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"runtime"
	"strconv"
	"strings"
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

func zipOf(t *testing.T, name string, data []byte) []byte {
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

// jsonAllocation is how many times the bytes read a JSON reader may allocate before it answers:
// the source, what it yields, the token walk and the decoded objects within their bounds.
const jsonAllocation = 12

// TestAHostileDocumentIsRefusedBeforeItGrows holds every JSON reader to allocating a small multiple
// of the bytes it reads - the source and what it yields - however many empty members a document
// lists past a bound.
func TestAHostileDocumentIsRefusedBeforeItGrows(t *testing.T) {
	const size = 1 << 20
	empties := func(version string) []byte {
		return many(`{"format":"hubtask.whiteboard","version":`+version+`,"elements":[`, `{}`, `]}`, size)
	}
	nativeFile := func(member, list string) []byte {
		return many(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"a","kind":"`+member+`","`+list+`":[`, `[]`, `]}]}`, size)
	}
	topics := many(`[{"rootTopic":{"title":"r","children":{"attached":[`, `{}`, `]}}}]`, size)
	markers := many(`[{"rootTopic":{"title":"r","markers":[`, `{}`, `]}}]`, size)
	carried := func(board []byte) []byte {
		return []byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata><hubtask-board xmlns="urn:hubtask:whiteboard">` +
			base64.StdEncoding.EncodeToString(board) + `</hubtask-board></metadata></svg>`)
	}
	for _, tc := range []struct {
		name    string
		content []byte
		yields  int
		code    string
	}{
		{"native version 1", empties("1"), 0, "whiteboards.convert_too_many_elements"},
		{"native version 2", empties("2"), 0, "whiteboards.convert_too_many_elements"},
		{"a table's rows", nativeFile("TABLE", "cells"), 0, "whiteboards.convert_file_malformed"},
		{"a stroke's points", many(`{"format":"hubtask.whiteboard","version":2,"elements":[{"id":"a","kind":"STROKE","points":[`, `0`, `]}]}`, size), 0, "whiteboards.convert_file_malformed"},
		{"a package's files", many(`{"format":"hubtask.whiteboard","version":2,"elements":[],"files":[`, `{}`, `]}`, size), 0, "whiteboards.convert_too_many_files"},
		{"the package", zipOf(t, packageBoard, empties("2")), size, "whiteboards.convert_too_many_elements"},
		{"the SVG's carried board", carried(empties("2")), size, "whiteboards.convert_too_many_elements"},
		{"XMind's topics", zipOf(t, xmindContent, topics), size, "whiteboards.convert_too_many_elements"},
		{"XMind's markers", zipOf(t, xmindContent, markers), size, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			read := len(tc.content) + tc.yields
			total, got := allocated(source(tc.content))
			if code := ""; got != nil {
				code = got.DetailCode
				if code != tc.code {
					t.Fatalf("answered %v, want %s", got, tc.code)
				}
			} else if tc.code != "" {
				t.Fatalf("converted, want %s", tc.code)
			}
			t.Logf("allocated %.1f times the %d KiB read", float64(total)/float64(read), read>>10)
			if limit := uint64(jsonAllocation * read); total > limit {
				t.Fatalf("allocated %d MiB for %d KiB read; the bound is %d times, %d MiB",
					total>>20, read>>10, jsonAllocation, limit>>20)
			}
		})
	}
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

// textAllocation is how many times its size a text may allocate while it is recognised and read:
// about the source once as a string, once as words cleaned, and what the board keeps (§6.5).
const textAllocation = 3

// TestATextIsReadWithinThreeTimesItsSize holds the text formats, recognised from their content, to
// allocating at most three times the source's size, whether they convert or are refused.
func TestATextIsReadWithinThreeTimesItsSize(t *testing.T) {
	const size = 32 << 20
	lines := func(head, line string) []byte {
		var out bytes.Buffer
		out.WriteString(head)
		for out.Len() < size {
			out.WriteString(line)
		}
		return out.Bytes()
	}
	for _, tc := range []struct {
		name    string
		content []byte
		code    string
	}{
		{"one line", bytes.Repeat([]byte("ab "), size/3), ""},
		{"one line of wide characters", bytes.Repeat([]byte("é "), size/3), ""},
		{"one line of commas", bytes.Repeat([]byte("a, b "), size/5), ""},
		{"a line a note", lines("", "ab cd\n"), "whiteboards.convert_too_many_elements"},
		{"lines ended CR LF", lines("", "ab cd\r\n"), "whiteboards.convert_too_many_elements"},
		{"an item of many lines", lines("- item\n", "continuation\n"), ""},
		{"values", lines("", "a,b\n"), "whiteboards.convert_table_too_large"},
		{"tab-separated values", lines("", "a\tb\n"), "whiteboards.convert_table_too_large"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			total, got := allocated(source(tc.content))
			if code := ""; got != nil {
				code = got.DetailCode
				if code != tc.code {
					t.Fatalf("answered %v, want %s", got, tc.code)
				}
			} else if tc.code != "" {
				t.Fatalf("converted, want %s", tc.code)
			}
			t.Logf("allocated %.2f times the %d MiB read", float64(total)/float64(len(tc.content)), len(tc.content)>>20)
			if limit := uint64(textAllocation * len(tc.content)); total > limit {
				t.Fatalf("allocated %d MiB for %d MiB; the bound is %d times", total>>20, len(tc.content)>>20, textAllocation)
			}
		})
	}
}

// TestAnArchiveOfTooManyEntriesIsRefusedBeforeItsDirectoryIsRead: the entries are counted from the
// directory's headers where they stand, whatever the archive's end claims, and zip64's too.
func TestAnArchiveOfTooManyEntriesIsRefusedBeforeItsDirectoryIsRead(t *testing.T) {
	entries := func(n int) []byte {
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
	claimingOne := entries(domain.MaxZipEntries + 1)
	end := bytes.LastIndex(claimingOne, []byte("PK\x05\x06"))
	claimingOne[end+8], claimingOne[end+9], claimingOne[end+10], claimingOne[end+11] = 1, 0, 1, 0
	for _, tc := range []struct {
		name    string
		content []byte
	}{
		{"many", entries(200_000)},
		{"an end claiming one", claimingOne},
		{"zip64", entries(1<<16 + 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			total, got := allocated(source(tc.content))
			if got == nil || got.DetailCode != "whiteboards.convert_too_large" || got.Params["maximum"] != strconv.Itoa(domain.MaxZipEntries) {
				t.Fatalf("answered %v", got)
			}
			if limit := uint64(1 << 20); total > limit {
				t.Fatalf("allocated %d KiB for %d KiB; the bound is %d KiB", total>>10, len(tc.content)>>10, limit>>10)
			}
		})
	}
}
