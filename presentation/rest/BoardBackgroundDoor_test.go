// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"net/http"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
)

// UC-CNV-01 check 32, REST: a PATCH of a board's background reaches the use case that renames it
// and answers 200; a background that is no string is a malformed body, refused before the use case.
func TestABoardsBackgroundIsSetThroughTheDoor(t *testing.T) {
	const board = "/whiteboards/0190a000-0000-7000-8000-000000000002"
	registry := &catalogue{out: usecase.Output{"id": "0190a000-0000-7000-8000-000000000002", "background": "LINES", "version": 2}}
	recorder := callDoor(t, registry, http.MethodPatch, board, `{"background":"LINES"}`,
		map[string]string{"Content-Type": "application/merge-patch+json"})
	if recorder.Code != http.StatusOK || registry.name != "UpdateWhiteboard" || registry.in["background"] != "LINES" {
		t.Fatalf("status %d, use case %q, input %v: %s", recorder.Code, registry.name, registry.in, recorder.Body)
	}
	refused := &catalogue{}
	recorder = callDoor(t, refused, http.MethodPatch, board, `{"background":7}`,
		map[string]string{"Content-Type": "application/merge-patch+json"})
	if recorder.Code != http.StatusBadRequest || refused.invoked {
		t.Fatalf("a background of 7: status %d, the use case ran %v: %s", recorder.Code, refused.invoked, recorder.Body)
	}
}
