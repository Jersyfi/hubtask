// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	realtimerepo "github.com/Jersyfi/hubtask/core/application/repository/realtime"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	realtimeservice "github.com/Jersyfi/hubtask/core/application/service/realtime"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/shared/concurrency"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// Long before the moments of the other tests' documents: retention counts a workspace whole.
var generationAt = time.Date(2020, 1, 6, 9, 0, 0, 0, time.UTC)

// A generation takes what its own writers send, once its seed is stored; a reset starts the next
// one after everything the log holds, and nothing sent under the one before is stored after it
// (migration 0489).
func TestAGenerationTakesOnlyItsOwnWriters(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := postgres.NewRealtimeRepository()
	ref := realtime.Ref{Kind: "page", ID: freshID(t)}

	head := func(ctx context.Context, want realtime.Head) {
		t.Helper()
		if got, err := repo.Head(ctx, ref); err != nil || got != want {
			t.Errorf("the head is %+v, %v; want %+v", got, err, want)
		}
	}
	appended := func(ctx context.Context, held, place int64) {
		t.Helper()
		seq, stored, err := repo.AppendHeld(ctx, ref, held, []byte{1}, authorA, generationAt)
		if err != nil || seq != place || stored != (place != 0) {
			t.Errorf("an update of generation %d took %d, %t, %v; want place %d", held, seq, stored, err, place)
		}
	}
	seeded := func(ctx context.Context, held, place int64) {
		t.Helper()
		seq, stored, err := repo.Seed(ctx, ref, held, []byte("seed"), generationAt)
		if err != nil || seq != place || stored != (place != 0) {
			t.Errorf("a seed of generation %d took %d, %t, %v; want place %d", held, seq, stored, err, place)
		}
	}
	compacted := func(ctx context.Context, held, upTo int64, want bool) {
		t.Helper()
		stored, err := repo.StoreSnapshotHeld(ctx, ref, held, realtime.Snapshot{UpToSeq: upTo, State: []byte("s"), At: generationAt})
		if err != nil || stored != want {
			t.Errorf("a snapshot of generation %d up to %d: %t, %v; want %t", held, upTo, stored, err, want)
		}
	}
	reset := func(ctx context.Context, generation, base int64, want bool) {
		t.Helper()
		got, done, err := repo.Reset(ctx, ref, generation, true, realtime.CauseRestore, generationAt)
		if err != nil || got != base || done != want {
			t.Errorf("a reset to %d answered base %d, %t, %v; want %d, %t", generation, got, done, err, base, want)
		}
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		head(ctx, realtime.Head{})
		appended(ctx, 7, 0) // no row
		if err := repo.Materialize(ctx, ref, 7, true, generationAt); err != nil {
			return err
		}
		if err := repo.Materialize(ctx, ref, 8, false, generationAt); err != nil {
			return err
		}
		head(ctx, realtime.Head{Exists: true, Generation: 7, SeedOwed: true})
		appended(ctx, 7, 0) // the seed is owed
		seeded(ctx, 8, 0)
		seeded(ctx, 7, 1)
		seeded(ctx, 7, 0) // the second of two seeds
		if snapshot, found, err := repo.Snapshot(ctx, ref, 0); err != nil || !found || snapshot.UpToSeq != 1 || string(snapshot.State) != "seed" {
			t.Errorf("the seed is not the generation's snapshot: %+v, %t, %v", snapshot, found, err)
		}
		if updates, err := repo.Since(ctx, ref, 0, 10); err != nil || len(updates) != 0 {
			t.Errorf("the seed wrote %d updates, %v", len(updates), err)
		}
		appended(ctx, 8, 0)
		appended(ctx, 7, 2)
		compacted(ctx, 8, 2, false)
		compacted(ctx, 7, 2, true)
		appended(ctx, 7, 3)

		reset(ctx, 7, 0, false) // the draw is the generation held
		reset(ctx, 9, 3, true)
		head(ctx, realtime.Head{
			Exists: true, Seq: 3, SnapshotSeq: 2, Generation: 9, BaseSeq: 3, SeedOwed: true, Cause: realtime.CauseRestore,
		})
		if _, found, err := repo.Snapshot(ctx, ref, 3); err != nil || found {
			t.Errorf("a snapshot of the generation before is handed out: %t, %v", found, err)
		}
		if n, err := repo.CountExpired(ctx, generationAt.Add(time.Hour), 100); err != nil || n != 4 {
			t.Errorf("%d rows of the generation before expire, %v; want its two updates and two snapshots", n, err)
		}
		appended(ctx, 7, 0)
		compacted(ctx, 7, 3, false)
		seeded(ctx, 7, 0)
		seeded(ctx, 9, 4)
		appended(ctx, 9, 5)

		if err := repo.EraseHistory(ctx, ref, 3); err != nil {
			return err
		}
		updates, err := repo.Since(ctx, ref, 0, 10)
		if err != nil || len(updates) != 1 || updates[0].Seq != 5 {
			t.Errorf("after the erasure the log is %+v, %v; want the new generation's update alone", updates, err)
		}
		if snapshot, found, err := repo.Snapshot(ctx, ref, 3); err != nil || !found || snapshot.UpToSeq != 4 {
			t.Errorf("after the erasure the snapshot is %+v, %t, %v; want the new generation's", snapshot, found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM realtime_snapshot WHERE document_id = $1`, ref.ID.String()); n != 1 {
		t.Errorf("%d snapshots are left after the erasure; want the seed alone", n)
	}
}

// Another workspace neither reads, moves, seeds, compacts nor erases a document's generation: under
// the same reference it has a document of its own.
func TestAGenerationIsTheWorkspacesOwn(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := postgres.NewRealtimeRepository()
	owed := realtime.Ref{Kind: "page", ID: freshID(t)}
	written := realtime.Ref{Kind: "page", ID: freshID(t)}
	stands := realtime.Head{Exists: true, Seq: 2, SnapshotSeq: 1, Generation: 7}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, ref := range []realtime.Ref{owed, written} {
			if err := repo.Materialize(ctx, ref, 7, true, generationAt); err != nil {
				return err
			}
		}
		if _, _, err := repo.Seed(ctx, written, 7, []byte("seed"), generationAt); err != nil {
			return err
		}
		_, _, err := repo.AppendHeld(ctx, written, 7, []byte{1}, authorA, generationAt)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if head, err := repo.Head(ctx, written); err != nil || head != (realtime.Head{}) {
			t.Errorf("the workspace next door read head %+v, %v", head, err)
		}
		if _, found, err := repo.Snapshot(ctx, written, 0); err != nil || found {
			t.Errorf("the workspace next door read the seed: %v", err)
		}
		if _, stored, err := repo.Seed(ctx, owed, 7, []byte("theirs"), generationAt); err != nil || stored {
			t.Errorf("the workspace next door seeded the document: %v", err)
		}
		if _, stored, err := repo.AppendHeld(ctx, written, 7, []byte{2}, authorB, generationAt); err != nil || stored {
			t.Errorf("the workspace next door appended: %v", err)
		}
		if stored, err := repo.StoreSnapshotHeld(ctx, written, 7, realtime.Snapshot{UpToSeq: 2, State: []byte("s"), At: generationAt}); err != nil || stored {
			t.Errorf("the workspace next door compacted: %v", err)
		}
		if err := repo.EraseHistory(ctx, written, 2); err != nil {
			return err
		}
		if base, reset, err := repo.Reset(ctx, written, 9, true, realtime.CauseErasure, generationAt); err != nil || !reset || base != 0 {
			t.Errorf("a reset next door answered base %d, %t, %v; want a document of its own", base, reset, err)
		}
		return repo.Materialize(ctx, owed, 11, false, generationAt)
	}); err != nil {
		t.Fatal(err)
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if head, err := repo.Head(ctx, written); err != nil || head != stands {
			t.Errorf("the owner's document moved: %+v, %v; want %+v", head, err, stands)
		}
		if head, err := repo.Head(ctx, owed); err != nil || head != (realtime.Head{Exists: true, Generation: 7, SeedOwed: true}) {
			t.Errorf("the owner's owed document moved: %+v, %v", head, err)
		}
		if updates, err := repo.Since(ctx, written, 0, 10); err != nil || len(updates) != 1 {
			t.Errorf("the owner's log holds %d updates, %v; want its one", len(updates), err)
		}
		snapshot, found, err := repo.Snapshot(ctx, written, 0)
		if err != nil || !found || string(snapshot.State) != "seed" {
			t.Errorf("the owner's seed is %+v, %t, %v", snapshot, found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A generation that starts and a seed that is stored ring the document's connections on every
// process, with nothing added to its log.
func TestANewGenerationAndItsSeedRing(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	pool := appPool(ctx, t)
	listener := postgres.NewChangeListener(pool)
	listening, stop := context.WithCancel(ctx)
	defer stop()
	concurrency.Go(listening, "test.change_listener", listener.Run)
	waitFor(t, 5*time.Second, "the listener to connect", listener.Connected)

	repo := postgres.NewRealtimeRepository()
	ref := realtime.Ref{Kind: "page", ID: freshID(t)}
	wake, stopWake := listener.SubscribeDocument(tenantA, "page", ref.ID)
	defer stopWake()

	for _, step := range []struct {
		name string
		do   func(context.Context) error
	}{
		{"a document's first generation", func(ctx context.Context) error {
			return repo.Materialize(ctx, ref, 7, true, generationAt)
		}},
		{"its seed", func(ctx context.Context) error {
			_, _, err := repo.Seed(ctx, ref, 7, []byte("seed"), generationAt)
			return err
		}},
		{"a reset", func(ctx context.Context) error {
			_, _, err := repo.Reset(ctx, ref, 9, true, realtime.CauseDiscard, generationAt)
			return err
		}},
	} {
		if err := write(ctx, t, tenantA, step.do); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		select {
		case <-wake:
		case <-time.After(5 * time.Second):
			t.Errorf("%s rang nothing", step.name)
		}
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Erase(ctx, ref) }); err != nil {
		t.Fatal(err)
	}
}

// An archive's document comes back with a generation the archive did not name where generations are
// kept, and as a document of generation 0 where they are not yet; an archive written before
// generations were kept brings one with nothing owed. What ends the connections of the one before is
// the import, whatever the archive says began the generation it holds.
func TestAnImportedDocumentStartsAGenerationOfItsOwn(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	pool := adminPool(ctx, t)
	for _, c := range []struct {
		name  string
		open  bool
		more  string
		base  int64
		owed  bool
		drawn bool
		cause *string
	}{
		{"the gate closed", false, `, "generation": 5, "base_seq": 3, "seed_owed": true, "generation_cause": "restore", "based_at": "2026-11-01T00:00:00Z"`, 0, false, false, nil},
		{"the gate open", true, `, "generation": 5, "base_seq": 3, "seed_owed": true, "generation_cause": "restore", "based_at": "2026-11-01T00:00:00Z"`, 3, true, true, pointerTo("import")},
		{"an older archive", true, ``, 0, false, true, pointerTo("import")},
	} {
		id := freshID(t)
		payload := `{"kind": "page", "document_id": "` + id.String() + `", "head_seq": 3, "snapshot_seq": 2,
			"created_at": "2026-12-01T00:00:00Z", "updated_at": "2026-12-01T00:00:00Z"` + c.more + `}`
		var before int64
		for _, overwrite := range []bool{false, true} {
			if err := importLiveDocument(ctx, pool, []byte(payload), c.open, overwrite); err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			var generation, base int64
			var owed, dated bool
			var cause *string
			if err := pool.QueryRow(ctx, `SELECT generation, base_seq, seed_owed, generation_cause,
				based_at IS NOT DISTINCT FROM CASE WHEN base_seq > 0 THEN '2026-11-01T00:00:00Z'::timestamptz END
				FROM realtime_document WHERE document_id = $1`, id.String()).Scan(&generation, &base, &owed, &cause, &dated); err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			if (generation != 0) != c.drawn || generation == 5 || base != c.base || owed != c.owed || !dated || !equalText(cause, c.cause) {
				t.Errorf("%s, overwrite %t: generation %d, base %d, owed %t, the archive's date %t, cause %v",
					c.name, overwrite, generation, base, owed, dated, cause)
			}
			if c.drawn && generation == before {
				t.Errorf("%s: written over, the document keeps generation %d", c.name, generation)
			}
			before = generation
		}
	}
}

func equalText(a, b *string) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }

// The service over the real store: the gate reads the schema's floor, a writer's first opening
// starts a generation, and after a reset in another use case's transaction the writer before it
// stores nothing.
func TestAWriterOfTheGenerationBeforeStoresNothing(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	docs, work, actor := liveService(ctx, t, postgres.NewRealtimeRepository(), "# Before")
	ref := realtime.Ref{Kind: "page", ID: freshID(t)}
	empty, letter := emptyState, typedLetter

	opened, err := docs.Open(ctx, actor, ref, realtime.StatedNone())
	if err != nil || !opened.Generations || !opened.SeedOwed || opened.SeedText != "# Before" || opened.Head.Generation == 0 {
		t.Fatalf("the first opening answered %+v, %v", opened, err)
	}
	before := opened.Head.Generation
	if _, err := docs.Seed(ctx, actor, ref, before, empty); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	if _, err := docs.Append(ctx, actor, ref, before, letter); err != nil {
		t.Fatalf("appending: %v", err)
	}
	if err := work.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return docs.Reset(ctx, ref, realtime.CauseRestore)
	}); err != nil {
		t.Fatalf("resetting: %v", err)
	}

	_, appendErr := docs.Append(ctx, actor, ref, before, letter)
	for name, err := range map[string]error{"update": appendErr, "snapshot": docs.Compact(ctx, actor, ref, before, 2, letter)} {
		var coded *shared.Error
		if !errors.As(err, &coded) || coded.DetailCode != "realtime.generation_moved" || coded.Params["cause"] != "restore" {
			t.Errorf("the %s of the writer before answered %v", name, err)
		}
	}
	if opened, err = docs.Open(ctx, actor, ref, realtime.StatedKnown(before)); err != nil || !opened.Moved || opened.Snapshot != nil {
		t.Errorf("its reconnect was answered %+v, %v", opened, err)
	}
	opened, err = docs.Open(ctx, actor, ref, realtime.StatedNone())
	if err != nil || opened.Moved || !opened.SeedOwed || opened.Snapshot != nil || len(opened.Updates) != 0 || opened.Head.BaseSeq != 2 {
		t.Errorf("a fresh opening was answered %+v, %v", opened, err)
	}
}

// overtaken runs another transaction's work once, right after a document's head was read.
type overtaken struct {
	realtimerepo.Documents
	then func()
}

func (o *overtaken) Head(ctx context.Context, ref realtime.Ref) (realtime.Head, error) {
	head, err := o.Documents.Head(ctx, ref)
	if then := o.then; then != nil {
		o.then = nil
		then()
	}
	return head, err
}

// A reset that commits while a document is read is not handed out under the generation before it:
// the statements of a read each see what is committed when they run.
func TestAReadOvertakenByAResetMixesNoGenerations(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	store := &overtaken{Documents: postgres.NewRealtimeRepository()}
	docs, work, actor := liveService(ctx, t, store, "text")
	ref := realtime.Ref{Kind: "page", ID: freshID(t)}
	opened, err := docs.Open(ctx, actor, ref, realtime.StatedNone())
	if err != nil {
		t.Fatal(err)
	}
	held := opened.Head.Generation
	if _, err := docs.Seed(ctx, actor, ref, held, emptyState); err != nil {
		t.Fatal(err)
	}
	// next resets the document, seeds the generation that starts and types into it.
	var now int64
	next := func() {
		if err := work.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			if err := docs.Reset(ctx, ref, realtime.CauseRestore); err != nil {
				return err
			}
			head, err := docs.Generation(ctx, ref)
			now = head.Generation
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := docs.Seed(ctx, actor, ref, now, emptyState); err != nil {
			t.Fatal(err)
		}
		if _, err := docs.Append(ctx, actor, ref, now, typedLetter); err != nil {
			t.Fatal(err)
		}
	}

	store.then = next
	caught, err := docs.Since(ctx, actor, ref, held, 1)
	if coded := shared.AsError(err); (coded != nil && coded.DetailCode != "realtime.generation_moved") ||
		len(caught.Updates) != 0 || caught.Snapshot != nil {
		t.Errorf("a catch-up answered %+v, %v; want nothing of the next generation", caught, err)
	}

	held = now
	store.then = next
	if opened, err = docs.Open(ctx, actor, ref, realtime.StatedKnown(held)); err != nil || !opened.Moved || opened.Snapshot != nil || len(opened.Updates) != 0 {
		t.Errorf("an opening of the generation before was answered %+v, %v", opened, err)
	}
	store.then = next
	opened, err = docs.Open(ctx, actor, ref, realtime.StatedNone())
	if err != nil || opened.Head.Generation != now || opened.Snapshot == nil || len(opened.Updates) != 1 {
		t.Errorf("a fresh opening was answered %+v, %v; want generation %d whole", opened, err, now)
	}
}

// An empty document's state, and an update of one letter.
var (
	emptyState  = []byte{0, 0}
	typedLetter = []byte{1, 1, 5, 0, 4, 1, 4, 't', 'e', 'x', 't', 1, 'a', 0}
)

// liveService is the live documents' service over PostgreSQL with its release gate open, and a
// writer of tenant A; every page's text is the one given.
func liveService(
	ctx context.Context, t *testing.T, store realtimerepo.Documents, text string,
) (realtimeservice.Documents, *postgres.UnitOfWork, appshared.ActorContext) {
	t.Helper()
	work := postgres.NewUnitOfWork(appPool(ctx, t))
	docs := realtimeservice.Documents{
		Store: store, Kinds: map[realtime.Kind]realtimeservice.Locator{"page": textLocator(text)},
		Authorizer: everythingPermitted{}, UnitOfWork: work, Clock: clockadapter.System{}, Random: clockadapter.CryptoRandom{},
		Floor: postgres.SchemaLedger{UnitOfWork: work}, GateMigration: 489,
	}
	return docs, work, appshared.ActorContext{
		TenantID: tenantA, AccountID: authorA, Kind: shared.ActorUser, Scopes: []string{"items:read", "items:write"},
	}
}

type textLocator string

func (textLocator) Locate(context.Context, appshared.ActorContext, shared.ID) (realtimeservice.Place, error) {
	return realtimeservice.Place{Read: service.PermissionRead, Write: service.PermissionWriteItems}, nil
}

func (l textLocator) SeedText(context.Context, appshared.ActorContext, shared.ID) (string, error) {
	return string(l), nil
}

type everythingPermitted struct{}

func (everythingPermitted) Authorize(context.Context, appshared.ActorContext, access.Request) error {
	return nil
}

func (everythingPermitted) Permits(context.Context, appshared.ActorContext, access.Request) (bool, error) {
	return true, nil
}

func importLiveDocument(ctx context.Context, pool *pgxpool.Pool, payload []byte, open, overwrite bool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, tenantA.String()); err != nil {
			return err
		}
		_, err := sqlc.New(tx).ImportRealtimeDocument(ctx, sqlc.ImportRealtimeDocumentParams{Payload: payload, GateOpen: open, Overwrite: overwrite})
		return err
	})
}
