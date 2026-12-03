// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	levelservice "github.com/Jersyfi/hubtask/core/application/service/level"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/text"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/test/dbtest"
)

// The levels against the real boundary (UC-WRK-47 checks 1, 2 and 15; specification "levels",
// data §10): the first level of a workspace's own writes the three system rows, a move writes one
// key, the bounds leave archived levels out, and the workspace next door neither reads, writes nor
// counts a row.

var (
	lvTenantA = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ab01")
	lvTenantB = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ab02")
)

// ownLevelsOn answers every option in use everywhere: the gate's own tests decide where one is not.
type ownLevelsOn struct{}

func (ownLevelsOn) RequireOption(context.Context, appshared.ActorContext, shared.ID, shared.ID, module.OptionRef) error {
	return nil
}

type floorAt bool

func (f floorAt) Reached(context.Context, int64) (bool, error) { return bool(f), nil }

func levelRegistry(t *testing.T, floor persistence.CompatibilityFloor) levelservice.Registry {
	t.Helper()
	ctx := context.Background()
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	hybrid, err := clockadapter.NewHybridClock(portclock.Fixed(time.Now().UTC()), "levels-integration")
	if err != nil {
		t.Fatal(err)
	}
	return levelservice.Registry{
		Levels: postgres.NewLevelRepository(), Authorizer: allowAll{}, Changes: postgres.NewChangeLog(),
		Audit: discardAudit{}, UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Clock: clockadapter.System{},
		IDs: ids, HLC: hybrid, Text: text.Composing{}, Floor: floor, GateMigration: 451, Options: ownLevelsOn{},
	}
}

func seedLevelTenants(ctx context.Context, t *testing.T, admin *pgxpool.Pool) {
	t.Helper()
	for _, statement := range []string{
		`INSERT INTO tenant (id, slug, display_name) VALUES ('` + lvTenantA.String() + `', 'lv-a', 'Levels A') ON CONFLICT (id) DO NOTHING`,
		`INSERT INTO tenant (id, slug, display_name) VALUES ('` + lvTenantB.String() + `', 'lv-b', 'Levels B') ON CONFLICT (id) DO NOTHING`,
		`DELETE FROM level WHERE tenant_id IN ('` + lvTenantA.String() + `', '` + lvTenantB.String() + `')`,
	} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatalf("seeding: %v", err)
		}
	}
}

func TestTheFirstOwnLevelWritesTheSystemRowsAndAMoveWritesOneKey(t *testing.T) {
	ctx := context.Background()
	seedLevelTenants(ctx, t, adminPool(ctx, t))
	registry := levelRegistry(t, floorAt(true))
	actor := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: lvTenantA, AccountID: lvTenantA, Scopes: []string{"items:read", "workspace:manage"}}

	before, err := levelservice.ListLevels{Registry: registry}.Execute(ctx, actor, levelservice.ListLevelsQuery{})
	if err != nil || len(before.Levels) != 3 || before.Levels[0].Level.Version != 0 {
		t.Fatalf("a workspace without levels of its own reads %+v, %v", before, err)
	}

	if _, err := (levelservice.CreateLevel{Registry: registry}).Execute(ctx, actor, levelservice.CreateLevelCommand{
		Key: "epic", Shape: domain.ItemTask, Name: "Epic", Icon: "layers", Position: 0, Children: []string{"task"}, Standalone: true,
	}); err != nil {
		t.Fatalf("making the epic: %v", err)
	}
	var rows []domain.LevelDefinition
	inTenant(t, registry.UnitOfWork, lvTenantA, func(ctx context.Context) error {
		rows, err = registry.Levels.List(ctx)
		return err
	})
	if len(rows) != 4 || rows[0].Key != "epic" || rows[1].Key != "task" || !rows[1].System || rows[1].Version != 1 {
		t.Fatalf("after the first own level the rows are %+v", rows)
	}

	ranks := map[string]string{}
	for _, l := range rows {
		ranks[l.Key] = l.Rank
	}
	to := 2
	if _, err := (levelservice.ChangeLevel{Registry: registry}).Execute(ctx, actor, levelservice.ChangeLevelCommand{
		Key: "epic", Change: domain.LevelChange{Position: &to},
	}); err == nil {
		t.Error("the epic moved below the task it holds")
	}
	story, err := levelservice.CreateLevel{Registry: registry}.Execute(ctx, actor, levelservice.CreateLevelCommand{
		Key: "story", Shape: domain.ItemTask, Name: "Story", Icon: "book", Position: 2,
	})
	if err != nil {
		t.Fatalf("making the story below the task: %v", err)
	}
	up := 1
	moved, err := levelservice.ChangeLevel{Registry: registry}.Execute(ctx, actor, levelservice.ChangeLevelCommand{
		Key: "story", Change: domain.LevelChange{Position: &up}, ExpectedVersion: story.Version,
	})
	if err != nil {
		t.Fatalf("moving the story: %v", err)
	}
	inTenant(t, registry.UnitOfWork, lvTenantA, func(ctx context.Context) error {
		rows, err = registry.Levels.List(ctx)
		return err
	})
	for _, l := range rows {
		if l.Key != "story" && ranks[l.Key] != l.Rank {
			t.Errorf("the move changed %s's key", l.Key)
		}
	}
	if rows[1].Key != "story" || moved.Version != 2 {
		t.Errorf("the story stands at %v after the move, version %d", rows, moved.Version)
	}
}

// UC-WRK-47 check 9: the bounds count the levels in use, an archived one left out.
func TestTheBoundsLeaveArchivedLevelsOut(t *testing.T) {
	ctx := context.Background()
	seedLevelTenants(ctx, t, adminPool(ctx, t))
	registry := levelRegistry(t, floorAt(true))
	actor := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: lvTenantA, AccountID: lvTenantA, Scopes: []string{"items:read", "workspace:manage"}}
	create := levelservice.CreateLevel{Registry: registry}
	for i := 0; i < domain.MaxWorkspaceLevels-3; i++ {
		if _, err := create.Execute(ctx, actor, levelservice.CreateLevelCommand{
			Key: "step_" + strconv.Itoa(i), Shape: domain.ItemActivity, Name: "Step", Icon: "check", Position: 99,
		}); err != nil {
			t.Fatalf("level %d: %v", i, err)
		}
	}
	extra := levelservice.CreateLevelCommand{Key: "one_more", Shape: domain.ItemActivity, Name: "More", Icon: "check", Position: 99}
	if _, err := create.Execute(ctx, actor, extra); !hasDetail(err, "levels.workspace_full") {
		t.Fatalf("the thirty-first level answered %v", err)
	}
	yes := true
	if _, err := (levelservice.ChangeLevel{Registry: registry}).Execute(ctx, actor, levelservice.ChangeLevelCommand{
		Key: "step_0", Change: domain.LevelChange{Archived: &yes},
	}); err != nil {
		t.Fatalf("archiving a level: %v", err)
	}
	if _, err := create.Execute(ctx, actor, extra); err != nil {
		t.Errorf("an archived level was counted: %v", err)
	}
	if err := (levelservice.DeleteLevel{Registry: registry}).Execute(ctx, actor, "task"); !hasDetail(err, "levels.system_not_deletable") {
		t.Errorf("deleting a system level answered %v", err)
	}
	if err := (levelservice.DeleteLevel{Registry: registry}).Execute(ctx, actor, "step_1"); err != nil {
		t.Errorf("deleting a level nothing names: %v", err)
	}
}

// One negative per repository method: B reads, writes and counts nothing of A's.
func TestAWorkspacesLevelsAreOutOfReachNextDoor(t *testing.T) {
	ctx := context.Background()
	seedLevelTenants(ctx, t, adminPool(ctx, t))
	registry := levelRegistry(t, floorAt(true))
	actorA := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: lvTenantA, AccountID: lvTenantA, Scopes: []string{"items:read", "workspace:manage"}}
	epic, err := levelservice.CreateLevel{Registry: registry}.Execute(ctx, actorA, levelservice.CreateLevelCommand{
		Key: "epic", Shape: domain.ItemTask, Name: "Epic", Icon: "layers", Children: []string{"task"},
	})
	if err != nil {
		t.Fatal(err)
	}
	levels := registry.Levels
	inTenant(t, registry.UnitOfWork, lvTenantB, func(ctx context.Context) error {
		if rows, err := levels.List(ctx); err != nil || len(rows) != 0 {
			t.Errorf("ListLevels: B listed %v, %v", rows, err)
		}
		if _, err := levels.Find(ctx, "epic"); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("FindLevel: B found A's level: %v", err)
		}
		if taken, err := levels.KeyTaken(ctx, "epic"); err != nil || taken {
			t.Errorf("VocabularyKeyTaken: A's key is taken in B: %v %v", taken, err)
		}
		if inUse, err := levels.InUse(ctx, "epic"); err != nil || inUse {
			t.Errorf("LevelInUse: B counts A's use: %v %v", inUse, err)
		}
		if inLadder, err := levels.InLadder(ctx, "epic"); err != nil || inLadder {
			t.Errorf("LevelInLadder: B counts A's ladders: %v %v", inLadder, err)
		}
		if err := levels.Update(ctx, epic, epic.Version); !errors.Is(err, shared.ErrVersionConflict) {
			t.Errorf("UpdateLevel: B changed A's level: %v", err)
		}
		if err := levels.Delete(ctx, "epic"); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("DeleteLevel: B deleted A's level: %v", err)
		}
		if err := levels.LockVocabulary(ctx); err != nil {
			t.Errorf("LockWorkspaceVocabulary in B: %v", err)
		}
		return nil
	})
	inTenant(t, registry.UnitOfWork, lvTenantB, func(ctx context.Context) error {
		own := epic
		own.ID, own.TenantID = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ab13"), lvTenantB
		if err := levels.Insert(ctx, own); err != nil {
			t.Errorf("InsertLevel: the key is not free next door: %v", err)
		}
		system := domain.SystemLevels()
		for i := range system {
			system[i].ID = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ab2" + strconv.Itoa(i))
		}
		if err := levels.InsertSystemLevels(ctx, system, time.Now().UTC()); err != nil {
			t.Errorf("InsertSystemLevel in B: %v", err)
		}
		rows, err := levels.List(ctx)
		if err != nil || len(rows) != 4 {
			t.Errorf("B holds %d rows of its own, %v", len(rows), err)
		}
		return nil
	})
	inTenant(t, registry.UnitOfWork, lvTenantA, func(ctx context.Context) error {
		read, err := levels.Find(ctx, "epic")
		if err != nil || read.ID != epic.ID || read.Version != epic.Version {
			t.Errorf("B's writes reached A: %+v %v", read, err)
		}
		return nil
	})
}

// The release gate (specification "levels", data §7): a new installation has it open, an own
// level made there through the database's own floor; an existing one, migrated from 0450 by the migrator, keeps it closed - a level of its own is
// refused levels.release_incomplete, and the system levels' words still change.
func TestTheReleaseGateIsClosedOnAnUpgradedInstallation(t *testing.T) {
	ctx := context.Background()
	fresh := postgres.SchemaLedger{UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t))}
	open, err := fresh.Reached(ctx, 451)
	if err != nil || !open {
		t.Fatalf("on a new installation the gate is not open: %v %v", open, err)
	}
	newcomer := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Newcomer')`,
		newcomer.String(), "gate-"+newcomer.String()[24:]); err != nil {
		t.Fatal(err)
	}
	if _, err := (levelservice.CreateLevel{Registry: levelRegistry(t, fresh)}).Execute(ctx, appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: newcomer, AccountID: newcomer, Scopes: []string{"items:read", "workspace:manage"},
	}, levelservice.CreateLevelCommand{Key: "epic", Shape: domain.ItemTask, Name: "Epic", Icon: "layers"}); err != nil {
		t.Errorf("an own level on a new installation: %v", err)
	}

	const name = "release_gate"
	ownerDSN, appDSN := managedDatabase(ctx, t, name)
	if err := dbtest.MigrateTo(ctx, ownerDSN, 450); err != nil {
		t.Fatalf("migrating to 450: %v", err)
	}
	if err := dbtest.Migrate(ctx, ownerDSN); err != nil {
		t.Fatalf("upgrading: %v", err)
	}
	app, err := pgxpool.New(ctx, appDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer app.Close()
	ledger := postgres.SchemaLedger{UnitOfWork: postgres.NewUnitOfWork(app)}
	if reached, err := ledger.Reached(ctx, 451); err != nil || reached {
		t.Fatalf("after an upgrade the gate is open: %v %v", reached, err)
	}

	tenant := freshID(t)
	admin, err := pgxpool.New(ctx, regexp.MustCompile(`/[^/?]+(\?|$)`).ReplaceAllString(dbtest.Start(t).AdminDSN, "/"+name+"$1"))
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, `INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'gate', 'Gate')`, tenant.String()); err != nil {
		t.Fatal(err)
	}
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	hybrid, err := clockadapter.NewHybridClock(portclock.Fixed(time.Now().UTC()), "levels-gate")
	if err != nil {
		t.Fatal(err)
	}
	registry := levelservice.Registry{
		Levels: postgres.NewLevelRepository(), Authorizer: allowAll{}, Changes: postgres.NewChangeLog(),
		Audit: discardAudit{}, UnitOfWork: postgres.NewUnitOfWork(app), Clock: clockadapter.System{},
		IDs: ids, HLC: hybrid, Text: text.Composing{}, Floor: ledger, GateMigration: 451,
	}
	actor := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant, AccountID: tenant, Scopes: []string{"items:read", "workspace:manage"}}
	if _, err := (levelservice.CreateLevel{Registry: registry}).Execute(ctx, actor, levelservice.CreateLevelCommand{
		Key: "epic", Shape: domain.ItemTask, Name: "Epic", Icon: "layers",
	}); !hasDetail(err, "levels.release_incomplete") {
		t.Errorf("an own level before the floor answered %v", err)
	}
	name2 := "Story"
	if _, err := (levelservice.ChangeLevel{Registry: registry}).Execute(ctx, actor, levelservice.ChangeLevelCommand{
		Key: "task", Change: domain.LevelChange{Name: &name2},
	}); err != nil {
		t.Errorf("a system level's name before the floor: %v", err)
	}
	if page, err := (levelservice.ListLevels{Registry: registry}).Execute(ctx, actor, levelservice.ListLevelsQuery{}); err != nil || !page.ReleaseWaiting {
		t.Errorf("the list before the floor says nothing waits: %v %v", page.ReleaseWaiting, err)
	}
}

func hasDetail(err error, code string) bool {
	refusal := shared.AsError(err)
	return refusal != nil && refusal.DetailCode == code
}

// previewLevelChange's two reads against the real boundary (data §8.2): the stored ladders, and
// the entries whose parent in another place stands on a pair a change of rank inverts - and the
// workspace next door reads and counts none of them.
func TestTheLaddersAndThePartsARankBreaksAreTheWorkspacesOwn(t *testing.T) {
	ctx := context.Background()
	admin := adminPool(ctx, t)
	tenantC := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ab03")
	hub := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ac01")
	epics := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ac02")
	stories := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ac03")
	epic := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ac04")
	story := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000ac05")
	for _, statement := range []string{
		`INSERT INTO tenant (id, slug, display_name) VALUES ('` + tenantC.String() + `', 'lv-c', 'Levels C') ON CONFLICT (id) DO NOTHING`,
		`DELETE FROM work_item WHERE tenant_id = '` + tenantC.String() + `'`,
		`DELETE FROM container WHERE tenant_id = '` + tenantC.String() + `'`,
		`DELETE FROM level WHERE tenant_id = '` + tenantC.String() + `'`,
	} {
		if _, err := admin.Exec(ctx, statement); err != nil {
			t.Fatalf("seeding: %v", err)
		}
	}
	registry := levelRegistry(t, floorAt(true))
	actor := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenantC, AccountID: tenantC, Scopes: []string{"items:read", "workspace:manage"}}
	for i, key := range []string{"epic", "story"} {
		if _, err := (levelservice.CreateLevel{Registry: registry}).Execute(ctx, actor, levelservice.CreateLevelCommand{
			Key: key, Shape: domain.ItemTask, Name: key, Icon: "layers", Position: i,
		}); err != nil {
			t.Fatal(err)
		}
	}
	ladder := `{"structure": {"settings": {"levels": [{"type": "TASK", "key": "epic", "children": ["story"]}, {"type": "TASK"}]}}}`
	for i, step := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO container (id, tenant_id, type, parent_id, name, order_key, created_by, policies)
		    VALUES ($2, $1, 'HUB', NULL, 'Hub', 'a', $1, $5::jsonb), ($3, $1, 'COLLECTION', $2, 'Epics', 'a', $1, '{}'::jsonb),
		           ($4, $1, 'COLLECTION', $2, 'Stories', 'b', $1, '{}'::jsonb)`, []any{tenantC, hub, epics, stories, ladder}},
		{`INSERT INTO work_item (id, tenant_id, collection_id, type, level, parent_id, path, depth, title, order_key, created_by)
		    VALUES ($3, $1, $2, 'TASK', 'epic', NULL, $4, 0, 'An epic', 'a', $1)`, []any{tenantC, epics, epic, "/" + epic.String() + "/"}},
		{`INSERT INTO work_item (id, tenant_id, collection_id, type, level, parent_id, part_of_id, path, depth, title, order_key, created_by)
		    VALUES ($3, $1, $2, 'TASK', 'story', NULL, $4, $5, 0, 'A story', 'a', $1)`, []any{tenantC, stories, story, epic, "/" + story.String() + "/"}},
	} {
		if _, err := admin.Exec(ctx, step.sql, step.args...); err != nil {
			t.Fatalf("seeding step %d: %v", i, err)
		}
	}
	storyUnderEpic := domain.LevelPair{ChildShape: domain.ItemTask, ChildLevel: "story", ParentShape: domain.ItemTask, ParentLevel: "epic"}
	taskUnderEpic := domain.LevelPair{ChildShape: domain.ItemTask, ChildLevel: "", ParentShape: domain.ItemTask, ParentLevel: "epic"}
	levels := registry.Levels
	inTenant(t, registry.UnitOfWork, tenantC, func(ctx context.Context) error {
		ladders, err := levels.Ladders(ctx)
		if err != nil || len(ladders) != 1 || len(ladders[0].Rungs) != 2 ||
			ladders[0].Rungs[0].Level != "epic" || ladders[0].Rungs[0].Children[0] != "story" || ladders[0].Rungs[1].Level != "task" ||
			ladders[0].Place.ID != hub || !ladders[0].Place.ParentID.IsZero() || ladders[0].Place.Type != domain.ContainerHub {
			t.Errorf("ListLadders: %+v, %v", ladders, err)
		}
		if broken, err := levels.CountPartsBrokenByRank(ctx, []domain.LevelPair{storyUnderEpic}); err != nil || len(broken) != 1 ||
			broken[0] != (domain.PartsBroken{HubID: hub, CollectionID: stories, Count: 1}) {
			t.Errorf("CountPartsBrokenByRank, the story under the epic: %+v, %v", broken, err)
		}
		if broken, err := levels.CountPartsBrokenByRank(ctx, []domain.LevelPair{taskUnderEpic}); err != nil || len(broken) != 0 {
			t.Errorf("CountPartsBrokenByRank, another pair: %+v, %v", broken, err)
		}
		return nil
	})
	seedLevelTenants(ctx, t, admin)
	inTenant(t, registry.UnitOfWork, lvTenantB, func(ctx context.Context) error {
		if ladders, err := levels.Ladders(ctx); err != nil || len(ladders) != 0 {
			t.Errorf("ListLadders: B reads C's ladders %+v, %v", ladders, err)
		}
		if broken, err := levels.CountPartsBrokenByRank(ctx, []domain.LevelPair{storyUnderEpic}); err != nil || len(broken) != 0 {
			t.Errorf("CountPartsBrokenByRank: B counts C's parts: %+v, %v", broken, err)
		}
		return nil
	})
}
