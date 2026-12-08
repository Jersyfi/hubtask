// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// levelQuery runs a query over one collection with its level leaves and grouping answered from
// the tenant's levels, as the read use cases answer them (work.answerLevels).
func levelQuery(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, descendants bool, filter, group any,
) repository.ItemQueryResult {
	t.Helper()
	node, err := view.ParseFilter(filter, "/filter")
	if err != nil {
		t.Fatal(err)
	}
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	grouping, err := view.ParseGroupBy(group, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	spec := view.Spec{Filter: node, Sort: terms, GroupBy: grouping, Size: 50, Count: view.CountExact}

	var result repository.ItemQueryResult
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		rows, err := postgres.NewLevelRepository().List(ctx)
		if err != nil {
			return err
		}
		var refs []view.LevelRef
		for _, level := range domain.NewRankOrder(rows).Levels() {
			refs = append(refs, view.LevelRefOf(level))
		}
		result, err = itemRepo().Query(ctx, repository.ItemSearch{
			Anchor: repository.Anchor{
				Kind: repository.AnchorCollection, CollectionID: collection, IncludeDescendants: descendants,
			},
			Spec: spec.AnswerLevels(refs, refs),
		})
		return err
	}); err != nil {
		t.Fatalf("the query failed: %v", err)
	}
	return result
}

func sameEntries(got []domain.WorkItem, want ...shared.ID) bool {
	ids := entryIDs(got)
	slices.Sort(ids)
	slices.Sort(want)
	return slices.Equal(ids, want)
}

// UC-WRK-47, contract §5, data §8.1 against the database: `level` keeps the entries of a level -
// the workspace's own by its key, a system level by its shape and no stored key; a collection's
// list on a chosen level reads it at every depth and without one its top entries; a key no level
// has matches nothing; the groups by level come in rank order. Tenant A, naming B's collection and
// B's level, reads nothing.
func TestTheQueryFiltersAndGroupsByTheLevel(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	equal := func(key string) map[string]any { return map[string]any{"field": "level", "op": "EQ", "value": key} }

	epics := levelQuery(ctx, t, tenantB, f.collection, false, equal(f.epic), nil)
	if !sameEntries(epics.Items, f.epicA, f.epicB) || epics.Items[0].Level != f.epic {
		t.Errorf("level %s answered %v", f.epic, entryIDs(epics.Items))
	}
	tasks := levelQuery(ctx, t, tenantB, f.collection, false, equal("task"), nil)
	if !sameEntries(tasks.Items, f.task, f.taskUnderA) {
		t.Errorf("the task level at every depth answered %v", entryIDs(tasks.Items))
	}
	roots := levelQuery(ctx, t, tenantB, f.collection, false, nil, nil)
	if !sameEntries(roots.Items, f.epicA, f.epicB, f.task) {
		t.Errorf("the list without a level answered %v", entryIDs(roots.Items))
	}
	notEpics := levelQuery(ctx, t, tenantB, f.collection, false,
		map[string]any{"field": "level", "op": "NEQ", "value": f.epic}, nil)
	if !sameEntries(notEpics.Items, f.task) {
		t.Errorf("the top entries off level %s answered %v", f.epic, entryIDs(notEpics.Items))
	}
	nothing := levelQuery(ctx, t, tenantB, f.collection, true,
		map[string]any{"field": "level", "op": "IN", "value": []any{"no_such_level"}}, nil)
	if len(nothing.Items) != 0 {
		t.Errorf("a key no level has answered %v", entryIDs(nothing.Items))
	}

	byLevel := levelQuery(ctx, t, tenantB, f.collection, true, nil, map[string]any{"field": "level"})
	if len(byLevel.Groups) != 2 || byLevel.Groups[0].Key != f.epic || byLevel.Groups[1].Key != "task" {
		t.Fatalf("the groups by level are %+v", byLevel.Groups)
	}
	if byLevel.Groups[0].Total != 2 || byLevel.Groups[1].Total != 2 ||
		!sameEntries(byLevel.Groups[1].Items, f.task, f.taskUnderA) {
		t.Errorf("the groups by level hold %+v", byLevel.Groups)
	}

	stranger := levelQuery(ctx, t, tenantA, f.collection, true, equal(f.epic), map[string]any{"field": "level"})
	if len(stranger.Items) != 0 || len(stranger.Groups) != 0 {
		t.Errorf("tenant A read B's level: %v, %+v", entryIDs(stranger.Items), stranger.Groups)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		rows, err := postgres.NewLevelRepository().List(ctx)
		if slices.ContainsFunc(rows, func(l domain.LevelDefinition) bool { return l.Key == f.epic }) {
			t.Errorf("tenant A lists B's level %s", f.epic)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
