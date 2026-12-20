// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package worker

import (
	"context"
	"log/slog"

	service "github.com/Jersyfi/hubtask/core/application/service/privacy"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

// PrivacyRequest carries out a data subject request that has been started
// (data-protection.md §4): the archive an access or portability case produces, or the erasure an
// erasure case is.
//
// Detached, for the reason the backup run is: an erasure serves every storage location in the data
// catalogue and an export streams a person's whole presence to somebody else's machine, and doing
// either inside the runner's own transaction would hold one open for minutes on the pool the API
// shares.
//
// Safe to repeat, which is what makes it a job. Each step of an erasure is idempotent on its own
// terms - a credential removed twice is removed once, a pseudonym is recorded once - and an export
// writes the same archive under a name derived from the case. A case that has already been answered
// is left alone.
type PrivacyRequest struct {
	Performer service.Performer
}

var (
	_ queue.Handler  = PrivacyRequest{}
	_ queue.Detached = PrivacyRequest{}
	_ queue.Releaser = PrivacyRequest{}
)

// OwnsItsTransactions is the assertion queue.Detached asks for. See the type's comment.
func (h PrivacyRequest) OwnsItsTransactions() {}

// Run carries out one case.
func (h PrivacyRequest) Run(ctx context.Context, job queue.Job) (queue.Result, error) {
	if job.TenantID.IsZero() {
		return queue.Result{}, shared.Internalf("privacy: a request job without a tenant")
	}

	in, err := service.RequestOf(job.Payload, job.TenantID)
	if err != nil {
		return queue.Result{}, err
	}

	performed, err := h.Performer.Perform(ctx, in)
	if err != nil {
		return queue.Result{}, err
	}
	return resultOf(ctx, performed), nil
}

// resultOf logs what the job came to and answers the queue. The kind, the state and a reason's
// code, and nothing about the person: a log line is not the audit trail, and what it is for is an
// operator seeing what the work came to (rule 10).
func resultOf(ctx context.Context, performed service.Performed) queue.Result {
	request := performed.Request
	switch {
	case !performed.Acted:
		// Another writer answered or set the case waiting first; its reason is not this job's.
		slog.InfoContext(ctx, "a data subject request had moved on; the job did nothing",
			slog.String("request_id", request.ID.String()),
			slog.String("kind", string(request.Kind)),
			slog.String("status", string(request.Status)))
		return queue.Result{}
	case request.Status == domain.StatusBlocked:
		slog.InfoContext(ctx, "a data subject request waits with its reason",
			slog.String("request_id", request.ID.String()),
			slog.String("kind", string(request.Kind)),
			slog.String("code", request.Refusal.Code))
		// Asking again would meet the same answer.
		return queue.Result{Refusal: &queue.Refusal{
			Code: request.Refusal.Code, Params: request.Refusal.ParamStrings(),
		}}
	default:
		slog.InfoContext(ctx, "a data subject request was carried out",
			slog.String("request_id", request.ID.String()),
			slog.String("kind", string(request.Kind)),
			slog.String("status", string(request.Status)))
		return queue.Result{}
	}
}

// Release sets a case the queue gave up on waiting with the attempts made, so the case says why
// it stopped instead of reading as being answered (data-protection.md §4). A failure is logged;
// the case then stays in progress, as it did before.
func (h PrivacyRequest) Release(ctx context.Context, job queue.Job) {
	// A job reclaimed after its worker died is dead-lettered one attempt past its budget, an
	// attempt that never ran; the case says the attempts the budget allowed.
	attempts := job.Attempts
	if job.MaxAttempts > 0 {
		attempts = min(attempts, job.MaxAttempts)
	}
	in, err := service.RequestOf(job.Payload, job.TenantID)
	if err == nil {
		err = h.Performer.GiveUp(ctx, in, attempts)
	}
	if err != nil {
		slog.WarnContext(ctx, "a data subject request the queue gave up on could not be set waiting",
			slog.String("job_id", job.ID.String()), slog.String("error", shared.AsError(err).Code))
	}
}
