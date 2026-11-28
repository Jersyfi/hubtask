// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// countedBatch counts the batched reads of a page's parents.
type countedBatch struct {
	itemBatch
	calls *int
}

func (b countedBatch) FindMany(ctx context.Context, ids []shared.ID) ([]domain.WorkItem, error) {
	*b.calls++
	return b.itemBatch.FindMany(ctx, ids)
}

// countedSight counts the batches of places asked.
type countedSight struct {
	placeSight
	calls *int
}

func (s countedSight) Permitted(ctx context.Context, actor appshared.ActorContext, request access.Request, paths [][]identity.Scope) ([]bool, error) {
	*s.calls++
	return s.placeSight.Permitted(ctx, actor, request, paths)
}

// progressPage is the part harness with a page of three: the epic, a part of it, and an epic whose
// parent in another place stands in the hidden collection.
func progressPage() (*partHarness, []domain.WorkItem, *int, *int) {
	h := newPartHarness()
	for _, id := range []shared.ID{awayTaskID, awayDoneID, hiddenTaskID} {
		part := h.items.stored[id]
		part.PartOf = epicID
		h.items.stored[id] = part
	}
	other := h.items.stored[otherEpicID]
	other.PartOf = hiddenEpicID
	h.items.stored[otherEpicID] = other
	finds, asks := new(int), new(int)
	h.reading.Batch = countedBatch{itemBatch: itemBatch{items: h.items}, calls: finds}
	h.reading.Reader = countedSight{placeSight: placeSight{hidden: hiddenID}, calls: asks}
	page := []domain.WorkItem{h.items.stored[epicID], h.items.stored[awayTaskID], other}
	return h, page, finds, asks
}

func rowByID(t *testing.T, out usecase.Output) map[string]usecase.Output {
	t.Helper()
	rows, ok := out["data"].([]usecase.Output)
	if !ok {
		t.Fatalf("no rows in %v", out)
	}
	byID := map[string]usecase.Output{}
	for _, row := range rows {
		byID[row["id"].(string)] = row
	}
	return byID
}

// assertExpanded holds a page's progress and parents in another place as the reader may see them.
func assertExpanded(t *testing.T, rows map[string]usecase.Output) {
	t.Helper()
	epic := rows[epicID.String()]
	// The epic's task in the tree and two of its three parts: the hidden collection's is not counted.
	if got := epic["progress"]; got == nil || got.(map[string]any)["done"] != 1 || got.(map[string]any)["total"] != 3 {
		t.Errorf("the epic's progress %v, want 1 of 3", got)
	}
	if _, held := epic["part_of"]; held {
		t.Errorf("an entry without a parent in another place answers %v", epic["part_of"])
	}
	part := rows[awayTaskID.String()]
	if ref, _ := part["part_of"].(usecase.Output); ref["available"] != true || ref["id"] != epicID.String() {
		t.Errorf("a readable parent %v", part["part_of"])
	}
	if got := part["progress"].(map[string]any); got["done"] != 0 || got["total"] != 0 {
		t.Errorf("an entry holding nothing answers %v", got)
	}
	other := rows[otherEpicID.String()]
	if ref, _ := other["part_of"].(usecase.Output); len(ref) != 1 || ref["available"] != false {
		t.Errorf("a parent in a collection the reader cannot read leaks %v", other["part_of"])
	}
}

// Contract §5, choice 50: `expand: [progress, part_of]` on a query answers each row's progress and
// parent in another place as S1 answers them on one entry, read for the page at once.
func TestAQueryExpandsProgressAndThePartOfPerReader(t *testing.T) {
	h, page, finds, asks := progressPage()
	h.items.result = repository.ItemQueryResult{Items: page}
	handler := queryHandler(h.items, h.containers, h.uow, h.authorizer)
	handler.Parts = h.reading

	out, err := handler.invoke(t.Context(), actor(), usecase.Input{
		"scope_container_id": collectionID.String(), "expand_progress": true, "expand_part_of": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertExpanded(t, rowByID(t, out))
	if *finds != 1 || *asks != 2 {
		t.Errorf("%d reads of the parents and %d batches asked, want 1 and 2 (parents, parts' collections)", *finds, *asks)
	}

	plain, err := handler.invoke(t.Context(), actor(), usecase.Input{"scope_container_id": collectionID.String()})
	if err != nil {
		t.Fatal(err)
	}
	for id, row := range rowByID(t, plain) {
		if _, held := row["progress"]; held {
			t.Errorf("%s answers progress unasked", id)
		}
		if _, held := row["part_of"]; held {
			t.Errorf("%s answers part_of unasked", id)
		}
	}
}

// The level list answers the same expansion.
func TestAListExpandsProgressAndThePartOfPerReader(t *testing.T) {
	h, page, finds, _ := progressPage()
	h.items.page = repository.ItemPage{Items: page}
	handler := ListWorkItems{
		Items: h.items, ItemLabels: &itemLabels{}, Containers: h.containers, Authorizer: h.authorizer,
		UnitOfWork: h.uow, Parts: h.reading,
	}

	out, err := handler.invoke(t.Context(), actor(), usecase.Input{
		"collection_id": collectionID.String(), "expand_progress": true, "expand_part_of": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	assertExpanded(t, rowByID(t, out))
	if *finds != 1 {
		t.Errorf("%d reads of the parents, want 1", *finds)
	}
}
