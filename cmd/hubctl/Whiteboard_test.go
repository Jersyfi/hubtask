// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const convertedAnswer = `{"format":"OPML","title":"Reading list","width":220,"height":56,"files":[],
 "elements":[{"id":"cv1","kind":"SHAPE","x":0.123456789,"y":0,"width":220,"height":56,"text":"Books","shape":"ROUNDED","future_member":7}],
 "counts":[{"kind":"SHAPE","count":1}],
 "report":{"approximated":[{"code":"rich_text_plain","count":1}],"left_out":[{"code":"data_left_out","count":2,"sources":["_status"]}]}}`

// UC-CNV-11 check 9, hubctl: `whiteboard import` uploads the file as an import, converts it, makes
// a board of exactly the objects answered, titled by the file's own title, and prints the report.
func TestImportingAWhiteboardUploadsConvertsAndMakesTheBoard(t *testing.T) {
	var convert, create map[string]any
	var stub *installation
	stub = serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == APIPath+mediaPath:
			var staged map[string]any
			_ = json.Unmarshal([]byte(stub.body), &staged)
			if staged["usage"] != "IMPORT" {
				t.Errorf("staged as %v", staged["usage"])
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"` + mediaID + `","status":"PENDING","usage":"IMPORT","content_type":"text/xml","size":5,"ref_count":0,
			  "created_at":"2026-08-25T10:00:00Z","created_by":"` + mediaID + `",
			  "upload":{"method":"PUT","url":"/api/v1/media/` + mediaID + `:content?token=abc","expires_at":"2026-08-25T11:00:00Z"}}`))
		case r.Method == http.MethodPut:
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(r.URL.Path, ":confirm"):
			_, _ = w.Write([]byte(`{}`))
		case strings.HasSuffix(r.URL.Path, "/whiteboards:convert"):
			_ = json.Unmarshal([]byte(stub.body), &convert)
			_, _ = w.Write([]byte(convertedAnswer))
		case strings.HasSuffix(r.URL.Path, "/whiteboards"):
			_ = json.Unmarshal([]byte(stub.body), &create)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"` + mediaID + `","hub_id":"` + itemID + `","title":"Reading list","element_count":1,"version":1,
			  "created_by":"` + mediaID + `","created_at":"2026-08-25T10:00:00Z","updated_by":"` + mediaID + `","updated_at":"2026-08-25T10:00:00Z",
			  "trashed_at":null,"elements":[],"writable":true,"scene_version":2,"scene_bytes":10,"file_count":0}`))
		default:
			t.Errorf("unexpected call: %s %s", r.Method, r.URL)
		}
	})
	file := filepath.Join(t.TempDir(), "reading.opml")
	if err := os.WriteFile(file, []byte("<opml/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := invokeAgainst(t, stub, signedIn(stub), "", "whiteboard", "import", file, "--hub", itemID, "--values-as", "note_per_row", "--no-head-row")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if convert["media_id"] != mediaID || convert["values_as"] != "NOTE_PER_ROW" || convert["head_row"] != false {
		t.Fatalf("convert %v", convert)
	}
	elements, _ := create["elements"].([]any)
	first, _ := elements[0].(map[string]any)
	if create["title"] != "Reading list" || create["scene_version"] != 2.0 || first["x"] != 0.123456789 || first["future_member"] != 7.0 {
		t.Fatalf("the board is made of what was answered: %v", create)
	}
	for _, want := range []string{"Reading list", "SHAPE", "rich_text_plain", "data_left_out", "left out"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output does not say %q: %s", want, out)
		}
	}
}

// D-03: an upload the installation's scanner still holds is answered 409; hubctl says so by its
// code's sentence and makes no board.
func TestImportingAHeldFileSaysItIsHeld(t *testing.T) {
	var stub *installation
	created := false
	stub = serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == APIPath+mediaPath:
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"` + mediaID + `","status":"PENDING","usage":"IMPORT","content_type":"text/xml","size":5,"ref_count":0,
			  "created_at":"2026-08-25T10:00:00Z","created_by":"` + mediaID + `",
			  "upload":{"method":"PUT","url":"/api/v1/media/` + mediaID + `:content?token=abc","expires_at":"2026-08-25T11:00:00Z"}}`))
		case r.Method == http.MethodPut:
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(r.URL.Path, ":confirm"):
			_, _ = w.Write([]byte(`{}`))
		case strings.HasSuffix(r.URL.Path, "/whiteboards:convert"):
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"type":"about:blank","title":"Conflict","status":409,"code":"conflict","detail_code":"whiteboards.convert_file_held"}`))
		default:
			created = true
		}
	})
	file := filepath.Join(t.TempDir(), "reading.opml")
	if err := os.WriteFile(file, []byte("<opml/>"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "", "whiteboard", "import", file, "--hub", itemID)
	if code == exitOK || created || !strings.Contains(errOut, "still being checked") {
		t.Fatalf("exit %d, a board made %v: %s", code, created, errOut)
	}
}

func TestImportingAWhiteboardNeedsTheHub(t *testing.T) {
	stub := serveJSON(t, http.StatusOK, `{}`)
	code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "", "whiteboard", "import", "board.json")
	if code == exitOK || !strings.Contains(errOut, "--hub") || stub.body != "" {
		t.Fatalf("exit %d: %s", code, errOut)
	}
}
