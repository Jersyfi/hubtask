// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"net/http"
	"strings"
	"testing"
)

// UC-WRK-47 check 10 at hubctl: a create names the level it stands on, and an absent flag sends
// none, so the server's default rule decides; `item level` moves an entry to another level.
func TestAnEntrysLevelTravelsFromHubctl(t *testing.T) {
	stub := serveJSON(t, http.StatusCreated, oneItem)
	code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "",
		"item", "create", "--collection", collectionID, "--type", "TASK", "--title", "Epic", "--level", "epic")
	if code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if !strings.Contains(stub.body, `"level":"epic"`) {
		t.Errorf("the body %q carries no level", stub.body)
	}

	stub = serveJSON(t, http.StatusCreated, oneItem)
	if code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "",
		"item", "create", "--collection", collectionID, "--type", "TASK", "--title", "Plain"); code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if strings.Contains(stub.body, `"level"`) {
		t.Errorf("a level nobody gave was sent: %q", stub.body)
	}

	stub = serveJSON(t, http.StatusOK, oneItem)
	if code, _, errOut := invokeAgainst(t, stub, signedIn(stub), "",
		"item", "level", itemID, "--level", "epic"); code != exitOK {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	if stub.request.Method != http.MethodPut || stub.request.URL.Path != APIPath+"/items/"+itemID+"/level" ||
		!strings.Contains(stub.body, `"level":"epic"`) {
		t.Errorf("sent %s %s %q", stub.request.Method, stub.request.URL.Path, stub.body)
	}
}
