// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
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
		Parts: work.PartsReading{
			Items: itemRepo(), Parts: itemRepo(), Batch: itemRepo(), Containers: containerRepo(),
			Anchored: authorizer, Reader: authorizer, UnitOfWork: unitOfWork,
		},
	}
}

// childrenOf writes children under a parent of B's, the first of them done.
func childrenOf(ctx context.Context, t *testing.T, collection shared.ID, parent string, count int) {
	t.Helper()
	parentID := shared.MustParseID(parent)
	var done shared.ID
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := itemRepo().Find(ctx, parentID)
		if err != nil {
			return err
		}
		for i := range count {
			id := freshID(t)
			child := taskIn(tenantB, authorB, collection, id, freshName(t), "b"+strconv.Itoa(i))
			child.ParentID, child.Path, child.Depth = parentID, found.ChildPath(id), found.Depth+1
			if i == 0 {
				done = id
			}
			if _, err := itemRepo().Insert(ctx, child); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding the children: %v", err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE work_item SET is_completed = true, completed_at = $2,
		completed_by = $3 WHERE id = $1`, done.String(), created, authorB.String()); err != nil {
		t.Fatalf("completing a child: %v", err)
	}
}

// groupsAs runs a grouped query through the use case's own answer, as the doors receive it.
func groupsAs(
	ctx context.Context, t *testing.T, queries work.QueryItems, actor appshared.ActorContext,
	collection shared.ID, field string,
) []usecase.Output {
	t.Helper()
	out, err := queries.Descriptor().Handler.Invoke(ctx, actor, usecase.Input{
		"scope_container_id": collection.String(),
		"group_by":           map[string]any{"field": field, "limit_per_group": 50.0},
	})
	if err != nil {
		t.Fatalf("the grouped query failed: %v", err)
	}
	groups, _ := out["groups"].([]usecase.Output)
	return groups
}

// headOf answers the group keyed key and its head.
func headOf(groups []usecase.Output, key string) (usecase.Output, usecase.Output) {
	for _, group := range groups {
		if group["key"] == key {
			head, _ := group["head"].(usecase.Output)
			return group, head
		}
	}
	return nil, nil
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

// Against the database: `parent.any: <id>` matches a part only for a reader who may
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

// Contract §5, data.md §8.4 against the database: grouped by parent_id, each group answers its
// head as the reader sees it, with its progress counted per reader - the owner counts the children
// and the part in another place, a reader of the head's collection alone the children only. The
// group of entries without a parent answers no head.
func TestAGroupByParentAnswersItsHeadWithTheReadersProgress(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	childrenOf(ctx, t, seeded.home, seeded.epic, 2)
	queries := parentQueries(ctx, t)

	for _, reader := range []struct {
		name  string
		actor appshared.ActorContext
		total int
	}{
		{"the owner", levelWriter(tenantB, authorB), 3},
		{"a reader of the head's collection alone", levelWriter(tenantB, seeded.homeReader), 2},
	} {
		groups := groupsAs(ctx, t, queries, reader.actor, seeded.home, "parent_id")
		group, head := headOf(groups, seeded.epic)
		if group == nil || head == nil {
			t.Fatalf("%s: no group of the epic with a head among %d groups", reader.name, len(groups))
		}
		progress, _ := head["progress"].(map[string]any)
		if head["id"] != seeded.epic || head["title"] != "Secret epic" || head["available"] != true ||
			progress["done"] != 1 || progress["total"] != reader.total {
			t.Errorf("%s reads the head %v", reader.name, head)
		}
		for _, other := range groups {
			if other["key"] == nil && other["head"] != nil {
				t.Errorf("%s: the group without a parent answers head %v", reader.name, other["head"])
			}
		}
	}
	if _, err := queries.Descriptor().Handler.Invoke(ctx, levelWriter(tenantA, authorA), usecase.Input{
		"scope_container_id": seeded.home.String(), "group_by": map[string]any{"field": "parent_id"},
	}); err == nil {
		t.Errorf("tenant A read B's heads")
	}
}

// Contract §5, data.md §8.3 against the database: grouped by the parent across places, the owner
// reads the part under its parent's group with the head; a reader of the part's collection alone
// reads it in the one UNAVAILABLE group, without a head, before the entries without a parent - and
// no id, title or progress of that parent reaches them.
func TestAGroupByTheParentAcrossPlacesHidesAnUnreadableParent(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, taskIn(tenantB, authorB, seeded.away, freshID(t), freshName(t), "z0"))
		return err
	}); err != nil {
		t.Fatalf("seeding an entry without a parent: %v", err)
	}
	queries := parentQueries(ctx, t)

	owner := groupsAs(ctx, t, queries, levelWriter(tenantB, authorB), seeded.away, "parent")
	if group, head := headOf(owner, seeded.epic); group == nil || head == nil || head["title"] != "Secret epic" {
		t.Fatalf("the owner reads no group of the epic with its head among %d groups", len(owner))
	}

	second := groupsAs(ctx, t, queries, levelWriter(tenantB, seeded.reader), seeded.away, "parent")
	if len(second) != 2 || second[0]["key"] != view.GroupUnavailable || second[1]["key"] != nil {
		t.Fatalf("the second reader reads the keys %v", keysOfGroups(second))
	}
	if second[0]["head"] != nil {
		t.Errorf("the unavailable group answers head %v", second[0]["head"])
	}
	if rows, _ := second[0]["data"].([]usecase.Output); len(rows) != 1 || rows[0]["id"] != seeded.task {
		t.Errorf("the unavailable group holds %v", rows)
	}
	if text := fmt.Sprint(second); strings.Contains(text, seeded.epic) || strings.Contains(text, "Secret epic") {
		t.Errorf("the parent reached the second reader")
	}
}

func keysOfGroups(groups []usecase.Output) []any {
	keys := make([]any, 0, len(groups))
	for _, group := range groups {
		keys = append(keys, group["key"])
	}
	return keys
}

// Against the database: a reader who cannot read the parent's collection but
// holds a share of the parent itself sees it as S1 shows it - the part under the parent's group with
// its head, and `parent.any: <id>` matching the part. A reader without the share still reads the
// part in UNAVAILABLE and nothing through the filter.
func TestAParentSharedByItemHeadsItsGroupAndMatches(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	account := freshID(t)
	admin := adminPool(ctx, t)
	if _, err := admin.Exec(ctx, `INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Shared reader')`,
		account.String(), tenantB.String()); err != nil {
		t.Fatalf("seeding the shared reader: %v", err)
	}
	for _, grant := range []struct{ scope, id string }{{"HUB", ""}, {"ITEM", seeded.epic}} {
		id := grant.id
		if grant.scope == "HUB" {
			if err := read(ctx, t, tenantB, func(ctx context.Context) error {
				found, err := containerRepo().Find(ctx, seeded.away)
				id = found.ParentID.String()
				return err
			}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := admin.Exec(ctx, `INSERT INTO membership (id, tenant_id, account_id, scope_type, scope_id, role)
			VALUES ($1, $2, $3, $4, $5, 'VIEWER')`, freshID(t).String(), tenantB.String(), account.String(),
			grant.scope, id); err != nil {
			t.Fatalf("granting %s: %v", grant.scope, err)
		}
	}
	queries := parentQueries(ctx, t)
	sharer := levelWriter(tenantB, account)

	groups := groupsAs(ctx, t, queries, sharer, seeded.away, "parent")
	group, head := headOf(groups, seeded.epic)
	if group == nil || head == nil || head["title"] != "Secret epic" {
		t.Fatalf("the shared reader reads the keys %v", keysOfGroups(groups))
	}
	if rows, _ := group["data"].([]usecase.Output); len(rows) != 1 || rows[0]["id"] != seeded.task {
		t.Errorf("the parent's group holds %v", rows)
	}
	for _, other := range groups {
		if other["key"] == view.GroupUnavailable {
			t.Errorf("an unavailable group remains: %v", other)
		}
	}
	filter := map[string]any{"field": "parent", "op": "EQ", "value": seeded.epic}
	if matched := queryAs(ctx, t, queries, sharer, seeded.away, filter, nil); len(matched.Items) != 1 ||
		matched.Items[0].ID.String() != seeded.task {
		t.Errorf("the shared reader matches %v through parent.any", entryIDs(matched.Items))
	}

	second := groupsAs(ctx, t, queries, levelWriter(tenantB, seeded.reader), seeded.away, "parent")
	if len(second) != 1 || second[0]["key"] != view.GroupUnavailable {
		t.Errorf("the reader without the share reads the keys %v", keysOfGroups(second))
	}
	if matched := queryAs(ctx, t, queries, levelWriter(tenantB, seeded.reader), seeded.away, filter, nil); len(matched.Items) != 0 {
		t.Errorf("the reader without the share matches %v", entryIDs(matched.Items))
	}
}

// api-guidelines.md, `group_by`, as the web app's list grouped by parent pages one group: a
// group's cursor, with the parent as the filter, continues that group - the children in the
// parent's own collection and the parts in another place alike - and nothing before the cursor.
func TestAGroupByTheParentIsContinuedByTheParentAndItsCursor(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	childrenOf(ctx, t, seeded.home, seeded.epic, 3)
	for range 2 {
		createdID(t, overREST(ctx, t, registry, http.MethodPost, "/items",
			`{"type":"TASK","collection_id":"`+seeded.away.String()+`","part_of_id":"`+seeded.epic+`","title":"Part"}`).Body.String())
	}
	queries := parentQueries(ctx, t)
	owner := levelWriter(tenantB, authorB)
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	grouping, err := view.ParseGroupBy(map[string]any{"field": "parent", "limit_per_group": 1.0}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	filter, err := view.ParseFilter(map[string]any{"field": "parent", "op": "EQ", "value": seeded.epic}, "/filter")
	if err != nil {
		t.Fatal(err)
	}

	for _, place := range []struct {
		name       string
		collection shared.ID
		rows       int
	}{{"the children", seeded.home, 3}, {"the parts in another place", seeded.away, 3}} {
		scope := view.Scope{ContainerID: place.collection, IncludeDescendants: true}
		grouped, err := queries.Execute(ctx, owner, view.Spec{Scope: scope, Sort: terms, GroupBy: grouping})
		if err != nil {
			t.Fatalf("%s: the grouped query failed: %v", place.name, err)
		}
		var first repository.ItemGroup
		for _, group := range grouped.Groups {
			if group.Key == seeded.epic {
				first = group
			}
		}
		if len(first.Items) != 1 || !first.Info.HasMore || first.Info.NextCursor == "" {
			t.Fatalf("%s: the epic's group holds %d rows, more %v", place.name, len(first.Items), first.Info.HasMore)
		}

		continued, err := queries.Execute(ctx, owner, view.Spec{Scope: scope, Sort: terms, Filter: filter, Cursor: first.Info.NextCursor, Size: 50})
		if err != nil {
			t.Fatalf("%s: continuing the group failed: %v", place.name, err)
		}
		if len(continued.Items) != place.rows-1 || continued.Info.HasMore {
			t.Errorf("%s: the continuation answers %d rows, more %v; want %d", place.name, len(continued.Items), continued.Info.HasMore, place.rows-1)
		}
		for _, item := range continued.Items {
			if item.ID == first.Items[0].ID {
				t.Errorf("%s: the continuation answers the row before its cursor", place.name)
			}
		}
	}
}
