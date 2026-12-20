// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"

	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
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

// placedFiles places count uploads of Anna's on a fresh board of workspace A and answers the board
// and the files, ordered by id.
func placedFiles(ctx context.Context, t *testing.T, count int) (shared.ID, []shared.ID) {
	t.Helper()
	_, board, _ := seedBoard(ctx, t)
	files := make([]shared.ID, 0, count)
	for range count {
		files = append(files, boardUpload(ctx, t, tenantA, authorA))
	}
	repo := postgres.NewWhiteboardRepository()
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, id := range files {
			if err := repo.AttachMedia(ctx, board, id); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return board, files
}

// A board's files are read a page at a time by their id, the next page from the signed cursor, a
// deleted file left out (ListWhiteboardMedia, decisions.md D-01).
func TestPageBoardMediaPagesByKey(t *testing.T) {
	ctx := context.Background()
	board, files := placedFiles(ctx, t, 5)
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE media_object SET deleted_at = now() WHERE id = $1`, files[2].String()); err != nil {
		t.Fatal(err)
	}
	want := slices.Delete(slices.Clone(files), 2, 3)
	var got []shared.ID
	pages, cursor := 0, ""
	for {
		var page workrepo.PageInfo
		if err := read(ctx, t, tenantA, func(ctx context.Context) error {
			listed, err := mediaRepo().ListForBoard(ctx, board, workrepo.Page{Cursor: cursor, Size: 2})
			for _, object := range listed.Objects {
				got = append(got, object.ID)
			}
			page = listed.Info
			return err
		}); err != nil {
			t.Fatal(err)
		}
		pages++
		if !page.HasMore {
			break
		}
		cursor = page.NextCursor
	}
	if !slices.Equal(got, want) || pages != 2 {
		t.Fatalf("read %v in %d pages, want %v in 2", got, pages, want)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := mediaRepo().ListForBoard(ctx, board, workrepo.Page{Cursor: "made-up", Size: 2})
		return err
	}); err == nil {
		t.Fatal("a cursor this server did not sign was taken")
	}
}

// The workspace next door reads none of a board's files, whatever cursor it holds. Through the
// repository row level security hides the rows as well, so the query's own tenant filter is held
// on its own too: run as the superuser, to whom no policy applies, it answers the board's files to
// their workspace and none to the next.
func TestPageBoardMediaSeesNoOtherWorkspacesFiles(t *testing.T) {
	ctx := context.Background()
	board, _ := placedFiles(ctx, t, 3)
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		listed, err := mediaRepo().ListForBoard(ctx, board, workrepo.Page{Size: 200})
		if err != nil || len(listed.Objects) != 0 || listed.Info.HasMore {
			t.Errorf("the workspace next door read %+v, %v", listed, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	for tenant, want := range map[shared.ID]int{tenantA: 3, tenantB: 0} {
		tx, err := adminPool(ctx, t).Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var bypasses bool
		if err := tx.QueryRow(ctx, `SELECT rolsuper OR rolbypassrls FROM pg_roles WHERE rolname = current_user`).Scan(&bypasses); err != nil || !bypasses {
			t.Fatalf("the admin role does not pass row level security (%v), so this proves nothing", err)
		}
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenant.String()); err != nil {
			t.Fatal(err)
		}
		rows, err := sqlc.New(tx).PageBoardMedia(ctx, sqlc.PageBoardMediaParams{WhiteboardID: uuidOf(board), PageSize: 200})
		_ = tx.Rollback(ctx)
		if err != nil || len(rows) != want {
			t.Errorf("as %s without row level security the query read %d files, %v; want %d", tenant, len(rows), err, want)
		}
	}
}
