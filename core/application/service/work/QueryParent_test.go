// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"errors"
	"slices"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

func parentAnyInput() usecase.Input {
	return usecase.Input{
		"scope_container_id": readCollectionID.String(),
		"filter":             map[string]any{"field": "parent", "op": "EQ", "value": readItemID.String()},
	}
}

// UC-WRK-48, choice 122: a parent leaf is answered with the parents it names that the reader may
// read, asked per entry in one batch as S1 asks it - not with the readable collections.
func TestAParentLeafIsAnsweredWithTheParentsTheReaderMayRead(t *testing.T) {
	store, containerStore, uow := queryFixture()
	permits := &reader{permit: map[shared.ID]bool{readItemID: true}}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.Parts = PartsReading{
		Items: store, Parts: partStore{items: store}, Batch: itemBatch{items: store}, Containers: containerStore,
		Anchored: &authorizer{}, Reader: permits, UnitOfWork: uow,
	}

	if _, err := handler.invoke(t.Context(), actorFixture(), parentAnyInput()); err != nil {
		t.Fatal(err)
	}
	if len(store.searched) != 1 || len(permits.asked) != 1 {
		t.Fatalf("%d queries, %d paths asked", len(store.searched), len(permits.asked))
	}
	asked := store.searched[0].Spec.Filter.Asked
	if asked == nil || len(asked.Readable) != 1 || asked.Readable[0] != readItemID {
		t.Errorf("the parent leaf is answered %+v", asked)
	}
}

// A door without the reading refuses the parent leaf rather than answering it unbounded.
func TestAParentLeafIsRefusedWhereTheReadableCollectionsAreUnwired(t *testing.T) {
	store, containerStore, uow := queryFixture()
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	_, err := handler.invoke(t.Context(), actorFixture(), parentAnyInput())
	if !isDetail(err, "query.key_not_here") {
		t.Fatalf("an unwired parent leaf answered %v", err)
	}
	if len(store.searched) != 0 {
		t.Errorf("the statement ran")
	}
}

// Grouped by parent, every group answers a head member; without the parts reading it is null.
func TestAGroupByParentAnswersANullHeadWhereThePartsReadingIsUnwired(t *testing.T) {
	store, containerStore, uow := queryFixture()
	store.result = repository.ItemQueryResult{Groups: []repository.ItemGroup{
		{Key: readItemID.String()}, {Absent: true},
	}}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	out, err := handler.invoke(t.Context(), actorFixture(), usecase.Input{
		"scope_container_id": readCollectionID.String(), "group_by": map[string]any{"field": "parent_id"},
	})
	if err != nil {
		t.Fatal(err)
	}
	groups, _ := out["groups"].([]usecase.Output)
	if len(groups) != 2 {
		t.Fatalf("groups: %v", groups)
	}
	for _, group := range groups {
		if head, present := group["head"]; !present || head != nil {
			t.Errorf("group %v answers head %v", group["key"], head)
		}
	}
}

// Choice 121: the unavailable group's parts whose parent the reader may read after all form that
// parent's group before it; the rest stay unavailable, and a split of a group with more says so.
func TestSharedParentsMovesThePermittedPartsOutOfTheUnavailableGroup(t *testing.T) {
	shared1 := shared.MustParseID("0192f000-0000-7000-8000-000000000321")
	hidden := shared.MustParseID("0192f000-0000-7000-8000-000000000322")
	part := func(id string, parent shared.ID) domain.WorkItem {
		item := itemFixture(shared.MustParseID(id), readCollectionID, "Part")
		item.PartOf = parent
		return item
	}
	for _, more := range []bool{false, true} {
		result := sharedParents(repository.ItemQueryResult{Groups: []repository.ItemGroup{
			{Key: readItemID.String()},
			{Key: view.GroupUnavailable, Info: repository.PageInfo{HasMore: more}, Items: []domain.WorkItem{
				part("0192f000-0000-7000-8000-000000000331", shared1),
				part("0192f000-0000-7000-8000-000000000332", hidden),
				part("0192f000-0000-7000-8000-000000000333", shared1),
			}},
			{Absent: true},
		}}, map[shared.ID]usecase.Output{shared1: {"id": shared1.String()}})
		keys := []string{}
		for _, group := range result.Groups {
			keys = append(keys, group.Key)
		}
		if len(keys) != 4 || keys[1] != shared1.String() || keys[2] != view.GroupUnavailable || keys[3] != "" {
			t.Fatalf("more=%v: keys %v", more, keys)
		}
		if moved := result.Groups[1]; len(moved.Items) != 2 || moved.Info.HasMore != more || moved.Info.NextCursor != "" {
			t.Errorf("more=%v: the shared parent's group %+v", more, moved.Info)
		}
		if left := result.Groups[2].Items; len(left) != 1 || left[0].PartOf != hidden {
			t.Errorf("more=%v: the unavailable group keeps %d", more, len(left))
		}
	}
}

// Where the readable collections are unwired, the refusal names the field that asked for them: a
// grouping by parent, a grouping by ancestor, an ancestor leaf.
func TestTheUnwiredReadableCollectionsNameTheFieldThatAskedForThem(t *testing.T) {
	cases := []struct {
		input usecase.Input
		field string
	}{
		{usecase.Input{"group_by": map[string]any{"field": "parent"}}, view.FieldParent},
		{usecase.Input{"group_by": map[string]any{"field": "ancestor.epic"}}, "ancestor.epic"},
		{usecase.Input{"filter": map[string]any{"field": "ancestor.story", "op": "IS_NULL"}}, "ancestor.story"},
	}
	for _, c := range cases {
		t.Run(c.field, func(t *testing.T) {
			store, containerStore, uow := queryFixture()
			handler := queryHandler(store, containerStore, uow, &authorizer{})
			handler.Levels = &listedLevels{rows: queryLevelRows()}
			c.input["scope_container_id"] = readCollectionID.String()
			_, err := handler.invoke(t.Context(), actorFixture(), c.input)
			var problem *shared.Error
			if !errors.As(err, &problem) || problem.DetailCode != "query.key_not_here" || problem.Params["field"] != c.field {
				t.Fatalf("got %v", err)
			}
		})
	}
}

// Grouped by labels, the groups come in pages and no group is an entry: nothing is read as a head,
// even where a label's id were an entry's, and every group answers a null head.
func TestAGroupByLabelsReadsNoHead(t *testing.T) {
	store, containerStore, uow := queryFixture()
	store.result = repository.ItemQueryResult{Groups: []repository.ItemGroup{
		{Key: readItemID.String()}, {Absent: true},
	}}
	permits := &reader{permit: map[shared.ID]bool{readItemID: true}}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.Parts = PartsReading{
		Items: store, Parts: partStore{items: store}, Batch: itemBatch{items: store}, Containers: containerStore,
		Anchored: &authorizer{}, Reader: permits, UnitOfWork: uow,
	}
	out, err := handler.invoke(t.Context(), actorFixture(), usecase.Input{
		"scope_container_id": readCollectionID.String(), "group_by": map[string]any{"field": "labels"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(permits.asked) != 0 {
		t.Errorf("a label was asked as a head: %v", permits.asked)
	}
	if _, paged := out["groups_page"]; !paged {
		t.Errorf("no groups_page: %v", out)
	}
	for _, group := range out["groups"].([]usecase.Output) {
		if head, present := group["head"]; !present || head != nil {
			t.Errorf("group %v answers head %v", group["key"], head)
		}
	}
}

// Grouped by a MULTI_SELECT field, the use case reads the options of the definitions under the
// key in the scope and hands them to the store as the groups, in the definitions' order.
func TestAGroupBySeveralChoicesAsksForTheOptions(t *testing.T) {
	store, containerStore, uow := queryFixture()
	fields := newCustomFieldStore()
	first, second := shared.MustParseID("0192f000-0000-7000-8000-0000000000a1"),
		shared.MustParseID("0192f000-0000-7000-8000-0000000000a2")
	fields.stored[first] = domain.CustomFieldDefinition{ID: first, Key: "tags",
		Kind: domain.CustomFieldMultiSelect, Options: []string{"red", "green"}}
	fields.stored[second] = domain.CustomFieldDefinition{ID: second, Key: "tags", CollectionID: readCollectionID,
		Kind: domain.CustomFieldMultiSelect, Options: []string{"blue", "red"}}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.Fields = fields
	if _, err := handler.invoke(t.Context(), actorFixture(), usecase.Input{
		"scope_container_id": readCollectionID.String(), "group_by": map[string]any{"field": "custom_fields.tags"},
	}); err != nil {
		t.Fatal(err)
	}
	group := store.searched[len(store.searched)-1].Spec.GroupBy
	if !group.Listed() || !slices.Equal(group.Options, []string{"red", "green", "blue"}) {
		t.Errorf("listed %v, options %v", group.Listed(), group.Options)
	}
}
