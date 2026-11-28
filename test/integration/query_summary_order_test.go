// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// summaryKeys is a summary's row keys in the order the statement answers them; none is "".
func summaryKeys(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, field string,
	answer func(view.Aggregation) view.Aggregation,
) []string {
	t.Helper()
	aggregation, err := view.ParseAggregation(map[string]any{"function": "COUNT", "group_by": field}, "/aggregate")
	if err != nil {
		t.Fatal(err)
	}
	if aggregation, err = aggregation.Shaped(nil); err != nil {
		t.Fatal(err)
	}
	var result repository.ItemAggregateResult
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		result, err = itemRepo().Aggregate(ctx, searchIn(t, collection, nil, view.Spec{}), answer(aggregation), "UTC")
		return err
	}); err != nil {
		t.Fatalf("aggregating: %v", err)
	}
	keys := make([]string, 0, len(result.Rows))
	for _, row := range result.Rows {
		keys = append(keys, row.Group)
	}
	return keys
}

// A summary by due bucket answers its rows in the buckets' order, not as text.
func TestASummaryByDueBucketComesInTheBucketsOrder(t *testing.T) {
	ctx := context.Background()
	home := collectionFor(ctx, t, tenantB, authorB)
	today := time.Now().UTC().Truncate(24 * time.Hour)
	for _, due := range []*time.Time{nil, ptrTime(today.Add(-time.Hour)), ptrTime(today.Add(time.Hour)), ptrTime(today.Add(30 * 24 * time.Hour))} {
		id := seedTask(ctx, t, tenantB, authorB, home)
		if due == nil {
			continue
		}
		if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE work_item SET due_at = $2 WHERE id = $1`, id.String(), *due); err != nil {
			t.Fatalf("setting a due date: %v", err)
		}
	}
	keys := summaryKeys(ctx, t, tenantB, home, "due_bucket", func(a view.Aggregation) view.Aggregation {
		a.Due = view.DueMoments{Today: today, Tomorrow: today.Add(24 * time.Hour), WeekEnd: today.Add(72 * time.Hour)}
		return a
	})
	if want := []string{view.DueOverdue, "TODAY", "LATER", view.DueNone}; !slices.Equal(keys, want) {
		t.Errorf("the rows %v, want %v", keys, want)
	}
}

// A summary by level answers its rows in the ladder's rank - task, work package, activity - not
// as text.
func TestASummaryByLevelComesInTheLaddersRank(t *testing.T) {
	ctx := context.Background()
	home := collectionFor(ctx, t, tenantB, authorB)
	taskID, packageID, activityID := freshID(t), freshID(t), freshID(t)
	task := taskIn(tenantB, authorB, home, taskID, freshName(t), "a0")
	pack := taskIn(tenantB, authorB, home, packageID, freshName(t), "a0")
	pack.Type, pack.ParentID, pack.Path, pack.Depth = domain.ItemWorkPackage, taskID, task.ChildPath(packageID), 2
	activity := taskIn(tenantB, authorB, home, activityID, freshName(t), "a0")
	activity.Type, activity.ParentID, activity.Path, activity.Depth = domain.ItemActivity, packageID, pack.ChildPath(activityID), 3
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []domain.WorkItem{task, pack, activity} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	ladder := make([]view.LevelRef, 0, 3)
	for _, level := range domain.SystemLevels() {
		ladder = append(ladder, view.LevelRefOf(level))
	}
	keys := summaryKeys(ctx, t, tenantB, home, "level", func(a view.Aggregation) view.Aggregation {
		a.Levels = ladder
		return a
	})
	if want := []string{"task", "work_package", "activity"}; !slices.Equal(keys, want) {
		t.Errorf("the rows %v, want %v", keys, want)
	}
}

// A summary by the parent across places answers the keyed rows first, then UNAVAILABLE, then the
// entries without a parent - whatever the parent's id sorts as: this one begins with f.
func TestASummaryByParentAnswersUnavailableAndNoneLast(t *testing.T) {
	ctx := context.Background()
	home, hidden := collectionFor(ctx, t, tenantB, authorB), collectionFor(ctx, t, tenantB, authorB)
	epicID := shared.MustParseID("ff" + freshID(t).String()[2:])
	childID, partID, closedID, aloneID := freshID(t), freshID(t), freshID(t), freshID(t)
	epic := taskIn(tenantB, authorB, home, epicID, freshName(t), "a0")
	child := taskIn(tenantB, authorB, home, childID, freshName(t), "a1")
	child.Type, child.ParentID, child.Path, child.Depth = domain.ItemWorkPackage, epicID, epic.ChildPath(childID), 2
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []domain.WorkItem{
			epic, child, taskIn(tenantB, authorB, home, partID, freshName(t), "a2"),
			taskIn(tenantB, authorB, home, aloneID, freshName(t), "a3"),
			taskIn(tenantB, authorB, hidden, closedID, freshName(t), "a0"),
		} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		part := taskIn(tenantB, authorB, home, partID, freshName(t), "a2")
		part.PartOf = closedID
		return itemRepo().SetPartOf(ctx, part, 1)
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	keys := summaryKeys(ctx, t, tenantB, home, "parent", func(a view.Aggregation) view.Aggregation {
		a.Readable = []shared.ID{home}
		return a
	})
	if want := []string{epicID.String(), view.GroupUnavailable, ""}; !slices.Equal(keys, want) {
		t.Errorf("the rows %v, want %v", keys, want)
	}
}

func ptrTime(at time.Time) *time.Time { return &at }
