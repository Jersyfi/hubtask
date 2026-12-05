// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// ladderChangeFixture is epicLadder's collection with two epics standing alone, the first with a
// task below it, and a task of its own.
type ladderChangeFixture struct {
	collection         shared.ID
	epic               string
	epicA, epicB, task shared.ID
	taskUnderA         shared.ID
}

func seedLadderChangeFixture(ctx context.Context, t *testing.T) ladderChangeFixture {
	t.Helper()
	seedMemberships(ctx, t)
	f := ladderChangeFixture{collection: collectionFor(ctx, t, tenantB, authorB)}
	f.epic = epicLadder(ctx, t, f.collection)
	f.epicA, f.epicB, f.task, f.taskUnderA = freshID(t), freshID(t), freshID(t), freshID(t)
	epicA := taskIn(tenantB, authorB, f.collection, f.epicA, freshName(t), "a0")
	epicA.Level = f.epic
	epicB := taskIn(tenantB, authorB, f.collection, f.epicB, freshName(t), "a1")
	epicB.Level = f.epic
	task := taskIn(tenantB, authorB, f.collection, f.task, freshName(t), "a2")
	under := taskIn(tenantB, authorB, f.collection, f.taskUnderA, freshName(t), "a0")
	under.ParentID, under.Path, under.Depth = f.epicA, epicA.ChildPath(f.taskUnderA), 2
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []domain.WorkItem{epicA, epicB, task, under} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding the entries: %v", err)
	}
	return f
}

// The repository test and the cross-tenant negative test for LevelEntries: B's counts, links, run and
// move against the database; tenant A, naming B's collection, counts nothing, reads no link and
// moves nothing.
func TestLevelEntriesAnswerOnlyTheCallersEntries(t *testing.T) {
	ctx := context.Background()
	f := seedLadderChangeFixture(ctx, t)
	repo := itemRepo()

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if counts, err := repo.CountLevelInCollection(ctx, f.collection); err != nil || len(counts) != 0 {
			t.Errorf("CountLevelInCollection: A counted B's entries: %+v %v", counts, err)
		}
		if links, err := repo.LevelLinksInCollection(ctx, f.collection, domain.ItemTask, f.epic); err != nil ||
			len(links.Children)+len(links.Parents)+len(links.PartOf)+len(links.Parts) != 0 || links.Standalone {
			t.Errorf("LevelLinksInCollection: A read B's links: %+v %v", links, err)
		}
		if run, err := repo.LevelRunInCollection(ctx, f.collection, domain.ItemTask, []string{"task", f.epic}, []string{f.epic}); err != nil || run != 0 {
			t.Errorf("LevelRunInCollection: A read B's run: %d %v", run, err)
		}
		if moved, err := repo.MoveLevelEntries(ctx, f.collection, domain.ItemTask, f.epic, "task", 500, time.Now().UTC()); err != nil || len(moved) != 0 {
			t.Errorf("MoveLevelEntries: A moved B's entries: %v %v", moved, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("A's attempt: %v", err)
	}

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		counts, err := repo.CountLevelInCollection(ctx, f.collection)
		if err != nil {
			return err
		}
		byLevel := map[string][2]int{}
		for _, count := range counts {
			byLevel[count.Level] = [2]int{count.Entries, count.WithChildren}
		}
		if byLevel[f.epic] != [2]int{2, 1} || byLevel["task"] != [2]int{2, 0} {
			t.Errorf("CountLevelInCollection: %+v", counts)
		}
		links, err := repo.LevelLinksInCollection(ctx, f.collection, domain.ItemTask, f.epic)
		if err != nil {
			return err
		}
		if len(links.Children) != 1 || links.Children[0] != "task" || len(links.Parents) != 0 || !links.Standalone {
			t.Errorf("LevelLinksInCollection: %+v", links)
		}
		// The epic with its task below is a run of two once the epics are tasks; the task of its
		// own holds no epic and is not counted.
		if run, err := repo.LevelRunInCollection(ctx, f.collection, domain.ItemTask, []string{"task", f.epic}, []string{f.epic}); err != nil || run != 2 {
			t.Errorf("LevelRunInCollection: %d %v, want 2", run, err)
		}
		first, err := repo.MoveLevelEntries(ctx, f.collection, domain.ItemTask, f.epic, "task", 1, time.Now().UTC())
		if err != nil {
			return err
		}
		rest, err := repo.MoveLevelEntries(ctx, f.collection, domain.ItemTask, f.epic, "task", 500, time.Now().UTC())
		if err != nil {
			return err
		}
		if len(first) != 1 || len(rest) != 1 || first[0] == rest[0] {
			t.Errorf("MoveLevelEntries moved %v, then %v", first, rest)
		}
		return nil
	}); err != nil {
		t.Fatalf("B's own: %v", err)
	}
	if got := readEntry(ctx, t, tenantB, f.epicB); got.Level != "" || got.Version != 2 {
		t.Errorf("the moved epic stands on %q at version %d", got.Level, got.Version)
	}
}
