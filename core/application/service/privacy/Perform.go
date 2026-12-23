// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package privacy

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strconv"

	repository "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// BlockedAction is the trail's entry for a case set waiting: its code and counts, never a name.
const BlockedAction audit.Action = "dsr.blocked"

// Performer carries out a case that has been started, and closes it.
//
// The application layer's half of the `privacy.request` job: the worker owns the queue, the lease
// and the retries; what a case *is* - an archive or an erasure, and the record that it was
// answered - lives here.
//
// It is the one place the two halves meet, and that is why it exists rather than the worker
// calling both: a case that produced its archive and was never completed would sit in the list of
// what is owed for ever, and a case completed before the work finished would say the person was
// answered when they were not.
type Performer struct {
	Requests repository.Requests
	Eraser   Eraser
	Exporter Exporter
	// Audit receives `dsr.blocked` when a case is set waiting.
	Audit audit.Sink
	// System is the actor a job acts as. A case is carried out by the installation rather than by
	// whoever asked for it: the person who started it may have gone home, and the entry the work
	// leaves says which case it belonged to (audit.md §2).
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
}

// PerformInput is one case as the job's payload describes it.
type PerformInput struct {
	RequestID shared.ID
	TenantID  shared.ID
}

// Performed is what one job came to: the case as it now stands, and whether this job moved it. A
// job that found the case moved on by another writer did nothing, and answers no reason as its own.
type Performed struct {
	domain.Request
	Acted bool
}

// Perform does the work and completes the case.
func (p Performer) Perform(ctx context.Context, in PerformInput) (Performed, error) {
	actor := systemActor(in.TenantID)

	var request domain.Request
	if err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		request, err = p.Requests.Find(ctx, in.RequestID)
		return err
	}); err != nil {
		return Performed{}, err
	}

	if request.Status != domain.StatusInProgress {
		// Somebody refused or completed the case between the job being queued and it being
		// claimed. Not an error to retry into: the case has an answer, and doing the work now
		// would be doing it against a decision that has already been taken.
		return Performed{Request: request}, nil
	}

	switch {
	case request.Kind == domain.KindErasure:
		// Completed inside the erasure's transaction, under the case's lock (Eraser.EraseAndSettle).
		var done domain.Request
		_, err := p.Eraser.EraseAndSettle(ctx, actor, request, func(ctx context.Context, erased Erased) error {
			// Gone when a full deletion neither kept nor anonymised it - removed now, or by an
			// earlier run of this job that died before completing the case.
			gone := request.ErasureMode == domain.ModeFullDelete &&
				!erased.AccountKept && !erased.AccountAnonymised
			var err error
			done, err = p.complete(ctx, request, "", gone)
			return err
		})
		if errors.Is(err, errCaseMovedOn) {
			moved, err := p.reread(ctx, actor, request.ID)
			return Performed{Request: moved}, err
		}
		if problem := blockingRefusal(err); problem != nil {
			// Asking again would meet the same answer: the case waits with the reason until an
			// owner acts on it and starts it again (UC-PRV-03 check 5).
			return p.block(ctx, actor, request, problem.DetailCode, problem.Params)
		}
		if err != nil {
			return Performed{}, err
		}
		return Performed{Request: done, Acted: true}, nil
	case request.Kind.ProducesArchive():
		written, err := p.Exporter.Export(ctx, actor, request)
		if err != nil {
			return Performed{}, err
		}
		return p.completeAlone(ctx, actor, request, written.Archive)
	default:
		// A kind with no work behind it should never have been queued; carrying on and completing
		// the case is the harmless reading, and the queue's own deduplication makes a second
		// arrival of this the same no-op.
		return p.completeAlone(ctx, actor, request, "")
	}
}

// completeAlone completes the case in a transaction of its own.
func (p Performer) completeAlone(
	ctx context.Context, actor appshared.ActorContext, request domain.Request, archive string,
) (Performed, error) {
	var done domain.Request
	err := p.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		done, err = p.complete(ctx, request, archive, false)
		return err
	})
	if err != nil {
		return Performed{}, err
	}
	return Performed{Request: done, Acted: true}, nil
}

// complete saves the case completed, inside the caller's transaction.
func (p Performer) complete(
	ctx context.Context, request domain.Request, archive string, accountGone bool,
) (domain.Request, error) {
	done, err := request.Complete(p.Clock.Now(), archive)
	if err != nil {
		return domain.Request{}, err
	}
	if accountGone {
		// The subject is gone, and the case may not keep pointing at a row that no longer exists.
		// The column has been nullable since `0001_init` for exactly this: "may be NULL once
		// fulfilled". A full deletion a hold held back keeps its subject: the remainder needs it.
		done.SubjectAccountID = ""
	}
	saved, err := p.Requests.Save(ctx, done)
	if err != nil {
		return domain.Request{}, err
	}
	if !saved {
		return domain.Request{}, shared.ErrNotFound.WithDetail(domain.CodeRequestNotFound)
	}
	return done, nil
}

// reread answers the case as another writer left it.
func (p Performer) reread(ctx context.Context, actor appshared.ActorContext, id shared.ID) (domain.Request, error) {
	var request domain.Request
	err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		request, err = p.Requests.Find(ctx, id)
		return err
	})
	return request, err
}

// GiveUp sets a case the queue gave up on waiting with the attempts it made, so an owner can
// start it again (data-protection.md §4). A case no longer in progress is left as it is.
func (p Performer) GiveUp(ctx context.Context, in PerformInput, attempts int) error {
	actor := systemActor(in.TenantID)
	var request domain.Request
	if err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		request, err = p.Requests.Find(ctx, in.RequestID)
		return err
	}); err != nil {
		return err
	}
	code := domain.CodeErasureGaveUp
	if request.Kind.ProducesArchive() {
		code = domain.CodeExportGaveUp
	} else if request.Kind != domain.KindErasure {
		return nil
	}
	if request.Status != domain.StatusInProgress {
		return nil
	}
	_, err := p.block(ctx, actor, request, code,
		map[string]string{"attempts": strconv.Itoa(attempts)})
	return err
}

// block sets the case waiting and records why, in a unit of work of its own: the erasure's
// transaction rolled back, and the reason must not go with it. A case another writer moved first
// is answered as it now stands, not acted on by this job.
func (p Performer) block(
	ctx context.Context, actor appshared.ActorContext, request domain.Request,
	code string, params map[string]string,
) (Performed, error) {
	now := p.Clock.Now()
	refusal, err := domain.RefusalOf(code, params, now)
	if err != nil {
		return Performed{}, err
	}
	blocked, err := request.Block(refusal)
	if err != nil {
		return Performed{}, err
	}
	answer := Performed{Request: blocked, Acted: true}
	err = p.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		moved, err := p.Requests.Block(ctx, blocked)
		if err != nil {
			return err
		}
		if !moved {
			answer = Performed{}
			answer.Request, err = p.Requests.Find(ctx, request.ID)
			return err
		}
		changes := []audit.Change{{Field: "code", Classification: audit.Open, To: code}}
		for _, key := range slices.Sorted(maps.Keys(refusal.Params)) {
			changes = append(changes, audit.Change{
				Field: key, Classification: audit.Open, To: refusal.Params[key],
			})
		}
		return p.Audit.Append(ctx, audit.Entry{
			TenantID: actor.TenantID, OccurredAt: now,
			Action: BlockedAction, Outcome: audit.OutcomeSuccess, Severity: audit.SeverityWarning,
			ActorKind: actor.Kind, ActorLabel: actor.AccountName,
			TargetType: requestTarget, TargetID: request.ID,
			Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
			Changes:    audit.Changes(changes...),
			LegalBasis: LegalBasisOf(request.Kind),
		})
	})
	if err != nil {
		return Performed{}, err
	}
	return answer, nil
}

// blockingRefusal answers the refusal an erasure meets before it removes anything - a rule or an
// integration acting as the person, or the last owner - and nil for any other outcome. Each is
// an answer somebody acts on, never a failure to retry.
func blockingRefusal(err error) *shared.Error {
	problem := shared.AsError(err)
	if problem == nil {
		return nil
	}
	switch problem.DetailCode {
	case domain.CodeErasureBlockedByRule, domain.CodeErasureBlockedByIntegration, lastOwnerCode:
		return problem
	}
	return nil
}

func systemActor(tenantID shared.ID) appshared.ActorContext {
	return appshared.ActorContext{
		Kind: appshared.ActorSystem, TenantID: tenantID, AccountName: "the installation",
	}
}

// RequestOf reads the job's payload back into the input this performer takes.
func RequestOf(payload map[string]any, tenantID shared.ID) (PerformInput, error) {
	raw, _ := payload["request_id"].(string)
	requestID, err := shared.ParseID(raw)
	if err != nil {
		return PerformInput{}, shared.Internalf("privacy: a request job without a readable case")
	}
	return PerformInput{RequestID: requestID, TenantID: tenantID}, nil
}
