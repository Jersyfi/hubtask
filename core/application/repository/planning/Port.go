// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package planning is the storage the planning module's use cases need (M2): a plan's entries as
// the scheduler reads them, a dependency's timing, an entry's scheduling mode, and a plan's
// baselines. Every method runs inside the caller's unit of work, under its tenant (rule 3).
package planning

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/planning"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// PlanEntry is one entry of a plan: its dates, its place in the tree, and its mode.
type PlanEntry struct {
	ID           shared.ID
	ParentID     shared.ID
	CollectionID shared.ID
	HubID        shared.ID
	AssigneeID   shared.ID
	Title        string
	StartAt      *time.Time
	DueAt        *time.Time
	DueDateOnly  bool
	DueTimeZone  string
	Done         bool
	Version      int
	Mode         planning.Mode
	Milestone    bool
	// Type and Level are the entry's shape and its stored level, empty for a system level (D-9).
	Type  work.ItemType
	Level string
}

// EntrySchedule is an entry's mode and milestone mark; no row is MANUAL and no milestone.
type EntrySchedule struct {
	EntryID   shared.ID
	Mode      planning.Mode
	Milestone bool
	UpdatedAt time.Time
	Version   int
}

// Plans reads and writes what scheduling a plan needs.
type Plans interface {
	// Entries returns the plan's entries - a collection's, or a hub's collections' - that are
	// neither trashed nor archived, at most max.
	Entries(ctx context.Context, planID shared.ID, limit int) ([]PlanEntry, error)
	// Schedules returns the stored modes of the entries among the identifiers.
	Schedules(ctx context.Context, entryIDs []shared.ID) (map[shared.ID]EntrySchedule, error)
	// SetSchedule writes an entry's mode and milestone mark.
	SetSchedule(ctx context.Context, schedule EntrySchedule) error
	// SetTiming writes a link's timing, or reports ErrNotFound.
	SetTiming(ctx context.Context, linkID shared.ID, timing planning.Timing) error
}

// Baselines stores a plan's baselines (PLN-04).
type Baselines interface {
	// Count is how many baselines a plan keeps; it holds the plan's ceiling to the end of the
	// transaction, so two baselines taken at once count in turn.
	Count(ctx context.Context, planID shared.ID) (int, error)
	// Take writes the baseline and copies the plan's entries' dates into it at this moment, at
	// most max; it answers how many it copied.
	Take(ctx context.Context, baseline planning.Baseline, limit int) (int, error)
	// List returns a plan's baselines without their entries, the newest first.
	List(ctx context.Context, planID shared.ID) ([]planning.Baseline, error)
	// Find returns a baseline with its entries, or ErrNotFound.
	Find(ctx context.Context, id shared.ID) (planning.Baseline, error)
	// NoticeException marks the first time the plan was found in exception against the baseline;
	// true when this call marked it, false when it was marked before or the baseline is gone.
	NoticeException(ctx context.Context, id shared.ID, at time.Time) (bool, error)
	// Delete removes a baseline, or reports ErrNotFound.
	Delete(ctx context.Context, id shared.ID) error
}

// OpenMembership is the open sprint an entry is in.
type OpenMembership struct {
	EntryID  shared.ID
	SprintID shared.ID
}

// SprintMember is one membership of a sprint with where its entry lives, for judging who may see
// it.
type SprintMember struct {
	planning.SprintEntry
	CollectionID shared.ID
	HubID        shared.ID
}

// MySprint is a running sprint holding entries assigned to one person: its hub, the first of
// those entries - the one the person's reading is judged on - and how many it holds.
type MySprint struct {
	Sprint  planning.Sprint
	HubID   shared.ID
	EntryID shared.ID
	Entries int
}

// Sprints stores sprints, their entries and estimates (PLN-06, PLN-07).
type Sprints interface {
	// Insert writes a planned sprint.
	Insert(ctx context.Context, sprint planning.Sprint) error
	// Update writes a sprint held to the version read, or reports ErrVersionConflict; a second
	// running sprint of one collection is ErrConflict.
	Update(ctx context.Context, sprint planning.Sprint, expected int) error
	// Find returns a sprint outside the trash, or ErrNotFound.
	Find(ctx context.Context, id shared.ID) (planning.Sprint, error)
	// Trashed returns a sprint in the trash, or ErrNotFound.
	Trashed(ctx context.Context, id shared.ID) (planning.Sprint, error)
	// Lock returns a sprint read under its row lock until the transaction ends, or ErrNotFound.
	Lock(ctx context.Context, id shared.ID) (planning.Sprint, error)
	// Count answers how many membership rows a sprint holds, open and past.
	Count(ctx context.Context, sprintID shared.ID) (int, error)
	// ReturnOpen sends every membership of a sprint no outcome reached back to the backlog.
	ReturnOpen(ctx context.Context, sprintID shared.ID) error
	// List returns a collection's sprints, the latest first, of one state or all, at most max.
	List(ctx context.Context, collectionID shared.ID, state planning.SprintState, limit int) ([]planning.Sprint, error)
	// Mine returns the running sprints holding an entry assigned to the account, the soonest to
	// end first, at most limit.
	Mine(ctx context.Context, accountID shared.ID, limit int) ([]MySprint, error)
	// Trash puts a planned sprint in the trash, by whom, and ends its open memberships, or
	// reports ErrNotFound.
	Trash(ctx context.Context, id, by shared.ID, kind shared.ActorKind, at time.Time) error
	// Restore brings a trashed sprint back, or reports ErrNotFound.
	Restore(ctx context.Context, id shared.ID, at time.Time) error
	// Entries returns a sprint's memberships, open and past, at most max.
	Entries(ctx context.Context, sprintID shared.ID, limit int) ([]SprintMember, error)
	// OpenMemberships answers the open sprint each of the entries is in.
	OpenMemberships(ctx context.Context, entryIDs []shared.ID) ([]OpenMembership, error)
	// Add puts an entry into a sprint at a moment, committed when the sprint runs already.
	Add(ctx context.Context, sprintID, entryID shared.ID, at time.Time, committed bool) error
	// Remove takes an entry out of a sprint at a moment; false when it was not in it.
	Remove(ctx context.Context, sprintID, entryID shared.ID, at time.Time) (bool, error)
	// Commit marks every open membership of a sprint as committed.
	Commit(ctx context.Context, sprintID shared.ID) error
	// SetOutcomes records what became of the open entries named at a sprint's close.
	SetOutcomes(ctx context.Context, sprintID shared.ID, outcome planning.SprintOutcome, entryIDs []shared.ID) error
	// SetEstimate writes an entry's estimate.
	SetEstimate(ctx context.Context, estimate planning.Estimate) error
	// ClearEstimate removes an entry's estimate; false when it had none.
	ClearEstimate(ctx context.Context, entryID shared.ID) (bool, error)
	// Estimates returns the estimates of the entries among the identifiers.
	Estimates(ctx context.Context, entryIDs []shared.ID) (map[shared.ID]planning.Estimate, error)
}

// ReleaseMember is one entry of a release with what its notes and a reader's view need.
type ReleaseMember struct {
	EntryID      shared.ID
	AddedAt      time.Time
	Title        string
	TypeName     string
	Done         bool
	CollectionID shared.ID
	HubID        shared.ID
}

// ReleaseMemberState is one entry of a release, done or open, with where it lives: what a list of
// releases counts for its reader.
type ReleaseMemberState struct {
	ReleaseID    shared.ID
	EntryID      shared.ID
	Done         bool
	CollectionID shared.ID
	HubID        shared.ID
}

// EntryRelease is the release an entry is in.
type EntryRelease struct {
	EntryID   shared.ID
	ReleaseID shared.ID
}

// Releases stores a hub's releases and their entries (PLN-08).
type Releases interface {
	// Insert writes a planned release.
	Insert(ctx context.Context, release planning.Release) error
	// Update writes a release held to the version read, or reports ErrVersionConflict.
	Update(ctx context.Context, release planning.Release, expected int) error
	// Find returns a release outside the trash, or ErrNotFound.
	Find(ctx context.Context, id shared.ID) (planning.Release, error)
	// Trashed returns a release in the trash, or ErrNotFound.
	Trashed(ctx context.Context, id shared.ID) (planning.Release, error)
	// Lock returns a release read under its row lock until the transaction ends, or ErrNotFound.
	Lock(ctx context.Context, id shared.ID) (planning.Release, error)
	// List returns a hub's releases, the latest day first, of one state or all, at most max.
	List(ctx context.Context, hubID shared.ID, state planning.ReleaseState, limit int) ([]planning.Release, error)
	// Trash puts a planned release in the trash, by whom, and removes its entries' membership, or
	// reports ErrNotFound.
	Trash(ctx context.Context, id, by shared.ID, kind shared.ActorKind, at time.Time) error
	// Restore brings a trashed release back, or reports ErrNotFound.
	Restore(ctx context.Context, id shared.ID, at time.Time) error
	// Entries returns a release's entries that are not trashed, at most max.
	Entries(ctx context.Context, releaseID shared.ID, limit int) ([]ReleaseMember, error)
	// MemberStates returns the entries of the releases that are not trashed, at most max.
	MemberStates(ctx context.Context, releaseIDs []shared.ID, limit int) ([]ReleaseMemberState, error)
	// Count is how many entries a release holds.
	Count(ctx context.Context, releaseID shared.ID) (int, error)
	// Of answers the release each of the entries is in.
	Of(ctx context.Context, entryIDs []shared.ID) ([]EntryRelease, error)
	// Add puts an entry into a release at a moment.
	Add(ctx context.Context, releaseID, entryID shared.ID, at time.Time) error
	// Remove takes an entry out of a release; false when it was not in it.
	Remove(ctx context.Context, releaseID, entryID shared.ID) (bool, error)
}
