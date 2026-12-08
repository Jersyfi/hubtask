// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// parentQuery groups one collection's entries, at every depth, by their tree parent.
func parentQuery(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, cursor string,
) repository.ItemQueryResult {
	t.Helper()
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	group := map[string]any{"field": "parent_id", "limit_per_group": 50.0}
	if cursor != "" {
		group["groups_cursor"] = cursor
	}
	grouping, err := view.ParseGroupBy(group, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	var result repository.ItemQueryResult
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		result, err = itemRepo().Query(ctx, repository.ItemSearch{
			Anchor: repository.Anchor{
				Kind: repository.AnchorCollection, CollectionID: collection, IncludeDescendants: true,
			},
			Spec: view.Spec{Sort: terms, GroupBy: grouping, Size: 50},
		})
		return err
	}); err != nil {
		t.Fatalf("the query failed: %v", err)
	}
	return result
}

// Contract §5, data.md §8.3 against the database: grouped by parent, a response holds at most
// MaxGroups groups in their head's manual order, groups_page continues them, and the entries
// without a parent come once, on the page whose next is null. Tenant A, naming B's collection,
// reads no group.
func TestAGroupingByParentPagesItsGroups(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantB, authorB)
	parents := make([]shared.ID, view.MaxGroups+1)
	children := make([]shared.ID, len(parents))
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for i := range parents {
			parents[i], children[i] = freshID(t), freshID(t)
			// Written in reverse, so that only the order key orders the groups.
			key := fmt.Sprintf("a%03d", len(parents)-1-i)
			parent := taskIn(tenantB, authorB, collection, parents[i], freshName(t), key)
			child := taskIn(tenantB, authorB, collection, children[i], freshName(t), "a0")
			child.ParentID, child.Path, child.Depth = parents[i], parent.ChildPath(children[i]), 2
			for _, item := range []domain.WorkItem{parent, child} {
				if _, err := itemRepo().Insert(ctx, item); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	first := parentQuery(ctx, t, tenantB, collection, "")
	if len(first.Groups) != view.MaxGroups || !first.GroupsInfo.HasMore || first.GroupsInfo.NextCursor == "" {
		t.Fatalf("the first page holds %d groups, walk %+v", len(first.Groups), first.GroupsInfo)
	}
	// The last parent written has the first order key.
	for i, group := range first.Groups {
		head := parents[len(parents)-1-i]
		if group.Absent || group.Key != head.String() || !sameEntries(group.Items, children[len(parents)-1-i]) {
			t.Fatalf("group %d is %s holding %v, want %s", i, group.Key, entryIDs(group.Items), head)
		}
	}

	second := parentQuery(ctx, t, tenantB, collection, first.GroupsInfo.NextCursor)
	if second.GroupsInfo.HasMore || len(second.Groups) != 2 {
		t.Fatalf("the second page holds %+v, walk %+v", second.Groups, second.GroupsInfo)
	}
	if second.Groups[0].Key != parents[0].String() || !sameEntries(second.Groups[0].Items, children[0]) {
		t.Errorf("the last group is %s holding %v", second.Groups[0].Key, entryIDs(second.Groups[0].Items))
	}
	without := second.Groups[1]
	if !without.Absent || len(without.Items) != 50 || !without.Info.HasMore {
		t.Errorf("the entries without a parent: absent %v, %d rows, more %v",
			without.Absent, len(without.Items), without.Info.HasMore)
	}

	stranger := parentQuery(ctx, t, tenantA, collection, "")
	if len(stranger.Groups) != 0 || stranger.GroupsInfo.HasMore {
		t.Errorf("tenant A read B's groups: %+v", stranger.Groups)
	}
}
