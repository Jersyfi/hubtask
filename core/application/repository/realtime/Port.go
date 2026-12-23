// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package realtime is the storage port of live documents (F-8, offline-sync.md §13). Every method
// runs inside the caller's transaction, under the tenant it names (rule 3).
package realtime

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Documents stores each document's update log and its snapshots.
type Documents interface {
	// Append writes the update as the document's next one, creating the document on its first,
	// and answers the place it was given. The head is locked for the transaction, so two writers
	// of one document are ordered and never share a place.
	Append(ctx context.Context, ref realtime.Ref, data []byte, author shared.ID, at time.Time) (int64, error)

	// Head answers where the document's log stands; a document never written stands at zero.
	Head(ctx context.Context, ref realtime.Ref) (realtime.Head, error)

	// Materialize writes the head of a document that has none, at a drawn generation; a document
	// that has one is left as it stands.
	Materialize(ctx context.Context, ref realtime.Ref, generation int64, owed bool, at time.Time) error

	// AppendHeld is Append for a writer of one generation, on a document that has a head. False is
	// a generation that is not the document's, or that still owes its seed: nothing is written.
	AppendHeld(
		ctx context.Context, ref realtime.Ref, held int64, data []byte, author shared.ID, at time.Time,
	) (seq int64, stored bool, err error)

	// Seed stores the generation's first state as its snapshot, at the first place after the base,
	// and clears what it owed. False is another generation, or one already seeded: of two seeds the
	// first is stored.
	Seed(ctx context.Context, ref realtime.Ref, held int64, state []byte, at time.Time) (seq int64, stored bool, err error)

	// Reset starts a new generation after everything the log holds, creating the head where there
	// is none, supersedes the snapshots before it and answers its base. False is a generation equal
	// to the one held: nothing is written, and the caller draws again.
	Reset(
		ctx context.Context, ref realtime.Ref, generation int64, owed bool, cause realtime.Cause, at time.Time,
	) (base int64, reset bool, err error)

	// EraseHistory removes the updates and snapshots up to a base at once, where an erasure may
	// not leave them to retention.
	EraseHistory(ctx context.Context, ref realtime.Ref, base int64) error

	// Snapshot answers the latest snapshot past a generation's base; found false when it has none.
	Snapshot(ctx context.Context, ref realtime.Ref, base int64) (realtime.Snapshot, bool, error)

	// Since answers the updates after a place, oldest first, at most limit.
	Since(ctx context.Context, ref realtime.Ref, after int64, limit int) ([]realtime.Update, error)

	// StoreSnapshot writes a snapshot and marks the updates it covers as compacted at the moment,
	// and the snapshot it replaces as superseded. Neither is removed here: the history behind a
	// snapshot goes by retention (DOCUMENT_HISTORY), never by the write that made it redundant.
	// False is a snapshot at or past this one stored meanwhile.
	StoreSnapshot(ctx context.Context, ref realtime.Ref, snapshot realtime.Snapshot) (bool, error)

	// StoreSnapshotHeld is StoreSnapshot for a writer of one generation: false is also a generation
	// that is not the document's.
	StoreSnapshotHeld(ctx context.Context, ref realtime.Ref, held int64, snapshot realtime.Snapshot) (bool, error)

	// Erase removes the document whole: its log, its snapshots and its head. The owning kind
	// calls it in the transaction that purges what the document belongs to.
	Erase(ctx context.Context, ref realtime.Ref) error
}

// History is the retention sweep's view of the store: the compacted updates and superseded
// snapshots older than a cutoff, counted and removed in batches (lifecycle.ExpiringRows).
type History interface {
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
}
