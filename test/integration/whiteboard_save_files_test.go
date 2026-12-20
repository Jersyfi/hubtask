// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"strconv"
	"testing"

	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// boardUpload seeds a confirmed picture of a workspace, uploaded by an account.
func boardUpload(ctx context.Context, t *testing.T, tenant, by shared.ID) shared.ID {
	t.Helper()
	id := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage, status, created_by)
		VALUES ($1, $2, $3, 'image/png', 64, $4, 'ATTACHMENT', 'READY', $5)`,
		id.String(), tenant.String(), "media/"+id.String(), "sha-"+id.String(), by.String()); err != nil {
		t.Fatalf("seeding the upload: %v", err)
	}
	return id
}

func picturesOf(ids ...shared.ID) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = map[string]any{"id": "i" + strconv.Itoa(i), "kind": "IMAGE", "width": 320.0, "height": 200.0, "media_id": id.String()}
	}
	return out
}

// UC-CNV-08 check 8, against PostgreSQL: a save places the saver's own upload its objects name,
// answers another person's as not placed, and does not place - or see - an upload of the
// workspace next door, though its uploader's identifier is the saver's.
func TestASavePlacesTheSaversOwnFilesAgainstTheDatabase(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	own := boardUpload(ctx, t, tenantA, authorA)
	somebodyElses := boardUpload(ctx, t, tenantA, freshID(t))
	nextDoor := boardUpload(ctx, t, tenantB, authorA)
	studio := boardStudio(ctx, t)
	studio.Media = postgres.NewMediaRepository(pageCursors())
	studio.Sizer = postgres.WhiteboardSceneSizer{}
	save := whiteboardservice.UpdateWhiteboard{Studio: studio}.Descriptor().Handler

	out, err := save.Invoke(ctx, writer(tenantA, authorA), usecase.Input{
		"whiteboard_id": board.String(), "elements": picturesOf(own, somebodyElses, nextDoor),
	})
	if err != nil {
		t.Fatalf("saving: %v", err)
	}
	if got, _ := out["unplaced_media"].([]string); !slices.Equal(got, []string{somebodyElses.String(), nextDoor.String()}) {
		t.Errorf("unplaced %v, want the other person's and the next door's", out["unplaced_media"])
	}
	if out["file_count"] != 1 {
		t.Errorf("file_count %v, want 1", out["file_count"])
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE whiteboard_id = $1`, board.String()); rows != 1 {
		t.Errorf("%d files placed on the board, want only the saver's own", rows)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE media_id = $1`, nextDoor.String()); rows != 0 {
		t.Error("the next door's upload was placed")
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'whiteboard.media_placed' AND target_id = $2`,
		tenantA.String(), board.String()); rows != 1 {
		t.Errorf("%d placing entries, want 1", rows)
	}
	if out["scene_bytes"].(int) <= 0 {
		t.Errorf("scene_bytes %v, want the stored size", out["scene_bytes"])
	}
}

// The two reads a save's placing uses answer nothing of another workspace (a cross-tenant
// negative per repository method).
func TestTheSavesFileReadsStayInTheirWorkspace(t *testing.T) {
	ctx := context.Background()
	_, board, _ := seedBoard(ctx, t)
	upload := boardUpload(ctx, t, tenantA, authorA)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return postgres.NewWhiteboardRepository().AttachMedia(ctx, board, upload)
	}); err != nil {
		t.Fatal(err)
	}
	media := postgres.NewMediaRepository(pageCursors())
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		placed, err := postgres.NewWhiteboardRepository().PlacedMedia(ctx, board)
		if err != nil || !slices.Equal(placed, []shared.ID{upload}) {
			t.Errorf("placed %v, %v; want the upload", placed, err)
		}
		found, err := media.FindMany(ctx, []shared.ID{upload, freshID(t)})
		if err != nil || len(found) != 1 || found[0].ID != upload {
			t.Errorf("found %+v, %v; want the upload alone", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if placed, err := postgres.NewWhiteboardRepository().PlacedMedia(ctx, board); err != nil || len(placed) != 0 {
			t.Errorf("the workspace next door read the board's files: %v, %v", placed, err)
		}
		if found, err := media.FindMany(ctx, []shared.ID{upload}); err != nil || len(found) != 0 {
			t.Errorf("the workspace next door found the upload: %+v, %v", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
