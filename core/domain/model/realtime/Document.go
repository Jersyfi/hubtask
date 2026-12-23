// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package realtime is the live document (F-8): a document edited by several people at once, held
// as an append-only log of CRDT updates, a snapshot that compacts it, and the awareness the
// editors share while connected (offline-sync.md §13).
//
// The server never merges an update. The format is the editors' CRDT update, and merging is the
// clients': two updates applied in any order give the same document. The realtime service reads
// only what an update covers (its Coverage), to refuse one the editors could not read and a
// snapshot that lacks part of the log. What the
// server decides is who may read and write which document, the order it hands updates out in,
// how large one may be, and when the history behind a snapshot may go.
package realtime

import (
	"regexp"
	"strconv"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Kind names what a document is (a page, a whiteboard). Each kind is registered by the step that
// builds it, with the place its documents are judged at.
type Kind string

var kindPattern = regexp.MustCompile(`^[a-z][a-z_]{1,31}$`)

// Valid reports whether the kind is spelt as the store accepts it.
func (k Kind) Valid() bool { return kindPattern.MatchString(string(k)) }

// Ref names one document.
type Ref struct {
	Kind Kind
	ID   shared.ID
}

// NewRef checks what the database constrains, before the database has to.
func NewRef(kind string, id shared.ID) (Ref, error) {
	ref := Ref{Kind: Kind(kind), ID: id}
	if !ref.Kind.Valid() {
		return Ref{}, shared.ErrValidation.WithDetail("realtime.kind_invalid").
			WithFields(shared.FieldError{Path: "/kind", Code: "realtime.kind_invalid"})
	}
	if id.IsZero() {
		return Ref{}, shared.ErrValidation.WithDetail("realtime.document_required").
			WithFields(shared.FieldError{Path: "/document_id", Code: "realtime.document_required"})
	}
	return ref, nil
}

// The bounds. An update is one person's keystrokes since the last one sent, a paste at most; a
// snapshot is the whole document. Both are bounded so that one connection cannot fill the store,
// and awareness - a cursor, a selection, a name - far below either.
const (
	MaxUpdateBytes    = 1 << 20
	MaxSnapshotBytes  = 16 << 20
	MaxAwarenessBytes = 16 << 10
	// CompactAfter is how many updates past the snapshot make the server ask a writer for a new
	// one: the cost of opening a document is the snapshot and the updates after it.
	CompactAfter = 500
	// MaxOpenUpdates bounds what one opening reads; a log longer than that past its snapshot is
	// answered in pages and compaction is asked for.
	MaxOpenUpdates = 2000
	// BacklogAlarm is a log that five rounds of asking left uncompacted: a writer that does not
	// answer 101, or none connected. The server cannot merge on its own (no CRDT in Go,
	// offline-sync.md SY-F), so it is counted for an alert (A-24) before reconnects slow down.
	BacklogAlarm = 5 * CompactAfter
	// MaxUncompacted refuses new updates until a snapshot comes: refusal instead of a log that
	// grows without bound. A writer's snapshot is its whole state, the refused words included.
	MaxUncompacted = 10 * CompactAfter
)

// Update is one CRDT update as the log keeps it: its place in the document's order, the bytes as
// the editor sent them, who sent them and when. Author is empty once the account is gone.
type Update struct {
	Seq      int64
	Data     []byte
	AuthorID shared.ID
	At       time.Time
}

// CheckUpdate bounds an update before it is stored.
func CheckUpdate(data []byte) error {
	switch {
	case len(data) == 0:
		return shared.ErrValidation.WithDetail("realtime.update_empty")
	case len(data) > MaxUpdateBytes:
		return shared.ErrValidation.WithDetail("realtime.update_too_large").
			WithParams(map[string]string{"max": strconv.Itoa(MaxUpdateBytes)})
	}
	return nil
}

// IsEmptyUpdate reports the editors' encoding of nothing: no item and no deletion. An equal
// document's difference is that only while nothing was ever deleted in it; afterwards it still
// names every deletion.
func IsEmptyUpdate(data []byte) bool { return len(data) == 2 && data[0] == 0 && data[1] == 0 }

// CheckSeed bounds a generation's seed, which is stored as its snapshot. An empty page's is the
// encoding of an empty document, which IsEmptyUpdate names.
func CheckSeed(state []byte) error { return checkState(state) }

// Snapshot is the document merged up to an update: what a writer encoded from its own state, so
// that opening the document reads one value and the updates after it instead of the whole log.
type Snapshot struct {
	UpToSeq int64
	State   []byte
	At      time.Time
}

// CheckSnapshot bounds a snapshot against the document's head: it can only cover what was there.
func CheckSnapshot(snapshot Snapshot, head, current int64) error {
	if err := checkState(snapshot.State); err != nil {
		return err
	}
	switch {
	case snapshot.UpToSeq < 1 || snapshot.UpToSeq > head:
		return shared.ErrValidation.WithDetail("realtime.snapshot_beyond_head").
			WithParams(map[string]string{"head": strconv.FormatInt(head, 10)})
	case snapshot.UpToSeq <= current:
		// An older snapshot than the one held covers less; a second one at the same update says
		// nothing new. Either is a writer that raced another, and the first one stands.
		return shared.ErrVersionConflict.WithDetail("realtime.snapshot_superseded")
	}
	return nil
}

// checkState bounds a whole document's state, as a snapshot and as a seed.
func checkState(state []byte) error {
	switch {
	case len(state) == 0:
		return shared.ErrValidation.WithDetail("realtime.snapshot_empty")
	case len(state) > MaxSnapshotBytes:
		return shared.ErrValidation.WithDetail("realtime.snapshot_too_large").
			WithParams(map[string]string{"max": strconv.Itoa(MaxSnapshotBytes)})
	}
	return nil
}

// Cause is what started a document's generation.
type Cause string

// The doors that replace what a document holds.
const (
	CauseRestore Cause = "restore"
	CauseDiscard Cause = "discard"
	CauseImport  Cause = "import"
	CauseErasure Cause = "erasure"
)

// Head is where a document's log stands: the last update, the one its snapshot covers, and the
// generation both belong to (offline-sync.md §13). The zero Head is a document never written.
type Head struct {
	Seq         int64
	SnapshotSeq int64
	// Exists is false where the store holds no row of the document.
	Exists bool
	// Generation is 0 for every document made before generations were kept; every other is drawn.
	Generation int64
	// BaseSeq is the last place of the generations before: nothing at or below it is handed out.
	BaseSeq int64
	// SeedOwed is a generation whose text no writer has brought into the document yet.
	SeedOwed bool
	// Cause is what started the generation; empty for a document's first.
	Cause Cause
}

// MaxGeneration is the largest generation drawn: the largest integer a client holds exactly.
const MaxGeneration int64 = 1<<53 - 1

// Unwritten is what a connection holds of a document the store had no row of when it opened, and
// that it has not written since. Every other connection holds a generation, 0 where none was told.
const Unwritten int64 = -1

// Stated is what a client says its document holds when it opens a connection. The zero value is a
// client that says nothing: one built before generations were kept.
type Stated struct {
	kind       statedKind
	generation int64
}

type statedKind int

const (
	statedNothing statedKind = iota
	statedNone
	statedKnown
	statedLegacy
)

// StatedNone is an empty document.
func StatedNone() Stated { return Stated{kind: statedNone} }

// StatedKnown is a document the server handed out at a generation.
func StatedKnown(generation int64) Stated { return Stated{kind: statedKnown, generation: generation} }

// StatedLegacy is a document filled while no generation was told.
func StatedLegacy() Stated { return Stated{kind: statedLegacy} }

// Unannounced reports a client that said nothing.
func (s Stated) Unannounced() bool { return s.kind == statedNothing }

// Admits reports whether what the client's document holds may be joined with what the store holds:
// everything else would bring a generation's words into another.
//
// A legacy document is joined with generation 0, and it may be the first text of a document that
// never held anything - but only where the text the owner holds is blank. A page with a text is
// seeded from that text: its row may be missing because an erasure removed it, and the device's
// words would bring back what was erased.
func (h Head) Admits(stated Stated, blank bool) bool {
	switch stated.kind {
	case statedNone:
		return true
	case statedKnown:
		return h.Exists && h.Generation == stated.generation && !h.SeedOwed
	case statedLegacy:
		return h.Generation == 0 || (h.Seq == 0 && h.Cause == "" && blank)
	default:
		return h.Generation == 0
	}
}

// Save is what a write of the owner's text says of the live document it was written in: the
// generation, where it names one, and whether a first-party client sent it. The zero value is a
// script's write.
type Save struct {
	Generation *int64
	FirstParty bool
}

// AdmitsSave reports whether a write of the owner's text may be stored: one that names a generation
// only while that generation stands and holds its text, a first-party client's that names none only
// at generation 0. A script's always is: it says what the text is, not what an editor still holds.
func (h Head) AdmitsSave(save Save) bool {
	if save.Generation != nil {
		return h.Exists && h.Generation == *save.Generation && !h.SeedOwed
	}
	return !save.FirstParty || h.Generation == 0
}

// Covered is the place up to which nothing of the log is handed out: the snapshot's, or the base
// of the generation where it has no snapshot yet.
func (h Head) Covered() int64 { return max(h.SnapshotSeq, h.BaseSeq) }

// CompactionDue reports whether the log has grown far enough past its snapshot that a writer
// should send a new one.
func (h Head) CompactionDue() bool { return h.Backlog() >= CompactAfter }

// Backlog is how many updates of the generation follow its snapshot.
func (h Head) Backlog() int64 { return h.Seq - h.Covered() }

// Overdue reports a log asked for a snapshot five rounds over without one (BacklogAlarm).
func (h Head) Overdue() bool { return h.Backlog() >= BacklogAlarm }

// CheckAppend refuses one more update to a log at MaxUncompacted.
func (h Head) CheckAppend() error {
	if h.Backlog() >= MaxUncompacted {
		return shared.ErrConflict.WithDetail("realtime.compaction_overdue").
			WithParams(map[string]string{"max": strconv.Itoa(MaxUncompacted)})
	}
	return nil
}

// CheckAwareness bounds one awareness message, which is relayed and never stored.
func CheckAwareness(data []byte) error {
	if len(data) == 0 || len(data) > MaxAwarenessBytes {
		return shared.ErrValidation.WithDetail("realtime.awareness_invalid").
			WithParams(map[string]string{"max": strconv.Itoa(MaxAwarenessBytes)})
	}
	return nil
}
