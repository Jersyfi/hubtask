// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func exportedCis() usecase.Output {
	at := time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)
	return usecase.Output{
		"generated_at": at, "count": 1, "truncated": true,
		"rows": []usecase.Output{{
			"id": "0192f000-0000-7000-8000-000000000501", "hub_id": "0192f000-0000-7000-8000-000000000502",
			"class": "server", "name": "=cmd()", "stage": "IN_USE", "status": "OK",
			"attributes": map[string]any{"hostname": "web1"}, "owner_account_id": nil, "owner_group_id": nil,
			"location_id": nil, "review_due": "2027-01-31", "quantity": 1, "last_seen_at": nil,
			"created_at": at, "updated_at": at, "version": 3,
		}},
	}
}

func postCisExport(t *testing.T, registry UseCaseRegistry, body string) *httptest.ResponseRecorder {
	t.Helper()
	controller := NewRestController()
	controller.UseCases = registry
	ctx := appshared.ContextWithActor(t.Context(), appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: shared.MustParseID("0192f000-0000-7000-8000-00000000000a"),
		AccountID: shared.MustParseID("0192f000-0000-7000-8000-00000000000d"),
	})
	request := httptest.NewRequestWithContext(ctx, http.MethodPost,
		APIBasePath+"/hubs/0192f000-0000-7000-8000-000000000502/cis:export", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	controller.Routes().ServeHTTP(recorder, request)
	return recorder
}

// A hub's objects as a CSV file of fixed columns, a formula defused and the attributes one JSON
// cell; as JSON the document; the format never reaches the use case.
func TestAHubsObjectsAreACSVFileOrAJSONDocument(t *testing.T) {
	use := &catalogue{out: exportedCis()}
	recorder := postCisExport(t, use, `{"format":"CSV","class_key":"server","include_retired":true}`)
	if recorder.Code != http.StatusOK || !strings.HasPrefix(recorder.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("status %d %s: %s", recorder.Code, recorder.Header().Get("Content-Type"), recorder.Body)
	}
	if use.name != "ExportCis" || use.in["hub_id"] != "0192f000-0000-7000-8000-000000000502" ||
		use.in["class_key"] != "server" || use.in["include_retired"] != true || use.in["format"] != nil {
		t.Fatalf("the use case was asked %s %v", use.name, use.in)
	}
	if recorder.Header().Get(exportTruncatedHeader) != "true" {
		t.Error("a truncated file does not say so")
	}
	lines, err := csv.NewReader(recorder.Body).ReadAll()
	if err != nil || len(lines) != 2 {
		t.Fatalf("csv = %v %v", lines, err)
	}
	if strings.Join(lines[0], ",") != strings.Join(ciExportColumns, ",") {
		t.Errorf("header = %v", lines[0])
	}
	row := map[string]string{}
	for i, column := range lines[0] {
		row[column] = lines[1][i]
	}
	if row["name"] != "'=cmd()" || row["attributes"] != `{"hostname":"web1"}` || row["quantity"] != "1" ||
		row["owner_account_id"] != "" || row["created_at"] != "2026-11-02T09:00:00Z" || row["review_due"] != "2027-01-31" {
		t.Errorf("row = %v", row)
	}

	recorder = postCisExport(t, &catalogue{out: exportedCis()}, `{"format":"JSON"}`)
	if recorder.Code != http.StatusOK || !strings.HasPrefix(recorder.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("JSON: %d %s", recorder.Code, recorder.Header().Get("Content-Type"))
	}
	var document struct {
		Count     int              `json:"count"`
		Truncated bool             `json:"truncated"`
		Rows      []map[string]any `json:"rows"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &document); err != nil || document.Count != 1 || !document.Truncated ||
		len(document.Rows) != 1 || document.Rows[0]["name"] != "=cmd()" {
		t.Errorf("the JSON answer = %s (%v)", recorder.Body, err)
	}

	if recorder := postCisExport(t, &catalogue{out: exportedCis()}, `{"format":"ICS"}`); recorder.Code != http.StatusUnprocessableEntity && recorder.Code != http.StatusBadRequest {
		t.Errorf("a calendar of objects answered %d", recorder.Code)
	}
}
