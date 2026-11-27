// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func parentAnyInput() usecase.Input {
	return usecase.Input{
		"scope_container_id": readCollectionID.String(),
		"filter":             map[string]any{"field": "parent", "op": "EQ", "value": readItemID.String()},
	}
}

// UC-WRK-48, choice 117: a parent leaf is answered with the collections of the workspace the
// reader reads, asked as one batch, so a parent in another place matches only in one of them.
func TestAParentLeafIsAnsweredWithTheCollectionsTheReaderReads(t *testing.T) {
	store, containerStore, uow := queryFixture()
	shut := shared.MustParseID("0192f000-0000-7000-8000-000000000311")
	collections := &collectionsInOrder{rows: []repository.CollectionInHub{
		{Collection: collectionFixture(readCollectionID, hubID, "Open")},
		{Collection: collectionFixture(shut, hubID, "Shut")},
	}}
	permits := &reader{permit: map[shared.ID]bool{readCollectionID: true}}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.Collections, handler.Reader = collections, permits

	if _, err := handler.invoke(t.Context(), actorFixture(), parentAnyInput()); err != nil {
		t.Fatal(err)
	}
	if len(store.searched) != 1 || len(permits.asked) != 2 {
		t.Fatalf("%d queries, %d paths asked", len(store.searched), len(permits.asked))
	}
	if !collections.asked.IncludePrivate {
		t.Errorf("the private hubs' collections are not read: %+v", collections.asked)
	}
	asked := store.searched[0].Spec.Filter.Asked
	if asked == nil || len(asked.Readable) != 1 || asked.Readable[0] != readCollectionID {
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
