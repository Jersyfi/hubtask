// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// ownLevelIn writes a TASK level of the tenant's own and answers its key, fresh per call.
func ownLevelIn(ctx context.Context, t *testing.T, tenant shared.ID) string {
	t.Helper()
	id := freshID(t)
	key := "own_" + strings.ReplaceAll(id.String(), "-", "")[20:]
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.NewLevelRepository().Insert(ctx, work.LevelDefinition{
			ID: id, TenantID: tenant, Key: key, Name: "Story", PluralName: "Stories", Icon: "task",
			Shape: work.ItemTask, Rank: "n", Children: []string{"work_package"}, Standalone: true,
			CreatedAt: time.Now().UTC(),
		})
	}); err != nil {
		t.Fatalf("writing the level %s: %v", key, err)
	}
	return key
}

// The repository test and the cross-tenant negative test for ItemLevels and the level an entry
// carries (data.md §4.2): B's entry is written on a level of B's own and read back on it; its
// children's levels come back each once and its subtree's shape by its links - an activity under an
// activity a run of one, which reaches the root where the walk starts at the first activity; SetLevel
// back to the system level stores NULL and the column it stands in with it (§3.5a). Tenant A, naming B's entry, writes nothing and reads no level.
func TestItemLevelsAnswerOnlyTheCallersEntries(t *testing.T) {
	ctx := context.Background()
	collectionB := collectionFor(ctx, t, tenantB, authorB)
	own := ownLevelIn(ctx, t, tenantB)
	repo := itemRepo()
	column := seedBoardColumn(ctx, t, tenantB, collectionB, "a0", false)

	taskID, packID, stepID, innerID := freshID(t), freshID(t), freshID(t), freshID(t)
	task := taskIn(tenantB, authorB, collectionB, taskID, "B's", "a0")
	task.Level = own
	pack := taskIn(tenantB, authorB, collectionB, packID, "Pack", "a0")
	pack.Type, pack.ParentID, pack.Path, pack.Depth = work.ItemWorkPackage, taskID, task.ChildPath(packID), 2
	step := taskIn(tenantB, authorB, collectionB, stepID, "Step", "a0")
	step.Type, step.ParentID, step.Path, step.Depth = work.ItemActivity, packID, pack.ChildPath(stepID), 3
	inner := taskIn(tenantB, authorB, collectionB, innerID, "Inner", "a0")
	inner.Type, inner.ParentID, inner.Path, inner.Depth = work.ItemActivity, stepID, step.ChildPath(innerID), 4
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{task, pack, step, inner} {
			if _, err := repo.Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing B's entries: %v", err)
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		stolen := task
		stolen.Level, stolen.UpdatedAt = "", time.Now().UTC()
		if err := repo.SetLevel(ctx, stolen, 1); !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("SetLevel: A changed B's entry: %v", err)
		}
		if levels, err := repo.ChildLevels(ctx, taskID); err != nil || len(levels) != 0 {
			t.Errorf("ChildLevels: A read under B's entry: %v %v", levels, err)
		}
		if shape, err := repo.SubtreeShape(ctx, task, own); err != nil || shape.Height != 1 || len(shape.Links) != 0 {
			t.Errorf("SubtreeShape: A read below B's entry: %+v %v", shape, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("A's attempt: %v", err)
	}

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := repo.Find(ctx, taskID)
		if err != nil {
			return err
		}
		if found.Level != own || found.Version != 1 {
			t.Errorf("Find: level %q version %d, want %q at 1", found.Level, found.Version, own)
		}
		children, err := repo.ChildLevels(ctx, taskID)
		if err != nil {
			return err
		}
		if !slices.Equal(children, []string{"work_package"}) {
			t.Errorf("ChildLevels: %v", children)
		}
		below, err := repo.SubtreeShape(ctx, task, own)
		if err != nil {
			return err
		}
		if want := []work.SubtreeLink{
			{Parent: "activity", Child: "activity", Run: 1},
			{Parent: own, Child: "work_package", Direct: true},
			{Parent: "work_package", Child: "activity"},
		}; below.Height != 4 || !sameLinks(below.Links, want) {
			t.Errorf("SubtreeShape: %+v", below)
		}
		fromStep, err := repo.SubtreeShape(ctx, step, "activity")
		if err != nil {
			return err
		}
		if want := []work.SubtreeLink{{Parent: "activity", Child: "activity", Direct: true, Run: 1, FromRoot: true}}; fromStep.Height != 2 || !sameLinks(fromStep.Links, want) {
			t.Errorf("SubtreeShape from the activity: %+v", fromStep)
		}
		found.Level, found.BucketID, found.UpdatedAt = "task", column.ID, time.Now().UTC()
		if err := repo.SetLevel(ctx, found, 1); err != nil {
			return err
		}
		again, err := repo.Find(ctx, taskID)
		if err != nil {
			return err
		}
		if again.Level != "" || again.EffectiveLevel() != "task" || again.Version != 2 || again.BucketID != column.ID {
			t.Errorf("after SetLevel: level %q column %q version %d", again.Level, again.BucketID, again.Version)
		}
		return nil
	}); err != nil {
		t.Fatalf("B's own: %v", err)
	}
}

// The repository test and the cross-tenant negative test for PartLevels (links.part_of_level):
// B's story in one collection has a parent in another place on B's own level and a part on the
// work package's level below it; both come back, the parent marked apart. Tenant A, naming B's
// story, reads neither.
func TestPartLevelsAnswerOnlyTheCallersEntries(t *testing.T) {
	ctx := context.Background()
	home, away := collectionFor(ctx, t, tenantB, authorB), collectionFor(ctx, t, tenantB, authorB)
	own := ownLevelIn(ctx, t, tenantB)
	repo := itemRepo()
	epicID, storyID, partID := freshID(t), freshID(t), freshID(t)
	epic := taskIn(tenantB, authorB, away, epicID, "Epic", "a0")
	epic.Level = own
	story := taskIn(tenantB, authorB, home, storyID, "Story", "a0")
	part := taskIn(tenantB, authorB, away, partID, "Part", "a1")
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{epic, story, part} {
			if _, err := repo.Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing B's entries: %v", err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx,
		`UPDATE work_item SET part_of_id = CASE id WHEN $1::uuid THEN $2::uuid ELSE $1::uuid END WHERE id IN ($1::uuid, $3::uuid)`,
		storyID.String(), epicID.String(), partID.String()); err != nil {
		t.Fatalf("setting the parents in another place: %v", err)
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if partOf, parts, err := repo.PartLevels(ctx, storyID); err != nil || partOf != "" || len(parts) != 0 {
			t.Errorf("PartLevels: A read B's levels: %q %v %v", partOf, parts, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("A's attempt: %v", err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		partOf, parts, err := repo.PartLevels(ctx, storyID)
		if err != nil {
			return err
		}
		if partOf != own || !slices.Equal(parts, []string{"task"}) {
			t.Errorf("PartLevels: parent %q, parts %v", partOf, parts)
		}
		none, nothing, err := repo.PartLevels(ctx, partID)
		if err != nil || none != "task" || len(nothing) != 0 {
			t.Errorf("PartLevels of the part: %q %v %v", none, nothing, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("B's own: %v", err)
	}
}

// The repository test and the cross-tenant negative test for ShapesIn: each entry comes back with
// its level, empty for its shape's system level, and its path and type; tenant A, naming B's
// collection, reads none.
func TestEntryShapesCarryTheirLevelAndStayInTheirTenant(t *testing.T) {
	ctx := context.Background()
	collectionB := collectionFor(ctx, t, tenantB, authorB)
	own := ownLevelIn(ctx, t, tenantB)
	story := taskIn(tenantB, authorB, collectionB, freshID(t), "Story", "a0")
	story.Level = own
	plain := taskIn(tenantB, authorB, collectionB, freshID(t), "Plain", "a1")
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{story, plain} {
			if _, err := itemRepo().Insert(ctx, item); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing B's entries: %v", err)
	}

	shapesAs := func(tenant shared.ID) map[shared.ID]string {
		t.Helper()
		levels := map[shared.ID]string{}
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			shapes, err := itemRepo().ShapesIn(ctx, []shared.ID{collectionB}, 10)
			for _, shape := range shapes {
				if shape.Type != work.ItemTask || shape.Path == "" {
					t.Errorf("shape %+v", shape)
				}
				levels[shape.ID] = shape.Level
			}
			return err
		}); err != nil {
			t.Fatalf("reading the shapes: %v", err)
		}
		return levels
	}
	got := shapesAs(tenantB)
	if len(got) != 2 || got[story.ID] != own || got[plain.ID] != "" {
		t.Errorf("B's shapes carry the levels %v, want %s on the story and none on the plain task", got, own)
	}
	if stolen := shapesAs(tenantA); len(stolen) != 0 {
		t.Errorf("tenant A read B's shapes: %v", stolen)
	}
}

// sameLinks compares two sets of subtree links whatever their order.
func sameLinks(got, want []work.SubtreeLink) bool {
	order := func(a, b work.SubtreeLink) int {
		return strings.Compare(a.Parent+"/"+a.Child+"/"+strconv.FormatBool(a.Direct), b.Parent+"/"+b.Child+"/"+strconv.FormatBool(b.Direct))
	}
	got, want = slices.Clone(got), slices.Clone(want)
	slices.SortFunc(got, order)
	slices.SortFunc(want, order)
	return slices.Equal(got, want)
}
