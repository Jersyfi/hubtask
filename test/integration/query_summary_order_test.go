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

func ptrTime(at time.Time) *time.Time { return &at }
