// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	lifecyclerepo "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

func boardTemplateRepo() postgres.WhiteboardTemplateRepository {
	return postgres.NewWhiteboardTemplateRepository(pageCursors())
}

func templateDetail(err error) string {
	var e *shared.Error
	if errors.As(err, &e) {
		return e.DetailCode
	}
	return ""
}

// seedTemplate keeps a template of one note under name in workspace A.
func seedBoardTemplate(ctx context.Context, t *testing.T, name string) whiteboard.Template {
	t.Helper()
	seedContainerTenants(ctx, t)
	at := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	template := whiteboard.Template{
		ID: freshID(t), Name: name, Description: "for the team",
		Scene:     whiteboard.Scene{Elements: []whiteboard.Element{{ID: "n1", Kind: whiteboard.KindSticky, Width: 160, Height: 160, Text: "Goal"}}},
		CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1,
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return boardTemplateRepo().Insert(ctx, template) }); err != nil {
		t.Fatalf("seeding the template: %v", err)
	}
	return template
}

// UC-CNV-12 checks 1 and 5: a template is kept with its objects and read back whole; a second
// living template of the same name, case folded, is refused, and a deleted one frees its name.
func TestAWhiteboardTemplateIsKeptReadAndNamedOnce(t *testing.T) {
	ctx := context.Background()
	name := "Sprint " + freshName(t)
	kept := seedBoardTemplate(ctx, t, name)
	repo := boardTemplateRepo()
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		got, err := repo.Find(ctx, kept.ID)
		if err != nil {
			return err
		}
		if got.Name != name || got.Description != "for the team" || len(got.Scene.Elements) != 1 || got.Scene.Elements[0].Text != "Goal" || got.Version != 1 || got.CreatedBy != authorA {
			t.Errorf("read back %+v", got)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	twin := kept
	twin.ID, twin.Name = freshID(t), upper(name)
	err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Insert(ctx, twin) })
	if templateDetail(err) != "whiteboards.template_name_taken" {
		t.Errorf("a second template of the name: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return repo.SetDeleted(ctx, kept.ID, time.Now(), 1)
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Insert(ctx, twin) }); err != nil {
		t.Errorf("the name of a deleted template is free again: %v", err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Find(ctx, kept.ID)
		if templateDetail(err) != "whiteboards.template_not_found" {
			t.Errorf("a deleted template is found: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func upper(s string) string {
	out := []rune(s)
	for i, r := range out {
		if r >= 'a' && r <= 'z' {
			out[i] = r - 'a' + 'A'
		}
	}
	return string(out)
}

// The templates are listed by name a page at a time from the signed cursor, with their total; a
// rename and a removal hold the version read.
func TestWhiteboardTemplatesAreListedByNameAndChangedAtTheirVersion(t *testing.T) {
	ctx := context.Background()
	prefix := freshName(t)
	var made []whiteboard.Template
	for _, name := range []string{"c", "A", "b"} {
		made = append(made, seedBoardTemplate(ctx, t, prefix+name))
	}
	repo := boardTemplateRepo()
	var names []string
	cursor, total := "", 0
	for {
		var page workrepo.PageInfo
		if err := read(ctx, t, tenantA, func(ctx context.Context) error {
			listed, err := repo.List(ctx, workrepo.Page{Cursor: cursor, Size: 2})
			for _, row := range listed.Templates {
				if len(row.Template.Name) > len(prefix) && row.Template.Name[:len(prefix)] == prefix {
					names = append(names, row.Template.Name[len(prefix):])
					if row.Elements != 1 {
						t.Errorf("%s counts %d objects", row.Template.Name, row.Elements)
					}
				}
			}
			page = listed.Info
			if page.Total != nil {
				total = *page.Total
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if !page.HasMore {
			break
		}
		cursor = page.NextCursor
	}
	if !slices.Equal(names, []string{"A", "b", "c"}) || total < 3 {
		t.Errorf("listed %v of %d, want A, b, c by name", names, total)
	}
	renamed := made[0]
	renamed.Name, renamed.UpdatedBy, renamed.UpdatedAt = prefix+"d", authorA, time.Now()
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Update(ctx, renamed, 2) }); templateDetail(err) != "whiteboards.template_version_conflict" {
		t.Errorf("a rename at a version not held: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Update(ctx, renamed, 1) }); err != nil {
		t.Errorf("a rename: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Remove(ctx, renamed.ID, 1) }); templateDetail(err) != "whiteboards.template_version_conflict" {
		t.Errorf("a removal at a version not held: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Remove(ctx, renamed.ID, 2) }); err != nil {
		t.Errorf("a removal: %v", err)
	}
}

// A template's file is held by it, read by the media's question, and a deleted template kept under
// a hold is listed for the retention pass and removed by it with its placements.
func TestATemplatesFilesAndItsDeletionUnderAHold(t *testing.T) {
	ctx := context.Background()
	kept := seedBoardTemplate(ctx, t, freshName(t))
	file := boardUpload(ctx, t, tenantA, authorA)
	repo := boardTemplateRepo()
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := repo.AttachMedia(ctx, kept.ID, file); err != nil {
			return err
		}
		return repo.AttachMedia(ctx, kept.ID, file)
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		files, err := repo.Media(ctx, kept.ID)
		if err != nil || !slices.Equal(files, []shared.ID{file}) {
			t.Errorf("the template's files %v, %v", files, err)
		}
		held, err := mediaRepo().HeldByWhiteboardTemplate(ctx, file)
		if err != nil || !held {
			t.Errorf("held by a template: %v, %v", held, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.SetDeleted(ctx, kept.ID, time.Now(), 1) }); err != nil {
		t.Fatal(err)
	}
	deleted := postgres.DeletedWhiteboardTemplateRepository{}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if held, err := mediaRepo().HeldByWhiteboardTemplate(ctx, file); err != nil || held {
			t.Errorf("a deleted template still offers its file: %v, %v", held, err)
		}
		page, err := deleted.Deleted(ctx, shared.ID(""), 1000)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(page, func(d lifecyclerepo.DeletedTemplate) bool { return d.ID == kept.ID }) {
			t.Errorf("the deleted template is not listed for the pass: %v", page)
		}
		removed, err := deleted.Remove(ctx, []shared.ID{kept.ID})
		if err != nil || !slices.Equal(removed, []shared.ID{kept.ID}) {
			t.Errorf("removed %v, %v", removed, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var placements int
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT count(*) FROM whiteboard_template_media WHERE template_id = $1`, kept.ID.String()).Scan(&placements); err != nil || placements != 0 {
		t.Errorf("placements left %d, %v", placements, err)
	}
}

// Rule 3, specification.md §8.1: from workspace B nothing of workspace A's templates is counted,
// found, listed, changed, deleted, removed, placed or read; its deleted templates are
// TestDeletedWhiteboardTemplatesStayInTheirWorkspace's.
func TestWhiteboardTemplatesStayInTheirWorkspace(t *testing.T) {
	ctx := context.Background()
	kept := seedBoardTemplate(ctx, t, freshName(t))
	file := boardUpload(ctx, t, tenantA, authorA)
	repo := boardTemplateRepo()
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.AttachMedia(ctx, kept.ID, file) }); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		if count, err := repo.Count(ctx); err != nil || count != 0 {
			t.Errorf("B counted %d, %v", count, err)
		}
		if _, err := repo.Find(ctx, kept.ID); templateDetail(err) != "whiteboards.template_not_found" {
			t.Errorf("B found it: %v", err)
		}
		if listed, err := repo.List(ctx, workrepo.Page{Size: 200}); err != nil || len(listed.Templates) != 0 {
			t.Errorf("B listed %v, %v", listed.Templates, err)
		}
		if files, err := repo.Media(ctx, kept.ID); err != nil || len(files) != 0 {
			t.Errorf("B read its files %v, %v", files, err)
		}
		if held, err := mediaRepo().HeldByWhiteboardTemplate(ctx, file); err != nil || held {
			t.Errorf("B read the file as held by a template: %v, %v", held, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := repo.FindForUpdate(ctx, kept.ID); templateDetail(err) != "whiteboards.template_not_found" {
			t.Errorf("B locked it: %v", err)
		}
		changed := kept
		changed.Name = "taken over"
		if err := repo.Update(ctx, changed, 1); templateDetail(err) != "whiteboards.template_version_conflict" {
			t.Errorf("B renamed it: %v", err)
		}
		if err := repo.SetDeleted(ctx, kept.ID, time.Now(), 1); templateDetail(err) != "whiteboards.template_version_conflict" {
			t.Errorf("B deleted it: %v", err)
		}
		if err := repo.Remove(ctx, kept.ID, 1); templateDetail(err) != "whiteboards.template_version_conflict" {
			t.Errorf("B removed it: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// B places A's file on a template of A's id: the placement's foreign key names B's tenant, so
	// it cannot reach A's template.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error { return repo.AttachMedia(ctx, kept.ID, file) }); err == nil {
		t.Error("B placed a file on A's template")
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		got, err := repo.Find(ctx, kept.ID)
		if err != nil || got.Name != kept.Name || got.Version != 1 {
			t.Errorf("A's template after B: %+v, %v", got, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Rule 3, specification.md §5.5: the retention pass of workspace B neither lists nor sweeps a
// template workspace A deleted under a hold; A still lists it.
func TestDeletedWhiteboardTemplatesStayInTheirWorkspace(t *testing.T) {
	ctx := context.Background()
	kept := seedBoardTemplate(ctx, t, freshName(t))
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return boardTemplateRepo().SetDeleted(ctx, kept.ID, time.Now(), 1) }); err != nil {
		t.Fatal(err)
	}
	deleted := postgres.DeletedWhiteboardTemplateRepository{}
	listed := func(page []lifecyclerepo.DeletedTemplate) bool {
		return slices.ContainsFunc(page, func(d lifecyclerepo.DeletedTemplate) bool { return d.ID == kept.ID })
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if page, err := deleted.Deleted(ctx, shared.ID(""), 1000); err != nil || listed(page) {
			t.Errorf("B listed A's deleted template: %v, %v", page, err)
		}
		if removed, err := deleted.Remove(ctx, []shared.ID{kept.ID}); err != nil || len(removed) != 0 {
			t.Errorf("B removed %v, %v", removed, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		page, err := deleted.Deleted(ctx, shared.ID(""), 1000)
		if err != nil || !listed(page) {
			t.Errorf("A no longer lists its deleted template: %v, %v", page, err)
		}
		_, err = deleted.Remove(ctx, []shared.ID{kept.ID})
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
