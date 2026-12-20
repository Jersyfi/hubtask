// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package audit declares how the evidence trail is read back.
//
// The writing side is not here. It is `core/port/audit.Sink`, called by every use case inside the
// transaction it belongs to, and keeping the two apart is the same decision the item history makes:
// a single interface would put the reading half in the dependency list of every use case that
// writes, and make each of them look able to read what it must not (audit.md §7).
//
// What is read back is more than what was written. An entry gains its sequence number and its two
// hashes when it is appended, and a reader has to see them: the chain is what `:verify` walks, and
// a record without its hashes could not be checked against anything.
package audit

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	port "github.com/Jersyfi/hubtask/core/port/audit"
)

// Record is one stored entry: what a use case wrote, and what the chain added to it.
//
// The entry is the port's own type rather than a copy of its fields. Verification recomputes the
// hash over exactly the bytes the sink hashed, so the shape a verifier reads has to be the shape
// the writer wrote - two structurally identical types would agree until somebody added a field to
// one of them (infrastructure/audit.Canonical).
type Record struct {
	ID    shared.ID
	Seq   int64
	Entry port.Entry
	// PrevHash is the hash of the entry before this one in this tenant's chain, and is empty for
	// the first entry there has ever been. Empty rather than absent is the difference between the
	// start of a chain and a chain somebody truncated, which is why it is read back at all.
	PrevHash []byte
	Hash     []byte
}

// Filter is what a caller asks the trail for (audit.md §5).
//
// Every field is optional and every one of them narrows. The zero filter is "everything this
// actor may see", which is the honest default for a trail: an auditor opening it has no idea yet
// what they are looking for.
type Filter struct {
	// From and To bound the period, To exclusive. Zero on either side means unbounded there.
	From, To time.Time
	// ActionPrefix matches a code by its beginning, so that `auth.` is every authentication event
	// and `membership.role_changed` is one kind of event. A prefix rather than a pattern: the
	// codes are a dotted hierarchy, and matching them as patterns would make a caller's `%` a
	// wildcard nobody asked for.
	ActionPrefix string
	// ActionAlso are whole action codes matched besides the prefix: the other names of a renamed
	// action (port.Aliases), so that a search by either name finds both. The application fills it;
	// a caller never names it.
	ActionAlso []string
	// ActorID is who did it. It is also how a member's own events are narrowed to them - the
	// application sets it rather than trusting the request, which is the whole of §5's second row.
	ActorID shared.ID
	// TargetType and TargetID are the object the entry is about. The filter §5 requires and the
	// specification lacked: "what happened to this object" is the question that brings somebody to
	// the trail in the first place.
	TargetType string
	TargetID   shared.ID
	// Outcome is SUCCESS, DENIED or FAILED. Empty is all three.
	Outcome port.Outcome
	// RequestID is the entries of one request: the reference a person quotes from an error
	// answer, which links their ticket to the record. Empty is every request.
	RequestID string
	Page      Page
}

// Page is where to continue and how much to read. The cursor is opaque and adapter-owned
// (api-guidelines.md §4): the application passes back what it was given and never looks inside.
type Page struct {
	Cursor string
	Size   int
}

// PageInfo is the walk's own state, as the contract's page carries it.
type PageInfo struct {
	NextCursor string
	HasMore    bool
}

// RecordPage is one page of the trail.
type RecordPage struct {
	Records []Record
	Info    PageInfo
}

// Period is an interval of the trail, To exclusive. Both ends may be zero, which is unbounded
// there - a verification of "everything there has ever been" is a legitimate question.
type Period struct{ From, To time.Time }

// Anchor is one chain end this tenant exported to an append-only target outside the database
// (audit.md §3, A-2): the sequence number and the hash at it, when, where the copy went, and the
// digest it was written with.
//
// The zero value is what a workspace that never anchored reads. It is asked for all the same,
// because `:verify` proves the chain intact *inside* the database and only an anchor says anything
// against somebody who can rewrite the whole of it - so the answer has to be able to say "nothing
// is sealed" rather than leave the question unasked.
type Anchor struct {
	AnchoredAt time.Time
	LastSeq    int64
	ChainHash  []byte
	// Destination is the backup target the copy was written to, by identifier; Receipt is the
	// digest of the object as written, which is what a read-back is checked against (audit.md §3).
	Destination string
	Receipt     string
}

// IsZero reports whether this tenant has never anchored anything.
func (a Anchor) IsZero() bool { return a.AnchoredAt.IsZero() }

// ChainEnd is where a tenant's chain stands: the highest sequence number and its hash, or zero
// for a trail with nothing in it yet.
type ChainEnd struct {
	LastSeq int64
	Hash    []byte
}

// Anchors writes the one row the trail's package writes beside the trail: what was exported and
// where (audit.md §3). Its own port rather than a method on Trail, whose contract is that it reads.
type Anchors interface {
	Record(ctx context.Context, anchor Anchor) error
}

// Partitions is the duty `0001_init` wrote down and left to whoever came next: a partition of
// `audit_log` created later has to carry its own row level security policy and its own revoked
// grants, because neither is inherited when a partition is addressed directly (audit.md §3).
//
// Its own port beside the trail, because it is not a read of the evidence but maintenance of the
// table it lives in - and because the one thing it must never be is something a use case can
// reach. Nothing in the request path calls it; the leader does, on a schedule.
type Partitions interface {
	// Ensure makes sure the partition covering a month exists and conforms, and answers its name.
	//
	// The empty name is not an error: entries for that month may already be in the default
	// partition, which PostgreSQL will not split out. Moving them is an operator's decision about
	// a table that must not be rewritten casually, and a duty that failed on it every minute
	// would be a duty somebody switches off.
	Ensure(ctx context.Context, month time.Time) (string, error)
}

// Trail reads the entries back.
//
// Read-only, and there is no writing counterpart anywhere in this package. The application role
// holds no UPDATE and no DELETE on `audit_log`, a trigger refuses both, and a port that offered
// either would be a promise this system deliberately cannot keep (audit.md §3).
type Trail interface {
	// Query answers one page, newest first.
	Query(ctx context.Context, filter Filter) (RecordPage, error)

	// Walk hands over every entry of a period, oldest first, one at a time.
	//
	// A callback rather than a slice, for the reason the archive's source is one: a verification
	// over four hundred days is as large as the tenant was busy, and a method returning []Record
	// would read a year of evidence into memory before checking the first link (T-17). What the
	// implementation does behind it is page on the same keyset the list uses - never OFFSET - so
	// that a walk can neither repeat nor skip an entry.
	//
	// An error from yield stops the walk and is returned as it is: a verification that has found
	// its break has no reason to read the rest, and neither has an export whose target has gone.
	Walk(ctx context.Context, period Period, yield func(Record) error) error

	// LatestAnchor answers the last anchored chain end, or the zero anchor.
	LatestAnchor(ctx context.Context) (Anchor, error)

	// ChainEnd answers where the chain stands now: the tail the next entry chains to, which is
	// what an anchor exports.
	ChainEnd(ctx context.Context) (ChainEnd, error)

	// HashAt answers the stored hash at one sequence number, or an error wrapping ErrNotFound.
	// For an anchor outside a walked period to be compared against.
	HashAt(ctx context.Context, seq int64) ([]byte, error)
}

// The outcomes a pass over the trail's months answers (audit.md §3).
const (
	// TrailDropped is a month that went; one per workspace that had entries in it, and one with
	// no workspace for a month that was empty.
	TrailDropped = "dropped"
	// TrailHeld is a month past its period a tenant-wide legal hold keeps whole.
	TrailHeld = "held"
	// TrailDefaultAged is the default partition, which cannot be dropped, with its rows past the
	// period counted.
	TrailDefaultAged = "default_aged"
	// TrailUnreadable is a pass whose owner could not read across workspaces; it dropped nothing.
	TrailUnreadable = "unreadable"
)

// TrailDrop is one line of what a pass over the trail's months did: counts and months, never an
// entry.
type TrailDrop struct {
	Partition string
	Month     time.Time
	Workspace shared.ID
	Entries   int64
	Outcome   string
}

// The outcomes of a move of a month out of the trail's catch-all partition (audit.md §3).
const (
	// TrailMoved is a month whose entries moved into the month's own partition.
	TrailMoved = "moved"
	// TrailLeftOver is a month an entry of a workspace that no longer exists keeps in the
	// catch-all partition: nothing moved and nothing was deleted.
	TrailLeftOver = "left_over"
)

// TrailMove is what one move did: the month, how many entries moved, and the outcome. A zero
// Outcome is nothing to move.
type TrailMove struct {
	Month   time.Time
	Entries int64
	Outcome string
}

// TrailRetention lets the months of the trail past their period go, a partition at a time.
//
// The installation's act, not a workspace's: a month's partition holds every workspace's entries.
type TrailRetention interface {
	DropAged(ctx context.Context, defaultDays int) ([]TrailDrop, error)
	// MoveDefaultMonth moves the oldest month the catch-all partition holds into its own
	// partition, leaving out a month the instance journal records as left over.
	MoveDefaultMonth(ctx context.Context) (TrailMove, error)
}
