// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"slices"
	"strconv"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// AttachWhiteboardMediaName is the use case's name (UC-CNV-08).
const AttachWhiteboardMediaName = "AttachWhiteboardMedia"

// BoardMediaPlacedAction is the audit code of a file placed on a board.
const BoardMediaPlacedAction audit.Action = "whiteboard.media_placed"

// MediaObjects reads the uploads a board's files are.
type MediaObjects interface {
	Find(ctx context.Context, id shared.ID) (media.Object, error)
	// FindMany answers the objects of these identifiers the workspace holds, leaving out the rest.
	FindMany(ctx context.Context, ids []shared.ID) ([]media.Object, error)
	// ReferencingBoards answers the hubs of the boards that already hold an object.
	ReferencingBoards(ctx context.Context, mediaID shared.ID) ([]shared.ID, error)
	// HeldByWhiteboardTemplate answers whether a living template of the workspace holds an object,
	// which any member may then place (UC-CNV-12 check 2).
	HeldByWhiteboardTemplate(ctx context.Context, mediaID shared.ID) (bool, error)
	// Claim counts a placement in its transaction and refuses an object marked for deletion
	// (UC-MED-03).
	Claim(ctx context.Context, id shared.ID) error
}

// placeFile puts a file on a board and claims it in the caller's transaction, so the board's
// holding and its count commit together. Every caller places only what the board does not hold;
// a placement two saves race on is counted twice until the next recount, the safe direction.
func (s Studio) placeFile(ctx context.Context, boardID, mediaID shared.ID) error {
	if err := s.Boards.AttachMedia(ctx, boardID, mediaID); err != nil {
		return err
	}
	if s.Media == nil {
		return nil
	}
	return mediarepo.ClaimPlaced(ctx, s.Media, mediaID, boardHolder(boardID), nil)
}

// boardHolder names a board as the place a file is put (UC-MED-06).
func boardHolder(boardID shared.ID) string { return "whiteboard:" + boardID.String() }

// placeFiles puts the files the scene names on a board and claims them in ascending id order
// (mediarepo.ClaimInOrder), so two saves, or a save and the recount, never deadlock on them.
func (s Studio) placeFiles(ctx context.Context, boardID shared.ID, scene domain.Scene, ids []shared.ID) error {
	for _, id := range ids {
		if err := s.Boards.AttachMedia(ctx, boardID, id); err != nil {
			return err
		}
	}
	return s.claimAll(ctx, boardHolder(boardID), scene, ids)
}

// claimAll counts several placements at holder - none for a template - in ascending id order; a
// file marked for deletion is refused, named by the first element of the scene that draws it.
func (s Studio) claimAll(ctx context.Context, holder string, scene domain.Scene, ids []shared.ID) error {
	if s.Media == nil {
		return nil
	}
	return mediarepo.ClaimAllPlaced(ctx, s.Media, ids, holder, func(id shared.ID) string {
		for i, element := range scene.Elements {
			if element.Media == id {
				return "/elements/" + strconv.Itoa(i) + "/media_id"
			}
		}
		return "/elements"
	})
}

// AttachWhiteboardMedia places a confirmed upload on a board, so that its pictures and files draw
// it and every reader of the board reads it (UC-CNV-08).
//
// Placing is what grants reading, so it is judged here and not by the scene: the object is one
// the writer uploaded, one a board they may read already holds - a picture copied from one
// board to another - or one a template of the workspace holds (UC-CNV-12 check 2). Anything else
// is not found, as GetMedia answers it (T-04). An office file a template keeps is placed as the
// board's own copy, as on a board made from the template (specification §7.1), and so is one
// somebody else uploaded where the placer may change none of the places that hold it: an edit
// rewrites the file in place, and the board's writers would edit a file they may only read
// (UC-CNV-08 check 2).
type AttachWhiteboardMedia struct{ Studio Studio }

// Execute places the object and answers the one the board holds: the object, or its copy.
func (h AttachWhiteboardMedia) Execute(ctx context.Context, actor appshared.ActorContext, boardID, mediaID shared.ID) (shared.ID, error) {
	if h.Studio.Media == nil {
		return "", shared.ErrNotFound.WithDetail("whiteboards.media_not_found")
	}
	if err := actor.RequireScope(boardsWrite); err != nil {
		return "", err
	}
	board, err := h.Studio.placeOf(ctx, actor, boardID, false)
	if err != nil {
		return "", err
	}
	if err := h.Studio.authorizeWrite(ctx, actor, board.HubID, board.ID, BoardMediaPlacedAction); err != nil {
		return "", err
	}
	var object media.Object
	var holders []shared.ID
	var heldByTemplate bool
	err = h.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if object, err = h.Studio.Media.Find(ctx, mediaID); err != nil {
			return err
		}
		if heldByTemplate, err = h.Studio.Media.HeldByWhiteboardTemplate(ctx, mediaID); err != nil || heldByTemplate {
			return err
		}
		holders, err = h.Studio.Media.ReferencingBoards(ctx, mediaID)
		return err
	})
	if errors.Is(err, shared.ErrNotFound) || (err == nil && (object.Status != media.StatusReady || object.DeletedAt != nil)) {
		return "", shared.ErrNotFound.WithDetail("whiteboards.media_not_found")
	}
	if err != nil {
		return "", err
	}
	if object.CreatedBy != actor.AccountID && !heldByTemplate {
		mayRead, err := h.anyReadable(ctx, actor, holders)
		if err != nil {
			return "", err
		}
		if !mayRead {
			return "", shared.ErrNotFound.WithDetail("whiteboards.media_not_found")
		}
	}
	// An avatar or an import is not a board's to show, and an erasure would keep it once placed.
	if err := object.Attachable(media.UsageAttachment); err != nil {
		return "", err
	}
	placing := mediaID
	copied, err := h.copies(ctx, actor, object, heldByTemplate)
	if err != nil {
		return "", err
	}
	if copied {
		_, files, err := h.Studio.copyOffice(ctx, actor, domain.Scene{}, []shared.ID{mediaID})
		if err != nil {
			return "", err
		}
		// A file not copied - no longer ready - is not put as itself in the copy's place.
		if files[0] == mediaID && h.Studio.Copier != nil {
			return "", media.NotReady()
		}
		placing = files[0]
	}
	return placing, h.Studio.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if _, err := h.Studio.find(ctx, board.ID, true, false); err != nil {
			return err
		}
		// The board holds it already: a retry, answered as the first placing was, full board or not.
		held, err := h.Studio.Boards.HoldsMedia(ctx, board.ID, placing)
		if err != nil || held {
			return err
		}
		count, err := h.Studio.Boards.CountMedia(ctx, board.ID)
		if err != nil {
			return err
		}
		if count >= domain.MaxFiles {
			return shared.ErrConflict.WithDetail("whiteboards.media_full").
				WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxFiles)})
		}
		if err := h.Studio.placeFile(ctx, board.ID, placing); err != nil {
			return err
		}
		return h.Studio.record(ctx, actor, BoardMediaPlacedAction, board, nil)
	})
}

// copies answers whether the board gets its own copy of an office file: one a template keeps -
// every member reads a template, and the template's own file on a board its writers edit would carry
// one hub's edit to every board it is put on -, and one somebody else uploaded whose places the
// placer may change none of. Pictures and other files stay shared.
func (h AttachWhiteboardMedia) copies(
	ctx context.Context, actor appshared.ActorContext, object media.Object, heldByTemplate bool,
) (bool, error) {
	if !media.IsOfficeFile(object.ContentType, object.FileName) {
		return false, nil
	}
	if heldByTemplate {
		return true, nil
	}
	if object.CreatedBy == actor.AccountID {
		return false, nil
	}
	if h.Studio.Writers == nil {
		return true, nil
	}
	writes, err := h.Studio.Writers.WritesAHolder(ctx, actor, object.ID)
	return !writes, err
}

func (h AttachWhiteboardMedia) anyReadable(ctx context.Context, actor appshared.ActorContext, hubs []shared.ID) (bool, error) {
	readable, err := h.Studio.readableHubs(ctx, actor, hubs)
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
func (h AttachWhiteboardMedia) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: AttachWhiteboardMediaName, Permission: service.PermissionWriteItems,
		Summary: "Places a confirmed upload on a whiteboard, so that its pictures and file objects draw it and " +
			"every reader of the board may read it: one the caller uploaded, one a board they may read holds, or one " +
			"a template of the workspace holds. An office file a template keeps, or one the caller may change at no " +
			"place that holds it, is placed as the board's own copy, which placed_media_id names.",
		SideEffects: "Writes the placement and an audit entry; for an office file it places as a copy, stores the " +
			"copy, which counts against the workspace's storage.",
		TokenScope: boardsWrite,
		Input: []usecase.Field{
			{Name: "whiteboard_id", Kind: usecase.KindID, Required: true, Description: "The board."},
			{Name: "media_id", Kind: usecase.KindID, Required: true, Description: "A confirmed upload."},
		},
		Audit: usecase.AuditDeclaration{Action: BoardMediaPlacedAction, TargetType: boardTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			board, err := in.ID("whiteboard_id")
			if err != nil {
				return nil, err
			}
			object, err := in.ID("media_id")
			if err != nil {
				return nil, err
			}
			placed, err := h.Execute(ctx, actor, board, object)
			if err != nil {
				return nil, err
			}
			return usecase.Output{"media_id": object.String(), "placed_media_id": placed.String()}, nil
		}),
	})
}

// placeNamed places the files a saved scene names that the board does not hold yet, where they
// are the saver's own confirmed uploads staged as attachments (S-18). Every other one is answered, not refused: with one
// saver, the person who put a picture is often not the one who saves, and their client places it
// itself. It runs in the save's transaction, after the board's row is written or locked.
func (s Studio) placeNamed(ctx context.Context, actor appshared.ActorContext, board domain.Board, scene domain.Scene) ([]shared.ID, error) {
	named := scene.Media()
	if len(named) == 0 || s.Media == nil {
		return nil, nil
	}
	held, err := s.Boards.PlacedMedia(ctx, board.ID)
	if err != nil {
		return nil, err
	}
	missing := make([]shared.ID, 0, len(named))
	for _, id := range named {
		if !slices.Contains(held, id) {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return nil, nil
	}
	objects, err := s.Media.FindMany(ctx, missing)
	if err != nil {
		return nil, err
	}
	own := map[shared.ID]bool{}
	for _, object := range objects {
		if object.CreatedBy == actor.AccountID && object.Status == media.StatusReady && object.Attachable(media.UsageAttachment) == nil {
			own[object.ID] = true
		}
	}
	var unplaced, placing []shared.ID
	for _, id := range missing {
		if own[id] {
			placing = append(placing, id)
		} else {
			unplaced = append(unplaced, id)
		}
	}
	if len(placing) == 0 {
		return unplaced, nil
	}
	if len(held)+len(placing) > domain.MaxFiles {
		return nil, shared.ErrConflict.WithDetail("whiteboards.media_full").
			WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxFiles)})
	}
	if err := s.placeFiles(ctx, board.ID, scene, placing); err != nil {
		return nil, err
	}
	return unplaced, s.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: s.Clock.Now(), Action: BoardMediaPlacedAction,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: boardTarget, TargetID: board.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(audit.Change{Field: "placed", Classification: audit.Open, To: len(placing)}),
	})
}

// unplacedOutput names the files a save could not place, only when there are any.
func unplacedOutput(out usecase.Output, unplaced []shared.ID) usecase.Output {
	if len(unplaced) > 0 {
		ids := make([]string, len(unplaced))
		for i, id := range unplaced {
			ids[i] = id.String()
		}
		out["unplaced_media"] = ids
	}
	return out
}
