// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package idempotency

import (
	"context"
	"errors"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/idempotency"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/stepup"
)

var (
	tenant = shared.ID("018f2a1b-0000-7000-8000-0000000000ab")
	key    = repository.Key{Key: "5f9d1f8e-0000-4000-8000-000000000001", Endpoint: "POST /api/v1/containers"}
	hash   = []byte("the-request-hash")
)

type unitOfWork struct{ scopes []persistence.Scope }

func (u *unitOfWork) Within(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	u.scopes = append(u.scopes, scope)
	return fn(ctx)
}

func (u *unitOfWork) WithinReadOnly(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	return u.Within(ctx, scope, fn)
}

type store struct {
	existing repository.Record
	reserved bool
	findErr  error

	reservedFor shared.ID

	completedStatus int
	completedBody   []byte
	completeCalls   int
	releaseCalls    int
}

func (s *store) Reserve(_ context.Context, key repository.Key, _ []byte) (repository.Record, bool, error) {
	s.reservedFor = key.Account
	return s.existing, s.reserved, s.findErr
}

func (s *store) Complete(_ context.Context, _ repository.Key, status int, body []byte) error {
	s.completeCalls++
	s.completedStatus, s.completedBody = status, body
	return nil
}

func (s *store) Release(_ context.Context, _ repository.Key) error {
	s.releaseCalls++
	return nil
}

func actor() appshared.ActorContext {
	return appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant}
}

func TestAFirstAttemptRuns(t *testing.T) {
	uow := &unitOfWork{}
	guard := Guard{Store: &store{reserved: true}, UnitOfWork: uow}

	attempt, err := guard.Begin(t.Context(), actor(), key, hash)
	if err != nil {
		t.Fatalf("begin failed: %v", err)
	}
	if attempt.IsReplay() {
		t.Error("a fresh key was answered as a replay")
	}
	if len(uow.scopes) != 1 || uow.scopes[0].TenantID != tenant {
		t.Errorf("scopes = %+v", uow.scopes)
	}
}

func TestARepeatOfTheSameRequestIsReplayed(t *testing.T) {
	guard := Guard{
		Store: &store{existing: repository.Record{
			RequestHash: hash, Status: 201, Body: []byte(`{"id":"x"}`),
		}},
		UnitOfWork: &unitOfWork{},
	}

	attempt, err := guard.Begin(t.Context(), actor(), key, hash)
	if err != nil {
		t.Fatalf("begin failed: %v", err)
	}
	if !attempt.IsReplay() {
		t.Fatal("the repeat was not recognised")
	}
	if attempt.Replay.Status != 201 || string(attempt.Replay.Body) != `{"id":"x"}` {
		t.Errorf("replay = %+v", attempt.Replay)
	}
}

// The same key with a different body is a client bug. Answering it with the first request's
// result would confirm something the client never asked for.
func TestTheSameKeyForADifferentRequestIsAConflict(t *testing.T) {
	guard := Guard{
		Store:      &store{existing: repository.Record{RequestHash: []byte("a-different-hash"), Status: 201}},
		UnitOfWork: &unitOfWork{},
	}

	_, err := guard.Begin(t.Context(), actor(), key, hash)
	if !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("error = %v, want conflict", err)
	}
	var domainErr *shared.Error
	if errors.As(err, &domainErr) && domainErr.DetailCode != "idempotency.key_reused" {
		t.Errorf("detail = %q", domainErr.DetailCode)
	}
}

// Two requests arriving together: one reserves, the other finds a record with no answer yet. It
// is a race, not a repeat, and answering it from an empty record would invent a response.
func TestARequestArrivingDuringTheFirstIsAConflict(t *testing.T) {
	guard := Guard{
		Store:      &store{existing: repository.Record{RequestHash: hash}},
		UnitOfWork: &unitOfWork{},
	}

	_, err := guard.Begin(t.Context(), actor(), key, hash)
	if !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("error = %v, want conflict", err)
	}
	var domainErr *shared.Error
	if errors.As(err, &domainErr) && domainErr.DetailCode != "idempotency.in_progress" {
		t.Errorf("detail = %q", domainErr.DetailCode)
	}
}

func TestAnAnswerIsStored(t *testing.T) {
	store := &store{}
	guard := Guard{Store: store, UnitOfWork: &unitOfWork{}}

	if err := guard.Complete(t.Context(), actor(), key, Answer{Status: 201, Body: []byte(`{"id":"x"}`)}); err != nil {
		t.Fatalf("complete failed: %v", err)
	}
	if store.completedStatus != 201 || string(store.completedBody) != `{"id":"x"}` {
		t.Errorf("stored %d %q", store.completedStatus, store.completedBody)
	}
}

// A 5xx is not a decision the server stands behind. Storing it would turn one bad minute into a
// permanent answer for that key - and leaving the reservation would turn it into "in progress"
// for as long as the record lives, so the key is released for the retry.
func TestAServerFailureIsReleasedRatherThanStored(t *testing.T) {
	store := &store{}
	guard := Guard{Store: store, UnitOfWork: &unitOfWork{}}

	for _, status := range []int{500, 502, 503} {
		if err := guard.Complete(t.Context(), actor(), key, Answer{Status: status}); err != nil {
			t.Fatalf("complete failed: %v", err)
		}
	}
	if store.completeCalls != 0 {
		t.Errorf("%d server failures were stored", store.completeCalls)
	}
	if store.releaseCalls != 3 {
		t.Errorf("%d of 3 reservations were released", store.releaseCalls)
	}
}

// A demand for a proof is not an outcome of the intent: the request was not attempted. The
// client's retry carries the proof under the same key - that is what "the same intent" means to
// it - and a replay of the demand would refuse every privileged action forever.
func TestAStepUpDemandIsReleasedRatherThanStored(t *testing.T) {
	store := &store{}
	guard := Guard{Store: store, UnitOfWork: &unitOfWork{}}

	demand := Answer{Status: 403, Body: []byte(`{"code":"forbidden","detail_code":"auth.step_up_required"}`),
		DetailCode: stepup.CodeRequired}
	if err := guard.Complete(t.Context(), actor(), key, demand); err != nil {
		t.Fatalf("complete failed: %v", err)
	}
	if store.completeCalls != 0 || store.releaseCalls != 1 {
		t.Errorf("stored %d, released %d; want 0 and 1", store.completeCalls, store.releaseCalls)
	}

	// Any other 403 is a decision about the request, and stays one.
	refusal := Answer{Status: 403, Body: []byte(`{"code":"forbidden"}`)}
	if err := guard.Complete(t.Context(), actor(), key, refusal); err != nil {
		t.Fatalf("complete failed: %v", err)
	}
	if store.completeCalls != 1 {
		t.Error("a plain refusal was not stored")
	}
}

// A 4xx is a decision: the same request will be refused the same way, so a repeat may as well be
// answered from the record.
func TestAClientErrorIsStored(t *testing.T) {
	store := &store{}
	guard := Guard{Store: store, UnitOfWork: &unitOfWork{}}

	if err := guard.Complete(t.Context(), actor(), key, Answer{Status: 422, Body: []byte(`{"code":"validation_failed"}`)}); err != nil {
		t.Fatalf("complete failed: %v", err)
	}
	if store.completeCalls != 1 {
		t.Error("a client error was not stored")
	}
}

func TestAStoreFailureSurfaces(t *testing.T) {
	guard := Guard{
		Store:      &store{findErr: shared.ErrUnavailable},
		UnitOfWork: &unitOfWork{},
	}

	if _, err := guard.Begin(t.Context(), actor(), key, hash); !errors.Is(err, shared.ErrUnavailable) {
		t.Errorf("error = %v", err)
	}
}

var (
	alice = shared.ID("018f2a1b-0000-7000-8000-0000000000a1")
	bob   = shared.ID("018f2a1b-0000-7000-8000-0000000000b2")
)

func person(account shared.ID) appshared.ActorContext {
	a := actor()
	a.AccountID = account
	return a
}

// Inside one workspace a second account that repeats another's key and body is refused, never
// answered the other account's stored answer.
func TestAnotherAccountsKeyIsRefusedNotReplayed(t *testing.T) {
	answered := repository.Record{RequestHash: hash, Status: 201, Body: []byte(`{"id":"x"}`), Account: alice}
	for _, existing := range []repository.Record{answered, {RequestHash: hash, Account: alice}} {
		guard := Guard{Store: &store{existing: existing}, UnitOfWork: &unitOfWork{}}
		attempt, err := guard.Begin(t.Context(), person(bob), key, hash)
		if attempt.IsReplay() {
			t.Fatal("another account's stored answer was replayed")
		}
		var domainErr *shared.Error
		if !errors.As(err, &domainErr) || domainErr.DetailCode != "idempotency.key_reused" {
			t.Errorf("err = %v, want idempotency.key_reused", err)
		}
	}
}

func TestTheSameAccountsRepeatIsReplayed(t *testing.T) {
	existing := repository.Record{RequestHash: hash, Status: 201, Body: []byte(`{}`), Account: alice}
	guard := Guard{Store: &store{existing: existing}, UnitOfWork: &unitOfWork{}}
	attempt, err := guard.Begin(t.Context(), person(alice), key, hash)
	if err != nil || !attempt.IsReplay() {
		t.Errorf("attempt = %+v, err = %v; want the replay", attempt, err)
	}
}

// A record an older server wrote, or one an actor without an account reserved, names nobody and
// is served as today for its day.
func TestARecordWithoutAnAccountIsReplayedAsToday(t *testing.T) {
	existing := repository.Record{RequestHash: hash, Status: 201, Body: []byte(`{}`)}
	guard := Guard{Store: &store{existing: existing}, UnitOfWork: &unitOfWork{}}
	attempt, err := guard.Begin(t.Context(), person(bob), key, hash)
	if err != nil || !attempt.IsReplay() {
		t.Errorf("attempt = %+v, err = %v; want the replay", attempt, err)
	}
}

func TestAKeyIsReservedForTheActorsAccount(t *testing.T) {
	s := &store{reserved: true}
	if _, err := (Guard{Store: s, UnitOfWork: &unitOfWork{}}).Begin(t.Context(), person(alice), key, hash); err != nil {
		t.Fatal(err)
	}
	if s.reservedFor != alice {
		t.Errorf("reserved for %q, want the actor's account", s.reservedFor)
	}
}
