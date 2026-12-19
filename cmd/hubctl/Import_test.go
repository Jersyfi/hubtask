// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"net/http"
	"strings"
	"testing"

	importer "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// Microsoft To Do has no export: the verb without a file says which two requests the file comes
// from, and makes none of them itself.
func TestImportingMicrosoftTodoWithoutAFileExplainsTheTwoRequests(t *testing.T) {
	stub := serveJSON(t, http.StatusOK, `{}`)
	for _, kind := range []string{"microsoft-todo", "todo"} {
		code, out, errOut := invokeAgainst(t, stub, signedIn(stub), "", "import", kind)
		if code != exitOK {
			t.Fatalf("%s: exit %d: %s", kind, code, errOut)
		}
		if !strings.Contains(out, "/me/todo/lists") || !strings.Contains(out, "/tasks") {
			t.Errorf("%s: the requests are not named: %q", kind, out)
		}
	}
	if stub.body != "" {
		t.Errorf("something was sent: %s", stub.body)
	}
}

func TestImportRefusesAKindItDoesNotKnow(t *testing.T) {
	stub := serveJSON(t, http.StatusOK, `{}`)
	code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "", "import", "wunderlist", "file.json", "--hub", itemID)
	if code == exitOK || !strings.Contains(errOut, "wunderlist") {
		t.Errorf("exit %d: %s", code, errOut)
	}
}

// --collection names a collection of the hub to land in; a malformed one is refused before
// anything is uploaded.
func TestImportRefusesAMalformedCollectionBeforeUploading(t *testing.T) {
	stub := serveJSON(t, http.StatusOK, `{}`)
	code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "", "import", "csv", "file.csv", "--hub", itemID, "--collection", "nope")
	if code == exitOK || !strings.Contains(errOut, "--collection") {
		t.Errorf("exit %d: %s", code, errOut)
	}
	if stub.body != "" {
		t.Errorf("something was sent: %s", stub.body)
	}
}

// Every kind the server takes has a name hubctl knows, and the usage names each of them.
func TestImportKnowsEveryKind(t *testing.T) {
	named := map[openapi.ImportKind]string{}
	for name, kind := range importKinds {
		named[kind] = name
	}
	for _, kind := range importer.Kinds() {
		name, ok := named[openapi.ImportKind(kind)]
		if !ok {
			t.Errorf("hubctl has no name for %s", kind)
			continue
		}
		if !strings.Contains(importGroup().usage, name) {
			t.Errorf("the usage does not name %q", name)
		}
	}
}

// The claim the server holds against the bytes, the web app's for each kind: one HTML file is HTML,
// and a ZIP - a Markdown or HTML folder, a document, a workbook - is a ZIP.
func TestImportClaimsTheTypeOfItsFile(t *testing.T) {
	zipped := []byte("PK\x03\x04rest")
	for _, c := range []struct {
		kind openapi.ImportKind
		data []byte
		want string
	}{
		{openapi.ImportKindCSV, []byte("title\nA\n"), "text/csv"},
		{openapi.ImportKindHTML, []byte("<html><title>A</title></html>"), "text/html"},
		{openapi.ImportKindHTML, zipped, "application/zip"},
		{openapi.ImportKindMARKDOWN, zipped, "application/zip"},
		{openapi.ImportKindDOCX, zipped, "application/zip"},
		{openapi.ImportKindXLSX, zipped, "application/zip"},
		{openapi.ImportKindTRELLO, []byte("{}"), "application/json"},
		// What the web app claims for a file whose bytes say nothing: a page kind or a workbook is a
		// ZIP to the server's sniff, which refuses a sharper claim over it.
		{openapi.ImportKindMARKDOWN, []byte("# A"), "application/zip"},
		{openapi.ImportKindDOCX, []byte("not a document"), "application/zip"},
		{openapi.ImportKindXLSX, []byte("not a workbook"), "application/zip"},
		{openapi.ImportKindCONFLUENCE, []byte("<html/>"), "application/zip"},
	} {
		if got := importContentType(c.kind, c.data); got != c.want {
			t.Errorf("%s: %q, want %q", c.kind, got, c.want)
		}
	}
}
