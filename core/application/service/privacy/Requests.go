// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package privacy is data subject rights as use cases rather than as a support process
// (data-protection.md §4, ADR-0018 decision 4).
//
// What lives here is the case: recording it, listing what is owed, and moving it along. What the
// *work* is - the archive an access request produces, the erasure that serves every storage
// location in the data catalogue - lives beside it, because those are questions about storage and
// this is a question about a legal obligation.
package privacy

import (
	"context"
	"time"

	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	repository "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	CreateDataSubjectRequestName = "CreateDataSubjectRequest"
	ListDataSubjectRequestsName  = "ListDataSubjectRequests"
	UpdateDataSubjectRequestName = "UpdateDataSubjectRequest"

	// The scopes api-guidelines.md §7 now lists. Two, for the reason the audit's two are two:
	// reading which cases are open and *acting* on somebody's data are different acts.
	privacyRead   = "privacy:read"
	privacyManage = "privacy:manage"
	// instanceScope is the credential bound on the one operation that crosses the tenant
	// boundary. It is the scope api-guidelines.md §7 lists for exactly this kind of act.
	instanceScope = "admin:tenants"

	requestTarget = "data_subject_request"

	// The actions the trail records. `dsr.` because that is the prefix `audit.md` §2 names for
	// the occasion of a privacy-relevant entry - `legal_basis: dsr.erasure` - and an action and an
	// occasion that spelled the same thing differently would be two vocabularies.
	RequestRecordedAction  audit.Action = "dsr.recorded"
	RequestStartedAction   audit.Action = "dsr.started"
	RequestCompletedAction audit.Action = "dsr.completed"
	RequestRejectedAction  audit.Action = "dsr.rejected"

	// DefaultPageSize and MaxPageSize are the contract's for this list.
	DefaultPageSize = 50
	MaxPageSize     = 200
)

// Authorizer is the one place that decides, and the one place that records a refusal (ADR-0005).
type Authorizer interface {
	Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error
}

// Enqueuer is the half of the queue a case needs: starting one asks for work and never claims any.
type Enqueuer interface {
	Enqueue(ctx context.Context, request queue.Request) (shared.ID, error)
}

// Workspaces is the one thing a case reads of its workspace: the time zone the extension's days are
// counted in (data-protection.md §4.1).
type Workspaces interface {
	Find(ctx context.Context) (identity.Workspace, error)
}

// Cases is what the case use cases share.
type Cases struct {
	Requests   repository.Requests
	Workspaces Workspaces
	// Subjects answers the workspaces an installation-wide case's person is a member of.
	Subjects repository.Subjects
	// Kept is what legal holds kept of each erasure, which a case answers (data-protection.md §4.1).
	Kept       repository.Kept
	Jobs       Enqueuer
	Authorizer Authorizer
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	// Text brings the notes and a rejection's reason to normal form C on the way in
	// (i18n-l10n.md §5).
	Text text.Normalizer
	// Owners refuses starting the erasure of the workspace's only owner (domain-model.md §3.2),
	// which the erasure itself would refuse later. Nil skips the question.
	Owners identityrepo.Owners
}

// zone answers the workspace's own time zone, read in the caller's transaction. A zone this binary
// cannot load counts as UTC, as an anchored template's does.
func (c Cases) zone(ctx context.Context) (*time.Location, error) {
	workspace, err := c.Workspaces.Find(ctx)
	if err != nil {
		return nil, err
	}
	if workspace.DefaultTimeZone != "" {
		if loaded, err := time.LoadLocation(workspace.DefaultTimeZone); err == nil {
			return loaded, nil
		}
	}
	return time.UTC, nil
}

// keptOf reads what legal holds kept of the erasures named, in the caller's transaction. Nothing
// when the store is not wired.
func (c Cases) keptOf(ctx context.Context, erasures []shared.ID) (map[shared.ID][]domain.Kept, error) {
	if c.Kept == nil || len(erasures) == 0 {
		return nil, nil
	}
	return c.Kept.KeptOf(ctx, erasures)
}

// daysOf is what a case answers in the workspace's own days: the day it was received, and the
// day it can be extended to - the zero day where no extension could succeed now.
func daysOf(request domain.Request, now time.Time, zone *time.Location) Days {
	days := Days{ReceivedOn: request.ReceivedOn(zone)}
	if day, ok := request.ExtendableUntil(now, zone); ok {
		days.ExtendableUntil = day
	}
	return days
}

// CreateDataSubjectRequest records a right somebody has exercised.
type CreateDataSubjectRequest struct{ Cases Cases }

// ListDataSubjectRequests answers what this workspace still owes.
type ListDataSubjectRequests struct{ Cases Cases }

// UpdateDataSubjectRequest moves a case along, and is what starts the work.
type UpdateDataSubjectRequest struct{ Cases Cases }

// CreateCommand is the input, typed.
type CreateCommand struct {
	Kind             domain.Kind
	Scope            domain.Scope
	SubjectAccountID shared.ID
	SubjectEmail     string
	// ReceivedOn is the day the request arrived, and today in the workspace's zone when zero.
	ReceivedOn domain.Day
	DueAt      time.Time
	TargetID   shared.ID
	Notes      string
}

// Execute records the case.
//
// `MANAGE_MEMBERS`, because a data subject request is about a *person* rather than about the shape
// of the workspace: the administrator who grants and revokes access is the one who answers for it
// (domain-model.md §5). Recording a case destroys nothing and exports nothing - what needs the
// owner's right is starting an erasure, and that is asked for where the case starts.
func (h CreateDataSubjectRequest) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd CreateCommand,
) (domain.Request, error) {
	request, _, err := h.execute(ctx, actor, cmd)
	return request, err
}

// execute is Execute, and the day the new case can be extended to, read in the same transaction.
func (h CreateDataSubjectRequest) execute(
	ctx context.Context, actor appshared.ActorContext, cmd CreateCommand,
) (domain.Request, Days, error) {
	if err := h.Cases.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionManageMembers,
		Path:       []identity.Scope{identity.TenantScope()},
		Action:     RequestRecordedAction,
		TokenScope: privacyManage,
		TargetType: requestTarget,
		TargetID:   actor.TenantID,
	}); err != nil {
		return domain.Request{}, Days{}, err
	}
	if cmd.Scope == domain.ScopeInstallation {
		if err := requireInstanceScope(actor); err != nil {
			return domain.Request{}, Days{}, err
		}
	}

	now := h.Cases.Clock.Now()
	var (
		request    domain.Request
		extendable Days
	)
	err := h.Cases.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		// The zone first: the day of receipt, "today" and the end of the deadline are the
		// workspace's days (data-protection.md §4).
		zone, err := h.Cases.zone(ctx)
		if err != nil {
			return err
		}
		request, err = domain.NewRequest(domain.NewRequestInput{
			ID: h.Cases.IDs.NewID(), Kind: cmd.Kind, Scope: cmd.Scope,
			SubjectAccountID: cmd.SubjectAccountID, SubjectEmail: cmd.SubjectEmail,
			ReceivedOn: cmd.ReceivedOn, Zone: zone,
			DueAt: cmd.DueAt, TargetID: cmd.TargetID, Notes: cmd.Notes,
			Now: now, Text: h.Cases.Text,
		})
		if err != nil {
			return err
		}
		if err := h.Cases.Requests.Insert(ctx, request); err != nil {
			return err
		}
		extendable = daysOf(request, now, zone)

		// The deadline watch is seeded by the write that creates the case, because nothing in
		// this system may enumerate tenants: a scheduler cannot create one of these per tenant,
		// and a workspace with no open case should cost nothing (alert A-19). The dedupe key
		// is the tenant, so a second case joins the watch that is already running.
		if _, err := h.Cases.Jobs.Enqueue(ctx, queue.Request{
			Kind:      queue.KindPrivacyDeadlines,
			TenantID:  actor.TenantID,
			DedupeKey: "dsr-deadlines:" + actor.TenantID.String(),
		}); err != nil {
			return err
		}

		return h.Cases.record(ctx, actor, RequestRecordedAction, request, audit.SeverityNotice,
			[]audit.Change{
				{Field: "kind", Classification: audit.Open, To: string(request.Kind)},
				{Field: "scope", Classification: audit.Open, To: string(request.Scope)},
				{Field: "received_on", Classification: audit.Open, To: extendable.ReceivedOn.String()},
				{
					Field: "due_at", Classification: audit.Open,
					To: request.DueAt.UTC().Format(time.RFC3339),
				},
			})
	})
	if err != nil {
		return domain.Request{}, Days{}, err
	}
	return request, extendable, nil
}

// ListQuery is the input, typed.
type ListQuery struct {
	Status        domain.Status
	Kind          domain.Kind
	DueWithinDays int
	IncludeClosed bool
	Cursor        string
	Size          int
}

// Execute answers one page of the cases.
//
// The same permission the recording needs, and deliberately not a lesser one: the list says who
// asked for what and when it is due, which is a person's exercised right rather than an
// administrative statistic.
func (h ListDataSubjectRequests) Execute(
	ctx context.Context, actor appshared.ActorContext, query ListQuery,
) (repository.Page, error) {
	page, _, _, err := h.execute(ctx, actor, query)
	return page, err
}

// execute is Execute, and beside each case the day it can be extended to and what legal holds
// kept of it, read in the same transaction.
func (h ListDataSubjectRequests) execute(
	ctx context.Context, actor appshared.ActorContext, query ListQuery,
) (repository.Page, []Days, map[shared.ID][]domain.Kept, error) {
	if err := h.Cases.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionManageMembers,
		Path:       []identity.Scope{identity.TenantScope()},
		Action:     RequestRecordedAction,
		TokenScope: privacyRead,
		TargetType: requestTarget,
		TargetID:   actor.TenantID,
	}); err != nil {
		return repository.Page{}, nil, nil, err
	}
	if query.Status != "" && !statusKnown(query.Status) {
		return repository.Page{}, nil, nil, shared.ErrValidation.
			WithDetail(domain.CodeTransitionRefused).
			WithFields(shared.FieldError{Path: "/status", Code: domain.CodeTransitionRefused})
	}
	if query.Kind != "" && !query.Kind.Valid() {
		return repository.Page{}, nil, nil, shared.ErrValidation.
			WithDetail(domain.CodeKindInvalid).
			WithFields(shared.FieldError{Path: "/kind", Code: domain.CodeKindInvalid})
	}

	now := h.Cases.Clock.Now()
	filter := repository.Filter{
		Status: query.Status, Kind: query.Kind, IncludeClosed: query.IncludeClosed,
		Cursor: query.Cursor, Size: PageSize(query.Size),
	}
	if query.DueWithinDays > 0 {
		// Overdue ones included: "what falls due in the next seven days" is a question about work
		// to do, and a case that is already late is the most urgent of it.
		filter.DueBefore = now.AddDate(0, 0, query.DueWithinDays)
	}

	var (
		page       repository.Page
		extendable []Days
		kept       map[shared.ID][]domain.Kept
	)
	err := h.Cases.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if page, err = h.Cases.Requests.List(ctx, filter); err != nil {
			return err
		}
		zone, err := h.Cases.zone(ctx)
		if err != nil {
			return err
		}
		extendable = make([]Days, len(page.Requests))
		erasures := make([]shared.ID, 0, len(page.Requests))
		for i, request := range page.Requests {
			extendable[i] = daysOf(request, now, zone)
			if request.Kind == domain.KindErasure {
				erasures = append(erasures, request.ID)
			}
		}
		kept, err = h.Cases.keptOf(ctx, erasures)
		return err
	})
	if err != nil {
		return repository.Page{}, nil, nil, err
	}
	return page, extendable, kept, nil
}

// UpdateCommand is the input, typed. Every field is optional; what is absent is left alone.
type UpdateCommand struct {
	RequestID       shared.ID
	Status          domain.Status
	ErasureMode     domain.ErasureMode
	HandledBy       shared.ID
	RejectionReason string
	Notes           string
	TargetID        shared.ID
}

// Execute moves the case along.
//
// This is where the work starts, and where the permission changes with it. Assigning a case,
// noting something on it or refusing it is the administrator's; **starting an erasure asks for the
// owner's right**, because it destroys work - the same line a retention rule and a legal hold sit
// on (domain-model.md §5). Starting an export does not: it writes an archive to a target somebody
// has already approved, and using an approved channel is running the workspace.
func (h UpdateDataSubjectRequest) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd UpdateCommand,
) (domain.Request, error) {
	request, _, err := h.execute(ctx, actor, cmd)
	return request, err
}

// execute is Execute, and the day the moved case can be extended to, read in the transaction that
// writes it.
func (h UpdateDataSubjectRequest) execute(
	ctx context.Context, actor appshared.ActorContext, cmd UpdateCommand,
) (domain.Request, Days, error) {
	if cmd.RequestID.IsZero() {
		return domain.Request{}, Days{}, shared.ErrValidation.WithDetail(domain.CodeRequestNotFound)
	}

	// The case has to be read before the permission can be decided: what is being asked for
	// depends on the kind, and "may this actor start an erasure" is a different question from "may
	// they note something on a rectification". The read is its own transaction and the decision
	// happens before the one that writes, so a refusal leaves nothing behind (ADR-0005).
	var current domain.Request
	if err := h.Cases.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		current, err = h.Cases.Requests.Find(ctx, cmd.RequestID)
		return err
	}); err != nil {
		return domain.Request{}, Days{}, err
	}

	action, permission := RequestStartedAction, service.PermissionManageMembers
	switch {
	case cmd.Status == domain.StatusInProgress && current.Kind == domain.KindErasure:
		// The owner's line. Somebody who can erase a person from a workspace is destroying work
		// that belongs to the workspace as much as to them.
		permission = service.PermissionDeleteContainer
	case cmd.Status == domain.StatusRejected:
		action = RequestRejectedAction
	case cmd.Status == domain.StatusCompleted:
		action = RequestCompletedAction
	}

	if err := h.Cases.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: permission,
		Path:       []identity.Scope{identity.TenantScope()},
		Action:     action,
		TokenScope: privacyManage,
		TargetType: requestTarget,
		TargetID:   cmd.RequestID,
	}); err != nil {
		return domain.Request{}, Days{}, err
	}
	if current.Scope == domain.ScopeInstallation {
		if err := requireInstanceScope(actor); err != nil {
			return domain.Request{}, Days{}, err
		}
	}

	now := h.Cases.Clock.Now()
	moved, changes, err := h.apply(current, cmd, actor, now)
	if err != nil {
		return domain.Request{}, Days{}, err
	}

	var extendable Days
	err = h.Cases.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		// Refused at the start rather than only by the job: the person starting it is told now that
		// somebody else has to be made Owner first.
		if moved.Kind == domain.KindErasure && moved.Status == domain.StatusInProgress &&
			current.Status != domain.StatusInProgress {
			if err := keepsAnOwner(ctx, h.Cases.Owners, moved.SubjectAccountID); err != nil {
				return err
			}
		}
		saved, err := h.Cases.Requests.Save(ctx, moved)
		if err != nil {
			return err
		}
		if !saved {
			return shared.ErrNotFound.WithDetail(domain.CodeRequestNotFound)
		}
		zone, err := h.Cases.zone(ctx)
		if err != nil {
			return err
		}
		extendable = daysOf(moved, now, zone)

		// Only a move into progress queues: a note on a case started again would queue a second job
		// under the plain key beside the start's own (jobKey).
		if moved.Status == domain.StatusInProgress && current.Status != domain.StatusInProgress &&
			needsWork(moved.Kind) {
			if _, err := h.Cases.Jobs.Enqueue(ctx, queue.Request{
				Kind:      queue.KindPrivacyRequest,
				TenantID:  actor.TenantID,
				Payload:   map[string]any{"request_id": moved.ID.String()},
				DedupeKey: jobKey(current),
			}); err != nil {
				return err
			}
		}

		severity := audit.SeverityNotice
		if moved.Kind == domain.KindErasure && moved.Status == domain.StatusInProgress {
			// The one entry in this file that is a warning: an erasure that has started is a
			// deletion nobody can undo.
			severity = audit.SeverityWarning
		}
		return h.Cases.record(ctx, actor, action, moved, severity, changes)
	})
	if err != nil {
		return domain.Request{}, Days{}, err
	}
	return moved, extendable, nil
}

// apply is the domain's decision about the step, and the changes the trail records for it.
func (h UpdateDataSubjectRequest) apply(
	current domain.Request, cmd UpdateCommand, actor appshared.ActorContext, now time.Time,
) (domain.Request, []audit.Change, error) {
	moved := current
	if cmd.Notes != "" {
		moved.Notes = cmd.Notes
	}
	if !cmd.HandledBy.IsZero() {
		moved.HandledBy = cmd.HandledBy
	}
	if !cmd.TargetID.IsZero() {
		moved.TargetID = cmd.TargetID
	}
	if cmd.ErasureMode != "" {
		if !cmd.ErasureMode.Valid() {
			return domain.Request{}, nil, shared.ErrValidation.
				WithDetail(domain.CodeErasureModeRequired).
				WithFields(shared.FieldError{
					Path: "/erasure_mode", Code: domain.CodeErasureModeRequired,
				})
		}
		moved.ErasureMode = cmd.ErasureMode
	}

	changes := []audit.Change{
		{Field: "kind", Classification: audit.Open, To: string(current.Kind)},
	}
	if cmd.Status == "" {
		return moved, changes, nil
	}

	changes = append(changes, audit.Change{
		Field: "status", Classification: audit.Open,
		From: string(current.Status), To: string(cmd.Status),
	})

	switch cmd.Status {
	case domain.StatusInProgress:
		started, err := moved.Start(cmd.ErasureMode, cmd.TargetID, actor.AccountID)
		if err != nil {
			return domain.Request{}, nil, err
		}
		if started.ErasureMode != "" {
			changes = append(changes, audit.Change{
				Field: "erasure_mode", Classification: audit.Open, To: string(started.ErasureMode),
			})
		}
		return started, changes, nil
	case domain.StatusRejected:
		rejected, err := moved.Reject(cmd.RejectionReason, actor.AccountID, h.Cases.Text, now)
		if err != nil {
			return domain.Request{}, nil, err
		}
		// The reason is the whole point of the entry: a refusal an auditor cannot evaluate is not
		// an answer. It is the operator's own words rather than the person's data.
		changes = append(changes, audit.Change{
			Field: "rejection_reason", Classification: audit.Open, To: rejected.RejectionReason,
		})
		return rejected, changes, nil
	case domain.StatusCompleted:
		// A case somebody completes by hand: a rectification, which needs no special path, or one
		// whose work happened outside this system. The kinds that produce work are completed by
		// the job that did it.
		done, err := moved.Complete(now, "")
		if err != nil {
			return domain.Request{}, nil, err
		}
		return done, changes, nil
	default:
		return domain.Request{}, nil, shared.ErrValidation.
			WithDetail(domain.CodeTransitionRefused).
			WithParams(map[string]string{"from": string(current.Status), "to": string(cmd.Status)}).
			WithFields(shared.FieldError{Path: "/status", Code: domain.CodeTransitionRefused})
	}
}

// jobKey is the dedupe key of the job a start queues. A start again answers a wait, and the job
// that set the case waiting may still be running under the case's key until the queue records its
// end: a request with that key would be folded into the dying job and the case left with none
// (job_dedupe_uq). The wait's moment makes the key the start's own, and two starts of one wait one.
func jobKey(current domain.Request) string {
	key := "dsr:" + current.ID.String()
	if current.Status == domain.StatusBlocked && !current.Refusal.IsZero() {
		key += ":" + current.Refusal.At.UTC().Format(time.RFC3339Nano)
	}
	return key
}

// needsWork reports whether starting the case sets a job going. Restriction, objection and
// rectification are answered by other use cases or by an ordinary write, and a job for them would
// be a job with nothing to do.
func needsWork(kind domain.Kind) bool {
	return kind == domain.KindErasure || kind.ProducesArchive()
}

// requireInstanceScope is the credential bound on the one operation that crosses the tenant
// boundary. The role says what somebody may do in *this* workspace, and no role in any workspace
// can answer for another one - so the bound is the credential, and it is checked here rather than
// inferred from a permission that does not mean this.
func requireInstanceScope(actor appshared.ActorContext) error {
	if actor.HasScope(instanceScope) {
		return nil
	}
	return shared.ErrForbidden.
		WithDetail(domain.CodeInstallationScopeDenied).
		WithParams(map[string]string{"scope": instanceScope})
}

func statusKnown(status domain.Status) bool {
	switch status {
	case domain.StatusReceived, domain.StatusInProgress, domain.StatusBlocked,
		domain.StatusCompleted, domain.StatusRejected:
		return true
	default:
		return false
	}
}

// PageSize clamps a requested size into this operation's range.
func PageSize(requested int) int {
	switch {
	case requested < 1:
		return DefaultPageSize
	case requested > MaxPageSize:
		return MaxPageSize
	default:
		return requested
	}
}

// record writes the entry a case owes.
//
// `legal_basis` is set on every one of them, the field `audit.md` §2 carries for this: a
// privacy-relevant entry names its occasion, and the occasion of these is the right that was
// exercised.
func (c Cases) record(
	ctx context.Context, actor appshared.ActorContext, action audit.Action,
	request domain.Request, severity audit.Severity, changes []audit.Change,
) error {
	return c.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: c.Clock.Now(),
		Action: action, Outcome: audit.OutcomeSuccess, Severity: severity,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: requestTarget, TargetID: request.ID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes:    audit.Changes(changes...),
		LegalBasis: LegalBasisOf(request.Kind),
	})
}

// LegalBasisOf is the occasion an entry names, in the vocabulary `audit.md` §2 gives as its
// example: `dsr.erasure`.
func LegalBasisOf(kind domain.Kind) string {
	switch kind {
	case domain.KindErasure:
		return "dsr.erasure"
	case domain.KindAccess:
		return "dsr.access"
	case domain.KindPortability:
		return "dsr.portability"
	case domain.KindRestriction:
		return "dsr.restriction"
	case domain.KindObjection:
		return "dsr.objection"
	case domain.KindRectification:
		return "dsr.rectification"
	default:
		return "dsr"
	}
}

// Descriptor registers recording a case in all three channels.
func (h CreateDataSubjectRequest) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       CreateDataSubjectRequestName,
		Permission: service.PermissionManageMembers,
		Summary: "Records a right somebody has exercised - access, erasure, portability, " +
			"restriction, objection or rectification - as a case with the statutory deadline it " +
			"has to be answered within. Nothing is collected, exported or erased by this: what " +
			"happens next is the controller's decision, taken by moving the case along.",
		SideEffects: "Writes the case and an audit entry naming the right, the scope and the " +
			"deadline. No data of the person's is touched.",
		TokenScope: privacyManage,
		Input: []usecase.Field{
			{
				Name: "kind", Kind: usecase.KindString, Required: true,
				Enum: []string{
					string(domain.KindAccess), string(domain.KindErasure),
					string(domain.KindPortability), string(domain.KindRestriction),
					string(domain.KindObjection), string(domain.KindRectification),
				},
				Description: "Which right was exercised.",
			},
			{
				Name: "scope", Kind: usecase.KindString,
				Enum: []string{string(domain.ScopeTenant), string(domain.ScopeInstallation)},
				Description: "How far the case reaches. This workspace by default; every " +
					"workspace of the installation the person is a member of needs the " +
					"admin:tenants scope, and is never an erasure.",
			},
			{
				Name: "subject_account_id", Kind: usecase.KindID,
				Description: "The account the case is about.",
			},
			{
				Name: "subject_email", Kind: usecase.KindString,
				Description: "Who asked, where there is no account behind the request.",
			},
			{
				Name: "received_on", Kind: usecase.KindString,
				Description: "The day the request reached the controller, YYYY-MM-DD in the " +
					"workspace's time zone. Today when absent; never later than today.",
			},
			{
				Name: "due_at", Kind: usecase.KindString, Format: usecase.FormatDateTime,
				Description: "The deadline, when it is not one calendar month from the day of " +
					"receipt (to the end of that day in the workspace's time zone). RFC 3339; one " +
					"that has passed is recorded, and the case is overdue.",
			},
			{
				Name: "target_id", Kind: usecase.KindID,
				Description: "The backup target an access or portability export is written to.",
			},
			{Name: "notes", Kind: usecase.KindString, Description: "What is known about the request."},
		},
		Audit: usecase.AuditDeclaration{
			Action: RequestRecordedAction, TargetType: requestTarget,
			Severity: audit.SeverityNotice, Required: true,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h CreateDataSubjectRequest) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	cmd := CreateCommand{
		Kind:         domain.Kind(in.String("kind")),
		Scope:        domain.Scope(in.String("scope")),
		SubjectEmail: in.String("subject_email"),
		Notes:        in.String("notes"),
	}
	for field, into := range map[string]*shared.ID{
		"subject_account_id": &cmd.SubjectAccountID,
		"target_id":          &cmd.TargetID,
	} {
		id, err := in.ID(field)
		if err != nil {
			return nil, err
		}
		*into = id
	}
	if raw := in.String("received_on"); raw != "" {
		received, err := parseDay(raw, "received_on")
		if err != nil {
			return nil, err
		}
		cmd.ReceivedOn = received
	}
	if raw := in.String("due_at"); raw != "" {
		due, err := parseInstant(raw, "due_at")
		if err != nil {
			return nil, err
		}
		cmd.DueAt = due
	}

	request, extendable, err := h.execute(ctx, actor, cmd)
	if err != nil {
		return nil, err
	}
	return RequestOutput(request, extendable, nil), nil
}

// Descriptor registers the listing.
func (h ListDataSubjectRequests) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListDataSubjectRequestsName,
		Permission: service.PermissionManageMembers,
		Summary: "The data subject requests this workspace is handling, the soonest deadline " +
			"first - which is the order the work has to be done in. The open ones by default, " +
			"because \"what do we still owe\" is the question; the answered and refused ones " +
			"when asked for.",
		SideEffects: "None. Reads only.",
		TokenScope:  privacyRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{
				Name: "status", Kind: usecase.KindString,
				Enum: []string{
					string(domain.StatusReceived), string(domain.StatusInProgress),
					string(domain.StatusBlocked), string(domain.StatusCompleted),
					string(domain.StatusRejected),
				},
				Description: "Only the cases in that state.",
			},
			{
				Name: "kind", Kind: usecase.KindString,
				Enum: []string{
					string(domain.KindAccess), string(domain.KindErasure),
					string(domain.KindPortability), string(domain.KindRestriction),
					string(domain.KindObjection), string(domain.KindRectification),
				},
				Description: "Only that right.",
			},
			{
				Name: "due_within_days", Kind: usecase.KindInt,
				Description: "Only the cases falling due inside that many days, overdue ones included.",
			},
			{
				Name: "include_closed", Kind: usecase.KindBool,
				Description: "Show the answered and refused cases as well.",
			},
			{Name: "cursor", Kind: usecase.KindString, Description: "The opaque cursor of the previous page."},
			{Name: "size", Kind: usecase.KindInt, Description: "How many cases to return."},
		},
		Audit: usecase.AuditDeclaration{
			Action: RequestRecordedAction, TargetType: requestTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h ListDataSubjectRequests) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	page, extendable, kept, err := h.execute(ctx, actor, ListQuery{
		Status:        domain.Status(in.String("status")),
		Kind:          domain.Kind(in.String("kind")),
		DueWithinDays: in.Int("due_within_days"),
		IncludeClosed: in.Present("include_closed") && in.Bool("include_closed"),
		Cursor:        in.String("cursor"),
		Size:          in.Int("size"),
	})
	if err != nil {
		return nil, err
	}

	rows := make([]usecase.Output, 0, len(page.Requests))
	for i, request := range page.Requests {
		rows = append(rows, RequestOutput(request, extendable[i], kept[request.ID]))
	}
	return pageOutput(rows, page.Info), nil
}

// Descriptor registers moving a case along.
func (h UpdateDataSubjectRequest) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionManageMembers,
		Name:       UpdateDataSubjectRequestName,
		Summary: "Assigns a case, notes something on it, or moves it: to `IN_PROGRESS`, which is " +
			"what starts the work, to `COMPLETED`, or to `REJECTED` with the reason that makes " +
			"a refusal an answer. An illegitimate step is refused by name rather than ignored.",
		SideEffects: "Writes the case and an audit entry. Starting an access or portability case " +
			"queues the archive; starting an erasure queues a deletion nobody can undo.",
		TokenScope:  privacyManage,
		Destructive: true,
		Input: []usecase.Field{
			{Name: "request_id", Kind: usecase.KindID, Required: true, Description: "Which case."},
			{
				Name: "status", Kind: usecase.KindString,
				// RECEIVED is where a case starts and nothing moves back to it; BLOCKED is set by the
				// job alone. Both are in the set anyway, because refusing them here would answer a
				// generic validation code where `privacy.transition_refused` names both ends of the
				// step somebody tried to take.
				Enum: []string{
					string(domain.StatusReceived), string(domain.StatusInProgress),
					string(domain.StatusBlocked), string(domain.StatusCompleted),
					string(domain.StatusRejected),
				},
				Description: "Where the case moves to. RECEIVED is where one starts and BLOCKED is " +
					"set by the job alone; naming either is refused by name.",
			},
			{
				Name: "erasure_mode", Kind: usecase.KindString,
				Enum:        []string{string(domain.ModeAnonymize), string(domain.ModeFullDelete)},
				Description: "How an erasure is to be carried out. Required before one can start.",
			},
			{Name: "handled_by", Kind: usecase.KindID, Description: "Who is answering for the case."},
			{
				Name: "rejection_reason", Kind: usecase.KindString,
				Description: "Why the request is refused. Required when it is.",
			},
			{
				Name: "target_id", Kind: usecase.KindID,
				Description: "The backup target an export is written to.",
			},
			{Name: "notes", Kind: usecase.KindString, Description: "What is known about the case."},
		},
		Audit: usecase.AuditDeclaration{
			Action: RequestStartedAction, TargetType: requestTarget,
			Severity: audit.SeverityNotice, Required: true,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h UpdateDataSubjectRequest) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	cmd := UpdateCommand{
		Status:          domain.Status(in.String("status")),
		ErasureMode:     domain.ErasureMode(in.String("erasure_mode")),
		RejectionReason: in.String("rejection_reason"),
		Notes:           in.String("notes"),
	}
	for field, into := range map[string]*shared.ID{
		"request_id": &cmd.RequestID,
		"handled_by": &cmd.HandledBy,
		"target_id":  &cmd.TargetID,
	} {
		id, err := in.ID(field)
		if err != nil {
			return nil, err
		}
		*into = id
	}

	request, extendable, err := h.execute(ctx, actor, cmd)
	if err != nil {
		return nil, err
	}
	return RequestOutput(request, extendable, nil), nil
}
