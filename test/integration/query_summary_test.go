// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// unavailableParents are the parents out of reach the summary would ask the reader about.
func unavailableParents(ctx context.Context, t *testing.T, tenant, collection shared.ID, readable []shared.ID) []shared.ID {
	t.Helper()
	var parents []shared.ID
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		parents, err = itemRepo().UnavailableParents(ctx, searchIn(t, collection, nil, view.Spec{}), readable, view.MaxGroups)
		return err
	}); err != nil {
		t.Fatalf("reading the unavailable parents: %v", err)
	}
	return parents
}

// summaryByParent counts one collection's entries per parent across places, the readable
// collections bound as the use case answers them.
func summaryByParent(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, readable, permitted []shared.ID,
) map[string]int64 {
	t.Helper()
	return summaryBy(ctx, t, tenant, collection, "parent", func(a view.Aggregation) view.Aggregation {
		a.Readable, a.Shared = readable, permitted
		return a
	})
}

// summaryBy counts one collection's entries per key of field, answered by answer.
func summaryBy(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, field string,
	answer func(view.Aggregation) view.Aggregation,
) map[string]int64 {
	t.Helper()
	aggregation, err := view.ParseAggregation(map[string]any{"function": "COUNT", "group_by": field}, "/aggregate")
	if err != nil {
		t.Fatal(err)
	}
	if aggregation, err = aggregation.Shaped(nil); err != nil {
		t.Fatal(err)
	}
	aggregation = answer(aggregation)
	var result repository.ItemAggregateResult
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		result, err = itemRepo().Aggregate(ctx, searchIn(t, collection, nil, view.Spec{}), aggregation, "UTC")
		return err
	}); err != nil {
		t.Fatalf("aggregating: %v", err)
	}
	counts := map[string]int64{}
	for _, row := range result.Rows {
		counts[row.Group] = row.Count
	}
	return counts
}

// Contract §5, choice 125 against the database: a summary by the parent across places - and by the
// ancestor on the task level, alike here - counts a
// child under its tree parent and a part under its parent in a readable collection; a part whose
// parent is out of reach is counted under UNAVAILABLE, and that parent's id is no group - unless
// the reader may read that parent itself (choice 122). Tenant A, naming B's collection, counts
// nothing.
func TestASummaryByParentCountsAnUnreadableParentAsUnavailable(t *testing.T) {
	ctx := context.Background()
	home := collectionFor(ctx, t, tenantB, authorB)
	readable, hidden := collectionFor(ctx, t, tenantB, authorB), collectionFor(ctx, t, tenantB, authorB)
	epicID, childID, nearID, farID, shownID, closedID := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	epic := taskIn(tenantB, authorB, home, epicID, freshName(t), "a0")
	child := taskIn(tenantB, authorB, home, childID, freshName(t), "a1")
	child.Type, child.ParentID, child.Path, child.Depth = domain.ItemWorkPackage, epicID, epic.ChildPath(childID), 2
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []domain.WorkItem{
			epic, child,
			taskIn(tenantB, authorB, home, nearID, freshName(t), "a2"),
			taskIn(tenantB, authorB, home, farID, freshName(t), "a3"),
			taskIn(tenantB, authorB, readable, shownID, freshName(t), "a0"),
			taskIn(tenantB, authorB, hidden, closedID, freshName(t), "a0"),
		} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		for part, parent := range map[shared.ID]shared.ID{nearID: shownID, farID: closedID} {
			next := taskIn(tenantB, authorB, home, part, freshName(t), "a2")
			next.PartOf = parent
			if err := itemRepo().SetPartOf(ctx, next, 1); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	reach := []shared.ID{home, readable}
	if parents := unavailableParents(ctx, t, tenantB, home, reach); len(parents) != 1 || parents[0] != closedID {
		t.Errorf("the unavailable parents %v, want only %s", parents, closedID)
	}
	counts := summaryByParent(ctx, t, tenantB, home, reach, nil)
	want := map[string]int64{epicID.String(): 1, shownID.String(): 1, view.GroupUnavailable: 1, "": 1}
	if len(counts) != len(want) {
		t.Fatalf("got %v, want %v", counts, want)
	}
	for key, count := range want {
		if counts[key] != count {
			t.Errorf("%q counts %d, want %d (all %v)", key, counts[key], count, counts)
		}
	}
	if _, leaked := counts[closedID.String()]; leaked {
		t.Error("the unreadable parent's id is a group")
	}

	task := view.LevelRefOf(domain.SystemLevels()[0])
	byAncestor := summaryBy(ctx, t, tenantB, home, "ancestor.task", func(a view.Aggregation) view.Aggregation {
		a.Readable, a.Levels = reach, []view.LevelRef{task}
		return a
	})
	for key, count := range want {
		if byAncestor[key] != count {
			t.Errorf("by ancestor %q counts %d, want %d (all %v)", key, byAncestor[key], count, byAncestor)
		}
	}
	byDue := summaryBy(ctx, t, tenantB, home, "due_bucket", func(a view.Aggregation) view.Aggregation {
		a.Due = view.DueMomentsOf(time.Now(), time.UTC, calendar.Date{Year: 2026, Month: time.December, Day: 4}, true)
		return a
	})
	if len(byDue) != 1 || byDue["NONE"] != 4 {
		t.Errorf("by due bucket %v, want four without a date", byDue)
	}

	if permitted := summaryByParent(ctx, t, tenantB, home, reach, []shared.ID{closedID}); permitted[closedID.String()] != 1 ||
		permitted[view.GroupUnavailable] != 0 {
		t.Errorf("a parent shared with the reader: %v", permitted)
	}

	if stranger := summaryByParent(ctx, t, tenantA, home, reach, nil); len(stranger) > 1 || stranger[""] != 0 {
		t.Errorf("tenant A counted B's entries: %v", stranger)
	}
	if parents := unavailableParents(ctx, t, tenantA, home, reach); len(parents) != 0 {
		t.Errorf("tenant A read B's parents: %v", parents)
	}
}

// Contract §5 against the database: a summary by labels counts an entry in each of its live
// labels and an entry with none - a deleted label is none - under the null key; a label no entry
// wears is no row. Tenant A, naming B's collection, counts nothing.
func TestASummaryByLabelsCountsAnEntryInEachLabel(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantB, authorB)
	both, one, bare, onlyGone := freshID(t), freshID(t), freshID(t), freshID(t)
	red, blue := labelIn(tenantB, collection, freshID(t), "Red"), labelIn(tenantB, collection, freshID(t), "Blue")
	unworn, gone := labelIn(tenantB, collection, freshID(t), "Unworn"), labelIn(tenantB, collection, freshID(t), "Gone")
	tag, err := shared.NewHLC(time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC), 1, "server")
	if err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, id := range []shared.ID{both, one, bare, onlyGone} {
			if _, err := itemRepo().Insert(ctx, taskIn(tenantB, authorB, collection, id, freshName(t), "a0")); err != nil {
				return err
			}
		}
		for _, label := range []domain.Label{red, blue, unworn, gone} {
			if err := labelRepo().Insert(ctx, label); err != nil {
				return err
			}
		}
		for _, worn := range []struct{ item, label shared.ID }{
			{both, red.ID}, {both, blue.ID}, {one, red.ID}, {onlyGone, gone.ID},
		} {
			if err := itemLabelRepo().Add(ctx, worn.item, worn.label, tag); err != nil {
				return err
			}
		}
		deleted, _, err := gone.Deleted(time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC))
		if err != nil {
			return err
		}
		return labelRepo().SetDeleted(ctx, deleted, 1)
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	none := func(a view.Aggregation) view.Aggregation { return a }
	counts := summaryBy(ctx, t, tenantB, collection, "labels", none)
	want := map[string]int64{red.ID.String(): 2, blue.ID.String(): 1, "": 2}
	if len(counts) != len(want) {
		t.Fatalf("got %v, want %v", counts, want)
	}
	for key, count := range want {
		if counts[key] != count {
			t.Errorf("%q counts %d, want %d (all %v)", key, counts[key], count, counts)
		}
	}
	if stranger := summaryBy(ctx, t, tenantA, collection, "labels", none); len(stranger) > 1 || stranger[""] != 0 {
		t.Errorf("tenant A counted B's entries: %v", stranger)
	}
}

// Contract §5 against the database: a summary by a MULTI_SELECT field counts an entry in each
// option it holds; an option no entry holds is no row, and an entry holding none of the options -
// nothing, or a value no option offers - counts under the null key. Tenant A counts nothing.
func TestASummaryBySeveralChoicesCountsAnEntryInEachOption(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	key := "tags_" + shortSuffix(t)
	definedField(ctx, t, tenantB, collection, key, domain.CustomFieldMultiSelect, "urgent", "later", "never")
	both := seedTask(ctx, t, tenantB, authorB, collection)
	onlyLater := seedTask(ctx, t, tenantB, authorB, collection)
	seedTask(ctx, t, tenantB, authorB, collection)
	stale := seedTask(ctx, t, tenantB, authorB, collection)
	setKey(ctx, t, tenantB, both, key, []any{"later", "urgent"})
	setKey(ctx, t, tenantB, onlyLater, key, []any{"later"})
	setKey(ctx, t, tenantB, stale, key, []any{"withdrawn"})

	options := func(a view.Aggregation) view.Aggregation {
		a.GroupBy.Custom = view.ShapeOf([]domain.CustomFieldKind{domain.CustomFieldMultiSelect})
		a.Options = []string{"urgent", "later", "never"}
		return a
	}
	counts := summaryBy(ctx, t, tenantB, collection, "custom_fields."+key, options)
	want := map[string]int64{"urgent": 1, "later": 2, "": 2}
	if len(counts) != len(want) {
		t.Fatalf("got %v, want %v", counts, want)
	}
	for group, count := range want {
		if counts[group] != count {
			t.Errorf("%q counts %d, want %d (all %v)", group, counts[group], count, counts)
		}
	}
	if stranger := summaryBy(ctx, t, tenantA, collection, "custom_fields."+key, options); len(stranger) > 1 || stranger[""] != 0 {
		t.Errorf("tenant A counted B's entries: %v", stranger)
	}
}
