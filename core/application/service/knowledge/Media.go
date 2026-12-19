// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"errors"
	"slices"
	"strconv"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

// AttachPageMediaName is the use case's name (UC-DOC-14).
const AttachPageMediaName = "AttachPageMedia"

// PageMediaAttachedAction is the audit code of a file a page came to hold.
const PageMediaAttachedAction audit.Action = "page.media_attached"

// MaxMediaPerPage bounds a page's files; the bytes are bounded by the workspace's storage ceiling
// at the upload (multi-tenancy.md §4).
const MaxMediaPerPage = 500

// MediaObjects reads the uploads a page's pictures and files are.
type MediaObjects interface {
	Find(ctx context.Context, id shared.ID) (media.Object, error)
	// ReferencingPages answers the live pages that already hold an object.
	ReferencingPages(ctx context.Context, mediaID shared.ID) ([]shared.ID, error)
	// Claim counts a holding in its transaction and refuses an object marked for deletion
	// (UC-MED-03).
	Claim(ctx context.Context, id shared.ID) error
}

func mediaNotFound() error { return shared.ErrNotFound.WithDetail("pages.media_not_found") }

// AttachPageMedia makes a confirmed upload one of a page's pictures and files, so that the page's
// body draws it and every reader of the page reads it (UC-DOC-14).
//
// Holding is what grants reading, so it is judged here and not by the body: the object is one the
// writer uploaded, or one a page they may read already holds - a picture copied from one page to
// another. Anything else is not found, as GetMedia answers it (T-04).
type AttachPageMedia struct{ Space Space }

// Execute attaches the object.
func (h AttachPageMedia) Execute(ctx context.Context, actor appshared.ActorContext, pageID, mediaID shared.ID) error {
	if h.Space.Media == nil {
		return mediaNotFound()
	}
	if err := actor.RequireScope(pagesWrite); err != nil {
		return err
	}
	page, err := h.Space.placeOf(ctx, actor, pageID)
	if err != nil {
		return err
	}
	if err := h.Space.authorizeWrite(ctx, actor, page.HubID, page.ID, PageMediaAttachedAction, pageTarget); err != nil {
		return err
	}
	var object media.Object
	var holders []shared.ID
	err = h.Space.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if object, err = h.Space.Media.Find(ctx, mediaID); err != nil {
			return err
		}
		holders, err = h.Space.Media.ReferencingPages(ctx, mediaID)
		return err
	})
	if errors.Is(err, shared.ErrNotFound) || (err == nil && (object.Status != media.StatusReady || object.DeletedAt != nil)) {
		return mediaNotFound()
	}
	if err != nil {
		return err
	}
	// The page holds it already: a retry, answered as the first attach was, full page or not.
	if slices.Contains(holders, page.ID) {
		return nil
	}
	if object.CreatedBy != actor.AccountID {
		mayRead, err := h.Space.readsAnyPage(ctx, actor, holders)
		if err != nil {
			return err
		}
		if !mayRead {
			return mediaNotFound()
		}
	}
	now := h.Space.Clock.Now()
	return h.Space.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if _, err := h.Space.find(ctx, page.ID, true); err != nil {
			return err
		}
		count, err := h.Space.Pages.CountMedia(ctx, page.ID)
		if err != nil {
			return err
		}
		if count >= MaxMediaPerPage {
			return shared.ErrConflict.WithDetail("pages.media_full").
				WithParams(map[string]string{"maximum": strconv.Itoa(MaxMediaPerPage)})
		}
		if err := h.Space.Pages.AttachMedia(ctx, page.ID, mediaID); err != nil {
			return err
		}
		if err := mediarepo.ClaimInOrder(ctx, h.Space.Media, []shared.ID{mediaID}, nil); err != nil {
			return err
		}
		return h.Space.record(ctx, actor, PageMediaAttachedAction, pageTarget, page.ID, []audit.Change{
			{Field: "media_id", Classification: audit.Open, To: mediaID.String()},
		}, now)
	})
}

// Descriptor is the catalogue entry.
func (h AttachPageMedia) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: AttachPageMediaName, Permission: service.PermissionWriteItems,
		Summary: "Makes a confirmed upload one of a page's pictures and files, so that the page's body draws it " +
			"and every reader of the page may read it: one the caller uploaded, or one a page they may read holds.",
		SideEffects: "Writes the holding and an audit entry.",
		TokenScope:  pagesWrite,
		Input: []usecase.Field{
			{Name: "page_id", Kind: usecase.KindID, Required: true, Description: "The page."},
			{Name: "media_id", Kind: usecase.KindID, Required: true, Description: "A confirmed upload."},
		},
		Audit: usecase.AuditDeclaration{Action: PageMediaAttachedAction, TargetType: pageTarget, Severity: audit.SeverityInfo, Required: true},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			page, err := in.ID("page_id")
			if err != nil {
				return nil, err
			}
			object, err := in.ID("media_id")
			if err != nil {
				return nil, err
			}
			if err := h.Execute(ctx, actor, page, object); err != nil {
				return nil, err
			}
			return usecase.Output{"media_id": object.String()}, nil
		}),
	}, base)
}

// coverImage answers the file an image cover a change sets names, where it is another than the
// page's own cover names already; zero otherwise.
func coverImage(page domain.Page, change domain.Change) shared.ID {
	if change.Cover == nil || change.Cover.Cover == nil || change.Cover.Cover.Source != domain.CoverImage {
		return ""
	}
	key := change.Cover.Cover.Key
	if page.Cover != nil && page.Cover.Source == domain.CoverImage && page.Cover.Key == key {
		return ""
	}
	id, err := shared.ParseID(key)
	if err != nil {
		return ""
	}
	return id
}

func coverFileNotFound(id shared.ID) error {
	return shared.ErrNotFound.WithDetail("media.not_found").
		WithParams(map[string]string{"media_id": id.String()}).
		WithFields(shared.FieldError{Path: "/cover/key", Code: "media.not_found"})
}

// judgeCoverFile asks of an image cover's file what AttachPageMedia asks of a picture, before the
// write's transaction: a confirmed upload the writer made, or one a page they read holds. Anything
// else, another workspace's file and one marked for deletion included, is not found (UC-MED-03).
func (s Space) judgeCoverFile(ctx context.Context, actor appshared.ActorContext, pageID, mediaID shared.ID) error {
	if s.Media == nil {
		return coverFileNotFound(mediaID)
	}
	var object media.Object
	var holders []shared.ID
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if object, err = s.Media.Find(ctx, mediaID); err != nil {
			return err
		}
		holders, err = s.Media.ReferencingPages(ctx, mediaID)
		return err
	})
	if errors.Is(err, shared.ErrNotFound) || (err == nil && (object.Status != media.StatusReady || object.DeletedAt != nil)) {
		return coverFileNotFound(mediaID)
	}
	if err != nil || slices.Contains(holders, pageID) || object.CreatedBy == actor.AccountID {
		return err
	}
	mayRead, err := s.readsAnyPage(ctx, actor, holders)
	if err != nil {
		return err
	}
	if !mayRead {
		return coverFileNotFound(mediaID)
	}
	return nil
}

// placeCoverFile makes an image cover's file one the page holds and claims it, in the write's
// transaction, as AttachPageMedia does; a file the page holds already is counted. A cleared or
// replaced cover releases nothing: the page keeps holding its pictures until it is removed (UC-DOC-14).
func (s Space) placeCoverFile(ctx context.Context, pageID, mediaID shared.ID) error {
	holders, err := s.Media.ReferencingPages(ctx, mediaID)
	if err != nil || slices.Contains(holders, pageID) {
		return err
	}
	count, err := s.Pages.CountMedia(ctx, pageID)
	if err != nil {
		return err
	}
	if count >= MaxMediaPerPage {
		return shared.ErrConflict.WithDetail("pages.media_full").
			WithParams(map[string]string{"maximum": strconv.Itoa(MaxMediaPerPage)})
	}
	if err := s.Pages.AttachMedia(ctx, pageID, mediaID); err != nil {
		return err
	}
	// Claimed before the write commits; a file marked meanwhile is refused at the cover's key.
	return mediarepo.ClaimInOrder(ctx, s.Media, []shared.ID{mediaID}, func(shared.ID) string { return "/cover/key" })
}

// readsAnyPage answers, without a record, whether the actor reads one of the pages: admitted by
// its restrictions, and shared with them or in a hub they read. A page that is gone reads nothing.
func (s Space) readsAnyPage(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) (bool, error) {
	if len(ids) == 0 || actor.RequireScope(pagesRead) != nil {
		return false, nil
	}
	type admitted struct {
		page   domain.Page
		shared bool
	}
	var pages []admitted
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		readers, err := s.Pages.Readers(ctx, ids)
		if err != nil {
			return err
		}
		for _, id := range ids {
			page, err := s.find(ctx, id, false)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if !readers[id].Admits(actor.AccountID) {
				continue
			}
			byShare, err := s.Pages.SharedWith(ctx, id, actor.AccountID)
			if err != nil {
				return err
			}
			pages = append(pages, admitted{page: page, shared: byShare})
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	var hubs []shared.ID
	for _, each := range pages {
		// A post's pictures and files go with the post: never to a reader it is not for (B-3).
		if err := s.hidePosts(ctx, actor, each.page); errors.Is(err, shared.ErrNotFound) {
			continue
		} else if err != nil {
			return false, err
		}
		if each.shared {
			return true, nil
		}
		if !slices.Contains(hubs, each.page.HubID) {
			hubs = append(hubs, each.page.HubID)
		}
	}
	readable, err := s.readableHubs(ctx, actor, hubs)
	return len(readable) > 0, err
}

// writesAnyPage answers, without a record, whether the actor may write one of the pages: not in
// the trash, admitted by its restrictions, in a hub they write in. A share only reads.
func (s Space) writesAnyPage(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) (bool, error) {
	if len(ids) == 0 || actor.RequireScope(pagesWrite) != nil {
		return false, nil
	}
	var hubs []shared.ID
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		readers, err := s.Pages.Readers(ctx, ids)
		if err != nil {
			return err
		}
		for _, id := range ids {
			page, err := s.find(ctx, id, false)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if readers[id].Admits(actor.AccountID) && !slices.Contains(hubs, page.HubID) {
				hubs = append(hubs, page.HubID)
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	for _, hubID := range hubs {
		if may, err := s.mayWrite(ctx, actor, hubID); err != nil || may {
			return may, err
		}
	}
	return false, nil
}

// PageMediaReach answers the media module whether a reader may read an object some pages hold
// (GetMedia, UC-DOC-14): whoever reads one of the pages reads its pictures and files; and whether
// they may edit it in the document server (UC-MED-06): whoever may write one of the pages.
type PageMediaReach struct{ Space Space }

// WritesAny answers whether the actor may write one of the pages.
func (r PageMediaReach) WritesAny(ctx context.Context, actor appshared.ActorContext, pageIDs []shared.ID) (bool, error) {
	return r.Space.writesAnyPage(ctx, actor, pageIDs)
}

// ReadsAny answers whether the actor reads one of the pages.
func (r PageMediaReach) ReadsAny(ctx context.Context, actor appshared.ActorContext, pageIDs []shared.ID) (bool, error) {
	return r.Space.readsAnyPage(ctx, actor, pageIDs)
}
