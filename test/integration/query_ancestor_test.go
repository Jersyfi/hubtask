// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

// Data §8.3 against the database, choice 123: `ancestor.<key>` compares the nearest ancestor on the
// level - in the tree, the deepest one decides; a part follows its parent in another place one hop,
// and only for a reader of the parent's collection. That reader's part stands in UNAVAILABLE and
// is neither matched by the ancestor nor *Without <level>*; an entry with no ancestor on the level
// is. Tenant A gets nothing.
func TestTheAncestorOnALevelFiltersAndGroupsForItsReader(t *testing.T) {
	ctx := context.Background()
	registry := partOfCatalogueFor(ctx, t)
	seeded := seedReadersOfAParent(ctx, t, registry)
	admin := adminPool(ctx, t)
	var level string
	if err := admin.QueryRow(ctx, `SELECT level FROM work_item WHERE id = $1`, seeded.epic).Scan(&level); err != nil {
		t.Fatalf("reading the epic's level: %v", err)
	}
	epic := shared.MustParseID(seeded.epic)
	inner, leaf, loose := freshID(t), freshID(t), freshID(t)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		parent, err := itemRepo().Find(ctx, epic)
		if err != nil {
			return err
		}
		nested := taskIn(tenantB, authorB, seeded.home, inner, freshName(t), "n0")
		nested.ParentID, nested.Path, nested.Depth, nested.Level = epic, parent.ChildPath(inner), parent.Depth+1, level
		if _, err := itemRepo().Insert(ctx, nested); err != nil {
			return err
		}
		child := taskIn(tenantB, authorB, seeded.home, leaf, freshName(t), "n1")
		child.ParentID, child.Path, child.Depth = inner, nested.ChildPath(leaf), nested.Depth+1
		if _, err := itemRepo().Insert(ctx, child); err != nil {
			return err
		}
		_, err = itemRepo().Insert(ctx, taskIn(tenantB, authorB, seeded.away, loose, freshName(t), "z0"))
		return err
	}); err != nil {
		t.Fatalf("seeding the tree: %v", err)
	}
	queries := parentQueries(ctx, t)
	field := view.AncestorPrefix + level
	owner, reader := levelWriter(tenantB, authorB), levelWriter(tenantB, seeded.reader)
	matched := func(actor any, collection shared.ID, op string, value any) []string {
		filter := map[string]any{"field": field, "op": op}
		if value != nil {
			filter["value"] = value
		}
		result := queryAs(ctx, t, queries, owner, collection, filter, nil)
		if actor == "reader" {
			result = queryAs(ctx, t, queries, reader, collection, filter, nil)
		}
		ids := []string{}
		for _, item := range result.Items {
			ids = append(ids, item.ID.String())
		}
		return ids
	}

	if got := matched("owner", seeded.away, "EQ", seeded.epic); len(got) != 1 || got[0] != seeded.task {
		t.Errorf("the owner's part under the epic: %v", got)
	}
	if got := matched("owner", seeded.home, "EQ", inner.String()); len(got) != 1 || got[0] != leaf.String() {
		t.Errorf("the nearest epic does not decide: %v", got)
	}
	if got := matched("owner", seeded.home, "EQ", seeded.epic); len(got) != 1 || got[0] != inner.String() {
		t.Errorf("the outer epic's own entries: %v", got)
	}
	if got := matched("reader", seeded.away, "EQ", seeded.epic); len(got) != 0 {
		t.Errorf("a reader without the parent's collection matches %v", got)
	}
	if got := matched("reader", seeded.away, "IS_NULL", nil); len(got) != 1 || got[0] != loose.String() {
		t.Errorf("without the level, the reader reads %v", got)
	}

	ownerGroups := groupsAs(ctx, t, queries, owner, seeded.away, field)
	group, head := headOf(ownerGroups, seeded.epic)
	if group == nil || head == nil || head["title"] != "Secret epic" {
		t.Fatalf("the owner reads the keys %v", keysOfGroups(ownerGroups))
	}
	if last := ownerGroups[len(ownerGroups)-1]; last["key"] != nil {
		t.Errorf("the entries without the level do not come last: %v", keysOfGroups(ownerGroups))
	}
	readerGroups := groupsAs(ctx, t, queries, reader, seeded.away, field)
	if len(readerGroups) != 2 || readerGroups[0]["key"] != view.GroupUnavailable || readerGroups[1]["key"] != nil {
		t.Fatalf("the reader reads the keys %v", keysOfGroups(readerGroups))
	}
	if rows, _ := readerGroups[0]["data"].([]usecase.Output); len(rows) != 1 || rows[0]["id"] != seeded.task {
		t.Errorf("the unavailable group holds %v", rows)
	}
	if text := fmt.Sprint(readerGroups); strings.Contains(text, seeded.epic) || strings.Contains(text, "Secret epic") {
		t.Errorf("the parent reached the reader")
	}
	if _, err := queries.Descriptor().Handler.Invoke(ctx, levelWriter(tenantA, authorA), usecase.Input{
		"scope_container_id": seeded.away.String(), "group_by": map[string]any{"field": field},
	}); err == nil {
		t.Errorf("tenant A grouped B's collection")
	}
}
