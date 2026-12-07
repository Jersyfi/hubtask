// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/infrastructure/automation"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/presentation/mcp"
	"github.com/Jersyfi/hubtask/presentation/rest"
)

// templateRegistry is the workspace's templates as the server wires them, against the database
// and the production audit sink.
func templateRegistry(ctx context.Context, t *testing.T) *usecase.Registry {
	t.Helper()
	studio := boardStudio(ctx, t)
	studio.Media = mediaRepo()
	studio.Sizer = postgres.WhiteboardSceneSizer{}
	studio.Templates = boardTemplateRepo()
	lifecycle := postgres.NewLifecycleRepository()
	templates := whiteboardservice.Templates{Studio: studio, Holds: lifecycle, Removals: lifecycle, TombstoneWindow: time.Hour}
	registry, err := usecase.NewRegistry(nil,
		whiteboardservice.ListWhiteboardTemplates{Templates: templates}.Descriptor(),
		whiteboardservice.ReadWhiteboardTemplate{Templates: templates}.Descriptor(),
		whiteboardservice.CreateWhiteboardTemplate{Templates: templates}.Descriptor(),
		whiteboardservice.ChangeWhiteboardTemplate{Templates: templates}.Descriptor(),
		whiteboardservice.RemoveWhiteboardTemplate{Templates: templates}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

// templateDoor calls one use case through one door and answers its output as plain JSON values.
type templateDoor func(t *testing.T, name, method, path string, in map[string]any) map[string]any

func templateDoors(ctx context.Context, registry *usecase.Registry, actor appshared.ActorContext) map[string]templateDoor {
	plainOut := func(t *testing.T, out any) map[string]any {
		t.Helper()
		if out == nil {
			return nil
		}
		raw, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		var answer map[string]any
		if err := json.Unmarshal(raw, &answer); err != nil {
			t.Fatal(err)
		}
		return answer
	}
	return map[string]templateDoor{
		"catalogue": func(t *testing.T, name, _, _ string, in map[string]any) map[string]any {
			t.Helper()
			out, err := registry.Invoke(ctx, name, actor, usecase.Input(in))
			if err != nil {
				t.Fatalf("the catalogue's %s: %v", name, err)
			}
			return plainOut(t, out)
		},
		"REST": func(t *testing.T, name, method, path string, in map[string]any) map[string]any {
			t.Helper()
			controller := rest.NewRestController()
			controller.UseCases = registry
			var body *bytes.Reader
			if method == http.MethodPost || method == http.MethodPatch {
				fields := map[string]any{}
				for key, value := range in {
					if key != "whiteboard_template_id" {
						fields[key] = value
					}
				}
				raw, _ := json.Marshal(fields)
				body = bytes.NewReader(raw)
			} else {
				body = bytes.NewReader(nil)
			}
			request := httptest.NewRequestWithContext(appshared.ContextWithActor(ctx, actor), method, rest.APIBasePath+path, body)
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			controller.Routes().ServeHTTP(recorder, request)
			if recorder.Code >= 300 {
				t.Fatalf("REST's %s answered %d: %s", name, recorder.Code, recorder.Body)
			}
			if recorder.Body.Len() == 0 {
				return nil
			}
			var answer map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
				t.Fatal(err)
			}
			return answer
		},
		"MCP": func(t *testing.T, name, _, _ string, in map[string]any) map[string]any {
			t.Helper()
			descriptor, _ := registry.Lookup(name)
			arguments, _ := json.Marshal(in)
			call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + descriptor.MCPTool() + `","arguments":` + string(arguments) + `}}`
			server := mcp.Server{Catalogue: registry, Name: "hubtask", Version: "test"}
			request := httptest.NewRequestWithContext(appshared.ContextWithActor(ctx, actor), http.MethodPost, mcp.Path, strings.NewReader(call))
			recorder := httptest.NewRecorder()
			server.ServeHTTP(recorder, request)
			var answer struct {
				Result struct {
					IsError    bool           `json:"isError"`
					Structured map[string]any `json:"structuredContent"`
				} `json:"result"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil || answer.Result.IsError {
				t.Fatalf("MCP's %s answered %s (%v)", name, recorder.Body, err)
			}
			return answer.Result.Structured
		},
		"rule": func(t *testing.T, name, _, _ string, in map[string]any) map[string]any {
			t.Helper()
			descriptor, _ := registry.Lookup(name)
			rule := actor
			rule.Kind = appshared.ActorAutomation
			out, err := automation.NewActionDispatcher(registry).Dispatch(ctx, rule, automation.Action{
				Kind: descriptor.AutomationAction(), Params: in,
			}, nil)
			if err != nil {
				t.Fatalf("a rule's %s: %v", name, err)
			}
			return plainOut(t, out)
		},
	}
}

// UC-CNV-12 check 6: through the catalogue, REST, MCP and a rule's action alike a template is
// saved, listed, read, renamed and removed, and each save, rename and removal leaves one entry in
// the trail of the real sink.
func TestWhiteboardTemplatesAnswerThroughEveryDoorAndAreAudited(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	registry := templateRegistry(ctx, t)
	actor := actorIn(tenantA, authorA, "items:read", "templates:write")
	note := []any{map[string]any{"id": "n1", "kind": "STICKY", "width": 160.0, "height": 160.0, "text": "Goal"}}

	made := map[string]string{}
	for door, call := range templateDoors(ctx, registry, actor) {
		name := door + " " + freshName(t)
		kept := call(t, whiteboardservice.CreateWhiteboardTemplateName, http.MethodPost, "/whiteboard-templates",
			map[string]any{"name": name, "elements": note})
		id, _ := kept["id"].(string)
		if id == "" || kept["name"] != name || kept["element_count"] != 1.0 {
			t.Fatalf("%s kept %v", door, kept)
		}
		made[door] = id
		listed := call(t, whiteboardservice.ListWhiteboardTemplatesName, http.MethodGet, "/whiteboard-templates?size=200",
			map[string]any{"size": 200})
		found := false
		for _, row := range listed["data"].([]any) {
			found = found || row.(map[string]any)["id"] == id
		}
		if !found {
			t.Errorf("%s does not list the template it kept", door)
		}
		read := call(t, whiteboardservice.ReadWhiteboardTemplateName, http.MethodGet, "/whiteboard-templates/"+id,
			map[string]any{"whiteboard_template_id": id})
		if elements, _ := read["elements"].([]any); len(elements) != 1 {
			t.Errorf("%s read %v", door, read)
		}
		renamed := call(t, whiteboardservice.ChangeWhiteboardTemplateName, http.MethodPatch, "/whiteboard-templates/"+id,
			map[string]any{"whiteboard_template_id": id, "name": name + " 2"})
		if renamed["name"] != name+" 2" {
			t.Errorf("%s renamed it to %v", door, renamed["name"])
		}
		call(t, whiteboardservice.RemoveWhiteboardTemplateName, http.MethodDelete, "/whiteboard-templates/"+id,
			map[string]any{"whiteboard_template_id": id})
	}

	for door, id := range made {
		if left := countIn(ctx, t, `SELECT count(*) FROM whiteboard_template WHERE id = $1`, id); left != 0 {
			t.Errorf("%s: the removed template is still stored", door)
		}
		for _, action := range []string{"whiteboard_template.created", "whiteboard_template.changed", "whiteboard_template.removed"} {
			if entries := countIn(ctx, t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = $2 AND target_id = $3`,
				tenantA.String(), action, id); entries != 1 {
				t.Errorf("%s: %d entries %s, want one", door, entries, action)
			}
		}
	}
}
