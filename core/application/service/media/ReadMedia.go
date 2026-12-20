// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"errors"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/media"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

const (
	GetMediaName = "GetMedia"

	// MediaReadAction is the audit code of an attempted read, declared for the reason
	// ItemReadAction is: an ordinary read writes no entry, a refused one does (audit.md §4).
	MediaReadAction audit.Action = "media.read"

	// DownloadWindow is how long a download target stays usable.
	//
	// Shorter than the upload window, because the two are not the same risk. An upload target
	// admits bytes to an object nothing points at yet; a download target hands out somebody's
	// file, and a client that needs it again asks again - which costs one request and is the
	// whole reason the window can be this short.
	DownloadWindow = 5 * time.Minute
)

// Reader is the slice of the authorisation service this package needs: which of these paths may
// the actor read.
//
// The many-paths form rather than Authorize, because a media object can serve several entries and
// the question is whether *any* of them is readable. Asked one Authorize at a time, an object
// attached to five entries would write four DENIED entries for somebody who was not in the end
// denied anything, which is a trail an auditor cannot read (audit.md §4, access.Permitted).
type Reader interface {
	Permitted(
		ctx context.Context, actor appshared.ActorContext, request access.Request,
		paths [][]identity.Scope,
	) ([]bool, error)
}

// PageReader is the Knowledge context's answer to whether a reader reads one of some pages - a
// page's readers are decided by its hub, its restrictions and its shares, which only that context
// knows.
type PageReader interface {
	ReadsAny(ctx context.Context, actor appshared.ActorContext, pageIDs []shared.ID) (bool, error)
}

// GetMedia reads one media object's record.
//
// Who may read it is not a question about the object - an object is a file, and a file has no
// place in the hierarchy the role matrix resolves along. It is a question about what the object
// serves: whoever may read an entry it covers or is attached to may read the record behind the
// picture they are already looking at. Its uploader may too, which is what makes the three-step
// flow finishable - between the staging and the first attachment the object serves nothing, and
// there would otherwise be a window in which not even the person who staged it can read it back.
//
// A person's picture is the one object that serves no entry: it stands beside their name, and every
// member may read it as they may read the name (data-protection.md §9).
type GetMedia struct {
	Objects    repository.Objects
	Containers workrepo.Containers
	// Pages answers whether a reader reads one of the pages holding an object (UC-DOC-14); nil
	// serves no page's pictures beyond their uploader.
	Pages PageReader
	// CiFiles answers the hubs of the inventory objects holding an object (UC-AST-01); nil holds none.
	CiFiles   CiHolders
	Transfers storage.TransferIssuer
	Reader    Reader
	// Members answers whether the reader is a member of the workspace, who reads a file a template
	// holds (UC-CNV-12); nil reads it for nobody beyond the file's other holders.
	Members    Members
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// Editing answers whether the reader may open the file in the document server; nil answers
	// no (UC-MED-06).
	Editing Editability
}

// Members is the access service's answer for a read of the workspace's own (access.Request.AnyMember),
// recording nothing, as a read that falls back to other holders refuses nobody yet.
type Members interface {
	Permits(ctx context.Context, actor appshared.ActorContext, request access.Request) (bool, error)
}

// Editability is the WOPI host's answer to whether a reader may edit a file (WopiHost.Editable).
type Editability interface {
	Editable(ctx context.Context, actor appshared.ActorContext, object media.Object, served reach) (bool, error)
}

// CiHolders reads which hubs' inventory objects hold an upload.
type CiHolders interface {
	ReferencingCis(ctx context.Context, mediaID shared.ID) ([]shared.ID, error)
}

// MediaQuery is the input, typed.
type MediaQuery struct{ MediaID shared.ID }

// ViewedMedia is the answer: the record, and where its bytes come from when there are any.
type ViewedMedia struct {
	Object media.Object
	// Download is the target, zero for an object that is not READY. A PENDING object has no
	// bytes worth handing out a capability for: nothing has judged them, and T-11 forbids serving
	// what no sniff has decided the delivery of.
	Download storage.Transfer
	// Editable is whether the reader may open the file in the document server.
	Editable bool
}

// Execute reads the object.
func (h GetMedia) Execute(
	ctx context.Context, actor appshared.ActorContext, query MediaQuery,
) (ViewedMedia, error) {
	if err := actor.RequireScope(mediaRead); err != nil {
		return ViewedMedia{}, err
	}
	if query.MediaID.IsZero() {
		return ViewedMedia{}, mediaIDRequired()
	}

	object, served, err := h.read(ctx, actor, query.MediaID)
	if err != nil {
		return ViewedMedia{}, err
	}
	if err := h.ensureReadable(ctx, actor, object, served); err != nil {
		return ViewedMedia{}, err
	}
	if object.Status != media.StatusReady {
		return ViewedMedia{Object: object}, nil
	}

	// After the permission question, deliberately: minting is signing, and a capability minted for
	// somebody who turns out not to be allowed to read the object is one that was handed out.
	download, err := h.Transfers.IssueDownload(ctx, object, h.Clock.Now().Add(DownloadWindow))
	if err != nil {
		return ViewedMedia{}, err
	}
	editable := false
	if h.Editing != nil {
		if editable, err = h.Editing.Editable(ctx, actor, object, served); err != nil {
			return ViewedMedia{}, err
		}
	}
	return ViewedMedia{Object: object, Download: download, Editable: editable}, nil
}

// reach is what the object serves, for the permission question: the paths of the entries it covers
// or is attached to, or that somebody shows it as their picture.
type reach struct {
	paths    [][]identity.Scope
	portrait bool
	// template is a file a living template of the workspace holds: read by every member, edited by
	// nobody (specification §7.1).
	template bool
	// desks are the paths of the collections showing the object as their logo.
	desks [][]identity.Scope
	// pages are the live pages holding the object.
	pages []shared.ID
}

// read reads the object together with the entries it serves and the collections those sit in - one
// read-only transaction, because the permission question needs all three and none of them decides
// a write (multi-tenancy.md §7).
func (h GetMedia) read(
	ctx context.Context, actor appshared.ActorContext, mediaID shared.ID,
) (media.Object, reach, error) {
	var (
		object media.Object
		served reach
	)

	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := h.Objects.Find(ctx, mediaID)
		if err != nil {
			return err
		}
		object = found

		if found.Usage == media.UsageDeskLogo {
			collections, err := h.Objects.ServedDesks(ctx, mediaID)
			if err != nil {
				return err
			}
			for _, id := range collections {
				collection, err := h.Containers.Find(ctx, id)
				if err != nil {
					return err
				}
				served.desks = append(served.desks, containerPath(collection))
			}
			return nil
		}
		if found.Usage == media.UsageWorkspaceLogo {
			// Whoever is in the workspace, as for a person's picture: the header draws it for
			// every member, and the transaction's tenant bounds the question. Only a raster picture
			// is one, judged again at every read (T-34).
			if !media.IsWorkspacePictureType(found.ContentType) {
				return nil
			}
			served.portrait, err = h.Objects.ServesWorkspace(ctx, mediaID)
			return err
		}
		if found.Usage == media.UsageAvatar {
			// Whoever is in the workspace: the transaction's tenant already bounds the question,
			// so a picture of another workspace's member does not resolve here.
			served.portrait, err = h.Objects.ServesAvatar(ctx, mediaID)
			return err
		}

		items, err := h.Objects.ReferencingItems(ctx, mediaID)
		if err != nil {
			return err
		}
		if served.paths, err = h.pathsOf(ctx, items); err != nil {
			return err
		}
		// A board's picture or file is read by whoever may read the board, judged at its hub as
		// the board is (UC-CNV-08).
		hubs, err := h.Objects.ReferencingBoards(ctx, mediaID)
		if err != nil {
			return err
		}
		for _, hub := range hubs {
			served.paths = append(served.paths, []identity.Scope{identity.TenantScope(), identity.HubScope(hub)})
		}
		// An inventory object's file is read by whoever may read the object, judged at its hub as
		// the object is (UC-AST-01).
		if h.CiFiles != nil {
			cis, err := h.CiFiles.ReferencingCis(ctx, mediaID)
			if err != nil {
				return err
			}
			for _, hub := range cis {
				served.paths = append(served.paths, []identity.Scope{identity.TenantScope(), identity.HubScope(hub)})
			}
		}
		// A workspace template's picture or file is read by every member, as the template is
		// (UC-CNV-12): a board made from it draws it in any hub.
		if served.template, err = h.Objects.HeldByWhiteboardTemplate(ctx, mediaID); err != nil {
			return err
		}
		if h.Pages != nil {
			served.pages, err = h.Objects.ReferencingPages(ctx, mediaID)
		}
		return err
	})
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return media.Object{}, reach{}, mediaNotFound(mediaID)
		}
		return media.Object{}, reach{}, err
	}
	if object.DeletedAt != nil {
		// Marked for the reconciliation to remove. It serves nothing and is on its way out; saying
		// so is the same answer an identifier that never existed gets (T-04).
		return media.Object{}, reach{}, mediaNotFound(mediaID)
	}
	return object, served, nil
}

// pathsOf resolves the collections the referencing entries sit in, as the paths a membership is
// resolved along.
//
// One read per distinct collection rather than per entry: five attachments of one file inside one
// collection are one question, and the reference list is bounded by the port either way. Duplicates
// are kept rather than folded - Permitted answers per path, and a shorter list would not make a
// different decision, only a less obvious one.
func (h GetMedia) pathsOf(
	ctx context.Context, items []repository.ItemRef,
) ([][]identity.Scope, error) {
	seen := make(map[shared.ID][]identity.Scope, len(items))
	paths := make([][]identity.Scope, 0, len(items))

	for _, ref := range items {
		path, known := seen[ref.CollectionID]
		if !known {
			collection, err := h.Containers.Find(ctx, ref.CollectionID)
			if err != nil {
				if errors.Is(err, shared.ErrNotFound) {
					// The entry's collection is gone while the entry is not. A tenant-scoped
					// foreign key makes this unreachable (ADR-0024), so it is a defect rather
					// than a reference that quietly stops counting.
					return nil, shared.ErrInternal.
						WithDetail("items.collection_missing").WithCause(err)
				}
				return nil, err
			}
			path = containerPath(collection)
			seen[ref.CollectionID] = path
		}
		paths = append(paths, path)
	}
	return paths, nil
}

// ensureReadable answers the one permission question: the uploader, any member for a picture
// somebody shows, or somebody who may read an entry the object serves.
//
// An object nobody may reach is reported missing rather than forbidden. Its identifier is one the
// caller either guessed or was handed by something they may not read, and both deserve the same
// answer as an identifier that names nothing (T-04, multi-tenancy.md §2).
func (h GetMedia) ensureReadable(
	ctx context.Context, actor appshared.ActorContext, object media.Object, served reach,
) error {
	return h.ensureReadableWith(ctx, actor, object, served, mediaRead)
}

// ensureReadableWith asks ensureReadable's question with the token scope given; placing asks it
// with none, as a question of the person's role (Placing).
func (h GetMedia) ensureReadableWith(
	ctx context.Context, actor appshared.ActorContext, object media.Object, served reach, scope string,
) error {
	if object.CreatedBy == actor.AccountID || served.portrait {
		return nil
	}
	if served.template && h.Members != nil {
		// A member of the workspace, as the template is read; a requester is not one.
		member, err := h.Members.Permits(ctx, actor, access.Request{
			AnyMember: true, Action: MediaReadAction, TokenScope: scope, TargetType: mediaTarget, TargetID: object.ID,
		})
		if err != nil || member {
			return err
		}
	}
	if len(served.desks) > 0 {
		return h.ensureRequests(ctx, actor, object, served.desks, scope)
	}
	paths := served.paths
	if len(paths) == 0 {
		return h.ensureReadsPage(ctx, actor, object, served)
	}

	allowed, err := h.Reader.Permitted(ctx, actor, access.Request{
		Permission: service.PermissionRead,
		Action:     MediaReadAction,
		TokenScope: scope,
		TargetType: mediaTarget,
		TargetID:   object.ID,
	}, paths)
	if err != nil {
		return err
	}
	for _, may := range allowed {
		if may {
			return nil
		}
	}
	return h.ensureReadsPage(ctx, actor, object, served)
}

// ensureRequests answers for a desk's logo: whoever may raise a request at the collection - the
// portal's own question - or read it, as the team does, reads the logo the portal draws.
func (h GetMedia) ensureRequests(
	ctx context.Context, actor appshared.ActorContext, object media.Object, desks [][]identity.Scope,
	scope string,
) error {
	allowed, err := h.Reader.Permitted(ctx, actor, access.Request{
		Permission:  service.PermissionRequest,
		Alternative: service.PermissionRead,
		Action:      MediaReadAction,
		TokenScope:  scope,
		TargetType:  mediaTarget,
		TargetID:    object.ID,
	}, desks)
	if err != nil {
		return err
	}
	for _, may := range allowed {
		if may {
			return nil
		}
	}
	return mediaNotFound(object.ID)
}

// ensureReadsPage is the last answer: a reader of a page holding the object reads it (UC-DOC-14).
func (h GetMedia) ensureReadsPage(ctx context.Context, actor appshared.ActorContext, object media.Object, served reach) error {
	if h.Pages == nil || len(served.pages) == 0 {
		return mediaNotFound(object.ID)
	}
	reads, err := h.Pages.ReadsAny(ctx, actor, served.pages)
	if err != nil {
		return err
	}
	if !reads {
		return mediaNotFound(object.ID)
	}
	return nil
}

// containerPath is the path a membership is resolved along, from the tenant down to the container
// (domain-model.md §3.2).
//
// A copy of the work package's rather than an import of it: this package may not import that one -
// they are siblings in the application layer and neither is the other's dependency - and the
// alternative is a shared helper package for six lines.
func containerPath(container domain.Container) []identity.Scope {
	path := []identity.Scope{identity.TenantScope()}
	if !container.ParentID.IsZero() {
		path = append(path, identity.HubScope(container.ParentID))
	}
	if container.Type == domain.ContainerHub {
		return append(path, identity.HubScope(container.ID))
	}
	return append(path, identity.CollectionScope(container.ID))
}

// mediaIDRequired is the one refusal for a call that named no object, so that every operation here
// spells it the same way.
func mediaIDRequired() error {
	return shared.ErrValidation.
		WithDetail("media.media_id_required").
		WithFields(shared.FieldError{Path: "/media_id", Code: "media.media_id_required"})
}

// viewedOutput adds the download target to the projection. Absent rather than null for an object
// that has none, for the reason the upload target is absent on a READY one: the key says a
// capability was minted, and there is nothing to mint here.
func viewedOutput(viewed ViewedMedia) usecase.Output {
	out := mediaOutput(viewed.Object)
	out["editable"] = viewed.Editable
	if viewed.Download.URL != "" {
		out["download"] = transferOutput(viewed.Download)
	}
	return out
}

// ListedOutput is a file as a list of a board's files answers it: GetMedia's projection with its
// download target where one was minted, and without whether the reader may edit it, which a list
// does not ask.
func ListedOutput(object media.Object, download storage.Transfer) usecase.Output {
	out := mediaOutput(object)
	if download.URL != "" {
		out["download"] = transferOutput(download)
	}
	return out
}

// Descriptor is the catalogue entry.
func (h GetMedia) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       GetMediaName,
		Permission: service.PermissionRead,
		Summary: "Reads one media object's record, with a download target when it is READY. " +
			"Readable by whoever staged it, and by anybody who may read an entry it covers or is " +
			"attached to, or a whiteboard it is placed on - an object nobody may reach is reported missing rather than forbidden. " +
			"The download target is a short-lived capability: a presigned object-storage URL, or " +
			"this server's token-protected content route on a local-storage installation.",
		SideEffects: "None. Reads only, and mints an expiring download target.",
		TokenScope:  mediaRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{
				Name: "media_id", Kind: usecase.KindID, Required: true,
				Description: "The media object to read.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: MediaReadAction, TargetType: mediaTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "A media object is not a work item and has no history of its own; what a person " +
				"reads is the entry it ends up covering or attached to, and that entry's history " +
				"records the attachment rather than the upload.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h GetMedia) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	mediaID, err := in.ID("media_id")
	if err != nil {
		return nil, err
	}

	viewed, err := h.Execute(ctx, actor, MediaQuery{MediaID: mediaID})
	if err != nil {
		return nil, err
	}
	return viewedOutput(viewed), nil
}
