// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package privacy

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// The job's half: the work, and the completion that goes with it. They are one step here
// rather than two calls from the worker, because a case whose archive was written and never
// completed sits in the list of what is owed for ever.

func performerFor(requests *requestStore, h *erasureHarness) Performer {
	return Performer{
		Requests: requests,
		Eraser:   h.eraserFor(requests), Audit: h.audit,
		UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now),
	}
}

func startedCase(kind domain.Kind, mode domain.ErasureMode) domain.Request {
	return domain.Request{
		ID:   shared.MustParseID("0192f000-0000-7000-8000-0000000000d1"),
		Kind: kind, Status: domain.StatusInProgress, SubjectAccountID: subjectID,
		ErasureMode: mode, TargetID: targetID, DueAt: now.Add(24 * 30 * 60 * 60 * 1000000000),
	}
}

func TestAnErasureCompletesTheCaseAndForgetsTheSubject(t *testing.T) {
	requests, h := newRequestStore(), newErasureHarness()
	request := startedCase(domain.KindErasure, domain.ModeFullDelete)
	if err := requests.Insert(context.Background(), request); err != nil {
		t.Fatalf("recording: %v", err)
	}

	done, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
		RequestID: request.ID, TenantID: tenantID,
	})
	if err != nil {
		t.Fatalf("performing: %v", err)
	}

	if done.Status != domain.StatusCompleted || done.CompletedAt.IsZero() || !done.Acted {
		t.Errorf("the case came back as %+v", done)
	}
	// The subject is gone, and the case may not keep pointing at a row that no longer exists - the
	// column has been nullable since `0001_init` for exactly this.
	if !done.SubjectAccountID.IsZero() {
		t.Errorf("the case still names %s", done.SubjectAccountID)
	}
	if !h.storage.deleted {
		t.Error("the erasure did not reach the account")
	}
	if requests.stored[request.ID].Status != domain.StatusCompleted {
		t.Error("the case was not written back")
	}
}

// An anonymisation keeps the account, so the case keeps naming it: the person is still there, in
// the only sense the workspace has of them.
func TestAnAnonymisationLeavesTheCasePointingAtTheAccount(t *testing.T) {
	requests, h := newRequestStore(), newErasureHarness()
	request := startedCase(domain.KindErasure, domain.ModeAnonymize)
	if err := requests.Insert(context.Background(), request); err != nil {
		t.Fatalf("recording: %v", err)
	}

	done, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
		RequestID: request.ID, TenantID: tenantID,
	})
	if err != nil {
		t.Fatalf("performing: %v", err)
	}
	if done.SubjectAccountID != subjectID {
		t.Errorf("the case names %s", done.SubjectAccountID)
	}
}

// A case somebody refused between the job being queued and it being claimed is left alone: doing
// the work now would be doing it against a decision that has already been taken.
func TestACaseThatWasAnsweredInTheMeantimeIsLeftAlone(t *testing.T) {
	requests, h := newRequestStore(), newErasureHarness()
	request := startedCase(domain.KindErasure, domain.ModeFullDelete)
	request.Status = domain.StatusRejected
	if err := requests.Insert(context.Background(), request); err != nil {
		t.Fatalf("recording: %v", err)
	}

	done, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
		RequestID: request.ID, TenantID: tenantID,
	})
	if err != nil {
		t.Fatalf("performing: %v", err)
	}
	if done.Status != domain.StatusRejected || done.Acted {
		t.Errorf("the case came back as %s, acted on by this job: %t", done.Status, done.Acted)
	}
	if len(h.storage.order) != 0 {
		t.Errorf("a refused case was carried out anyway: %v", h.storage.order)
	}
}

// The job acts as the installation rather than as whoever asked: the person who started the case
// may have gone home, and the entry says which case the work belonged to.
func TestTheWorkIsDoneByTheInstallation(t *testing.T) {
	requests, h := newRequestStore(), newErasureHarness()
	request := startedCase(domain.KindErasure, domain.ModeAnonymize)
	if err := requests.Insert(context.Background(), request); err != nil {
		t.Fatalf("recording: %v", err)
	}

	if _, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
		RequestID: request.ID, TenantID: tenantID,
	}); err != nil {
		t.Fatalf("performing: %v", err)
	}

	entry := h.audit.entries[0]
	if entry.ActorKind != "SYSTEM" {
		t.Errorf("the work was recorded as done by %s", entry.ActorKind)
	}
	if entry.TargetID != request.ID {
		t.Errorf("the entry names %s rather than the case", entry.TargetID)
	}
}

// A job that finds its case not started - replayed, or queued by something other than the start -
// exports nothing: the start is where the person's right to the case was checked, and since the job
// itself asks for no scope, a case that never passed it must not be carried out.
func TestACaseThatWasNeverStartedIsNotExported(t *testing.T) {
	requests := newRequestStore()
	request := startedCase(domain.KindAccess, "")
	request.Status = domain.StatusReceived
	request.Scope = domain.ScopeInstallation
	request.SubjectAccountID, request.SubjectEmail = "", "anna@example.org"
	if err := requests.Insert(context.Background(), request); err != nil {
		t.Fatalf("recording: %v", err)
	}
	target, sink := &memoryTarget{written: map[string][]byte{}}, &auditSink{}
	performer := Performer{
		Requests:   requests,
		Exporter:   newExporter(target, &tenantsOf{tenants: []shared.ID{tenantID}}, sink, &snapshotter{}),
		UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now),
	}

	done, err := performer.Perform(context.Background(), PerformInput{RequestID: request.ID, TenantID: tenantID})
	if err != nil {
		t.Fatalf("performing: %v", err)
	}
	if done.Status != domain.StatusReceived {
		t.Errorf("the case came back as %s", done.Status)
	}
	if len(target.opened) != 0 || len(target.written) != 0 || len(sink.entries) != 0 {
		t.Errorf("a case never started was exported: opened %v, wrote %d, recorded %d",
			target.opened, len(target.written), len(sink.entries))
	}
}

func TestAPayloadThatCannotBeReadFailsTheJob(t *testing.T) {
	for _, payload := range []map[string]any{{}, {"request_id": "not-an-id"}} {
		if _, err := RequestOf(payload, tenantID); err == nil {
			t.Errorf("the payload %v was read as a case", payload)
		}
	}

	in, err := RequestOf(map[string]any{"request_id": subjectID.String()}, tenantID)
	if err != nil {
		t.Fatalf("reading the payload: %v", err)
	}
	if in.RequestID != subjectID || in.TenantID != tenantID {
		t.Errorf("the payload came back as %+v", in)
	}
}

// UC-PRV-02 check 2: starting a copy writes one archive at the named target, named by the case,
// and completes the case with where it lies.
func TestACopyCompletesTheCaseWithItsArchive(t *testing.T) {
	requests := newRequestStore()
	request := startedCase(domain.KindAccess, "")
	if err := requests.Insert(context.Background(), request); err != nil {
		t.Fatalf("recording: %v", err)
	}
	target := &memoryTarget{written: map[string][]byte{}}
	performer := Performer{
		Requests:   requests,
		Exporter:   newExporter(target, &tenantsOf{}, &auditSink{}, &snapshotter{}),
		UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now),
	}

	done, err := performer.Perform(context.Background(), PerformInput{RequestID: request.ID, TenantID: tenantID})
	if err != nil {
		t.Fatalf("performing: %v", err)
	}
	if done.Status != domain.StatusCompleted || !done.Acted || done.ResultArchive != ArchiveName(request.ID, now) {
		t.Fatalf("the case came back %s with the archive %q", done.Status, done.ResultArchive)
	}
	if len(target.opened) != 1 || target.opened[0] != tenantID {
		t.Errorf("the archive went to %v", target.opened)
	}
	for key := range target.written {
		if !strings.HasPrefix(key, done.ResultArchive+"/") {
			t.Errorf("the target holds %q outside the case's archive", key)
		}
	}
	if requests.stored[request.ID].ResultArchive != done.ResultArchive {
		t.Error("the case was not written back with its archive")
	}
}

// A refusal the erasure meets before it removes anything sets the case waiting with its reason
// (UC-PRV-03 checks 5 and 14): nothing is erased, the trail says why, and the job is not retried.
func TestAnErasureThatIsRefusedWaitsWithItsReason(t *testing.T) {
	for name, tc := range map[string]struct {
		arrange   func(*erasureHarness)
		onlyOwner bool
		mode      domain.ErasureMode
		code      string
		params    map[string]int
	}{
		"a rule": {
			arrange: func(h *erasureHarness) { h.storage.runningRules = 3 },
			mode:    domain.ModeFullDelete, code: domain.CodeErasureBlockedByRule,
			params: map[string]int{"rules": 3},
		},
		"an integration": {
			arrange: func(h *erasureHarness) {
				h.storage.integrations = repository.IntegrationsAs{Connectors: 1, Agents: 2}
			},
			mode: domain.ModeFullDelete, code: domain.CodeErasureBlockedByIntegration,
			params: map[string]int{"connectors": 1, "hooks": 0, "agents": 2},
		},
		"the last owner": {
			arrange: func(*erasureHarness) {}, onlyOwner: true,
			mode: domain.ModeAnonymize, code: lastOwnerCode, params: map[string]int{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			requests, h := newRequestStore(), newErasureHarness()
			tc.arrange(h)
			request := startedCase(domain.KindErasure, tc.mode)
			requests.stored[request.ID] = request

			performer := performerFor(requests, h)
			if tc.onlyOwner {
				performer.Eraser.Owners = &ownersOf{accounts: []shared.ID{subjectID}}
			}
			got, err := performer.Perform(context.Background(), PerformInput{
				RequestID: request.ID, TenantID: tenantID,
			})
			if err != nil {
				t.Fatalf("a refusal was handed back to be retried: %v", err)
			}
			stored := requests.stored[request.ID]
			if got.Status != domain.StatusBlocked || !got.Acted || stored.Status != domain.StatusBlocked {
				t.Fatalf("the case is %s, stored %s", got.Status, stored.Status)
			}
			if stored.Refusal.Code != tc.code || !reflect.DeepEqual(stored.Refusal.Params, tc.params) ||
				!stored.Refusal.At.Equal(now) {
				t.Errorf("the case waits with %+v", stored.Refusal)
			}
			if h.storage.deleted || h.storage.anonymised {
				t.Error("something was erased although the erasure was refused")
			}
			var blocked []audit.Entry
			for _, entry := range h.audit.entries {
				if entry.Action == BlockedAction {
					blocked = append(blocked, entry)
				}
			}
			if len(blocked) != 1 || blocked[0].Severity != audit.SeverityWarning ||
				blocked[0].TargetID != request.ID || blocked[0].LegalBasis != "dsr.erasure" {
				t.Errorf("the trail holds %+v", h.audit.entries)
			}
		})
	}
}

// A case an owner rejected while the job ran is not set waiting: the block is guarded on the
// state, and the job leaves the case as it is.
func TestACaseRejectedMeanwhileIsNotSetWaiting(t *testing.T) {
	requests, h := newRequestStore(), newErasureHarness()
	h.storage.runningRules = 1
	request := startedCase(domain.KindErasure, domain.ModeFullDelete)
	requests.stored[request.ID] = request
	requests.moveBeforeBlock = domain.StatusRejected

	got, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
		RequestID: request.ID, TenantID: tenantID,
	})
	if err != nil {
		t.Fatalf("performing: %v", err)
	}
	if requests.stored[request.ID].Status != domain.StatusRejected || got.Status == domain.StatusBlocked ||
		got.Acted {
		t.Errorf("the case is %s, the job answered %s", requests.stored[request.ID].Status, got.Status)
	}
}

// The queue gave up on the erasure (UC-PRV-03 check 15): the case waits with the attempts made,
// and the trail says so. An access or portability case waits with a reason of its own, so an
// owner can start it again; a case no longer in progress is left alone.
func TestACaseTheQueueGaveUpOnWaits(t *testing.T) {
	for kind, code := range map[domain.Kind]string{
		domain.KindErasure:     domain.CodeErasureGaveUp,
		domain.KindAccess:      domain.CodeExportGaveUp,
		domain.KindPortability: domain.CodeExportGaveUp,
	} {
		t.Run(string(kind), func(t *testing.T) {
			requests, h := newRequestStore(), newErasureHarness()
			mode := domain.ErasureMode("")
			if kind == domain.KindErasure {
				mode = domain.ModeAnonymize
			}
			request := startedCase(kind, mode)
			requests.stored[request.ID] = request

			if err := performerFor(requests, h).GiveUp(context.Background(), PerformInput{
				RequestID: request.ID, TenantID: tenantID,
			}, 5); err != nil {
				t.Fatalf("giving up: %v", err)
			}
			stored := requests.stored[request.ID]
			if stored.Status != domain.StatusBlocked || stored.Refusal.Code != code ||
				stored.Refusal.Params["attempts"] != 5 {
				t.Errorf("the case is %s with %+v", stored.Status, stored.Refusal)
			}
			if len(h.audit.entries) != 1 || h.audit.entries[0].Action != BlockedAction ||
				h.audit.entries[0].LegalBasis != LegalBasisOf(kind) {
				t.Errorf("the trail holds %+v", h.audit.entries)
			}
		})
	}

	requests, h := newRequestStore(), newErasureHarness()
	answered := startedCase(domain.KindAccess, "")
	answered.Status = domain.StatusCompleted
	requests.stored[answered.ID] = answered
	if err := performerFor(requests, h).GiveUp(context.Background(), PerformInput{
		RequestID: answered.ID, TenantID: tenantID,
	}, 5); err != nil {
		t.Fatalf("giving up on an answered case: %v", err)
	}
	if requests.stored[answered.ID].Status != domain.StatusCompleted || len(h.audit.entries) != 0 {
		t.Errorf("an answered case the queue gave up on is %s", requests.stored[answered.ID].Status)
	}
}

// Any failure but the three refusals is handed back to be tried again: the case stays in
// progress and nothing says it waits.
func TestAFailureThatIsNoRefusalIsTriedAgain(t *testing.T) {
	for name, failure := range map[string]error{
		"an unavailable store": shared.ErrUnavailable,
		"another conflict":     shared.ErrConflict.WithDetail("media.still_referenced"),
	} {
		t.Run(name, func(t *testing.T) {
			requests, h := newRequestStore(), newErasureHarness()
			h.storage.failOn, h.storage.failWith = "credentials", failure
			request := startedCase(domain.KindErasure, domain.ModeFullDelete)
			requests.stored[request.ID] = request

			_, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
				RequestID: request.ID, TenantID: tenantID,
			})
			if !errors.Is(err, failure) {
				t.Fatalf("the failure came back as %v", err)
			}
			if requests.stored[request.ID].Status != domain.StatusInProgress {
				t.Errorf("the case is %s", requests.stored[request.ID].Status)
			}
			for _, entry := range h.audit.entries {
				if entry.Action == BlockedAction {
					t.Errorf("a failure set the case waiting: %+v", entry)
				}
			}
		})
	}
}

// Two jobs of one case: the second takes the case's lock after the first completed it, finds it no
// longer in progress, and erases nothing.
func TestAnErasureWhoseCaseWasCompletedMeanwhileErasesNothing(t *testing.T) {
	requests, h := newRequestStore(), newErasureHarness()
	request := startedCase(domain.KindErasure, domain.ModeFullDelete)
	if err := requests.Insert(context.Background(), request); err != nil {
		t.Fatalf("recording: %v", err)
	}
	requests.onLock = func(s *requestStore) {
		done := s.stored[request.ID]
		done.Status, done.CompletedAt = domain.StatusCompleted, now
		s.stored[request.ID] = done
	}

	done, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
		RequestID: request.ID, TenantID: tenantID,
	})
	if err != nil {
		t.Fatalf("performing: %v", err)
	}
	if done.Status != domain.StatusCompleted || done.Acted ||
		requests.stored[request.ID].SubjectAccountID != subjectID {
		t.Errorf("the case came back as %+v, stored %+v", done, requests.stored[request.ID])
	}
	if len(h.storage.order) != 0 || h.storage.deleted {
		t.Errorf("the second job erased: %v", h.storage.order)
	}
}

// afterErasingWrite runs then once, after the first write transaction that erased commits: the
// moment a second job's lock is granted once the first job's erasure is done.
type afterErasingWrite struct {
	unitOfWork
	erasures func() int
	then     func()
}

func (u *afterErasingWrite) Within(
	ctx context.Context, scope persistence.Scope, fn func(context.Context) error,
) error {
	before := u.erasures()
	err := u.unitOfWork.Within(ctx, scope, fn)
	if then := u.then; err == nil && then != nil && u.erasures() > before {
		u.then = nil
		then()
	}
	return err
}

// A second job of the case takes the lock once the first job's erasure commits: the case is
// completed by then, so the second erases nothing (data-protection.md §4).
func TestASecondJobAfterTheErasureErasesNothing(t *testing.T) {
	for name, request := range map[string]domain.Request{
		"an account": startedCase(domain.KindErasure, domain.ModeFullDelete),
		"an address": addressCase(domain.ModeFullDelete),
	} {
		t.Run(name, func(t *testing.T) {
			requests, h := newRequestStore(), newErasureHarness()
			addresses := &addressStore{held: 2}
			h.addresses = addresses
			requests.stored[request.ID] = request
			erasures := func() int {
				return len(addresses.erased) + len(slices.DeleteFunc(slices.Clone(h.storage.order),
					func(step string) bool { return step != "sign-in" }))
			}
			hooked := &afterErasingWrite{erasures: erasures}
			var afterFirst int
			hooked.then = func() {
				afterFirst = erasures()
				if _, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
					RequestID: request.ID, TenantID: tenantID,
				}); err != nil {
					t.Errorf("the second job: %v", err)
				}
			}
			first := performerFor(requests, h)
			first.Eraser.UnitOfWork = hooked

			if _, err := first.Perform(context.Background(), PerformInput{
				RequestID: request.ID, TenantID: tenantID,
			}); err != nil {
				t.Fatalf("the first job: %v", err)
			}
			if afterFirst != 1 || erasures() != 1 {
				t.Errorf("erased %d times by the first job, %d in all", afterFirst, erasures())
			}
			if status := requests.stored[request.ID].Status; status != domain.StatusCompleted {
				t.Errorf("the case is %s", status)
			}
		})
	}
}

// The trail's entry is written in the erasure's transaction before the case is completed: an entry
// that fails leaves the case open for the next attempt, never completed without it (UC-PRV-03
// check 7).
func TestATrailEntryThatFailsLeavesTheCaseOpen(t *testing.T) {
	for name, request := range map[string]domain.Request{
		"an account": startedCase(domain.KindErasure, domain.ModeFullDelete),
		"an address": addressCase(domain.ModeFullDelete),
	} {
		t.Run(name, func(t *testing.T) {
			requests, h := newRequestStore(), newErasureHarness()
			h.addresses = &addressStore{held: 2}
			h.audit.fail = errors.New("the trail is unavailable")
			requests.stored[request.ID] = request

			if _, err := performerFor(requests, h).Perform(context.Background(), PerformInput{
				RequestID: request.ID, TenantID: tenantID,
			}); err == nil {
				t.Fatal("the job succeeded without its trail entry")
			}
			if status := requests.stored[request.ID].Status; status != domain.StatusInProgress {
				t.Errorf("the case is %s without its dsr.erased entry", status)
			}
		})
	}
}
