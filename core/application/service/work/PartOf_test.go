// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

var (
	awayID        = shared.MustParseID("0192f000-0000-7000-8000-000000000801")
	awayTaskID    = shared.MustParseID("0192f000-0000-7000-8000-000000000802")
	awayDoneID    = shared.MustParseID("0192f000-0000-7000-8000-000000000803")
	hiddenID      = shared.MustParseID("0192f000-0000-7000-8000-000000000804")
	hiddenTaskID  = shared.MustParseID("0192f000-0000-7000-8000-000000000805")
	otherEpicID   = shared.MustParseID("0192f000-0000-7000-8000-000000000806")
	hiddenEpicID  = shared.MustParseID("0192f000-0000-7000-8000-000000000807")
	trashedEpicID = shared.MustParseID("0192f000-0000-7000-8000-000000000808")
)

// partStore is the ItemParts port over the items fake.
type partStore struct{ items *items }

func (p partStore) Lock(_ context.Context, id shared.ID) error {
	if _, ok := p.items.stored[id]; !ok {
		return shared.ErrNotFound
	}
	return nil
}

func (p partStore) Chain(_ context.Context, from shared.ID) ([]shared.ID, bool, error) {
	var chain []shared.ID
	for id := from; len(chain) < domain.MaxPartOfChain; {
		item, ok := p.items.stored[id]
		if !ok {
			return chain, true, nil
		}
		chain = append(chain, id)
		up := item.ParentID
		if up.IsZero() {
			up = item.PartOf
		}
		if up.IsZero() {
			return chain, true, nil
		}
		id = up
	}
	return chain, false, nil
}

func (p partStore) SetPartOf(_ context.Context, item domain.WorkItem, expectedVersion int) error {
	stored := p.items.stored[item.ID]
	if stored.Version != expectedVersion || (!stored.ParentID.IsZero() && !item.PartOf.IsZero()) {
		return shared.ErrVersionConflict
	}
	item.Version = expectedVersion + 1
	p.items.stored[item.ID] = item
	return nil
}

func (p partStore) live(item domain.WorkItem) bool {
	return item.DeletedAt == nil && item.ArchivedAt == nil
}

func (p partStore) ChildProgress(_ context.Context, ids, readable []shared.ID) (map[shared.ID]domain.Progress, error) {
	out := map[shared.ID]domain.Progress{}
	for _, item := range p.items.stored {
		if !p.live(item) || !contains(ids, item.ParentID) || (readable != nil && !contains(readable, item.ID)) {
			continue
		}
		out[item.ParentID] = domain.Combine(out[item.ParentID], progressOne(item))
	}
	return out, nil
}

func (p partStore) PartProgress(_ context.Context, ids []shared.ID) ([]repository.PartCount, error) {
	by := map[[2]shared.ID]domain.Progress{}
	for _, item := range p.items.stored {
		if p.live(item) && contains(ids, item.PartOf) {
			key := [2]shared.ID{item.PartOf, item.CollectionID}
			by[key] = domain.Combine(by[key], progressOne(item))
		}
	}
	out := []repository.PartCount{}
	for key, progress := range by {
		out = append(out, repository.PartCount{PartOf: key[0], CollectionID: key[1], Progress: progress})
	}
	return out, nil
}

func (p partStore) ListParts(_ context.Context, parent shared.ID, collections []shared.ID, _ repository.Page) (repository.ItemPage, error) {
	page := repository.ItemPage{}
	for _, item := range p.items.stored {
		if p.live(item) && item.PartOf == parent && contains(collections, item.CollectionID) {
			page.Items = append(page.Items, item)
		}
	}
	return page, nil
}

func contains(ids []shared.ID, id shared.ID) bool {
	for _, one := range ids {
		if one == id {
			return true
		}
	}
	return false
}

func progressOne(item domain.WorkItem) domain.Progress {
	if item.Completion.IsCompleted {
		return domain.Progress{Done: 1, Total: 1}
	}
	return domain.Progress{Total: 1}
}

// placeSight answers what the reader may read: everything outside the hidden collection.
type placeSight struct{ hidden shared.ID }

func (s placeSight) blind(path []identity.Scope) bool {
	for _, scope := range path {
		if !s.hidden.IsZero() && scope.ID == s.hidden {
			return true
		}
	}
	return false
}

func (s placeSight) Permits(_ context.Context, _ appshared.ActorContext, request access.Request) (bool, error) {
	return !s.blind(request.Path), nil
}

func (s placeSight) Permitted(_ context.Context, _ appshared.ActorContext, _ access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i, path := range paths {
		out[i] = !s.blind(path)
	}
	return out, nil
}

// partHarness is the level harness with two more collections: away, where the parts live, and
// hidden, which the reader may not read. The epic of the level harness stands in collectionID.
type partHarness struct {
	*levelHarness
	set     SetEntryPartOf
	clear   ClearEntryPartOf
	reading PartsReading
}

func newPartHarness() *partHarness {
	h := newLevelHarness()
	for _, id := range []shared.ID{awayID, hiddenID} {
		c := h.containers.stored[collectionID]
		c.ID = id
		h.containers.stored[id] = c
	}
	in := func(id, collection shared.ID, level string) domain.WorkItem {
		item := placedItem(id, domain.ItemTask, "", domain.RootPath(id), 1)
		item.CollectionID, item.Level = collection, level
		return item
	}
	h.items.stored[awayTaskID] = in(awayTaskID, awayID, "")
	done := in(awayDoneID, awayID, "")
	done.Completion.IsCompleted = true
	h.items.stored[awayDoneID] = done
	h.items.stored[hiddenTaskID] = in(hiddenTaskID, hiddenID, "")
	h.items.stored[otherEpicID] = in(otherEpicID, awayID, "epic")
	h.items.stored[hiddenEpicID] = in(hiddenEpicID, hiddenID, "epic")
	trashed := in(trashedEpicID, awayID, "epic")
	trashed.DeletedAt = &now
	h.items.stored[trashedEpicID] = trashed

	parts, sight := partStore{items: h.items}, placeSight{hidden: hiddenID}
	reading := PartsReading{
		Items: h.items, Parts: parts, Containers: h.containers, Anchored: h.authorizer, Reader: sight,
		UnitOfWork: h.uow,
	}
	writer := PartOfWriter{
		Items: h.items, Parts: parts, Containers: h.containers, Profiles: &profiles{rows: systemProfiles()},
		Gate: h.writer.Gate, Authorizer: h.authorizer, Permits: sight, Reading: reading,
		Events: h.events, Changes: h.changes, Audit: h.audit,
		Activity: ActivityJournal{Entries: h.history, IDs: &ids{}}, UnitOfWork: h.uow,
		Clock: clock.Fixed(now), IDs: &ids{}, HLC: &hlcSource{},
	}
	return &partHarness{levelHarness: h, set: SetEntryPartOf{Writer: writer}, clear: ClearEntryPartOf{Writer: writer}, reading: reading}
}

// UC-WRK-48 check 1 (server half), D-10 through the use case: each refusal with its code, and an
// unreadable parent not found before its rank is asked - a story of the hidden collection is
// refused as missing, not as ranking too low.
func TestAParentInAnotherPlaceIsRefusedWithItsReason(t *testing.T) {
	cases := []struct {
		name          string
		child, parent shared.ID
		before        func(h *partHarness)
		want          string
		wantNotFound  bool
	}{
		{name: "a parent out of reach is not found, whatever its rank", child: awayTaskID, parent: hiddenTaskID, wantNotFound: true},
		{name: "an epic out of reach is not found", child: awayTaskID, parent: hiddenEpicID, wantNotFound: true},
		{name: "a parent that is not there", child: awayTaskID, parent: shared.MustParseID("0192f000-0000-7000-8000-0000000008ff"), wantNotFound: true},
		{name: "a trashed parent", child: awayTaskID, parent: trashedEpicID, want: "items.parent_trashed"},
		{name: "a parent of the same collection", child: awayTaskID, parent: otherEpicID, want: "links.part_of_same_collection"},
		{name: "a child with a tree parent", child: storyTaskID, parent: otherEpicID, want: "links.part_of_has_parent"},
		{name: "a parent that ranks no higher", child: awayTaskID, parent: hiddenTaskID, before: func(h *partHarness) {
			h.set.Writer.Permits = placeSight{}
		}, want: "links.part_of_level"},
		{name: "another parent already set", child: awayTaskID, parent: epicID, before: func(h *partHarness) {
			task := h.items.stored[awayTaskID]
			task.PartOf = hiddenEpicID
			h.items.stored[awayTaskID] = task
		}, want: "links.cardinality"},
		{name: "a loop through a tree parent", child: epicID, parent: awayTaskID, before: func(h *partHarness) {
			// The away task is a part of the epic's own task, so the epic would sit below itself.
			task := h.items.stored[awayTaskID]
			task.PartOf = storyTaskID
			h.items.stored[awayTaskID] = task
		}, want: "links.cycle"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newPartHarness()
			if c.before != nil {
				c.before(h)
			}
			before := len(h.events.appended)
			_, err := h.set.Execute(context.Background(), actor(), SetEntryPartOfCommand{ItemID: c.child, ParentID: c.parent})
			if c.wantNotFound {
				if got := shared.AsError(err); !errors.Is(err, shared.ErrNotFound) || got.DetailCode != "items.not_found" {
					t.Fatalf("answered %v, want items.not_found", err)
				}
			} else if got := shared.AsError(err); got == nil || got.DetailCode != c.want {
				t.Fatalf("answered %v, want %s", err, c.want)
			}
			if len(h.events.appended) != before {
				t.Error("a refusal announced something")
			}
		})
	}
}

// UC-WRK-48 check 1 (server half): an epic of another collection becomes a task's parent there;
// the write is announced, recorded for offline clients with the parent's collection beside its id,
// written into the history and audited. The same parent again writes nothing; clearing it does.
func TestAParentInAnotherPlaceIsSetOnceAndCleared(t *testing.T) {
	h := newPartHarness()
	ctx := context.Background()
	set, err := h.set.Execute(ctx, actor(), SetEntryPartOfCommand{ItemID: awayTaskID, ParentID: epicID})
	if err != nil {
		t.Fatalf("set: %v", err)
	}
	if set.PartOf != epicID || set.Version != 2 {
		t.Fatalf("part of %v at version %d", set.PartOf, set.Version)
	}
	if len(h.events.appended) != 1 || len(h.changes.recorded) != 1 {
		t.Fatalf("%d events, %d changes", len(h.events.appended), len(h.changes.recorded))
	}
	change := h.changes.recorded[0]
	if change.Field != domain.FieldPartOfID || change.Payload[domain.FieldPartOfID] != epicID.String() ||
		change.Payload[PartOfCollectionKey] != collectionID.String() {
		t.Errorf("change record %+v", change)
	}
	if verbs := h.history.verbs(); len(verbs) != 1 || verbs[0] != activity.ItemPartOfSet {
		t.Errorf("history %v", verbs)
	}
	again, err := h.set.Execute(ctx, actor(), SetEntryPartOfCommand{ItemID: awayTaskID, ParentID: epicID})
	if err != nil || again.Version != 2 || len(h.events.appended) != 1 {
		t.Fatalf("the same parent again: %v at %d, %d events", err, again.Version, len(h.events.appended))
	}
	cleared, err := h.clear.Execute(ctx, actor(), ClearEntryPartOfCommand{ItemID: awayTaskID})
	if err != nil || !cleared.PartOf.IsZero() || cleared.Version != 3 {
		t.Fatalf("clear: %v, part of %v at %d", err, cleared.PartOf, cleared.Version)
	}
	if last := h.changes.recorded[len(h.changes.recorded)-1]; last.Payload[domain.FieldPartOfID] != nil {
		t.Errorf("the clearing recorded %v", last.Payload)
	}
	if _, err := h.clear.Execute(ctx, actor(), ClearEntryPartOfCommand{ItemID: awayTaskID}); err != nil || len(h.events.appended) != 2 {
		t.Errorf("clearing nothing: %v, %d events", err, len(h.events.appended))
	}
}

// UC-WRK-48 checks 2 and 3 (server halves), T-36: a parent the reader may not read shows as not
// available, without its id; progress counts only the children and parts the reader may read.
func TestAReaderSeesOnlyWhatTheyMayReadOfTheParentAndTheProgress(t *testing.T) {
	h := newPartHarness()
	ctx := context.Background()
	for _, id := range []shared.ID{awayTaskID, awayDoneID, hiddenTaskID} {
		part := h.items.stored[id]
		part.PartOf = epicID
		h.items.stored[id] = part
	}
	hiddenPart := h.items.stored[hiddenTaskID]

	refs, err := h.reading.parentsOf(ctx, actor(), []domain.WorkItem{h.items.stored[awayTaskID]})
	if err != nil {
		t.Fatal(err)
	}
	if ref := refs[awayTaskID]; ref["available"] != true || ref["id"] != epicID.String() {
		t.Errorf("a readable parent: %v", ref)
	}
	hiddenPart.PartOf = hiddenEpicID
	refs, err = h.reading.parentsOf(ctx, actor(), []domain.WorkItem{hiddenPart})
	if err != nil {
		t.Fatal(err)
	}
	if ref := refs[hiddenTaskID]; len(ref) != 1 || ref["available"] != false {
		t.Errorf("an unreadable parent leaks %v", ref)
	}

	progress, err := h.reading.progressOf(ctx, actor(), []domain.WorkItem{h.items.stored[epicID]})
	if err != nil {
		t.Fatal(err)
	}
	// The epic's task in the tree, and two of its three parts: the hidden collection's is not
	// counted.
	if got := progress[epicID]; got != (domain.Progress{Done: 1, Total: 3}) {
		t.Errorf("a member reads %+v, want 1 of 3", got)
	}

	h.authorizer.shares = []shared.ID{epicID}
	guest, err := h.reading.progressOf(ctx, actor(), []domain.WorkItem{h.items.stored[epicID]})
	if err != nil {
		t.Fatal(err)
	}
	// A guest of the epic alone: its task is not shared with them, so the tree counts nothing.
	if got := guest[epicID]; got != (domain.Progress{Done: 1, Total: 2}) {
		t.Errorf("a guest of the entry reads %+v, want 1 of 2", got)
	}

	// A requester holds REQUEST without READ (service.IsRequester): their reach into the
	// collection is refused, so progress fails closed instead of counting what they may not read.
	h.authorizer.shares, h.authorizer.err = nil, shared.ErrForbidden.WithDetail("access.not_permitted")
	if requester, err := h.reading.progressOf(ctx, actor(), []domain.WorkItem{h.items.stored[epicID]}); err == nil {
		t.Errorf("a requester reads %+v", requester[epicID])
	}
}
