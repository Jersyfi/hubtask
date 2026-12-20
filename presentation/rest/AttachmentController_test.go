// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

const (
	attachedItem = "0192f000-0000-7000-8000-0000000000f1"
	sentFile     = "0192f000-0000-7000-8000-0000000000f2"
	ownCopy      = "0192f000-0000-7000-8000-0000000000f3"
)

func attachmentRequest(t *testing.T, registry UseCaseRegistry, method string) map[string]any {
	t.Helper()
	controller := NewRestController()
	controller.UseCases = registry
	ctx := appshared.ContextWithActor(t.Context(), appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: shared.MustParseID("0192f000-0000-7000-8000-00000000000a"),
		AccountID: shared.MustParseID("0192f000-0000-7000-8000-00000000000d"),
	})
	request := httptest.NewRequestWithContext(ctx, method,
		APIBasePath+"/items/"+attachedItem+"/attachments/"+sentFile, strings.NewReader(""))
	recorder := httptest.NewRecorder()
	controller.Routes().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", recorder.Code, recorder.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("the body is not an object: %v (%s)", err, recorder.Body)
	}
	return body
}

// An attach of a file the caller may only read answers the copy it put, so that a client names
// the file the entry holds (UC-MED-06); an attach that put the file sent names none.
func TestTheAttachDoorAnswersTheFileItPut(t *testing.T) {
	copied := attachmentRequest(t, &catalogue{out: usecase.Output{
		"item_id": attachedItem, "media_ids": []string{ownCopy}, "placed_media_id": ownCopy,
	}}, http.MethodPut)
	if copied["placed_media_id"] != ownCopy {
		t.Errorf("placed_media_id is %v, want the copy", copied["placed_media_id"])
	}

	asSent := attachmentRequest(t, &catalogue{out: usecase.Output{
		"item_id": attachedItem, "media_ids": []string{sentFile},
	}}, http.MethodPut)
	if placed, named := asSent["placed_media_id"]; named && placed != nil {
		t.Errorf("placed_media_id is %v for a file put as sent", placed)
	}
}
