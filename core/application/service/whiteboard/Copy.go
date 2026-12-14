// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"slices"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	CopyWhiteboardName = "CopyWhiteboard"

	// BoardCopiedAction records a board drawn as another's copy; its source is named in the entry.
	BoardCopiedAction audit.Action = "whiteboard.copied"
)

// CopyWhiteboardCommand is the input, typed.
type CopyWhiteboardCommand struct {
	ID shared.ID
	// TargetHubID is the hub the copy goes to; zero keeps the board's.
	TargetHubID shared.ID
	// Title is the copy's; empty keeps the board's.
	Title string
}

// CopyWhiteboard draws a new board from another one the caller reads (contract §8).
type CopyWhiteboard struct{ Studio Studio }

// Execute copies the board. In its own hub the copy stands right after it, under the same page; in
// another hub at the end of the top, since the board's page is not there.
func (h CopyWhiteboard) Execute(ctx context.Context, actor appshared.ActorContext, cmd CopyWhiteboardCommand) (domain.Board, error) {
	source, err := h.Studio.readable(ctx, actor, cmd.ID, BoardReadAction)
	if err != nil {
		return domain.Board{}, err
	}
	target, parent, after := source.HubID, source.ParentPageID, source.ID
	if !cmd.TargetHubID.IsZero() && cmd.TargetHubID != source.HubID {
		target, parent, after = cmd.TargetHubID, "", ""
		// The gate judged the board's hub; the target is judged here, as a create there would be.
		if h.Studio.Products == nil {
			return domain.Board{}, module.OptionRefusal(module.OptionRef{Module: module.Whiteboard}, module.OffCode)
		}
		if err := h.Studio.Products.RequireOption(ctx, actor, target, "", module.OptionRef{Module: module.Whiteboard}); err != nil {
			return domain.Board{}, err
		}
	}
	if err := h.Studio.authorizeWrite(ctx, actor, target, target, BoardCopiedAction); err != nil {
		return domain.Board{}, err
	}
	title := source.Title
	if cmd.Title != "" {
		title = cmd.Title
	}
	// A copy hands the objects beyond the board's readers: what private mode covers for the copier
	// stays behind (known-traps.md).
	scene, _ := domain.Scene{Elements: slices.Clone(source.Scene.Elements)}.Uncovered(actor.AccountID)
	// The files the copy draws come along where the board holds them, which is what placing one asks
	// (AttachWhiteboardMedia); an office file is copied, so an edit of the copy's reaches no other
	// board (specification §7.1).
	var files []shared.ID
	err = h.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for _, object := range scene.Media() {
			held, err := h.Studio.Boards.HoldsMedia(ctx, source.ID, object)
			if err != nil {
				return err
			}
			if held {
				files = append(files, object)
			}
		}
		return nil
	})
	if err != nil {
		return domain.Board{}, err
	}
	if scene, files, err = h.Studio.copyOffice(ctx, actor, scene, files); err != nil {
		return domain.Board{}, err
	}
	var board domain.Board
	err = h.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.Studio.hub(ctx, target); err != nil {
			return err
		}
		if err := h.Studio.room(ctx, target); err != nil {
			return err
		}
		var err error
		board, err = domain.NewBoard(domain.NewBoardInput{
			ID: h.Studio.IDs.NewID(), TenantID: actor.TenantID, HubID: target, Title: title, Scene: scene,
			CreatedBy: actor.AccountID, Now: h.Studio.Clock.Now(), Text: h.Studio.Text,
		})
		if err != nil {
			return err
		}
		key, err := h.Studio.keyAt(ctx, target, parent, board.ID, after, true)
		if err != nil {
			return err
		}
		board.ParentPageID, board.OrderKey, board.Background = parent, key, source.Background
		board.BackgroundColor = source.BackgroundColor
		if err := h.Studio.Boards.Insert(ctx, board); err != nil {
			return err
		}
		for _, object := range files {
			if err := h.Studio.Boards.AttachMedia(ctx, board.ID, object); err != nil {
				return err
			}
		}
		if len(board.Scene.Elements) > 0 {
			if err := h.Studio.snapshot(ctx, board, actor.AccountID); err != nil {
				return err
			}
		}
		if err := h.Studio.announce(ctx, actor, board); err != nil {
			return err
		}
		return h.Studio.recordWith(ctx, actor, BoardCopiedAction, board, []string{domain.FieldTitle, domain.FieldScene},
			audit.Change{Field: "source", Classification: audit.Open, To: source.ID.String()})
	})
	return board, err
}

// Descriptor is the catalogue entry.
func (h CopyWhiteboard) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: CopyWhiteboardName, Permission: service.PermissionWriteItems,
		Summary: "Draws a new board with a board's objects and the files they draw, in its hub right after it " +
			"or at the end of another hub's top; its versions and comments do not come along. Needs READ " +
			"on the board and WRITE_ITEMS at the hub the copy goes to, where Whiteboard is in use.",
		SideEffects: "Writes the board and an audit entry.",
		TokenScope:  boardsWrite,
		Input: []usecase.Field{
			{Name: "whiteboard_id", Kind: usecase.KindID, Required: true, Description: "The board to copy."},
			{Name: "target_hub_id", Kind: usecase.KindID, Description: "The hub the copy goes to; the board's without."},
			{Name: "title", Kind: usecase.KindString, Description: "The copy's title; the board's without."},
		},
		Audit: usecase.AuditDeclaration{Action: BoardCopiedAction, TargetType: boardTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("whiteboard_id")
			if err != nil {
				return nil, err
			}
			target, err := in.ID("target_hub_id")
			if err != nil {
				return nil, err
			}
			board, err := h.Execute(ctx, actor, CopyWhiteboardCommand{ID: id, TargetHubID: target, Title: in.String("title")})
			if err != nil {
				return nil, err
			}
			out := BoardOutput(board, len(board.Scene.Elements), true)
			out["writable"] = true
			return out, nil
		}),
	})
}
