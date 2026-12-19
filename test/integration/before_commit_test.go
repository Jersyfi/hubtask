// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
)

// The postgres unit of work holds the work a transaction owes before its commit
// (persistence.BeforeCommit), and a savepoint holds its own: a claim made under a savepoint is
// taken before the savepoint is released, and a savepoint rolled back drops what it held while the
// transaction around it commits its own (data-protection.md §5).

// refCountOf reads the file's counter inside the transaction of ctx.
func refCountOf(ctx context.Context, t *testing.T, id shared.ID) int {
	t.Helper()
	tx, err := postgres.FromContext(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT ref_count FROM media_object WHERE id = $1`, id.String()).Scan(&count); err != nil {
		t.Fatalf("reading the count: %v", err)
	}
	return count
}

func TestAClaimUnderASavepointIsTakenBeforeTheSavepointIsReleased(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	unit := postgres.NewUnitOfWork(appPool(ctx, t))

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := unit.WithinSavepoint(ctx, func(ctx context.Context) error {
			if err := mediarepo.ClaimInOrder(ctx, mediaRepo(), []shared.ID{file}, nil); err != nil {
				return err
			}
			if count := refCountOf(ctx, t, file); count != 0 {
				t.Errorf("the claim was taken at once (count %d), not held for the savepoint's release", count)
			}
			return nil
		}); err != nil {
			return err
		}
		if count := refCountOf(ctx, t, file); count != 1 {
			t.Errorf("after the savepoint's release the file counts %d, want 1", count)
		}
		return nil
	}); err != nil {
		t.Fatalf("the transaction: %v", err)
	}
	if stored := findMedia(ctx, t, tenantA, file); stored.RefCount != 1 {
		t.Errorf("the committed file counts %d, want 1", stored.RefCount)
	}
}

func TestARolledBackSavepointDropsItsHeldWorkAndTheTransactionCommitsItsOwn(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	kept, _ := raceFile(ctx, t, store, time.Time{})
	dropped, _ := raceFile(ctx, t, store, time.Time{})
	unit := postgres.NewUnitOfWork(appPool(ctx, t))
	failed := errors.New("the savepoint's work failed")

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := mediarepo.ClaimInOrder(ctx, mediaRepo(), []shared.ID{kept}, nil); err != nil {
			return err
		}
		if err := unit.WithinSavepoint(ctx, func(ctx context.Context) error {
			if err := mediarepo.ClaimInOrder(ctx, mediaRepo(), []shared.ID{dropped}, nil); err != nil {
				return err
			}
			return failed
		}); !errors.Is(err, failed) {
			t.Errorf("the savepoint answered %v, want its work's failure", err)
		}
		return nil
	}); err != nil {
		t.Fatalf("the transaction: %v", err)
	}
	if stored := findMedia(ctx, t, tenantA, kept); stored.RefCount != 1 {
		t.Errorf("the transaction's own claim counts %d, want 1", stored.RefCount)
	}
	if stored := findMedia(ctx, t, tenantA, dropped); stored.RefCount != 0 {
		t.Errorf("the rolled-back savepoint's claim counts %d, want 0", stored.RefCount)
	}
}
