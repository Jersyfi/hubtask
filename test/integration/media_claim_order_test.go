// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	mediarepo "github.com/Jersyfi/hubtask/core/application/repository/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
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
