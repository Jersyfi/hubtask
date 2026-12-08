// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// labelsQuery groups one collection's entries by their labels.
func labelsQuery(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, cursor string,
) repository.ItemQueryResult {
	t.Helper()
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	group := map[string]any{"field": "labels", "limit_per_group": 50.0}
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

// Contract §5, data.md §8.3 against the database: grouped by labels, an entry stands in the group
// of each of its live labels, the groups come in the labels' name order, at most MaxGroups a page,
// and *No label* - a deleted label is none - comes once, on the page whose next is null. A label
// no entry carries is no group. Tenant A, naming B's collection, reads no group.
func TestAGroupingByLabelsPagesItsLabels(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantB, authorB)
	wearer, bare, onlyGone := freshID(t), freshID(t), freshID(t)
	labels := make([]domain.Label, view.MaxGroups+1)
	tag, err := shared.NewHLC(time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC), 1, "server")
	if err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, id := range []shared.ID{wearer, bare, onlyGone} {
			if _, err := itemRepo().Insert(ctx, taskIn(tenantB, authorB, collection, id, freshName(t), "a0")); err != nil {
				return err
			}
		}
		// Written in reverse, so that only the name orders the groups.
		for i := len(labels) - 1; i >= 0; i-- {
			labels[i] = labelIn(tenantB, collection, freshID(t), fmt.Sprintf("L%03d", i))
			if err := labelRepo().Insert(ctx, labels[i]); err != nil {
				return err
			}
			if err := itemLabelRepo().Add(ctx, wearer, labels[i].ID, tag); err != nil {
				return err
			}
		}
		if err := labelRepo().Insert(ctx, labelIn(tenantB, collection, freshID(t), "Unworn")); err != nil {
			return err
		}
		gone := labelIn(tenantB, collection, freshID(t), "Gone")
		if err := labelRepo().Insert(ctx, gone); err != nil {
			return err
		}
		if err := itemLabelRepo().Add(ctx, onlyGone, gone.ID, tag); err != nil {
			return err
		}
		deleted, _, err := gone.Deleted(time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC))
		if err != nil {
			return err
		}
		return labelRepo().SetDeleted(ctx, deleted, 1)
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	first := labelsQuery(ctx, t, tenantB, collection, "")
	if len(first.Groups) != view.MaxGroups || !first.GroupsInfo.HasMore || first.GroupsInfo.NextCursor == "" {
		t.Fatalf("the first page holds %d groups, walk %+v", len(first.Groups), first.GroupsInfo)
	}
	for i, group := range first.Groups {
		if group.Absent || group.Key != labels[i].ID.String() || !sameEntries(group.Items, wearer) {
			t.Fatalf("group %d is %s holding %v, want %s", i, group.Key, entryIDs(group.Items), labels[i].ID)
		}
	}

	second := labelsQuery(ctx, t, tenantB, collection, first.GroupsInfo.NextCursor)
	if second.GroupsInfo.HasMore || len(second.Groups) != 2 {
		t.Fatalf("the second page holds %+v, walk %+v", second.Groups, second.GroupsInfo)
	}
	last := labels[len(labels)-1]
	if second.Groups[0].Key != last.ID.String() || !sameEntries(second.Groups[0].Items, wearer) {
		t.Errorf("the last group is %s holding %v", second.Groups[0].Key, entryIDs(second.Groups[0].Items))
	}
	if without := second.Groups[1]; !without.Absent || !sameEntries(without.Items, bare, onlyGone) {
		t.Errorf("no label: absent %v, key %q, holding %v", without.Absent, without.Key, entryIDs(without.Items))
	}

	stranger := labelsQuery(ctx, t, tenantA, collection, "")
	if len(stranger.Groups) != 0 || stranger.GroupsInfo.HasMore {
		t.Errorf("tenant A read B's groups: %+v", stranger.Groups)
	}
}
