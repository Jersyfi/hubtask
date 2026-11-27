// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// parentQueries is QueryItems on the real adapters, the readable collections wired.
func parentQueries(ctx context.Context, t *testing.T) work.QueryItems {
	t.Helper()
	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	fixed := portclock.Fixed(created)
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork,
		Audit: postgres.NewAuditSink(clockadapter.NewUUIDv7(clockadapter.System{})), Clock: fixed,
	}
	return work.QueryItems{
		Items: itemRepo(), Containers: containerRepo(), Collections: containerRepo(),
		Authorizer: authorizer, Reader: authorizer, UnitOfWork: unitOfWork, Clock: fixed,
		Levels: postgres.NewLevelRepository(),
	}
}

// queryAs runs one query on a collection as the actor; filter and group are the request's members.
func queryAs(
	ctx context.Context, t *testing.T, queries work.QueryItems, actor appshared.ActorContext,
	collection shared.ID, filter, group map[string]any,
) repository.ItemQueryResult {
	t.Helper()
	var node *view.Node
	if filter != nil {
		parsed, err := view.ParseFilter(filter, "/filter")
		if err != nil {
			t.Fatal(err)
		}
		node = parsed
	}
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	spec := view.Spec{
		Scope:  view.Scope{ContainerID: collection, IncludeDescendants: true},
		Filter: node, Sort: terms, Size: 50,
	}
	if group != nil {
		if spec.GroupBy, err = view.ParseGroupBy(group, "/group_by"); err != nil {
			t.Fatal(err)
		}
	}
	result, err := queries.Execute(ctx, actor, spec)
	if err != nil {
		t.Fatalf("the query failed: %v", err)
	}
	return result
}

// Choice 117 against the database: `parent.any: <id>` matches a part only for a reader who may
// read its parent's collection. A reader of the part's collection alone learns nothing of which
// entries name that parent; the owner, who reads both, gets the part. Tenant A gets nothing.
func TestTheParentAcrossPlacesMatchesAPartOnlyForAReaderOfItsParent(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	queries := parentQueries(ctx, t)
	filter := map[string]any{"field": "parent", "op": "EQ", "value": seeded.epic}

	owner := queryAs(ctx, t, queries, levelWriter(tenantB, authorB), seeded.away, filter, nil)
	if len(owner.Items) != 1 || owner.Items[0].ID.String() != seeded.task {
		t.Fatalf("the owner reads %v, want the part %s", entryIDs(owner.Items), seeded.task)
	}
	second := queryAs(ctx, t, queries, levelWriter(tenantB, seeded.reader), seeded.away, filter, nil)
	if len(second.Items) != 0 {
		t.Errorf("a reader without the parent's collection reads %v", entryIDs(second.Items))
	}
	every := queryAs(ctx, t, queries, levelWriter(tenantB, seeded.reader), seeded.away, nil, nil)
	if len(every.Items) != 1 {
		t.Errorf("the reader does not read the part itself: %v", entryIDs(every.Items))
	}
	if _, err := queries.Execute(ctx, levelWriter(tenantA, authorA), view.Spec{
		Scope: view.Scope{ContainerID: seeded.away, IncludeDescendants: true},
	}); err == nil {
		t.Errorf("tenant A queried B's collection")
	}
}
