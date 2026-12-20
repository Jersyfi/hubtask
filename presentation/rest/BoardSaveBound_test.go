// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// fullBoard is the body a client sends to save 5,000 objects: every member the contract carries,
// text, colour and lock included, which the stored form leaves out when empty. Its notes carry a
// paragraph each, since 5,000 notes of one sentence stay under the 1 MiB bound.
func fullBoard(t *testing.T, kind whiteboard.Kind) []byte {
	t.Helper()
	scene := whiteboard.Scene{Elements: make([]whiteboard.Element, whiteboard.MaxElements)}
	for i := range scene.Elements {
		element := whiteboard.Element{ID: fmt.Sprintf("e%019d", i), Kind: kind, X: 12345.6, Y: 7890.1, Width: 160, Height: 160}
		switch kind {
		case whiteboard.KindSticky:
			element.Text, element.Colour = strings.Repeat("Book the train early and ask the team who joins in spring. ", 4), shared.LabelTokenAmber
		case whiteboard.KindStroke:
			element.Colour, element.Pen = shared.LabelTokenBlue, whiteboard.PenPen
			for p := range 40 {
				element.Points = append(element.Points, whiteboard.Point{X: float64(1005+73*p) / 10, Y: float64(2007+311*(p%7)) / 10})
			}
		}
		scene.Elements[i] = element
	}
	body, err := json.Marshal(map[string]any{"elements": whiteboardservice.ElementsOutput(scene)})
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// UC-CNV-01 check 24: a board of 5,000 notes of a paragraph each or 5,000 typical strokes saves
// in one request - over the installation's 1 MiB body bound, inside the save's own 8 MiB.
func TestAFullBoardSavesInOneRequest(t *testing.T) {
	for _, kind := range []whiteboard.Kind{whiteboard.KindSticky, whiteboard.KindStroke} {
		body := fullBoard(t, kind)
		t.Logf("5,000 %s: %d bytes in the request", kind, len(body))
		if len(body) <= 1<<20 {
			t.Fatalf("5,000 %s: %d bytes, which the installation's bound takes as well", kind, len(body))
		}
		for _, route := range []struct{ method, path string }{
			{http.MethodPatch, APIBasePath + "/whiteboards/0190a000-0000-7000-8000-000000000002"},
			{http.MethodPost, APIBasePath + "/hubs/0190a000-0000-7000-8000-000000000003/whiteboards"},
		} {
			var read int
			request := httptest.NewRequestWithContext(t.Context(), route.method, route.path, bytes.NewReader(body))
			response := httptest.NewRecorder()
			Bounded{
				MaxBodyBytes: 1 << 20,
				Next: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
					all, _ := io.ReadAll(r.Body)
					read = len(all)
				}),
			}.ServeHTTP(response, request)
			if read != len(body) {
				t.Errorf("%s %s with 5,000 %s: the handler read %d of %d bytes (status %d)",
					route.method, route.path, kind, read, len(body), response.Code)
			}
		}
	}
}

// The save's bound is twice the scene's limit and holds only for the two saves; every other
// route of a board keeps the installation's body bound.
func TestOnlyABoardsSaveHasTheLargerBound(t *testing.T) {
	for _, tc := range []struct {
		method, path string
		limit        int64
	}{
		{http.MethodPatch, APIBasePath + "/whiteboards/b1", 8 << 20},
		{http.MethodPost, APIBasePath + "/hubs/h1/whiteboards", 8 << 20},
		{http.MethodPost, APIBasePath + "/whiteboards/b1:move", 1 << 20},
		{http.MethodPost, APIBasePath + "/whiteboards/b1/comments", 1 << 20},
		{http.MethodPatch, APIBasePath + "/hubs/h1", 1 << 20},
		{http.MethodGet, APIBasePath + "/hubs/h1/whiteboards", 1 << 20},
		{http.MethodPost, APIBasePath + "/hubs/h1/x/whiteboards", 1 << 20},
	} {
		request := httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, strings.NewReader(""))
		if got := (Bounded{MaxBodyBytes: 1 << 20}).limitFor(request); got != tc.limit {
			t.Errorf("%s %s is bounded at %d, want %d", tc.method, tc.path, got, tc.limit)
		}
	}
}
