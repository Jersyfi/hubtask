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

	realtimerepo "github.com/Jersyfi/hubtask/core/application/repository/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// RealtimeRepository stores live documents (migration 0237): realtime.Documents and, for the
// retention sweep, realtime.History.
type RealtimeRepository struct{}

// NewRealtimeRepository answers the store.
func NewRealtimeRepository() RealtimeRepository { return RealtimeRepository{} }

// Append takes the document's next place and writes the update there.
func (RealtimeRepository) Append(
	ctx context.Context, ref realtime.Ref, data []byte, author shared.ID, at time.Time,
) (int64, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return 0, err
	}
	stamp := pgtype.Timestamptz{Time: at, Valid: true}
	if err := queries.OpenRealtimeDocument(ctx, sqlc.OpenRealtimeDocumentParams{
		Kind: string(ref.Kind), DocumentID: id, At: stamp,
	}); err != nil {
		return 0, realtimeFailed("opening the document", err)
	}
	seq, err := queries.AdvanceRealtimeHead(ctx, sqlc.AdvanceRealtimeHeadParams{
		At: stamp, Kind: string(ref.Kind), DocumentID: id,
	})
	if err != nil {
		return 0, realtimeFailed("taking the next place", err)
	}
	if err := insertUpdate(ctx, queries, ref, id, realtime.Update{Seq: seq, Data: data, AuthorID: author, At: at}); err != nil {
		return 0, err
	}
	return seq, nil
}

// Head answers where the log stands; a document never written stands at zero.
func (RealtimeRepository) Head(ctx context.Context, ref realtime.Ref) (realtime.Head, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return realtime.Head{}, err
	}
	row, err := queries.RealtimeHead(ctx, sqlc.RealtimeHeadParams{Kind: string(ref.Kind), DocumentID: id})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return realtime.Head{}, nil
	case err != nil:
		return realtime.Head{}, realtimeFailed("reading the head", err)
	}
	head := realtime.Head{
		Seq: row.HeadSeq, SnapshotSeq: row.SnapshotSeq, Exists: true,
		Generation: row.Generation, BaseSeq: row.BaseSeq, SeedOwed: row.SeedOwed,
	}
	if row.GenerationCause != nil {
		head.Cause = realtime.Cause(*row.GenerationCause)
	}
	return head, nil
}

// Materialize writes the head of a document that has none.
func (RealtimeRepository) Materialize(ctx context.Context, ref realtime.Ref, generation int64, owed bool, at time.Time) error {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return err
	}
	if err := queries.MaterializeRealtimeDocument(ctx, sqlc.MaterializeRealtimeDocumentParams{
		Kind: string(ref.Kind), DocumentID: id, Generation: generation, Owed: owed,
		At: pgtype.Timestamptz{Time: at, Valid: true},
	}); err != nil {
		return realtimeFailed("starting the document", err)
	}
	return nil
}

// AppendHeld takes the next place for a writer of the document's generation.
func (RealtimeRepository) AppendHeld(
	ctx context.Context, ref realtime.Ref, held int64, data []byte, author shared.ID, at time.Time,
) (int64, bool, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return 0, false, err
	}
	stamp := pgtype.Timestamptz{Time: at, Valid: true}
	seq, err := queries.AdvanceHeldRealtimeHead(ctx, sqlc.AdvanceHeldRealtimeHeadParams{
		At: stamp, Kind: string(ref.Kind), DocumentID: id, Held: held,
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return 0, false, nil
	case err != nil:
		return 0, false, realtimeFailed("taking the next place", err)
	}
	if err := insertUpdate(ctx, queries, ref, id, realtime.Update{Seq: seq, Data: data, AuthorID: author, At: at}); err != nil {
		return 0, false, err
	}
	return seq, true, nil
}

// Seed stores the generation's first state as its snapshot; no update row is written for it.
func (RealtimeRepository) Seed(
	ctx context.Context, ref realtime.Ref, held int64, state []byte, at time.Time,
) (int64, bool, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return 0, false, err
	}
	seq, err := queries.SeedRealtimeDocument(ctx, sqlc.SeedRealtimeDocumentParams{
		At: pgtype.Timestamptz{Time: at, Valid: true}, Kind: string(ref.Kind), DocumentID: id, Held: held,
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return 0, false, nil
	case err != nil:
		return 0, false, realtimeFailed("taking the seed's place", err)
	}
	if err := insertSnapshot(ctx, queries, ref, id, realtime.Snapshot{UpToSeq: seq, State: state, At: at}); err != nil {
		return 0, false, err
	}
	return seq, true, nil
}

// Reset starts a new generation and supersedes the snapshots of those before it.
func (RealtimeRepository) Reset(
	ctx context.Context, ref realtime.Ref, generation int64, owed bool, cause realtime.Cause, at time.Time,
) (int64, bool, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return 0, false, err
	}
	stamp := pgtype.Timestamptz{Time: at, Valid: true}
	base, err := queries.ResetRealtimeDocument(ctx, sqlc.ResetRealtimeDocumentParams{
		Kind: string(ref.Kind), DocumentID: id, Generation: generation, Owed: owed, At: stamp, Cause: string(cause),
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return 0, false, nil
	case err != nil:
		return 0, false, realtimeFailed("starting a generation", err)
	}
	if err := supersedeSnapshots(ctx, queries, ref, id, base+1, stamp); err != nil {
		return 0, false, err
	}
	return base, true, nil
}

// EraseHistory removes the updates and snapshots up to a base.
func (RealtimeRepository) EraseHistory(ctx context.Context, ref realtime.Ref, base int64) error {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return err
	}
	if err := queries.EraseRealtimeUpdates(ctx, sqlc.EraseRealtimeUpdatesParams{
		Kind: string(ref.Kind), DocumentID: id, Base: base,
	}); err != nil {
		return realtimeFailed("erasing the earlier updates", err)
	}
	if err := queries.EraseRealtimeSnapshots(ctx, sqlc.EraseRealtimeSnapshotsParams{
		Kind: string(ref.Kind), DocumentID: id, Base: base,
	}); err != nil {
		return realtimeFailed("erasing the earlier snapshots", err)
	}
	return nil
}

// Snapshot answers the latest snapshot past a base.
func (RealtimeRepository) Snapshot(ctx context.Context, ref realtime.Ref, base int64) (realtime.Snapshot, bool, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return realtime.Snapshot{}, false, err
	}
	row, err := queries.LatestRealtimeSnapshot(ctx, sqlc.LatestRealtimeSnapshotParams{
		Kind: string(ref.Kind), DocumentID: id, Base: base,
	})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return realtime.Snapshot{}, false, nil
	case err != nil:
		return realtime.Snapshot{}, false, realtimeFailed("reading the snapshot", err)
	}
	return realtime.Snapshot{UpToSeq: row.UpToSeq, State: row.State, At: timeFrom(row.CreatedAt)}, true, nil
}

// Since answers the updates after a place, oldest first.
func (RealtimeRepository) Since(ctx context.Context, ref realtime.Ref, after int64, limit int) ([]realtime.Update, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return nil, err
	}
	rows, err := queries.RealtimeUpdatesSince(ctx, sqlc.RealtimeUpdatesSinceParams{
		Kind: string(ref.Kind), DocumentID: id, After: after,
		Batch: int32(limit), //nolint:gosec // bounded by realtime.MaxOpenUpdates
	})
	if err != nil {
		return nil, realtimeFailed("reading the updates", err)
	}
	return mapRows(rows, func(row sqlc.RealtimeUpdatesSinceRow) (realtime.Update, error) {
		author, err := optionalID(row.AuthorID)
		if err != nil {
			return realtime.Update{}, err
		}
		return realtime.Update{Seq: row.Seq, Data: row.Data, AuthorID: author, At: timeFrom(row.CreatedAt)}, nil
	})
}

// StoreSnapshot writes the snapshot of a document of generation 0 and marks the one it replaces.
// The updates it covers are not touched: an update at or below a snapshot's place is compacted by
// that (migration 0361).
func (r RealtimeRepository) StoreSnapshot(ctx context.Context, ref realtime.Ref, snapshot realtime.Snapshot) (bool, error) {
	return r.StoreSnapshotHeld(ctx, ref, 0, snapshot)
}

// StoreSnapshotHeld is StoreSnapshot for a writer of one generation.
func (RealtimeRepository) StoreSnapshotHeld(
	ctx context.Context, ref realtime.Ref, held int64, snapshot realtime.Snapshot,
) (bool, error) {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return false, err
	}
	moved, err := queries.AdvanceRealtimeSnapshot(ctx, sqlc.AdvanceRealtimeSnapshotParams{
		UpToSeq: snapshot.UpToSeq, At: pgtype.Timestamptz{Time: snapshot.At, Valid: true},
		Kind: string(ref.Kind), DocumentID: id, Held: held,
	})
	if err != nil {
		return false, realtimeFailed("moving the snapshot mark", err)
	}
	if moved == 0 {
		return false, nil
	}
	return true, insertSnapshot(ctx, queries, ref, id, snapshot)
}

func insertUpdate(
	ctx context.Context, queries *sqlc.Queries, ref realtime.Ref, id pgtype.UUID, update realtime.Update,
) error {
	authorID, err := optionalUUID(update.AuthorID)
	if err != nil {
		return err
	}
	if err := queries.InsertRealtimeUpdate(ctx, sqlc.InsertRealtimeUpdateParams{
		Kind: string(ref.Kind), DocumentID: id, Seq: update.Seq, Data: update.Data, AuthorID: authorID,
		At: pgtype.Timestamptz{Time: update.At, Valid: true},
	}); err != nil {
		return realtimeFailed("writing the update", err)
	}
	return nil
}

func insertSnapshot(
	ctx context.Context, queries *sqlc.Queries, ref realtime.Ref, id pgtype.UUID, snapshot realtime.Snapshot,
) error {
	stamp := pgtype.Timestamptz{Time: snapshot.At, Valid: true}
	if err := queries.InsertRealtimeSnapshot(ctx, sqlc.InsertRealtimeSnapshotParams{
		Kind: string(ref.Kind), DocumentID: id, UpToSeq: snapshot.UpToSeq, State: snapshot.State, At: stamp,
	}); err != nil {
		return realtimeFailed("writing the snapshot", err)
	}
	return supersedeSnapshots(ctx, queries, ref, id, snapshot.UpToSeq, stamp)
}

func supersedeSnapshots(
	ctx context.Context, queries *sqlc.Queries, ref realtime.Ref, id pgtype.UUID, before int64, at pgtype.Timestamptz,
) error {
	if err := queries.SupersedeRealtimeSnapshots(ctx, sqlc.SupersedeRealtimeSnapshotsParams{
		At: at, Kind: string(ref.Kind), DocumentID: id, UpToSeq: before,
	}); err != nil {
		return realtimeFailed("superseding the older snapshots", err)
	}
	return nil
}

// Erase removes the document whole.
func (RealtimeRepository) Erase(ctx context.Context, ref realtime.Ref) error {
	queries, id, err := realtimeOpen(ctx, ref)
	if err != nil {
		return err
	}
	if err := queries.EraseRealtimeDocument(ctx, sqlc.EraseRealtimeDocumentParams{Kind: string(ref.Kind), DocumentID: id}); err != nil {
		return realtimeFailed("erasing the document", err)
	}
	return nil
}

// CountExpired counts the updates a snapshot older than the cutoff covers, those of a generation
// ended before it, and the snapshots superseded before it.
func (RealtimeRepository) CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	stamp := pgtype.Timestamptz{Time: cutoff, Valid: true}
	bound := int32(ceiling) //nolint:gosec // the sweep's batch size
	updates, err := queries.CountExpiredRealtimeUpdates(ctx, sqlc.CountExpiredRealtimeUpdatesParams{Cutoff: stamp, Ceiling: bound})
	if err != nil {
		return 0, realtimeFailed("counting the expired updates", err)
	}
	snapshots, err := queries.CountExpiredRealtimeSnapshots(ctx, sqlc.CountExpiredRealtimeSnapshotsParams{Cutoff: stamp, Ceiling: bound})
	if err != nil {
		return 0, realtimeFailed("counting the expired snapshots", err)
	}
	return min(int(updates)+int(snapshots), ceiling), nil
}

// DeleteExpired removes up to a batch of each.
func (RealtimeRepository) DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	stamp := pgtype.Timestamptz{Time: cutoff, Valid: true}
	bound := int32(batch) //nolint:gosec // the sweep's batch size
	updates, err := queries.DeleteExpiredRealtimeUpdates(ctx, sqlc.DeleteExpiredRealtimeUpdatesParams{Cutoff: stamp, Batch: bound})
	if err != nil {
		return 0, realtimeFailed("removing the expired updates", err)
	}
	snapshots, err := queries.DeleteExpiredRealtimeSnapshots(ctx, sqlc.DeleteExpiredRealtimeSnapshotsParams{Cutoff: stamp, Batch: bound})
	if err != nil {
		return 0, realtimeFailed("removing the expired snapshots", err)
	}
	return int(updates + snapshots), nil
}

func realtimeOpen(ctx context.Context, ref realtime.Ref) (*sqlc.Queries, pgtype.UUID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, pgtype.UUID{}, err
	}
	id, err := uuidOf(ref.ID)
	if err != nil {
		return nil, pgtype.UUID{}, err
	}
	return queries, id, nil
}

func realtimeFailed(what string, err error) error {
	return shared.ErrUnavailable.WithDetail("postgres.query_failed").WithCause(fmt.Errorf("%s: %w", what, err))
}

var (
	_ realtimerepo.Documents = RealtimeRepository{}
	_ realtimerepo.History   = RealtimeRepository{}
)
