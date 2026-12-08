// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// Which statuses a board's columns show (migration 0395), against a real database: written,
// read left to right, replaced whole, a status in one column only, a deleted column's rows left
// out, and a cross-tenant negative for every method (gate SG-3).

func bucketStatusRepo() postgres.BucketStatusRepository { return postgres.NewBucketStatusRepository() }

func readMapping(ctx context.Context, t *testing.T, tenant, collection shared.ID) []work.ColumnStatus {
	t.Helper()
	var mapping []work.ColumnStatus
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		mapping, err = bucketStatusRepo().List(ctx, collection)
		return err
	}); err != nil {
		t.Fatalf("reading the mapping: %v", err)
	}
	return mapping
}

func TestABoardsMappingIsWrittenReadAndReplaced(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	first := seedBucket(ctx, t, tenantA, collection, "a0")
	second := seedBucket(ctx, t, tenantA, collection, "a1")

	mapping := []work.ColumnStatus{
		{BucketID: second.ID, Status: "review"}, {BucketID: first.ID, Status: "open"},
		{BucketID: second.ID, Status: "doing"},
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return bucketStatusRepo().Replace(ctx, collection, mapping)
	}); err != nil {
		t.Fatalf("writing the mapping: %v", err)
	}
	want := []work.ColumnStatus{
		{BucketID: first.ID, Status: "open"}, {BucketID: second.ID, Status: "doing"},
		{BucketID: second.ID, Status: "review"},
	}
	if got := readMapping(ctx, t, tenantA, collection); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return bucketStatusRepo().Replace(ctx, collection, []work.ColumnStatus{{BucketID: first.ID, Status: "doing"}})
	}); err != nil {
		t.Fatalf("replacing the mapping: %v", err)
	}
	if got := readMapping(ctx, t, tenantA, collection); !slices.Equal(got, []work.ColumnStatus{{BucketID: first.ID, Status: "doing"}}) {
		t.Errorf("the replacement left %v", got)
	}

	t.Run("a status sits in one column only", func(t *testing.T) {
		err := write(ctx, t, tenantA, func(ctx context.Context) error {
			return bucketStatusRepo().Replace(ctx, collection, []work.ColumnStatus{
				{BucketID: first.ID, Status: "open"}, {BucketID: second.ID, Status: "open"},
			})
		})
		if err == nil {
			t.Fatal("one status went into two columns")
		}
	})

	t.Run("a column of another board is refused", func(t *testing.T) {
		_, other := hubWithCollection(ctx, t, tenantA, authorA)
		foreign := seedBucket(ctx, t, tenantA, other, "a0")
		err := write(ctx, t, tenantA, func(ctx context.Context) error {
			return bucketStatusRepo().Replace(ctx, collection, []work.ColumnStatus{{BucketID: foreign.ID, Status: "open"}})
		})
		if !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("another board's column was mapped: %v", err)
		}
	})

	t.Run("a deleted column's rows are left out", func(t *testing.T) {
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			return bucketStatusRepo().Replace(ctx, collection, []work.ColumnStatus{
				{BucketID: first.ID, Status: "open"}, {BucketID: second.ID, Status: "doing"},
			})
		}); err != nil {
			t.Fatalf("writing the mapping: %v", err)
		}
		gone, _, err := findBucket(ctx, t, tenantA, second.ID).Deleted(time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			return bucketRepo().SetDeleted(ctx, gone, gone.Version)
		}); err != nil {
			t.Fatalf("deleting the column: %v", err)
		}
		if got := readMapping(ctx, t, tenantA, collection); !slices.Equal(got, []work.ColumnStatus{{BucketID: first.ID, Status: "open"}}) {
			t.Errorf("the deleted column still shows: %v", got)
		}
	})
}

// The cross-tenant negative for both methods (gate SG-3).
func TestABoardsMappingIsInvisibleFromAnotherTenant(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	column := seedBucket(ctx, t, tenantA, collection, "a0")
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return bucketStatusRepo().Replace(ctx, collection, []work.ColumnStatus{{BucketID: column.ID, Status: "open"}})
	}); err != nil {
		t.Fatalf("writing the mapping: %v", err)
	}

	t.Run("list", func(t *testing.T) {
		if got := readMapping(ctx, t, tenantB, collection); len(got) != 0 {
			t.Errorf("tenant B read tenant A's mapping: %v", got)
		}
	})

	t.Run("replace", func(t *testing.T) {
		err := write(ctx, t, tenantB, func(ctx context.Context) error {
			return bucketStatusRepo().Replace(ctx, collection, []work.ColumnStatus{{BucketID: column.ID, Status: "doing"}})
		})
		if !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("tenant B wrote into tenant A's board: %v", err)
		}
		if got := readMapping(ctx, t, tenantA, collection); !slices.Equal(got, []work.ColumnStatus{{BucketID: column.ID, Status: "open"}}) {
			t.Errorf("tenant B's clear reached tenant A: %v", got)
		}
	})
}

// The counts and writes a change of level makes (domain-model.md §3.5a): cells by status, column
// and completion; open entries without a column put into one; a column's entries given a status.
func TestABoardsCellsAndLevelWrites(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	open := seedBoardColumn(ctx, t, tenantA, collection, "a0", false)
	done := seedBoardColumn(ctx, t, tenantA, collection, "a1", true)
	inOpen := seedOnBoard(ctx, t, tenantA, authorA, collection, open.ID, false, "")
	loose := seedOnBoard(ctx, t, tenantA, authorA, collection, "", false, "")
	looseDone := seedOnBoard(ctx, t, tenantA, authorA, collection, "", true, "")
	seedOnBoard(ctx, t, tenantA, authorA, collection, done.ID, true, "")
	at := created.Add(time.Hour)

	var cells []work.BoardCell
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		cells, err = bucketStatusRepo().Cells(ctx, collection, "")
		return err
	}); err != nil {
		t.Fatalf("counting the cells: %v", err)
	}
	total := 0
	for _, cell := range cells {
		total += cell.Count
	}
	if len(cells) != 4 || total != 4 {
		t.Errorf("cells %v, want four of one entry each", cells)
	}

	var placed []shared.ID
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		moved, err := bucketStatusRepo().PlaceUnplaced(ctx, collection, "", false, open.ID, at)
		for _, entry := range moved {
			placed = append(placed, entry.ID)
		}
		return err
	}); err != nil {
		t.Fatalf("placing the entries without a column: %v", err)
	}
	if !slices.Equal(placed, []shared.ID{loose}) {
		t.Errorf("placed %v, want only the open entry without a column", placed)
	}
	if got := readEntry(ctx, t, tenantA, looseDone); !got.BucketID.IsZero() {
		t.Errorf("a completed entry was placed by the open pass: %s", got.BucketID)
	}

	var statused []shared.ID
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		moved, err := bucketStatusRepo().SetStatusInColumn(ctx, collection, "", open.ID, false, "open", at)
		for _, entry := range moved {
			statused = append(statused, entry.ID)
		}
		if err != nil {
			return err
		}
		moved, err = bucketStatusRepo().SetStatusInColumn(ctx, collection, "", "", true, "done", at)
		for _, entry := range moved {
			statused = append(statused, entry.ID)
		}
		return err
	}); err != nil {
		t.Fatalf("giving the entries a status: %v", err)
	}
	if len(statused) != 3 || !slices.Contains(statused, inOpen) || !slices.Contains(statused, looseDone) {
		t.Errorf("statused %v, want the open column's two and the completed one without a column", statused)
	}
	if got := readEntry(ctx, t, tenantA, looseDone); got.Status != "done" {
		t.Errorf("status %q, want done", got.Status)
	}
}

func TestABoardsCellsAndLevelWritesAreInvisibleFromAnotherTenant(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	column := seedBoardColumn(ctx, t, tenantA, collection, "a0", false)
	entry := seedOnBoard(ctx, t, tenantA, authorA, collection, "", false, "")
	inColumn := seedOnBoard(ctx, t, tenantA, authorA, collection, column.ID, false, "")
	withStatus := seedOnBoard(ctx, t, tenantA, authorA, collection, "", false, "open")
	versions := map[shared.ID]int{}
	for _, id := range []shared.ID{entry, inColumn, withStatus} {
		versions[id] = readEntry(ctx, t, tenantA, id).Version
	}
	at := created.Add(time.Hour)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		cells, err := bucketStatusRepo().Cells(ctx, collection, "")
		if err != nil || len(cells) != 0 {
			return errors.Join(err, errors.New("tenant B counted tenant A's board"))
		}
		moved, err := bucketStatusRepo().PlaceUnplaced(ctx, collection, "", false, column.ID, at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B placed tenant A's entries"))
		}
		moved, err = bucketStatusRepo().SetStatusInColumn(ctx, collection, "", "", false, "open", at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B gave tenant A's entries a status"))
		}
		moved, err = bucketStatusRepo().PlaceByCompletion(ctx, collection, "", false, "", column.ID, at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B placed tenant A's entries by completion"))
		}
		moved, err = bucketStatusRepo().PlaceByStatus(ctx, collection, "", "open", column.ID, at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B placed tenant A's entries by status"))
		}
		moved, err = bucketStatusRepo().CompleteInColumn(ctx, collection, "", column.ID, authorB, at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B completed tenant A's entries"))
		}
		moved, err = bucketStatusRepo().ClearBoardColumns(ctx, collection, "elsewhere", 10, at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B cleared tenant A's columns"))
		}
		moved, err = bucketStatusRepo().PlaceByStatusBatch(ctx, collection, "", "open", column.ID, 10, at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B placed a batch of tenant A's entries by status"))
		}
		moved, err = bucketStatusRepo().PlaceUnplacedBatch(ctx, collection, "", false, column.ID, 10, at)
		if err != nil || len(moved) != 0 {
			return errors.Join(err, errors.New("tenant B placed a batch of tenant A's entries"))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []shared.ID{entry, inColumn, withStatus} {
		if got := readEntry(ctx, t, tenantA, id); got.Version != versions[id] {
			t.Errorf("tenant A's entry changed: %+v", got)
		}
	}
}

// The six statements stand on the board level the caller names (D-9): an own level's entries,
// same-level children among them, are counted and written, the system tasks beside them are not -
// and on the system task the reverse.
func TestABoardsWritesReachOnlyItsLevel(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	open := seedBoardColumn(ctx, t, tenantA, collection, "a0", false)
	done := seedBoardColumn(ctx, t, tenantA, collection, "a1", true)
	own := ownLevelIn(ctx, t, tenantA)
	at := created.Add(time.Hour)

	onLevel := func(level string, parent *work.WorkItem, column shared.ID, status string) work.WorkItem {
		t.Helper()
		item := taskIn(tenantA, authorA, collection, freshID(t), freshName(t), "a0")
		item.Level, item.BucketID, item.Status = level, column, status
		if parent != nil {
			item.ParentID, item.Path, item.Depth = parent.ID, parent.ChildPath(item.ID), parent.Depth+1
		}
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			_, err := itemRepo().Insert(ctx, item)
			return err
		}); err != nil {
			t.Fatalf("seeding the entry: %v", err)
		}
		return item
	}
	root := onLevel(own, nil, "", "")
	child := onLevel(own, &root, "", "")
	system := onLevel("", nil, "", "")
	ownInDone := onLevel(own, nil, done.ID, "")
	systemInDone := onLevel("", nil, done.ID, "")
	ownStatused := onLevel(own, nil, "", "doing")
	systemStatused := onLevel("", nil, "", "doing")

	count := func(level string) int {
		t.Helper()
		var cells []work.BoardCell
		if err := read(ctx, t, tenantA, func(ctx context.Context) error {
			var err error
			cells, err = bucketStatusRepo().Cells(ctx, collection, level)
			return err
		}); err != nil {
			t.Fatalf("counting the cells: %v", err)
		}
		total := 0
		for _, cell := range cells {
			total += cell.Count
		}
		return total
	}
	if got := count(own); got != 4 {
		t.Errorf("the own level counts %d entries, want 4", got)
	}
	if got := count(""); got != 3 {
		t.Errorf("the system task counts %d entries, want 3", got)
	}

	ids := func(moved []repository.MovedEntry) []shared.ID {
		out := make([]shared.ID, 0, len(moved))
		for _, entry := range moved {
			out = append(out, entry.ID)
		}
		slices.Sort(out)
		return out
	}
	want := func(items ...work.WorkItem) []shared.ID {
		out := make([]shared.ID, 0, len(items))
		for _, item := range items {
			out = append(out, item.ID)
		}
		slices.Sort(out)
		return out
	}
	for _, step := range []struct {
		name string
		run  func(ctx context.Context) ([]repository.MovedEntry, error)
		want []shared.ID
	}{
		{"place by status", func(ctx context.Context) ([]repository.MovedEntry, error) {
			return bucketStatusRepo().PlaceByStatus(ctx, collection, own, "doing", open.ID, at)
		}, want(ownStatused)},
		{"complete in the done column", func(ctx context.Context) ([]repository.MovedEntry, error) {
			return bucketStatusRepo().CompleteInColumn(ctx, collection, own, done.ID, authorA, at)
		}, want(ownInDone)},
		{"place by completion", func(ctx context.Context) ([]repository.MovedEntry, error) {
			return bucketStatusRepo().PlaceByCompletion(ctx, collection, own, false, "", open.ID, at)
		}, want(root, child)},
		{"set the status in a column", func(ctx context.Context) ([]repository.MovedEntry, error) {
			return bucketStatusRepo().SetStatusInColumn(ctx, collection, own, open.ID, false, "open", at)
		}, want(root, child)},
		{"place the unplaced on the system task", func(ctx context.Context) ([]repository.MovedEntry, error) {
			return bucketStatusRepo().PlaceUnplaced(ctx, collection, "", false, open.ID, at)
		}, want(system)},
	} {
		var moved []repository.MovedEntry
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			var err error
			moved, err = step.run(ctx)
			return err
		}); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got := ids(moved); !slices.Equal(got, step.want) {
			t.Errorf("%s moved %v, want %v", step.name, got, step.want)
		}
	}
	if got := readEntry(ctx, t, tenantA, systemInDone.ID); got.Completion.IsCompleted {
		t.Error("the own level's done column completed a system task")
	}
	if got := readEntry(ctx, t, tenantA, systemStatused.ID); !got.BucketID.IsZero() {
		t.Errorf("the own level's status placed a system task in %s", got.BucketID)
	}
}

// The batches of a change of the board level (contract.md §4): each writes at most its bound and
// answers the column each entry left; a batch after the last finds nothing, so the walk ends, and
// the board level's own entries keep their columns.
func TestABoardLevelChangeMovesItsEntriesInBatches(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	open := seedBoardColumn(ctx, t, tenantA, collection, "a0", false)
	done := seedBoardColumn(ctx, t, tenantA, collection, "a1", true)
	own := ownLevelIn(ctx, t, tenantA)
	at := created.Add(time.Hour)

	onLevel := func(level string, column shared.ID, completed bool, status string) shared.ID {
		t.Helper()
		item := taskIn(tenantA, authorA, collection, freshID(t), freshName(t), "a0")
		item.Level, item.BucketID, item.Status = level, column, status
		if completed {
			item = item.Completed(authorA, created)
		}
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			if _, err := itemRepo().Insert(ctx, item); err != nil || !completed {
				return err
			}
			return itemRepo().SetCompletion(ctx, item, item.Version)
		}); err != nil {
			t.Fatalf("seeding the entry: %v", err)
		}
		return item.ID
	}
	formerOpen := onLevel("", open.ID, false, "")
	formerDone := onLevel("", done.ID, true, "")
	formerThird := onLevel("", open.ID, false, "")
	staying := onLevel(own, open.ID, false, "")
	unplacedOpen := onLevel(own, "", false, "")
	unplacedDone := onLevel(own, "", true, "")
	statused := onLevel(own, "", false, "doing")

	batch := func(run func(ctx context.Context) ([]repository.MovedEntry, error)) []repository.MovedEntry {
		t.Helper()
		var moved []repository.MovedEntry
		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			var err error
			moved, err = run(ctx)
			return err
		}); err != nil {
			t.Fatalf("a batch: %v", err)
		}
		return moved
	}
	clearing := func(ctx context.Context) ([]repository.MovedEntry, error) {
		return bucketStatusRepo().ClearBoardColumns(ctx, collection, own, 2, at)
	}
	first, second, third := batch(clearing), batch(clearing), batch(clearing)
	if len(first) != 2 || len(second) != 1 || len(third) != 0 {
		t.Fatalf("the clearing batches moved %d, %d and %d, want 2, 1 and 0", len(first), len(second), len(third))
	}
	left := map[shared.ID]shared.ID{}
	for _, entry := range append(first, second...) {
		left[entry.ID] = entry.From
	}
	if left[formerOpen] != open.ID || left[formerDone] != done.ID || left[formerThird] != open.ID {
		t.Errorf("the columns left are %v", left)
	}
	for _, id := range []shared.ID{formerOpen, formerDone, formerThird} {
		if got := readEntry(ctx, t, tenantA, id); !got.BucketID.IsZero() {
			t.Errorf("the former board level's entry %s stands in %s", id, got.BucketID)
		}
	}
	if got := readEntry(ctx, t, tenantA, staying); got.BucketID != open.ID {
		t.Errorf("the board level's own entry left its column: %s", got.BucketID)
	}

	placed := batch(func(ctx context.Context) ([]repository.MovedEntry, error) {
		return bucketStatusRepo().PlaceUnplacedBatch(ctx, collection, own, true, done.ID, 1, at)
	})
	if len(placed) != 1 || placed[0].ID != unplacedDone {
		t.Errorf("the completed batch placed %+v, want %s", placed, unplacedDone)
	}
	placed = batch(func(ctx context.Context) ([]repository.MovedEntry, error) {
		return bucketStatusRepo().PlaceUnplacedBatch(ctx, collection, own, false, open.ID, 1, at)
	})
	if len(placed) != 1 || placed[0].ID != unplacedOpen {
		t.Errorf("the open batch placed %+v, want %s", placed, unplacedOpen)
	}
	placed = batch(func(ctx context.Context) ([]repository.MovedEntry, error) {
		return bucketStatusRepo().PlaceByStatusBatch(ctx, collection, own, "doing", open.ID, 5, at)
	})
	if len(placed) != 1 || placed[0].ID != statused || !placed[0].From.IsZero() {
		t.Errorf("the status batch placed %+v, want %s from no column", placed, statused)
	}
	if again := batch(func(ctx context.Context) ([]repository.MovedEntry, error) {
		return bucketStatusRepo().PlaceByStatusBatch(ctx, collection, own, "doing", open.ID, 5, at)
	}); len(again) != 0 {
		t.Errorf("a second status batch moved %d entries", len(again))
	}
}
