// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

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

// Contract §5: `expand: [progress, part_of]` on a query answers each row's progress and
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

var (
	hiddenChildID = shared.MustParseID("0192f000-0000-7000-8000-000000000711")
	estimateID    = shared.MustParseID("0192f000-0000-7000-8000-000000000712")
	titleFieldID  = shared.MustParseID("0192f000-0000-7000-8000-000000000713")
)

// descendantStore adds up what lies below entries as DescendantFigures does: by path, neither archived
// nor trashed, inside the whole collections or among readable. It keeps the keys of each statement.
type descendantStore struct {
	items  *items
	values map[shared.ID]float64
	reads  [][]string
}

func (f *descendantStore) DescendantFigures(
	_ context.Context, ids, whole, readable []shared.ID, keys []string,
) (map[shared.ID]repository.DescendantFigure, error) {
	f.reads = append(f.reads, keys)
	out := map[shared.ID]repository.DescendantFigure{}
	for _, id := range ids {
		anchor := f.items.stored[id]
		figure := repository.DescendantFigure{Keys: map[string]repository.KeyFigure{}}
		held := false
		for _, below := range f.items.stored {
			if below.ID == id || !strings.HasPrefix(below.Path, anchor.Path) || below.DeletedAt != nil || below.ArchivedAt != nil {
				continue
			}
			if !contains(whole, below.CollectionID) && !contains(readable, below.ID) {
				continue
			}
			held = true
			for _, key := range keys {
				value, ok := f.values[below.ID]
				if !ok {
					continue
				}
				keyed := figure.Keys[key]
				sum := value
				if keyed.Sum != nil {
					held, _ := strconv.ParseFloat(*keyed.Sum, 64)
					sum += held
				}
				spelled := strconv.FormatFloat(sum, 'f', -1, 64)
				keyed.Sum = &spelled
				figure.Keys[key] = keyed
			}
			if below.Due != nil && (figure.DueMax == nil || below.Due.At.After(*figure.DueMax)) {
				due := below.Due.At
				figure.DueMax = &due
			}
		}
		if held {
			out[id] = figure
		}
	}
	return out, nil
}

// rollupHarness is an epic with two tasks below it, 3 and 5 estimated, due one and two days on;
// the query answers the epic.
func rollupHarness() (*partHarness, *descendantStore, QueryItems) {
	h := newPartHarness()
	epic := h.items.stored[epicID]
	story := h.items.stored[storyTaskID]
	first, second := now.Add(24*time.Hour), now.Add(48*time.Hour)
	story.Due = &domain.DueDate{At: first}
	h.items.stored[storyTaskID] = story
	hidden := placedItem(hiddenChildID, domain.ItemTask, epicID, epic.ChildPath(hiddenChildID), 2)
	hidden.Due = &domain.DueDate{At: second}
	h.items.stored[hiddenChildID] = hidden
	figures := &descendantStore{items: h.items, values: map[shared.ID]float64{storyTaskID: 3, hiddenChildID: 5}}
	h.reading.Figures = figures
	h.items.result = repository.ItemQueryResult{Items: []domain.WorkItem{epic}}
	handler := queryHandler(h.items, h.containers, h.uow, h.authorizer)
	handler.Parts = h.reading
	handler.Fields = &customFieldStore{stored: map[shared.ID]domain.CustomFieldDefinition{
		estimateID:   {ID: estimateID, TenantID: tenantID, CollectionID: collectionID, Key: "estimate", Kind: domain.CustomFieldNumber},
		titleFieldID: {ID: titleFieldID, TenantID: tenantID, CollectionID: collectionID, Key: "note", Kind: domain.CustomFieldText},
	}}
	return h, figures, handler
}

func rollupInput(entries ...map[string]any) usecase.Input {
	asked := make([]any, 0, len(entries))
	for _, entry := range entries {
		asked = append(asked, entry)
	}
	return usecase.Input{"scope_container_id": collectionID.String(), "rollup": asked}
}

// Concept §4.4, application §2.5, security-performance.md §3: the sums and dates count only what
// the reader's list shows - a guest of the epic and one task sums that task alone.
func TestARollupSumsOnlyWhatTheReaderReads(t *testing.T) {
	h, figures, handler := rollupHarness()
	in := rollupInput(
		map[string]any{"function": "SUM", "field": "custom_fields.estimate"},
		map[string]any{"function": "MAX", "field": "due_at"},
	)
	for _, tc := range []struct {
		name   string
		shares []shared.ID
		sum    string
		due    time.Time
	}{
		{name: "a reader of the collection", sum: "8", due: now.Add(48 * time.Hour)},
		{name: "a guest of the epic and one task", shares: []shared.ID{epicID, storyTaskID}, sum: "3", due: now.Add(24 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h.authorizer.shares = tc.shares
			figures.reads = nil
			out, err := handler.invoke(t.Context(), actor(), in)
			if err != nil {
				t.Fatal(err)
			}
			row := rowByID(t, out)[epicID.String()]
			rollup, _ := row["rollup"].(map[string]any)
			if rollup["SUM:custom_fields.estimate"] != tc.sum || rollup["MAX:due_at"] != tc.due {
				t.Errorf("the epic's figures %v, want %v and %v", rollup, tc.sum, tc.due)
			}
			if row["rollup_truncated"] != false {
				t.Errorf("rollup_truncated %v", row["rollup_truncated"])
			}
			if len(figures.reads) != 1 {
				t.Errorf("%d statements for one key, want 1", len(figures.reads))
			}
		})
	}
}

// One statement for every custom key asked on a page, each key once, the dates read in it; unasked,
// no row answers a figure.
func TestARollupReadsOnceAKey(t *testing.T) {
	_, figures, handler := rollupHarness()
	handler.Fields.(*customFieldStore).stored[titleFieldID] = domain.CustomFieldDefinition{
		ID: titleFieldID, TenantID: tenantID, CollectionID: collectionID, Key: "cost", Kind: domain.CustomFieldMoney,
	}
	if _, err := handler.invoke(t.Context(), actor(), rollupInput(
		map[string]any{"function": "SUM", "field": "custom_fields.estimate"},
		map[string]any{"function": "MAX", "field": "custom_fields.estimate"},
		map[string]any{"function": "SUM", "field": "custom_fields.cost"},
		map[string]any{"function": "MIN", "field": "start_at"},
	)); err != nil {
		t.Fatal(err)
	}
	if len(figures.reads) != 1 || !slices.Equal(figures.reads[0], []string{"estimate", "cost"}) {
		t.Errorf("the statements read %v, want one with estimate and cost once each", figures.reads)
	}
	figures.reads = nil
	if _, err := handler.invoke(t.Context(), actor(), rollupInput(map[string]any{"function": "MIN", "field": "due_at"})); err != nil {
		t.Fatal(err)
	}
	if len(figures.reads) != 1 || len(figures.reads[0]) != 0 {
		t.Errorf("the dates alone read %v, want one statement without a key", figures.reads)
	}
	out, err := handler.invoke(t.Context(), actor(), usecase.Input{"scope_container_id": collectionID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if _, held := rowByID(t, out)[epicID.String()]["rollup"]; held {
		t.Error("a query without rollup answers figures")
	}
}

// A custom field that holds no figure, or that nothing defines, is refused before a row is read;
// unwired, rollup cannot be asked.
func TestARollupRefusesWhatCannotBeAddedUp(t *testing.T) {
	for _, field := range []string{"custom_fields.note", "custom_fields.nothing"} {
		_, figures, handler := rollupHarness()
		_, err := handler.invoke(t.Context(), actor(), rollupInput(map[string]any{"function": "SUM", "field": field}))
		if !isDetail(err, "query.rollup_field_invalid") {
			t.Errorf("%s: err %v, want query.rollup_field_invalid", field, err)
		}
		if len(figures.reads) != 0 {
			t.Errorf("%s: read %v before refusing", field, figures.reads)
		}
	}
	_, _, handler := rollupHarness()
	handler.Parts.Figures = nil
	_, err := handler.invoke(t.Context(), actor(), rollupInput(map[string]any{"function": "MIN", "field": "due_at"}))
	if !isDetail(err, "query.key_not_here") {
		t.Errorf("unwired: err %v, want query.key_not_here", err)
	}
}

// countedFinds counts the reads of one container.
type countedFinds struct {
	*containers
	finds map[shared.ID]int
}

func (c countedFinds) Find(ctx context.Context, id shared.ID) (domain.Container, error) {
	c.finds[id]++
	return c.containers.Find(ctx, id)
}

// A page's group heads read each collection once: the heads' own, read to ask READ on the heads,
// serve their progress too, beside the collections only their parts stand in.
func TestTheHeadsReadEachCollectionOnce(t *testing.T) {
	h, _, _, _ := progressPage()
	counted := countedFinds{containers: h.containers, finds: map[shared.ID]int{}}
	h.reading.Containers = counted

	heads, err := h.reading.Heads(t.Context(), actor(), []shared.ID{epicID, otherEpicID})
	if err != nil {
		t.Fatal(err)
	}
	if got := heads[epicID]["progress"].(map[string]any); got["done"] != 1 || got["total"] != 3 {
		t.Errorf("the epic's head counts %v, want 1 of 3", got)
	}
	for id, finds := range counted.finds {
		if finds != 1 {
			t.Errorf("collection %s was read %d times", id, finds)
		}
	}
	if len(counted.finds) != 3 {
		t.Errorf("%d collections read, want the two heads' and the hidden one of a part", len(counted.finds))
	}
}

// UC-WRK-49 check 7, scene #s6 a: grouped by the parent, the group's head carries the figures
// asked over what lies below it, for this reader alone, as a row of the parent would.
func TestAGroupHeadCarriesTheRollupOfWhatLiesBelowIt(t *testing.T) {
	h, _, handler := rollupHarness()
	handler.Parts.Batch = itemBatch{items: h.items}
	story := h.items.stored[storyTaskID]
	h.items.result = repository.ItemQueryResult{Groups: []repository.ItemGroup{
		{Key: epicID.String(), Items: []domain.WorkItem{story}},
	}}
	in := rollupInput(
		map[string]any{"function": "SUM", "field": "custom_fields.estimate"},
		map[string]any{"function": "MAX", "field": "due_at"},
	)
	in["group_by"] = map[string]any{"field": "parent_id"}
	for _, tc := range []struct {
		name   string
		shares []shared.ID
		sum    string
		due    time.Time
	}{
		{name: "a reader of the collection", sum: "8", due: now.Add(48 * time.Hour)},
		{name: "a guest of the epic and one task", shares: []shared.ID{epicID, storyTaskID}, sum: "3", due: now.Add(24 * time.Hour)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h.authorizer.shares = tc.shares
			out, err := handler.invoke(t.Context(), actor(), in)
			if err != nil {
				t.Fatal(err)
			}
			groups, _ := out["groups"].([]usecase.Output)
			if len(groups) != 1 {
				t.Fatalf("%d groups, want the epic's", len(groups))
			}
			head, _ := groups[0]["head"].(usecase.Output)
			rollup, _ := head["rollup"].(map[string]any)
			if rollup["SUM:custom_fields.estimate"] != tc.sum || rollup["MAX:due_at"] != tc.due {
				t.Errorf("the epic's head carries %v, want %v and %v", rollup, tc.sum, tc.due)
			}
			if head["rollup_truncated"] != false {
				t.Errorf("the head's rollup_truncated %v", head["rollup_truncated"])
			}
		})
	}
}

var (
	awayHubID   = shared.MustParseID("0192f000-0000-7000-8000-000000000721")
	hiddenHubID = shared.MustParseID("0192f000-0000-7000-8000-000000000722")
)

// UC-WRK-48 check 3, scene #s8: `expand: [parts_in]` answers, per row with parts, the hubs its parts
// stand in that the reader reads them in, named, and the others counted without a name.
func TestAListAnswersTheHubsItsRowsPartsStandIn(t *testing.T) {
	h, page, _, _ := progressPage()
	for id, hub := range map[shared.ID]shared.ID{awayID: awayHubID, hiddenID: hiddenHubID} {
		c := h.containers.stored[id]
		c.ParentID = hub
		h.containers.stored[id] = c
	}
	h.containers.stored[awayHubID] = domain.Container{ID: awayHubID, Type: domain.ContainerHub, Name: "Mobile app", Icon: "phone", ColorToken: "orange"}
	h.containers.stored[hiddenHubID] = domain.Container{ID: hiddenHubID, Type: domain.ContainerHub, Name: "Board room"}
	h.items.page = repository.ItemPage{Items: page}
	handler := ListWorkItems{
		Items: h.items, ItemLabels: &itemLabels{}, Containers: h.containers, Authorizer: h.authorizer,
		UnitOfWork: h.uow, Parts: h.reading,
	}

	out, err := handler.invoke(t.Context(), actor(), usecase.Input{"collection_id": collectionID.String(), "expand_parts_in": true})
	if err != nil {
		t.Fatal(err)
	}
	rows := rowByID(t, out)
	in, ok := rows[epicID.String()]["parts_in"].(usecase.Output)
	if !ok {
		t.Fatalf("the epic answers no parts_in: %v", rows[epicID.String()])
	}
	hubs, _ := in["hubs"].([]map[string]any)
	if len(hubs) != 1 || hubs[0]["id"] != awayHubID.String() || hubs[0]["name"] != "Mobile app" || hubs[0]["color_token"] != "orange" {
		t.Errorf("the named hubs %v, want Mobile app alone", in["hubs"])
	}
	if strings.Contains(strings.ToLower(fmtValue(in)), "board room") || in["others"] != 1 {
		t.Errorf("the hub the reader cannot read %v, want counted and not named", in)
	}
	for _, id := range []shared.ID{awayTaskID, otherEpicID} {
		if got, held := rows[id.String()]["parts_in"]; held {
			t.Errorf("%s holds no parts and answers %v", id, got)
		}
	}
	if _, held := rows[epicID.String()]["progress"]; held {
		t.Error("progress answered unasked")
	}

	plain, err := handler.invoke(t.Context(), actor(), usecase.Input{"collection_id": collectionID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if got, held := rowByID(t, plain)[epicID.String()]["parts_in"]; held {
		t.Errorf("parts_in answered unasked: %v", got)
	}
}

func fmtValue(v any) string { return strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(v), "\n", " ")) }
