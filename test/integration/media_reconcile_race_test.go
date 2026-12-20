// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	privacyrepo "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	importservice "github.com/Jersyfi/hubtask/core/application/service/importer"
	mediaservice "github.com/Jersyfi/hubtask/core/application/service/media"
	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	importdomain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	storageport "github.com/Jersyfi/hubtask/core/port/storage"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
)

// UC-MED-03 against the races of the clean-up (data-protection.md §5): a file something still
// names is never marked by a pass, never deleted by hand, and never taken. The interleavings are
// forced, not hoped for: a placement's transaction is held at a barrier while the pass or the
// deletion runs, and released once the other side waits on its row or has finished.

// raceAt is the pass's moment, after every fixed time the other suites write.
var raceAt = time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)

// raceGrace is every grace of the passes here.
const raceGrace = time.Hour

// raceFile seeds a confirmed upload of authorA's with its bytes in the store, whose last zero the
// recount stamped at stamped; a zero stamp leaves it unstamped.
func raceFile(ctx context.Context, t *testing.T, store storage.LocalStorage, stamped time.Time) (shared.ID, string) {
	t.Helper()
	seedContainerTenants(ctx, t)
	return raceFileIn(ctx, t, store, tenantA, authorA, stamped)
}

// raceFileIn is raceFile in the workspace given, uploaded by author.
func raceFileIn(
	ctx context.Context, t *testing.T, store storage.LocalStorage, tenant, author shared.ID, stamped time.Time,
) (shared.ID, string) {
	t.Helper()
	id := freshID(t)
	key := "media/" + tenant.String() + "/" + id.String()
	var stamp any
	if !stamped.IsZero() {
		stamp = stamped
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage,
		  status, created_by, created_at, unreferenced_since)
		VALUES ($1, $2, $3, 'application/pdf', 9, $4, 'ATTACHMENT', 'READY', $5, $6, $7)`,
		id.String(), tenant.String(), key, "sha-"+id.String(), author.String(),
		raceAt.Add(-24*time.Hour), stamp); err != nil {
		t.Fatalf("seeding the file: %v", err)
	}
	if err := store.Put(ctx, storageport.Upload{
		Key: key, Content: bytes.NewReader([]byte("the bytes")), Size: 9, ContentType: "application/pdf",
	}); err != nil {
		t.Fatal(err)
	}
	return id, key
}

// markAt marks the file for deletion at the moment given, as a pass or a person's Delete did.
func markAt(ctx context.Context, t *testing.T, id shared.ID, at time.Time) {
	t.Helper()
	if _, err := adminPool(ctx, t).Exec(ctx,
		`UPDATE media_object SET deleted_at = $2 WHERE id = $1`, id.String(), at); err != nil {
		t.Fatal(err)
	}
}

func racePass(ctx context.Context, t *testing.T, store storage.LocalStorage, at time.Time) mediaservice.ReconcileMedia {
	t.Helper()
	return mediaservice.ReconcileMedia{
		Objects: mediaRepo(), Store: store, Removals: postgres.NewLifecycleRepository(),
		UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Clock: clock.Fixed(at),
		Config: env.MediaConfig{
			StagingGrace: 24 * time.Hour, UnreferencedGrace: raceGrace, OrphanGrace: raceGrace, BatchSize: 100,
		},
		Retention: env.RetentionConfig{TombstoneWindow: 90 * 24 * time.Hour},
	}
}

func raceActor() appshared.ActorContext {
	return appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: tenantA}
}

func handDelete(ctx context.Context, t *testing.T, id shared.ID) error {
	t.Helper()
	return mediaservice.DeleteMedia{
		Objects: mediaRepo(), Audit: postgres.NewAuditSink(clockadapter.NewUUIDv7(clockadapter.System{})),
		Jobs: jobQueue(t), UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), Clock: clock.Fixed(raceAt),
	}.Execute(ctx, mediaActor(tenantA, authorA), mediaservice.DeleteCommand{MediaID: id})
}

// rowOf answers the file's row as the database holds it: whether it is there and whether marked.
func rowOf(ctx context.Context, t *testing.T, id shared.ID) (present, marked bool) {
	t.Helper()
	present = countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1`, id.String()) == 1
	marked = countIn(ctx, t, `SELECT count(*) FROM media_object WHERE id = $1 AND deleted_at IS NOT NULL`, id.String()) == 1
	return present, marked
}

func bytesKept(ctx context.Context, t *testing.T, store storage.LocalStorage, key string) bool {
	t.Helper()
	object, err := store.Get(ctx, key)
	if err != nil {
		return false
	}
	_ = object.Content.Close()
	return true
}

// barrier is a unit of work whose write transaction stops at a point and says so, until released:
// before its work, after its work and before the claims it holds for the commit, or after those
// claims, just before the commit.
type barrier struct {
	persistence.UnitOfWork
	beforeWork   bool
	beforeClaims bool
	reached      chan struct{}
	release      chan struct{}
}

// newBarrierBeforeClaims is a barrier that stops once the work has written its holdings and before
// the claims held for the commit run.
func newBarrierBeforeClaims(ctx context.Context, t *testing.T) barrier {
	t.Helper()
	held := newBarrier(ctx, t, false)
	held.beforeClaims = true
	return held
}

func newBarrier(ctx context.Context, t *testing.T, beforeWork bool) barrier {
	t.Helper()
	return barrier{
		UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)), beforeWork: beforeWork,
		reached: make(chan struct{}, 1), release: make(chan struct{}),
	}
}

func (b barrier) Within(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	return b.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		if b.beforeWork {
			b.reached <- struct{}{}
			<-b.release
			return fn(ctx)
		}
		if b.beforeClaims {
			// Held before the work, so it runs first at the commit, ahead of the work's claims.
			if _, held := persistence.HeldBeforeCommit(ctx, barrierKey{}, func() barrierStop { return barrierStop(b) }); !held {
				return errors.New("the barrier found nothing that holds work before the commit")
			}
			return fn(ctx)
		}
		if err := fn(ctx); err != nil {
			return err
		}
		// After the claims the work's use cases hold for the commit, which run first (held first).
		stop, held := persistence.HeldBeforeCommit(ctx, barrierKey{}, func() barrierStop { return barrierStop(b) })
		if !held {
			return stop.Commit(ctx)
		}
		return nil
	})
}

type barrierKey struct{}

// barrierStop is the barrier's stop just before the commit.
type barrierStop barrier

func (b barrierStop) Commit(context.Context) error {
	b.reached <- struct{}{}
	<-b.release
	return nil
}

// placeBehind places the file on the board in a transaction held at the barrier, and answers the
// placement's outcome once it is released.
func placeBehind(ctx context.Context, t *testing.T, held barrier, board, file shared.ID) <-chan error {
	t.Helper()
	studio := boardStudio(ctx, t)
	studio.Media, studio.UnitOfWork = mediaRepo(), held
	done := make(chan error, 1)
	go func() {
		_, err := whiteboardservice.AttachWhiteboardMedia{Studio: studio}.Execute(ctx, writer(tenantA, authorA), board, file)
		done <- err
	}()
	select {
	case <-held.reached:
	case err := <-done:
		t.Fatalf("the placement ended before its barrier: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("the placement never reached its barrier")
	}
	return done
}

// passBesideAWait runs the pass and answers once it has finished or waits on a row lock - the
// moment the held placement may commit.
func passBesideAWait(ctx context.Context, t *testing.T, pass mediaservice.ReconcileMedia) <-chan error {
	t.Helper()
	return passOfBesideAWait(ctx, t, pass, tenantA)
}

// passOfBesideAWait is passBesideAWait for the workspace given.
func passOfBesideAWait(
	ctx context.Context, t *testing.T, pass mediaservice.ReconcileMedia, tenant shared.ID,
) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := pass.Execute(ctx, appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: tenant})
		done <- err
	}()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			finished := make(chan error, 1)
			finished <- err
			return finished
		default:
		}
		if countIn(ctx, t, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type = 'Lock' AND (query LIKE '%UPDATE media_object m SET%'
			  OR query LIKE '%LIMIT%FOR NO KEY UPDATE%')`) > 0 {
			return done
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the pass neither finished nor waited")
	return done
}

func awaitErr(t *testing.T, done <-chan error, what string) error {
	t.Helper()
	select {
	case err := <-done:
		return err
	case <-time.After(30 * time.Second):
		t.Fatalf("%s did not finish", what)
		return nil
	}
}

// (a) A marked file an entry's attachment still names does not stall the pass, and keeps its row
// and its bytes.
func TestAMarkedFileAnEntryStillHoldsNeitherStallsNorGoes(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, key := raceFile(ctx, t, store, time.Time{})
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	task := seedTask(ctx, t, tenantA, authorA, collection)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := mediaRepo().Add(ctx, task, file, shared.HLC{})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	markAt(ctx, t, file, raceAt.Add(-3*raceGrace))

	if _, err := racePass(ctx, t, store, raceAt).Execute(ctx, raceActor()); err != nil {
		t.Fatalf("the pass stalled on the attached file: %v", err)
	}
	if present, _ := rowOf(ctx, t, file); !present || !bytesKept(ctx, t, store, key) {
		t.Errorf("the attached file lost its row (%v) or its bytes", present)
	}
}

// (b) A marked file a board still shows keeps its bytes, its row and the board's holding.
func TestAMarkedFileABoardStillShowsKeepsItsBytes(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, key := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)
	if _, err := adminPool(ctx, t).Exec(ctx,
		`INSERT INTO whiteboard_media (tenant_id, whiteboard_id, media_id) VALUES ($1, $2, $3)`,
		tenantA.String(), board.String(), file.String()); err != nil {
		t.Fatal(err)
	}
	markAt(ctx, t, file, raceAt.Add(-3*raceGrace))

	if _, err := racePass(ctx, t, store, raceAt).Execute(ctx, raceActor()); err != nil {
		t.Fatalf("the pass: %v", err)
	}
	if present, _ := rowOf(ctx, t, file); !present || !bytesKept(ctx, t, store, key) {
		t.Errorf("the board's file lost its row (%v) or its bytes", present)
	}
	if countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE media_id = $1`, file.String()) != 1 {
		t.Error("the board no longer holds its file")
	}
}

// (c) A file only a board holds is counted by its placement, so marking it by hand matches nothing.
func TestAFileOnlyABoardHoldsIsNotMarkedByHand(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)
	studio := boardStudio(ctx, t)
	studio.Media = mediaRepo()
	if _, err := (whiteboardservice.AttachWhiteboardMedia{Studio: studio}).Execute(ctx, writer(tenantA, authorA), board, file); err != nil {
		t.Fatalf("placing: %v", err)
	}
	var marked bool
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		marked, err = mediaRepo().MarkDeleted(ctx, file, raceAt)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if marked {
		t.Error("a file a board holds was marked by hand")
	}
}

// (d) The recount and a placement interleaved: the placement claims and holds its row, the recount
// waits on it with a count read before the placement. The placed file is neither marked by that
// pass nor deletable by hand afterwards.
func TestARecountBesideAPlacementLeavesThePlacedFileHeld(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, raceAt.Add(-time.Minute))
	_, board, _ := seedBoard(ctx, t)

	held := newBarrier(ctx, t, false)
	placed := placeBehind(ctx, t, held, board, file)
	pass := passBesideAWait(ctx, t, racePass(ctx, t, store, raceAt))
	close(held.release)
	if err := awaitErr(t, placed, "the placement"); err != nil {
		t.Fatalf("placing: %v", err)
	}
	if err := awaitErr(t, pass, "the pass"); err != nil {
		t.Fatalf("the pass: %v", err)
	}

	if _, marked := rowOf(ctx, t, file); marked {
		t.Fatal("the pass marked the file a board had just placed")
	}
	err := handDelete(ctx, t, file)
	if e := shared.AsError(err); e == nil || e.DetailCode != "media.still_referenced" {
		t.Errorf("deleting the placed file by hand: %v, want media.still_referenced", err)
	}
	if _, marked := rowOf(ctx, t, file); marked {
		t.Error("the placed file was marked by hand")
	}
}

// (e) A deletion by hand and a placement interleaved: the placement has judged the file live, the
// deletion marks it, then the placement writes. The placement is refused, and no board holds a
// marked file.
func TestAPlacementAfterADeletionByHandIsRefused(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)

	held := newBarrier(ctx, t, true)
	placed := placeBehind(ctx, t, held, board, file)
	if err := handDelete(ctx, t, file); err != nil {
		t.Fatalf("deleting by hand: %v", err)
	}
	close(held.release)
	err := awaitErr(t, placed, "the placement")
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("placing a file deleted meanwhile: %v, want not found", err)
	}
	if countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE media_id = $1`, file.String()) != 0 {
		t.Error("a board holds a file marked for deletion")
	}
}

// (f) A claim on a file whose last zero is older than the grace, in the pass that marks: the claim
// clears the stamp, so the pass that waited on the row does not mark it.
func TestAClaimOnAnOldZeroKeepsThePassFromMarking(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, raceAt.Add(-3*raceGrace))
	_, board, _ := seedBoard(ctx, t)

	held := newBarrier(ctx, t, false)
	placed := placeBehind(ctx, t, held, board, file)
	pass := passBesideAWait(ctx, t, racePass(ctx, t, store, raceAt))
	close(held.release)
	if err := awaitErr(t, placed, "the placement"); err != nil {
		t.Fatalf("placing: %v", err)
	}
	if err := awaitErr(t, pass, "the pass"); err != nil {
		t.Fatalf("the pass: %v", err)
	}
	if _, marked := rowOf(ctx, t, file); marked {
		t.Error("the pass marked a file placed while it ran")
	}
}

// (g) A person's Delete of a file only a trashed board shows is refused, and marks nothing.
func TestDeletingAFileATrashedBoardShowsIsRefused(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)
	studio := boardStudio(ctx, t)
	studio.Media = mediaRepo()
	if _, err := (whiteboardservice.AttachWhiteboardMedia{Studio: studio}).Execute(ctx, writer(tenantA, authorA), board, file); err != nil {
		t.Fatalf("placing: %v", err)
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `UPDATE whiteboard SET deleted_at = $2 WHERE id = $1`,
		board.String(), raceAt); err != nil {
		t.Fatal(err)
	}
	err := handDelete(ctx, t, file)
	if e := shared.AsError(err); e == nil || e.DetailCode != "media.still_referenced" {
		t.Errorf("deleting a trashed board's file: %v, want media.still_referenced", err)
	}
	if _, marked := rowOf(ctx, t, file); marked {
		t.Error("a trashed board's file was marked by hand")
	}
}

// (h) An import waiting in the queue past both graces keeps its file: the pass neither marks nor
// takes it.
func TestAnImportWaitingInTheQueueKeepsItsFile(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, key := raceFile(ctx, t, store, raceAt.Add(-3*raceGrace))
	hub, _ := hubWithCollection(ctx, t, tenantA, authorA)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO import_run (id, tenant_id, requested_by, kind, media_id, hub_id, status)
		VALUES ($1, $2, $3, 'CSV', $4, $5, 'PENDING')`,
		freshID(t).String(), tenantA.String(), authorA.String(), file.String(), hub.String()); err != nil {
		t.Fatal(err)
	}
	pass := racePass(ctx, t, store, raceAt)
	for _, at := range []time.Time{raceAt, raceAt.Add(3 * raceGrace)} {
		pass.Clock = clock.Fixed(at)
		if _, err := pass.Execute(ctx, raceActor()); err != nil {
			t.Fatalf("the pass: %v", err)
		}
	}
	if present, marked := rowOf(ctx, t, file); !present || marked || !bytesKept(ctx, t, store, key) {
		t.Errorf("an import's waiting file is present %v, marked %v", present, marked)
	}
}

// Owner's point 2 of the concept Open items: a marked file a board still shows comes back only if
// it was marked after the moment every server counts - the first record of the second release in
// the instance journal. One marked before it, which may be a person's Delete, stays marked. The
// two releases are recorded long before any other suite's time, so they are the first two.
func TestOnlyAFileMarkedAfterEveryServerCountsComesBack(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	moment := time.Date(2001, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, record := range []struct {
		release string
		at      time.Time
	}{{"0.10.0-counting", moment.Add(-24 * time.Hour)}, {"0.11.0-everywhere", moment}} {
		if _, err := adminPool(ctx, t).Exec(ctx, `
			INSERT INTO instance_event (id, occurred_at, action, details)
			SELECT $1, $2, 'media.references_counted', jsonb_build_object('release', $3::text)
			WHERE NOT EXISTS (SELECT 1 FROM instance_event
			                  WHERE action = 'media.references_counted' AND details->>'release' = $3::text)`,
			freshID(t).String(), record.at, record.release); err != nil {
			t.Fatal(err)
		}
	}
	before, beforeKey := raceFile(ctx, t, store, time.Time{})
	after, afterKey := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)
	for _, file := range []shared.ID{before, after} {
		if _, err := adminPool(ctx, t).Exec(ctx,
			`INSERT INTO whiteboard_media (tenant_id, whiteboard_id, media_id) VALUES ($1, $2, $3)`,
			tenantA.String(), board.String(), file.String()); err != nil {
			t.Fatal(err)
		}
	}
	markAt(ctx, t, before, moment.Add(-time.Hour))
	markAt(ctx, t, after, moment.Add(time.Hour))

	pass := racePass(ctx, t, store, raceAt)
	pass.Counting = &mediaservice.Counting{
		Census: mediaRepo(), IDs: clockadapter.NewUUIDv7(clockadapter.System{}), Release: "0.11.0-everywhere",
	}
	if _, err := pass.Execute(ctx, raceActor()); err != nil {
		t.Fatalf("the pass: %v", err)
	}

	if present, marked := rowOf(ctx, t, before); !present || !marked || !bytesKept(ctx, t, store, beforeKey) {
		t.Errorf("the file marked before the moment is present %v, marked %v", present, marked)
	}
	if present, marked := rowOf(ctx, t, after); !present || marked || !bytesKept(ctx, t, store, afterKey) {
		t.Errorf("the file marked after the moment is present %v, marked %v, want back", present, marked)
	}
	if stored := findMedia(ctx, t, tenantA, after); stored.RefCount != 1 {
		t.Errorf("the revived file counts %d, want the board's 1", stored.RefCount)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM instance_event
		WHERE action = 'media.references_counted' AND details->>'release' = '0.11.0-everywhere'`); rows != 1 {
		t.Errorf("%d records of the release, want the one that stood", rows)
	}
}

// raceImportFile seeds a confirmed import file of authorA's, whose last zero the recount stamped
// at stamped; a zero stamp leaves it unstamped.
func raceImportFile(ctx context.Context, t *testing.T, stamped time.Time) shared.ID {
	t.Helper()
	seedContainerTenants(ctx, t)
	id := freshID(t)
	var stamp any
	if !stamped.IsZero() {
		stamp = stamped
	}
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage,
		  status, created_by, created_at, unreferenced_since)
		VALUES ($1, $2, $3, 'text/csv', 9, $4, 'IMPORT', 'READY', $5, $6, $7)`,
		id.String(), tenantA.String(), "media/"+tenantA.String()+"/"+id.String(), "sha-"+id.String(),
		authorA.String(), raceAt.Add(-24*time.Hour), stamp); err != nil {
		t.Fatalf("seeding the import's file: %v", err)
	}
	return id
}

// heldRuns writes an import's run only once released, after saying it is about to: the point
// between the import's judgement of its file and its write.
type heldRuns struct {
	postgres.ImportRunRepository
	reached chan struct{}
	release chan struct{}
}

func (h heldRuns) Insert(ctx context.Context, run importdomain.Run) error {
	h.reached <- struct{}{}
	<-h.release
	return h.ImportRunRepository.Insert(ctx, run)
}

// importBehind asks for an import of the file into the hub, held at the barrier or, with runs
// given, before its run is written; it answers the outcome once released.
func importBehind(ctx context.Context, t *testing.T, held persistence.UnitOfWork, runs *heldRuns, reached <-chan struct{}, hub, file shared.ID) <-chan error {
	t.Helper()
	accept := importservice.ImportEntries{
		Runs: importRunRepo(), Objects: mediaRepo(), Containers: containerRepo(), Authorizer: allowAll{},
		Jobs: jobQueue(t), Kinds: []importdomain.Kind{importdomain.KindCSV}, Audit: discardAudit{},
		UnitOfWork: held, Clock: clock.Fixed(raceAt), IDs: clockadapter.NewUUIDv7(clockadapter.System{}),
	}
	if runs != nil {
		accept.Runs = runs
	}
	done := make(chan error, 1)
	go func() {
		_, err := accept.Execute(ctx, mediaActor(tenantA, authorA), importservice.ImportCommand{
			MediaID: file, Kind: importdomain.KindCSV, HubID: hub,
		})
		done <- err
	}()
	select {
	case <-reached:
	case err := <-done:
		t.Fatalf("the import ended before its barrier: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("the import never reached its barrier")
	}
	return done
}

// (i) A deletion by hand beside an import's acceptance: the import has judged its file live, the
// deletion marks it, then the import writes its run. The import is refused, and no run names a
// marked file - which a revival would otherwise bring back against the person's Delete.
func TestAnImportAfterADeletionByHandIsRefused(t *testing.T) {
	ctx := context.Background()
	file := raceImportFile(ctx, t, time.Time{})
	hub, _ := hubWithCollection(ctx, t, tenantA, authorA)

	runs := &heldRuns{ImportRunRepository: importRunRepo(), reached: make(chan struct{}, 1), release: make(chan struct{})}
	accepted := importBehind(ctx, t, postgres.NewUnitOfWork(appPool(ctx, t)), runs, runs.reached, hub, file)
	if err := handDelete(ctx, t, file); err != nil {
		t.Fatalf("deleting by hand: %v", err)
	}
	close(runs.release)
	if err := awaitErr(t, accepted, "the import"); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("importing a file deleted meanwhile: %v, want not found", err)
	}
	if countIn(ctx, t, `SELECT count(*) FROM import_run WHERE media_id = $1`, file.String()) != 0 {
		t.Error("an import run names a file marked for deletion")
	}
}

// (j) A pass beside an import's acceptance, on a file whose last zero is older than the grace: the
// import's claim clears the stamp, so the pass that waited on the row does not mark it.
func TestAnImportsClaimKeepsThePassFromMarking(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file := raceImportFile(ctx, t, raceAt.Add(-3*raceGrace))
	hub, _ := hubWithCollection(ctx, t, tenantA, authorA)

	held := newBarrier(ctx, t, false)
	accepted := importBehind(ctx, t, held, nil, held.reached, hub, file)
	pass := passBesideAWait(ctx, t, racePass(ctx, t, store, raceAt))
	close(held.release)
	if err := awaitErr(t, accepted, "the import"); err != nil {
		t.Fatalf("importing: %v", err)
	}
	if err := awaitErr(t, pass, "the pass"); err != nil {
		t.Fatalf("the pass: %v", err)
	}
	if _, marked := rowOf(ctx, t, file); marked {
		t.Error("the pass marked a file an import named while it ran")
	}
}

// (k) A file a page's image cover names, and nothing else holds, is a source of its own: the pass
// neither marks nor takes it, and deleting it by hand is refused.
func TestAFileOnlyAPageCoverNamesIsKept(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, key := raceFile(ctx, t, store, raceAt.Add(-3*raceGrace))
	hub, _ := hubWithCollection(ctx, t, tenantA, authorA)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO page (id, tenant_id, hub_id, title, order_key, created_by, created_at, updated_by, updated_at, cover)
		VALUES ($1, $2, $3, 'Cover', 'a', $4, now(), $4, now(),
		        jsonb_build_object('source', 'IMAGE', 'key', $5::text, 'position', 50))`,
		freshID(t).String(), tenantA.String(), hub.String(), authorA.String(), file.String()); err != nil {
		t.Fatal(err)
	}
	pass := racePass(ctx, t, store, raceAt)
	for _, at := range []time.Time{raceAt, raceAt.Add(3 * raceGrace)} {
		pass.Clock = clock.Fixed(at)
		if _, err := pass.Execute(ctx, raceActor()); err != nil {
			t.Fatalf("the pass: %v", err)
		}
	}
	if present, marked := rowOf(ctx, t, file); !present || marked || !bytesKept(ctx, t, store, key) {
		t.Fatalf("a cover's file is present %v, marked %v", present, marked)
	}
	err := handDelete(ctx, t, file)
	if e := shared.AsError(err); e == nil || e.DetailCode != "media.still_referenced" {
		t.Errorf("deleting a cover's file by hand: %v, want media.still_referenced", err)
	}
}

// batchWorkspace seeds a workspace of its own whose media rows span two of a pass's batches: its
// lowest file, a full batch of other files above it, and its highest file, both with their bytes,
// the lowest stamped at low and the highest at high. A second account shows nothing yet.
func batchWorkspace(ctx context.Context, t *testing.T, store storage.LocalStorage, low, high time.Time) (tenant, lowest, highest, other shared.ID) {
	t.Helper()
	tenant, author := seedOwnTenant(ctx, t)
	other = freshID(t)
	admin := adminPool(ctx, t)
	if _, err := admin.Exec(ctx, `INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $2, 'Other')`,
		other.String(), tenant.String()); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, usage, status, created_by, created_at)
		SELECT gen_random_uuid(), $1::uuid, 'media/' || $1::text || '/' || g, 'application/pdf', 9, 'ATTACHMENT', 'READY', $2, $3
		FROM generate_series(1, $4::int) g`,
		tenant.String(), author.String(), raceAt.Add(-24*time.Hour), mediaservice.RecountBatch); err != nil {
		t.Fatal(err)
	}
	tail := strings.ReplaceAll(freshID(t).String(), "-", "")[20:]
	lowest = shared.MustParseID("00000000-0000-4000-8000-" + tail)
	highest = shared.MustParseID("ffffffff-ffff-4fff-bfff-" + tail)
	for id, stamped := range map[shared.ID]time.Time{lowest: low, highest: high} {
		key := "media/" + tenant.String() + "/" + id.String()
		if _, err := admin.Exec(ctx, `
			INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, usage, status,
			  created_by, created_at, unreferenced_since)
			VALUES ($1, $2, $3, 'image/png', 9, 'AVATAR', 'READY', $4, $5, $6)`,
			id.String(), tenant.String(), key, author.String(), raceAt.Add(-24*time.Hour), stamped); err != nil {
			t.Fatal(err)
		}
		if err := store.Put(ctx, storageport.Upload{
			Key: key, Content: bytes.NewReader([]byte("the bytes")), Size: 9, ContentType: "image/png",
		}); err != nil {
			t.Fatal(err)
		}
	}
	return tenant, lowest, highest, other
}

// stopBefore is a unit of work whose nth write transaction waits, before its work, until released.
type stopBefore struct {
	persistence.UnitOfWork
	n       int
	seen    *int
	reached chan struct{}
	release chan struct{}
}

func (s stopBefore) Within(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	*s.seen++
	if *s.seen == s.n {
		s.reached <- struct{}{}
		<-s.release
	}
	return s.UnitOfWork.Within(ctx, scope, fn)
}

// showBoth makes the two accounts show the two files as their pictures and claims both, in
// ascending id order, in one transaction of the workspace.
func showBoth(ctx context.Context, t *testing.T, tenant, lowest, highest, other shared.ID) error {
	t.Helper()
	return write(ctx, t, tenant, func(ctx context.Context) error {
		tx, err := postgres.FromContext(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE account SET avatar_media_id = $1 WHERE id = $2`, highest.String(), other.String()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE account SET avatar_media_id = $1 WHERE id <> $2 AND tenant_id = $3`,
			lowest.String(), other.String(), tenant.String()); err != nil {
			return err
		}
		return mediarepo.ClaimInOrder(ctx, mediaRepo(), []shared.ID{highest, lowest}, nil)
	})
}

// (l) A placement between two batches of one pass: it shows a file the first batch counted and one
// the second has yet to count, whose last zero is older than the grace. Neither is marked, and the
// second batch counts its file.
func TestAPlacementBetweenTwoBatchesKeepsBothFiles(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	tenant, lowest, highest, other := batchWorkspace(ctx, t, store, raceAt.Add(-time.Minute), raceAt.Add(-3*raceGrace))

	pass := racePass(ctx, t, store, raceAt)
	seen := 0
	held := stopBefore{UnitOfWork: pass.UnitOfWork, n: 2, seen: &seen, reached: make(chan struct{}, 1), release: make(chan struct{})}
	pass.UnitOfWork = held
	done := make(chan error, 1)
	go func() {
		_, err := pass.Execute(ctx, appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: tenant})
		done <- err
	}()
	select {
	case <-held.reached:
	case err := <-done:
		t.Fatalf("the pass ended before its second batch: %v", err)
	case <-time.After(30 * time.Second):
		t.Fatal("the pass never reached its second batch")
	}
	if _, marked := rowOf(ctx, t, lowest); marked {
		t.Fatal("the first batch marked the lowest file on a fresh stamp")
	}
	if err := showBoth(ctx, t, tenant, lowest, highest, other); err != nil {
		t.Fatalf("the placement between the batches: %v", err)
	}
	close(held.release)
	if err := awaitErr(t, done, "the pass"); err != nil {
		t.Fatalf("the pass: %v", err)
	}
	for _, file := range []shared.ID{lowest, highest} {
		if _, marked := rowOf(ctx, t, file); marked {
			t.Errorf("the pass marked %s, shown since the batch before", file)
		}
		if stored := findMedia(ctx, t, tenant, file); stored.RefCount != 1 {
			t.Errorf("%s counts %d, want its one picture", file, stored.RefCount)
		}
	}
}

// (m) A placement holding the lowest file while it waits to claim the highest, beside a pass whose
// batches lock both: one order, so neither deadlocks, and neither file is marked.
func TestAPlacementAcrossTwoBatchesDoesNotDeadlockThePass(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	tenant, lowest, highest, _ := batchWorkspace(ctx, t, store, raceAt.Add(-time.Minute), raceAt.Add(-time.Minute))

	firstClaimed, release := make(chan struct{}, 1), make(chan struct{})
	save := make(chan error, 1)
	go func() {
		save <- write(ctx, t, tenant, func(ctx context.Context) error {
			return mediarepo.ClaimInOrder(ctx, &pausingClaimer{first: firstClaimed, release: release},
				[]shared.ID{highest, lowest}, nil)
		})
	}()
	<-firstClaimed
	done := make(chan error, 1)
	go func() {
		_, err := racePass(ctx, t, store, raceAt).Execute(ctx, appshared.ActorContext{Kind: appshared.ActorSystem, TenantID: tenant})
		done <- err
	}()
	deadline := time.Now().Add(10 * time.Second)
	for countIn(ctx, t, `SELECT count(*) FROM pg_stat_activity
		WHERE wait_event_type = 'Lock' AND query LIKE '%LIMIT%FOR NO KEY UPDATE%'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the pass never waited on the placement's row")
		}
		time.Sleep(20 * time.Millisecond)
	}
	close(release)
	if err := awaitErr(t, save, "the placement"); err != nil {
		t.Errorf("the placement: %v", err)
	}
	if err := awaitErr(t, done, "the pass"); err != nil {
		t.Errorf("the pass: %v", err)
	}
	for _, file := range []shared.ID{lowest, highest} {
		if _, marked := rowOf(ctx, t, file); marked {
			t.Errorf("the pass marked %s", file)
		}
	}
}

// placedOrRefused holds a placement held between its holding's insert and its claim to the one
// invariant: it committed with its file live and counted, or its whole transaction was refused and
// no board holds the file. Never a committed holding of a marked or gone file.
func placedOrRefused(ctx context.Context, t *testing.T, err error, file shared.ID) {
	t.Helper()
	holdings := countIn(ctx, t, `SELECT count(*) FROM whiteboard_media WHERE media_id = $1`, file.String())
	if err == nil {
		live := countIn(ctx, t, `SELECT count(*) FROM media_object
			WHERE id = $1 AND deleted_at IS NULL AND ref_count >= 1`, file.String())
		if live != 1 || holdings != 1 {
			t.Errorf("the placement committed, the file live and counted %v, held %d times", live == 1, holdings)
		}
		return
	}
	if holdings != 0 {
		t.Errorf("a refused placement left %d holdings of the file", holdings)
	}
}

// (n) A pass's batch between a placement's holding and its claim, on a file whose last zero is
// older than the grace: the batch does not see the uncommitted holding and marks the file, so the
// claim held for the commit refuses the whole placement.
func TestAPassBetweenAHoldingAndItsClaimLeavesNoHoldingOfAMarkedFile(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, raceAt.Add(-3*raceGrace))
	_, board, _ := seedBoard(ctx, t)

	held := newBarrierBeforeClaims(ctx, t)
	placed := placeBehind(ctx, t, held, board, file)
	pass := passBesideAWait(ctx, t, racePass(ctx, t, store, raceAt))
	if err := awaitErr(t, pass, "the pass"); err != nil {
		t.Fatalf("the pass: %v", err)
	}
	close(held.release)
	err := awaitErr(t, placed, "the placement")
	placedOrRefused(ctx, t, err, file)
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("placing a file the pass marked meanwhile: %v, want not found", err)
	}
}

// (o) A person's Delete between a placement's holding and its claim. The Delete marks the file,
// then its audit entry waits on the placement's (the trail is one chain per workspace), and the
// placement's claim waits on the Delete's mark: the database ends one of the two, and either way
// no board holds a marked file.
func TestADeleteBetweenAHoldingAndItsClaimLeavesNoHoldingOfAMarkedFile(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)

	held := newBarrierBeforeClaims(ctx, t)
	placed := placeBehind(ctx, t, held, board, file)
	deleted := make(chan error, 1)
	go func() { deleted <- handDelete(ctx, t, file) }()
	awaitALockWait(ctx, t, deleted, "the Delete")
	close(held.release)
	placedOrRefused(ctx, t, awaitErr(t, placed, "the placement"), file)
	_ = awaitErr(t, deleted, "the Delete")
}

// (o') The Delete's mark committed between a placement's holding and its claim, as the statement
// a Delete runs: the claim held for the commit refuses the whole placement.
func TestAMarkCommittedBetweenAHoldingAndItsClaimRefusesThePlacement(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, _ := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)

	held := newBarrierBeforeClaims(ctx, t)
	placed := placeBehind(ctx, t, held, board, file)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		marked, err := mediaRepo().MarkDeleted(ctx, file, raceAt)
		if err == nil && !marked {
			t.Error("the uncommitted holding kept the Delete's statement from marking")
		}
		return err
	}); err != nil {
		t.Fatalf("marking: %v", err)
	}
	close(held.release)
	err := awaitErr(t, placed, "the placement")
	placedOrRefused(ctx, t, err, file)
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("placing a file marked meanwhile: %v, want not found", err)
	}
}

// awaitALockWait answers once the work behind done waits on a lock, or has finished.
func awaitALockWait(ctx context.Context, t *testing.T, done chan error, what string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for countIn(ctx, t, `SELECT count(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock'
		AND backend_type = 'client backend' AND datname = current_database()`) == 0 {
		select {
		case err := <-done:
			done <- err
			return
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s neither finished nor waited", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// (p) An erasure between a placement's holding and its claim: the erasure marks the file, and its
// removal waits on the holding's key lock. The claim held for the commit refuses the placement,
// and only then does the row go.
func TestAnErasureBetweenAHoldingAndItsClaimLeavesNoHoldingOfAGoneFile(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	file, key := raceFile(ctx, t, store, time.Time{})
	_, board, _ := seedBoard(ctx, t)

	held := newBarrierBeforeClaims(ctx, t)
	placed := placeBehind(ctx, t, held, board, file)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := privacyRepo().MarkMedia(ctx, []privacyrepo.Medium{{ID: file, StorageKey: key}}, raceAt)
		return err
	}); err != nil {
		t.Fatalf("the erasure's mark: %v", err)
	}
	removed := make(chan error, 1)
	go func() {
		removed <- write(ctx, t, tenantA, func(ctx context.Context) error {
			_, err := privacyRepo().DiscardMedium(ctx, file)
			return err
		})
	}()
	deadline := time.Now().Add(10 * time.Second)
	for countIn(ctx, t, `SELECT count(*) FROM pg_stat_activity
		WHERE wait_event_type = 'Lock' AND query LIKE '%DELETE FROM media_object%'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the erasure's removal never waited on the placement's holding")
		}
		time.Sleep(20 * time.Millisecond)
	}
	close(held.release)
	err := awaitErr(t, placed, "the placement")
	placedOrRefused(ctx, t, err, file)
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("placing a file the erasure marked meanwhile: %v, want not found", err)
	}
	if err := awaitErr(t, removed, "the erasure's removal"); err != nil {
		t.Errorf("the erasure's removal: %v", err)
	}
}
