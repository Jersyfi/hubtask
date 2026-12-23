// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package media declares what the media use cases need from storage of the *records* - the rows
// beside the bytes. The bytes themselves go through core/port/storage; splitting the two is what
// keeps every byte operation outside a database transaction
// (observability-reliability.md §8).
//
// As everywhere in this layer, no method takes a tenant: the unit of work carries it, and row
// level security compares it (ADR-0010).
package media

import (
	"context"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Orphan is one object the reconciliation decided to remove: the row's identity and where its
// bytes live, which is everything the purge job needs without a read of its own.
type Orphan struct {
	ID         shared.ID
	StorageKey string
}

// Thresholds are the two clocks the orphan sweep marks against, as instants rather than as
// durations: the application layer owns the Clock port, and a repository that subtracted a grace
// from a time of its own would be a second clock nobody could fix in a test (arc42 §8.13).
//
// A struct rather than two more parameters, because both are timestamps in the past and a caller
// that swapped them would compile, run, and mark the wrong rows.
type Thresholds struct {
	// Unreferenced is how far back a READY object must have stopped being pointed at. An object
	// is unreferenced between its confirmation and the first thing that uses it, and again between
	// a detachment and the next attachment; neither is evidence that it is garbage.
	Unreferenced time.Time
	// Pending is how far back a staging must have been made for nobody's confirmation to count as
	// abandonment.
	Pending time.Time
}

// Revival is what a pass's revival did: the rows that came back, and how many marked rows stay
// marked although something still names them - a file nobody can open, counted for an operator.
type Revival struct {
	Revived []shared.ID
	Kept    int
}

// Census is the instance journal's record of the releases whose servers recount every reference,
// which is what bounds the revival: no table names the running servers.
type Census interface {
	// Counted records that a server of this release recounted, unless a record of it stands.
	Counted(ctx context.Context, id shared.ID, release string, at time.Time) error
	// CountedEverywhere answers the first record of the second release that recounted, and false
	// while only one has.
	CountedEverywhere(ctx context.Context) (time.Time, bool, error)
}

// ItemRef is one item a media object serves, with the collection its authorisation path starts
// from.
type ItemRef struct {
	ItemID       shared.ID
	CollectionID shared.ID
}

// Holder is one place that holds a media object - an entry, a board, a page or an inventory object
// - and the scope the right to change it is asked at: the entry's collection, or the hub of the
// others.
type Holder struct {
	Kind    string
	ID      shared.ID
	ScopeID shared.ID
}

// Name is the holder as a place is named to the editing door and in the first place:
// `item:<id>`, `whiteboard:<id>`, `page:<id>` or `ci:<id>`.
func (h Holder) Name() string { return h.Kind + ":" + h.ID.String() }

// Placements reads where a media object is held, for the editing door's question (UC-MED-06).
type Placements interface {
	// Holders returns the place the object was first put - empty where no placement since the
	// column arrived named one - and every place that holds it now, bounded.
	Holders(ctx context.Context, mediaID shared.ID) (string, []Holder, error)
}

// ObjectPage is one page of media objects, oldest upload first.
type ObjectPage struct {
	Objects []media.Object
	Info    repository.PageInfo
}

// Objects stores the media records.
type Objects interface {
	// Insert stages a new object.
	Insert(ctx context.Context, object media.Object) error

	// Find returns the object, marked or not, or ErrNotFound. Whether a marked object may still
	// be served is the domain's question.
	Find(ctx context.Context, id shared.ID) (media.Object, error)

	// Seal writes the confirmation: PENDING becomes object.Status - READY, or PENDING_SCAN where
	// the scanner could not answer - with the judged type and the measured size. Zero rows matched - already READY, marked, gone - comes back as ErrConflict, and the
	// caller reads the row again to answer from what is there.
	Seal(ctx context.Context, object media.Object) error

	// Held returns up to batch live objects held for a scan, oldest first.
	Held(ctx context.Context, batch int) ([]media.Object, error)

	// Settle writes a scan's verdict on a held object - READY or INFECTED, as object.Status says.
	// One no longer held, marked or gone comes back as ErrConflict.
	Settle(ctx context.Context, object media.Object) error

	// Claim counts one more reference in the transaction that writes it, and clears the stamp of
	// the object's last zero. An object marked for deletion is refused with media.not_found
	// (UC-MED-03): the one way a placement counts.
	Claim(ctx context.Context, id shared.ID) error

	// AdjustRefCount moves the counter by delta, floored at zero: a dropped reference's delta of
	// -1, as an added one is a Claim. The reconciliation's recount keeps the counter honest.
	AdjustRefCount(ctx context.Context, id shared.ID, delta int) error

	// MarkDeleted marks an unreferenced, live object for the reconciliation to remove, and
	// reports whether it matched - a referenced object never does.
	MarkDeleted(ctx context.Context, id shared.ID, at time.Time) (bool, error)

	// LockBatch locks up to size of the workspace's rows after the identifier given, live and
	// marked, in ascending id order, and answers them in that order; a zero after starts at the
	// first. A pass's batch moves only these rows, in the transaction that locked them.
	LockBatch(ctx context.Context, after shared.ID, size int) ([]shared.ID, error)

	// Recount makes the counters of the live rows among ids what the references say, and records
	// against every row that reaches zero since when nothing has pointed at it - keeping the first
	// such moment rather than the latest, and clearing it again when a reference appears.
	Recount(ctx context.Context, ids []shared.ID, now time.Time) error

	// MarkOrphans marks, among ids, what nothing references and has not for long enough: READY
	// rows unreferenced since before before.Unreferenced, and PENDING rows staged before
	// before.Pending that nobody ever confirmed.
	MarkOrphans(ctx context.Context, ids []shared.ID, now time.Time, before Thresholds) (int, error)

	// Revive brings back every marked row among ids something still names that was marked after
	// countedEverywhere, and answers it with the marked rows that stay named. A nil moment brings
	// nothing back (owner's point 2 of the concept Open items, data-protection.md §5).
	Revive(ctx context.Context, ids []shared.ID, countedEverywhere *time.Time) (Revival, error)

	// TakeOrphans returns up to batch marked rows whose grace ended before markedBefore and that
	// nothing names.
	TakeOrphans(ctx context.Context, markedBefore time.Time, batch int) ([]Orphan, error)

	// RemoveRows deletes the records among ids that are still marked, for good, and answers those
	// that went. The journal entries are the caller's to write for them, in the same transaction
	// (ADR-0020 §6).
	RemoveRows(ctx context.Context, ids []shared.ID) ([]shared.ID, error)

	// ReferencingItems returns the items the object serves - covers and attachments - bounded,
	// for the authorisation question.
	ReferencingItems(ctx context.Context, mediaID shared.ID) ([]ItemRef, error)

	// ReferencingBoards returns the hubs of the boards that draw the object and are not trashed,
	// bounded, for the authorisation question (UC-CNV-08).
	ReferencingBoards(ctx context.Context, mediaID shared.ID) ([]shared.ID, error)

	// HeldByWhiteboardTemplate answers whether a living whiteboard template of the workspace holds
	// the object, which makes it readable by every member, as the template is (UC-CNV-12).
	HeldByWhiteboardTemplate(ctx context.Context, mediaID shared.ID) (bool, error)

	// ReferencingPages returns the pages that hold the object and are not trashed, bounded, for
	// the authorisation question the Knowledge context answers (UC-DOC-14).
	ReferencingPages(ctx context.Context, mediaID shared.ID) ([]shared.ID, error)

	// ServesAvatar answers whether some account shows the object as its picture - which makes it
	// readable by every member, as the name beside it is.
	ServesAvatar(ctx context.Context, mediaID shared.ID) (bool, error)

	// ServesWorkspace answers whether the workspace shows the object as one of its own pictures -
	// which makes it readable by every member, as the header that draws it is.
	ServesWorkspace(ctx context.Context, mediaID shared.ID) (bool, error)

	// ServedDesks returns the live collections that show the object as their desk's logo, bounded,
	// for the authorisation question: whoever may raise a request there may read it.
	ServedDesks(ctx context.Context, mediaID shared.ID) ([]shared.ID, error)

	// ListForItem returns one page of an item's attachments as media objects.
	ListForItem(ctx context.Context, itemID shared.ID, page repository.Page) (ObjectPage, error)
}

// Attachments maintains which items carry which objects, and the tags that decide it after a
// merge.
//
// The same two-tables-behind-one-interface as ItemLabels, and for the same reason: `item_attachment`
// is the link every read goes through and `set_element` is the OR-set tag that survives an offline
// merge (offline-sync.md §4.2). Writing one without the other is the failure mode - a link with no
// tag merges as last writer wins and loses a concurrent change - so neither is separately callable.
type Attachments interface {
	// Add links the object to the item, records the addition's tag, and reports whether the link
	// is new - attaching what is attached succeeds and reports false, so the caller does not raise
	// the reference count twice. The tag is written either way, so that the decision merges.
	Add(ctx context.Context, itemID, mediaID shared.ID, tag shared.HLC) (bool, error)

	// Remove unlinks, records the removal's tag, and reports whether there was a link. The tag is
	// written either way: a device that detaches something this replica never saw attached has
	// still made a decision another replica has to merge against.
	Remove(ctx context.Context, itemID, mediaID shared.ID, tag shared.HLC) (bool, error)

	// MediaIDs returns the identifiers an item carries, stably ordered.
	MediaIDs(ctx context.Context, itemID shared.ID) ([]shared.ID, error)

	// Elements returns every tag of one item's attachment set: what a merge compares a client's
	// tags against.
	Elements(ctx context.Context, itemID shared.ID) ([]work.SetElement, error)
}

// BoardFiles is the files placed on a whiteboard, read a page at a time.
type BoardFiles interface {
	// ListForBoard returns one page of a board's files that are not deleted, by their id.
	ListForBoard(ctx context.Context, boardID shared.ID, page repository.Page) (ObjectPage, error)
}

// CiFiles is the files an inventory object holds (migration 0434). An object's files are a plain
// set: inventory writing is online-only, so there is no tag to merge on.
type CiFiles interface {
	// AttachToCi links the object to the inventory object and reports whether the link is new.
	AttachToCi(ctx context.Context, ciID, mediaID shared.ID) (bool, error)
	// DetachFromCi unlinks and reports whether there was a link.
	DetachFromCi(ctx context.Context, ciID, mediaID shared.ID) (bool, error)
	// CiMediaIDs returns the identifiers an inventory object holds, stably ordered.
	CiMediaIDs(ctx context.Context, ciID shared.ID) ([]shared.ID, error)
	// CountCiMedia counts them.
	CountCiMedia(ctx context.Context, ciID shared.ID) (int, error)
	// ListForCi returns one page of an inventory object's files, oldest upload first.
	ListForCi(ctx context.Context, ciID shared.ID, page repository.Page) (ObjectPage, error)
	// ReferencingCis returns the hubs of the inventory objects that hold the object, bounded, for
	// the authorisation question.
	ReferencingCis(ctx context.Context, mediaID shared.ID) ([]shared.ID, error)
}

// Version is one save a document server made of a file: its number, the object keeping the bytes
// the file had before it, who saved and when (UC-MED-06).
type Version struct {
	Number         int
	EarlierMediaID shared.ID
	SavedBy        shared.ID
	SavedAt        time.Time
}

// Save is one PutFile written down: the file keeps its id and takes the new bytes, and Earlier -
// a READY object of its own - keeps the bytes it had.
type Save struct {
	Earlier     media.Object
	StorageKey  string
	ContentType string
	ByteSize    int64
	SavedBy     shared.ID
	SavedAt     time.Time
}

// Wopi stores what the WOPI host keeps: the workspace's document server, the lock on a file and
// a file's versions.
type Wopi interface {
	// DocumentServer answers the workspace's choice; none when nothing is set.
	DocumentServer(ctx context.Context) (media.DocumentServerChoice, error)

	// SetDocumentServer writes the choice; NONE removes it.
	SetDocumentServer(ctx context.Context, choice media.DocumentServerChoice, setBy shared.ID, at time.Time) error

	// Lock answers the lock row of a file, expired or not; nil when there is none.
	Lock(ctx context.Context, mediaID shared.ID) (*media.Lock, error)

	// PutLock writes the lock a document server took or renewed.
	PutLock(ctx context.Context, mediaID shared.ID, lock media.Lock) error

	// DropLock removes the lock.
	DropLock(ctx context.Context, mediaID shared.ID) error

	// SaveVersion writes a save and answers its number. ErrNotFound for a file that is gone or
	// not READY.
	SaveVersion(ctx context.Context, mediaID shared.ID, save Save) (int, error)

	// Versions lists a file's saves, newest first, bounded.
	Versions(ctx context.Context, mediaID shared.ID) ([]Version, error)
}
