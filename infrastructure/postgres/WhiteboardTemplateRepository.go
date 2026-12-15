// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	lifecyclerepo "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

// WhiteboardTemplateRepository stores a workspace's own whiteboard templates (UC-CNV-12).
type WhiteboardTemplateRepository struct {
	cursors security.CursorCodec
}

// NewWhiteboardTemplateRepository takes the codec the list's cursors are signed with.
func NewWhiteboardTemplateRepository(cursors security.CursorCodec) WhiteboardTemplateRepository {
	return WhiteboardTemplateRepository{cursors: cursors}
}

var _ repository.Templates = WhiteboardTemplateRepository{}

// whiteboardTemplateNameIndex is the unique index of a living template's name (0468).
const whiteboardTemplateNameIndex = "whiteboard_template_name_uq"

func whiteboardTemplateFailed(what string, err error) error {
	return shared.ErrUnavailable.WithDetail("postgres.query_failed").WithCause(fmt.Errorf("%s: %w", what, err))
}

func whiteboardTemplateNotFound() error {
	return shared.ErrNotFound.WithDetail("whiteboards.template_not_found")
}

// Count answers how many living templates the workspace keeps.
func (WhiteboardTemplateRepository) Count(ctx context.Context) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	count, err := queries.CountWhiteboardTemplates(ctx)
	if err != nil {
		return 0, whiteboardTemplateFailed("counting the templates", err)
	}
	return int(count), nil
}

// Insert writes a new template.
func (WhiteboardTemplateRepository) Insert(ctx context.Context, template whiteboard.Template) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	ids, err := pageUUIDs(template.ID, template.CreatedBy)
	if err != nil {
		return err
	}
	scene, err := EncodeScene(template.Scene)
	if err != nil {
		return whiteboardTemplateFailed("encoding the template's objects", err)
	}
	err = queries.InsertWhiteboardTemplate(ctx, sqlc.InsertWhiteboardTemplateParams{
		ID: ids[0], Name: template.Name, Description: template.Description, Scene: scene,
		CreatedBy: ids[1], CreatedAt: timestampOf(template.CreatedAt),
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == whiteboardTemplateNameIndex {
		return shared.ErrConflict.WithDetail("whiteboards.template_name_taken").
			WithFields(shared.FieldError{Path: "/name", Code: "whiteboards.template_name_taken"})
	}
	if err != nil {
		return whiteboardTemplateFailed("writing the template", err)
	}
	return nil
}

// Find answers a living template.
func (WhiteboardTemplateRepository) Find(ctx context.Context, id shared.ID) (whiteboard.Template, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return whiteboard.Template{}, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return whiteboard.Template{}, whiteboardTemplateNotFound()
	}
	row, err := queries.FindWhiteboardTemplate(ctx, key)
	if err != nil {
		return whiteboard.Template{}, whiteboardTemplateReadError(err)
	}
	return whiteboardTemplateFrom(row)
}

// FindForUpdate answers a living template and locks it.
func (WhiteboardTemplateRepository) FindForUpdate(ctx context.Context, id shared.ID) (whiteboard.Template, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return whiteboard.Template{}, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return whiteboard.Template{}, whiteboardTemplateNotFound()
	}
	row, err := queries.FindWhiteboardTemplateForUpdate(ctx, key)
	if err != nil {
		return whiteboard.Template{}, whiteboardTemplateReadError(err)
	}
	return whiteboardTemplateFrom(sqlc.WhiteboardTemplate(row))
}

// List answers one page of the living templates by name, then id, with their total.
func (r WhiteboardTemplateRepository) List(ctx context.Context, page workrepo.Page) (repository.TemplatePage, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return repository.TemplatePage{}, err
	}
	from, err := cursorAfter(r.cursors, page.Cursor)
	if err != nil {
		return repository.TemplatePage{}, err
	}
	rows, err := queries.ListWhiteboardTemplates(ctx, sqlc.ListWhiteboardTemplatesParams{
		AfterName: from.sortKey, AfterID: from.id, Size: pageProbe(page.Size),
	})
	if err != nil {
		return repository.TemplatePage{}, whiteboardTemplateFailed("listing the templates", err)
	}
	type listed struct {
		summary repository.TemplateSummary
		sortKey string
	}
	out := make([]listed, 0, len(rows))
	for _, row := range rows {
		ids, err := pageIDs(row.ID, row.CreatedBy, row.UpdatedBy)
		if err != nil {
			return repository.TemplatePage{}, err
		}
		out = append(out, listed{sortKey: row.SortName, summary: repository.TemplateSummary{
			Elements: int(row.ElementCount),
			Template: whiteboard.Template{
				ID: ids[0], Name: row.Name, Description: row.Description,
				CreatedBy: ids[1], CreatedAt: timeFrom(row.CreatedAt), UpdatedBy: ids[2], UpdatedAt: timeFrom(row.UpdatedAt),
				Version: int(row.Version),
			},
		}})
	}
	kept, info := pageOf(out, page.Size, r.cursors, func(row listed) security.Position {
		return security.At(row.sortKey, row.summary.Template.ID)
	})
	total, err := queries.CountWhiteboardTemplates(ctx)
	if err != nil {
		return repository.TemplatePage{}, whiteboardTemplateFailed("counting the templates", err)
	}
	all := int(total)
	info.Total = &all
	templates := make([]repository.TemplateSummary, len(kept))
	for i, row := range kept {
		templates[i] = row.summary
	}
	return repository.TemplatePage{Templates: templates, Info: info}, nil
}

// Update writes a name and a description at the version expected.
func (WhiteboardTemplateRepository) Update(ctx context.Context, template whiteboard.Template, expected int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	ids, err := pageUUIDs(template.ID, template.UpdatedBy)
	if err != nil {
		return err
	}
	rows, err := queries.UpdateWhiteboardTemplate(ctx, sqlc.UpdateWhiteboardTemplateParams{
		Name: template.Name, Description: template.Description, UpdatedBy: ids[1],
		UpdatedAt: timestampOf(template.UpdatedAt), ID: ids[0],
		ExpectedVersion: int32(expected), //nolint:gosec // a row's version
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation && pgErr.ConstraintName == whiteboardTemplateNameIndex {
		return shared.ErrConflict.WithDetail("whiteboards.template_name_taken").
			WithFields(shared.FieldError{Path: "/name", Code: "whiteboards.template_name_taken"})
	}
	if err != nil {
		return whiteboardTemplateFailed("writing the template", err)
	}
	return whiteboardTemplateVersionHeld(rows)
}

// SetDeleted marks a template deleted at the version expected.
func (WhiteboardTemplateRepository) SetDeleted(ctx context.Context, id shared.ID, at time.Time, expected int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	key, err := uuidOf(id)
	if err != nil {
		return whiteboardTemplateNotFound()
	}
	rows, err := queries.SetWhiteboardTemplateDeleted(ctx, sqlc.SetWhiteboardTemplateDeletedParams{
		DeletedAt: timestampOf(at), ID: key, ExpectedVersion: int32(expected), //nolint:gosec // a row's version
	})
	if err != nil {
		return whiteboardTemplateFailed("deleting the template", err)
	}
	return whiteboardTemplateVersionHeld(rows)
}

// Remove deletes a template at the version expected.
func (WhiteboardTemplateRepository) Remove(ctx context.Context, id shared.ID, expected int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	key, err := uuidOf(id)
	if err != nil {
		return whiteboardTemplateNotFound()
	}
	rows, err := queries.RemoveWhiteboardTemplate(ctx, sqlc.RemoveWhiteboardTemplateParams{
		ID: key, ExpectedVersion: int32(expected), //nolint:gosec // a row's version
	})
	if err != nil {
		return whiteboardTemplateFailed("removing the template", err)
	}
	return whiteboardTemplateVersionHeld(rows)
}

// AttachMedia places a media object on a template.
func (WhiteboardTemplateRepository) AttachMedia(ctx context.Context, templateID, mediaID shared.ID) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	ids, err := pageUUIDs(templateID, mediaID)
	if err != nil {
		return err
	}
	if err := queries.AttachWhiteboardTemplateMedia(ctx, sqlc.AttachWhiteboardTemplateMediaParams{TemplateID: ids[0], MediaID: ids[1]}); err != nil {
		return whiteboardTemplateFailed("placing a file on the template", err)
	}
	return nil
}

// Media answers the media objects placed on a template.
func (WhiteboardTemplateRepository) Media(ctx context.Context, templateID shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	key, err := uuidOf(templateID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.WhiteboardTemplateMedia(ctx, key)
	if err != nil {
		return nil, whiteboardTemplateFailed("reading the template's files", err)
	}
	return pageIDs(rows...)
}

// versionHeld answers a write that changed no row: the template moved on, or it is gone.
func whiteboardTemplateVersionHeld(rows int64) error {
	if rows == 0 {
		return shared.ErrVersionConflict.WithDetail("whiteboards.template_version_conflict")
	}
	return nil
}

func whiteboardTemplateReadError(err error) error {
	if IsNoRows(err) {
		return whiteboardTemplateNotFound()
	}
	return whiteboardTemplateFailed("reading the template", err)
}

func whiteboardTemplateFrom(row sqlc.WhiteboardTemplate) (whiteboard.Template, error) {
	ids, err := pageIDs(row.ID, row.TenantID, row.CreatedBy, row.UpdatedBy)
	if err != nil {
		return whiteboard.Template{}, err
	}
	scene, err := DecodeScene(row.Scene)
	if err != nil {
		return whiteboard.Template{}, err
	}
	return whiteboard.Template{
		ID: ids[0], TenantID: ids[1], Name: row.Name, Description: row.Description, Scene: scene,
		CreatedBy: ids[2], CreatedAt: timeFrom(row.CreatedAt), UpdatedBy: ids[3], UpdatedAt: timeFrom(row.UpdatedAt),
		DeletedAt: optionalTime(row.DeletedAt), Version: int(row.Version),
	}, nil
}

// DeletedWhiteboardTemplateRepository reads and removes the workspace templates a legal hold kept
// after their deletion, for the retention pass; a template belongs to the workspace, so only a
// hold on the workspace keeps one.
type DeletedWhiteboardTemplateRepository struct{}

var _ lifecyclerepo.DeletedTemplates = DeletedWhiteboardTemplateRepository{}

// Deleted returns one page of the deleted templates after the identifier given.
func (DeletedWhiteboardTemplateRepository) Deleted(ctx context.Context, after shared.ID, batch int) ([]lifecyclerepo.DeletedTemplate, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	key, err := pageKey(after)
	if err != nil {
		return nil, err
	}
	rows, err := queries.DeletedWhiteboardTemplates(ctx, sqlc.DeletedWhiteboardTemplatesParams{
		After: key, Batch: int32(batch), //nolint:gosec // the pass's page size
	})
	if err != nil {
		return nil, whiteboardTemplateFailed("reading the deleted templates", err)
	}
	ids, err := pageIDs(rows...)
	if err != nil {
		return nil, err
	}
	deleted := make([]lifecyclerepo.DeletedTemplate, len(ids))
	for i, id := range ids {
		deleted[i] = lifecyclerepo.DeletedTemplate{ID: id}
	}
	return deleted, nil
}

// Remove deletes the named templates that are still deleted and answers which went.
func (DeletedWhiteboardTemplateRepository) Remove(ctx context.Context, ids []shared.ID) ([]shared.ID, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	rows, err := queries.RemoveDeletedWhiteboardTemplates(ctx, keys)
	if err != nil {
		return nil, whiteboardTemplateFailed("removing the deleted templates", err)
	}
	return pageIDs(rows...)
}

// HeldByWhiteboardTemplate answers whether a living template of the workspace holds a media object:
// any member may then read it and place it on a board.
func (MediaRepository) HeldByWhiteboardTemplate(ctx context.Context, mediaID shared.ID) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	key, err := uuidOf(mediaID)
	if err != nil {
		return false, err
	}
	held, err := queries.MediaHeldByWhiteboardTemplate(ctx, key)
	if err != nil {
		return false, whiteboardTemplateFailed("reading the templates of a file", err)
	}
	return held, nil
}
