// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"log/slog"
	"sync"
	"time"

	lifecyclerepo "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	repository "github.com/Jersyfi/hubtask/core/application/repository/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	lifecycle "github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

// mediaEntity is what the deletion journal and the tombstone call a media record. The table's own
// name, as the journal's other entries use theirs (data-retention.md §3).
const mediaEntity = "media_object"

// ReconcileMedia is the deletion path data-protection.md §5 promises, made real: reference counting
// that is checked rather than trusted, and the removal of what nothing points at.
//
// Internal, and deliberately not in the use case catalogue - for the reason RunRetention is not.
// The catalogue is the list of things a person, an agent or a rule can ask for; this is what the
// installation does on its own, and "delete every unreferenced file, now" is not a button anybody
// should be given.
//
// One pass per call, in three parts that are three parts on purpose:
//
//  1. Recount, and mark what nothing points at, batch by batch in ascending id order. Both in the
//     batch's one transaction, under the batch's lock, because a count read in one and acted on in
//     another is a count something can move in between - and the whole reason the recount exists
//     is that the incremental counter can drift. A batch, not the workspace, so a placement waits
//     for one batch at most (data-protection.md §5).
//  2. Delete the bytes, outside any transaction. A bucket is an external dependency, and a
//     transaction waiting on one holds a database connection for as long as somebody else's server
//     feels like taking (observability-reliability.md §8).
//  3. Journal the removals and drop the rows, in one transaction. The journal entry is written
//     first and in the same transaction as the row it is about, so a restore from backup can never
//     bring back a file this installation decided was gone (ADR-0020 §6).
//
// Safe to run twice, which is what lets it run outside the runner's transaction (queue.Detached):
// a recount is idempotent, marking what is already marked changes nothing, deleting bytes that are
// not there succeeds, and both the journal and the row removal are written on the row's identity.
type ReconcileMedia struct {
	Objects    repository.Objects
	Store      storage.ObjectStore
	Removals   lifecyclerepo.Removals
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	Config     env.MediaConfig
	// Retention is where the tombstone window comes from: how long the marker of a removal has to
	// outlive it, which is the maximum offline window (offline-sync.md §7).
	Retention env.RetentionConfig
	// Signals is the observability slice. Optional: a pass without it still runs, which is what
	// keeps a metrics adapter from being a dependency of the deletion path.
	Signals ReconciliationSignals
	// Counting records this release's recount and answers the moment every server counts, from
	// which a marked file something names comes back. Shared by every pass of the process; nil
	// revives nothing.
	Counting *Counting
}

// Counting is the revival's bound (owner's point 2 of the concept Open items): only a file marked
// after every server counts boards, pages and templates comes back, so no person's Delete made
// before, or through a server of the previous release, is undone. No table names the running
// servers, so each release's first recount writes a record into the instance journal, and the
// first record of the second release that wrote one is the moment. A rolling update runs a release
// beside the one deployed before it (versioning-release.md §4), whichever releases the upgrade
// skipped (§5), and only a release that counts writes a record, so the second to write one runs
// beside one that counts. A rollback goes back one release (deployment.md §5); one from the first
// counting release to the release before it, upgraded again past it, runs a server that does not
// count during that rollout: the rolling-update window the concept Open items accepts.
//
// Both answers are kept for the process's life, once the pass that found them has committed. A
// server that found no moment is of a release that runs beside one that may not count, and stays
// that way; one that found it keeps it.
type Counting struct {
	Census  repository.Census
	IDs     clock.IDGenerator
	Release string

	mu       sync.Mutex
	recorded bool
	decided  bool
	moment   *time.Time
	// kept is each workspace's count of marked files something names, as last logged.
	kept map[shared.ID]int
}

// keptChanged answers whether the workspace's count differs from the one last logged; a first
// count of zero is no change.
func (c *Counting) keptChanged(tenant shared.ID, count int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.kept[tenant] != count
}

// keepCount remembers the count last logged for the workspace.
func (c *Counting) keepCount(tenant shared.ID, count int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.kept == nil {
		c.kept = map[shared.ID]int{}
	}
	c.kept[tenant] = count
}

// since records this release unless a committed pass did, and answers the moment, nil while there
// is none. Both are written and read in the pass's transaction, so they are kept only by keep,
// which the pass calls after its commit: a pass that rolls back leaves them to the next.
func (c *Counting) since(ctx context.Context, now time.Time) (*time.Time, func(), error) {
	c.mu.Lock()
	recorded, decided, moment := c.recorded, c.decided, c.moment
	c.mu.Unlock()
	if !recorded {
		if err := c.Census.Counted(ctx, c.IDs.NewID(), c.Release, now); err != nil {
			return nil, nil, err
		}
	}
	if !decided {
		at, found, err := c.Census.CountedEverywhere(ctx)
		if err != nil {
			return nil, nil, err
		}
		if found {
			moment = &at
		}
	}
	keep := func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if !c.decided {
			c.moment = moment
		}
		c.recorded, c.decided = true, true
	}
	return moment, keep, nil
}

// ReconciliationSignals is the slice of the metrics adapter a pass reports through.
//
// The labels are this package's closed set - the outcome of a pass, never an identifier - so there
// is no way for an unbounded label to reach a metric from here
// (observability-reliability.md §3.2).
type ReconciliationSignals interface {
	MediaReclaimed(ctx context.Context, count int64)
	MediaReclaimFailed(ctx context.Context, count int64)
}

// Outcome is what one pass did.
type Outcome struct {
	// Marked is how many objects this pass decided nothing points at any more.
	Marked int
	// Reclaimed is how many rows went for good, bytes and all.
	Reclaimed int
	// Failed is how many orphans kept their bytes because storage would not let go, or lost them
	// and kept their rows because the removal's transaction failed. They stay marked, and the next
	// pass tries again - which is why a byte failure is a number rather than an error.
	Failed int
	// Revived is how many marked objects came back because something names them.
	Revived int
}

// Execute runs one pass for the tenant the actor names.
func (h ReconcileMedia) Execute(
	ctx context.Context, actor appshared.ActorContext,
) (Outcome, error) {
	now := h.Clock.Now()

	outcome, orphans, err := h.plan(ctx, actor, now)
	if err != nil {
		return Outcome{}, err
	}

	// Outside any transaction. The pass is at its slowest here - one call to a bucket per object -
	// and this is exactly the stretch that must not be holding a connection.
	removed, failed := h.discard(ctx, orphans)
	outcome.Failed = failed

	if len(removed) > 0 {
		gone, err := h.forget(ctx, actor, removed, now)
		if err != nil {
			// The bytes are gone and the rows are not. The next pass takes the same rows, finds no
			// bytes - which storage reports as success - and finishes the job. That is the whole
			// reason deleting what is not there is not an error (core/port/storage). Reported
			// before the error, so a pass that keeps failing here is a number an operator sees.
			outcome.Failed += len(removed)
			h.report(ctx, outcome)
			return outcome, err
		}
		outcome.Reclaimed = gone
	}

	// Published on every pass that got this far, zero included: a counter that has never been
	// written has no series, and an alert on a reclamation that never happens is one that reads
	// "no data" and is believed (observability-reliability.md §4).
	h.report(ctx, outcome)
	return outcome, nil
}

// Exhausted reports whether the pass reached the end of what there was to do. A pass that filled
// its batch has known work left, and the job comes back at once rather than at the interval.
func (h ReconcileMedia) Exhausted(outcome Outcome) bool {
	return outcome.Reclaimed+outcome.Failed < h.batchSize()
}

// RecountBatch is how many media rows one transaction of a pass locks, revives, recounts and
// marks: what a placement waits for at most (data-protection.md §5, the pass's budget).
const RecountBatch = 1000

// plan makes the counters honest and marks what nothing points at, batch by batch, then reads the
// batch to reclaim.
//
// Each batch locks its rows in ascending id order - the order every claim of several files keeps
// (mediarepo.ClaimInOrder) - and recounts and marks only them, in its one transaction: a count read
// in one transaction and acted on in another is a count something can move in between, and the
// recount exists precisely because the incremental counter can be wrong. A placement between two
// batches claims and clears the stamp of its row, so a batch behind it never marked on the old
// one, and a batch ahead of it counts it.
func (h ReconcileMedia) plan(
	ctx context.Context, actor appshared.ActorContext, now time.Time,
) (Outcome, []repository.Orphan, error) {
	var (
		outcome Outcome
		kept    int
		after   shared.ID
		since   *time.Time
	)
	thresholds := repository.Thresholds{
		Unreferenced: now.Add(-h.unreferencedGrace()),
		Pending:      now.Add(-h.stagingGrace()),
	}

	for first := true; ; first = false {
		var (
			ids     []shared.ID
			revival repository.Revival
			marked  int
			keep    func()
		)
		err := h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			// The first batch records this release and reads the moment in its own transaction,
			// so both are remembered only once it commits.
			if first && h.Counting != nil {
				if since, keep, err = h.Counting.since(ctx, now); err != nil {
					return err
				}
			}
			if ids, err = h.Objects.LockBatch(ctx, after, RecountBatch); err != nil || len(ids) == 0 {
				return err
			}
			// Before the recount, so a file that comes back is counted in the same batch.
			if h.Counting != nil {
				if revival, err = h.Objects.Revive(ctx, ids, since); err != nil {
					return err
				}
			}
			if err := h.Objects.Recount(ctx, ids, now); err != nil {
				return err
			}
			marked, err = h.Objects.MarkOrphans(ctx, ids, now, thresholds)
			return err
		})
		if err != nil {
			return Outcome{}, nil, err
		}
		if keep != nil {
			keep()
		}
		for _, id := range revival.Revived {
			slog.WarnContext(ctx, "a marked media object something still names came back",
				slog.String("media_id", id.String()))
		}
		outcome.Revived += len(revival.Revived)
		outcome.Marked += marked
		kept += revival.Kept
		// Only an empty batch ends the walk: a row removed while the batch waited on it leaves a
		// batch short of its size before the end.
		if len(ids) == 0 {
			break
		}
		after = ids[len(ids)-1]
	}
	h.reportKept(ctx, actor.TenantID, kept)

	// Marked before the grace ended. The second of the two windows: the first one kept an object
	// nobody has attached *yet* out of the marking, and this one gives an operator who notices a
	// mistaken removal the interval in which the bytes are still there. Only marked rows, which no
	// claim reaches, so no lock is needed.
	var orphans []repository.Orphan
	err := h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		orphans, err = h.Objects.TakeOrphans(ctx, now.Add(-h.orphanGrace()), h.batchSize())
		return err
	})
	if err != nil {
		return Outcome{}, nil, err
	}
	return outcome, orphans, nil
}

// reportKept tells an operator how many marked files something names stay marked, when that count
// changes for the workspace - the same count on every pass would be a warning nobody reads. A
// count only (rule 10), after the batches that found it committed.
func (h ReconcileMedia) reportKept(ctx context.Context, tenant shared.ID, kept int) {
	if h.Counting == nil || !h.Counting.keptChanged(tenant, kept) {
		return
	}
	slog.WarnContext(ctx, "marked media objects something still names stay marked", slog.Int("count", kept))
	h.Counting.keepCount(tenant, kept)
}

// discard removes the bytes and reports which rows may now follow them.
//
// An object whose bytes would not go keeps its row. The order is deliberate and it is the only
// order that is safe: a row removed before its bytes leaves a file in the bucket that nothing in
// this system knows about any more, and nothing would ever come back for it.
func (h ReconcileMedia) discard(
	ctx context.Context, orphans []repository.Orphan,
) ([]shared.ID, int) {
	removed := make([]shared.ID, 0, len(orphans))
	failed := 0

	for _, orphan := range orphans {
		if err := h.Store.Delete(ctx, orphan.StorageKey); err != nil {
			// Not the pass's error: the object stays marked and the next pass tries again, which
			// is what makes a bucket that is briefly unreachable a delay rather than a stuck
			// reclamation. The key is not logged - it carries the tenant.
			slog.WarnContext(ctx, "reclaiming the bytes of an orphaned media object failed",
				slog.String("media_id", orphan.ID.String()),
				slog.String("error", err.Error()))
			failed++
			continue
		}
		removed = append(removed, orphan.ID)
	}
	return removed, failed
}

// forget drops the rows still marked and writes the records of their removal, in one transaction,
// and answers how many went.
//
// The journal and the tombstone in the same transaction as the removal, and only for the rows that
// went: a journal entry without the removal is a file this installation would refuse to restore
// and still holds, and a removal without the journal entry is a file a restore from backup brings
// back (ADR-0020 §6, backup-restore.md §6).
func (h ReconcileMedia) forget(
	ctx context.Context, actor appshared.ActorContext, ids []shared.ID, now time.Time,
) (int, error) {
	var gone []shared.ID
	err := h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		gone, err = h.Objects.RemoveRows(ctx, ids)
		if err != nil || len(gone) == 0 {
			return err
		}
		removals := make([]lifecycle.Removal, 0, len(gone))
		for _, id := range gone {
			removals = append(removals, lifecycle.Removal{
				Entity: mediaEntity, EntityID: id,
				// The installation removing what nothing points at any more, on its own schedule.
				// Not USER: nobody asked for this object to go today, and an auditor reading the
				// journal has to be able to tell a person's deletion from the machinery's.
				Reason: lifecycle.DeletedByRetention,
			})
		}
		return h.Removals.Record(ctx, removals, now, now.Add(h.Retention.TombstoneWindow))
	})
	if err != nil {
		return 0, err
	}
	return len(gone), nil
}

// report publishes what the pass did.
func (h ReconcileMedia) report(ctx context.Context, outcome Outcome) {
	if h.Signals == nil {
		return
	}
	h.Signals.MediaReclaimed(ctx, int64(outcome.Reclaimed))
	h.Signals.MediaReclaimFailed(ctx, int64(outcome.Failed))
}

// The defaults a build without configuration falls back on, so that a pass never divides the world
// into zero-sized batches or reclaims a staging the moment it is written.
func (h ReconcileMedia) batchSize() int {
	if h.Config.BatchSize < 1 {
		return 100
	}
	return h.Config.BatchSize
}

func (h ReconcileMedia) stagingGrace() time.Duration {
	if h.Config.StagingGrace <= 0 {
		return 24 * time.Hour
	}
	return h.Config.StagingGrace
}

// The window between a confirmation and the first thing that uses the object. Never zero, and that
// is the whole of the defect this bound exists for: a pass that ran inside that window marked an
// upload somebody had just made, and every read path and every placement refuses a marked object.
func (h ReconcileMedia) unreferencedGrace() time.Duration {
	if h.Config.UnreferencedGrace <= 0 {
		return time.Hour
	}
	return h.Config.UnreferencedGrace
}

func (h ReconcileMedia) orphanGrace() time.Duration {
	if h.Config.OrphanGrace <= 0 {
		return time.Hour
	}
	return h.Config.OrphanGrace
}
