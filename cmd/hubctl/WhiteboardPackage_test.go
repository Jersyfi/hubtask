// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var picture = []byte("\x89PNG\r\n\x1a\nthe picture's own bytes")

// packageStub answers the native export of a board naming one picture, the installation's limits,
// the picture's record and its bytes; it records the paths it was asked.
func packageStub(t *testing.T, limits string) (*installation, *[]string) {
	t.Helper()
	var asked []string
	stub := serve(t, func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, ":export"):
			_, _ = w.Write([]byte(`{"format":"hubtask.whiteboard","version":2,"title":"Retro / Woche 1","exported_at":"2026-12-02T10:00:00Z",
			  "elements":[{"id":"p1","kind":"IMAGE","x":0.123456789,"y":0,"width":64,"height":48,"media_id":"` + mediaID + `","future_member":7}],
			  "files":[{"media_id":"` + mediaID + `","name":"week.png","content_type":"image/png","byte_size":` + strconv.Itoa(len(picture)) + `}]}`))
		case r.URL.Path == APIPath+"/meta/capabilities":
			_, _ = w.Write([]byte(`{"limits":` + limits + `}`))
		case r.URL.Path == APIPath+mediaPath+"/"+mediaID:
			_, _ = w.Write([]byte(`{"id":"` + mediaID + `","status":"READY","usage":"ATTACHMENT","content_type":"image/png","size":` + strconv.Itoa(len(picture)) + `,"ref_count":1,
			  "created_at":"2026-12-02T10:00:00Z","created_by":"` + mediaID + `",
			  "download":{"method":"GET","url":"/api/v1/media/` + mediaID + `:content?token=down","expires_at":"2026-12-02T11:00:00Z"}}`))
		case strings.HasSuffix(r.URL.Path, ":content"):
			if r.Header.Get("Authorization") != "" {
				t.Error("the download address is called with a second credential")
			}
			_, _ = w.Write(picture)
		default:
			t.Errorf("unexpected call: %s %s", r.Method, r.URL)
		}
	})
	return stub, &asked
}

// specification.md §5.8: `whiteboard export --package` writes the board's native document with
// each file's path and hash, and the file's bytes under its hash - the package `whiteboard import`
// reads in another workspace.
func TestAWhiteboardIsExportedAsAPackage(t *testing.T) {
	stub, _ := packageStub(t, `{"max_package_entries":501,"max_package_bytes":134217728,"max_upload_bytes":67108864}`)
	out := filepath.Join(t.TempDir(), "board.whiteboard.zip")
	code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "", "whiteboard", "export", itemID, "--package", "--out", out)
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(picture)
	hash := hex.EncodeToString(sum[:])
	entries := map[string][]byte{}
	for _, file := range archive.File {
		reader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		entries[file.Name], _ = io.ReadAll(reader)
		if file.Name == "files/"+hash && file.Method != zip.Store {
			t.Error("a file is stored without compression")
		}
	}
	if len(entries) != 2 || !bytes.Equal(entries["files/"+hash], picture) {
		t.Fatalf("entries %v, want the board and the picture under its hash", len(entries))
	}
	var document map[string]any
	if err := json.Unmarshal(entries["hubtask-board.json"], &document); err != nil {
		t.Fatal(err)
	}
	files := document["files"].([]any)
	file := files[0].(map[string]any)
	if file["path"] != "files/"+hash || file["sha256"] != hash || file["name"] != "week.png" {
		t.Fatalf("files %v", files)
	}
	element := document["elements"].([]any)[0].(map[string]any)
	if element["x"] != 0.123456789 || element["future_member"] != 7.0 || document["title"] != "Retro / Woche 1" {
		t.Fatalf("the document is not the export as answered: %v", document)
	}
}

// A package the installation could not read back is refused before any file is read, and no file
// is written.
func TestAPackageTheInstallationCouldNotReadBackIsNotWritten(t *testing.T) {
	stub, asked := packageStub(t, `{"max_package_entries":1}`)
	out := filepath.Join(t.TempDir(), "board.whiteboard.zip")
	code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "", "whiteboard", "export", itemID, "--package", "--out", out)
	if code == exitOK || !strings.Contains(errOut, "at most 1") {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	for _, path := range *asked {
		if strings.Contains(path, mediaPath) {
			t.Errorf("a file was read: %s", path)
		}
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("a package was written")
	}
}

// The file name is the board's title, its letters and digits.
func TestAPackageIsNamedAfterItsBoard(t *testing.T) {
	for title, want := range map[string]string{"Retro / Woche 1": "Retro-Woche-1", "  ": "whiteboard", "Grün!": "Grün"} {
		if got := boardFileName(title); got != want {
			t.Errorf("%q: %q, want %q", title, got, want)
		}
	}
}

// Without --package the command is the generated one: it prints the native document.
func TestAWhiteboardExportWithoutPackageIsTheDocument(t *testing.T) {
	stub, asked := packageStub(t, `{}`)
	code, out, errOut := invokeAgainst(t, stub, signedIn(stub), "", "--json", "whiteboard", "export", itemID, "--frame", "f1")
	if code != exitOK || !strings.Contains(out, "future_member") || !strings.Contains(stub.body, `"frame":"f1"`) {
		t.Fatalf("exit %d: %s %s, asked %v", code, out, errOut, *asked)
	}
	if len(*asked) != 1 {
		t.Errorf("asked %v, want the export alone", *asked)
	}
}
