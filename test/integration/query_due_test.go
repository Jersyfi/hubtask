// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

var queryDueMoments = view.DueMoments{
	Today:    time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
	Tomorrow: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC),
	WeekEnd:  time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
}

// dueQuery groups one collection's entries by due bucket, or filters them by one.
func dueQuery(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, filter map[string]any,
) repository.ItemQueryResult {
	t.Helper()
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	spec := view.Spec{Sort: terms, Size: 50, Count: view.CountExact}
	if filter == nil {
		if spec.GroupBy, err = view.ParseGroupBy(map[string]any{"field": "due_bucket"}, "/group_by"); err != nil {
			t.Fatal(err)
		}
	} else if spec.Filter, err = view.ParseFilter(filter, "/filter"); err != nil {
		t.Fatal(err)
	}
	var result repository.ItemQueryResult
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		result, err = itemRepo().Query(ctx, repository.ItemSearch{
			Anchor: repository.Anchor{Kind: repository.AnchorCollection, CollectionID: collection},
			Spec:   spec.AnswerDue(queryDueMoments),
		})
		return err
	}); err != nil {
		t.Fatalf("the query failed: %v", err)
	}
	return result
}

// Contract §5, data.md §8.3, choice 130 against the database: grouped by due bucket, the five
// buckets come in their order, each a due_at range, a completed entry due before today among
// OVERDUE, each counted; a filter by a bucket keeps its range. Tenant A, naming B's collection,
// reads nothing.
func TestAGroupingByDueBucketCutsTheDueDates(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantB, authorB)
	overdue, doneLate, today, thisWeek, later, none := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	due := map[shared.ID]time.Time{
		overdue:  queryDueMoments.Today.Add(-time.Minute),
		doneLate: queryDueMoments.Today.Add(-48 * time.Hour),
		today:    queryDueMoments.Today,
		thisWeek: queryDueMoments.Tomorrow.Add(9 * time.Hour),
		later:    queryDueMoments.WeekEnd,
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, id := range []shared.ID{overdue, doneLate, today, thisWeek, later, none} {
			item := taskIn(tenantB, authorB, collection, id, freshName(t), "a0")
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
			at, dated := due[id]
			if !dated {
				continue
			}
			item.Due = &domain.DueDate{At: at}
			if err := itemRepo().SetDueDate(ctx, item, 1); err != nil {
				return err
			}
			if id == doneLate {
				item.Completion = domain.Completion{IsCompleted: true, CompletedAt: &created, CompletedBy: authorB}
				if err := itemRepo().SetCompletion(ctx, item, 2); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	grouped := dueQuery(ctx, t, tenantB, collection, nil)
	want := []struct {
		key     string
		entries []shared.ID
	}{
		{view.DueOverdue, []shared.ID{overdue, doneLate}}, {view.DueToday, []shared.ID{today}},
		{view.DueThisWeek, []shared.ID{thisWeek}}, {view.DueLater, []shared.ID{later}},
		{view.DueNone, []shared.ID{none}},
	}
	if len(grouped.Groups) != len(want) || grouped.Total != 6 {
		t.Fatalf("got %d groups, total %d: %+v", len(grouped.Groups), grouped.Total, grouped.Groups)
	}
	for i, group := range grouped.Groups {
		if group.Key != want[i].key || group.Absent || !sameEntries(group.Items, want[i].entries...) ||
			group.Total != len(want[i].entries) {
			t.Errorf("group %d is %s (absent %v, total %d) holding %v, want %s", i, group.Key, group.Absent,
				group.Total, entryIDs(group.Items), want[i].key)
		}
	}

	filtered := dueQuery(ctx, t, tenantB, collection,
		map[string]any{"field": "due_bucket", "op": "IN", "value": []any{"OVERDUE", "NONE"}})
	if !sameEntries(filtered.Items, overdue, doneLate, none) {
		t.Errorf("OVERDUE or NONE kept %v", entryIDs(filtered.Items))
	}

	stranger := dueQuery(ctx, t, tenantA, collection, nil)
	if len(stranger.Groups) != 0 || stranger.Total != 0 {
		t.Errorf("tenant A read B's buckets: %+v", stranger.Groups)
	}
}
