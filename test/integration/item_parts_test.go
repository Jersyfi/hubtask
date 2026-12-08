// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// The repository test and the cross-tenant negative test for ItemParts and ClearPartsOfPurged
// (data.md §10): B's epic holds two parts in another collection and two children of its own; B
// locks, walks, counts and lists them, and the purge's clearing bumps each part. Tenant A, naming
// B's entries, locks nothing, walks nothing, writes nothing, counts nothing and lists nothing.
func TestItemPartsAnswerOnlyTheCallersEntries(t *testing.T) {
	ctx := context.Background()
	home := collectionFor(ctx, t, tenantB, authorB)
	away := collectionFor(ctx, t, tenantB, authorB)
	repo, trash := itemRepo(), trashRepo()

	epicID, doneChildID, openChildID, partID, donePartID := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	epic := taskIn(tenantB, authorB, home, epicID, "Epic", "a0")
	child := func(id shared.ID) work.WorkItem {
		c := taskIn(tenantB, authorB, home, id, "Child", "a1")
		c.Type, c.ParentID, c.Path, c.Depth = work.ItemWorkPackage, epicID, epic.ChildPath(id), 2
		return c
	}
	part := taskIn(tenantB, authorB, away, partID, "Part", "a0")
	donePart := taskIn(tenantB, authorB, away, donePartID, "Done part", "a1")
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{epic, child(doneChildID), child(openChildID), part, donePart} {
			if _, err := repo.Insert(ctx, item); err != nil {
				return err
			}
		}
		now := time.Now().UTC()
		for _, done := range []work.WorkItem{child(doneChildID), donePart} {
			done.Completion = work.Completion{IsCompleted: true, CompletedAt: &now, CompletedBy: authorB}
			done.UpdatedAt = now
			if err := repo.SetCompletion(ctx, done, 1); err != nil {
				return err
			}
		}
		for p, version := range map[*work.WorkItem]int{&part: 1, &donePart: 2} {
			next := *p
			next.PartOf, next.UpdatedAt = epicID, now
			if err := repo.SetPartOf(ctx, next, version); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing B's entries: %v", err)
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := repo.Lock(ctx, epicID); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("Lock: A locked B's entry: %v", err)
		}
		if chain, ended, err := repo.Chain(ctx, partID); err != nil || len(chain) != 0 || ended {
			t.Errorf("Chain: A walked B's entries: %v %v %v", chain, ended, err)
		}
		stolen := part
		stolen.PartOf, stolen.UpdatedAt = "", time.Now().UTC()
		if err := repo.SetPartOf(ctx, stolen, 2); !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("SetPartOf: A changed B's entry: %v", err)
		}
		if counted, err := repo.ChildProgress(ctx, []shared.ID{epicID}, nil); err != nil || len(counted) != 0 {
			t.Errorf("ChildProgress: A counted B's children: %v %v", counted, err)
		}
		if counted, err := repo.PartProgress(ctx, []shared.ID{epicID}); err != nil || len(counted) != 0 {
			t.Errorf("PartProgress: A counted B's parts: %v %v", counted, err)
		}
		if page, err := repo.ListParts(ctx, epicID, []shared.ID{away}, repository.Page{Size: 10}); err != nil || len(page.Items) != 0 {
			t.Errorf("ListParts: A listed B's parts: %v %v", page.Items, err)
		}
		if cleared, err := trash.ClearPartsOfPurged(ctx, []shared.ID{epicID}, time.Now().UTC()); err != nil || len(cleared) != 0 {
			t.Errorf("ClearPartsOfPurged: A cleared B's parts: %v %v", cleared, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("A's attempt: %v", err)
	}

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if err := repo.Lock(ctx, epicID); err != nil {
			return err
		}
		chain, ended, err := repo.Chain(ctx, partID)
		if err != nil {
			return err
		}
		if !slices.Equal(chain, []shared.ID{partID, epicID}) || !ended {
			t.Errorf("Chain: %v ended %v", chain, ended)
		}
		children, err := repo.ChildProgress(ctx, []shared.ID{epicID}, nil)
		if err != nil {
			return err
		}
		if children[epicID] != (work.Progress{Done: 1, Total: 2}) {
			t.Errorf("ChildProgress: %v", children)
		}
		shown, err := repo.ChildProgress(ctx, []shared.ID{epicID}, []shared.ID{openChildID})
		if err != nil {
			return err
		}
		if shown[epicID] != (work.Progress{Done: 0, Total: 1}) {
			t.Errorf("ChildProgress bounded: %v", shown)
		}
		parts, err := repo.PartProgress(ctx, []shared.ID{epicID})
		if err != nil {
			return err
		}
		if len(parts) != 1 || parts[0].CollectionID != away || parts[0].Progress != (work.Progress{Done: 1, Total: 2}) {
			t.Errorf("PartProgress: %+v", parts)
		}
		page, err := repo.ListParts(ctx, epicID, []shared.ID{away}, repository.Page{Size: 10})
		if err != nil {
			return err
		}
		if len(page.Items) != 2 || page.Items[0].ID != partID || page.Items[0].PartOf != epicID {
			t.Errorf("ListParts: %v", page.Items)
		}
		if elsewhere, err := repo.ListParts(ctx, epicID, []shared.ID{home}, repository.Page{Size: 10}); err != nil || len(elsewhere.Items) != 0 {
			t.Errorf("ListParts in a collection not named: %v %v", elsewhere.Items, err)
		}
		cleared, err := trash.ClearPartsOfPurged(ctx, []shared.ID{epicID}, time.Now().UTC())
		if err != nil {
			return err
		}
		slices.SortFunc(cleared, func(a, b repository.ClearedPart) int { return strings.Compare(a.ID.String(), b.ID.String()) })
		if !slices.Equal(cleared, []repository.ClearedPart{{ID: partID, Was: epicID}, {ID: donePartID, Was: epicID}}) {
			t.Errorf("ClearPartsOfPurged: %v", cleared)
		}
		after, err := repo.Find(ctx, partID)
		if err != nil {
			return err
		}
		if !after.PartOf.IsZero() || after.Version != 3 {
			t.Errorf("after the clearing: part of %v at version %d", after.PartOf, after.Version)
		}
		return nil
	}); err != nil {
		t.Fatalf("B's own: %v", err)
	}
}

// The repository test and the cross-tenant negative test for SnapshotRepository.PartOfCollections:
// B reads the collection of its parent in another place, trashed or not; A, naming B's parent,
// reads nothing.
func TestTheSnapshotReadsAParentsCollectionOnlyInItsTenant(t *testing.T) {
	ctx := context.Background()
	away := collectionFor(ctx, t, tenantB, authorB)
	parentID := freshID(t)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, taskIn(tenantB, authorB, away, parentID, "Parent", "a0"))
		return err
	}); err != nil {
		t.Fatalf("writing B's parent: %v", err)
	}

	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		got, err := snapshotRepo().PartOfCollections(ctx, []shared.ID{parentID, freshID(t)})
		if err != nil {
			return err
		}
		if len(got) != 1 || got[parentID] != away {
			t.Errorf("B read %v, want its parent in %s alone", got, away)
		}
		return nil
	}); err != nil {
		t.Fatalf("B reading: %v", err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		got, err := snapshotRepo().PartOfCollections(ctx, []shared.ID{parentID})
		if err != nil || len(got) != 0 {
			t.Errorf("A read B's parent: %v %v", got, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("A reading: %v", err)
	}
}
