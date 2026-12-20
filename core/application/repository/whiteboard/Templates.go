// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"time"

	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// TemplateSummary is one row of the templates' list: a template without its objects, which it
// counts.
type TemplateSummary struct {
	Template whiteboard.Template
	Elements int
}

// TemplatePage is one page of the workspace's templates, by name.
type TemplatePage struct {
	Templates []TemplateSummary
	Info      workrepo.PageInfo
}

// Templates stores a workspace's own whiteboard templates (UC-CNV-12). Every method reads and
// writes the caller's tenant only; a deleted template, kept under a hold, is found by none but the
// retention pass's port.
type Templates interface {
	// Count answers how many living templates the workspace keeps.
	Count(ctx context.Context) (int, error)
	// Insert writes a new template; a living template of the same name, case folded, is refused
	// whiteboards.template_name_taken.
	Insert(ctx context.Context, template whiteboard.Template) error
	// Find and FindForUpdate answer a living template, the second locked;
	// whiteboards.template_not_found otherwise.
	Find(ctx context.Context, id shared.ID) (whiteboard.Template, error)
	FindForUpdate(ctx context.Context, id shared.ID) (whiteboard.Template, error)
	// List answers one page of the living templates by name, then id, with their total.
	List(ctx context.Context, page workrepo.Page) (TemplatePage, error)
	// Update writes a name and a description at the version expected.
	Update(ctx context.Context, template whiteboard.Template, expected int) error
	// SetDeleted marks a template deleted at the version expected, for a hold to keep it.
	SetDeleted(ctx context.Context, id shared.ID, at time.Time, expected int) error
	// Remove deletes a template at the version expected; its files' placements go with it.
	Remove(ctx context.Context, id shared.ID, expected int) error
	// AttachMedia places a media object on a template; placing it twice is once.
	AttachMedia(ctx context.Context, templateID, mediaID shared.ID) error
	// Media answers the media objects placed on a template.
	Media(ctx context.Context, templateID shared.ID) ([]shared.ID, error)
}
