// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"fmt"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// ancestorQuery is the part harness's query over a page, the reading wired.
func ancestorQuery(page ...domain.WorkItem) (*partHarness, QueryItems) {
	h := newPartHarness()
	h.reading.Batch = itemBatch{items: h.items}
	h.items.result = repository.ItemQueryResult{Items: page}
	handler := queryHandler(h.items, h.containers, h.uow, h.authorizer)
	handler.Parts = h.reading
	return h, handler
}

// rowsInOrder is the page's rows as `id:matched`.
func rowsInOrder(t *testing.T, out usecase.Output) []string {
	t.Helper()
	rows, _ := out["data"].([]usecase.Output)
	got := make([]string, 0, len(rows))
	for _, row := range rows {
		matched, held := row["matched"].(bool)
		if !held {
			t.Fatalf("row %v answers no matched", row["id"])
		}
		mark := "true"
		if !matched {
			mark = "false"
		}
		got = append(got, row["id"].(string)+":"+mark)
	}
	return got
}

// Contract §5: with_ancestors answers each kept row's ancestors before it, marked matched: false,
// each once; unasked, no row carries matched.
func TestWithAncestorsAnswersTheTreeAboveTheKeptRows(t *testing.T) {
	h := newPartHarness()
	story := h.items.stored[storyTaskID]
	_, handler := ancestorQuery(story, h.items.stored[epicID])

	out, err := handler.invoke(t.Context(), actor(), usecase.Input{
		"scope_container_id": collectionID.String(), "with_ancestors": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	// The epic is kept itself, so it is matched and not answered twice.
	want := []string{storyTaskID.String() + ":true", epicID.String() + ":true"}
	if got := rowsInOrder(t, out); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("rows %v, want %v", got, want)
	}

	_, handler = ancestorQuery(story)
	out, err = handler.invoke(t.Context(), actor(), usecase.Input{
		"scope_container_id": collectionID.String(), "with_ancestors": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	want = []string{epicID.String() + ":false", storyTaskID.String() + ":true"}
	if got := rowsInOrder(t, out); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("rows %v, want %v", got, want)
	}

	plain, err := handler.invoke(t.Context(), actor(), usecase.Input{"scope_container_id": collectionID.String()})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range plain["data"].([]usecase.Output) {
		if _, held := row["matched"]; held || row["id"] == epicID.String() {
			t.Errorf("an unasked query answers %v", row)
		}
	}
}

// An entry scope answers no ancestor above the scope's entry, nor the entry itself.
func TestWithAncestorsStaysInsideTheScope(t *testing.T) {
	h := newPartHarness()
	story := h.items.stored[storyTaskID]
	_, handler := ancestorQuery(story)

	out, err := handler.invoke(t.Context(), actor(), usecase.Input{
		"scope_item_id": epicID.String(), "with_ancestors": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := rowsInOrder(t, out); len(got) != 1 || got[0] != storyTaskID.String()+":true" {
		t.Errorf("rows %v, want the story alone", got)
	}
}

// A parent in another place stands in the tree only where it lies in the scope and the reader may
// read it; otherwise nothing of it is answered, not even its id.
func TestWithAncestorsFollowsAParentInAnotherPlaceOnlyToItsReaders(t *testing.T) {
	h := newPartHarness()
	part := h.items.stored[awayTaskID]
	part.PartOf = epicID
	other := h.items.stored[otherEpicID]
	other.PartOf = hiddenEpicID
	_, handler := ancestorQuery(part, other)

	out, err := handler.invoke(t.Context(), actor(), usecase.Input{
		"scope_container_id": hubID.String(), "with_ancestors": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{epicID.String() + ":false", awayTaskID.String() + ":true", otherEpicID.String() + ":true"}
	if got := rowsInOrder(t, out); strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("rows %v, want %v", got, want)
	}

	// A collection scope: the parent stands in another collection, outside it.
	_, handler = ancestorQuery(part)
	out, err = handler.invoke(t.Context(), actor(), usecase.Input{
		"scope_container_id": awayID.String(), "with_ancestors": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := rowsInOrder(t, out); len(got) != 1 {
		t.Errorf("rows %v, want the part alone", got)
	}
}

// More than MaxAncestors on one page is refused before any is read.
func TestWithAncestorsRefusesMoreThanAPageHolds(t *testing.T) {
	deep := placedItem(storyTaskID, domain.ItemTask, epicID, "", 2)
	path := domain.PathSeparator
	for i := 0; i <= view.MaxAncestors; i++ {
		path += shared.MustParseID(fmt.Sprintf("0192f000-0000-7000-8000-%012d", i+1)).String() + domain.PathSeparator
	}
	deep.Path = path + storyTaskID.String() + domain.PathSeparator
	_, handler := ancestorQuery(deep)

	_, err := handler.invoke(t.Context(), actor(), usecase.Input{
		"scope_container_id": collectionID.String(), "with_ancestors": true,
	})
	if !isDetail(err, "query.ancestors_too_many") {
		t.Fatalf("%d ancestors answered %v", view.MaxAncestors+1, err)
	}
}
