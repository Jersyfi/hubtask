// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"

	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// shownPicture seeds a confirmed PNG the subject uploaded for a usage, to be shown by something
// that is the workspace's, not theirs.
func shownPicture(ctx context.Context, t *testing.T, subject person, usage string) shared.ID {
	t.Helper()
	id := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage,
		  status, created_by)
		VALUES ($1, $2, $3, 'image/png', 64, $4, $5, 'READY', $6)`,
		id.String(), subject.tenant.String(), "media/"+id.String(), "sha-"+id.String(), usage,
		subject.account.String()); err != nil {
		t.Fatalf("seeding the picture: %v", err)
	}
	return id
}

// fullyErase runs the whole erasure against PostgreSQL, and checks it discarded the subject's
// upload nothing points at, so a spared picture is spared by the rule and not by an erasure that
// discarded nothing.
func fullyErase(t *testing.T, subject person) {
	t.Helper()
	ctx := context.Background()
	erased, err := eraserFor(t).EraseAndSettle(ctx, subjectActor(subject),
		erasureRequest(ctx, t, subject, domain.ModeFullDelete), nil)
	if err != nil {
		t.Fatalf("erasing: %v", err)
	}
	if !erased.AccountRemoved {
		t.Fatalf("the account was not removed: %+v", erased)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, subject.media.String()); rows != 0 {
		t.Fatalf("the subject's unattached upload survived the erasure")
	}
}

// UC-INS-22 check 1, the workspace keeps each picture: an erasure removes the uploads nothing else
// points at (data-catalog.md); a workspace's logo is the
// workspace's, as an attachment is, so the erasure of the person who uploaded it leaves the picture
// and the workspace's row naming it. The uploader's identifier stays on the object, pointing at
// nobody, as on a spared attachment; the pseudonym answers who it was.
func TestAnErasureLeavesTheWorkspaceItsPictures(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "carla-"+freshID(t).String()+"@example.org")
	logo := shownPicture(ctx, t, subject, "WORKSPACE_LOGO")
	if _, err := adminPool(ctx, t).Exec(ctx,
		`INSERT INTO workspace_picture (tenant_id, picture, media_id) VALUES ($1, 'LOGO_LIGHT', $2)`,
		subject.tenant.String(), logo.String()); err != nil {
		t.Fatalf("showing the logo: %v", err)
	}

	fullyErase(t, subject)

	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1 AND created_by = $2`,
		logo.String(), subject.account.String()); rows != 1 {
		t.Error("the erasure discarded the workspace's logo")
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM workspace_picture WHERE tenant_id = $1 AND media_id = $2`,
		subject.tenant.String(), logo.String()); rows != 1 {
		t.Error("the workspace no longer shows its logo after its uploader's erasure")
	}
}

// UC-SVC-05 check 9, the same for a desk's logo: the collection's portal shows it to every requester, so it is the
// workspace's, and the erasure of its uploader leaves it and the collection's reference to it.
func TestAnErasureLeavesADeskItsLogo(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "dora-"+freshID(t).String()+"@example.org")
	logo := shownPicture(ctx, t, subject, "DESK_LOGO")
	if _, err := adminPool(ctx, t).Exec(ctx,
		`UPDATE container SET logo_media_id = $2 WHERE id = $1`,
		subject.collection.String(), logo.String()); err != nil {
		t.Fatalf("showing the desk's logo: %v", err)
	}

	fullyErase(t, subject)

	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, logo.String()); rows != 1 {
		t.Error("the erasure discarded the desk's logo")
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM container WHERE id = $1 AND logo_media_id = $2`,
		subject.collection.String(), logo.String()); rows != 1 {
		t.Error("the desk no longer shows its logo after its uploader's erasure")
	}
}

// UC-CNV-08 check 3, a board's readers read its pictures: a file the person uploaded that a
// whiteboard, a page, an inventory object or a workspace template shows is the workspace's content,
// so their erasure leaves the file and the four placements naming it (data-catalog.md).
func TestAnErasureKeepsTheFilesABoardAPageAndAnObjectShow(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "emil-"+freshID(t).String()+"@example.org")
	admin := adminPool(ctx, t)
	board, page, object, template := freshID(t), freshID(t), freshID(t), freshID(t)
	pictures := map[string]shared.ID{
		"whiteboard_media":          shownPicture(ctx, t, subject, "ATTACHMENT"),
		"page_media":                shownPicture(ctx, t, subject, "ATTACHMENT"),
		"cmdb_ci_media":             shownPicture(ctx, t, subject, "ATTACHMENT"),
		"whiteboard_template_media": shownPicture(ctx, t, subject, "ATTACHMENT"),
	}
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at, updated_by, updated_at)
		  VALUES ($1, $2, $3, 'Moodboard', $4, now(), $4, now())`,
			[]any{board.String(), subject.tenant.String(), subject.hub.String(), subject.account.String()}},
		{`INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at, updated_by, updated_at)
		  VALUES ($1, $2, $3, 'Handbook', 'a', $4, now(), $4, now())`,
			[]any{page.String(), subject.tenant.String(), subject.hub.String(), subject.account.String()}},
		{`INSERT INTO cmdb_ci (id, tenant_id, hub_id, class_key, name, stage, status, created_by, created_at, updated_by, updated_at)
		  VALUES ($1, $2, $3, 'server', 'host-1', 'IN_USE', 'OK', $4, now(), $4, now())`,
			[]any{object.String(), subject.tenant.String(), subject.hub.String(), subject.account.String()}},
		{`INSERT INTO whiteboard_media (tenant_id, whiteboard_id, media_id) VALUES ($1, $2, $3)`,
			[]any{subject.tenant.String(), board.String(), pictures["whiteboard_media"].String()}},
		{`INSERT INTO page_media (tenant_id, page_id, media_id) VALUES ($1, $2, $3)`,
			[]any{subject.tenant.String(), page.String(), pictures["page_media"].String()}},
		{`INSERT INTO cmdb_ci_media (tenant_id, ci_id, media_id) VALUES ($1, $2, $3)`,
			[]any{subject.tenant.String(), object.String(), pictures["cmdb_ci_media"].String()}},
		{`INSERT INTO whiteboard_template (id, tenant_id, name, scene, created_by, created_at, updated_by, updated_at)
		  VALUES ($1, $2, 'Retro', '[{"id":"n1","kind":"STICKY"}]', $3, now(), $3, now())`,
			[]any{template.String(), subject.tenant.String(), subject.account.String()}},
		{`INSERT INTO whiteboard_template_media (tenant_id, template_id, media_id) VALUES ($1, $2, $3)`,
			[]any{subject.tenant.String(), template.String(), pictures["whiteboard_template_media"].String()}},
	} {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("showing the pictures: %v", err)
		}
	}

	fullyErase(t, subject)

	for table, picture := range pictures {
		if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, picture.String()); rows != 1 {
			t.Errorf("the erasure discarded the picture %s shows", table)
		}
		if rows := countIn(ctx, t, `SELECT count(*) FROM `+table+` WHERE tenant_id = $1 AND media_id = $2`,
			subject.tenant.String(), picture.String()); rows != 1 {
			t.Errorf("%s no longer names its picture after its uploader's erasure", table)
		}
	}
}

// UC-CNV-08 check 8 and UC-INS-22 check 1: the person's avatar, named by a board they save, is not
// placed - a board places only uploads staged as attachments - so it stays theirs, and their
// erasure removes it.
func TestAnErasureRemovesAnAvatarAWhiteboardSaveDidNotPlace(t *testing.T) {
	ctx := context.Background()
	subject := seedSubject(ctx, t, "fritz-"+freshID(t).String()+"@example.org")
	avatar := shownPicture(ctx, t, subject, "AVATAR")
	board := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO whiteboard (id, tenant_id, hub_id, title, created_by, created_at, updated_by, updated_at)
		VALUES ($1, $2, $3, 'Team', $4, now(), $4, now())`,
		board.String(), subject.tenant.String(), subject.hub.String(), subject.account.String()); err != nil {
		t.Fatalf("seeding the board: %v", err)
	}
	studio := boardStudio(ctx, t)
	studio.Media = postgres.NewMediaRepository(pageCursors())
	studio.Sizer = postgres.WhiteboardSceneSizer{}
	out, err := whiteboardservice.UpdateWhiteboard{Studio: studio}.Descriptor().Handler.Invoke(ctx,
		writer(subject.tenant, subject.account), usecase.Input{"whiteboard_id": board.String(), "elements": picturesOf(avatar)})
	if err != nil {
		t.Fatalf("saving: %v", err)
	}
	if got, _ := out["unplaced_media"].([]string); !slices.Equal(got, []string{avatar.String()}) {
		t.Errorf("unplaced %v, want the avatar", out["unplaced_media"])
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE whiteboard_id = $1`, board.String()); rows != 0 {
		t.Fatalf("%d files placed on the board, want none", rows)
	}

	fullyErase(t, subject)

	if rows := countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, avatar.String()); rows != 0 {
		t.Error("the erasure kept the avatar a board names")
	}
}
