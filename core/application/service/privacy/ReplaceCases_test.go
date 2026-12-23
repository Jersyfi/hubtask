// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package privacy

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/port/stepup"
)

// The cases of a rewound period, written again (backup-restore.md §8.5, UC-BAK-08 check 3). What is
// under test is what the recovered workspace lets the operator's input do: a held case must be the
// same case and only moves forwards, one it lacks must be one a rewind could have taken.

// replacedStore is the recovered workspace's cases and accounts. A case of another workspace takes
// its identifier without being visible.
type replacedStore struct {
	cases    *requestStore
	accounts map[shared.ID]bool
	foreign  map[shared.ID]bool
}

func (r *replacedStore) InsertCase(_ context.Context, request domain.Request) (bool, error) {
	if _, held := r.cases.stored[request.ID]; held || r.foreign[request.ID] {
		return false, nil
	}
	r.cases.stored[request.ID] = request
	return true, nil
}

func (r *replacedStore) AdvanceCase(_ context.Context, request domain.Request, held domain.Status) (bool, error) {
	stored, found := r.cases.stored[request.ID]
	if !found || stored.Status != held {
		return false, nil
	}
	r.cases.stored[request.ID] = request
	return true, nil
}

func (r *replacedStore) SubjectExists(_ context.Context, accountID shared.ID) (bool, error) {
	return r.accounts[accountID], nil
}

type replaceFixture struct {
	cases    *requestStore
	replaced *replacedStore
	subjects *subjectStore
	jobs     *queueDouble
	sink     *auditSink
	proof    *proof
	handler  ReplaceCases
}

func newReplaceFixture() *replaceFixture {
	f := &replaceFixture{
		cases: newRequestStore(), subjects: newSubjectStore(), jobs: &queueDouble{}, sink: &auditSink{},
		proof: &proof{},
	}
	f.replaced = &replacedStore{
		cases: f.cases, accounts: map[shared.ID]bool{subjectID: true}, foreign: map[shared.ID]bool{},
	}
	f.handler = ReplaceCases{
		Requests: f.cases, Replaced: f.replaced, Statuses: f.subjects, Subjects: f.subjects,
		Jobs: f.jobs, Workspaces: workspaceThere{}, StepUp: f.proof, Audit: f.sink,
		UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now),
	}
	return f
}

// rewoundCase is an access case received after the recovery point, in progress at the archive's end.
func rewoundCase(kind domain.Kind, status domain.Status) domain.Request {
	record := domain.Request{
		ID: reappliedID, Kind: kind, Status: status, Scope: domain.ScopeTenant,
		SubjectAccountID: subjectID, ReceivedAt: recoveredTo.Add(time.Hour),
		DueAt: recoveredTo.Add(30 * 24 * time.Hour),
	}
	if status.Closed() {
		record.CompletedAt = recoveredTo.Add(2 * time.Hour)
	}
	if status == domain.StatusBlocked {
		record.Refusal = domain.Refusal{
			Code: "privacy.erasure_gave_up", Params: map[string]int{}, At: recoveredTo.Add(2 * time.Hour),
		}
	}
	return record
}

func (f *replaceFixture) run(t *testing.T, records ...domain.Request) []Replaced {
	t.Helper()
	results, err := f.handler.Execute(context.Background(), operatorOf(), ReplaceCasesCommand{
		TenantID: tenantID, RecoveryPoint: recoveredTo, Cases: records, StepUpToken: "fresh",
	})
	if err != nil {
		t.Fatalf("replacing: %v", err)
	}
	if len(results) != len(records) {
		t.Fatalf("answered %d cases for %d", len(results), len(records))
	}
	return results
}

func (f *replaceFixture) actions() []string {
	var actions []string
	for _, entry := range f.sink.entries {
		actions = append(actions, string(entry.Action))
	}
	return actions
}

// A case the rewind took is written as it stood, its work queued again under the case's key, and
// the trail says so; a second run changes nothing.
func TestALostCaseInProgressIsWrittenAndQueuedAgain(t *testing.T) {
	f := newReplaceFixture()
	record := rewoundCase(domain.KindAccess, domain.StatusInProgress)

	got := f.run(t, record)
	if got[0].Outcome != CaseReplaced {
		t.Fatalf("outcome %+v", got[0])
	}
	if held := f.cases.stored[reappliedID]; held.Status != domain.StatusInProgress || held.Kind != domain.KindAccess {
		t.Errorf("written %+v", held)
	}
	var keys []string
	for _, request := range f.jobs.requests {
		if request.Kind == queue.KindPrivacyRequest {
			keys = append(keys, request.DedupeKey)
		}
	}
	if len(keys) != 1 || keys[0] != "dsr:"+reappliedID.String() {
		t.Errorf("queued %v", keys)
	}
	if actions := f.actions(); len(actions) != 1 || actions[0] != string(CaseReplacedAction) {
		t.Errorf("trail %v", actions)
	}

	again := f.run(t, record)
	if again[0].Outcome != CaseAlreadyPresent || len(f.sink.entries) != 1 {
		t.Errorf("second run %+v, trail %v", again[0], f.actions())
	}
}

// Each outcome, from what the recovered workspace holds.
func TestEachCaseIsAnsweredByWhatTheWorkspaceHolds(t *testing.T) {
	for name, tc := range map[string]struct {
		held     *domain.Request
		record   domain.Request
		foreign  bool
		want     ReplaceOutcome
		wantCode string
		status   domain.Status
	}{
		"held earlier, moved on": {
			held:   ptr(rewoundCase(domain.KindAccess, domain.StatusReceived)),
			record: rewoundCase(domain.KindAccess, domain.StatusCompleted),
			want:   CaseAdvanced, status: domain.StatusCompleted,
		},
		"held waiting, started again after the point": {
			held:   ptr(rewoundCase(domain.KindErasure, domain.StatusBlocked)),
			record: rewoundCase(domain.KindErasure, domain.StatusInProgress),
			want:   CaseAdvanced, status: domain.StatusInProgress,
		},
		"held later, contradicts": {
			held:   ptr(rewoundCase(domain.KindAccess, domain.StatusCompleted)),
			record: rewoundCase(domain.KindAccess, domain.StatusInProgress),
			want:   CaseMismatch, wantCode: CodeErasureRecordMismatch, status: domain.StatusCompleted,
		},
		"held closed otherwise, contradicts": {
			held:   ptr(rewoundCase(domain.KindAccess, domain.StatusRejected)),
			record: rewoundCase(domain.KindAccess, domain.StatusCompleted),
			want:   CaseMismatch, wantCode: CodeErasureRecordMismatch, status: domain.StatusRejected,
		},
		"another kind under the identifier": {
			held:   ptr(rewoundCase(domain.KindPortability, domain.StatusReceived)),
			record: rewoundCase(domain.KindAccess, domain.StatusInProgress),
			want:   CaseMismatch, wantCode: CodeErasureRecordMismatch, status: domain.StatusReceived,
		},
		"lacked, received before the point": {
			record: func() domain.Request {
				r := rewoundCase(domain.KindAccess, domain.StatusInProgress)
				r.ReceivedAt = recoveredTo.Add(-time.Hour)
				return r
			}(),
			want: CaseMismatch, wantCode: CodeErasureRecordMismatch,
		},
		"an erasure completed after the point is the re-run's": {
			record: rewoundCase(domain.KindErasure, domain.StatusCompleted),
			want:   CaseMismatch, wantCode: CodeErasureLeftToReapply,
		},
		"another workspace's case": {
			record:  rewoundCase(domain.KindAccess, domain.StatusInProgress),
			foreign: true, want: CaseMismatch, wantCode: CodeErasureRecordMismatch,
		},
		"an account the workspace lacks": {
			record: func() domain.Request {
				r := rewoundCase(domain.KindRestriction, domain.StatusCompleted)
				r.SubjectAccountID = strangerID
				return r
			}(),
			want: CaseSubjectAbsent, status: domain.StatusCompleted,
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newReplaceFixture()
			if tc.held != nil {
				f.cases.stored[reappliedID] = *tc.held
			}
			f.replaced.foreign[reappliedID] = tc.foreign
			got := f.run(t, tc.record)
			if got[0].Outcome != tc.want || got[0].Code != tc.wantCode {
				t.Fatalf("got %+v, want %s %q", got[0], tc.want, tc.wantCode)
			}
			if held, found := f.cases.stored[reappliedID]; tc.status != "" && (!found || held.Status != tc.status) {
				t.Errorf("held %+v, want %s", held, tc.status)
			}
			if tc.want == CaseMismatch && (len(f.sink.entries) != 0 || len(f.jobs.requests) != 0) {
				t.Errorf("a mismatch wrote %v, queued %d", f.actions(), len(f.jobs.requests))
			}
		})
	}
}

// A completed restriction restricts its account again, with the restriction's own entry; an account
// restricted already is left as it is.
func TestACompletedRestrictionRestrictsItsAccountAgain(t *testing.T) {
	f := newReplaceFixture()
	got := f.run(t, rewoundCase(domain.KindRestriction, domain.StatusCompleted))
	if got[0].Outcome != CaseRestrictionReapplied {
		t.Fatalf("outcome %+v", got[0])
	}
	if f.subjects.statuses[subjectID] != string(identity.AccountRestricted) {
		t.Errorf("account %q", f.subjects.statuses[subjectID])
	}
	actions := f.actions()
	if len(actions) != 2 || actions[0] != string(RestrictedAction) || actions[1] != string(CaseReplacedAction) {
		t.Errorf("trail %v", actions)
	}

	g := newReplaceFixture()
	g.subjects.statuses[subjectID] = string(identity.AccountRestricted)
	if got := g.run(t, rewoundCase(domain.KindRestriction, domain.StatusCompleted)); got[0].Outcome != CaseReplaced {
		t.Errorf("already restricted: %+v", got[0])
	}
}

// A waiting case is written with its reason.
func TestAWaitingCaseKeepsItsReason(t *testing.T) {
	f := newReplaceFixture()
	f.run(t, rewoundCase(domain.KindErasure, domain.StatusBlocked))
	if held := f.cases.stored[reappliedID]; held.Refusal.Code != "privacy.erasure_gave_up" {
		t.Errorf("written %+v", held)
	}
	for _, request := range f.jobs.requests {
		if request.Kind == queue.KindPrivacyRequest {
			t.Errorf("a waiting case queued %+v", request)
		}
	}
}

// The operator's scope, a known workspace and whole records, before anything is written.
func TestReplacingCasesRefusesWhatItCannotBelieve(t *testing.T) {
	broken := rewoundCase(domain.KindAccess, domain.StatusBlocked)
	broken.Refusal = domain.Refusal{}
	for name, tc := range map[string]struct {
		mutate func(*replaceFixture, *ReplaceCasesCommand)
		scopes []string
		want   error
		code   string
	}{
		"no admin scope": {scopes: []string{}, want: shared.ErrForbidden},
		"no workspace": {
			mutate: func(f *replaceFixture, _ *ReplaceCasesCommand) { f.handler.Workspaces = workspaceThere{gone: true} },
			want:   shared.ErrNotFound, code: "admin.tenant_not_found",
		},
		"no cases": {
			mutate: func(_ *replaceFixture, c *ReplaceCasesCommand) { c.Cases = nil },
			want:   shared.ErrValidation, code: codeCasesRequired,
		},
		"too many": {
			mutate: func(_ *replaceFixture, c *ReplaceCasesCommand) {
				c.Cases = make([]domain.Request, maxReplacedCases+1)
			},
			want: shared.ErrValidation, code: codeTooManyCases,
		},
		"waiting without a reason": {
			mutate: func(_ *replaceFixture, c *ReplaceCasesCommand) { c.Cases = []domain.Request{broken} },
			want:   shared.ErrValidation, code: codeCaseRecordInvalid,
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newReplaceFixture()
			cmd := ReplaceCasesCommand{
				TenantID: tenantID, RecoveryPoint: recoveredTo, StepUpToken: "fresh",
				Cases: []domain.Request{rewoundCase(domain.KindAccess, domain.StatusInProgress)},
			}
			if tc.mutate != nil {
				tc.mutate(f, &cmd)
			}
			who := operatorOf()
			if tc.scopes != nil {
				who.Scopes = tc.scopes
			}
			_, err := f.handler.Execute(context.Background(), who, cmd)
			var problem *shared.Error
			if !errors.Is(err, tc.want) || (tc.code != "" && (!errors.As(err, &problem) || problem.DetailCode != tc.code)) {
				t.Fatalf("got %v, want %v %s", err, tc.want, tc.code)
			}
			if len(f.cases.stored) != 0 || len(f.sink.entries) != 0 {
				t.Errorf("wrote %d cases, %v", len(f.cases.stored), f.actions())
			}
		})
	}
}

// The channels deliver a case as an object of strings; the refusal's counts arrive as strings.
func TestACaseRecordIsReadAsTheChannelsDeliverIt(t *testing.T) {
	f := newReplaceFixture()
	out, err := f.handler.Descriptor().Handler.Invoke(context.Background(), operatorOf(), usecase.Input{
		"tenant_id": tenantID.String(), "recovery_point": recoveredTo.Format(time.RFC3339Nano),
		"step_up_token": "fresh",
		"cases": []any{map[string]any{
			"id": reappliedID.String(), "kind": "ERASURE", "status": "BLOCKED", "scope": "TENANT",
			"subject_account_id": subjectID.String(), "erasure_mode": "ANONYMIZE",
			"received_at": recoveredTo.Add(time.Hour).Format(time.RFC3339Nano),
			"due_at":      recoveredTo.Add(720 * time.Hour).Format(time.RFC3339Nano),
			"refusal": map[string]any{
				"code": "privacy.erasure_blocked_by_rule", "params": map[string]any{"rules": "2"},
				"at": recoveredTo.Add(2 * time.Hour).Format(time.RFC3339Nano),
			},
		}},
	})
	if err != nil {
		t.Fatalf("invoking: %v", err)
	}
	rows, _ := out["cases"].([]any)
	if len(rows) != 1 || rows[0].(usecase.Output)["outcome"] != string(CaseReplaced) {
		t.Fatalf("answered %v", out)
	}
	if held := f.cases.stored[reappliedID]; held.Refusal.Params["rules"] != 2 {
		t.Errorf("written %+v", held.Refusal)
	}
}

func ptr(r domain.Request) *domain.Request { return &r }

// Writing a case in progress queues the job that erases, so the call demands a fresh step-up as
// carrying out the erasures again does; without one nothing is written and nothing is queued.
func TestReplacingCasesDemandsAFreshStepUp(t *testing.T) {
	record := map[string]any{
		"id": reappliedID.String(), "kind": "ERASURE", "status": "IN_PROGRESS", "scope": "TENANT",
		"subject_account_id": subjectID.String(), "erasure_mode": "FULL_DELETE",
		"received_at": recoveredTo.Add(time.Hour).Format(time.RFC3339Nano),
		"due_at":      recoveredTo.Add(720 * time.Hour).Format(time.RFC3339Nano),
	}
	input := func(token string) usecase.Input {
		in := usecase.Input{
			"tenant_id": tenantID.String(), "recovery_point": recoveredTo.Format(time.RFC3339Nano),
			"cases": []any{record},
		}
		if token != "" {
			in["step_up_token"] = token
		}
		return in
	}
	for name, token := range map[string]string{"no step-up": "", "a stale step-up": "stale"} {
		t.Run(name, func(t *testing.T) {
			f := newReplaceFixture()
			registry, err := usecase.NewRegistry(nil, f.handler.Descriptor())
			if err != nil {
				t.Fatal(err)
			}
			_, err = registry.Invoke(context.Background(), ReplaceCasesName, operatorOf(), input(token))
			if err == nil || shared.AsError(err).DetailCode != stepup.CodeRequired {
				t.Fatalf("got %v, want %s", err, stepup.CodeRequired)
			}
			if len(f.cases.stored) != 0 || len(f.jobs.requests) != 0 || len(f.sink.entries) != 0 {
				t.Errorf("a refused call wrote %d cases, queued %d jobs, %v",
					len(f.cases.stored), len(f.jobs.requests), f.actions())
			}
		})
	}

	f := newReplaceFixture()
	registry, err := usecase.NewRegistry(nil, f.handler.Descriptor())
	if err != nil {
		t.Fatal(err)
	}
	out, err := registry.Invoke(context.Background(), ReplaceCasesName, operatorOf(), input("fresh"))
	if err != nil {
		t.Fatalf("replacing: %v", err)
	}
	rows, _ := out["cases"].([]any)
	if len(rows) != 1 || rows[0].(usecase.Output)["outcome"] != string(CaseReplaced) {
		t.Errorf("answered %v", out)
	}
	if f.proof.consumed != 1 {
		t.Errorf("%d proofs consumed", f.proof.consumed)
	}
}
