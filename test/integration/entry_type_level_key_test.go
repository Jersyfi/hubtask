// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/workflow"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/text"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// UC-WRK-47, UC-FLW-01 check 1 and contract §3.2 against the database: B's type sits on B's own level and reads its
// level_key back; a type taking that level's key is refused entry_types.key_taken; a level only
// A has is unknown to B, and A does not read B's type.
func TestATypeOnAnOwnLevelIsStoredAndKeptApartFromItsKey(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	own := epicLadder(ctx, t, collectionFor(ctx, t, tenantB, authorB))
	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	hybrid, err := clockadapter.NewHybridClock(clockadapter.System{}, "server-integration")
	if err != nil {
		t.Fatal(err)
	}
	types := postgres.NewEntryTypeRepository()
	create := workflow.CreateEntryType{Registry: workflow.Registry{
		Types: types, Levels: postgres.NewLevelRepository(), Changes: postgres.NewChangeLog(),
		Authorizer: access.Service{
			Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork,
			Audit: postgres.NewAuditSink(ids), Clock: clockadapter.System{},
		},
		Audit: postgres.NewAuditSink(ids), UnitOfWork: unitOfWork, Clock: clockadapter.System{}, IDs: ids, HLC: hybrid,
		Text: text.Composing{},
	}}

	onlyA := "saga_" + strings.ReplaceAll(freshID(t).String(), "-", "")[20:]
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return postgres.NewLevelRepository().Insert(ctx, domain.LevelDefinition{
			ID: freshID(t), TenantID: tenantA, Key: onlyA, Name: "Saga", PluralName: "Sagas", Icon: "task",
			Shape: domain.ItemTask, Rank: "Z1", Children: []string{"task"}, Standalone: true, CreatedAt: time.Now().UTC(),
		})
	}); err != nil {
		t.Fatalf("writing A's level: %v", err)
	}

	key := "story_" + strings.ReplaceAll(freshID(t).String(), "-", "")[20:]
	command := func(key, levelKey string) workflow.CreateEntryTypeCommand {
		return workflow.CreateEntryTypeCommand{
			Key: key, Level: domain.ItemTask, Name: "Story", Icon: "bug", ColorToken: "red", LevelKey: levelKey,
			Behaviours: domain.EntryBehaviours{Completable: true, Schedulable: true},
		}
	}
	writer := levelWriter(tenantB, authorB)
	writer.Scopes = append(writer.Scopes, "workspace:manage")
	if _, err := create.Execute(ctx, writer, command(key, own)); err != nil {
		t.Fatalf("creating the type on %s: %v", own, err)
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		found, err := types.Find(ctx, key)
		if err == nil && found.LevelKey != own {
			t.Errorf("read back level_key %q, want %q", found.LevelKey, own)
		}
		return err
	}); err != nil {
		t.Fatalf("reading the type: %v", err)
	}
	if _, err := create.Execute(ctx, writer, command(own, "")); !hasDetail(err, "entry_types.key_taken") {
		t.Errorf("a type taking a level's key: %v", err)
	}
	if _, err := create.Execute(ctx, writer, command("other_"+key[6:], onlyA)); !hasDetail(err, "levels.unknown") {
		t.Errorf("a level of another workspace: %v", err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		if _, err := types.Find(ctx, key); err == nil {
			t.Errorf("A read B's type")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
