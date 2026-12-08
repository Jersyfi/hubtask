// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// Contract §8: a board moves to another hub at the place given, out from under its page, keeping
// its id and its version's count; a stale version moves nothing.
func TestABoardMovesToAnotherHubAtItsVersion(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	from, to := ownHub(ctx, t, tenant, author), ownHub(ctx, t, tenant, author)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	boards, page, id := postgres.NewWhiteboardRepository(), freshID(t), freshID(t)
	board := whiteboard.Board{
		ID: id, TenantID: tenant, HubID: from, ParentPageID: page, OrderKey: "a0", Title: "Retro",
		CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		if err := postgres.NewPageRepository().Insert(ctx, knowledge.Page{
			ID: page, HubID: from, Title: "Above", OrderKey: "a0",
			CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
		}); err != nil {
			return err
		}
		return boards.Insert(ctx, board)
	}); err != nil {
		t.Fatal(err)
	}
	next := board
	next.HubID, next.ParentPageID, next.OrderKey, next.UpdatedAt = to, "", "b0", now.Add(time.Minute)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return boards.MoveToHub(ctx, next, 1)
	}); err != nil {
		t.Fatal(err)
	}
	err := write(ctx, t, tenant, func(ctx context.Context) error {
		stale := next
		stale.HubID = from
		return boards.MoveToHub(ctx, stale, 1)
	})
	if !errors.Is(err, shared.ErrVersionConflict) {
		t.Errorf("a stale move answered %v, want a version conflict", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		found, err := boards.Find(ctx, id)
		if err != nil {
			return err
		}
		if found.HubID != to || !found.ParentPageID.IsZero() || found.OrderKey != "b0" || found.Version != 2 || found.Title != "Retro" {
			t.Errorf("the moved board %+v", found)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Gate SG-3: another workspace's board is not moved, whatever its id.
func TestABoardMoveToAnotherHubCannotReachAnotherTenant(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, stranger := seedOwnTenant(ctx, t)
	from, theirs := ownHub(ctx, t, tenant, author), ownHub(ctx, t, other, stranger)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	boards, id := postgres.NewWhiteboardRepository(), freshID(t)
	board := whiteboard.Board{
		ID: id, TenantID: tenant, HubID: from, OrderKey: "a0", Title: "Mine",
		CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error { return boards.Insert(ctx, board) }); err != nil {
		t.Fatal(err)
	}
	err := write(ctx, t, other, func(ctx context.Context) error {
		taken := board
		taken.TenantID, taken.HubID, taken.UpdatedBy = other, theirs, stranger
		return boards.MoveToHub(ctx, taken, 1)
	})
	if !errors.Is(err, shared.ErrVersionConflict) {
		t.Errorf("another workspace's move answered %v, want nothing found to move", err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		found, err := boards.Find(ctx, id)
		if err == nil && (found.HubID != from || found.Version != 1) {
			t.Errorf("the board changed: %+v", found)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
