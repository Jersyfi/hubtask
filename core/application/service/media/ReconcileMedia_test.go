// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/media"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	lifecycle "github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
)

// removals is the deletion journal and the tombstone, as one port writes them.
type removals struct {
	recorded   []lifecycle.Removal
	deletedAt  time.Time
	purgeAfter time.Time
	err        error
}

func (r *removals) Record(
	_ context.Context, entries []lifecycle.Removal, deletedAt, purgeAfter time.Time,
) error {
	if r.err != nil {
		return r.err
	}
	r.recorded = append(r.recorded, entries...)
	r.deletedAt, r.purgeAfter = deletedAt, purgeAfter
	return nil
}

// signals records what a pass published.
type signals struct{ reclaimed, failed int64 }

func (s *signals) MediaReclaimed(_ context.Context, count int64)     { s.reclaimed += count }
func (s *signals) MediaReclaimFailed(_ context.Context, count int64) { s.failed += count }

// reconcilingObjects extends the shared fake with what a pass asks of it: the orphan queue, and a
// record of the calls that make the counters honest.
type reconcilingObjects struct {
	*objects
	orphans []repository.Orphan
	// rows are the workspace's media rows in ascending id order, which LockBatch walks; the
	// batches record each lock's answer, and what the recount, the mark and the revival were asked
	// about, batch by batch.
	rows      []shared.ID
	locked    [][]shared.ID
	after     []shared.ID
	counted   [][]shared.ID
	markedIDs [][]shared.ID
	// recounted and the cuts record that the two halves of the plan ran, and against which
	// instants: the graces are the whole of what this pass decides, so a test that did not read
	// them back would be checking that the calls happened rather than what they asked for.
	recounted       int
	recountedAt     time.Time
	pendingCut      time.Time
	unreferencedCut time.Time
	markedBefore    time.Time
	takenBatch      int
	removedRows     []shared.ID
	removeErr       error
	// revived are rows no longer marked when the take's rows are removed.
	revived []shared.ID
}

func newReconcilingObjects() *reconcilingObjects {
	return &reconcilingObjects{objects: newObjects(), rows: []shared.ID{mintedID}}
}

func (o *reconcilingObjects) LockBatch(_ context.Context, after shared.ID, size int) ([]shared.ID, error) {
	o.after = append(o.after, after)
	var batch []shared.ID
	for _, id := range o.rows {
		if id > after && len(batch) < size {
			batch = append(batch, id)
		}
	}
	o.locked = append(o.locked, batch)
	return batch, nil
}

func (o *reconcilingObjects) Recount(_ context.Context, ids []shared.ID, now time.Time) error {
	o.recounted++
	o.recountedAt = now
	o.counted = append(o.counted, ids)
	return nil
}

func (o *reconcilingObjects) MarkOrphans(
	_ context.Context, ids []shared.ID, _ time.Time, before repository.Thresholds,
) (int, error) {
	o.pendingCut, o.unreferencedCut = before.Pending, before.Unreferenced
	o.markedIDs = append(o.markedIDs, ids)
	return len(o.orphans), nil
}

func (o *reconcilingObjects) TakeOrphans(
	_ context.Context, markedBefore time.Time, batch int,
) ([]repository.Orphan, error) {
	o.markedBefore, o.takenBatch = markedBefore, batch
	if len(o.orphans) > batch {
		return o.orphans[:batch], nil
	}
	return o.orphans, nil
}

func (o *reconcilingObjects) RemoveRows(_ context.Context, ids []shared.ID) ([]shared.ID, error) {
	if o.removeErr != nil {
		return nil, o.removeErr
	}
	gone := slices.DeleteFunc(slices.Clone(ids), func(id shared.ID) bool { return slices.Contains(o.revived, id) })
	o.removedRows = append(o.removedRows, gone...)
	return gone, nil
}

// unreachableStore refuses to let go of the bytes it is asked about.
type unreachableStore struct{ *store }

func (s unreachableStore) Delete(context.Context, string) error {
	return shared.ErrUnavailable.WithDetail("dependency.object_storage_unavailable")
}

func reconcilingHarness() (ReconcileMedia, *reconcilingObjects, *store, *removals, *signals) {
	records, bytes, journal, published := newReconcilingObjects(), newStore(), &removals{}, &signals{}
	return ReconcileMedia{
		Objects:    records,
		Store:      bytes,
		Removals:   journal,
		UnitOfWork: &unitOfWork{},
		Clock:      clock.Fixed(now),
		Config: env.MediaConfig{
			StagingGrace: 24 * time.Hour, UnreferencedGrace: 30 * time.Minute,
			OrphanGrace: time.Hour, BatchSize: 2,
		},
		Retention: env.RetentionConfig{TombstoneWindow: 90 * 24 * time.Hour},
		Signals:   published,
	}, records, bytes, journal, published
}

// systemActor is what the queue hands in: a tenant, and no account.
func systemActor() appshared.ActorContext {
	return appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: tenantID}
}

func orphan(id shared.ID) repository.Orphan {
	return repository.Orphan{ID: id, StorageKey: "media/" + tenantID.String() + "/" + id.String()}
}

// UC-MED-03 check 2.
func TestAPassReclaimsTheBytesTheRowAndWritesTheJournal(t *testing.T) {
	handler, records, bytes, journal, published := reconcilingHarness()
	records.orphans = []repository.Orphan{orphan(mintedID)}
	bytes.content[records.orphans[0].StorageKey] = []byte("gone soon")

	outcome, err := handler.Execute(t.Context(), systemActor())
	if err != nil {
		t.Fatalf("the pass failed: %v", err)
	}

	if outcome.Reclaimed != 1 || outcome.Failed != 0 {
		t.Fatalf("the outcome is %+v", outcome)
	}
	if records.recounted != 1 {
		t.Errorf("the counters were made honest %d times, want 1", records.recounted)
	}
	if _, left := bytes.content[records.orphans[0].StorageKey]; left {
		t.Error("the bytes are still in storage")
	}
	if len(records.removedRows) != 1 || records.removedRows[0] != mintedID {
		t.Errorf("the rows removed are %v", records.removedRows)
	}
	// The journal is what stops a restore from backup bringing the file back (ADR-0020 §6), and
	// the reason distinguishes the machinery from a person.
	if len(journal.recorded) != 1 {
		t.Fatalf("the journal is %+v", journal.recorded)
	}
	entry := journal.recorded[0]
	if entry.Entity != mediaEntity || entry.EntityID != mintedID {
		t.Errorf("the journal entry is %+v", entry)
	}
	if entry.Reason != lifecycle.DeletedByRetention {
		t.Errorf("the reason recorded is %s", entry.Reason)
	}
	// The tombstone outlives the removal by the maximum offline window, so a device that was away
	// cannot push the row back into existence (offline-sync.md §7).
	if want := now.Add(90 * 24 * time.Hour); journal.purgeAfter != want {
		t.Errorf("the tombstone runs to %v, want %v", journal.purgeAfter, want)
	}
	if published.reclaimed != 1 {
		t.Errorf("%d reclamations published, want 1", published.reclaimed)
	}
}

func TestThePlanUsesTheConfiguredGraces(t *testing.T) {
	handler, records, _, _, _ := reconcilingHarness()

	if _, err := handler.Execute(t.Context(), systemActor()); err != nil {
		t.Fatalf("the pass failed: %v", err)
	}

	// A staging is abandoned only after its grace, so an upload still travelling up a slow line is
	// not mistaken for one.
	if want := now.Add(-24 * time.Hour); records.pendingCut != want {
		t.Errorf("stagings before %v are reclaimed, want %v", records.pendingCut, want)
	}
	// A confirmed object is an orphan only once nothing has pointed at it for its own grace. The
	// window between a confirmation and the first thing that uses the object is not evidence of
	// anything, and marking is where the loss begins: nothing can attach a marked object back.
	if want := now.Add(-30 * time.Minute); records.unreferencedCut != want {
		t.Errorf("objects unreferenced before %v are marked, want %v", records.unreferencedCut, want)
	}
	// The stamp the sweep marks against is written by the recount in the same transaction, and at
	// the same instant the marking is decided at.
	if records.recountedAt != now {
		t.Errorf("the recount stamped at %v, want %v", records.recountedAt, now)
	}
	// A marked object waits out its grace, which is the window in which an operator who notices a
	// mistaken removal still finds the bytes where they were.
	if want := now.Add(-time.Hour); records.markedBefore != want {
		t.Errorf("orphans marked before %v are taken, want %v", records.markedBefore, want)
	}
	if records.takenBatch != 2 {
		t.Errorf("the batch is %d, want 2", records.takenBatch)
	}
}

// The defaults exist because a build without configuration must not divide the world into
// zero-length graces: an unreferenced grace of nothing is exactly the defect that made a confirmed
// upload disappear between its confirmation and its attachment.
func TestAnUnconfiguredPassStillGivesAConfirmedObjectItsGrace(t *testing.T) {
	handler, records, _, _, _ := reconcilingHarness()
	handler.Config = env.MediaConfig{}

	if _, err := handler.Execute(t.Context(), systemActor()); err != nil {
		t.Fatalf("the pass failed: %v", err)
	}

	if want := now.Add(-time.Hour); records.unreferencedCut != want {
		t.Errorf("objects unreferenced before %v are marked, want %v", records.unreferencedCut, want)
	}
	if want := now.Add(-24 * time.Hour); records.pendingCut != want {
		t.Errorf("stagings before %v are reclaimed, want %v", records.pendingCut, want)
	}
}

// The order that matters: the row only goes once its bytes have. The other way round leaves a file
// in the bucket that nothing in this system knows about any more.
func TestAnObjectWhoseBytesWillNotGoKeepsItsRow(t *testing.T) {
	handler, records, bytes, journal, published := reconcilingHarness()
	handler.Store = unreachableStore{bytes}
	records.orphans = []repository.Orphan{orphan(mintedID)}

	outcome, err := handler.Execute(t.Context(), systemActor())
	if err != nil {
		t.Fatalf("the pass failed: %v", err)
	}

	// A number rather than an error: the object stays marked and the next pass tries again, which
	// is what makes a briefly unreachable bucket a delay rather than a stuck reclamation.
	if outcome.Failed != 1 || outcome.Reclaimed != 0 {
		t.Fatalf("the outcome is %+v", outcome)
	}
	if len(records.removedRows) != 0 {
		t.Error("a row went while its bytes stayed")
	}
	if len(journal.recorded) != 0 {
		t.Error("a removal was journalled that did not happen")
	}
	// Published all the same: a number that keeps rising is a bucket that is not letting go, and
	// that is exactly the case an operator needs to see.
	if published.failed != 1 {
		t.Errorf("%d failures published, want 1", published.failed)
	}
}

func TestAPassWithNothingToDoTouchesNothing(t *testing.T) {
	handler, records, _, journal, _ := reconcilingHarness()

	outcome, err := handler.Execute(t.Context(), systemActor())
	if err != nil {
		t.Fatalf("the pass failed: %v", err)
	}

	if outcome.Reclaimed != 0 || len(journal.recorded) != 0 || len(records.removedRows) != 0 {
		t.Errorf("an empty pass did something: %+v", outcome)
	}
	// The counters are still made honest. That is the half of the pass that has to run whether or
	// not anything is due: a drifted count is what makes an object invisible to the sweep.
	if records.recounted != 1 {
		t.Errorf("the counters were made honest %d times, want 1", records.recounted)
	}
}

func TestAFullBatchMeansThePassIsNotExhausted(t *testing.T) {
	handler, records, bytes, _, _ := reconcilingHarness()
	records.orphans = []repository.Orphan{orphan(mintedID), orphan(strangerA), orphan(accountID)}
	for _, o := range records.orphans {
		bytes.content[o.StorageKey] = []byte("gone soon")
	}

	outcome, err := handler.Execute(t.Context(), systemActor())
	if err != nil {
		t.Fatalf("the pass failed: %v", err)
	}

	if outcome.Reclaimed != 2 {
		t.Fatalf("the pass reclaimed %d, want the batch of 2", outcome.Reclaimed)
	}
	// Known work left, so the job comes back at once rather than at the interval.
	if handler.Exhausted(outcome) {
		t.Error("a pass that filled its batch reports itself exhausted")
	}
}

// The journal is written in the removal's transaction, after the statement that answers which
// rows went: one that cannot be written fails the pass and rolls the removal back with it.
func TestAJournalThatCannotBeWrittenFailsTheBatch(t *testing.T) {
	handler, records, bytes, journal, _ := reconcilingHarness()
	records.orphans = []repository.Orphan{orphan(mintedID)}
	bytes.content[records.orphans[0].StorageKey] = []byte("gone soon")
	journal.err = shared.ErrUnavailable.WithDetail("postgres.query_failed")

	outcome, err := handler.Execute(t.Context(), systemActor())
	if !errors.Is(err, shared.ErrUnavailable) {
		t.Fatalf("error %v, want the dependency failure", err)
	}
	// The bytes are gone and the row is not. The next pass takes the same row, finds no bytes -
	// which storage reports as success - and finishes the job. That is why deleting what is not
	// there is not an error.
	if outcome.Failed != 1 || outcome.Reclaimed != 0 {
		t.Errorf("the outcome is %+v, want the batch of 1 failed", outcome)
	}
}

// UC-MED-03 check 2: a row no longer marked when the take's rows go stays, and the journal names
// only the rows that went.
func TestARowNoLongerMarkedIsNeitherReclaimedNorJournalled(t *testing.T) {
	handler, records, bytes, journal, _ := reconcilingHarness()
	records.orphans = []repository.Orphan{orphan(mintedID), orphan(strangerA)}
	for _, o := range records.orphans {
		bytes.content[o.StorageKey] = []byte("gone soon")
	}
	records.revived = []shared.ID{strangerA}

	outcome, err := handler.Execute(t.Context(), systemActor())
	if err != nil {
		t.Fatalf("the pass failed: %v", err)
	}
	if outcome.Reclaimed != 1 {
		t.Errorf("the outcome is %+v, want the one row that went", outcome)
	}
	if len(journal.recorded) != 1 || journal.recorded[0].EntityID != mintedID {
		t.Errorf("the journal is %+v, want the one row that went", journal.recorded)
	}
}

// UC-MED-03 check 2: a batch whose rows cannot be dropped is reported before the pass returns its
// error, so a reclamation that stalls on its last step is a number an operator sees.
func TestARemovalThatFailsIsCounted(t *testing.T) {
	handler, records, bytes, _, published := reconcilingHarness()
	records.orphans = []repository.Orphan{orphan(mintedID), orphan(strangerA)}
	for _, o := range records.orphans {
		bytes.content[o.StorageKey] = []byte("gone soon")
	}
	records.removeErr = shared.ErrUnavailable.WithDetail("postgres.query_failed")

	outcome, err := handler.Execute(t.Context(), systemActor())
	if !errors.Is(err, shared.ErrUnavailable) {
		t.Fatalf("error %v, want the dependency failure", err)
	}
	if outcome.Failed != 2 || outcome.Reclaimed != 0 {
		t.Errorf("the outcome is %+v, want the batch of 2 failed", outcome)
	}
	if published.failed != 2 || published.reclaimed != 0 {
		t.Errorf("published %d failed and %d reclaimed, want 2 and 0", published.failed, published.reclaimed)
	}
}

// census is the instance journal's record of the releases that recount.
type census struct {
	counted []string
	moment  *time.Time
}

func (c *census) Counted(_ context.Context, _ shared.ID, release string, _ time.Time) error {
	c.counted = append(c.counted, release)
	return nil
}

func (c *census) CountedEverywhere(context.Context) (time.Time, bool, error) {
	if c.moment == nil {
		return time.Time{}, false, nil
	}
	return *c.moment, true, nil
}

// revivingObjects answers the revival with the moment it was asked from.
type revivingObjects struct {
	*reconcilingObjects
	asked   []*time.Time
	revived [][]shared.ID
	revival repository.Revival
}

func (o *revivingObjects) Revive(_ context.Context, ids []shared.ID, since *time.Time) (repository.Revival, error) {
	o.asked = append(o.asked, since)
	o.revived = append(o.revived, ids)
	return o.revival, nil
}

type fixedIDs struct{}

func (fixedIDs) NewID() shared.ID { return mintedID }

// Owner's point 2 of the concept Open items: the release is recorded once per process, the revival
// is asked from the journal's moment, and nothing is revived while there is none.
func TestThePassRevivesOnlyFromTheMomentEveryServerCounts(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		moment *time.Time
	}{
		{"no moment yet", nil},
		{"a moment", func() *time.Time { at := now.Add(-time.Hour); return &at }()},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			handler, records, _, _, _ := reconcilingHarness()
			objects := &revivingObjects{reconcilingObjects: records,
				revival: repository.Revival{Revived: []shared.ID{strangerA}, Kept: 1}}
			journal := &census{moment: testCase.moment}
			handler.Objects = objects
			handler.Counting = &Counting{Census: journal, IDs: fixedIDs{}, Release: "1.2.3"}

			for range 2 {
				outcome, err := handler.Execute(t.Context(), systemActor())
				if err != nil {
					t.Fatalf("the pass failed: %v", err)
				}
				if outcome.Revived != 1 {
					t.Errorf("revived %d, want what the repository brought back", outcome.Revived)
				}
			}
			if len(journal.counted) != 1 || journal.counted[0] != "1.2.3" {
				t.Errorf("the release was recorded %v, want once", journal.counted)
			}
			for _, since := range objects.asked {
				if (since == nil) != (testCase.moment == nil) || (since != nil && !since.Equal(*testCase.moment)) {
					t.Errorf("the revival was asked from %v, want %v", since, testCase.moment)
				}
			}
		})
	}
}

// recountOnce fails the first recount, as a pass whose transaction rolls back.
type recountOnce struct {
	*revivingObjects
	failed bool
}

func (o *recountOnce) Recount(ctx context.Context, ids []shared.ID, now time.Time) error {
	if !o.failed {
		o.failed = true
		return shared.ErrUnavailable.WithDetail("postgres.query_failed")
	}
	return o.revivingObjects.Recount(ctx, ids, now)
}

// A pass whose transaction fails rolls back its record of the release and asked the moment in a
// transaction that did not commit: the next pass records and asks again.
func TestAFailedPassRemembersNeitherTheRecordNorTheMoment(t *testing.T) {
	handler, records, _, _, _ := reconcilingHarness()
	objects := &recountOnce{revivingObjects: &revivingObjects{reconcilingObjects: records}}
	journal := &census{}
	handler.Objects = objects
	handler.Counting = &Counting{Census: journal, IDs: fixedIDs{}, Release: "1.2.3"}

	if _, err := handler.Execute(t.Context(), systemActor()); err == nil {
		t.Fatal("the failing pass succeeded")
	}
	at := now.Add(-time.Hour)
	journal.moment = &at
	if _, err := handler.Execute(t.Context(), systemActor()); err != nil {
		t.Fatalf("the second pass: %v", err)
	}
	if len(journal.counted) != 2 {
		t.Errorf("the release was recorded %d times, want again after the failed pass", len(journal.counted))
	}
	if asked := objects.asked; len(asked) != 2 || asked[1] == nil || !asked[1].Equal(at) {
		t.Errorf("the second pass revived from %v, want the moment it found", asked)
	}
}

// The marked files something names that stay marked are logged when first seen and when their
// count changes, not on every pass.
func TestTheFilesThatStayMarkedAreLoggedOnlyWhenTheirCountChanges(t *testing.T) {
	var logged bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })

	handler, records, _, _, _ := reconcilingHarness()
	objects := &revivingObjects{reconcilingObjects: records}
	handler.Objects = objects
	handler.Counting = &Counting{Census: &census{}, IDs: fixedIDs{}, Release: "1.2.3"}

	for _, kept := range []int{1, 1, 1, 2, 2} {
		objects.revival = repository.Revival{Kept: kept}
		if _, err := handler.Execute(t.Context(), systemActor()); err != nil {
			t.Fatal(err)
		}
	}
	if lines := strings.Count(logged.String(), "stay marked"); lines != 2 {
		t.Errorf("logged %d times over five passes, want when first seen and when it changed:\n%s", lines, logged.String())
	}
}

// rowsAscending answers n identifiers in ascending order.
func rowsAscending(n int) []shared.ID {
	rows := make([]shared.ID, 0, n)
	for i := range n {
		rows = append(rows, shared.MustParseID(fmt.Sprintf("0192f000-0000-7000-8000-%012x", 0x100+i)))
	}
	return rows
}

// UC-MED-03, data-protection.md §5: a pass walks the workspace in batches of RecountBatch rows in
// ascending id order, one transaction each, and each batch revives, recounts and marks only the
// rows it locked; the walk ends on an empty batch, and the take follows in a transaction of its own.
func TestAPassWalksTheWorkspaceInBatchesOfTheRowsEachLocked(t *testing.T) {
	handler, records, _, _, _ := reconcilingHarness()
	objects := &revivingObjects{reconcilingObjects: records}
	handler.Objects = objects
	handler.Counting = &Counting{Census: &census{}, IDs: fixedIDs{}, Release: "1.2.3"}
	work := &unitOfWork{}
	handler.UnitOfWork = work
	records.rows = rowsAscending(2*RecountBatch + 1)

	if _, err := handler.Execute(t.Context(), systemActor()); err != nil {
		t.Fatalf("the pass failed: %v", err)
	}

	want := [][]shared.ID{records.rows[:RecountBatch], records.rows[RecountBatch : 2*RecountBatch], records.rows[2*RecountBatch:]}
	if len(records.counted) != len(want) {
		t.Fatalf("recounted %d batches, want %d", len(records.counted), len(want))
	}
	for i, batch := range want {
		for name, asked := range map[string][][]shared.ID{
			"locked": records.locked, "recounted": records.counted, "marked": records.markedIDs, "revived": objects.revived,
		} {
			if !slices.Equal(asked[i], batch) {
				t.Errorf("batch %d %s %d rows from %v, want the %d rows it locked from %v",
					i, name, len(asked[i]), first(asked[i]), len(batch), batch[0])
			}
		}
	}
	wantAfter := []shared.ID{"", records.rows[RecountBatch-1], records.rows[2*RecountBatch-1], records.rows[2*RecountBatch]}
	if !slices.Equal(records.after, wantAfter) {
		t.Errorf("the batches were locked after %v, want after each batch's last row and until one is empty", records.after)
	}
	// Three batches, the empty one that ends the walk, and the take.
	if work.writes != 5 {
		t.Errorf("the pass ran %d transactions, want one per batch and one for the take", work.writes)
	}
}

func first(ids []shared.ID) shared.ID {
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

// The count of marked files something names that stay marked is the workspace's, summed over the
// batches, and logged once per pass when it changes.
func TestTheFilesThatStayMarkedAreCountedOverEveryBatch(t *testing.T) {
	var logged bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	t.Cleanup(func() { slog.SetDefault(before) })

	handler, records, _, _, _ := reconcilingHarness()
	objects := &revivingObjects{reconcilingObjects: records, revival: repository.Revival{Kept: 1}}
	handler.Objects = objects
	handler.Counting = &Counting{Census: &census{}, IDs: fixedIDs{}, Release: "1.2.3"}
	records.rows = rowsAscending(RecountBatch + 1)

	for range 2 {
		if _, err := handler.Execute(t.Context(), systemActor()); err != nil {
			t.Fatal(err)
		}
	}
	if lines := strings.Count(logged.String(), "stay marked"); lines != 1 || !strings.Contains(logged.String(), "count=2") {
		t.Errorf("logged %d times over two passes of two batches, want once with the sum of 2:\n%s", lines, logged.String())
	}
}
