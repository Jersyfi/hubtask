// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// The trash against the real database: the cascade, the batch that makes a restore exact,
// the view over both aggregates, the hard delete - and a cross-tenant negative for every one of
// them (gate SG-3).
//
// This is the first path in the system that removes data, so the negatives matter more here than
// anywhere else: a scope that leaked would not show up as a wrong answer but as somebody else's
// work being gone.

var (
	deletedAt  = created.Add(2 * time.Hour)
	restoredAt = created.Add(3 * time.Hour)

	// Who did the deleting, for the stamp migration 0070 added. A person rather than an automation,
	// because that is the case the trash screen exists to show.
	deletedByUser = work.DeletedBy{
		Kind: shared.ActorUser,
		ID:   shared.MustParseID("0192f000-0000-7000-8000-0000000000e1"),
	}
)

func trashRepo() postgres.TrashRepository { return postgres.NewTrashRepository(pageCursors()) }

// subtree writes a task with a work package and an activity under it, and hands back the three
// identifiers in that order. The shape every subtree test needs, written once.
func trashableSubtree(
	ctx context.Context, t *testing.T, tenant, author, collection shared.ID,
) (work.WorkItem, work.WorkItem, work.WorkItem) {
	t.Helper()
	repo := itemRepo()

	taskID, packageID, activityID := freshID(t), freshID(t), freshID(t)
	task := taskIn(tenant, author, collection, taskID, "Weekly shop", "a0")
	pkg := work.WorkItem{
		ID: packageID, TenantID: tenant, CollectionID: collection, Type: work.ItemWorkPackage,
		ParentID: taskID, Path: task.ChildPath(packageID), Depth: 2, Title: "Dairy aisle",
		OrderKey: "a0", CreatedBy: author, CreatedAt: created, UpdatedAt: created, Version: 1,
	}
	activity := work.WorkItem{
		ID: activityID, TenantID: tenant, CollectionID: collection, Type: work.ItemActivity,
		ParentID: packageID, Path: pkg.ChildPath(activityID), Depth: 3, Title: "Milk",
		OrderKey: "a0", CreatedBy: author, CreatedAt: created, UpdatedAt: created, Version: 1,
	}

	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{task, pkg, activity} {
			if _, err := repo.Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding the subtree: %v", err)
	}
	return task, pkg, activity
}

// trashItem puts one item and its subtree into the trash, as the use case will: the domain stamps
// the row, the repository writes it.
func trashItem(
	ctx context.Context, t *testing.T, tenant shared.ID, item work.WorkItem, batch shared.ID,
	at time.Time,
) int {
	t.Helper()

	stamped, _, err := item.Trashed(at, batch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}

	var moved int
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		moved, err = itemRepo().TrashSubtree(ctx, repository.ItemTrash{
			Item: stamped, Prefix: item.Path, BatchID: batch, ExpectedVersion: item.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("trashing the item: %v", err)
	}
	return moved
}

// I-C2, the first half: one deletion, one batch, over the whole subtree.
func TestTrashingAnItemTakesItsSubtreeUnderOneBatch(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantA, authorA)
	task, pkg, activity := trashableSubtree(ctx, t, tenantA, authorA, collection)
	batch := freshID(t)

	if moved := trashItem(ctx, t, tenantA, task, batch, deletedAt); moved != 3 {
		t.Errorf("the deletion took %d rows, want 3", moved)
	}

	for _, item := range []work.WorkItem{task, pkg, activity} {
		stored := findItem(ctx, t, tenantA, item.ID)
		if !stored.IsTrashed() {
			t.Errorf("%s is not in the trash", stored.Title)
		}
		if stored.TrashBatchID != batch {
			t.Errorf("%s carries batch %q, want %q", stored.Title, stored.TrashBatchID, batch)
		}
		if !stored.DeletedAt.Equal(deletedAt) {
			t.Errorf("%s was deleted at %v, want %v", stored.Title, stored.DeletedAt, deletedAt)
		}
		if stored.Version != item.Version+1 {
			t.Errorf("%s is at version %d, want %d", stored.Title, stored.Version, item.Version+1)
		}
	}
}

// I-C2, the second half, and the acceptance criterion this task is judged on: a restore takes
// exactly the batch, and leaves a separate deletion inside the same subtree where it is.
func TestRestoringTakesExactlyTheBatchAndNoOtherDeletion(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantA, authorA)
	task, pkg, activity := trashableSubtree(ctx, t, tenantA, authorA, collection)

	// The activity is deleted on its own first, and then the whole task on top of it.
	own, whole := freshID(t), freshID(t)
	trashItem(ctx, t, tenantA, activity, own, deletedAt)
	if moved := trashItem(ctx, t, tenantA, task, whole, deletedAt.Add(time.Hour)); moved != 2 {
		t.Errorf("the second deletion took %d rows, want 2 - the activity was already in the trash", moved)
	}

	if stored := findItem(ctx, t, tenantA, activity.ID); stored.TrashBatchID != own {
		t.Fatalf("the activity was adopted into batch %q, want its own %q", stored.TrashBatchID, own)
	}

	trashed := findItem(ctx, t, tenantA, task.ID)
	restored, _, err := trashed.Restored(restoredAt)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}

	var back int
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		back, err = itemRepo().RestoreBatch(ctx, repository.ItemTrash{
			Item: restored, BatchID: whole, ExpectedVersion: trashed.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("restoring the batch: %v", err)
	}
	if back != 2 {
		t.Errorf("the restore brought back %d rows, want 2", back)
	}

	for _, item := range []work.WorkItem{task, pkg} {
		if stored := findItem(ctx, t, tenantA, item.ID); stored.IsTrashed() {
			t.Errorf("%s is still in the trash", stored.Title)
		}
	}
	if stored := findItem(ctx, t, tenantA, activity.ID); !stored.IsTrashed() {
		t.Error("the activity's own deletion was undone by somebody else's restore")
	}
}

// A container's deletion reaches two tables and three levels: the hub, its collections, and every
// entry in them.
func TestTrashingAHubTakesItsCollectionsAndTheirEntries(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	trashableSubtree(ctx, t, tenantA, authorA, collectionID)
	batch := freshID(t)

	hub := findContainer(ctx, t, tenantA, hubID)
	stamped, _, err := hub.Trashed(deletedAt, batch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}

	var cascade repository.Cascade
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		cascade, err = containerRepo().TrashSubtree(ctx, repository.ContainerTrash{
			Container: stamped, BatchID: batch, ExpectedVersion: hub.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("trashing the hub: %v", err)
	}

	if len(cascade.Collections) != 1 || cascade.Collections[0] != collectionID {
		t.Errorf("the cascade names %v, want the one collection %q", cascade.Collections, collectionID)
	}
	if cascade.Items != 3 {
		t.Errorf("the cascade took %d entries, want 3", cascade.Items)
	}
	if stored := findContainer(ctx, t, tenantA, collectionID); stored.TrashBatchID != batch {
		t.Errorf("the collection carries batch %q, want the hub's %q", stored.TrashBatchID, batch)
	}
	if rows := countIn(ctx, t,
		`SELECT count(*) FROM work_item WHERE collection_id = $1 AND trash_batch_id = $2`,
		collectionID.String(), batch.String()); rows != 3 {
		t.Errorf("%d entries carry the hub's batch, want 3", rows)
	}
}

// And back out again, whole.
func TestRestoringAHubBringsBackItsCollectionsAndTheirEntries(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	trashableSubtree(ctx, t, tenantA, authorA, collectionID)
	batch := freshID(t)

	hub := findContainer(ctx, t, tenantA, hubID)
	stamped, _, err := hub.Trashed(deletedAt, batch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := containerRepo().TrashSubtree(ctx, repository.ContainerTrash{
			Container: stamped, BatchID: batch, ExpectedVersion: hub.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("trashing the hub: %v", err)
	}

	trashed := findContainer(ctx, t, tenantA, hubID)
	restored, _, err := trashed.Restored(restoredAt)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}

	var cascade repository.Cascade
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		cascade, err = containerRepo().RestoreBatch(ctx, repository.ContainerTrash{
			Container: restored, BatchID: batch, ExpectedVersion: trashed.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("restoring the hub: %v", err)
	}

	if len(cascade.Collections) != 1 {
		t.Errorf("the restore brought back %d collections, want 1", len(cascade.Collections))
	}
	if cascade.Items != 3 {
		t.Errorf("the restore brought back %d entries, want 3", cascade.Items)
	}
	if rows := countIn(ctx, t,
		`SELECT count(*) FROM work_item WHERE collection_id = $1 AND deleted_at IS NOT NULL`,
		collectionID.String()); rows != 0 {
		t.Errorf("%d entries are still in the trash after the restore", rows)
	}
}

// The trash view: one entry per deletion, not one per deleted row. A hub with a collection and
// three entries under it is one line, because it was one act.
func TestTheTrashListsTheRootOfEachDeletionOnce(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	trashableSubtree(ctx, t, tenantA, authorA, collectionID)

	// A second, unrelated deletion in another hub, so that the page has something to be a page of.
	otherCollection := collectionFor(ctx, t, tenantA, authorA)
	loose, _, _ := trashableSubtree(ctx, t, tenantA, authorA, otherCollection)
	trashItem(ctx, t, tenantA, loose, freshID(t), deletedAt.Add(time.Hour))

	hubBatch := freshID(t)
	hub := findContainer(ctx, t, tenantA, hubID)
	stamped, _, err := hub.Trashed(deletedAt, hubBatch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := containerRepo().TrashSubtree(ctx, repository.ContainerTrash{
			Container: stamped, BatchID: hubBatch, ExpectedVersion: hub.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("trashing the hub: %v", err)
	}

	page := listTrash(ctx, t, tenantA, repository.Page{Size: 50})

	roots := map[shared.ID]work.TrashEntry{}
	for _, entry := range page.Entries {
		roots[entry.ID] = entry
	}
	if _, listed := roots[hubID]; !listed {
		t.Error("the deleted hub is not in the trash")
	}
	if _, listed := roots[collectionID]; listed {
		t.Error("the collection is listed separately, although it went with its hub")
	}
	if entry, listed := roots[loose.ID]; !listed {
		t.Error("the separately deleted task is not in the trash")
	} else if entry.Kind != work.TrashItemKind || entry.Subtype != string(work.ItemTask) {
		t.Errorf("the task is listed as %s/%s", entry.Kind, entry.Subtype)
	}
	for _, entry := range page.Entries {
		if entry.ID != hubID && entry.CollectionID == collectionID {
			t.Errorf("%q came along with the hub and is listed in its own right", entry.Title)
		}
	}

	// Newest first, which is the order somebody looking for what they just deleted needs.
	if len(page.Entries) < 2 {
		t.Fatalf("the trash holds %d entries, want at least 2", len(page.Entries))
	}
	if page.Entries[0].DeletedAt.Before(page.Entries[1].DeletedAt) {
		t.Error("the trash is not ordered newest deletion first")
	}

	// Who, beside when (0070). Asserted here rather than only in the domain, because this is the
	// only level at which a column that is written and never read - or read and never written -
	// looks like a working feature everywhere else.
	entry, listed := roots[hubID]
	if !listed {
		t.Fatal("the deleted hub is not in the trash")
	}
	if entry.DeletedBy != deletedByUser {
		t.Errorf("the trash says %+v deleted the hub, want %+v", entry.DeletedBy, deletedByUser)
	}
}

// The keyset walks the whole trash exactly once, with no row seen twice and none skipped - the
// off-by-one that shows up as a single missing entry rather than as a failure.
func TestTheTrashPagesWithoutLosingAnEntry(t *testing.T) {
	ctx := context.Background()
	collection := collectionFor(ctx, t, tenantB, authorB)

	deleted := map[shared.ID]bool{}
	for i := range 5 {
		task, _, _ := trashableSubtree(ctx, t, tenantB, authorB, collection)
		trashItem(ctx, t, tenantB, task, freshID(t), deletedAt.Add(time.Duration(i)*time.Minute))
		deleted[task.ID] = true
	}

	seen := map[shared.ID]int{}
	cursor := ""
	for range 10 {
		page := listTrash(ctx, t, tenantB, repository.Page{Size: 2, Cursor: cursor})
		for _, entry := range page.Entries {
			seen[entry.ID]++
		}
		if !page.Info.HasMore {
			break
		}
		cursor = page.Info.NextCursor
	}

	for id := range deleted {
		switch seen[id] {
		case 1:
		case 0:
			t.Errorf("%s was skipped by the walk", id)
		default:
			t.Errorf("%s was returned %d times", id, seen[id])
		}
	}
}

func listTrash(
	ctx context.Context, t *testing.T, tenant shared.ID, page repository.Page,
) repository.TrashPage {
	t.Helper()

	var result repository.TrashPage
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		result, err = trashRepo().List(ctx, page, "", shared.ID(""))
		return err
	}); err != nil {
		t.Fatalf("reading the trash: %v", err)
	}
	return result
}

// The hard delete, and the order the schema insists on: a hub whose collections are still there
// refuses to go, which is ON DELETE RESTRICT doing the remembering rather than this code.
func TestPurgingRemovesTheSubtreeAndTakesTheContainersInOrder(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	task, _, _ := trashableSubtree(ctx, t, tenantA, authorA, collectionID)

	var ids []shared.ID
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		ids, err = trashRepo().SubtreeIDs(ctx, task.Path)
		return err
	}); err != nil {
		t.Fatalf("reading the subtree: %v", err)
	}
	if len(ids) != 3 {
		t.Fatalf("the subtree holds %d identifiers, want 3", len(ids))
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		gone, err := trashRepo().PurgeItems(ctx, ids)
		if err != nil {
			return err
		}
		if gone != 3 {
			t.Errorf("%d rows were purged, want 3", gone)
		}
		return nil
	}); err != nil {
		t.Fatalf("purging the subtree: %v", err)
	}
	if rows := countIn(ctx, t,
		`SELECT count(*) FROM work_item WHERE id = $1`, task.ID.String()); rows != 0 {
		t.Error("the purged task is still there")
	}

	// The hub before its collection is refused, and the other way round works.
	err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := trashRepo().PurgeContainers(ctx, []shared.ID{hubID})
		return err
	})
	if err == nil {
		t.Error("a hub was purged while its collection was still there")
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if _, err := trashRepo().PurgeContainers(ctx, []shared.ID{collectionID}); err != nil {
			return err
		}
		_, err := trashRepo().PurgeContainers(ctx, []shared.ID{hubID})
		return err
	}); err != nil {
		t.Fatalf("purging the collection and then the hub: %v", err)
	}
	if rows := countIn(ctx, t,
		`SELECT count(*) FROM container WHERE id IN ($1, $2)`,
		hubID.String(), collectionID.String()); rows != 0 {
		t.Error("the purged containers are still there")
	}
}

// What stays below a row a sweep wants to remove: the cascades on `work_item.parent_id` and
// `work_item.collection_id` would take it along, so the purge keeps the parent back
// (data-retention.md §4 item 6). Every depth counts, and so does a collection under a hub.
func TestWhatStaysBelowATrashedRowIsCounted(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	task, pkg, activity := trashableSubtree(ctx, t, tenantA, authorA, collectionID)

	keptBelow := func(tenant shared.ID, ids, going []shared.ID) map[shared.ID]int {
		t.Helper()
		var kept map[shared.ID]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			kept, err = trashRepo().KeptBelow(ctx, ids, going)
			return err
		}); err != nil {
			t.Fatalf("counting what stays below: %v", err)
		}
		return kept
	}
	all := []shared.ID{task.ID, pkg.ID, activity.ID, collectionID, hubID}

	// The package stays: the task above it keeps something, the activity below it nothing.
	kept := keptBelow(tenantA, all, []shared.ID{task.ID, activity.ID, collectionID, hubID})
	for id, want := range map[shared.ID]int{
		task.ID: 1, pkg.ID: 0, activity.ID: 0, collectionID: 1, hubID: 1,
	} {
		if kept[id] != want {
			t.Errorf("%v keeps %d below it, want %d", id, kept[id], want)
		}
	}

	// Nothing is going: every row below counts, the collection under the hub included.
	kept = keptBelow(tenantA, all, nil)
	for id, want := range map[shared.ID]int{
		task.ID: 2, pkg.ID: 1, activity.ID: 0, collectionID: 3, hubID: 4,
	} {
		if kept[id] != want {
			t.Errorf("with nothing going, %v keeps %d below it, want %d", id, kept[id], want)
		}
	}

	// Everything goes: nothing stays.
	if kept = keptBelow(tenantA, all, all); len(kept) != 0 {
		t.Errorf("with everything going, the answer is %v, want nothing", kept)
	}

	// The other workspace learns nothing about these rows (SG-3).
	if kept = keptBelow(tenantB, all, nil); len(kept) != 0 {
		t.Errorf("another workspace was told %v", kept)
	}
}

// An empty list is not a statement. The commonest retention run is the one with nothing to do, and
// it should cost no round trip at all.
// The trash read judges a deletion against the legal holds row by row, as the retention pass does,
// so it needs every row of the batch with the levels a hold could name: a hub's own row, its
// collection under it, and each entry with its collection, its hub and its path. A second
// deletion is not in the answer.
func TestADeletionsRowsComeBackWithTheirLevels(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	task, pkg, activity := trashableSubtree(ctx, t, tenantA, authorA, collectionID)
	batch := freshID(t)

	hub := findContainer(ctx, t, tenantA, hubID)
	stamped, _, err := hub.Trashed(deletedAt, batch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := containerRepo().TrashSubtree(ctx, repository.ContainerTrash{
			Container: stamped, BatchID: batch, ExpectedVersion: hub.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("trashing the hub: %v", err)
	}

	otherCollection := collectionFor(ctx, t, tenantA, authorA)
	other, _, _ := trashableSubtree(ctx, t, tenantA, authorA, otherCollection)
	trashItem(ctx, t, tenantA, other, freshID(t), deletedAt)

	var members []repository.TrashMember
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		members, err = trashRepo().BatchMembers(ctx, []shared.ID{batch})
		return err
	}); err != nil {
		t.Fatalf("reading the deletion's rows: %v", err)
	}

	got := map[shared.ID]repository.TrashMember{}
	for _, member := range members {
		if member.BatchID != batch {
			t.Errorf("%s carries batch %q, want %q", member.ID, member.BatchID, batch)
		}
		got[member.ID] = member
	}
	if len(got) != 5 {
		t.Fatalf("the deletion came back with %d rows, want the hub, its collection and three entries", len(got))
	}
	if h := got[hubID]; h.Kind != work.TrashContainerKind || !h.HubID.IsZero() || h.Path != "" {
		t.Errorf("the hub came back as %+v", h)
	}
	if c := got[collectionID]; c.Kind != work.TrashContainerKind || c.HubID != hubID {
		t.Errorf("the collection came back as %+v, want its hub %q", c, hubID)
	}
	for _, item := range []work.WorkItem{task, pkg, activity} {
		m := got[item.ID]
		if m.Kind != work.TrashItemKind || m.HubID != hubID || m.CollectionID != collectionID || m.Path != item.Path {
			t.Errorf("%s came back as %+v", item.Title, m)
		}
	}
	if _, leaked := got[other.ID]; leaked {
		t.Error("another deletion's row came back with this one")
	}

	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		members, err = trashRepo().BatchMembers(ctx, nil)
		return err
	}); err != nil || len(members) != 0 {
		t.Errorf("asking for no deletion answered %d rows, %v", len(members), err)
	}
}

func TestPurgingNothingIsNotAStatement(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)

	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		// A read-only transaction: a DELETE reaching the database here would fail outright, which
		// is what makes this an assertion rather than a hope.
		if _, err := trashRepo().PurgeItems(ctx, nil); err != nil {
			return err
		}
		_, err := trashRepo().PurgeContainers(ctx, nil)
		return err
	}); err != nil {
		t.Errorf("purging an empty list reached the database: %v", err)
	}
}

// The cross-tenant negatives, one per method that writes or reads across the boundary (gate SG-3).
//
// Every one of them is the same shape and the same answer: the other tenant's rows are not there,
// so the update matches nothing and the caller is told what it is told when a row has moved on. The
// answers are deliberately indistinguishable - a caller that could tell "it belongs to somebody
// else" from "it changed" would have a way to confirm that an identifier exists elsewhere
// (multi-tenancy.md §2).
func TestNoTenantsTrashReachesAnother(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	task, _, _ := trashableSubtree(ctx, t, tenantA, authorA, collectionID)
	batch := freshID(t)

	stampedItem, _, err := task.Trashed(deletedAt, batch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}
	hub := findContainer(ctx, t, tenantA, hubID)
	stampedHub, _, err := hub.Trashed(deletedAt, batch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}

	t.Run("trashing an item", func(t *testing.T) {
		err := write(ctx, t, tenantB, func(ctx context.Context) error {
			_, err := itemRepo().TrashSubtree(ctx, repository.ItemTrash{
				Item: stampedItem, Prefix: task.Path, BatchID: batch, ExpectedVersion: task.Version,
			})
			return err
		})
		if !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("trashing across the boundary reported %v", err)
		}
	})

	t.Run("archiving an item", func(t *testing.T) {
		archived, _, err := task.Archived(deletedAt)
		if err != nil {
			t.Fatalf("the transition was refused: %v", err)
		}
		err = write(ctx, t, tenantB, func(ctx context.Context) error {
			return itemRepo().SetArchived(ctx, archived, task.Version)
		})
		if !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("archiving across the boundary reported %v", err)
		}
	})

	t.Run("trashing a container", func(t *testing.T) {
		err := write(ctx, t, tenantB, func(ctx context.Context) error {
			_, err := containerRepo().TrashSubtree(ctx, repository.ContainerTrash{
				Container: stampedHub, BatchID: batch, ExpectedVersion: hub.Version,
			})
			return err
		})
		if !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("trashing a container across the boundary reported %v", err)
		}
	})

	// The rest of the deletion is now real, so that the reads below have something to fail to find.
	trashItem(ctx, t, tenantA, task, batch, deletedAt)

	t.Run("listing the trash", func(t *testing.T) {
		page := listTrash(ctx, t, tenantB, repository.Page{Size: 50})
		for _, entry := range page.Entries {
			if entry.ID == task.ID {
				t.Error("another tenant's deletion is in this tenant's trash")
			}
		}
	})

	t.Run("reading a subtree", func(t *testing.T) {
		var ids []shared.ID
		if err := read(ctx, t, tenantB, func(ctx context.Context) error {
			var err error
			ids, err = trashRepo().SubtreeIDs(ctx, task.Path)
			return err
		}); err != nil {
			t.Fatalf("reading a foreign subtree: %v", err)
		}
		if len(ids) != 0 {
			t.Errorf("another tenant's subtree came back with %d rows", len(ids))
		}
	})

	t.Run("reading a deletion's rows", func(t *testing.T) {
		var members []repository.TrashMember
		if err := read(ctx, t, tenantB, func(ctx context.Context) error {
			var err error
			members, err = trashRepo().BatchMembers(ctx, []shared.ID{batch})
			return err
		}); err != nil {
			t.Fatalf("reading a foreign deletion: %v", err)
		}
		if len(members) != 0 {
			t.Errorf("another tenant's deletion came back with %d rows", len(members))
		}
	})

	t.Run("restoring a batch", func(t *testing.T) {
		trashed := findItem(ctx, t, tenantA, task.ID)
		restored, _, err := trashed.Restored(restoredAt)
		if err != nil {
			t.Fatalf("the transition was refused: %v", err)
		}
		err = write(ctx, t, tenantB, func(ctx context.Context) error {
			_, err := itemRepo().RestoreBatch(ctx, repository.ItemTrash{
				Item: restored, BatchID: batch, ExpectedVersion: trashed.Version,
			})
			return err
		})
		if !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("restoring across the boundary reported %v", err)
		}
		if stored := findItem(ctx, t, tenantA, task.ID); !stored.IsTrashed() {
			t.Error("another tenant's restore took this tenant's deletion out of the trash")
		}
	})

	t.Run("purging", func(t *testing.T) {
		if err := write(ctx, t, tenantB, func(ctx context.Context) error {
			if _, err := trashRepo().PurgeItems(ctx, []shared.ID{task.ID}); err != nil {
				return err
			}
			_, err := trashRepo().PurgeContainers(ctx, []shared.ID{collectionID, hubID})
			return err
		}); err != nil {
			t.Fatalf("purging across the boundary: %v", err)
		}
		if rows := countIn(ctx, t,
			`SELECT count(*) FROM work_item WHERE id = $1`, task.ID.String()); rows != 1 {
			t.Error("another tenant purged this tenant's entry")
		}
		if rows := countIn(ctx, t,
			`SELECT count(*) FROM container WHERE id IN ($1, $2)`,
			hubID.String(), collectionID.String()); rows != 2 {
			t.Error("another tenant purged this tenant's containers")
		}
	})
}

// The one trash against the real database (user-experience.md §5.9): a trashed page tree is listed
// once, at its root, a whiteboard beside it, the kind filter narrows to one kind, a deletion's rows
// carry whose words are in them - and none of it reaches another workspace (gate SG-3).
func TestTheOneTrashListsPagesAndWhiteboardsWithinTheirWorkspace(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	collection := collectionFor(ctx, t, tenantA, authorA)
	pool := adminPool(ctx, t)
	var hub string
	if err := pool.QueryRow(ctx, `SELECT parent_id::text FROM container WHERE tenant_id = $1 AND id = $2`,
		tenantA.String(), collection.String()).Scan(&hub); err != nil {
		t.Fatalf("reading the hub: %v", err)
	}
	trashedAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	root, below, alone, board := freshID(t), freshID(t), freshID(t), freshID(t)
	pageAt := func(id shared.ID, parentID any, deleted time.Time) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, parent_id, title, order_key, created_by,
			created_at, updated_by, updated_at, deleted_at) VALUES ($1, $2, $3, $4, 'P', 'a', $5, $6, $5, $6, $6)`,
			id.String(), tenantA.String(), hub, parentID, authorA.String(), deleted); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
	}
	pageAt(root, nil, trashedAt)
	pageAt(below, root.String(), trashedAt)
	// Trashed on its own before its parent went: its own deletion, listed in its own right.
	pageAt(alone, root.String(), trashedAt.Add(-time.Minute))
	if _, err := pool.Exec(ctx, `INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at,
		updated_by, updated_at, deleted_at) VALUES ($1, $2, $3, 'B', $4, $5, $4, $5, $5)`,
		board.String(), tenantA.String(), hub, authorA.String(), trashedAt); err != nil {
		t.Fatalf("writing a board: %v", err)
	}

	listed := map[shared.ID]work.TrashEntry{}
	for _, entry := range listTrash(ctx, t, tenantA, repository.Page{Size: 200}).Entries {
		listed[entry.ID] = entry
	}
	if entry, ok := listed[root]; !ok || entry.Kind != work.TrashPageKind || entry.BatchID != root || entry.HubID.String() != hub {
		t.Errorf("the trashed page tree's root is listed as %+v (listed %v)", entry, ok)
	}
	if _, ok := listed[below]; ok {
		t.Error("a page trashed with its parent is listed in its own right")
	}
	if entry, ok := listed[alone]; !ok || entry.ParentID != root {
		t.Errorf("a page trashed on its own earlier is listed as %+v (listed %v)", entry, ok)
	}
	if entry, ok := listed[board]; !ok || entry.Kind != work.TrashWhiteboardKind || entry.DeletedBy.IsKnown() {
		t.Errorf("the trashed board is listed as %+v (listed %v)", entry, ok)
	}

	var boards repository.TrashPage
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		boards, err = trashRepo().List(ctx, repository.Page{Size: 200}, work.TrashWhiteboardKind, shared.ID(""))
		return err
	}); err != nil {
		t.Fatalf("reading the boards in the trash: %v", err)
	}
	for _, entry := range boards.Entries {
		if entry.Kind != work.TrashWhiteboardKind {
			t.Errorf("narrowed to boards, the trash answered a %s", entry.Kind)
		}
	}
	if len(boards.Entries) == 0 {
		t.Error("narrowed to boards, the trash answered none")
	}

	members := func(tenant shared.ID) []repository.TrashMember {
		t.Helper()
		var out []repository.TrashMember
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			out, err = trashRepo().BatchMembers(ctx, []shared.ID{root, board})
			return err
		}); err != nil {
			t.Fatalf("reading the deletions' rows: %v", err)
		}
		return out
	}
	rows := map[shared.ID]repository.TrashMember{}
	for _, member := range members(tenantA) {
		rows[member.ID] = member
	}
	for _, id := range []shared.ID{root, below, alone, board} {
		member, ok := rows[id]
		if !ok {
			t.Errorf("%s is not among the deletions' rows", id)
			continue
		}
		if len(member.Contributors) != 1 || member.Contributors[0] != authorA {
			t.Errorf("%s carries the contributors %v, want its creator", id, member.Contributors)
		}
	}
	if rows[below].BatchID != root || rows[board].BatchID != board {
		t.Errorf("the rows are keyed %s and %s, want the page tree's root and the board", rows[below].BatchID, rows[board].BatchID)
	}

	t.Run("another workspace", func(t *testing.T) {
		for _, entry := range listTrash(ctx, t, tenantB, repository.Page{Size: 200}).Entries {
			if entry.ID == root || entry.ID == alone || entry.ID == board {
				t.Error("another workspace's page or board is in this workspace's trash")
			}
		}
		if foreign := members(tenantB); len(foreign) != 0 {
			t.Errorf("another workspace's deletions came back with %d rows", len(foreign))
		}
	})
}

// Who trashed a page or a board is recorded by the write that trashes it, listed by the one trash,
// and forgotten by its restore; another workspace's trash write touches nothing (migration 0378).
func TestTheOneTrashNamesWhoTrashedAPageOrABoard(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	collection := collectionFor(ctx, t, tenantA, authorA)
	pool := adminPool(ctx, t)
	var hub string
	if err := pool.QueryRow(ctx, `SELECT parent_id::text FROM container WHERE tenant_id = $1 AND id = $2`,
		tenantA.String(), collection.String()).Scan(&hub); err != nil {
		t.Fatalf("reading the hub: %v", err)
	}
	created := time.Now().UTC().Add(-time.Hour).Truncate(time.Microsecond)
	page, board := freshID(t), freshID(t)
	if _, err := pool.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by,
		created_at, updated_by, updated_at) VALUES ($1, $2, $3, 'P', 'a', $4, $5, $4, $5)`,
		page.String(), tenantA.String(), hub, authorA.String(), created); err != nil {
		t.Fatalf("writing a page: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at,
		updated_by, updated_at) VALUES ($1, $2, $3, 'B', $4, $5, $4, $5)`,
		board.String(), tenantA.String(), hub, authorA.String(), created); err != nil {
		t.Fatalf("writing a board: %v", err)
	}
	pages, boards := postgres.NewPageRepository(), postgres.NewWhiteboardRepository()
	trashedAt := created.Add(time.Minute)
	trashBoard := func(tenant shared.ID) error {
		return write(ctx, t, tenant, func(ctx context.Context) error {
			current, err := boards.FindForUpdate(ctx, board)
			if err != nil {
				return err
			}
			next := current
			next.DeletedAt, next.DeletedByKind, next.UpdatedBy, next.UpdatedAt = &trashedAt, shared.ActorUser, authorA, trashedAt
			return boards.Update(ctx, next, current.Version)
		})
	}

	t.Run("another workspace", func(t *testing.T) {
		_ = write(ctx, t, tenantB, func(ctx context.Context) error {
			if count, _ := pages.Trash(ctx, page, authorB, shared.ActorUser, trashedAt); count != 0 {
				t.Errorf("another workspace trashed %d pages", count)
			}
			return nil
		})
		if err := trashBoard(tenantB); err == nil {
			t.Error("another workspace trashed the board")
		}
	})

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := pages.Trash(ctx, page, authorA, shared.ActorUser, trashedAt)
		return err
	}); err != nil {
		t.Fatalf("trashing the page: %v", err)
	}
	if err := trashBoard(tenantA); err != nil {
		t.Fatalf("trashing the board: %v", err)
	}
	listed := map[shared.ID]work.TrashEntry{}
	for _, entry := range listTrash(ctx, t, tenantA, repository.Page{Size: 200}).Entries {
		listed[entry.ID] = entry
	}
	for _, id := range []shared.ID{page, board} {
		if by := listed[id].DeletedBy; by.Kind != shared.ActorUser || by.ID != authorA {
			t.Errorf("%s is listed as trashed by %+v, want the author", id, by)
		}
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := pages.Restore(ctx, page, authorA, trashedAt, trashedAt.Add(time.Minute))
		return err
	}); err != nil {
		t.Fatalf("restoring the page: %v", err)
	}
	var kind *string
	if err := pool.QueryRow(ctx, `SELECT deleted_by_type FROM page WHERE id = $1`, page.String()).Scan(&kind); err != nil || kind != nil {
		t.Errorf("a restored page still names who trashed it: %v %v", kind, err)
	}
}

// A hub's pages and boards go with it by cascade (`page_hub_fkey`, `whiteboard_hub_fkey`), so the
// purge takes their field clocks itself: a page's or a board's moved place is stamped with the
// device's reading (data-catalog.md, `field_clock`, "with the entity").
func TestAPurgedHubTakesTheFieldClocksOfItsPagesAndBoards(t *testing.T) {
	ctx := context.Background()
	hub := hubFor(ctx, t, tenantA, authorA)
	pool := adminPool(ctx, t)
	page, board := freshID(t), freshID(t)
	if _, err := pool.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by,
		created_at, updated_by, updated_at) VALUES ($1, $2, $3, 'P', 'a', $4, $5, $4, $5)`,
		page.String(), tenantA.String(), hub.String(), authorA.String(), created); err != nil {
		t.Fatalf("writing a page: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at,
		updated_by, updated_at) VALUES ($1, $2, $3, 'B', $4, $5, $4, $5)`,
		board.String(), tenantA.String(), hub.String(), authorA.String(), created); err != nil {
		t.Fatalf("writing a board: %v", err)
	}
	clock := func(tenant shared.ID, entity string, id shared.ID, field string) {
		t.Helper()
		if _, err := pool.Exec(ctx, `INSERT INTO field_clock (tenant_id, entity, entity_id, field, hlc)
			VALUES ($1, $2, $3, $4, '1797806278803:00000:device-1')`, tenant.String(), entity, id.String(), field); err != nil {
			t.Fatalf("writing a clock: %v", err)
		}
	}
	clock(tenantA, "page", page, "parent_id")
	clock(tenantA, "whiteboard", board, "parent_page_id")
	clock(tenantB, "page", page, "parent_id")
	clock(tenantB, "whiteboard", board, "parent_page_id")

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := trashRepo().PurgeContainers(ctx, []shared.ID{hub})
		return err
	}); err != nil {
		t.Fatalf("purging the hub: %v", err)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM page WHERE id = $1`, page.String()); n != 0 {
		t.Fatal("the hub's page outlived it")
	}
	for _, id := range []shared.ID{page, board} {
		if n := countIn(ctx, t, `SELECT count(*) FROM field_clock WHERE tenant_id = $1 AND entity_id = $2`,
			tenantA.String(), id.String()); n != 0 {
			t.Errorf("%d clocks of %s stayed after its hub was purged", n, id)
		}
		if n := countIn(ctx, t, `SELECT count(*) FROM field_clock WHERE tenant_id = $1 AND entity_id = $2`,
			tenantB.String(), id.String()); n != 1 {
			t.Errorf("another workspace's clock under %s went", id)
		}
	}
}

// A collection's labels and buckets go with it by cascade, and an entry's reminders and series
// with it: each is stamped when it changes (UpdateLabel, UpdateBucket, ChangeReminder, the series),
// so the purge takes their field clocks itself (data-catalog.md, `field_clock`, "with the entity").
func TestAPurgeTakesTheFieldClocksOfWhatGoesByCascade(t *testing.T) {
	ctx := context.Background()
	pool := adminPool(ctx, t)
	collection := collectionFor(ctx, t, tenantA, authorA)
	label, bucket := freshID(t), freshID(t)
	if _, err := pool.Exec(ctx, `INSERT INTO label (id, tenant_id, collection_id, name, color_token)
		VALUES ($1, $2, $3, 'L', 'label-1')`, label.String(), tenantA.String(), collection.String()); err != nil {
		t.Fatalf("writing a label: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO bucket (id, tenant_id, collection_id, name, order_key)
		VALUES ($1, $2, $3, 'B', 'a')`, bucket.String(), tenantA.String(), collection.String()); err != nil {
		t.Fatalf("writing a bucket: %v", err)
	}

	entries := collectionFor(ctx, t, tenantA, authorA)
	task := taskIn(tenantA, authorA, entries, freshID(t), "Weekly shop", "a0")
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, task)
		return err
	}); err != nil {
		t.Fatalf("writing the entry: %v", err)
	}
	reminder, rule := freshID(t), freshID(t)
	if _, err := pool.Exec(ctx, `INSERT INTO reminder (id, tenant_id, item_id, offset_spec)
		VALUES ($1, $2, $3, 'REL:-PT1H')`, reminder.String(), tenantA.String(), task.ID.String()); err != nil {
		t.Fatalf("writing a reminder: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO recurrence_rule (id, tenant_id, source_item_id, rrule, time_zone, mode)
		VALUES ($1, $2, $3, 'FREQ=WEEKLY', 'UTC', 'ON_SCHEDULE')`,
		rule.String(), tenantA.String(), task.ID.String()); err != nil {
		t.Fatalf("writing a series: %v", err)
	}

	clocked := map[shared.ID]string{label: "label", bucket: "bucket", reminder: "reminder", rule: "recurrence_rule"}
	for id, entity := range clocked {
		for _, tenant := range []shared.ID{tenantA, tenantB} {
			if _, err := pool.Exec(ctx, `INSERT INTO field_clock (tenant_id, entity, entity_id, field, hlc)
				VALUES ($1, $2, $3, 'name', '1797806278803:00000:device-1')`,
				tenant.String(), entity, id.String()); err != nil {
				t.Fatalf("writing a clock: %v", err)
			}
		}
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if _, err := trashRepo().PurgeItems(ctx, []shared.ID{task.ID}); err != nil {
			return err
		}
		_, err := trashRepo().PurgeContainers(ctx, []shared.ID{collection})
		return err
	}); err != nil {
		t.Fatalf("purging: %v", err)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM reminder WHERE id = $1`, reminder.String()); n != 0 {
		t.Fatal("the entry's reminder outlived it")
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM label WHERE id = $1`, label.String()); n != 0 {
		t.Fatal("the collection's label outlived it")
	}
	for id, entity := range clocked {
		if n := countIn(ctx, t, `SELECT count(*) FROM field_clock WHERE tenant_id = $1 AND entity_id = $2`,
			tenantA.String(), id.String()); n != 0 {
			t.Errorf("%d clocks of the %s stayed after the purge", n, entity)
		}
		if n := countIn(ctx, t, `SELECT count(*) FROM field_clock WHERE tenant_id = $1 AND entity_id = $2`,
			tenantB.String(), id.String()); n != 1 {
			t.Errorf("another workspace's clock under the %s's identifier went", entity)
		}
	}
}

// A reference to something in the trash is found by what holds it there: its own mark, its hub's
// for a page or a board, which carry none of their own, and its collection's for an entry; another
// workspace never sees it (the cross-tenant negative of TrashedReferenceTargets, SG-3).
func TestTrashedReferenceTargetsFindsWhatTheTrashHoldsWithinItsWorkspace(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hubID, collectionID := hubWithCollection(ctx, t, tenantA, authorA)
	liveHub, _ := hubWithCollection(ctx, t, tenantA, authorA)
	task, _, _ := trashableSubtree(ctx, t, tenantA, authorA, collectionID)
	pool := adminPool(ctx, t)
	now := time.Now().UTC().Truncate(time.Microsecond)
	page, board, livePage := freshID(t), freshID(t), freshID(t)
	for _, p := range []struct{ id, hub shared.ID }{{page, hubID}, {livePage, liveHub}} {
		if _, err := pool.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by,
			created_at, updated_by, updated_at) VALUES ($1, $2, $3, 'P', 'a', $4, $5, $4, $5)`,
			p.id.String(), tenantA.String(), p.hub.String(), authorA.String(), now); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at,
		updated_by, updated_at) VALUES ($1, $2, $3, 'B', $4, $5, $4, $5)`,
		board.String(), tenantA.String(), hubID.String(), authorA.String(), now); err != nil {
		t.Fatalf("writing a board: %v", err)
	}
	ids := []shared.ID{task.ID, page, board, livePage, hubID, collectionID, liveHub}
	trashed := func(tenant shared.ID) map[shared.ID]repository.TrashedTarget {
		t.Helper()
		found := map[shared.ID]repository.TrashedTarget{}
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			rows, err := postgres.NewEntryLinkRepository().Trashed(ctx, ids)
			for _, row := range rows {
				found[row.ID] = row
			}
			return err
		}); err != nil {
			t.Fatalf("reading the trashed targets: %v", err)
		}
		return found
	}
	if found := trashed(tenantA); len(found) != 0 {
		t.Fatalf("nothing is in the trash yet, and %v is", found)
	}

	hub := findContainer(ctx, t, tenantA, hubID)
	batch := freshID(t)
	stamped, _, err := hub.Trashed(deletedAt, batch, deletedByUser)
	if err != nil {
		t.Fatalf("the transition was refused: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := containerRepo().TrashSubtree(ctx, repository.ContainerTrash{
			Container: stamped, BatchID: batch, ExpectedVersion: hub.Version,
		})
		return err
	}); err != nil {
		t.Fatalf("trashing the hub: %v", err)
	}

	found := trashed(tenantA)
	want := map[shared.ID]repository.TrashedTarget{
		task.ID:      {Kind: reference.KindEntry, ID: task.ID, HubID: hubID, CollectionID: collectionID},
		page:         {Kind: reference.KindPage, ID: page, HubID: hubID},
		board:        {Kind: reference.KindWhiteboard, ID: board, HubID: hubID},
		hubID:        {Kind: reference.KindHub, ID: hubID},
		collectionID: {Kind: reference.KindCollection, ID: collectionID, HubID: hubID},
	}
	if len(found) != len(want) {
		t.Errorf("found %d in the trash, want %d: %+v", len(found), len(want), found)
	}
	for id, w := range want {
		if found[id] != w {
			t.Errorf("%s is found as %+v, want %+v", w.Kind, found[id], w)
		}
	}
	if other := trashed(tenantB); len(other) != 0 {
		t.Errorf("another workspace sees this one's trash: %+v", other)
	}
}
