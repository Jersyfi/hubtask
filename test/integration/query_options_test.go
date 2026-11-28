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
)

// optionsQuery groups one collection's entries by a MULTI_SELECT key, its groups the options the
// repository answers for the key, as the use case reads them.
func optionsQuery(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, key string, count view.CountMode,
) ([][]string, repository.ItemQueryResult) {
	t.Helper()
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	grouping, err := view.ParseGroupBy(map[string]any{"field": "custom_fields." + key, "limit_per_group": 50.0},
		"/group_by")
	if err != nil {
		t.Fatal(err)
	}
	var (
		lists  [][]string
		result repository.ItemQueryResult
	)
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		kinds, err := fieldRepo().KindsByKey(ctx, []string{key}, collection)
		if err != nil {
			return err
		}
		spec, err := view.Spec{Sort: terms, GroupBy: grouping, Size: 50, Count: count}.Shaped(
			map[string]view.CustomShape{key: view.ShapeOf(kinds[key])})
		if err != nil {
			return err
		}
		if lists, err = fieldRepo().OptionsByKey(ctx, key, collection); err != nil {
			return err
		}
		if spec, err = spec.AnswerOptions(lists); err != nil {
			return err
		}
		result, err = itemRepo().Query(ctx, repository.ItemSearch{
			Anchor: repository.Anchor{
				Kind: repository.AnchorCollection, CollectionID: collection, IncludeDescendants: true,
			},
			Spec: spec,
		})
		return err
	}); err != nil {
		t.Fatalf("the query failed: %v", err)
	}
	return lists, result
}

// Contract §5, data.md §8.3 against the database: grouped by a MULTI_SELECT field, the groups are
// its options in the definition's order, an entry stands in the group of each option it holds, an
// option no entry holds is no group, and the entries holding none of the options - nothing, or a
// value no option offers - come last. Tenant A, naming B's collection and key, reads no option and
// no group.
func TestAGroupingBySeveralChoicesShowsAGroupPerOption(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	key := "tags_" + shortSuffix(t)
	definedField(ctx, t, tenantB, collection, key, domain.CustomFieldMultiSelect, "urgent", "later", "never")

	both := seedTask(ctx, t, tenantB, authorB, collection)
	onlyLater := seedTask(ctx, t, tenantB, authorB, collection)
	bare := seedTask(ctx, t, tenantB, authorB, collection)
	stale := seedTask(ctx, t, tenantB, authorB, collection)
	setKey(ctx, t, tenantB, both, key, []any{"later", "urgent"})
	setKey(ctx, t, tenantB, onlyLater, key, []any{"later"})
	setKey(ctx, t, tenantB, stale, key, []any{"withdrawn"})

	lists, result := optionsQuery(ctx, t, tenantB, collection, key, view.CountNone)
	if len(lists) != 1 || !slices.Equal(lists[0], []string{"urgent", "later", "never"}) {
		t.Fatalf("the options are %v", lists)
	}
	if result.GroupsInfo.HasMore || len(result.Groups) != 3 {
		t.Fatalf("the groups are %+v, walk %+v", result.Groups, result.GroupsInfo)
	}
	if group := result.Groups[0]; group.Absent || group.Key != "urgent" || !sameEntries(group.Items, both) {
		t.Errorf("the first group is %q holding %v", group.Key, entryIDs(group.Items))
	}
	if group := result.Groups[1]; group.Absent || group.Key != "later" || !sameEntries(group.Items, both, onlyLater) {
		t.Errorf("the second group is %q holding %v", group.Key, entryIDs(group.Items))
	}
	if without := result.Groups[2]; !without.Absent || !sameEntries(without.Items, bare, stale) {
		t.Errorf("none: absent %v, key %q, holding %v", without.Absent, without.Key, entryIDs(without.Items))
	}

	strangerLists, stranger := optionsQuery(ctx, t, tenantA, collection, key, view.CountNone)
	if len(strangerLists) != 0 || len(stranger.Groups) != 0 {
		t.Errorf("tenant A read B's options %v or groups %+v", strangerLists, stranger.Groups)
	}
}

// An exact count beside a grouping whose entries stand in several groups counts the entries once:
// the total, and no group's count, as the groups key no one value per entry.
func TestAnExactCountBesideSeveralChoicesCountsEachEntryOnce(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	key := "tags_" + shortSuffix(t)
	definedField(ctx, t, tenantB, collection, key, domain.CustomFieldMultiSelect, "urgent", "later")
	both := seedTask(ctx, t, tenantB, authorB, collection)
	seedTask(ctx, t, tenantB, authorB, collection)
	setKey(ctx, t, tenantB, both, key, []any{"later", "urgent"})

	_, result := optionsQuery(ctx, t, tenantB, collection, key, view.CountExact)
	if result.Total != 2 || len(result.Groups) != 3 {
		t.Fatalf("total %d over %d groups", result.Total, len(result.Groups))
	}
	for _, group := range result.Groups {
		if group.Total != 0 {
			t.Errorf("group %q counts %d", group.Key, group.Total)
		}
	}
}
