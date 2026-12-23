// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"slices"
	"sync"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/sync"
	syncservice "github.com/Jersyfi/hubtask/core/application/service/sync"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	syncdomain "github.com/Jersyfi/hubtask/core/domain/model/sync"
	workdomain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// SY-7 where the two pushes arrive at the same moment: two tabs of one person share one queue, and
// both push it when the connection comes back.

// eachRegistry answers a use case from the first catalogue that holds it.
type eachRegistry []*usecase.Registry

func (e eachRegistry) Invoke(
	ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	for _, registry := range e {
		if _, found := registry.Lookup(name); found {
			return registry.Invoke(ctx, name, actor, in)
		}
	}
	return nil, shared.ErrInternal.WithDetail("usecase.unknown")
}

type pushRace struct {
	push       syncservice.PushChanges
	actor      appshared.ActorContext
	collection shared.ID
	// template is applied by TEMPLATE_APPLY; each application adds one entry titled templated.
	template  string
	templated string
}

func racingPush(ctx context.Context, t *testing.T) pushRace {
	t.Helper()
	seedMemberships(ctx, t)
	collection := collectionFor(ctx, t, tenantB, authorB)
	beyond := beyondEntryCatalogue(ctx, t)
	merges, comments, _ := mergeCatalogueFor(ctx, t)
	commenting, err := usecase.NewRegistry(nil, comments.Descriptor())
	if err != nil {
		t.Fatalf("building the comments' catalogue: %v", err)
	}
	actor := beyondEntryActor(tenantB, authorB)
	actor.Scopes = append(slices.Clone(actor.Scopes), "comments:write")
	title := "Raced " + freshName(t)
	template, err := beyond.Invoke(ctx, "CreateTemplate", actor, usecase.Input{
		"scope_type": string(workdomain.TemplateScopeCollection), "scope_id": collection.String(),
		"name": title, "root_type": "TASK", "nodes": []any{map[string]any{"type": "TASK", "title": title}},
	})
	if err != nil {
		t.Fatalf("creating the template: %v", err)
	}
	push := pushFor(ctx, t, 365*24*time.Hour)
	push.Catalogue = eachRegistry{beyond, merges, commenting}
	push.Clocks = postgres.NewChangeLog()
	return pushRace{push: push, actor: actor, collection: collection, template: template.String("id"), templated: title}
}

// together pushes each queue in its own call, all released at the same moment, and answers what
// each was told. No delay is added: the race is the one two tabs run.
func (r pushRace) together(ctx context.Context, t *testing.T, queues ...[]syncservice.Mutation) [][]syncservice.Result {
	t.Helper()
	device, start := freshID(t), make(chan struct{})
	answers, failures := make([][]syncservice.Result, len(queues)), make([]error, len(queues))
	var done sync.WaitGroup
	for i, queue := range queues {
		done.Add(1)
		go func() {
			defer done.Done()
			<-start
			response, err := r.push.Push(ctx, r.actor, syncservice.PushRequest{
				DeviceID: device, Platform: "web", Mutations: queue,
			})
			answers[i], failures[i] = response.Results, err
		}()
	}
	close(start)
	done.Wait()
	for i, err := range failures {
		if err != nil {
			t.Fatalf("push %d: %v", i, err)
		}
	}
	return answers
}

func (r pushRace) creation(t *testing.T, item shared.ID, title string) syncservice.Mutation {
	t.Helper()
	return syncservice.Mutation{OpID: freshID(t), Kind: syncdomain.ItemCreate, ItemID: item, HLC: readingAt(t, 1),
		Payload: map[string]any{"type": "TASK", "collection_id": r.collection.String(), "title": title}}
}

func (r pushRace) application(t *testing.T) syncservice.Mutation {
	t.Helper()
	return syncservice.Mutation{OpID: freshID(t), Kind: syncdomain.TemplateApply, HLC: readingAt(t, 12),
		Payload: map[string]any{"template_id": r.template, "collection_id": r.collection.String(), "anchor_date": "2027-07-01"}}
}

// asAnswered is a result in the form a client is sent, so that a stored answer and a fresh one
// compare by what they say.
func asAnswered(t *testing.T, result syncservice.Result) string {
	t.Helper()
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("encoding a result: %v", err)
	}
	return string(encoded)
}

// The outcome, which either guard brings about alone: the reservation, or the record that says it was
// not written. Each is held by its own test: the reservation by
// TestAnOperationWhoseFirstPushRolledBackIsAppliedByTheSecond, the record by
// TestAnOperationRecordedWithoutAReservationIsUndoneHere. The lookup after the reservation only
// saves work, and no test holds it.
func TestTwoSimultaneousPushesOfOneOperationApplyItOnceAndAnswerTheSame(t *testing.T) {
	const pairs = 50
	ctx := context.Background()
	race := racingPush(ctx, t)
	entry := freshID(t)
	if _, err := race.push.Push(ctx, race.actor, syncservice.PushRequest{
		DeviceID: freshID(t), Mutations: []syncservice.Mutation{race.creation(t, entry, "Commented and renamed")},
	}); err != nil {
		t.Fatalf("creating the entry: %v", err)
	}

	for _, kind := range []struct {
		name string
		next func(n int) syncservice.Mutation
		// effects counts what applying the operations so far left behind.
		effects func() int
	}{
		{"a template applied", func(int) syncservice.Mutation { return race.application(t) }, func() int {
			return countIn(ctx, t, `SELECT count(*) FROM work_item WHERE title = $1`, race.templated)
		}},
		{"an entry created", func(int) syncservice.Mutation {
			return race.creation(t, freshID(t), "Created by "+race.templated)
		}, func() int {
			return countIn(ctx, t, `SELECT count(*) FROM work_item WHERE title = $1`, "Created by "+race.templated)
		}},
		{"a comment added", func(int) syncservice.Mutation {
			return syncservice.Mutation{OpID: freshID(t), Kind: syncdomain.CommentAdd, ItemID: entry, HLC: readingAt(t, 2),
				Payload: map[string]any{"body": "Said once"}}
		}, func() int {
			return countIn(ctx, t, `SELECT count(*) FROM comment WHERE item_id = $1`, entry.String())
		}},
		{"a version counted", func(n int) syncservice.Mutation {
			return syncservice.Mutation{OpID: freshID(t), Kind: syncdomain.ItemPatch, ItemID: entry,
				Fields: map[string]syncservice.FieldChange{
					"title": {Value: "Renamed " + time.Duration(n).String(), HLC: readingAt(t, 20+n)}}}
		}, func() int {
			return countIn(ctx, t, `SELECT version FROM work_item WHERE id = $1`, entry.String())
		}},
	} {
		t.Run(kind.name, func(t *testing.T) {
			twice, refused, differing := 0, 0, 0
			for n := range pairs {
				operation, before := kind.next(n), kind.effects()
				answers := race.together(ctx, t, []syncservice.Mutation{operation}, []syncservice.Mutation{operation})
				if kind.effects()-before != 1 {
					twice++
				}
				for _, answer := range answers {
					if answer[0].Result != syncdomain.Applied {
						refused++
					}
				}
				if asAnswered(t, answers[0][0]) != asAnswered(t, answers[1][0]) {
					differing++
				}
			}
			if twice+refused+differing > 0 {
				t.Errorf("of %d pairs: %d not applied exactly once, %d callers not told it was applied, %d pairs told different things",
					pairs, twice, refused, differing)
			}
		})
	}
}

// Two queues that share their operations in opposite order: each transaction holds one operation,
// so neither push waits for one the other will not let go.
func TestTwoPushesSharingOperationsInOppositeOrderBothEnd(t *testing.T) {
	ctx := context.Background()
	race := racingPush(ctx, t)
	for range 10 {
		before := countIn(ctx, t, `SELECT count(*) FROM work_item WHERE title = $1`, race.templated)
		queue := []syncservice.Mutation{}
		for range 5 {
			queue = append(queue, race.application(t))
		}
		reversed := slices.Clone(queue)
		slices.Reverse(reversed)
		answers := race.together(ctx, t, queue, reversed)
		if added := countIn(ctx, t, `SELECT count(*) FROM work_item WHERE title = $1`, race.templated) - before; added != len(queue) {
			t.Errorf("%d operations in two orders left %d entries", len(queue), added)
		}
		slices.Reverse(answers[1])
		for i := range queue {
			if asAnswered(t, answers[0][i]) != asAnswered(t, answers[1][i]) {
				t.Errorf("operation %d was answered %+v and %+v", i, answers[0][i], answers[1][i])
			}
		}
	}
}

// firstRolledBack lets the first application through its writes and then fails it, after the second
// push had the time to arrive at the reservation.
type firstRolledBack struct {
	syncservice.Catalogue
	applied, release chan struct{}
	once             *sync.Once
}

func (f firstRolledBack) Invoke(
	ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	out, err := f.Catalogue.Invoke(ctx, name, actor, in)
	f.once.Do(func() {
		close(f.applied)
		<-f.release
		out, err = nil, shared.ErrUnavailable.WithDetail("test.dependency_down")
	})
	return out, err
}

func TestAnOperationWhoseFirstPushRolledBackIsAppliedByTheSecond(t *testing.T) {
	ctx := context.Background()
	race := racingPush(ctx, t)
	catalogue := firstRolledBack{Catalogue: race.push.Catalogue,
		applied: make(chan struct{}), release: make(chan struct{}), once: &sync.Once{}}
	race.push.Catalogue = catalogue
	request := syncservice.PushRequest{DeviceID: freshID(t), Mutations: []syncservice.Mutation{race.application(t)}}

	first := make(chan error, 1)
	go func() {
		_, err := race.push.Push(ctx, race.actor, request)
		first <- err
	}()
	<-catalogue.applied
	second := make(chan syncservice.PushResponse, 1)
	go func() {
		response, err := race.push.Push(ctx, race.actor, request)
		if err != nil {
			t.Errorf("the second push: %v", err)
		}
		second <- response
	}()
	waited := reservationWaiter(ctx, t)
	close(catalogue.release)
	if !waited {
		t.Error("no push waited for the operation the other one holds")
	}

	if err := <-first; shared.AsError(err).DetailCode != "test.dependency_down" {
		t.Errorf("the first push answered %v", err)
	}
	if response := <-second; len(response.Results) != 1 || response.Results[0].Result != syncdomain.Applied {
		t.Errorf("the second push answered %+v", response.Results)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM work_item WHERE title = $1`, race.templated); rows != 1 {
		t.Errorf("%d entries, want one", rows)
	}
}

// reservationWaiter answers whether, within ten seconds, a transaction waits for an advisory lock another
// one holds.
func reservationWaiter(ctx context.Context, t *testing.T) bool {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if countIn(ctx, t, `SELECT count(*) FROM pg_locks WHERE locktype = 'advisory' AND NOT granted`) > 0 {
			return true
		}
		time.Sleep(5 * time.Millisecond)
	}
	return false
}

// unreserving is the operation log as a server of the release before uses it: it reserves nothing and
// does not ask whether its record was written.
type unreserving struct{ postgres.SyncOpLog }

func (unreserving) Reserve(context.Context, shared.ID) error { return nil }

func (c unreserving) Record(ctx context.Context, record repository.OpRecord) (bool, error) {
	_, err := c.SyncOpLog.Record(ctx, record)
	return true, err
}

// During a rolling update the other push may run on a server that reserves nothing. Where that
// server records first, this one finds its own record unwritten and undoes what it applied.
func TestAnOperationRecordedWithoutAReservationIsUndoneHere(t *testing.T) {
	ctx := context.Background()
	race := racingPush(ctx, t)
	older := race.push
	older.Ops = unreserving{}
	request := syncservice.PushRequest{DeviceID: freshID(t), Mutations: []syncservice.Mutation{race.application(t)}}

	var olderAnswer syncservice.PushResponse
	race.push.Catalogue = meanwhile{Catalogue: race.push.Catalogue, do: func() {
		var err error
		if olderAnswer, err = older.Push(ctx, race.actor, request); err != nil {
			t.Errorf("the older server's push: %v", err)
		}
	}}
	answer, err := race.push.Push(ctx, race.actor, request)
	if err != nil {
		t.Fatalf("pushing: %v", err)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM work_item WHERE title = $1`, race.templated); rows != 1 {
		t.Errorf("%d entries, want one", rows)
	}
	if asAnswered(t, answer.Results[0]) != asAnswered(t, olderAnswer.Results[0]) {
		t.Errorf("the two were told %+v and %+v", answer.Results[0], olderAnswer.Results[0])
	}
}

// refusing lets a use case write and then refuses it.
type refusing struct{ syncservice.Catalogue }

func (r refusing) Invoke(
	ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	if _, err := r.Catalogue.Invoke(ctx, name, actor, in); err != nil {
		return nil, err
	}
	return nil, shared.ErrForbidden.WithDetail("test.refused")
}

// beforeRefusal runs something else once a refused application is rolled back and its reservation
// with it, before the refusal is recorded.
type beforeRefusal struct {
	postgres.SyncOpLog
	do func()
}

func (b beforeRefusal) Record(ctx context.Context, record repository.OpRecord) (bool, error) {
	if record.Result == syncdomain.Rejected {
		b.do()
	}
	return b.SyncOpLog.Record(ctx, record)
}

// A refusal is recorded in a transaction of its own. Where another push applied the operation
// between the two, that push's record stands, and the refused caller is told what it says.
func TestARefusalAnswersWhatAnotherPushRecordedFirst(t *testing.T) {
	ctx := context.Background()
	race := racingPush(ctx, t)
	request := syncservice.PushRequest{DeviceID: freshID(t), Mutations: []syncservice.Mutation{race.application(t)}}

	var applied syncservice.PushResponse
	refused := race.push
	refused.Catalogue = refusing{race.push.Catalogue}
	refused.Ops = beforeRefusal{do: func() {
		var err error
		if applied, err = race.push.Push(ctx, race.actor, request); err != nil {
			t.Errorf("the push in between: %v", err)
		}
	}}
	answer, err := refused.Push(ctx, race.actor, request)
	if err != nil {
		t.Fatalf("pushing: %v", err)
	}
	if len(applied.Results) != 1 || applied.Results[0].Result != syncdomain.Applied {
		t.Fatalf("the push in between answered %+v", applied.Results)
	}
	if asAnswered(t, answer.Results[0]) != asAnswered(t, applied.Results[0]) {
		t.Errorf("the refused caller was told %+v, the record says %+v", answer.Results[0], applied.Results[0])
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM work_item WHERE title = $1`, race.templated); rows != 1 {
		t.Errorf("%d entries, want one", rows)
	}
}

// meanwhile runs something else between a push's reservation and its application.
type meanwhile struct {
	syncservice.Catalogue
	do func()
}

func (m meanwhile) Invoke(
	ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	m.do()
	return m.Catalogue.Invoke(ctx, name, actor, in)
}
