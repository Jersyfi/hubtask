// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// catalogue is the registry as this layer sees it: it records what it was asked to run and
// answers with whatever the test set up.
type catalogue struct {
	name    string
	actor   appshared.ActorContext
	in      usecase.Input
	out     usecase.Output
	err     error
	invoked bool
}

func (c *catalogue) Invoke(_ context.Context, name string, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
	c.name, c.actor, c.in, c.invoked = name, actor, in, true
	return c.out, c.err
}

func createdContainer() usecase.Output {
	return usecase.Output{
		"id":         "0192f000-0000-7000-8000-00000000000b",
		"type":       "HUB",
		"parent_id":  nil,
		"name":       "Private",
		"order_key":  "a0",
		"created_at": time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC),
		"updated_at": time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC),
		"version":    1,
	}
}

func postContainer(t *testing.T, registry UseCaseRegistry, body string) *httptest.ResponseRecorder {
	t.Helper()

	controller := NewRestController()
	controller.UseCases = registry

	ctx := appshared.ContextWithActor(t.Context(), appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: shared.MustParseID("0192f000-0000-7000-8000-00000000000a"),
		AccountID: shared.MustParseID("0192f000-0000-7000-8000-00000000000d"),
	})
	request := httptest.NewRequestWithContext(ctx, http.MethodPost, APIBasePath+"/containers",
		strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()
	controller.Routes().ServeHTTP(recorder, request)
	return recorder
}

func TestCreatingAContainerAnswers201WithTheContainer(t *testing.T) {
	registry := &catalogue{out: createdContainer()}

	recorder := postContainer(t, registry, `{"type":"HUB","name":"Private"}`)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("status %d, want 201: %s", recorder.Code, recorder.Body)
	}
	if location := recorder.Header().Get("Location"); location != APIBasePath+"/containers/0192f000-0000-7000-8000-00000000000b" {
		t.Errorf("Location is %q", location)
	}
	// Strong rather than weak: If-Match compares strongly, and optimistic locking is built on it.
	if tag := recorder.Header().Get("ETag"); tag != `"1"` {
		t.Errorf("ETag is %q, want the version as a strong entity tag", tag)
	}

	var body map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	if body["name"] != "Private" || body["type"] != "HUB" || body["version"] != float64(1) {
		t.Errorf("unexpected body: %v", body)
	}
	if _, present := body["parent_id"]; present {
		t.Errorf("a hub reports a parent: %v", body["parent_id"])
	}
}

// The handler holds no rules: it hands the request to the catalogue under the use case's own
// name, with the actor of the request.
func TestTheRequestReachesTheCatalogue(t *testing.T) {
	registry := &catalogue{out: createdContainer()}

	postContainer(t, registry, `{"type":"COLLECTION","name":"  Shopping  ","parent_id":"0192f000-0000-7000-8000-00000000000b","color_token":"blue"}`)

	if registry.name != "CreateContainer" {
		t.Errorf("the catalogue was asked for %q", registry.name)
	}
	if registry.actor.AccountID.IsZero() {
		t.Error("the actor of the request did not reach the use case")
	}
	if registry.in["type"] != "COLLECTION" || registry.in["parent_id"] != "0192f000-0000-7000-8000-00000000000b" {
		t.Errorf("unexpected input: %v", registry.in)
	}
	if registry.in["color_token"] != "blue" {
		t.Errorf("an optional field was dropped: %v", registry.in)
	}
	// An absent optional field arrives absent rather than empty, so the catalogue sees the same
	// thing whichever channel the call came through.
	if registry.in["icon"] != nil {
		t.Errorf("an absent field arrived as %v", registry.in["icon"])
	}
}

// A refusal from the application layer is rendered as the problem document it already is - the
// adapter adds a status, not a decision (api-guidelines.md §6).
func TestARefusalIsRenderedAsAProblem(t *testing.T) {
	registry := &catalogue{err: shared.ErrForbidden.
		WithDetail("access.not_permitted").
		WithParams(map[string]string{"permission": "STRUCTURE"})}

	recorder := postContainer(t, registry, `{"type":"HUB","name":"Private"}`)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", recorder.Code)
	}
	var problem map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	if problem["code"] != "forbidden" || problem["detail_code"] != "access.not_permitted" {
		t.Errorf("unexpected problem: %v", problem)
	}
	if params, _ := problem["params"].(map[string]any); params["permission"] != "STRUCTURE" {
		t.Errorf("the parameters a client renders from are missing: %v", problem)
	}
}

// A misspelled field is refused rather than ignored - the same answer the catalogue gives an
// agent that misspells it in a tool call.
func TestAMisspelledFieldIsRefused(t *testing.T) {
	registry := &catalogue{out: createdContainer()}

	recorder := postContainer(t, registry, `{"type":"HUB","name":"Private","colour_token":"blue"}`)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422: %s", recorder.Code, recorder.Body)
	}
	if registry.invoked {
		t.Error("the use case ran on a body nobody declared")
	}

	var problem map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &problem); err != nil {
		t.Fatalf("the response is not JSON: %v", err)
	}
	findings, _ := problem["field_errors"].([]any)
	if len(findings) != 1 {
		t.Fatalf("field errors = %v", problem["field_errors"])
	}
	finding, _ := findings[0].(map[string]any)
	if finding["path"] != "/colour_token" || finding["code"] != "usecase.field_unknown" {
		t.Errorf("the finding does not point at the field: %v", finding)
	}
}

func TestAMalformedBodyIsRefused(t *testing.T) {
	for name, body := range map[string]string{
		"broken JSON":   `{"type":"HUB",`,
		"an empty body": ``,
		"a wrong type":  `{"type":"HUB","name":7}`,
	} {
		t.Run(name, func(t *testing.T) {
			registry := &catalogue{out: createdContainer()}

			recorder := postContainer(t, registry, body)
			if recorder.Code != http.StatusBadRequest {
				t.Errorf("status %d, want 400: %s", recorder.Code, recorder.Body)
			}
			if registry.invoked {
				t.Error("the use case ran on a body that could not be read")
			}
		})
	}
}

// A controller without its catalogue is a misconfigured installation, not a bad request.
func TestAControllerWithoutTheCatalogueAnswers500(t *testing.T) {
	controller := NewRestController()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, APIBasePath+"/containers",
		strings.NewReader(`{"type":"HUB","name":"Private"}`))
	recorder := httptest.NewRecorder()
	controller.Routes().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status %d, want 500", recorder.Code)
	}
}

// A collection's key prefix reaches the client: without it every list, board and queue drew the
// handle in capitals ("TEAMATLASMOBILEA-1") instead of the prefix (user-experience.md §5.6).
func TestAContainerAnswersItsKeyPrefix(t *testing.T) {
	answered := containerResponse(usecase.Output{
		"id": "0190a000-0000-7000-8000-000000000001", "type": "COLLECTION", "name": "Team Atlas",
		"handle": "teamatlasmobilea", "key_prefix": "TAMA",
	})
	if answered.KeyPrefix == nil || *answered.KeyPrefix != "TAMA" {
		t.Fatalf("key_prefix = %v, want TAMA", answered.KeyPrefix)
	}
	if hub := containerResponse(usecase.Output{"id": "0190a000-0000-7000-8000-000000000002", "type": "HUB", "name": "Hub", "key_prefix": nil}); hub.KeyPrefix != nil {
		t.Fatalf("a hub answers key_prefix %v, want none", *hub.KeyPrefix)
	}
}

func TestACollectionAnswersItsLevels(t *testing.T) {
	answered := containerResponse(usecase.Output{
		"id": "0190a000-0000-7000-8000-000000000001", "type": "COLLECTION", "name": "Shopping",
		"state_mode": "COLUMNS", "state_modes": map[string]any{"task": "COLUMNS", "activity": "NONE"},
	})
	if answered.StateMode == nil || *answered.StateMode != "COLUMNS" {
		t.Fatalf("state_mode = %v", answered.StateMode)
	}
	if answered.StateModes == nil || (*answered.StateModes)["activity"] != "NONE" {
		t.Fatalf("state_modes = %v", answered.StateModes)
	}
	if hub := containerResponse(usecase.Output{"id": "0190a000-0000-7000-8000-000000000002", "type": "HUB", "name": "Hub"}); hub.StateMode != nil || hub.StateModes != nil {
		t.Fatal("a hub answers a level")
	}
}

// The mapping is written by hand, so a member the contract declares and the use case answers can be
// left out of it without a word - `key_prefix` was, and `viewer`. Each member of the schema is
// given here and has to reach the client; one without a value here fails until it has one.
func TestEveryDeclaredMemberOfAContainerReachesTheClient(t *testing.T) {
	const id, at = "0190a000-0000-7000-8000-000000000001", "2026-12-22T10:00:00Z"
	when := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	given := usecase.Output{
		"id": id, "parent_id": id, "type": "HUB", "name": "Hub", "description": "What it is for",
		"icon": "hub", "color_token": "blue", "handle": "hub", "key_prefix": "HUB", "order_key": "a0",
		"private": true, "effective_archived": false, "version": 3,
		"archived_at": when, "deleted_at": when, "created_at": when, "updated_at": when,
		"policies":   map[string]any{"completion_policy": "MANUAL"},
		"structure":  map[string]any{},
		"figure":     map[string]any{},
		"state_mode": "COLUMNS", "state_modes": map[string]any{"task": "COLUMNS"},
		"milestone": map[string]any{"reached_at": at},
		"viewer":    usecase.Output{"role": "OWNER", "modules_on": []string{"KNOWLEDGE"}, "pages_to_review": 2},
	}
	encoded, err := json.Marshal(containerResponse(given))
	if err != nil {
		t.Fatal(err)
	}
	var answered map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &answered); err != nil {
		t.Fatal(err)
	}

	schema := reflect.TypeOf(openapi.Container{})
	for i := range schema.NumField() {
		name, _, _ := strings.Cut(schema.Field(i).Tag.Get("json"), ",")
		if name == "clipped_by_levels" || name == "kept_by_lock" {
			continue // a structure save's alone, mapped by containerStructureResponse
		}
		if _, held := given[name]; !held {
			t.Errorf("no value for %q here: the schema gained it, so give it one", name)
		}
		if _, held := answered[name]; !held {
			t.Errorf("%q does not reach the client", name)
		}
	}
	if got, want := string(answered["viewer"]), `{"modules_on":["KNOWLEDGE"],"pages_to_review":2,"role":"OWNER"}`; got != want {
		t.Errorf("viewer = %s, want %s", got, want)
	}
}
