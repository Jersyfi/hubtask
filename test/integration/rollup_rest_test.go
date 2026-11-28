// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// A MONEY sum keeps every digit through REST, as aggregateItems answers its sums: twenty amounts
// of 99 999 999 999.9999 and one of 0.0017 below an epic add up to 1 999 999 999 999.9997, which a
// float64 holds only as 1 999 999 999 999.9998.
func TestARollupKeepsAnAmountsDigitsThroughREST(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	key := "budget_" + shortSuffix(t)
	money, err := work.NewCustomFieldDefinition(work.NewCustomFieldInput{
		ID: freshID(t), TenantID: tenantB, CollectionID: home, Key: key, Kind: work.CustomFieldMoney,
		Currency: "EUR", AppliesTo: []work.ItemType{work.ItemTask, work.ItemWorkPackage}, Now: created,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return fieldRepo().Insert(ctx, money)
	}); err != nil {
		t.Fatalf("defining the field: %v", err)
	}

	epicID := freshID(t)
	epic := taskIn(tenantB, authorB, home, epicID, "Epic", "a0")
	amounts := map[shared.ID]float64{}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := itemRepo().Insert(ctx, epic); err != nil {
			return err
		}
		for i := range 21 {
			id := freshID(t)
			part := taskIn(tenantB, authorB, home, id, "Part", "b"+string(rune('a'+i)))
			part.Type, part.ParentID, part.Path, part.Depth = work.ItemWorkPackage, epicID, epic.ChildPath(id), 2
			if _, err := itemRepo().Insert(ctx, part); err != nil {
				return err
			}
			amounts[id] = 99999999999.9999
			if i == 20 {
				amounts[id] = 0.0017
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing the entries: %v", err)
	}
	for id, amount := range amounts {
		setKey(ctx, t, tenantB, id, key, amount)
	}

	queries := parentQueries(ctx, t)
	queries.Fields = postgres.NewCustomFieldRepository()
	queries.Parts.Figures = itemRepo()
	registry, err := usecase.NewRegistry(nil, queries.Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	answered := overREST(ctx, t, registry, http.MethodPost, "/items:query", `{
		"scope": {"container_id": "`+home.String()+`"},
		"rollup": [{"function": "SUM", "field": "custom_fields.`+key+`"},
		           {"function": "MAX", "field": "custom_fields.`+key+`"}]
	}`)
	body := answered.Body.String()
	if answered.Code != http.StatusOK {
		t.Fatalf("queryItems answered %d: %s", answered.Code, body)
	}
	if !strings.Contains(body, `"SUM:custom_fields.`+key+`":"1999999999999.9997"`) ||
		!strings.Contains(body, `"MAX:custom_fields.`+key+`":"99999999999.9999"`) {
		t.Errorf("the sum lost its digits: %s", body)
	}
}
