// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
)

// UC-WRK-50 check 3 against the database: a query grouped by due bucket answers through REST the
// week its THIS_WEEK ends by. Without a calendar wired the week is Monday to Friday, so on the
// Monday the clock stands at it ends on that Friday and the workspace decided it.
func TestAQueryByDueBucketCarriesItsWeekThroughREST(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	registry, err := usecase.NewRegistry(nil, parentQueries(ctx, t).Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	answered := overREST(ctx, t, registry, http.MethodPost, "/items:query", `{
		"scope": {"container_id": "`+home.String()+`"}, "group_by": {"field": "due_bucket"}
	}`)
	if answered.Code != http.StatusOK {
		t.Fatalf("queryItems answered %d: %s", answered.Code, answered.Body)
	}
	var body struct {
		Week *struct {
			EndsOn *string `json:"ends_on"`
			By     string  `json:"by"`
		} `json:"week"`
	}
	if err := json.Unmarshal(answered.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Week == nil || body.Week.EndsOn == nil || *body.Week.EndsOn != "2026-08-21" || body.Week.By != "WORKSPACE" {
		t.Errorf("the answer carries no week ending on 2026-08-21 by the workspace: %s", answered.Body)
	}
}
