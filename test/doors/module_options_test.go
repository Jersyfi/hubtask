// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package doors

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	settingservice "github.com/Jersyfi/hubtask/core/application/service/setting"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/presentation/mcp"
)

// optionsCatalogue is a workspace with Workflows on and the four option operations on its registry.
func optionsCatalogue(t *testing.T) (*usecase.Registry, *settings) {
	t.Helper()
	workspace := settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: tenant}
	store := &settings{rows: map[settingrepo.Place]map[domain.Key]domain.Entry{
		workspace: {module.Workflows.SettingKey(): {Value: true, Hold: domain.HoldSet}},
	}, hubs: []shared.ID{office}}
	modules := settingservice.Modules{
		Settings: store, Containers: hubs{}, Authorizer: allowed{}, Audit: silent{},
		UnitOfWork: unitOfWork{}, Clock: fixedClock{}, IDs: oneID{},
	}
	registry, err := usecase.NewRegistry(nil,
		settingservice.ListModuleOptions{Modules: modules}.Descriptor(),
		settingservice.SetModuleOption{Modules: modules}.Descriptor(),
		settingservice.SetModuleStandardSet{Modules: modules}.Descriptor(),
		settingservice.PreviewModuleOptionReach{Modules: modules}.Descriptor(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return registry, store
}

func mcpAnswer(t *testing.T, registry *usecase.Registry, method, params string) string {
	t.Helper()
	server := mcp.Server{Catalogue: registry, Name: "hubtask", Version: "test"}
	body := `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":` + params + `}`
	request := httptest.NewRequestWithContext(appshared.ContextWithActor(context.Background(), person()),
		http.MethodPost, mcp.Path, strings.NewReader(body))
	recorder := httptest.NewRecorder()
	server.ServeHTTP(recorder, request)
	return recorder.Body.String()
}

// Contract §13: the four option operations are the MCP tools list_module_options,
// set_module_option, set_module_standard_set and preview_module_option_reach, the reads marked
// read-only; an option switched through MCP is stored as through REST, and the gate's refusal
// comes back as the tool's error.
func TestTheOptionOperationsAreMCPTools(t *testing.T) {
	registry, store := optionsCatalogue(t)
	var listed struct {
		Result struct {
			Tools []mcp.Tool `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(mcpAnswer(t, registry, "tools/list", `{}`)), &listed); err != nil {
		t.Fatal(err)
	}
	readOnly := map[string]bool{}
	for _, tool := range listed.Result.Tools {
		readOnly[tool.Name] = tool.Annotations.ReadOnlyHint
	}
	for name, want := range map[string]bool{
		"list_module_options": true, "preview_module_option_reach": true,
		"set_module_option": false, "set_module_standard_set": false,
	} {
		got, held := readOnly[name]
		if !held || got != want {
			t.Errorf("tool %s: listed %v, read-only %v, want read-only %v", name, held, got, want)
		}
	}

	answer := mcpAnswer(t, registry, "tools/call",
		`{"name":"set_module_option","arguments":{"module":"WORKFLOWS","option":"approvals","value":"OFF","hub_id":"`+office.String()+`"}}`)
	if strings.Contains(answer, `"isError":true`) {
		t.Fatalf("MCP answered %s", answer)
	}
	hub := settingrepo.Place{Level: domain.LevelHub, ScopeID: office}
	if got := store.rows[hub]["module.workflows.approvals"].Value; got != module.ValueOff {
		t.Errorf("the hub stores %v for Approvals, want OFF", got)
	}
	answer = mcpAnswer(t, registry, "tools/call",
		`{"name":"set_module_option","arguments":{"module":"WORKFLOWS","option":"lanes","value":"ON"}}`)
	if !strings.Contains(answer, `"isError":true`) || !strings.Contains(answer, module.OptionUnknownCode) {
		t.Errorf("an unknown option over MCP answered %s", answer)
	}
}
