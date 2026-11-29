// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// The files a board holds are listed with their names, types and sizes, a deleted one left out;
// the workspace next door lists none of them and reads none placed (Files, PlacedMedia).
func TestABoardsFilesListStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	kept, gone := boardUpload(ctx, t, tenantA, authorA), boardUpload(ctx, t, tenantA, authorA)
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE media_object SET file_name = 'week.png' WHERE id = $1`, kept.String()); err != nil {
		t.Fatal(err)
	}
	repo := postgres.NewWhiteboardRepository()
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, id := range []shared.ID{kept, gone} {
			if err := repo.AttachMedia(ctx, board, id); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE media_object SET deleted_at = now() WHERE id = $1`, gone.String()); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		files, err := repo.Files(ctx, board)
		if err != nil {
			return err
		}
		if len(files) != 1 || files[0].MediaID != kept || files[0].Name != "week.png" || files[0].ContentType != "image/png" || files[0].ByteSize != 64 {
			t.Errorf("files %+v, want the one not deleted with its name, type and size", files)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		if files, err := repo.Files(ctx, board); err != nil || len(files) != 0 {
			t.Errorf("the workspace next door listed %+v, %v", files, err)
		}
		if placed, err := repo.PlacedMedia(ctx, board); err != nil || len(placed) != 0 {
			t.Errorf("the workspace next door read the placed files %v, %v", placed, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
