// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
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
}

// Place answers the file to put: the one named, or its copy.
func (p Placing) Place(
	ctx context.Context, actor appshared.ActorContext, mediaID shared.ID,
) (shared.ID, error) {
	object, served, err := p.Host.Read.read(ctx, actor, mediaID)
	if err != nil {
		return "", err
	}
	if object.CreatedBy == actor.AccountID {
		return mediaID, nil
	}
	_, holders, err := p.Host.placements(ctx, actor, mediaID)
	if err != nil {
		return "", err
	}
	// A file the intake brought in has no uploader: until a place holds it, the intake and the
	// jumble's settling put it, as the person they act for.
	ingested := object.CreatedBy.IsZero() && len(holders) == 0 && !served.template &&
		len(served.pages) == 0
	if !ingested {
		if err := p.Host.Read.ensureReadableWith(ctx, actor, object, served, ""); err != nil {
			return "", err
		}
	}
	sharedOut := len(holders) > 0 || served.template
	if !media.IsOfficeFile(object.ContentType, object.FileName) || !sharedOut {
		return mediaID, nil
	}
	if !served.template {
		writes, err := p.Host.writes(ctx, actor, mediaID, holders, "")
		if err != nil || writes {
			return mediaID, err
		}
	}
	copies, err := p.Copier.CopyOfficeFiles(ctx, actor, []shared.ID{mediaID})
	if err != nil {
		return "", err
	}
	// A file not copied - one held for its scan - is not put as itself in the copy's place.
	copied, ok := copies[mediaID]
	if !ok {
		return "", media.NotReady()
	}
	return copied, nil
}
