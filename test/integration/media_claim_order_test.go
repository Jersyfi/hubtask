// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"sync"
	"testing"
	"time"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	"github.com/Jersyfi/hubtask/core/application/service/jumble"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/storage"
)

// pausingClaimer claims through the repository and stops after its first claim until released.
type pausingClaimer struct {
	claimed int
	first   chan<- struct{}
	release <-chan struct{}
}

func (p *pausingClaimer) Claim(ctx context.Context, id shared.ID) error {
	if err := mediaRepo().Claim(ctx, id); err != nil {
		return err
	}
	p.claimed++
	if p.claimed == 1 {
		p.first <- struct{}{}
		<-p.release
	}
	return nil
}

// claimInTurns claims the files as a save does, given in the order a scene names them, in one
// transaction that stops after the first claim until released, and answers its outcome.
func claimInTurns(ctx context.Context, t *testing.T, files []shared.ID, first chan<- struct{}, release <-chan struct{}) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		done <- write(ctx, t, tenantA, func(ctx context.Context) error {
			return mediarepo.ClaimInOrder(ctx, &pausingClaimer{first: first, release: release}, files, nil)
		})
	}()
	return done
}

// Two saves that name the same two files in opposite order claim them in one order, so neither
// deadlocks (reproduced as SQLSTATE 40P01 while each claimed in the order it named them).
func TestTwoSavesClaimingTwoFilesInOppositeOrderDoNotDeadlock(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	a, _ := raceFile(ctx, t, store, time.Time{})
	b, _ := raceFile(ctx, t, store, time.Time{})

	firstA, firstB, release := make(chan struct{}, 1), make(chan struct{}, 1), make(chan struct{})
	one := claimInTurns(ctx, t, []shared.ID{a, b}, firstA, release)
	<-firstA
	two := claimInTurns(ctx, t, []shared.ID{b, a}, firstB, release)
	// The second save either claimed its first file too - the order that deadlocked - or waits on
	// the first save's row.
	deadline := time.Now().Add(10 * time.Second)
	for waiting := false; !waiting; {
		select {
		case <-firstB:
			waiting = true
		default:
			waiting = countIn(ctx, t, `SELECT count(*) FROM pg_stat_activity
				WHERE wait_event_type = 'Lock' AND query LIKE '%UPDATE media_object SET ref_count = ref_count + 1%'`) > 0
		}
		if !waiting && time.Now().After(deadline) {
			t.Fatal("the second save neither claimed nor waited")
		}
		time.Sleep(20 * time.Millisecond)
	}
	close(release)
	for _, done := range []<-chan error{one, two} {
		if err := awaitErr(t, done, "a save"); err != nil {
			t.Errorf("a save failed: %v", err)
		}
	}
}

// A recount beside a save of two files, whichever order the save names them in: both lock in
// ascending id order, so neither deadlocks (reproduced as SQLSTATE 40P01 before).
func TestARecountBesideASaveClaimingTwoFilesDoesNotDeadlock(t *testing.T) {
	ctx := context.Background()
	store := storage.NewLocalStorage(t.TempDir())
	a, _ := raceFile(ctx, t, store, time.Time{})
	b, _ := raceFile(ctx, t, store, time.Time{})

	for _, order := range [][]shared.ID{{a, b}, {b, a}} {
		first, release := make(chan struct{}, 1), make(chan struct{})
		save := claimInTurns(ctx, t, order, first, release)
		<-first
		pass := passBesideAWait(ctx, t, racePass(ctx, t, store, raceAt))
		close(release)
		if err := awaitErr(t, save, "the save"); err != nil {
			t.Errorf("the save claiming %v failed: %v", order, err)
		}
		if err := awaitErr(t, pass, "the pass"); err != nil {
			t.Errorf("the pass beside the save claiming %v failed: %v", order, err)
		}
	}
}

// pausingMedia is the media repository with its claims paused after the first, as pausingClaimer.
type pausingMedia struct {
	postgres.MediaRepository
	claimer *pausingClaimer
}

func (p pausingMedia) Claim(ctx context.Context, id shared.ID) error { return p.claimer.Claim(ctx, id) }

func pausing(first chan<- struct{}, release <-chan struct{}) pausingMedia {
	return pausingMedia{MediaRepository: mediaRepo(), claimer: &pausingClaimer{first: first, release: release}}
}

// claimsInOneOrder runs a use case that places two files, through save, in each order: two saves in
// opposite order, then a pass beside a save in each order. Each save stops after its first claim
// until released; none of them deadlocks.
func claimsInOneOrder(
	ctx context.Context, t *testing.T, store storage.LocalStorage, tenant shared.ID,
	save func(order int, media pausingMedia) error,
) {
	t.Helper()
	start := func(order int, first chan<- struct{}, release <-chan struct{}) <-chan error {
		done := make(chan error, 1)
		go func() { done <- save(order, pausing(first, release)) }()
		return done
	}

	firstA, firstB, release := make(chan struct{}, 1), make(chan struct{}, 1), make(chan struct{})
	// Released on every way out, so a failed wait leaves no transaction open.
	releaseAll := sync.OnceFunc(func() { close(release) })
	defer releaseAll()
	one := start(0, firstA, release)
	awaitFirstClaim(t, firstA, one)
	two := start(1, firstB, release)
	// The second save claims too, or waits on the first: an intake entry on a file's row, a copy
	// already while it writes its rows (InsertWorkItemCopy), before it claims anything.
	deadline := time.Now().Add(10 * time.Second)
	for waiting := false; !waiting; {
		select {
		case <-firstB:
			waiting = true
		default:
			waiting = countIn(ctx, t, `SELECT count(*) FROM pg_stat_activity
				WHERE datname = current_database() AND wait_event_type = 'Lock'`) > 0
		}
		if !waiting && time.Now().After(deadline) {
			t.Fatal("the second save neither claimed nor waited")
		}
		time.Sleep(20 * time.Millisecond)
	}
	releaseAll()
	for _, done := range []<-chan error{one, two} {
		if err := awaitErr(t, done, "a save"); err != nil {
			t.Errorf("a save beside another failed: %v", err)
		}
	}

	for order := range 2 {
		first, release := make(chan struct{}, 1), make(chan struct{})
		releaseIt := sync.OnceFunc(func() { close(release) })
		defer releaseIt()
		done := start(order, first, release)
		awaitFirstClaim(t, first, done)
		pass := passOfBesideAWait(ctx, t, racePass(ctx, t, store, raceAt), tenant)
		releaseIt()
		if err := awaitErr(t, done, "the save"); err != nil {
			t.Errorf("the save in order %d beside a pass failed: %v", order, err)
		}
		if err := awaitErr(t, pass, "the pass"); err != nil {
			t.Errorf("the pass beside the save in order %d failed: %v", order, err)
		}
	}
}

// awaitFirstClaim waits until the save claimed its first file; a save that ends before it fails.
func awaitFirstClaim(t *testing.T, first <-chan struct{}, done <-chan error) {
	t.Helper()
	select {
	case <-first:
	case err := <-done:
		t.Fatalf("the save ended before its first claim: %v", err)
	case <-time.After(30 * time.Second):
		t.Fatal("the save did not claim")
	}
}

// An intake entry with two attachments claims them in one order, whichever order it names them in.
func TestIntakeEntriesWithTwoAttachmentsDoNotDeadlock(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	store := storage.NewLocalStorage(t.TempDir())
	a, _ := raceFile(ctx, t, store, time.Time{})
	b, _ := raceFile(ctx, t, store, time.Time{})
	named := [][]shared.ID{{a, b}, {b, a}}

	claimsInOneOrder(ctx, t, store, tenantA, func(order int, media pausingMedia) error {
		_, err := jumble.SubmitJumbleEntry{Writer: jumble.Writer{
			Entries: jumbleRepo(), Media: media, Authorizer: realAuthoriser(ctx, t),
			UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)),
			Clock:      clockadapter.System{}, IDs: clockadapter.NewUUIDv7(clockadapter.System{}),
		}}.Execute(ctx, itemWriter(tenantA, authorA), jumble.SubmitCommand{
			RawBody: "two attachments", Attachments: named[order],
		})
		return err
	})
}

// A copy of an entry with its subtree claims every file the subtree names in one order: one tree
// names b above a, the other a above b. Each tree is in a collection of its own, so the two copies
// meet only on their files; the workspace is the test's own, so its ladder is the default one
// whatever other tests changed in theirs.
func TestCopiesOfSubtreesNamingTwoFilesDoNotDeadlock(t *testing.T) {
	ctx := context.Background()
	tenant, author := freshID(t), freshID(t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO tenant (id, slug, display_name) VALUES ($1, $2, 'Copies')`,
			[]any{tenant.String(), slugOf(tenant)}},
		{`INSERT INTO account (id, tenant_id, email, display_name) VALUES ($1, $2, $3, 'Copier')`,
			[]any{author.String(), tenant.String(), "copier-" + author.String() + "@example.org"}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, role) VALUES ($1, $2, $3, 'TENANT', 'ADMIN')`,
			[]any{freshID(t).String(), tenant.String(), author.String()}},
	} {
		if _, err := adminPool(ctx, t).Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding the workspace: %v", err)
		}
	}
	store := storage.NewLocalStorage(t.TempDir())
	a, _ := raceFileIn(ctx, t, store, tenant, author, time.Time{})
	b, _ := raceFileIn(ctx, t, store, tenant, author, time.Time{})
	registry := bulkCatalogueFor(ctx, t)
	actor := itemWriter(tenant, author)

	tree := func(above, below shared.ID) shared.ID {
		t.Helper()
		_, collection := hubWithCollection(ctx, t, tenant, author)
		root, err := registry.Invoke(ctx, "CreateWorkItem", actor, map[string]any{
			"type": "TASK", "collection_id": collection.String(), "title": freshName(t),
		})
		if err != nil {
			t.Fatalf("the task: %v", err)
		}
		child, err := registry.Invoke(ctx, "CreateWorkItem", actor, map[string]any{
			"type": "WORK_PACKAGE", "parent_id": root.String("id"), "title": freshName(t),
		})
		if err != nil {
			t.Fatalf("the work package: %v", err)
		}
		rootID, childID := shared.ID(root.String("id")), shared.ID(child.String("id"))
		for item, file := range map[shared.ID]shared.ID{rootID: above, childID: below} {
			if err := write(ctx, t, tenant, func(ctx context.Context) error {
				if _, err := mediaRepo().Add(ctx, item, file, shared.HLC{}); err != nil {
					return err
				}
				return mediaRepo().Claim(ctx, file)
			}); err != nil {
				t.Fatalf("attaching: %v", err)
			}
		}
		return rootID
	}
	roots := []shared.ID{tree(b, a), tree(a, b)}

	claimsInOneOrder(ctx, t, store, tenant, func(order int, media pausingMedia) error {
		_, err := duplicatorWith(ctx, t, media).Execute(ctx, actor, work.DuplicateWorkItemCommand{
			ItemID: roots[order], IncludeSubtree: true,
		})
		return err
	})
}

// coverFileIn seeds a confirmed upload staged as a cover, of author's in the workspace given.
func coverFileIn(ctx context.Context, t *testing.T, tenant, author shared.ID) shared.ID {
	t.Helper()
	id := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, checksum, usage,
		  status, created_by, created_at)
		VALUES ($1, $2, $3, 'image/png', 9, $4, 'COVER', 'READY', $5, $6)`,
		id.String(), tenant.String(), "media/"+tenant.String()+"/"+id.String(), "sha-"+id.String(),
		author.String(), raceAt.Add(-24*time.Hour)); err != nil {
		t.Fatalf("seeding the cover's file: %v", err)
	}
	return id
}

// An atomic bulk runs every operation in one transaction, and the transaction claims every cover's
// file together before its commit, in ascending id order: two bulks that create two entries with
// image covers, naming the two files in opposite order, do not deadlock beside each other (they
// already wait on each other while writing their entries, InsertWorkItem) or beside a pass
// (reproduced as SQLSTATE 40P01 while each operation claimed its cover in the bulk's order).
func TestAtomicBulksCoveringWithTwoFilesDoNotDeadlock(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	store := storage.NewLocalStorage(t.TempDir())
	// A collection per bulk, so that the two meet only on their files.
	collections := []shared.ID{collectionFor(ctx, t, tenantB, authorB), collectionFor(ctx, t, tenantB, authorB)}
	a, b := coverFileIn(ctx, t, tenantB, authorB), coverFileIn(ctx, t, tenantB, authorB)
	named := [][]shared.ID{{a, b}, {b, a}}
	actor := itemWriter(tenantB, authorB)

	claimsInOneOrder(ctx, t, store, tenantB, func(order int, media pausingMedia) error {
		operations := make([]work.BulkOperation, 0, 2)
		for _, file := range named[order] {
			operations = append(operations, work.BulkOperation{Op: "CREATE_ITEM", Payload: map[string]any{
				"type": "TASK", "collection_id": collections[order].String(), "title": freshName(t),
				"cover": map[string]any{"kind": "IMAGE", "media_id": file.String()},
			}})
		}
		unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
		result, err := work.BulkUpdateWorkItems{
			Catalogue: itemCatalogueWith(ctx, t, media), Audit: postgres.NewAuditSink(clockadapter.NewUUIDv7(clockadapter.System{})),
			UnitOfWork: unitOfWork, Clock: clockadapter.System{},
		}.Execute(ctx, actor, work.BulkUpdateWorkItemsCommand{Atomic: true, Operations: operations})
		if err != nil {
			return err
		}
		for _, outcome := range result.Outcomes {
			if outcome.Err != nil {
				return outcome.Err
			}
		}
		return nil
	})
}
