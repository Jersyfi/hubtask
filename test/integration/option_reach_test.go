// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// ownHubLevelIn writes a TASK level of the hub's own and answers its key.
func ownHubLevelIn(ctx context.Context, t *testing.T, tenant, hub shared.ID) string {
	t.Helper()
	id := freshID(t)
	key := "hub_" + strings.ReplaceAll(id.String(), "-", "")[20:]
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.NewLevelRepository().Insert(ctx, work.LevelDefinition{
			ID: id, TenantID: tenant, HubID: hub, Key: key, Name: "Story", PluralName: "Stories", Icon: "task",
			Shape: work.ItemTask, Rank: "m", Standalone: true, CreatedAt: time.Now().UTC(),
		})
	}); err != nil {
		t.Fatalf("writing the hub's level %s: %v", key, err)
	}
	return key
}

// entryAt writes a task at a level in the collection and answers its id.
func entryAt(ctx context.Context, t *testing.T, tenant, author, collection shared.ID, level string) shared.ID {
	t.Helper()
	id := freshID(t)
	task := taskIn(tenant, author, collection, id, "Entry", "a0")
	task.Level = level
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, task)
		return err
	}); err != nil {
		t.Fatalf("writing an entry at %s: %v", level, err)
	}
	return id
}

func countOptionReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.OwnLevels, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what own levels hold: %v", err)
	}
	return counts
}

// CountOptionReach for own levels against a real database (UC-WRK-50 check 8, specification
// "levels", data §8.2), with its cross-tenant negative test (gate SG-3): at the workspace every own
// level that is not archived and every entry at an own level outside the trash; at a hub its own
// levels and the entries in its collections at an own level in force there; B's levels and entries
// never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnLevels(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	_, secondList := hubWithCollection(ctx, t, tenant, author)
	workspaceLevel := ownLevelIn(ctx, t, tenant)
	hubLevel := ownHubLevelIn(ctx, t, tenant, first)
	archived := ownHubLevelIn(ctx, t, tenant, first)
	if _, err := admin.Exec(ctx, `UPDATE level SET archived_at = now() WHERE tenant_id = $1 AND key = $2`, tenant.String(), archived); err != nil {
		t.Fatal(err)
	}
	entryAt(ctx, t, tenant, author, firstList, workspaceLevel)
	entryAt(ctx, t, tenant, author, firstList, hubLevel)
	entryAt(ctx, t, tenant, author, firstList, "")
	entryAt(ctx, t, tenant, author, secondList, workspaceLevel)
	trashed := entryAt(ctx, t, tenant, author, firstList, hubLevel)
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	foreignHub, foreignList := hubWithCollection(ctx, t, tenantB, authorB)
	entryAt(ctx, t, tenantB, authorB, foreignList, ownHubLevelIn(ctx, t, tenantB, foreignHub))

	if got, want := countOptionReach(ctx, t, tenant, ""), map[string]int{"levels": 2, "entries": 3}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countOptionReach(ctx, t, tenant, first), map[string]int{"levels": 1, "entries": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countOptionReach(ctx, t, tenantB, first), map[string]int{"levels": 0, "entries": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// entryTypeIn writes a TASK type of the workspace's own, or of the hub's with hub set, and
// answers its key.
func entryTypeIn(ctx context.Context, t *testing.T, tenant, hub shared.ID) string {
	t.Helper()
	id := freshID(t)
	key := "ty_" + strings.ReplaceAll(id.String(), "-", "")[20:]
	now := time.Now().UTC()
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.NewEntryTypeRepository().Insert(ctx, work.EntryType{
			ID: id, TenantID: tenant, HubID: hub, Key: key, Level: work.ItemTask, Name: "Change", Icon: "bug",
			ColorToken: "red", Behaviours: work.EntryBehaviours{Completable: true}, CreatedAt: now, UpdatedAt: now, Version: 1,
		})
	}); err != nil {
		t.Fatalf("writing the type %s: %v", key, err)
	}
	return key
}

// typedEntryIn writes a task of the type in the collection and answers its id.
func typedEntryIn(ctx context.Context, t *testing.T, tenant, author, collection shared.ID, entryType string) shared.ID {
	t.Helper()
	id := freshID(t)
	task := taskIn(tenant, author, collection, id, "Entry", "a0")
	task.EntryType = entryType
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		_, err := itemRepo().Insert(ctx, task)
		return err
	}); err != nil {
		t.Fatalf("writing an entry of %s: %v", entryType, err)
	}
	return id
}

func countTypesReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.TypesForms, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what types and forms hold: %v", err)
	}
	return counts
}

// CountOptionReach for Types and forms (UC-WRK-50 check 8), with its cross-tenant negative test
// (gate SG-3): at the workspace every type of its own that is not archived and every entry of
// such a type outside the trash; at a hub its own types and the entries in its collections of a
// type in force there; B's types and entries never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnTypes(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	second, secondList := hubWithCollection(ctx, t, tenant, author)
	workspaceType := entryTypeIn(ctx, t, tenant, "")
	hubType := entryTypeIn(ctx, t, tenant, first)
	entryTypeIn(ctx, t, tenant, second)
	archived := entryTypeIn(ctx, t, tenant, first)
	if _, err := admin.Exec(ctx, `UPDATE entry_type SET archived_at = now() WHERE tenant_id = $1 AND key = $2`, tenant.String(), archived); err != nil {
		t.Fatal(err)
	}
	typedEntryIn(ctx, t, tenant, author, firstList, workspaceType)
	typedEntryIn(ctx, t, tenant, author, firstList, hubType)
	typedEntryIn(ctx, t, tenant, author, firstList, "")
	typedEntryIn(ctx, t, tenant, author, secondList, workspaceType)
	trashed := typedEntryIn(ctx, t, tenant, author, firstList, hubType)
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	foreignHub, foreignList := hubWithCollection(ctx, t, tenantB, authorB)
	typedEntryIn(ctx, t, tenantB, authorB, foreignList, entryTypeIn(ctx, t, tenantB, foreignHub))

	if got, want := countTypesReach(ctx, t, tenant, ""), map[string]int{"types": 3, "entries": 3}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countTypesReach(ctx, t, tenant, first), map[string]int{"types": 1, "entries": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countTypesReach(ctx, t, tenantB, first), map[string]int{"types": 0, "entries": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// releaseIn writes a planned release of the hub with the entries in it and answers its id.
func releaseIn(ctx context.Context, t *testing.T, tenant, hub shared.ID, entries ...shared.ID) shared.ID {
	t.Helper()
	id := freshID(t)
	now := time.Now().UTC()
	releases := postgres.NewPlanningRepository().Releases()
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := releases.Insert(ctx, planning.Release{
			ID: id, TenantID: tenant, HubID: hub, Name: "Autumn", ReleaseOn: planning.DayOf(now, time.UTC),
			State: planning.ReleasePlanned, CreatedAt: now, UpdatedAt: now, Version: 1,
		}); err != nil {
			return err
		}
		for _, entry := range entries {
			if err := releases.Add(ctx, id, entry, now); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing a release: %v", err)
	}
	return id
}

func countReleasesReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Releases, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what releases hold: %v", err)
	}
	return counts
}

// CountOptionReach for Releases (UC-WRK-50 check 8), with its cross-tenant negative test (gate
// SG-3): at the workspace every release and every entry in one outside the trash; at a hub its own
// releases and their entries; B's never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnReleases(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	second, secondList := hubWithCollection(ctx, t, tenant, author)
	trashed := typedEntryIn(ctx, t, tenant, author, firstList, "")
	releaseIn(ctx, t, tenant, first, typedEntryIn(ctx, t, tenant, author, firstList, ""), trashed)
	releaseIn(ctx, t, tenant, first)
	releaseIn(ctx, t, tenant, second, typedEntryIn(ctx, t, tenant, author, secondList, ""))
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	foreignHub, foreignList := hubWithCollection(ctx, t, tenantB, authorB)
	releaseIn(ctx, t, tenantB, foreignHub, typedEntryIn(ctx, t, tenantB, authorB, foreignList, ""))

	if got, want := countReleasesReach(ctx, t, tenant, ""), map[string]int{"releases": 3, "entries": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countReleasesReach(ctx, t, tenant, first), map[string]int{"releases": 2, "entries": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countReleasesReach(ctx, t, tenantB, first), map[string]int{"releases": 0, "entries": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// baselineIn takes a baseline of the plan, a hub or a collection.
func baselineIn(ctx context.Context, t *testing.T, tenant, plan shared.ID) {
	t.Helper()
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		_, err := postgres.NewPlanningRepository().Baselines().Take(ctx, planning.Baseline{
			ID: freshID(t), TenantID: tenant, PlanID: plan, Name: "Agreed", TakenAt: time.Now().UTC(),
		}, 20)
		return err
	}); err != nil {
		t.Fatalf("taking a baseline: %v", err)
	}
}

func countBaselinesReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Baselines, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what baselines hold: %v", err)
	}
	return counts
}

// CountOptionReach for Baselines and tolerances (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): at the workspace every baseline; at a hub those of the hub's plan and
// of its collections'; B's never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnBaselines(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	second, _ := hubWithCollection(ctx, t, tenant, author)
	baselineIn(ctx, t, tenant, first)
	baselineIn(ctx, t, tenant, firstList)
	baselineIn(ctx, t, tenant, second)
	foreignHub, _ := hubWithCollection(ctx, t, tenantB, authorB)
	baselineIn(ctx, t, tenantB, foreignHub)

	if got, want := countBaselinesReach(ctx, t, tenant, ""), map[string]int{"baselines": 3}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countBaselinesReach(ctx, t, tenant, first), map[string]int{"baselines": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countBaselinesReach(ctx, t, tenantB, first), map[string]int{"baselines": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// estimateOn gives the entry an estimate of three points.
func estimateOn(ctx context.Context, t *testing.T, tenant, entry shared.ID) {
	t.Helper()
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return postgres.NewPlanningRepository().Sprints().SetEstimate(ctx, planning.Estimate{
			EntryID: entry, Unit: planning.Points, Value: 3, UpdatedAt: time.Now().UTC(), Version: 1,
		})
	}); err != nil {
		t.Fatalf("estimating an entry: %v", err)
	}
}

func countEstimatesReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Estimates, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what estimates hold: %v", err)
	}
	return counts
}

// CountOptionReach for Estimates (UC-WRK-50 check 8), with its cross-tenant negative test (gate
// SG-3): at the workspace every estimate of an entry outside the trash; at a hub those in its
// collections; B's never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnEstimates(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	_, secondList := hubWithCollection(ctx, t, tenant, author)
	estimateOn(ctx, t, tenant, typedEntryIn(ctx, t, tenant, author, firstList, ""))
	estimateOn(ctx, t, tenant, typedEntryIn(ctx, t, tenant, author, secondList, ""))
	trashed := typedEntryIn(ctx, t, tenant, author, firstList, "")
	estimateOn(ctx, t, tenant, trashed)
	typedEntryIn(ctx, t, tenant, author, firstList, "")
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	_, foreignList := hubWithCollection(ctx, t, tenantB, authorB)
	estimateOn(ctx, t, tenantB, typedEntryIn(ctx, t, tenantB, authorB, foreignList, ""))

	if got, want := countEstimatesReach(ctx, t, tenant, ""), map[string]int{"estimates": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countEstimatesReach(ctx, t, tenant, first), map[string]int{"estimates": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countEstimatesReach(ctx, t, tenantB, first), map[string]int{"estimates": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// sprintIn plans a sprint of the collection with the entries in it.
func sprintIn(ctx context.Context, t *testing.T, tenant, collection shared.ID, entries ...shared.ID) {
	t.Helper()
	now := time.Now().UTC()
	id := freshID(t)
	sprints := postgres.NewPlanningRepository().Sprints()
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		day := planning.DayOf(now, time.UTC)
		if err := sprints.Insert(ctx, planning.Sprint{
			ID: id, TenantID: tenant, CollectionID: collection, Name: "One", StartOn: day, EndOn: day + 13,
			State: planning.SprintPlanned, Unit: planning.Points, CreatedAt: now, UpdatedAt: now, Version: 1,
		}); err != nil {
			return err
		}
		for _, entry := range entries {
			if err := sprints.Add(ctx, id, entry, now, false); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("planning a sprint: %v", err)
	}
}

func countSprintsReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Sprints, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what sprints hold: %v", err)
	}
	return counts
}

// CountOptionReach for Sprints (UC-WRK-50 check 8), with its cross-tenant negative test (gate
// SG-3): at the workspace every sprint and every entry outside the trash in one; at a hub those of
// its collections; B's never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnSprints(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	_, secondList := hubWithCollection(ctx, t, tenant, author)
	trashed := typedEntryIn(ctx, t, tenant, author, firstList, "")
	sprintIn(ctx, t, tenant, firstList, typedEntryIn(ctx, t, tenant, author, firstList, ""), trashed)
	sprintIn(ctx, t, tenant, secondList, typedEntryIn(ctx, t, tenant, author, secondList, ""))
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	_, foreignList := hubWithCollection(ctx, t, tenantB, authorB)
	sprintIn(ctx, t, tenantB, foreignList, typedEntryIn(ctx, t, tenantB, authorB, foreignList, ""))

	if got, want := countSprintsReach(ctx, t, tenant, ""), map[string]int{"sprints": 2, "entries": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countSprintsReach(ctx, t, tenant, first), map[string]int{"sprints": 1, "entries": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countSprintsReach(ctx, t, tenantB, first), map[string]int{"sprints": 0, "entries": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// commentedBoardIn writes an empty board of the hub with the number of comments on it, and answers
// the board and its first comment.
func commentedBoardIn(ctx context.Context, t *testing.T, tenant, author, hub shared.ID, comments int) (board, first shared.ID) {
	t.Helper()
	board = freshID(t)
	at := time.Now().UTC()
	repo := postgres.NewWhiteboardRepository()
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := repo.Insert(ctx, whiteboard.Board{
			ID: board, HubID: hub, Title: "Retro", CreatedBy: author, CreatedAt: at, UpdatedBy: author, UpdatedAt: at, Version: 1,
		}); err != nil {
			return err
		}
		for range comments {
			id := freshID(t)
			if first.IsZero() {
				first = id
			}
			if err := repo.InsertComment(ctx, whiteboard.Comment{
				ID: id, BoardID: board, AuthorID: author, Body: "Why here?", CreatedAt: at, Version: 1,
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("writing a board with comments: %v", err)
	}
	return board, first
}

func countBoardCommentsReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.WhiteboardComments, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what board comments hold: %v", err)
	}
	return counts
}

// CountOptionReach for Whiteboards' Comments (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): at the workspace every comment not deleted on a board outside the trash; at a
// hub those on its boards; B's never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnBoardComments(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, _ := hubWithCollection(ctx, t, tenant, author)
	second, _ := hubWithCollection(ctx, t, tenant, author)
	_, deleted := commentedBoardIn(ctx, t, tenant, author, first, 3)
	trashed, _ := commentedBoardIn(ctx, t, tenant, author, first, 1)
	commentedBoardIn(ctx, t, tenant, author, second, 1)
	if _, err := admin.Exec(ctx, `UPDATE whiteboard_comment SET deleted_at = now() WHERE id = $1`, deleted.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `UPDATE whiteboard SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	foreignHub, _ := hubWithCollection(ctx, t, tenantB, authorB)
	commentedBoardIn(ctx, t, tenantB, authorB, foreignHub, 1)

	if got, want := countBoardCommentsReach(ctx, t, tenant, ""), map[string]int{"comments": 3}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countBoardCommentsReach(ctx, t, tenant, first), map[string]int{"comments": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countBoardCommentsReach(ctx, t, tenantB, first), map[string]int{"comments": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// slaPolicyIn defines an SLA policy of the hub, or of the workspace for an empty hub, under a key of
// its own; admin is the one pool the test writes through.
func slaPolicyIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, hub shared.ID) {
	t.Helper()
	var hubID any
	if !hub.IsZero() {
		hubID = hub.String()
	}
	key := "p" + strings.ReplaceAll(freshID(t).String(), "-", "")
	if _, err := admin.Exec(ctx, `INSERT INTO sla_policy
		(id, tenant_id, key, name, entry_types, goals, created_at, updated_at, hub_id)
		VALUES ($1, $2, $3, 'Standard', '{incident}', '[]', now(), now(), $4)`,
		freshID(t).String(), tenant.String(), key, hubID); err != nil {
		t.Fatalf("defining an SLA policy: %v", err)
	}
}

// slaGoalOn arms the goal on the entry, running, under the key `standard`.
func slaGoalOn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, entry shared.ID, goal string) {
	t.Helper()
	if _, err := admin.Exec(ctx, `INSERT INTO entry_sla
		(id, tenant_id, item_id, goal, policy_key, target_seconds, standing, armed_at, updated_at)
		VALUES ($1, $2, $3, $4, 'standard', 3600, 'RUNNING', now(), now())`,
		freshID(t).String(), tenant.String(), entry.String(), goal); err != nil {
		t.Fatalf("arming an SLA goal: %v", err)
	}
}

func countPromisesReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Promises, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what promises hold: %v", err)
	}
	return counts
}

// CountOptionReach for the service desk's Promises (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): at the workspace every SLA policy and every entry outside the trash
// with a goal armed, counted once; at a hub its own policies and the entries in its collections;
// another workspace's never, and it, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnPromises(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	second, secondList := hubWithCollection(ctx, t, tenant, author)
	slaPolicyIn(ctx, t, admin, tenant, "")
	slaPolicyIn(ctx, t, admin, tenant, first)
	slaPolicyIn(ctx, t, admin, tenant, second)
	measured := typedEntryIn(ctx, t, tenant, author, firstList, "")
	slaGoalOn(ctx, t, admin, tenant, measured, "FIRST_RESPONSE")
	slaGoalOn(ctx, t, admin, tenant, measured, "RESOLUTION")
	slaGoalOn(ctx, t, admin, tenant, typedEntryIn(ctx, t, tenant, author, secondList, ""), "RESOLUTION")
	trashed := typedEntryIn(ctx, t, tenant, author, firstList, "")
	slaGoalOn(ctx, t, admin, tenant, trashed, "RESOLUTION")
	typedEntryIn(ctx, t, tenant, author, firstList, "")
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	// A workspace of its own: the shared tenant B must hold no SLA policy
	// (TestServiceDeskBlocksStayInTheirWorkspace).
	foreign, foreignAuthor := seedOwnTenant(ctx, t)
	foreignHub, foreignList := hubWithCollection(ctx, t, foreign, foreignAuthor)
	slaPolicyIn(ctx, t, admin, foreign, foreignHub)
	slaGoalOn(ctx, t, admin, foreign, typedEntryIn(ctx, t, foreign, foreignAuthor, foreignList, ""), "RESOLUTION")

	if got, want := countPromisesReach(ctx, t, tenant, ""), map[string]int{"policies": 3, "entries": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countPromisesReach(ctx, t, tenant, first), map[string]int{"policies": 1, "entries": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countPromisesReach(ctx, t, foreign, first), map[string]int{"policies": 0, "entries": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// replyTemplateIn writes a canned reply of the workspace under a key of its own.
func replyTemplateIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant shared.ID) {
	t.Helper()
	key := "r" + strings.ReplaceAll(freshID(t).String(), "-", "")
	if _, err := admin.Exec(ctx, `INSERT INTO reply_template (id, tenant_id, key, name, body, created_at, updated_at)
		VALUES ($1, $2, $3, 'Thanks', 'Thank you.', now(), now())`, freshID(t).String(), tenant.String(), key); err != nil {
		t.Fatalf("writing a reply template: %v", err)
	}
}

func countReplyTemplatesReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.ReplyTemplates, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what reply templates hold: %v", err)
	}
	return counts
}

// CountOptionReach for the desk's Reply templates (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): the workspace's templates, at the workspace and at a hub alike, since
// a hub has none of its own; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnReplyTemplates(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	replyTemplateIn(ctx, t, admin, tenant)
	replyTemplateIn(ctx, t, admin, tenant)
	foreign, _ := seedOwnTenant(ctx, t)
	replyTemplateIn(ctx, t, admin, foreign)

	if got, want := countReplyTemplatesReach(ctx, t, tenant, ""), map[string]int{"templates": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countReplyTemplatesReach(ctx, t, tenant, hub), map[string]int{"templates": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countReplyTemplatesReach(ctx, t, foreign, hub), map[string]int{"templates": 1}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want its own alone", got)
	}
}

// ratingOn gives the entry a requester's score of four.
func ratingOn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, entry shared.ID) {
	t.Helper()
	if _, err := admin.Exec(ctx, `INSERT INTO satisfaction_rating (id, tenant_id, item_id, score, rated_at)
		VALUES ($1, $2, $3, 4, now())`, freshID(t).String(), tenant.String(), entry.String()); err != nil {
		t.Fatalf("rating an entry: %v", err)
	}
}

func countSatisfactionReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Satisfaction, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what satisfaction holds: %v", err)
	}
	return counts
}

// CountOptionReach for the desk's Satisfaction (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): at the workspace every rating of an entry outside the trash; at a hub those in
// its collections; B's never, and B, naming A's hub, counts nothing.
func TestCountOptionReachCountsOnlyTheCallersOwnRatings(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	_, secondList := hubWithCollection(ctx, t, tenant, author)
	ratingOn(ctx, t, admin, tenant, typedEntryIn(ctx, t, tenant, author, firstList, ""))
	ratingOn(ctx, t, admin, tenant, typedEntryIn(ctx, t, tenant, author, secondList, ""))
	trashed := typedEntryIn(ctx, t, tenant, author, firstList, "")
	ratingOn(ctx, t, admin, tenant, trashed)
	typedEntryIn(ctx, t, tenant, author, firstList, "")
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	_, foreignList := hubWithCollection(ctx, t, tenantB, authorB)
	ratingOn(ctx, t, admin, tenantB, typedEntryIn(ctx, t, tenantB, authorB, foreignList, ""))

	if got, want := countSatisfactionReach(ctx, t, tenant, ""), map[string]int{"ratings": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countSatisfactionReach(ctx, t, tenant, first), map[string]int{"ratings": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countSatisfactionReach(ctx, t, tenantB, first), map[string]int{"ratings": 0}; !maps.Equal(got, want) {
		t.Errorf("B, naming A's hub, counts %v, want nothing", got)
	}
}

// publicFormIn writes a collection's public form, made by the account.
func publicFormIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, collection, by shared.ID) {
	t.Helper()
	if _, err := admin.Exec(ctx, `INSERT INTO public_form (tenant_id, collection_id, token_hash, created_by, created_at)
		VALUES ($1, $2, $3, $4, now())`, tenant.String(), collection.String(), []byte(freshID(t).String()), by.String()); err != nil {
		t.Fatalf("writing a public form: %v", err)
	}
}

func countPublicFormsReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.PublicForms, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what public forms hold: %v", err)
	}
	return counts
}

// CountOptionReach for the desk's Public forms (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): at the workspace every collection's public form, at a hub those of its
// collections; another workspace, naming A's hub, counts nothing of A's.
func TestCountOptionReachCountsOnlyTheCallersOwnPublicForms(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	first, firstList := hubWithCollection(ctx, t, tenant, author)
	_, secondList := hubWithCollection(ctx, t, tenant, author)
	publicFormIn(ctx, t, admin, tenant, firstList, author)
	publicFormIn(ctx, t, admin, tenant, secondList, author)
	foreign, foreignAuthor := seedOwnTenant(ctx, t)
	_, foreignList := hubWithCollection(ctx, t, foreign, foreignAuthor)
	publicFormIn(ctx, t, admin, foreign, foreignList, foreignAuthor)

	if got, want := countPublicFormsReach(ctx, t, tenant, ""), map[string]int{"forms": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countPublicFormsReach(ctx, t, tenant, first), map[string]int{"forms": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countPublicFormsReach(ctx, t, foreign, first), map[string]int{"forms": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// organisationIn writes a requester organisation of the workspace under a key and a domain of its
// own.
func organisationIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant shared.ID) {
	t.Helper()
	key := "o" + strings.ReplaceAll(freshID(t).String(), "-", "")
	if _, err := admin.Exec(ctx, `INSERT INTO requester_organisation (id, tenant_id, key, name, domains, created_at, updated_at)
		VALUES ($1, $2, $3, 'Acme', ARRAY[$3 || '.example'], now(), now())`, freshID(t).String(), tenant.String(), key); err != nil {
		t.Fatalf("writing a requester organisation: %v", err)
	}
}

func countOrganisationsReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.RequesterOrganisations, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what requester organisations hold: %v", err)
	}
	return counts
}

// CountOptionReach for the desk's Requester organisations (UC-WRK-50 check 8), with its
// cross-tenant negative test (gate SG-3): the workspace's organisations, at the workspace and at a
// hub alike, since a hub has none of its own; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnRequesterOrganisations(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	organisationIn(ctx, t, admin, tenant)
	organisationIn(ctx, t, admin, tenant)
	foreign, _ := seedOwnTenant(ctx, t)
	organisationIn(ctx, t, admin, foreign)

	if got, want := countOrganisationsReach(ctx, t, tenant, ""), map[string]int{"organisations": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := countOrganisationsReach(ctx, t, tenant, hub), map[string]int{"organisations": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := countOrganisationsReach(ctx, t, foreign, hub), map[string]int{"organisations": 1}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want its own alone", got)
	}
}

// discoveryIn writes, at the hub, a connector, a run with an open hold and a resolved one, and an
// open duplicate and a resolved one.
func discoveryIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, hub, author shared.ID) {
	t.Helper()
	run := freshID(t).String()
	key := "c" + strings.ReplaceAll(freshID(t).String(), "-", "")
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO cmdb_connector (id, tenant_id, hub_id, key, kind, source_key, run_as, created_at, updated_at)
			VALUES ($1, $2, $3, $4, 'GLPI', 'glpi', $5, now(), now())`, []any{freshID(t).String(), tenant.String(), hub.String(), key, author.String()}},
		{`INSERT INTO cmdb_run (id, tenant_id, hub_id, source_key, actor_id, started_at)
			VALUES ($1, $2, $3, 'glpi', $4, now())`, []any{run, tenant.String(), hub.String(), author.String()}},
		{`INSERT INTO cmdb_hold (id, tenant_id, hub_id, run_id, source_key, item, reason, created_at)
			VALUES ($1, $2, $3, $4, 'glpi', '{}', 'AMBIGUOUS', now())`, []any{freshID(t).String(), tenant.String(), hub.String(), run}},
		{`INSERT INTO cmdb_hold (id, tenant_id, hub_id, run_id, source_key, item, reason, created_at, resolved_at)
			VALUES ($1, $2, $3, $4, 'glpi', '{}', 'AMBIGUOUS', now(), now())`, []any{freshID(t).String(), tenant.String(), hub.String(), run}},
		{`INSERT INTO cmdb_duplicate (id, tenant_id, hub_id, ci_ids, rule, created_at)
			VALUES ($1, $2, $3, ARRAY[$4::uuid, $5::uuid], 'serial', now())`, []any{freshID(t).String(), tenant.String(), hub.String(), freshID(t).String(), freshID(t).String()}},
		{`INSERT INTO cmdb_duplicate (id, tenant_id, hub_id, ci_ids, rule, created_at, resolved_at)
			VALUES ($1, $2, $3, ARRAY[$4::uuid, $5::uuid], 'serial', now(), now())`, []any{freshID(t).String(), tenant.String(), hub.String(), freshID(t).String(), freshID(t).String()}},
	} {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("writing what discovery holds: %v", err)
		}
	}
}

func countDiscoveryReach(ctx context.Context, t *testing.T, tenant, hub shared.ID) map[string]int {
	t.Helper()
	var counts map[string]int
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Discovery, hub, "")
		return err
	}); err != nil {
		t.Fatalf("counting what discovery holds: %v", err)
	}
	return counts
}

// CountOptionReach for Assets' Discovery (UC-WRK-50 check 8), with its cross-tenant negative test
// (gate SG-3): the connectors, runs, open holds and open duplicates of the workspace, or of one
// hub; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnDiscovery(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	other, _ := hubWithCollection(ctx, t, tenant, author)
	discoveryIn(ctx, t, admin, tenant, hub, author)
	discoveryIn(ctx, t, admin, tenant, other, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	foreignHub, _ := hubWithCollection(ctx, t, foreign, stranger)
	discoveryIn(ctx, t, admin, foreign, foreignHub, stranger)

	one := map[string]int{"connectors": 1, "runs": 1, "holds": 1, "duplicates": 1}
	if got, want := countDiscoveryReach(ctx, t, tenant, ""), map[string]int{"connectors": 2, "runs": 2, "holds": 2, "duplicates": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got := countDiscoveryReach(ctx, t, tenant, hub); !maps.Equal(got, one) {
		t.Errorf("the hub counts %v, want %v", got, one)
	}
	if got, want := countDiscoveryReach(ctx, t, foreign, hub), map[string]int{"connectors": 0, "runs": 0, "holds": 0, "duplicates": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// campaignsIn writes, at the hub, an open campaign and a closed one.
func campaignsIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, hub, author shared.ID) {
	t.Helper()
	for _, closed := range []any{nil, time.Now()} {
		if _, err := admin.Exec(ctx, `INSERT INTO cmdb_campaign
			(id, tenant_id, hub_id, name, due_on, review_months, started_by, started_at, closed_at)
			VALUES ($1, $2, $3, 'Review', current_date, 12, $4, now(), $5)`,
			freshID(t).String(), tenant.String(), hub.String(), author.String(), closed); err != nil {
			t.Fatalf("writing a campaign: %v", err)
		}
	}
}

// CountOptionReach for Assets' Attestation (UC-WRK-50 check 8), with its cross-tenant negative test
// (gate SG-3): the campaigns of the workspace, or of one hub, and of them those still open; B's
// never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnCampaigns(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	other, _ := hubWithCollection(ctx, t, tenant, author)
	campaignsIn(ctx, t, admin, tenant, hub, author)
	campaignsIn(ctx, t, admin, tenant, other, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	foreignHub, _ := hubWithCollection(ctx, t, foreign, stranger)
	campaignsIn(ctx, t, admin, foreign, foreignHub, stranger)

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Attestation, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what attestation holds: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"campaigns": 4, "open": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"campaigns": 2, "open": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"campaigns": 0, "open": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// registerIn writes, at the hub, an object with a register record and one without.
func registerIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, hub, author shared.ID) {
	t.Helper()
	recorded, bare := freshID(t).String(), freshID(t).String()
	for _, id := range []string{recorded, bare} {
		if _, err := admin.Exec(ctx, `INSERT INTO cmdb_ci (id, tenant_id, hub_id, class_key, name, stage, status, created_by, created_at, updated_by, updated_at)
			VALUES ($1, $2, $3, 'server', 'Host', 'IN_USE', 'OK', $4, now(), $4, now())`, id, tenant.String(), hub.String(), author.String()); err != nil {
			t.Fatalf("writing an object: %v", err)
		}
	}
	if _, err := admin.Exec(ctx, `INSERT INTO cmdb_asset (ci_id, tenant_id, hub_id, state, updated_by, updated_at)
		VALUES ($1, $2, $3, 'IN_STOCK', $4, now())`, recorded, tenant.String(), hub.String(), author.String()); err != nil {
		t.Fatalf("writing a register record: %v", err)
	}
}

// CountOptionReach for Assets' Device and licence register (UC-WRK-50 check 8), with its
// cross-tenant negative test (gate SG-3): the register records of the workspace, or of one hub;
// B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnRegisterRecords(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	other, _ := hubWithCollection(ctx, t, tenant, author)
	registerIn(ctx, t, admin, tenant, hub, author)
	registerIn(ctx, t, admin, tenant, other, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	foreignHub, _ := hubWithCollection(ctx, t, foreign, stranger)
	registerIn(ctx, t, admin, foreign, foreignHub, stranger)

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Register, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what the register holds: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"records": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"records": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"records": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// CountOptionReach for Assets' Software (UC-WRK-50 check 8), with its cross-tenant negative test
// (gate SG-3): the workspace's software aliases, at the workspace and at a hub alike, as no hub has
// aliases of its own; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnSoftwareAliases(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	for _, alias := range []struct {
		tenant, author shared.ID
		product        string
	}{{tenant, author, "office"}, {tenant, author, "browser"}, {foreign, stranger, "office"}} {
		if _, err := admin.Exec(ctx, `INSERT INTO cmdb_software_alias
			(id, tenant_id, match_product, product, updated_by, updated_at) VALUES ($1, $2, $3, $3, $4, now())`,
			freshID(t).String(), alias.tenant.String(), alias.product, alias.author.String()); err != nil {
			t.Fatalf("writing a software alias: %v", err)
		}
	}

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Software, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what software holds: %v", err)
		}
		return counts
	}
	two := map[string]int{"aliases": 2}
	if got := count(tenant, ""); !maps.Equal(got, two) {
		t.Errorf("the workspace counts %v, want %v", got, two)
	}
	if got := count(tenant, hub); !maps.Equal(got, two) {
		t.Errorf("the hub counts %v, want %v", got, two)
	}
	if got, want := count(foreign, hub), map[string]int{"aliases": 1}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want its own alone", got)
	}
}

// CountOptionReach for Time's Timesheets and approval (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): the workspace's timesheets, at the workspace and at a hub alike, as a
// week's records lie in several hubs; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnTimesheets(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	for _, week := range []struct {
		tenant, person shared.ID
		start, state   string
	}{{tenant, author, "2026-11-16", "APPROVED"}, {tenant, author, "2026-11-23", "SUBMITTED"}, {foreign, stranger, "2026-11-23", "OPEN"}} {
		if _, err := admin.Exec(ctx, `INSERT INTO timesheet (id, tenant_id, account_id, week_start, state, updated_at)
			VALUES ($1, $2, $3, $4, $5, now())`, freshID(t).String(), week.tenant.String(), week.person.String(), week.start, week.state); err != nil {
			t.Fatalf("writing a timesheet: %v", err)
		}
	}

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Timesheets, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what timesheets hold: %v", err)
		}
		return counts
	}
	two := map[string]int{"timesheets": 2}
	if got := count(tenant, ""); !maps.Equal(got, two) {
		t.Errorf("the workspace counts %v, want %v", got, two)
	}
	if got := count(tenant, hub); !maps.Equal(got, two) {
		t.Errorf("the hub counts %v, want %v", got, two)
	}
	if got, want := count(foreign, hub), map[string]int{"timesheets": 1}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want its own alone", got)
	}
}

// CountOptionReach for Time's Capacity and absences (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): the workspace's capacities and absences, at the workspace and at a hub
// alike, as a person's are in no hub; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnCapacitiesAndAbsences(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	for _, own := range []struct{ tenant, person shared.ID }{{tenant, author}, {foreign, stranger}} {
		for _, statement := range []string{
			`INSERT INTO time_capacity (id, tenant_id, account_id, from_day, week_minutes, updated_at)
				VALUES ($1, $2, $3, '2026-11-02', '{480,480,480,480,480,0,0}', now())`,
			`INSERT INTO time_absence (id, tenant_id, account_id, from_day, to_day, kind, created_at, updated_at)
				VALUES ($1, $2, $3, '2026-12-21', '2026-12-24', 'LEAVE', now(), now())`,
		} {
			if _, err := admin.Exec(ctx, statement, freshID(t).String(), own.tenant.String(), own.person.String()); err != nil {
				t.Fatalf("writing a capacity or an absence: %v", err)
			}
		}
	}
	if _, err := admin.Exec(ctx, `INSERT INTO time_absence (id, tenant_id, account_id, from_day, to_day, kind, created_at, updated_at)
		VALUES ($1, $2, $3, '2027-01-04', '2027-01-04', 'TRAINING', now(), now())`, freshID(t).String(), tenant.String(), author.String()); err != nil {
		t.Fatalf("writing an absence: %v", err)
	}

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Capacity, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what capacity holds: %v", err)
		}
		return counts
	}
	want := map[string]int{"capacities": 1, "absences": 2}
	if got := count(tenant, ""); !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got := count(tenant, hub); !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"capacities": 1, "absences": 1}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want its own alone", got)
	}
}

// ratesIn writes a cost rate of the person and, at the hub and at its collection, a billing rate
// and a budget each.
func ratesIn(ctx context.Context, t *testing.T, admin *pgxpool.Pool, tenant, hub, collection, person shared.ID) {
	t.Helper()
	statements := []struct {
		sql  string
		args []any
	}{{`INSERT INTO time_cost_rate (id, tenant_id, account_id, hour_minor, currency, from_day, updated_at)
		VALUES ($1, $2, $3, 5000, 'EUR', '2026-01-01', now())`, []any{freshID(t).String(), tenant.String(), person.String()}}}
	for _, plan := range []shared.ID{hub, collection} {
		statements = append(statements, struct {
			sql  string
			args []any
		}{`INSERT INTO time_cost_rate (id, tenant_id, plan_id, hour_minor, currency, from_day, updated_at)
			VALUES ($1, $2, $3, 9000, 'EUR', '2026-01-01', now())`, []any{freshID(t).String(), tenant.String(), plan.String()}}, struct {
			sql  string
			args []any
		}{`INSERT INTO time_budget (id, tenant_id, plan_id, minutes, updated_at)
			VALUES ($1, $2, $3, 6000, now())`, []any{freshID(t).String(), tenant.String(), plan.String()}})
	}
	for _, statement := range statements {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("writing a rate or a budget: %v", err)
		}
	}
}

// CountOptionReach for Time's Rates and budgets (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): at the workspace every cost rate, billing rate and budget; at a hub the billing
// rates and budgets of the hub and its collections, the cost rates being the workspace's; B's never
// A's.
func TestCountOptionReachCountsOnlyTheCallersOwnRatesAndBudgets(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, list := hubWithCollection(ctx, t, tenant, author)
	other, otherList := hubWithCollection(ctx, t, tenant, author)
	ratesIn(ctx, t, admin, tenant, hub, list, author)
	ratesIn(ctx, t, admin, tenant, other, otherList, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	foreignHub, foreignList := hubWithCollection(ctx, t, foreign, stranger)
	ratesIn(ctx, t, admin, foreign, foreignHub, foreignList, stranger)

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.RatesBudgets, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what rates and budgets hold: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"cost_rates": 2, "billing_rates": 4, "budgets": 4}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"cost_rates": 0, "billing_rates": 2, "budgets": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"cost_rates": 0, "billing_rates": 0, "budgets": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// CountOptionReach for Goals' Portfolios and roadmap (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): the workspace's portfolios, at the workspace and at a hub alike, as a
// portfolio is the workspace's; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnPortfolios(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, _ := seedOwnTenant(ctx, t)
	for _, of := range []shared.ID{tenant, tenant, foreign} {
		if _, err := admin.Exec(ctx, `INSERT INTO portfolio (id, tenant_id, name, status, created_at, updated_at)
			VALUES ($1, $2, 'Programme', 'ON_TRACK', now(), now())`, freshID(t).String(), of.String()); err != nil {
			t.Fatalf("writing a portfolio: %v", err)
		}
	}

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Portfolios, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what portfolios hold: %v", err)
		}
		return counts
	}
	two := map[string]int{"portfolios": 2}
	if got := count(tenant, ""); !maps.Equal(got, two) {
		t.Errorf("the workspace counts %v, want %v", got, two)
	}
	if got := count(tenant, hub); !maps.Equal(got, two) {
		t.Errorf("the hub counts %v, want %v", got, two)
	}
	if got, want := count(foreign, hub), map[string]int{"portfolios": 1}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want its own alone", got)
	}
}

// CountOptionReach for Goals' Public roadmaps (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): the workspace's roadmap links, at the workspace and at a hub alike, as a
// portfolio is the workspace's; a portfolio without a link counts nothing; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnRoadmapLinks(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	for i, of := range []struct {
		tenant, by shared.ID
		linked     bool
	}{{tenant, author, true}, {tenant, author, true}, {tenant, author, false}, {foreign, stranger, true}} {
		portfolio := freshID(t)
		if _, err := admin.Exec(ctx, `INSERT INTO portfolio (id, tenant_id, name, status, created_at, updated_at)
			VALUES ($1, $2, 'Programme', 'ON_TRACK', now(), now())`, portfolio.String(), of.tenant.String()); err != nil {
			t.Fatalf("writing a portfolio: %v", err)
		}
		if !of.linked {
			continue
		}
		if _, err := admin.Exec(ctx, `INSERT INTO portfolio_public_link (tenant_id, portfolio_id, token_hash, created_by, created_at)
			VALUES ($1, $2, $3, $4, now())`, of.tenant.String(), portfolio.String(), []byte(portfolio.String()+string(rune('a'+i))), of.by.String()); err != nil {
			t.Fatalf("writing a roadmap link: %v", err)
		}
	}

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.PublicRoadmaps, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what public roadmaps hold: %v", err)
		}
		return counts
	}
	two := map[string]int{"links": 2}
	if got := count(tenant, ""); !maps.Equal(got, two) {
		t.Errorf("the workspace counts %v, want %v", got, two)
	}
	if got := count(tenant, hub); !maps.Equal(got, two) {
		t.Errorf("the hub counts %v, want %v", got, two)
	}
	if got, want := count(foreign, hub), map[string]int{"links": 1}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want its own alone", got)
	}
}

// CountOptionReach for the Wiki's Translations (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): the language variants outside the trash, at a hub those of its pages; B's
// never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnLanguageVariants(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	other, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	theirs, _ := hubWithCollection(ctx, t, foreign, stranger)
	page := func(of, at, by, source shared.ID, trashed bool) shared.ID {
		t.Helper()
		id := freshID(t)
		var deleted, from, tag any
		if trashed {
			deleted = time.Now()
		}
		if !source.IsZero() {
			from, tag = source.String(), id.String()[30:]
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at,
			updated_by, updated_at, deleted_at, language_source_id, language_variant)
			VALUES ($1, $2, $3, 'P', $8, $4, now(), $4, now(), $5, $6, $7)`,
			id.String(), of.String(), at.String(), by.String(), deleted, from, tag, id.String()); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
		return id
	}
	source := page(tenant, hub, author, "", false)
	page(tenant, hub, author, source, false)
	page(tenant, hub, author, source, true)
	page(tenant, other, author, page(tenant, other, author, "", false), false)
	page(foreign, theirs, stranger, page(foreign, theirs, stranger, "", false), false)

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Translations, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what translations hold: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"variants": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"variants": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"variants": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// CountOptionReach for the Wiki's Comments (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): the comments not taken back on pages outside the trash, and the threads still
// open, at a hub those of its pages; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnPageComments(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	other, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	theirs, _ := hubWithCollection(ctx, t, foreign, stranger)
	page := func(of, at, by shared.ID, trashed bool) shared.ID {
		t.Helper()
		id := freshID(t)
		var deleted any
		if trashed {
			deleted = time.Now()
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at,
			updated_by, updated_at, deleted_at) VALUES ($1, $2, $3, 'P', $6, $4, now(), $4, now(), $5)`,
			id.String(), of.String(), at.String(), by.String(), deleted, id.String()); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
		return id
	}
	comment := func(of, on, by, parent shared.ID, resolved, takenBack bool) shared.ID {
		t.Helper()
		id := freshID(t)
		var under, done, gone any
		if !parent.IsZero() {
			under = parent.String()
		}
		if resolved {
			done = time.Now()
		}
		if takenBack {
			gone = time.Now()
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page_comment (id, tenant_id, page_id, parent_id, author_id, body,
			created_at, resolved_at, deleted_at) VALUES ($1, $2, $3, $4, $5, 'c', now(), $6, $7)`,
			id.String(), of.String(), on.String(), under, by.String(), done, gone); err != nil {
			t.Fatalf("writing a comment: %v", err)
		}
		return id
	}
	live := page(tenant, hub, author, false)
	thread := comment(tenant, live, author, "", false, false)
	comment(tenant, live, author, thread, false, false)
	comment(tenant, live, author, "", true, false)
	comment(tenant, live, author, "", false, true)
	comment(tenant, page(tenant, hub, author, true), author, "", false, false)
	comment(tenant, page(tenant, other, author, false), author, "", false, false)
	comment(foreign, page(foreign, theirs, stranger, false), stranger, "", false, false)

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.PageComments, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what page comments hold: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"comments": 4, "open": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"comments": 3, "open": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"comments": 0, "open": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// CountOptionReach for the Wiki's Drafts and for its Verification (UC-WRK-50 check 8), each with
// its cross-tenant negative test (gate SG-3): the drafts waiting for the one, the pages verified
// for the other, on pages outside the trash, at a hub those of its pages; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnDraftsAndVerifications(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	other, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	theirs, _ := hubWithCollection(ctx, t, foreign, stranger)
	page := func(of, at, by shared.ID, trashed, verified bool) shared.ID {
		t.Helper()
		id := freshID(t)
		var deleted, until any
		if trashed {
			deleted = time.Now()
		}
		if verified {
			until = time.Now().Add(24 * time.Hour)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at,
			updated_by, updated_at, deleted_at, verified_until) VALUES ($1, $2, $3, 'P', $6, $4, now(), $4, now(), $5, $7)`,
			id.String(), of.String(), at.String(), by.String(), deleted, id.String(), until); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
		return id
	}
	draft := func(of, on, by shared.ID, unpublished bool) {
		t.Helper()
		var title, body any = "T", "B"
		if unpublished {
			title, body = nil, nil
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page_draft (tenant_id, page_id, unpublished, title, body, updated_by,
			updated_at) VALUES ($1, $2, $3, $4, $5, $6, now())`,
			of.String(), on.String(), unpublished, title, body, by.String()); err != nil {
			t.Fatalf("writing a draft: %v", err)
		}
	}
	draft(tenant, page(tenant, hub, author, false, true), author, false)
	draft(tenant, page(tenant, hub, author, false, false), author, true)
	page(tenant, hub, author, false, false)
	draft(tenant, page(tenant, hub, author, true, true), author, false)
	draft(tenant, page(tenant, other, author, false, true), author, false)
	draft(foreign, page(foreign, theirs, stranger, false, true), stranger, false)

	count := func(option module.OptionRef, tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, option, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what %s holds: %v", option, err)
		}
		return counts
	}
	for _, c := range []struct {
		option     module.OptionRef
		key        string
		all, atHub int
	}{{module.Drafts, "drafts", 3, 2}, {module.Verification, "verified", 2, 1}} {
		if got, want := count(c.option, tenant, ""), map[string]int{c.key: c.all}; !maps.Equal(got, want) {
			t.Errorf("%s: the workspace counts %v, want %v", c.option, got, want)
		}
		if got, want := count(c.option, tenant, hub), map[string]int{c.key: c.atHub}; !maps.Equal(got, want) {
			t.Errorf("%s: the hub counts %v, want %v", c.option, got, want)
		}
		if got, want := count(c.option, foreign, hub), map[string]int{c.key: 0}; !maps.Equal(got, want) {
			t.Errorf("%s: another workspace, naming A's hub, counts %v, want nothing", c.option, got)
		}
	}
}

// CountOptionReach for the Wiki's Sharing outside (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): the public links of pages outside the trash, at a hub those of its
// pages; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnPagePublicLinks(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, _ := hubWithCollection(ctx, t, tenant, author)
	other, _ := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	theirs, _ := hubWithCollection(ctx, t, foreign, stranger)
	linked := func(of, at, by shared.ID, trashed, link bool) {
		t.Helper()
		id := freshID(t)
		var deleted any
		if trashed {
			deleted = time.Now()
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at,
			updated_by, updated_at, deleted_at) VALUES ($1, $2, $3, 'P', $5, $4, now(), $4, now(), $6)`,
			id.String(), of.String(), at.String(), by.String(), id.String(), deleted); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
		if !link {
			return
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page_public_link (tenant_id, page_id, token_hash, created_by, created_at)
			VALUES ($1, $2, $3, $4, now())`, of.String(), id.String(), []byte(id.String()), by.String()); err != nil {
			t.Fatalf("writing a public link: %v", err)
		}
	}
	linked(tenant, hub, author, false, true)
	linked(tenant, hub, author, false, true)
	linked(tenant, hub, author, false, false)
	linked(tenant, hub, author, true, true)
	linked(tenant, other, author, false, true)
	linked(foreign, theirs, stranger, false, true)

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.PublicLinks, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what sharing outside holds: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"links": 3}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"links": 2}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"links": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// CountOptionReach for the Wiki's Help articles (UC-WRK-50 check 8), with its cross-tenant
// negative test (gate SG-3): the articles of pages outside the trash and their ratings, at a hub
// those published to its services, wherever the page lives; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnHelpArticles(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, service := hubWithCollection(ctx, t, tenant, author)
	other, otherService := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	theirs, theirService := hubWithCollection(ctx, t, foreign, stranger)
	page := func(of, at, by shared.ID, trashed bool) shared.ID {
		t.Helper()
		id := freshID(t)
		var deleted any
		if trashed {
			deleted = time.Now()
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at,
			updated_by, updated_at, deleted_at) VALUES ($1, $2, $3, 'P', $6, $4, now(), $4, now(), $5)`,
			id.String(), of.String(), at.String(), by.String(), deleted, id.String()); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
		return id
	}
	publish := func(of, page, to, by shared.ID, rated bool) {
		t.Helper()
		if _, err := admin.Exec(ctx, `INSERT INTO page_article (tenant_id, page_id, collection_id, published_by,
			published_at) VALUES ($1, $2, $3, $4, now())`, of.String(), page.String(), to.String(), by.String()); err != nil {
			t.Fatalf("publishing a page: %v", err)
		}
		if rated {
			if _, err := admin.Exec(ctx, `INSERT INTO page_article_rating (tenant_id, page_id, collection_id, account_id,
				helpful, rated_at) VALUES ($1, $2, $3, $4, true, now())`, of.String(), page.String(), to.String(), by.String()); err != nil {
				t.Fatalf("rating an article: %v", err)
			}
		}
	}
	publish(tenant, page(tenant, hub, author, false), service, author, true)
	publish(tenant, page(tenant, hub, author, true), service, author, true)
	publish(tenant, page(tenant, other, author, false), service, author, false)
	publish(tenant, page(tenant, hub, author, false), otherService, author, true)
	publish(foreign, page(foreign, theirs, stranger, false), theirService, stranger, true)

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.HelpArticles, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what help articles hold: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"articles": 3, "ratings": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"articles": 2, "ratings": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"articles": 0, "ratings": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}

// CountOptionReach for Workflows' Approvals (UC-WRK-50 check 8), with its cross-tenant negative
// test (gate SG-3): the approvals of entries outside the trash and those still waiting, at a hub
// those of entries in its collections; B's never A's.
func TestCountOptionReachCountsOnlyTheCallersOwnApprovals(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)

	hub, list := hubWithCollection(ctx, t, tenant, author)
	_, otherList := hubWithCollection(ctx, t, tenant, author)
	foreign, stranger := seedOwnTenant(ctx, t)
	_, theirList := hubWithCollection(ctx, t, foreign, stranger)
	approval := func(of, on, by shared.ID, state string) {
		t.Helper()
		if _, err := admin.Exec(ctx, `INSERT INTO approval (id, tenant_id, item_id, workflow_key, step_key, item_version,
			levels, state, requested_by, requested_at, level_since) VALUES ($1, $2, $3, 'review', 'approve', 1, '[]', $4, $5,
			now(), now())`, freshID(t).String(), of.String(), on.String(), state, by.String()); err != nil {
			t.Fatalf("writing an approval: %v", err)
		}
	}
	waiting := typedEntryIn(ctx, t, tenant, author, list, "")
	approval(tenant, waiting, author, "PENDING")
	approval(tenant, waiting, author, "DECLINED")
	approval(tenant, typedEntryIn(ctx, t, tenant, author, list, ""), author, "APPROVED")
	trashed := typedEntryIn(ctx, t, tenant, author, list, "")
	approval(tenant, trashed, author, "PENDING")
	if _, err := admin.Exec(ctx, `UPDATE work_item SET deleted_at = now() WHERE id = $1`, trashed.String()); err != nil {
		t.Fatal(err)
	}
	approval(tenant, typedEntryIn(ctx, t, tenant, author, otherList, ""), author, "PENDING")
	approval(foreign, typedEntryIn(ctx, t, foreign, stranger, theirList, ""), stranger, "PENDING")

	count := func(tenant, hub shared.ID) map[string]int {
		var counts map[string]int
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			counts, err = postgres.OptionReachRepository{}.CountOptionReach(ctx, module.Approvals, hub, "")
			return err
		}); err != nil {
			t.Fatalf("counting what approvals hold: %v", err)
		}
		return counts
	}
	if got, want := count(tenant, ""), map[string]int{"approvals": 4, "pending": 2}; !maps.Equal(got, want) {
		t.Errorf("the workspace counts %v, want %v", got, want)
	}
	if got, want := count(tenant, hub), map[string]int{"approvals": 3, "pending": 1}; !maps.Equal(got, want) {
		t.Errorf("the hub counts %v, want %v", got, want)
	}
	if got, want := count(foreign, hub), map[string]int{"approvals": 0, "pending": 0}; !maps.Equal(got, want) {
		t.Errorf("another workspace, naming A's hub, counts %v, want nothing", got)
	}
}
