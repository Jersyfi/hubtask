// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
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
	money, err := domain.NewCustomFieldDefinition(domain.NewCustomFieldInput{
		ID: freshID(t), TenantID: tenantB, CollectionID: home, Key: key, Kind: domain.CustomFieldMoney,
		Currency: "EUR", AppliesTo: []domain.ItemType{domain.ItemTask, domain.ItemWorkPackage}, Now: created,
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
			part.Type, part.ParentID, part.Path, part.Depth = domain.ItemWorkPackage, epicID, epic.ChildPath(id), 2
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

// UC-ID-27 check 3 against the database: a rollup over a field hidden from the reader is refused
// as a filter over it is - with one child below, the sum is the child's value - and answered for
// whoever may see the field.
func TestARollupOverAHiddenFieldIsRefusedThroughREST(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	key := "salary_" + shortSuffix(t)
	salary, err := domain.NewCustomFieldDefinition(domain.NewCustomFieldInput{
		ID: freshID(t), TenantID: tenantB, CollectionID: home, Key: key, Kind: domain.CustomFieldNumber,
		AppliesTo: []domain.ItemType{domain.ItemTask, domain.ItemWorkPackage}, Now: created,
	})
	if err != nil {
		t.Fatal(err)
	}
	epicID, partID := freshID(t), freshID(t)
	epic := taskIn(tenantB, authorB, home, epicID, "Epic", "a0")
	part := taskIn(tenantB, authorB, home, partID, "Part", "b0")
	part.Type, part.ParentID, part.Path, part.Depth = domain.ItemWorkPackage, epicID, epic.ChildPath(partID), 2
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if err := fieldRepo().Insert(ctx, salary); err != nil {
			return err
		}
		if _, err := itemRepo().Insert(ctx, epic); err != nil {
			return err
		}
		_, err := itemRepo().Insert(ctx, part)
		return err
	}); err != nil {
		t.Fatalf("writing the field and the entries: %v", err)
	}
	setKey(ctx, t, tenantB, partID, key, 4200)

	reader, grant := freshID(t), freshID(t)
	var hub shared.ID
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := containerRepo().Find(ctx, home)
		hub = found.ParentID
		return err
	}); err != nil {
		t.Fatalf("reading the hub: %v", err)
	}
	admin := adminPool(ctx, t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`UPDATE custom_field_definition SET restricted = true, read_restricted = true
		  WHERE tenant_id = $1 AND id = $2`, []any{tenantB.String(), salary.ID.String()}},
		{`INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Reader')`,
			[]any{reader.String(), tenantB.String()}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, scope_id, role)
		  VALUES ($1, $2, $3, 'HUB', $4, 'VIEWER')`,
			[]any{grant.String(), tenantB.String(), reader.String(), hub.String()}},
	} {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("hiding the field from the reader: %v", err)
		}
	}

	queries := parentQueries(ctx, t)
	queries.Fields = postgres.NewCustomFieldRepository()
	queries.Parts.Figures = itemRepo()
	queries.Gate.Sight = work.FieldSight{
		Hidings: postgres.NewCustomFieldRepository(), Containers: containerRepo(),
		Roles: access.Service{
			Memberships: postgres.NewMembershipRepository(), UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)),
			Audit: postgres.NewAuditSink(clockadapter.NewUUIDv7(clockadapter.System{})), Clock: portclock.Fixed(created),
		},
	}
	registry, err := usecase.NewRegistry(nil, queries.Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	body := `{"scope": {"container_id": "` + home.String() + `"},
		"rollup": [{"function": "SUM", "field": "custom_fields.` + key + `"}]}`

	refused := overRESTAs(ctx, t, registry, levelWriter(tenantB, reader), http.MethodPost, "/items:query", body)
	if refused.Code != http.StatusForbidden || !strings.Contains(refused.Body.String(), "fields.read_restricted") ||
		strings.Contains(refused.Body.String(), "4200") {
		t.Fatalf("the reader without the field was answered %d: %s", refused.Code, refused.Body.String())
	}
	answered := overREST(ctx, t, registry, http.MethodPost, "/items:query", body)
	if answered.Code != http.StatusOK || !strings.Contains(answered.Body.String(), `"SUM:custom_fields.`+key+`":"4200"`) {
		t.Errorf("the field's reader was answered %d: %s", answered.Code, answered.Body.String())
	}
}

// UC-WRK-49 check 7 against the database: grouped by the parent, each group's head carries the
// sum over everything below it - the epic its story's 3 and the sub-task's 4 - and an actor of
// another tenant asking for the same groups is answered neither the head nor a figure.
func TestAGroupHeadCarriesItsRollupThroughREST(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	home := collectionFor(ctx, t, tenantB, authorB)
	key := "points_" + shortSuffix(t)
	points, err := domain.NewCustomFieldDefinition(domain.NewCustomFieldInput{
		ID: freshID(t), TenantID: tenantB, CollectionID: home, Key: key, Kind: domain.CustomFieldNumber,
		AppliesTo: []domain.ItemType{domain.ItemTask, domain.ItemWorkPackage, domain.ItemActivity}, Now: created,
	})
	if err != nil {
		t.Fatal(err)
	}
	epicID, storyID, subID := freshID(t), freshID(t), freshID(t)
	epic := taskIn(tenantB, authorB, home, epicID, "Epic", "a0")
	story := taskIn(tenantB, authorB, home, storyID, "Story", "b0")
	story.Type, story.ParentID, story.Path, story.Depth = domain.ItemWorkPackage, epicID, epic.ChildPath(storyID), 2
	sub := taskIn(tenantB, authorB, home, subID, "Sub-task", "c0")
	sub.Type, sub.ParentID, sub.Path, sub.Depth = domain.ItemActivity, storyID, story.ChildPath(subID), 3
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if err := fieldRepo().Insert(ctx, points); err != nil {
			return err
		}
		for _, item := range []domain.WorkItem{epic, story, sub} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing the field and the entries: %v", err)
	}
	setKey(ctx, t, tenantB, storyID, key, 3)
	setKey(ctx, t, tenantB, subID, key, 4)

	queries := parentQueries(ctx, t)
	queries.Fields = postgres.NewCustomFieldRepository()
	queries.Parts.Figures = itemRepo()
	registry, err := usecase.NewRegistry(nil, queries.Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	body := `{"scope": {"container_id": "` + home.String() + `"},
		"group_by": {"field": "parent"},
		"rollup": [{"function": "SUM", "field": "custom_fields.` + key + `"}]}`

	answered := overREST(ctx, t, registry, http.MethodPost, "/items:query", body)
	if answered.Code != http.StatusOK {
		t.Fatalf("queryItems answered %d: %s", answered.Code, answered.Body.String())
	}
	var page struct {
		Groups []struct {
			Key  *string `json:"key"`
			Head *struct {
				ID        string             `json:"id"`
				Rollup    map[string]*string `json:"rollup"`
				Truncated *bool              `json:"rollup_truncated"`
			} `json:"head"`
		} `json:"groups"`
	}
	if err := json.Unmarshal(answered.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	sums := map[string]string{}
	for _, group := range page.Groups {
		if group.Head == nil {
			continue
		}
		if group.Head.Truncated == nil || *group.Head.Truncated {
			t.Errorf("the head %s says rollup_truncated %v", group.Head.ID, group.Head.Truncated)
		}
		if sum := group.Head.Rollup["SUM:custom_fields."+key]; sum != nil {
			sums[group.Head.ID] = *sum
		}
	}
	if sums[epicID.String()] != "7" || sums[storyID.String()] != "4" {
		t.Errorf("the heads' sums %v, want the epic 7 and the story 4: %s", sums, answered.Body.String())
	}

	foreign := overRESTAs(ctx, t, registry, levelWriter(tenantA, authorA), http.MethodPost, "/items:query", body)
	if foreign.Code == http.StatusOK || strings.Contains(foreign.Body.String(), epicID.String()) ||
		strings.Contains(foreign.Body.String(), `"SUM:custom_fields.`+key) {
		t.Errorf("another tenant's actor was answered %d: %s", foreign.Code, foreign.Body.String())
	}
}
