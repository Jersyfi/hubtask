// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"

	repository "github.com/Jersyfi/hubtask/core/application/repository/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

// CopyFiles gives a workspace template, and a board made from one, office files of its own: an
// office file is the one kind of file an edit rewrites in place (UC-MED-06), so a template keeps
// its files as they were kept and a board's edit reaches no other board (specification §7.1).
// Pictures are never rewritten and stay shared. It is no use case: the caller has decided who may
// read the files it names (rule 2).
type CopyFiles struct {
	Objects    repository.Objects
	Store      storage.ObjectStore
	Quota      StorageQuota
	Jobs       queue.Queue
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
}

// CopyOfficeFiles copies the ready, living office files among ids, each as a ready attachment of
// the actor's that names its source, and answers each copied file's copy. Other files are not
// copied and not named.
func (h CopyFiles) CopyOfficeFiles(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) (map[shared.ID]shared.ID, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var sources []media.Object
	var bytes int64
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for _, id := range ids {
			object, err := h.Objects.Find(ctx, id)
			if err != nil {
				return err
			}
			if object.Status != media.StatusReady || object.DeletedAt != nil || !media.IsOfficeFile(object.ContentType, object.FileName) {
				continue
			}
			sources = append(sources, object)
			bytes += object.ByteSize
		}
		return nil
	})
	if err != nil || len(sources) == 0 {
		return nil, err
	}
	copies := make([]media.Object, 0, len(sources))
	removeCopied := func() {
		for _, copied := range copies {
			_ = h.Store.Delete(ctx, copied.StorageKey)
		}
	}
	// Outside any transaction: storage is an external dependency (observability-reliability.md §8).
	for _, source := range sources {
		copied, err := h.copyBytes(ctx, actor, source)
		if err != nil {
			removeCopied()
			return nil, err
		}
		copies = append(copies, copied)
	}
	err = h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		// The storage ceiling (multi-tenancy.md §4): the copies count as uploads do. Asked here, as
		// admitting may clear a crossing it had marked, a write.
		if h.Quota != nil {
			if err := h.Quota.MediaBytes(ctx, actor.TenantID.String(), bytes); err != nil {
				return err
			}
		}
		for _, copied := range copies {
			if err := h.Objects.Insert(ctx, copied); err != nil {
				return err
			}
		}
		// A copy the caller then fails to place is reclaimed as an unplaced upload is.
		return scheduleReconciliation(ctx, h.Jobs, actor.TenantID)
	})
	if err != nil {
		// The new bytes are nobody's, refused or not written: removed now rather than left for a
		// sweep that never sees them.
		removeCopied()
		return nil, err
	}
	out := make(map[shared.ID]shared.ID, len(copies))
	for i, copied := range copies {
		out[sources[i].ID] = copied.ID
	}
	return out, nil
}

// copyBytes stores the source's bytes under a key of their own and answers the copy's record.
func (h CopyFiles) copyBytes(ctx context.Context, actor appshared.ActorContext, source media.Object) (media.Object, error) {
	stored, err := h.Store.Get(ctx, source.StorageKey)
	if err != nil {
		return media.Object{}, err
	}
	defer func() { _ = stored.Content.Close() }()
	copied := source
	copied.ID = h.IDs.NewID()
	copied.TenantID = actor.TenantID
	copied.StorageKey = media.StorageKeyFor(actor.TenantID, copied.ID)
	copied.Usage = media.UsageAttachment
	copied.CreatedBy = actor.AccountID
	copied.CreatedAt = h.Clock.Now()
	copied.RefCount = 0
	copied.CopiedFrom = source.ID
	if err := h.Store.Put(ctx, storage.Upload{
		Key: copied.StorageKey, Content: stored.Content, Size: source.ByteSize, ContentType: source.ContentType,
	}); err != nil {
		return media.Object{}, err
	}
	return copied, nil
}
