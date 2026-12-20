// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

// MediaRepository stores the media records and the attachment links.
type MediaRepository struct {
	cursors security.CursorCodec
}

func NewMediaRepository(cursors security.CursorCodec) MediaRepository {
	return MediaRepository{cursors: cursors}
}

var (
	_ mediarepo.Objects     = MediaRepository{}
	_ mediarepo.Attachments = MediaRepository{}
	_ mediarepo.Census      = MediaRepository{}
)

// Insert stages a new object.
func (r MediaRepository) Insert(ctx context.Context, object media.Object) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(object.ID)
	if err != nil {
		return err
	}
	// Optional since migration 0061: an attachment that arrived over the mail intake has no
	// uploader, and NULL says nobody where a nil UUID would name an account that does not exist.
	createdBy, err := optionalUUID(object.CreatedBy)
	if err != nil {
		return err
	}
	copiedFrom, err := optionalUUID(object.CopiedFrom)
	if err != nil {
		return err
	}

	err = queries.InsertMediaObject(ctx, sqlc.InsertMediaObjectParams{
		ID:         id,
		StorageKey: object.StorageKey,
		FileName:   optionalText(object.FileName),
		MimeType:   object.ContentType,
		ByteSize:   object.ByteSize,
		Usage:      string(object.Usage),
		Status:     string(object.Status),
		CreatedBy:  createdBy,
		CreatedAt:  timestampOf(object.CreatedAt),
		CopiedFrom: copiedFrom,
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("staging the media object %s: %w", object.ID, err))
	}
	return nil
}

// Find returns the object, marked or not.
func (r MediaRepository) Find(ctx context.Context, id shared.ID) (media.Object, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return media.Object{}, err
	}
	mediaID, err := uuidOf(id)
	if err != nil {
		return media.Object{}, err
	}

	row, err := queries.FindMediaObject(ctx, mediaID)
	if err != nil {
		if IsNoRows(err) {
			return media.Object{}, shared.ErrNotFound
		}
		return media.Object{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the media object %s: %w", id, err))
	}
	return mediaObjectFrom(
		row.ID, row.TenantID, row.StorageKey, row.FileName, row.MimeType, row.ByteSize,
		row.Checksum, row.Usage, row.Status, row.RefCount, row.CreatedBy, row.CreatedAt,
		row.DeletedAt,
	)
}

// Seal writes the confirmation.
func (r MediaRepository) Seal(ctx context.Context, object media.Object) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(object.ID)
	if err != nil {
		return err
	}

	affected, err := queries.SealMediaObject(ctx, sqlc.SealMediaObjectParams{
		Status:   string(object.Status),
		MimeType: object.ContentType,
		ByteSize: object.ByteSize,
		ID:       id,
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("sealing the media object %s: %w", object.ID, err))
	}
	if affected == 0 {
		return shared.ErrConflict.WithDetail("media.already_confirmed")
	}
	return nil
}

// Held returns up to batch objects held for a scan, oldest first.
func (r MediaRepository) Held(ctx context.Context, batch int) ([]media.Object, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListHeldMediaObjects(ctx, boundedInt32(batch))
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("listing the media held for a scan: %w", err))
	}
	objects := make([]media.Object, 0, len(rows))
	for _, row := range rows {
		object, err := mediaObjectFrom(
			row.ID, row.TenantID, row.StorageKey, row.FileName, row.MimeType, row.ByteSize,
			row.Checksum, row.Usage, row.Status, row.RefCount, row.CreatedBy, row.CreatedAt,
			row.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		objects = append(objects, object)
	}
	return objects, nil
}

// Settle writes a scan's verdict on a held object; one no longer held is ErrConflict.
func (r MediaRepository) Settle(ctx context.Context, object media.Object) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	id, err := uuidOf(object.ID)
	if err != nil {
		return err
	}
	affected, err := queries.SettleMediaScan(ctx, sqlc.SettleMediaScanParams{
		Status: string(object.Status), ID: id,
	})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("settling the scan of the media object %s: %w", object.ID, err))
	}
	if affected == 0 {
		return shared.ErrConflict.WithDetail("media.not_held")
	}
	return nil
}

// Claim counts one more reference to a live object and clears its stamp; a marked one is refused.
func (r MediaRepository) Claim(ctx context.Context, id shared.ID) error {
	return r.claim(ctx, id, nil)
}

// ClaimFor claims as Claim does for a placement at holder, which becomes the object's first place
// where it has none (migration 0494).
func (r MediaRepository) ClaimFor(ctx context.Context, id shared.ID, holder string) error {
	return r.claim(ctx, id, &holder)
}

func (r MediaRepository) claim(ctx context.Context, id shared.ID, holder *string) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	mediaID, err := uuidOf(id)
	if err != nil {
		return err
	}
	claimed, err := queries.ClaimMediaObject(ctx, sqlc.ClaimMediaObjectParams{ID: mediaID, Holder: holder})
	if err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("claiming the media object %s: %w", id, err))
	}
	if claimed == 0 {
		return shared.ErrNotFound.WithDetail("media.not_found")
	}
	return nil
}

// AdjustRefCount moves the counter, floored at zero.
func (r MediaRepository) AdjustRefCount(ctx context.Context, id shared.ID, delta int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	mediaID, err := uuidOf(id)
	if err != nil {
		return err
	}

	//nolint:gosec // G115: a reference delta is ±1 by construction
	if _, err := queries.AdjustMediaRefCount(ctx, sqlc.AdjustMediaRefCountParams{
		Delta: int32(delta), ID: mediaID,
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("moving the reference count of %s: %w", id, err))
	}
	return nil
}

// MarkDeleted marks an unreferenced, live object.
func (r MediaRepository) MarkDeleted(ctx context.Context, id shared.ID, at time.Time) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	mediaID, err := uuidOf(id)
	if err != nil {
		return false, err
	}

	affected, err := queries.DeleteMediaObjectRow(ctx, sqlc.DeleteMediaObjectRowParams{
		DeletedAt: timestampOf(at), ID: mediaID,
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("marking the media object %s: %w", id, err))
	}
	return affected != 0, nil
}

// LockBatch locks the workspace's next rows after the given one, in ascending id order.
func (r MediaRepository) LockBatch(ctx context.Context, after shared.ID, size int) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	// A zero after is the nil UUID, below every identifier.
	from := pgtype.UUID{Valid: true}
	if !after.IsZero() {
		if from, err = uuidOf(after); err != nil {
			return nil, err
		}
	}
	rows, err := queries.LockMediaBatch(ctx, sqlc.LockMediaBatchParams{
		After: from,
		//nolint:gosec // G115: a batch size is a small positive constant
		Size: int32(size),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("locking a batch of media rows: %w", err))
	}
	ids := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// Recount makes the batch's live counters what the references say, and stamps what reached zero.
func (r MediaRepository) Recount(ctx context.Context, ids []shared.ID, now time.Time) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return err
	}
	if err := queries.RecountMediaReferences(ctx, sqlc.RecountMediaReferencesParams{
		Now: timestampOf(now), Ids: keys,
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recounting the media references: %w", err))
	}
	return nil
}

// MarkOrphans marks, among the batch, what nothing references and has not for long enough.
func (r MediaRepository) MarkOrphans(
	ctx context.Context, ids []shared.ID, now time.Time, before mediarepo.Thresholds,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return 0, err
	}

	marked, err := queries.MarkMediaOrphans(ctx, sqlc.MarkMediaOrphansParams{
		Now:                timestampOf(now),
		Ids:                keys,
		UnreferencedBefore: timestampOf(before.Unreferenced),
		PendingBefore:      timestampOf(before.Pending),
	})
	if err != nil {
		return 0, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("marking the media orphans: %w", err))
	}
	return int(marked), nil
}

// Revive brings back the batch's marked rows something names that were marked after the moment.
func (r MediaRepository) Revive(
	ctx context.Context, ids []shared.ID, countedEverywhere *time.Time,
) (mediarepo.Revival, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return mediarepo.Revival{}, err
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return mediarepo.Revival{}, err
	}
	var moment pgtype.Timestamptz
	if countedEverywhere != nil {
		moment = timestampOf(*countedEverywhere)
	}
	rows, err := queries.ReviveReferencedMediaObjects(ctx, sqlc.ReviveReferencedMediaObjectsParams{
		CountedEverywhere: moment, Ids: keys,
	})
	if err != nil {
		return mediarepo.Revival{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reviving the named media objects: %w", err))
	}
	var revival mediarepo.Revival
	for _, row := range rows {
		if !row.Revived {
			revival.Kept++
			continue
		}
		id, err := idFrom(row.ID)
		if err != nil {
			return mediarepo.Revival{}, err
		}
		revival.Revived = append(revival.Revived, id)
	}
	return revival, nil
}

// Counted records once per release that a server of it recounted.
func (r MediaRepository) Counted(ctx context.Context, id shared.ID, release string, at time.Time) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	key, err := uuidOf(id)
	if err != nil {
		return err
	}
	if _, err := queries.RecordMediaReferencesCounted(ctx, sqlc.RecordMediaReferencesCountedParams{
		ID: key, At: timestampOf(at), Release: release,
	}); err != nil {
		return shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording the release's recount: %w", err))
	}
	return nil
}

// CountedEverywhere answers the moment from which every server counts, if one has come.
func (r MediaRepository) CountedEverywhere(ctx context.Context) (time.Time, bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return time.Time{}, false, err
	}
	rows, err := queries.MediaCountedEverywhere(ctx)
	if err != nil {
		return time.Time{}, false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the releases' recounts: %w", err))
	}
	if len(rows) == 0 || !rows[0].Valid {
		return time.Time{}, false, nil
	}
	return rows[0].Time.UTC(), true, nil
}

// TakeOrphans returns marked rows whose grace ended.
func (r MediaRepository) TakeOrphans(
	ctx context.Context, markedBefore time.Time, batch int,
) ([]mediarepo.Orphan, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := queries.TakeMediaOrphans(ctx, sqlc.TakeMediaOrphansParams{
		MarkedBefore: timestampOf(markedBefore),
		//nolint:gosec // G115: a batch size is a small positive configuration value
		Batch: int32(batch),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("collecting the media orphans: %w", err))
	}

	orphans := make([]mediarepo.Orphan, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		orphans = append(orphans, mediarepo.Orphan{ID: id, StorageKey: row.StorageKey})
	}
	return orphans, nil
}

// RemoveRows deletes the records still marked for good and answers them.
func (r MediaRepository) RemoveRows(ctx context.Context, ids []shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	uuids, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}

	rows, err := queries.RemoveMediaObjectRows(ctx, uuids)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("removing the media records: %w", err))
	}
	removed := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		removed = append(removed, id)
	}
	return removed, nil
}

// ReferencingItems returns the items the object serves.
func (r MediaRepository) ReferencingItems(
	ctx context.Context, mediaID shared.ID,
) ([]mediarepo.ItemRef, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return nil, err
	}

	rows, err := queries.ListMediaReferencingItems(ctx, id)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the references of %s: %w", mediaID, err))
	}

	refs := make([]mediarepo.ItemRef, 0, len(rows))
	for _, row := range rows {
		itemID, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		collectionID, err := idFrom(row.CollectionID)
		if err != nil {
			return nil, err
		}
		refs = append(refs, mediarepo.ItemRef{ItemID: itemID, CollectionID: collectionID})
	}
	return refs, nil
}

// FindMany answers the objects of these identifiers that the workspace holds; an identifier of
// another workspace, or of none, is left out.
func (r MediaRepository) FindMany(ctx context.Context, ids []shared.ID) ([]media.Object, error) {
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
	rows, err := queries.FindMediaObjects(ctx, keys)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading %d media objects: %w", len(ids), err))
	}
	out := make([]media.Object, 0, len(rows))
	for _, row := range rows {
		object, err := mediaObjectFrom(
			row.ID, row.TenantID, row.StorageKey, row.FileName, row.MimeType, row.ByteSize,
			row.Checksum, row.Usage, row.Status, row.RefCount, row.CreatedBy, row.CreatedAt,
			row.DeletedAt,
		)
		if err != nil {
			return nil, err
		}
		out = append(out, object)
	}
	return out, nil
}

// ReferencingBoards returns the hubs of the boards that draw the object.
func (r MediaRepository) ReferencingBoards(ctx context.Context, mediaID shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListMediaReferencingBoards(ctx, id)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the boards of %s: %w", mediaID, err))
	}
	hubs := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		hub, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		hubs = append(hubs, hub)
	}
	return hubs, nil
}

// Holders returns the place the object was first put and every place that holds it now.
func (r MediaRepository) Holders(ctx context.Context, mediaID shared.ID) (string, []mediarepo.Holder, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return "", nil, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return "", nil, err
	}
	first, err := queries.MediaFirstHolder(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, shared.ErrNotFound.WithDetail("media.not_found")
	}
	if err != nil {
		return "", nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the first place of %s: %w", mediaID, err))
	}
	rows, err := queries.ListMediaHolders(ctx, id)
	if err != nil {
		return "", nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the places of %s: %w", mediaID, err))
	}
	holders := make([]mediarepo.Holder, 0, len(rows))
	for _, row := range rows {
		holder, err := idFrom(row.ID)
		if err != nil {
			return "", nil, err
		}
		scope, err := idFrom(row.ScopeID)
		if err != nil {
			return "", nil, err
		}
		holders = append(holders, mediarepo.Holder{Kind: row.Kind, ID: holder, ScopeID: scope})
	}
	return textOf(first), holders, nil
}

// CopyHeld answers the copy of a file an entry already holds, if it holds one.
func (r MediaRepository) CopyHeld(ctx context.Context, itemID, sourceID shared.ID) (shared.ID, bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return "", false, err
	}
	item, err := uuidOf(itemID)
	if err != nil {
		return "", false, err
	}
	source, err := uuidOf(sourceID)
	if err != nil {
		return "", false, err
	}
	copied, err := queries.ItemCopyOf(ctx, sqlc.ItemCopyOfParams{ItemID: item, SourceID: source})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the copy of %s on %s: %w", sourceID, itemID, err))
	}
	id, err := idFrom(copied)
	return id, err == nil, err
}

// HeldByJumble answers whether a jumble entry of the workspace lists a media object.
func (r MediaRepository) HeldByJumble(ctx context.Context, mediaID shared.ID) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return false, err
	}
	held, err := queries.MediaHeldByJumble(ctx, id)
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the jumble entries of %s: %w", mediaID, err))
	}
	return held, nil
}

// ReferencingPages returns the pages that hold the object.
func (r MediaRepository) ReferencingPages(ctx context.Context, mediaID shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListMediaReferencingPages(ctx, id)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the pages of %s: %w", mediaID, err))
	}
	pages := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		page, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, nil
}

// ServesWorkspace answers whether the workspace shows the object as one of its own pictures.
func (r MediaRepository) ServesWorkspace(ctx context.Context, mediaID shared.ID) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return false, err
	}
	serves, err := queries.MediaServesWorkspace(ctx, id)
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("asking whether %s is a workspace's picture: %w", mediaID, err))
	}
	return serves, nil
}

// ServesAvatar answers whether some account shows the object as its picture.
func (r MediaRepository) ServesAvatar(ctx context.Context, mediaID shared.ID) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return false, err
	}

	serves, err := queries.MediaServesAvatar(ctx, id)
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("asking whether %s is a picture: %w", mediaID, err))
	}
	return serves, nil
}

// ServedDesks returns the live collections showing the object as their desk's logo.
func (r MediaRepository) ServedDesks(ctx context.Context, mediaID shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	id, err := uuidOf(mediaID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListMediaServedDesks(ctx, id)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the desks of %s: %w", mediaID, err))
	}
	desks := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		desk, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		desks = append(desks, desk)
	}
	return desks, nil
}

// ListForItem returns one page of an item's attachments as media objects.
func (r MediaRepository) ListForItem(
	ctx context.Context, itemID shared.ID, page repository.Page,
) (mediarepo.ObjectPage, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return mediarepo.ObjectPage{}, err
	}
	id, err := uuidOf(itemID)
	if err != nil {
		return mediarepo.ObjectPage{}, err
	}
	boundary, err := mediaCursor(r.cursors, page.Cursor)
	if err != nil {
		return mediarepo.ObjectPage{}, err
	}

	rows, err := queries.ListItemAttachments(ctx, sqlc.ListItemAttachmentsParams{
		ItemID:          id,
		CursorCreatedAt: boundary.createdAt,
		CursorID:        boundary.id,
		PageSize:        pageProbe(page.Size),
	})
	if err != nil {
		return mediarepo.ObjectPage{}, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the attachments of %s: %w", itemID, err))
	}

	objects := make([]media.Object, 0, len(rows))
	for _, row := range rows {
		object, err := mediaObjectFrom(
			row.ID, row.TenantID, row.StorageKey, row.FileName, row.MimeType, row.ByteSize,
			row.Checksum, row.Usage, row.Status, row.RefCount, row.CreatedBy, row.CreatedAt,
			row.DeletedAt,
		)
		if err != nil {
			return mediarepo.ObjectPage{}, err
		}
		objects = append(objects, object)
	}

	kept, info := pageOf(objects, page.Size, r.cursors, func(object media.Object) security.Position {
		return security.At(object.CreatedAt.UTC().Format(time.RFC3339Nano), object.ID)
	})
	return mediarepo.ObjectPage{Objects: kept, Info: repository.PageInfo{NextCursor: info.NextCursor, HasMore: info.HasMore}}, nil
}

// Add links the object to the item and records the addition's tag.
func (r MediaRepository) Add(
	ctx context.Context, itemID, mediaID shared.ID, tag shared.HLC,
) (bool, error) {
	queries, item, object, err := attachmentWrite(ctx, itemID, mediaID)
	if err != nil {
		return false, err
	}

	affected, err := queries.InsertItemAttachment(ctx, sqlc.InsertItemAttachmentParams{
		ItemID: item, MediaID: object,
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("attaching %s to %s: %w", mediaID, itemID, err))
	}

	// The tag second, in the same transaction: a link without one merges as last writer wins over
	// the whole set, which is the loss the OR-set exists to prevent (offline-sync.md §4.2). It is
	// written even when the link was already there - a device that decided this has made a
	// decision another replica has to merge against.
	if err := queries.RecordSetElementAdded(ctx, sqlc.RecordSetElementAddedParams{
		ItemID:    item,
		SetName:   string(work.SetAttachments),
		ElementID: object,
		Tag:       optionalText(tag.String()),
	}); err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording the attachment tag of %s: %w", itemID, err))
	}
	return affected != 0, nil
}

// Remove unlinks and records the removal's tag.
func (r MediaRepository) Remove(
	ctx context.Context, itemID, mediaID shared.ID, tag shared.HLC,
) (bool, error) {
	queries, item, object, err := attachmentWrite(ctx, itemID, mediaID)
	if err != nil {
		return false, err
	}

	affected, err := queries.DeleteItemAttachment(ctx, sqlc.DeleteItemAttachmentParams{
		ItemID: item, MediaID: object,
	})
	if err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("detaching %s from %s: %w", mediaID, itemID, err))
	}

	if err := queries.RecordSetElementRemoved(ctx, sqlc.RecordSetElementRemovedParams{
		ItemID:    item,
		SetName:   string(work.SetAttachments),
		ElementID: object,
		Tag:       optionalText(tag.String()),
	}); err != nil {
		return false, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("recording the detachment tag of %s: %w", itemID, err))
	}
	return affected != 0, nil
}

// Elements returns every tag of one item's attachment set.
func (r MediaRepository) Elements(
	ctx context.Context, itemID shared.ID,
) ([]work.SetElement, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	item, err := uuidOf(itemID)
	if err != nil {
		return nil, err
	}

	rows, err := queries.ListSetElements(ctx, sqlc.ListSetElementsParams{
		ItemID: item, SetName: string(work.SetAttachments),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the attachment tags of %s: %w", itemID, err))
	}

	elements := make([]work.SetElement, 0, len(rows))
	for _, row := range rows {
		elementID, err := idFrom(row.ElementID)
		if err != nil {
			return nil, err
		}
		added, err := tagFrom(row.AddTag)
		if err != nil {
			return nil, err
		}
		removed, err := tagFrom(row.RemoveTag)
		if err != nil {
			return nil, err
		}
		elements = append(elements, work.SetElement{
			ElementID: elementID, AddedAt: added, RemovedAt: removed,
		})
	}
	return elements, nil
}

// attachmentWrite is the preamble both writes share.
func attachmentWrite(
	ctx context.Context, itemID, mediaID shared.ID,
) (*sqlc.Queries, pgtype.UUID, pgtype.UUID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, pgtype.UUID{}, pgtype.UUID{}, err
	}
	item, err := uuidOf(itemID)
	if err != nil {
		return nil, pgtype.UUID{}, pgtype.UUID{}, err
	}
	object, err := uuidOf(mediaID)
	if err != nil {
		return nil, pgtype.UUID{}, pgtype.UUID{}, err
	}
	return queries, item, object, nil
}

// MediaIDs returns the identifiers an item carries.
func (r MediaRepository) MediaIDs(ctx context.Context, itemID shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	item, err := uuidOf(itemID)
	if err != nil {
		return nil, err
	}

	rows, err := queries.ListItemAttachmentIDs(ctx, item)
	if err != nil {
		return nil, shared.ErrUnavailable.
			WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the attachment ids of %s: %w", itemID, err))
	}

	ids := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// mediaCursor decodes the attachments page boundary, both fields absent for the first page.
type mediaBoundary struct {
	createdAt pgtype.Timestamptz
	id        pgtype.UUID
}

func mediaCursor(cursors security.CursorCodec, cursor string) (mediaBoundary, error) {
	if cursor == "" {
		return mediaBoundary{}, nil
	}
	position, err := cursors.Decode(cursor)
	if err != nil {
		return mediaBoundary{}, err
	}
	createdAt, err := time.Parse(time.RFC3339Nano, position.SortKey())
	if err != nil {
		return mediaBoundary{}, shared.ErrValidation.
			WithDetail("shared.cursor_invalid").WithCause(err)
	}
	id, err := uuidOf(position.ID)
	if err != nil {
		return mediaBoundary{}, err
	}
	return mediaBoundary{createdAt: timestampOf(createdAt), id: id}, nil
}

// mediaObjectFrom maps a stored row onto the domain's object. One mapper for both selects.
func mediaObjectFrom(
	id, tenantID pgtype.UUID, storageKey string, fileName *string, mimeType string,
	byteSize int64, checksum *string, usage, status string, refCount int32,
	createdBy pgtype.UUID, createdAt, deletedAt pgtype.Timestamptz,
) (media.Object, error) {
	objectID, err := idFrom(id)
	if err != nil {
		return media.Object{}, err
	}
	tenant, err := idFrom(tenantID)
	if err != nil {
		return media.Object{}, err
	}
	creator, err := optionalID(createdBy)
	if err != nil {
		return media.Object{}, err
	}
	if !createdAt.Valid {
		return media.Object{}, shared.ErrInternal.WithDetail("postgres.row_incoherent")
	}

	return media.Object{
		ID:          objectID,
		TenantID:    tenant,
		StorageKey:  storageKey,
		FileName:    stringFrom(fileName),
		ContentType: mimeType,
		ByteSize:    byteSize,
		Checksum:    stringFrom(checksum),
		Usage:       media.Usage(usage),
		Status:      media.Status(status),
		RefCount:    int(refCount),
		CreatedBy:   creator,
		CreatedAt:   timeFrom(createdAt),
		DeletedAt:   optionalTime(deletedAt),
	}, nil
}
