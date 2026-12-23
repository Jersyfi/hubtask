// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"time"

	lifecyclerepo "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// The use case names of the workspace's templates (UC-CNV-12).
const (
	ListWhiteboardTemplatesName  = "ListWhiteboardTemplates"
	ReadWhiteboardTemplateName   = "ReadWhiteboardTemplate"
	CreateWhiteboardTemplateName = "CreateWhiteboardTemplate"
	ChangeWhiteboardTemplateName = "ChangeWhiteboardTemplate"
	RemoveWhiteboardTemplateName = "RemoveWhiteboardTemplate"
)

// The audit codes of the workspace's templates (specification.md §8.3).
const (
	TemplateReadAction    audit.Action = "whiteboard_template.read"
	TemplateCreatedAction audit.Action = "whiteboard_template.created"
	TemplateChangedAction audit.Action = "whiteboard_template.changed"
	TemplateRemovedAction audit.Action = "whiteboard_template.removed"
)

const (
	templateTarget = "whiteboard_template"
	// templatesWrite is the scope of shaping the workspace's templates, the entry templates' own.
	templatesWrite = "templates:write"
	// defaultTemplatesPage and maxTemplatesPage are the contract's page sizes (PageSize).
	defaultTemplatesPage = 50
	maxTemplatesPage     = 200
)

// Templates is what the template use cases share beside the Studio (whose Templates stores them):
// the deletion's holds and records (data-retention.md §4), as an entry template's.
type Templates struct {
	Studio          Studio
	Holds           lifecyclerepo.LegalHolds
	Removals        lifecyclerepo.Removals
	TombstoneWindow time.Duration
}

// authorizeShape asks STRUCTURE at the workspace: only whoever may change the workspace's shape
// keeps, renames or removes a template (P-05).
func (t Templates) authorizeShape(ctx context.Context, actor appshared.ActorContext, action audit.Action, id shared.ID) error {
	return t.Studio.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Path: []identity.Scope{identity.TenantScope()},
		Action: action, TokenScope: templatesWrite, TargetType: templateTarget, TargetID: id,
	})
}

// authorizeMember asks that the reader is a member of the workspace: every member uses its
// templates, in any hub.
func (t Templates) authorizeMember(ctx context.Context, actor appshared.ActorContext, id shared.ID) error {
	return t.Studio.Authorizer.Authorize(ctx, actor, access.Request{
		AnyMember: true, Action: TemplateReadAction, TokenScope: boardsRead, TargetType: templateTarget, TargetID: id,
	})
}

// recordTemplate writes the evidence: the name and the description as fingerprints (rule 10).
func (t Templates) recordTemplate(ctx context.Context, actor appshared.ActorContext, action audit.Action, template domain.Template, changes ...audit.Change) error {
	return t.Studio.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: t.Studio.Clock.Now(), Action: action,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: templateTarget, TargetID: template.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(changes...),
	})
}

// TemplateOutput is the shape every door returns (schema WhiteboardTemplate, and
// WhiteboardTemplateRead with its objects).
func TemplateOutput(template domain.Template, elements int, withScene bool) usecase.Output {
	out := usecase.Output{
		"id": template.ID.String(), "name": template.Name, "description": template.Description,
		"element_count": elements, "created_by": idOrNil(template.CreatedBy), "created_at": template.CreatedAt,
		"updated_by": idOrNil(template.UpdatedBy), "updated_at": template.UpdatedAt, "version": template.Version,
	}
	if withScene {
		out["elements"] = ElementsOutput(template.Scene)
		out["scene_version"] = template.Scene.Version()
	}
	return out
}

func idOrNil(id shared.ID) any {
	if id.IsZero() {
		return nil
	}
	return id.String()
}

var templateIDField = usecase.Field{Name: "whiteboard_template_id", Kind: usecase.KindID, Required: true, Description: "The template."}

// ListWhiteboardTemplates reads the workspace's templates by name, without their objects.
type ListWhiteboardTemplates struct{ Templates Templates }

// Execute reads the page after cursor.
func (h ListWhiteboardTemplates) Execute(ctx context.Context, actor appshared.ActorContext, cursor string, size int) (repository.TemplatePage, error) {
	if err := h.Templates.authorizeMember(ctx, actor, ""); err != nil {
		return repository.TemplatePage{}, err
	}
	switch {
	case size < 1:
		size = defaultTemplatesPage
	case size > maxTemplatesPage:
		size = maxTemplatesPage
	}
	var page repository.TemplatePage
	err := h.Templates.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = h.Templates.Studio.Templates.List(ctx, workrepo.Page{Cursor: cursor, Size: size})
		return err
	})
	return page, err
}

// Descriptor is the catalogue entry.
func (h ListWhiteboardTemplates) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListWhiteboardTemplatesName, Permission: service.PermissionRead,
		JudgedAtWorkspace: "a workspace's templates are its own; a template belongs to no hub.",
		Summary: "Reads the templates the workspace keeps for its boards, by name, without their objects. " +
			"Any member of the workspace reads them; at most 200 exist.",
		SideEffects: "None. Reads only.",
		TokenScope:  boardsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{Name: "cursor", Kind: usecase.KindString, Description: "The opaque cursor of the previous page."},
			{Name: "size", Kind: usecase.KindInt, Description: "How many templates to return. Clamped to the contract's maximum."},
		},
		Audit: usecase.AuditDeclaration{Action: TemplateReadAction, TargetType: templateTarget, Severity: audit.SeverityInfo},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			page, err := h.Execute(ctx, actor, in.String("cursor"), in.Int("size"))
			if err != nil {
				return nil, err
			}
			data := make([]usecase.Output, 0, len(page.Templates))
			for _, row := range page.Templates {
				data = append(data, TemplateOutput(row.Template, row.Elements, false))
			}
			next := any(nil)
			if page.Info.NextCursor != "" {
				next = page.Info.NextCursor
			}
			info := map[string]any{"next_cursor": next, "has_more": page.Info.HasMore}
			if page.Info.Total != nil {
				info["total"] = *page.Info.Total
			}
			return usecase.Output{"data": data, "page": info}, nil
		}),
	})
}

// ReadWhiteboardTemplate reads one template with its objects.
type ReadWhiteboardTemplate struct{ Templates Templates }

// Execute reads the template.
func (h ReadWhiteboardTemplate) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID) (domain.Template, error) {
	if err := h.Templates.authorizeMember(ctx, actor, id); err != nil {
		return domain.Template{}, err
	}
	return h.Templates.read(ctx, actor, id)
}

func (t Templates) read(ctx context.Context, actor appshared.ActorContext, id shared.ID) (domain.Template, error) {
	var template domain.Template
	err := t.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		template, err = t.Studio.Templates.Find(ctx, id)
		return err
	})
	return template, err
}

// Descriptor is the catalogue entry.
func (h ReadWhiteboardTemplate) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ReadWhiteboardTemplateName, Permission: service.PermissionRead,
		JudgedAtWorkspace: "a workspace's templates are its own; a template belongs to no hub.",
		Summary:           "Reads one of the workspace's whiteboard templates with its objects. Any member of the workspace reads it.",
		SideEffects:       "None. Reads only.",
		TokenScope:        boardsRead,
		ReadOnly:          true,
		Input:             []usecase.Field{templateIDField},
		Audit:             usecase.AuditDeclaration{Action: TemplateReadAction, TargetType: templateTarget, Severity: audit.SeverityInfo},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("whiteboard_template_id")
			if err != nil {
				return nil, err
			}
			template, err := h.Execute(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			return TemplateOutput(template, len(template.Scene.Elements), true), nil
		}),
	})
}

// CreateWhiteboardTemplateCommand is the input, typed: a board (and one of its frames), or objects.
type CreateWhiteboardTemplateCommand struct {
	Name        string
	Description string
	BoardID     shared.ID
	Frame       string
	Scene       *domain.Scene
}

// CreateWhiteboardTemplate keeps a board's, a frame's or given objects as a template of the
// workspace, with the pictures they draw and copies of the office files (UC-CNV-12 check 1).
type CreateWhiteboardTemplate struct{ Templates Templates }

// Execute keeps the template.
func (h CreateWhiteboardTemplate) Execute(ctx context.Context, actor appshared.ActorContext, cmd CreateWhiteboardTemplateCommand) (domain.Template, error) {
	t := h.Templates
	if err := t.authorizeShape(ctx, actor, TemplateCreatedAction, ""); err != nil {
		return domain.Template{}, err
	}
	if cmd.BoardID.IsZero() == (cmd.Scene == nil) || (cmd.Frame != "" && cmd.BoardID.IsZero()) {
		return domain.Template{}, shared.ErrValidation.WithDetail("whiteboards.template_source_missing").
			WithFields(shared.FieldError{Path: "/", Code: "whiteboards.template_source_missing"})
	}
	scene, files, err := h.source(ctx, actor, cmd)
	if err != nil {
		return domain.Template{}, err
	}
	if _, err := t.Studio.checkSize(&scene); err != nil {
		return domain.Template{}, err
	}
	template, err := domain.NewTemplate(domain.NewTemplateInput{
		ID: t.Studio.IDs.NewID(), TenantID: actor.TenantID, Name: cmd.Name, Description: cmd.Description,
		Scene: scene, CreatedBy: actor.AccountID, Now: t.Studio.Clock.Now(), Text: t.Studio.Text,
	})
	if err != nil {
		return domain.Template{}, err
	}
	// The limit is asked before the office files are copied, and again where the template is written.
	if err := t.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), t.room); err != nil {
		return domain.Template{}, err
	}
	// Its office files are its own copies; its pictures are shared (specification §7.1).
	if template.Scene, files, err = t.Studio.copyOffice(ctx, actor, template.Scene, files); err != nil {
		return domain.Template{}, err
	}
	err = t.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := t.room(ctx); err != nil {
			return err
		}
		if err := t.Studio.Templates.Insert(ctx, template); err != nil {
			return err
		}
		for _, file := range files {
			if err := t.Studio.Templates.AttachMedia(ctx, template.ID, file); err != nil {
				return err
			}
		}
		if err := t.Studio.claimAll(ctx, "", template.Scene, files); err != nil {
			return err
		}
		return t.recordTemplate(ctx, actor, TemplateCreatedAction, template,
			audit.Change{Field: domain.FieldTemplateName, Classification: audit.Sensitive, To: template.Name},
			audit.Change{Field: "elements", Classification: audit.Open, To: len(template.Scene.Elements)})
	})
	return template, err
}

// room refuses a template past the workspace's limit.
func (t Templates) room(ctx context.Context) error {
	count, err := t.Studio.Templates.Count(ctx)
	if err != nil {
		return err
	}
	if count >= domain.MaxTemplates {
		return shared.ErrConflict.WithDetail("whiteboards.templates_full").
			WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxTemplates)})
	}
	return nil
}

// source answers the objects the template keeps and the files it places: a board's or one frame's
// with the board's placements they draw, or objects given whose every file the caller may place.
// Every member reads a template, so what private mode covers for the caller is left out and no
// cover is kept (Scene.Uncovered; specification §7.1).
func (h CreateWhiteboardTemplate) source(ctx context.Context, actor appshared.ActorContext, cmd CreateWhiteboardTemplateCommand) (domain.Scene, []shared.ID, error) {
	studio := h.Templates.Studio
	if cmd.Scene != nil {
		given, _ := cmd.Scene.Uncovered(actor.AccountID)
		files, err := h.placeable(ctx, actor, given.Media())
		return given, files, err
	}
	board, err := studio.readable(ctx, actor, cmd.BoardID, BoardReadAction)
	if err != nil {
		return domain.Scene{}, nil, err
	}
	scene := board.Scene
	if cmd.Frame != "" {
		frame, found := scene.Frame(cmd.Frame)
		if !found {
			return domain.Scene{}, nil, shared.ErrNotFound.WithDetail("whiteboards.frame_not_found")
		}
		scene = scene.Within(frame)
	}
	scene, _ = scene.Uncovered(actor.AccountID)
	var placed []shared.ID
	err = studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		placed, err = studio.Boards.PlacedMedia(ctx, board.ID)
		return err
	})
	if err != nil {
		return domain.Scene{}, nil, err
	}
	var files []shared.ID
	for _, id := range scene.Media() {
		if slices.Contains(placed, id) {
			files = append(files, id)
		}
	}
	return scene, files, nil
}

// placeable answers the files given objects draw, each one the caller may place: their own
// confirmed upload, one a board they may read holds, or one a template holds. Any other is not
// found, as GetMedia answers it (T-04).
func (h CreateWhiteboardTemplate) placeable(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) ([]shared.ID, error) {
	studio := h.Templates.Studio
	if len(ids) == 0 {
		return nil, nil
	}
	notFound := shared.ErrNotFound.WithDetail("whiteboards.media_not_found")
	if studio.Media == nil {
		return nil, notFound
	}
	for _, id := range ids {
		may, err := studio.mayPlace(ctx, actor, id)
		if err != nil {
			return nil, err
		}
		if !may {
			return nil, notFound
		}
	}
	return ids, nil
}

// mayPlace answers whether the actor may place a media object on a board or a template: a ready,
// living upload staged as an attachment that is their own, that a living template of the workspace
// holds, or that a board they may read holds.
func (s Studio) mayPlace(ctx context.Context, actor appshared.ActorContext, id shared.ID) (bool, error) {
	var object media.Object
	var heldByTemplate bool
	var hubs []shared.ID
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if object, err = s.Media.Find(ctx, id); err != nil {
			return err
		}
		if object.CreatedBy == actor.AccountID {
			return nil
		}
		if heldByTemplate, err = s.Media.HeldByWhiteboardTemplate(ctx, id); err != nil || heldByTemplate {
			return err
		}
		hubs, err = s.Media.ReferencingBoards(ctx, id)
		return err
	})
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return false, nil
		}
		return false, err
	}
	if object.Status != media.StatusReady || object.DeletedAt != nil || object.Attachable(media.UsageAttachment) != nil {
		return false, nil
	}
	if object.CreatedBy == actor.AccountID || heldByTemplate {
		return true, nil
	}
	readable, err := s.readableHubs(ctx, actor, hubs)
	if err != nil {
		return false, err
	}
	for _, may := range readable {
		if may {
			return true, nil
		}
	}
	return false, nil
}

// Descriptor is the catalogue entry.
func (h CreateWhiteboardTemplate) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: CreateWhiteboardTemplateName, Permission: service.PermissionStructure,
		Summary: "Keeps objects under a name as a template of the workspace for everyone who makes a board: a " +
			"board's (whiteboard_id), one frame of it (frame too), or objects given (elements). Pictures the objects " +
			"draw are kept with it, and each office file as a copy of its own, which nobody edits. A note, shape or text private mode covers for another person than " +
			"the caller is left out with the connectors tied to it; the caller's own go along with their words, and " +
			"no object keeps covered_by. Needs the right to change the workspace's shape, and READ on the " +
			"board's hub where a board is named. At most 200 templates; a name is used once.",
		SideEffects: "Writes the template, places its pictures on it, stores a copy of each office file, which counts " +
			"against the workspace's storage, and writes an audit entry.",
		TokenScope: templatesWrite,
		Input: []usecase.Field{
			{Name: "name", Kind: usecase.KindString, Required: true, Description: "The template's name, one line of at most 120 characters."},
			{Name: "description", Kind: usecase.KindString, Description: "What it is for, at most 500 characters."},
			{Name: "whiteboard_id", Kind: usecase.KindID, Description: "The board whose objects are kept. Exactly one of whiteboard_id and elements."},
			{Name: "frame", Kind: usecase.KindString, Description: "With whiteboard_id: one frame's objects only."},
			elementsField,
			sceneVersionField,
		},
		Audit: usecase.AuditDeclaration{Action: TemplateCreatedAction, TargetType: templateTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			board, err := in.ID("whiteboard_id")
			if err != nil {
				return nil, err
			}
			if _, err := sceneVersionOf(in); err != nil {
				return nil, err
			}
			scene, err := h.Templates.Studio.sceneOf(in)
			if err != nil {
				return nil, err
			}
			template, err := h.Execute(ctx, actor, CreateWhiteboardTemplateCommand{
				Name: in.String("name"), Description: in.String("description"), BoardID: board,
				Frame: in.String("frame"), Scene: scene,
			})
			if err != nil {
				return nil, err
			}
			return TemplateOutput(template, len(template.Scene.Elements), true), nil
		}),
	})
}

// ChangeWhiteboardTemplateCommand is the input, typed.
type ChangeWhiteboardTemplateCommand struct {
	ID     shared.ID
	Change domain.TemplateChange
	// ExpectedVersion is the version the caller read, from If-Match; zero accepts what is there.
	ExpectedVersion int
}

// ChangeWhiteboardTemplate renames a template or changes its description; its objects are not
// edited in place (UC-CNV-12, "Where it ends").
type ChangeWhiteboardTemplate struct{ Templates Templates }

// Execute changes the template.
func (h ChangeWhiteboardTemplate) Execute(ctx context.Context, actor appshared.ActorContext, cmd ChangeWhiteboardTemplateCommand) (domain.Template, error) {
	t := h.Templates
	if err := t.authorizeShape(ctx, actor, TemplateChangedAction, cmd.ID); err != nil {
		return domain.Template{}, err
	}
	var changed domain.Template
	err := t.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		stored, err := t.Studio.Templates.FindForUpdate(ctx, cmd.ID)
		if err != nil {
			return err
		}
		if err := templateVersionHeld(stored, cmd.ExpectedVersion); err != nil {
			return err
		}
		next, fields, err := stored.Changed(cmd.Change, actor.AccountID, t.Studio.Clock.Now(), t.Studio.Text)
		if err != nil {
			return err
		}
		if len(fields) == 0 {
			changed = stored
			return nil
		}
		if err := t.Studio.Templates.Update(ctx, next, stored.Version); err != nil {
			return err
		}
		next.Version = stored.Version + 1
		changed = next
		changes := make([]audit.Change, 0, len(fields))
		for _, field := range fields {
			to := next.Name
			if field == domain.FieldTemplateDescription {
				to = next.Description
			}
			changes = append(changes, audit.Change{Field: field, Classification: audit.Sensitive, To: to})
		}
		return t.recordTemplate(ctx, actor, TemplateChangedAction, next, changes...)
	})
	return changed, err
}

// templateVersionHeld refuses a write at a version the caller did not read.
func templateVersionHeld(template domain.Template, expected int) error {
	if expected == 0 || expected == template.Version {
		return nil
	}
	return shared.ErrVersionConflict.WithDetail("whiteboards.template_version_conflict")
}

// Descriptor is the catalogue entry.
func (h ChangeWhiteboardTemplate) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ChangeWhiteboardTemplateName, Permission: service.PermissionStructure,
		JudgedAtWorkspace: "a workspace's templates are its own; a template belongs to no hub.",
		Summary: "Renames one of the workspace's whiteboard templates or changes its description; its objects are " +
			"changed by keeping a new template. Needs the right to change the workspace's shape.",
		SideEffects: "Writes the changed fields and an audit entry.",
		TokenScope:  templatesWrite,
		Input: []usecase.Field{
			templateIDField,
			{Name: "name", Kind: usecase.KindString, Description: "The new name, one line of at most 120 characters."},
			{Name: "description", Kind: usecase.KindString, Description: "The new description, at most 500 characters."},
			{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read (If-Match). Omitted accepts what is there."},
		},
		Audit: usecase.AuditDeclaration{Action: TemplateChangedAction, TargetType: templateTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("whiteboard_template_id")
			if err != nil {
				return nil, err
			}
			change := domain.TemplateChange{Name: in.OptionalString("name"), Description: in.OptionalString("description")}
			template, err := h.Execute(ctx, actor, ChangeWhiteboardTemplateCommand{ID: id, Change: change, ExpectedVersion: in.Int("expected_version")})
			if err != nil {
				return nil, err
			}
			return TemplateOutput(template, len(template.Scene.Elements), false), nil
		}),
	})
}

// RemoveWhiteboardTemplate removes a template at once, as an entry template is removed: no trash;
// the board it was made from and the boards made from it keep everything (UC-CNV-12 check 4).
type RemoveWhiteboardTemplate struct{ Templates Templates }

// whiteboardTemplateTable is the template's table, in the words the journal and the tombstone use.
const whiteboardTemplateTable = "whiteboard_template"

// Execute removes the template: with its journal entry and tombstone, or, while a legal hold covers
// the workspace, only marked deleted for the retention pass to remove once the hold ends
// (data-retention.md §4, UC-CNV-12 check 8).
func (h RemoveWhiteboardTemplate) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, expected int) error {
	t := h.Templates
	if err := t.authorizeShape(ctx, actor, TemplateRemovedAction, id); err != nil {
		return err
	}
	return t.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		stored, err := t.Studio.Templates.FindForUpdate(ctx, id)
		if err != nil {
			return err
		}
		if err := templateVersionHeld(stored, expected); err != nil {
			return err
		}
		now := t.Studio.Clock.Now()
		held, err := t.underHold(ctx)
		if err != nil {
			return err
		}
		if held {
			err = t.Studio.Templates.SetDeleted(ctx, stored.ID, now, stored.Version)
		} else if err = t.Studio.Templates.Remove(ctx, stored.ID, stored.Version); err == nil && t.Removals != nil {
			err = t.Removals.Record(ctx, []lifecycle.Removal{{
				Entity: whiteboardTemplateTable, EntityID: stored.ID, Reason: lifecycle.DeletedByUser,
			}}, now, now.Add(t.TombstoneWindow))
		}
		if err != nil {
			return err
		}
		return t.recordTemplate(ctx, actor, TemplateRemovedAction, stored)
	})
}

// underHold answers whether a legal hold covers the template: it belongs to the workspace, so only
// a hold on the workspace does.
func (t Templates) underHold(ctx context.Context) (bool, error) {
	if t.Holds == nil {
		return false, nil
	}
	holds, err := t.Holds.Active(ctx)
	if err != nil || len(holds) == 0 {
		return false, err
	}
	_, covered := holds.Blocking(lifecycle.TemplateTarget("", ""))
	return covered, nil
}

// Descriptor is the catalogue entry.
func (h RemoveWhiteboardTemplate) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: RemoveWhiteboardTemplateName, Permission: service.PermissionStructure,
		JudgedAtWorkspace: "a workspace's templates are its own; a template belongs to no hub.",
		Summary: "Removes one of the workspace's whiteboard templates at once; there is no trash. The board it was " +
			"made from and the boards made from it keep their objects and files. Under a legal hold on the workspace " +
			"it is kept, unreadable, until the hold ends. Needs the right to change the workspace's shape.",
		SideEffects: "Removes the template and its placements, journals the removal and writes an audit entry.",
		TokenScope:  templatesWrite,
		Input: []usecase.Field{
			templateIDField,
			{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read (If-Match). Omitted accepts what is there."},
		},
		Audit: usecase.AuditDeclaration{Action: TemplateRemovedAction, TargetType: templateTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("whiteboard_template_id")
			if err != nil {
				return nil, err
			}
			return nil, h.Execute(ctx, actor, id, in.Int("expected_version"))
		}),
	})
}

// authorizeTemplateUse asks that whoever makes a board from a template is a member of the
// workspace, as reading it asks.
func (s Studio) authorizeTemplateUse(ctx context.Context, actor appshared.ActorContext, id shared.ID) error {
	return s.Authorizer.Authorize(ctx, actor, access.Request{
		AnyMember: true, Action: TemplateReadAction, TokenScope: boardsRead, TargetType: templateTarget, TargetID: id,
	})
}

// template reads a living template and its files inside the caller's transaction.
func (s Studio) template(ctx context.Context, id shared.ID) (domain.Template, []shared.ID, error) {
	if s.Templates == nil {
		return domain.Template{}, nil, shared.ErrNotFound.WithDetail("whiteboards.template_not_found")
	}
	template, err := s.Templates.Find(ctx, id)
	if err != nil {
		return domain.Template{}, nil, err
	}
	files, err := s.Templates.Media(ctx, id)
	return template, files, err
}

// placeGranted places a template's files on a board made from it: any member may place what a
// template holds, so ownership is not asked. Within the board's 500 files.
func (s Studio) placeGranted(ctx context.Context, actor appshared.ActorContext, board domain.Board, files []shared.ID) error {
	if len(files) == 0 {
		return nil
	}
	held, err := s.Boards.PlacedMedia(ctx, board.ID)
	if err != nil {
		return err
	}
	var placing []shared.ID
	for _, id := range files {
		if !slices.Contains(held, id) {
			placing = append(placing, id)
		}
	}
	if len(placing) == 0 {
		return nil
	}
	if len(held)+len(placing) > domain.MaxFiles {
		return shared.ErrConflict.WithDetail("whiteboards.media_full").
			WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxFiles)})
	}
	if err := s.placeFiles(ctx, board.ID, board.Scene, placing); err != nil {
		return err
	}
	return s.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: s.Clock.Now(), Action: BoardMediaPlacedAction,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: boardTarget, TargetID: board.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(audit.Change{Field: "placed", Classification: audit.Open, To: len(placing)}),
	})
}
