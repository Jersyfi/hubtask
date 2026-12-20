// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package privacy

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/port/stepup"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	ReplaceCasesName = "ReplaceCases"

	// CaseReplacedAction is the entry each case written again after a point-in-time recovery
	// leaves in its workspace's trail: code and identifiers only (rule 10).
	CaseReplacedAction audit.Action = "dsr.case_replaced"

	// maxReplacedCases bounds one call, as maxReappliedErasures does.
	maxReplacedCases = 1000

	codeCasesRequired     = "privacy.cases_required"
	codeTooManyCases      = "privacy.too_many_cases"
	codeCaseRecordInvalid = "privacy.case_record_invalid"
	// CodeErasureLeftToReapply answers an erasure completed after the recovery point: carrying out
	// the erasures again writes it and runs it, and a completed case written here would stop that.
	CodeErasureLeftToReapply = "privacy.erasure_left_to_reapply"
)

// ReplaceOutcome says what this run did with one case.
type ReplaceOutcome string

const (
	// CaseReplaced is a case the recovered workspace lacked, written as it stood.
	CaseReplaced ReplaceOutcome = "REPLACED"
	// CaseAlreadyPresent is a case the workspace holds in the same state.
	CaseAlreadyPresent ReplaceOutcome = "ALREADY_PRESENT"
	// CaseAdvanced is a case the workspace held in an earlier state, moved on.
	CaseAdvanced ReplaceOutcome = "ADVANCED"
	// CaseRestrictionReapplied is a completed restriction whose account was restricted again.
	CaseRestrictionReapplied ReplaceOutcome = "RESTRICTION_REAPPLIED"
	// CaseSubjectAbsent is a case written whose account the recovered workspace does not have.
	CaseSubjectAbsent ReplaceOutcome = "SUBJECT_ABSENT"
	// CaseMismatch is a case the workspace contradicts, or could not have lost.
	CaseMismatch ReplaceOutcome = "CASE_MISMATCH"
)

// ReplaceCases writes again the data subject cases a point-in-time recovery rewound away or set
// back, after the holds of the rewound period are placed again and before the erasures are carried
// out again (backup-restore.md §8.5).
//
// The cases arrive as the operator read them from the cluster recovered to the end of the WAL
// archive. They are believed only as far as the recovered workspace cannot contradict them: a held
// case must be the same case, one it lacks must have been received after the recovery point, and a
// case only moves forwards. An erasure in progress is queued again and erases, so the call demands
// a fresh step-up as ReapplyErasures does.
type ReplaceCases struct {
	Requests   repository.Requests
	Replaced   repository.ReplacedCases
	Statuses   repository.AccountStatuses
	Subjects   repository.Subjects
	Jobs       Enqueuer
	Workspaces WorkspaceProbe
	StepUp     stepup.Verifier
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// Embeddings forgets a restricted person's vectors, as a restriction does. Nil without the store.
	Embeddings RestrictedForgetter
}

// ReplaceCasesCommand is the input, typed.
type ReplaceCasesCommand struct {
	TenantID      shared.ID
	RecoveryPoint time.Time
	Cases         []domain.Request
	// StepUpToken is the step-up proof (identity.md §16), consumed by this one request.
	StepUpToken string
}

// Replaced is what happened to one case.
type Replaced struct {
	ID      shared.ID
	Outcome ReplaceOutcome
	// Code is the message code behind CaseMismatch.
	Code string
}

// Execute writes the cases again and answers what happened to each, in the order given.
func (h ReplaceCases) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd ReplaceCasesCommand,
) ([]Replaced, error) {
	if err := actor.RequireScope(reapplyScope); err != nil {
		return nil, err
	}
	if cmd.TenantID.IsZero() {
		return nil, shared.ErrNotFound.WithDetail("admin.tenant_not_found")
	}
	if cmd.RecoveryPoint.IsZero() {
		return nil, shared.ErrValidation.WithDetail(codeRecoveryPointRequired).
			WithFields(shared.FieldError{Path: "/recovery_point", Code: codeRecoveryPointRequired})
	}
	if err := validCases(cmd.Cases); err != nil {
		return nil, err
	}

	scope := persistence.Scope{TenantID: cmd.TenantID, ActorID: actor.AccountID}
	err := h.UnitOfWork.WithinReadOnly(ctx, scope, func(ctx context.Context) error {
		if _, err := h.Workspaces.Find(ctx); err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrNotFound.WithDetail("admin.tenant_not_found")
			}
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Outside the workspace's transaction: the proof lives in the operator's own workspace, and a
	// nested scope may not switch tenant.
	if err := stepup.Demand(ctx, h.StepUp, actor.TenantID, actor.AccountID, cmd.StepUpToken); err != nil {
		return nil, err
	}

	// The operator acts in the target workspace: its transaction and its trail are the workspace's,
	// the actor named in the entry is the operator.
	operator := appshared.ActorContext{
		Kind: actor.Kind, TenantID: cmd.TenantID, AccountID: actor.AccountID,
		AccountName: actor.AccountName,
	}
	results := make([]Replaced, 0, len(cmd.Cases))
	err = h.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		if _, err := h.Workspaces.Find(ctx); err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrNotFound.WithDetail("admin.tenant_not_found")
			}
			return err
		}
		now := h.Clock.Now()
		for _, record := range cmd.Cases {
			result, err := h.replace(ctx, operator, cmd.RecoveryPoint, now, record)
			if err != nil {
				return err
			}
			results = append(results, result)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}

// replace writes one case, inside the call's transaction.
func (h ReplaceCases) replace(
	ctx context.Context, operator appshared.ActorContext, point, now time.Time, record domain.Request,
) (Replaced, error) {
	result := Replaced{ID: record.ID}
	mismatch := func(code string) (Replaced, error) {
		result.Outcome, result.Code = CaseMismatch, code
		return result, nil
	}
	if record.ReceivedAt.After(now) {
		return mismatch(CodeErasureRecordMismatch)
	}

	held, err := h.Requests.Find(ctx, record.ID)
	found := err == nil
	if err != nil && !errors.Is(err, shared.ErrNotFound) {
		return Replaced{}, err
	}
	if found && held.Status == record.Status {
		if !sameCase(held, record) {
			return mismatch(CodeErasureRecordMismatch)
		}
		result.Outcome = CaseAlreadyPresent
		return result, nil
	}
	if record.Kind == domain.KindErasure && record.Status == domain.StatusCompleted {
		return mismatch(CodeErasureLeftToReapply)
	}

	result.Outcome = CaseAdvanced
	if !found {
		if !record.ReceivedAt.After(point) {
			// Received before the point, the recovered workspace would hold it.
			return mismatch(CodeErasureRecordMismatch)
		}
		inserted, err := h.Replaced.InsertCase(ctx, record)
		if err != nil {
			return Replaced{}, err
		}
		if !inserted {
			// The identifier belongs to a case of another workspace, which this one cannot see.
			return mismatch(CodeErasureRecordMismatch)
		}
		result.Outcome = CaseReplaced
	} else {
		if !sameCase(held, record) || !laterState(held.Status, record.Status) {
			return mismatch(CodeErasureRecordMismatch)
		}
		advanced, err := h.Replaced.AdvanceCase(ctx, record, held.Status)
		if err != nil {
			return Replaced{}, err
		}
		if !advanced {
			return mismatch(CodeErasureRecordMismatch)
		}
	}

	if !record.SubjectAccountID.IsZero() {
		present, err := h.Replaced.SubjectExists(ctx, record.SubjectAccountID)
		if err != nil {
			return Replaced{}, err
		}
		if !present {
			result.Outcome = CaseSubjectAbsent
			return result, h.recordReplaced(ctx, operator, point, record, result.Outcome)
		}
	}
	if record.Kind == domain.KindRestriction && record.Status == domain.StatusCompleted &&
		!record.SubjectAccountID.IsZero() {
		restricted, err := h.restrictAgain(ctx, operator, record.SubjectAccountID)
		if err != nil {
			return Replaced{}, err
		}
		if restricted {
			result.Outcome = CaseRestrictionReapplied
		}
	}
	if record.Status == domain.StatusInProgress && needsWork(record.Kind) {
		if _, err := h.Jobs.Enqueue(ctx, queue.Request{
			Kind: queue.KindPrivacyRequest, TenantID: operator.TenantID,
			Payload:   map[string]any{"request_id": record.ID.String()},
			DedupeKey: "dsr:" + record.ID.String(),
		}); err != nil {
			return Replaced{}, err
		}
	}
	if !record.Status.Closed() {
		// The deadline watch is seeded by the write that opens a case (CreateDataSubjectRequest).
		if _, err := h.Jobs.Enqueue(ctx, queue.Request{
			Kind: queue.KindPrivacyDeadlines, TenantID: operator.TenantID,
			DedupeKey: "dsr-deadlines:" + operator.TenantID.String(),
		}); err != nil {
			return Replaced{}, err
		}
	}
	return result, h.recordReplaced(ctx, operator, point, record, result.Outcome)
}

// restrictAgain restricts an active account again, as RestrictProcessing does, with its entry;
// false when the account is not active.
func (h ReplaceCases) restrictAgain(
	ctx context.Context, operator appshared.ActorContext, accountID shared.ID,
) (bool, error) {
	account, found, err := h.Statuses.LockStatus(ctx, accountID)
	if err != nil || !found || account.Status != identity.AccountActive {
		return false, err
	}
	written, err := h.Subjects.SetStatus(ctx, accountID, string(identity.AccountRestricted), h.Clock.Now())
	if err != nil || !written {
		return false, err
	}
	if err := forgetRestricted(ctx, h.Embeddings, accountID); err != nil {
		return false, err
	}
	return true, h.Audit.Append(ctx, audit.Entry{
		TenantID: operator.TenantID, OccurredAt: h.Clock.Now(),
		Action: RestrictedAction, Outcome: audit.OutcomeSuccess, Severity: audit.SeverityWarning,
		ActorKind: operator.Kind, ActorID: operator.AccountID, ActorLabel: operator.AccountName,
		TargetType: accountTarget, TargetID: accountID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(audit.Change{
			Field: "status", Classification: audit.Open, To: string(identity.AccountRestricted),
		}),
		LegalBasis: LegalBasisOf(domain.KindRestriction),
	})
}

// recordReplaced writes the case's dsr.case_replaced entry.
func (h ReplaceCases) recordReplaced(
	ctx context.Context, operator appshared.ActorContext, point time.Time, record domain.Request,
	outcome ReplaceOutcome,
) error {
	return h.Audit.Append(ctx, audit.Entry{
		TenantID: operator.TenantID, OccurredAt: h.Clock.Now(),
		Action: CaseReplacedAction, Outcome: audit.OutcomeSuccess, Severity: audit.SeverityWarning,
		ActorKind: operator.Kind, ActorID: operator.AccountID, ActorLabel: operator.AccountName,
		TargetType: requestTarget, TargetID: record.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{Field: "status", Classification: audit.Open, To: string(record.Status)},
			audit.Change{Field: "outcome", Classification: audit.Open, To: string(outcome)},
			audit.Change{Field: "recovery_point", Classification: audit.Open,
				To: point.UTC().Format(time.RFC3339Nano)},
		),
		LegalBasis: LegalBasisOf(record.Kind),
	})
}

// sameCase reports whether a held case and the one sent are the same request: kind, scope and
// subject. A completed full deletion no longer names its account, and is compared by kind alone.
func sameCase(held, record domain.Request) bool {
	if held.Kind != record.Kind || held.Scope != record.Scope || held.SubjectEmail != record.SubjectEmail {
		return false
	}
	return held.SubjectAccountID == record.SubjectAccountID
}

// stage orders the states a case passes: waiting and in progress are one stage, either following
// the other; the two closed states are the last, and neither follows the other.
func stage(status domain.Status) int {
	switch status {
	case domain.StatusReceived:
		return 0
	case domain.StatusInProgress, domain.StatusBlocked:
		return 1
	default:
		return 2
	}
}

// laterState reports whether the sent state may follow the held one.
func laterState(held, sent domain.Status) bool {
	return stage(sent) > stage(held) || (stage(sent) == 1 && stage(held) == 1)
}

// validCases refuses the whole call over a list that is empty, too long, or holds a case that
// names too little or contradicts itself: a partial run would leave the operator working out which
// half went.
func validCases(records []domain.Request) error {
	switch {
	case len(records) == 0:
		return shared.ErrValidation.WithDetail(codeCasesRequired).
			WithFields(shared.FieldError{Path: "/cases", Code: codeCasesRequired})
	case len(records) > maxReplacedCases:
		return shared.ErrValidation.WithDetail(codeTooManyCases).
			WithParams(map[string]string{"maximum": strconv.Itoa(maxReplacedCases)}).
			WithFields(shared.FieldError{Path: "/cases", Code: codeTooManyCases})
	}
	for i, record := range records {
		if !caseWhole(record) {
			return shared.ErrValidation.WithDetail(codeCaseRecordInvalid).
				WithFields(shared.FieldError{Path: fmt.Sprintf("/cases/%d", i), Code: codeCaseRecordInvalid})
		}
	}
	return nil
}

// caseWhole reports a case the table's checks would take.
func caseWhole(r domain.Request) bool {
	switch {
	case r.ID.IsZero() || !r.Kind.Valid() || !statusKnown(r.Status) || !r.Scope.Valid():
		return false
	case r.ReceivedAt.IsZero() || r.DueAt.IsZero():
		return false
	case r.SubjectAccountID.IsZero() && r.SubjectEmail == "" && !r.Status.Closed():
		return false
	case r.ErasureMode != "" && !r.ErasureMode.Valid():
		return false
	case r.ExtensionReason != "" && !r.ExtensionReason.Valid():
		return false
	case r.Status.Closed() == r.CompletedAt.IsZero():
		return false
	case r.Status == domain.StatusBlocked && r.Refusal.IsZero():
		return false
	case !r.Refusal.IsZero() && r.Status != domain.StatusBlocked && r.Status != domain.StatusRejected:
		return false
	}
	extended := []bool{r.OriginalDueAt.IsZero(), r.ExtensionReason == "", r.InformedOn.IsZero()}
	return extended[0] == extended[1] && extended[1] == extended[2]
}

// Descriptor is the catalogue entry.
func (h ReplaceCases) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name: ReplaceCasesName,
		Summary: "After a point-in-time recovery of the installation, writes again the data " +
			"subject cases one workspace received or moved after the recovery point, each as it " +
			"stood at the end of the archive: a case the workspace lacks is written, one it holds " +
			"in an earlier state is moved on, a completed restriction restricts its account again " +
			"and a case in progress is queued again. A case the workspace contradicts, or could " +
			"not have lost, is left alone; so is an erasure completed after the point, which " +
			"carrying out the erasures again writes. The operator's, after the holds are placed " +
			"again and before the erasures are carried out again.",
		SideEffects: "Writes the cases it lacks and moves on those it holds; restricts an account " +
			"again for a completed restriction; queues the work of a case in progress; writes a " +
			"dsr.case_replaced entry per case written into the workspace's trail. An erasure in " +
			"progress, queued again, deletes or anonymises what it reaches, for good.",
		Destructive: true,
		StepUp:      "always - a case in progress it writes is queued, and an erasure erases",
		TokenScope:  reapplyScope,
		Input: []usecase.Field{
			{Name: "tenant_id", Kind: usecase.KindID, Required: true},
			{
				Name: "recovery_point", Kind: usecase.KindString, Format: usecase.FormatDateTime,
				Required:    true,
				Description: "The moment the installation was recovered to, RFC 3339.",
			},
			{
				Name: "cases", Kind: usecase.KindList, Required: true,
				Description: "The cases received or moved after the recovery point, at most 1000, " +
					"as the cluster recovered to the end of the WAL archive holds them: id, kind, " +
					"status, scope, received_at, due_at and, where set, erasure_mode, " +
					"subject_account_id, subject_email, completed_at, handled_by, rejection_reason, " +
					"notes, original_due_at, extension_reason, informed_on and refusal (code, params, at).",
			},
			{
				Name: "step_up_token", Kind: usecase.KindString,
				Description: "The proof POST /auth/step-up answered, consumed by this one request.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: CaseReplacedAction, TargetType: requestTarget,
			Severity: audit.SeverityWarning, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "the control plane acts on workspaces, not on items.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h ReplaceCases) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	tenantID, err := in.ID("tenant_id")
	if err != nil {
		return nil, err
	}
	cmd := ReplaceCasesCommand{TenantID: tenantID, StepUpToken: in.String("step_up_token")}
	if raw := in.String("recovery_point"); raw != "" {
		if cmd.RecoveryPoint, err = time.Parse(time.RFC3339Nano, raw); err != nil {
			return nil, shared.ErrValidation.WithDetail(codeRecoveryPointRequired).
				WithFields(shared.FieldError{Path: "/recovery_point", Code: codeRecoveryPointRequired})
		}
	}
	list, _ := in["cases"].([]any)
	for i, item := range list {
		record, err := caseRecordOf(item)
		if err != nil {
			return nil, shared.ErrValidation.WithDetail(codeCaseRecordInvalid).
				WithFields(shared.FieldError{Path: fmt.Sprintf("/cases/%d", i), Code: codeCaseRecordInvalid}).
				WithCause(err)
		}
		cmd.Cases = append(cmd.Cases, record)
	}

	results, err := h.Execute(ctx, actor, cmd)
	if err != nil {
		return nil, err
	}
	rows := make([]any, 0, len(results))
	for _, r := range results {
		row := usecase.Output{"id": r.ID.String(), "outcome": string(r.Outcome)}
		if r.Code != "" {
			row["code"] = r.Code
		}
		rows = append(rows, row)
	}
	return usecase.Output{"cases": rows}, nil
}

// caseRecordOf reads one case as the channels deliver it: the erasure record's members, the
// state's and the refusal's.
func caseRecordOf(item any) (domain.Request, error) {
	record, err := erasureRecordOf(item)
	if err != nil {
		return record, err
	}
	fields, _ := item.(map[string]any)
	text := func(key string) string {
		value, _ := fields[key].(string)
		return value
	}
	record.Kind = domain.Kind(text("kind"))
	record.Status = domain.Status(text("status"))
	record.Scope = domain.Scope(text("scope"))
	record.RejectionReason = text("rejection_reason")
	refusal, _ := fields["refusal"].(map[string]any)
	if refusal == nil {
		return record, nil
	}
	at, _ := refusal["at"].(string)
	moment, err := time.Parse(time.RFC3339Nano, at)
	if err != nil {
		return record, err
	}
	params := map[string]string{}
	raw, _ := refusal["params"].(map[string]any)
	for key, value := range raw {
		params[key], _ = value.(string)
	}
	code, _ := refusal["code"].(string)
	record.Refusal, err = domain.RefusalOf(code, params, moment)
	return record, err
}
