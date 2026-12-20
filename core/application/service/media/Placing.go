// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"slices"

	repository "github.com/Jersyfi/hubtask/core/application/repository/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// OfficeCopier copies the ready office files among some uploads as the actor's own (CopyFiles).
type OfficeCopier interface {
	CopyOfficeFiles(
		ctx context.Context, actor appshared.ActorContext, ids []shared.ID,
	) (map[shared.ID]shared.ID, error)
}

// Placing is the one answer to how a person puts a file they name at an entry or an inventory
// object they may change. A file they neither uploaded nor read at a place that holds it is not
// found (T-04). An office file somebody else uploaded is put as a copy of their own where they may
// change none of the places that hold it, or a template keeps it: an edit rewrites the file in
// place, and the new place's writers would edit a file they may only read (UC-MED-06). Every other
// file is put as itself. A question of the person's role, no token scope: placing needs none of
// the media scopes.
type Placing struct {
	Host   WopiHost
	Copier OfficeCopier
	// Jumble answers whether a jumble entry lists a file: a holder read at the workspace, as the
	// jumble is (C-47). Nil lists none.
	Jumble JumbleHolding
}

// deliveryKey marks a context as the intake's own delivery of the files it names.
type deliveryKey struct{}

// Delivering marks ctx as the delivery of files the intake stored in this request: Place puts them
// without the read question. Only the intake calls it; no request from outside carries the mark.
func Delivering(ctx context.Context, files []shared.ID) context.Context {
	return context.WithValue(ctx, deliveryKey{}, slices.Clone(files))
}

// Delivered answers whether ctx is the intake's own delivery of the file.
func Delivered(ctx context.Context, id shared.ID) bool {
	files, _ := ctx.Value(deliveryKey{}).([]shared.ID)
	return slices.Contains(files, id)
}

// JumbleHolding answers whether a jumble entry of the workspace lists a file.
type JumbleHolding interface {
	HeldByJumble(ctx context.Context, mediaID shared.ID) (bool, error)
}

// Place answers the file to put: the one named, or its copy.
func (p Placing) Place(
	ctx context.Context, actor appshared.ActorContext, mediaID shared.ID,
) (shared.ID, error) {
	copies, err := p.Copies(ctx, actor, mediaID)
	if err != nil {
		return "", err
	}
	if !copies {
		return mediaID, nil
	}
	made, err := p.Copier.CopyOfficeFiles(ctx, actor, []shared.ID{mediaID})
	if err != nil {
		return "", err
	}
	// A file not copied - one held for its scan - is not put as itself in the copy's place.
	copied, ok := made[mediaID]
	if !ok {
		return "", media.NotReady()
	}
	return copied, nil
}

// Copies asks Place's read question and answers whether Place would put a copy.
func (p Placing) Copies(
	ctx context.Context, actor appshared.ActorContext, mediaID shared.ID,
) (bool, error) {
	object, served, holders, err := p.readable(ctx, actor, mediaID)
	if err != nil {
		return false, err
	}
	if object.CreatedBy == actor.AccountID {
		return false, nil
	}
	sharedOut := len(holders) > 0 || served.template
	if !media.IsOfficeFile(object.ContentType, object.FileName) || !sharedOut {
		return false, nil
	}
	if served.template {
		return true, nil
	}
	writes, err := p.Host.writes(ctx, actor, mediaID, holders, "")
	if err != nil {
		return false, err
	}
	return !writes, nil
}

// Reads asks Place's read question alone, for a reference that copies nothing: an entry's cover.
func (p Placing) Reads(ctx context.Context, actor appshared.ActorContext, mediaID shared.ID) error {
	_, _, _, err := p.readable(ctx, actor, mediaID)
	return err
}

// readable reads the file and asks whether the person may place it: their own upload, or one they
// read at a place that holds it - a jumble entry that lists it read at the workspace (C-47).
func (p Placing) readable(
	ctx context.Context, actor appshared.ActorContext, mediaID shared.ID,
) (media.Object, reach, []repository.Holder, error) {
	object, served, err := p.Host.Read.read(ctx, actor, mediaID)
	if err != nil {
		return media.Object{}, reach{}, nil, err
	}
	if object.CreatedBy == actor.AccountID {
		return object, served, nil, nil
	}
	_, holders, err := p.Host.placements(ctx, actor, mediaID)
	if err != nil {
		return media.Object{}, reach{}, nil, err
	}
	listed := false
	if p.Jumble != nil {
		err := p.Host.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			listed, err = p.Jumble.HeldByJumble(ctx, mediaID)
			return err
		})
		if err != nil {
			return media.Object{}, reach{}, nil, err
		}
	}
	if listed {
		served.paths = append(served.paths, []identity.Scope{identity.TenantScope()})
	}
	// The delivery's own upload, named by the intake that stored it in this request (Delivering):
	// a positive fact, since a file whose last holder dropped it looks as unheld as a fresh one.
	if !object.CreatedBy.IsZero() || !Delivered(ctx, mediaID) {
		if err := p.Host.Read.ensureReadableWith(ctx, actor, object, served, ""); err != nil {
			return media.Object{}, reach{}, nil, err
		}
	}
	return object, served, holders, nil
}
