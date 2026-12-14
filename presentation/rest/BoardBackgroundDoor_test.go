// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// UC-CNV-01 check 32, REST: a PATCH of a board's background reaches the use case that renames it
// and answers 200; a background that is no string is a malformed body, refused before the use case;
// a string outside the three reaches the use case, whose refusal the door answers as 422.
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
	_, invalid := whiteboard.ParseBackground("GRID")
	unknown := &catalogue{err: invalid}
	recorder = callDoor(t, unknown, http.MethodPatch, board, `{"background":"GRID"}`,
		map[string]string{"Content-Type": "application/merge-patch+json"})
	if !unknown.invoked || unknown.in["background"] != "GRID" || recorder.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(recorder.Body.String(), `"whiteboards.background_invalid"`) {
		t.Fatalf("a background of GRID: status %d, the use case ran %v with %v: %s", recorder.Code, unknown.invoked, unknown.in, recorder.Body)
	}
}

// UC-CNV-01 check 36, REST: a PATCH of a board's colour reaches the use case and answers 200; a
// colour that is no string is a malformed body; a string outside the five reaches the use case,
// whose refusal the door answers as 422.
func TestABoardsBackgroundColorIsSetThroughTheDoor(t *testing.T) {
	const board = "/whiteboards/0190a000-0000-7000-8000-000000000002"
	registry := &catalogue{out: usecase.Output{"id": "0190a000-0000-7000-8000-000000000002", "background_color": "AMBER", "version": 2}}
	recorder := callDoor(t, registry, http.MethodPatch, board, `{"background_color":"AMBER"}`,
		map[string]string{"Content-Type": "application/merge-patch+json"})
	if recorder.Code != http.StatusOK || registry.name != "UpdateWhiteboard" || registry.in["background_color"] != "AMBER" {
		t.Fatalf("status %d, use case %q, input %v: %s", recorder.Code, registry.name, registry.in, recorder.Body)
	}
	refused := &catalogue{}
	recorder = callDoor(t, refused, http.MethodPatch, board, `{"background_color":7}`,
		map[string]string{"Content-Type": "application/merge-patch+json"})
	if recorder.Code != http.StatusBadRequest || refused.invoked || !strings.Contains(recorder.Body.String(), `"request.body_malformed"`) {
		t.Fatalf("a colour of 7: status %d, the use case ran %v: %s", recorder.Code, refused.invoked, recorder.Body)
	}
	_, invalid := whiteboard.ParseBackgroundColor("PAPER")
	unknown := &catalogue{err: invalid}
	recorder = callDoor(t, unknown, http.MethodPatch, board, `{"background_color":"PAPER"}`,
		map[string]string{"Content-Type": "application/merge-patch+json"})
	if !unknown.invoked || unknown.in["background_color"] != "PAPER" || recorder.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(recorder.Body.String(), `"whiteboards.background_color_invalid"`) {
		t.Fatalf("a colour of PAPER: status %d, the use case ran %v with %v: %s", recorder.Code, unknown.invoked, unknown.in, recorder.Body)
	}
}
