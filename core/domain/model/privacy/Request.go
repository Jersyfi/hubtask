// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package privacy is the bounded context of data subject rights (data-protection.md §4,
// ADR-0018): the case somebody's exercised right becomes, the deadline it carries, and the
// consent that can be taken back.
//
// Its own context rather than part of identity, because the questions differ. Identity asks who
// somebody is and what they may do; this asks what a person is entitled to demand about the data
// held on them, and the answer is a legal period, a decision the controller has to take, and a
// piece of work that touches every storage location in the data catalogue.
//
// What is deliberately *not* here: how the erasure is carried out and what an export contains.
// Those are the application layer's, because they are questions about storage.
package privacy

import (
	"strings"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// Kind is the right that was exercised (data-protection.md §4).
//
// Six, as the schema has allowed since `0001_init`. `RECTIFICATION` is the one that needs no
// special path - a correction is an ordinary write, and the change appears in the audit like any
// other - and it is a tracked case all the same: a deadline somebody is answerable for is worth
// recording whether or not the work is special.
type Kind string

const (
	// KindAccess is Art. 15: a copy of everything held about the person.
	KindAccess Kind = "ACCESS"
	// KindErasure is Art. 17, and the only kind that destroys anything.
	KindErasure Kind = "ERASURE"
	// KindPortability is Art. 20: the same copy, in a documented machine-readable form. It is the
	// same archive as an access request, and the difference is the obligation rather than the
	// bytes.
	KindPortability Kind = "PORTABILITY"
	// KindRestriction is Art. 18: processing stops, the data stays.
	KindRestriction Kind = "RESTRICTION"
	// KindObjection is Art. 21: consent for optional processing is withdrawn.
	KindObjection Kind = "OBJECTION"
	// KindRectification is Art. 16.
	KindRectification Kind = "RECTIFICATION"
)

var kinds = [...]Kind{
	KindAccess, KindErasure, KindPortability, KindRestriction, KindObjection, KindRectification,
}

// Kinds returns every kind a case can have.
func Kinds() []Kind { return kinds[:] }

func (k Kind) Valid() bool {
	for _, known := range kinds {
		if k == known {
			return true
		}
	}
	return false
}

// ProducesArchive reports whether starting this case writes an export. Access and portability are
// one piece of work with two legal names.
func (k Kind) ProducesArchive() bool { return k == KindAccess || k == KindPortability }

// Status is where the case has got to.
type Status string

const (
	StatusReceived   Status = "RECEIVED"
	StatusInProgress Status = "IN_PROGRESS"
	// StatusBlocked is a case the job could not carry on. It waits with its Refusal until an owner
	// starts it again or it is rejected, and it is open: its deadline still runs.
	StatusBlocked   Status = "BLOCKED"
	StatusCompleted Status = "COMPLETED"
	StatusRejected  Status = "REJECTED"
)

// Closed reports a case that is over. A closed case does not move again: an answer somebody has
// already been given cannot be reopened into a different one, and a second case is the honest way
// to record a second request.
func (s Status) Closed() bool { return s == StatusCompleted || s == StatusRejected }

// transitions is the state machine data-protection.md §4 names, written out rather than derived.
//
// `RECEIVED → IN_PROGRESS → COMPLETED | REJECTED`, plus the one shortcut the law forces: a request
// can be refused before anybody starts work on it, and refusing it is exactly what the deadline is
// about. A case the job cannot carry on waits (`IN_PROGRESS → BLOCKED`, by the job only) until it is
// started again or refused; it is never completed from waiting, because its work did not run.
var transitions = map[Status][]Status{
	StatusReceived:   {StatusInProgress, StatusRejected},
	StatusInProgress: {StatusCompleted, StatusRejected, StatusBlocked},
	StatusBlocked:    {StatusInProgress, StatusRejected},
}

// CanMoveTo reports whether the case may take that step.
func (s Status) CanMoveTo(next Status) bool {
	for _, allowed := range transitions[s] {
		if allowed == next {
			return true
		}
	}
	return false
}

// ErasureMode is the controller's choice (ADR-0018 decision 5).
type ErasureMode string

const (
	// ModeAnonymize keeps the authorship as a former user, so that the workspace's own content -
	// which belongs to third parties as much as to the person - stays readable.
	ModeAnonymize ErasureMode = "ANONYMIZE"
	// ModeFullDelete takes the person's own contributions with them.
	ModeFullDelete ErasureMode = "FULL_DELETE"
)

func (m ErasureMode) Valid() bool { return m == ModeAnonymize || m == ModeFullDelete }

// DefaultErasureMode is what a case is carried out as when nobody named a mode (data-protection.md
// §4, P-6).
//
// Anonymisation, because the rights in a workspace are not only the asking person's. A task
// somebody else depends on, a comment in a thread that stops making sense without it, a decision
// whose author explains why it was taken - deleting those erases the person and damages everybody
// around them, and the erasure obligation does not ask for that. What it asks is that the person
// stop being identifiable, which is what anonymisation does.
//
// A controller who owes maximal erasure names FULL_DELETE on the case. Making that the default
// instead would be choosing, for every workspace that never thought about it, the mode with the
// wider blast radius - and a default is exactly the setting nobody thinks about.
const DefaultErasureMode = ModeAnonymize

// Scope is how far the case reaches.
type Scope string

const (
	// ScopeTenant is this workspace, which is what a controller answering for their own workspace
	// means.
	ScopeTenant Scope = "TENANT"
	// ScopeInstallation is every workspace of the installation in which the person is a member -
	// the one operation in this system that legitimately crosses the tenant boundary
	// (data-protection.md §4).
	ScopeInstallation Scope = "INSTALLATION"
)

func (s Scope) Valid() bool { return s == ScopeTenant || s == ScopeInstallation }

// DefaultMonths is the statutory period a case gets when nobody names another: one calendar month
// from the day of receipt (Art. 12(3); data-protection.md §4), counted as an extension's bound is.
const DefaultMonths = 1

// maxNotes and maxReason bound the free text. A case carries what somebody wrote about it - the
// occasion, the reason for a refusal - and both are read by a person rather than searched.
const (
	maxNotes  = 4000
	maxReason = 2000
)

// Request is one exercised right, as a case somebody answers for.
type Request struct {
	ID   shared.ID
	Kind Kind
	// Status is where it has got to; the state machine is above.
	Status Status
	Scope  Scope
	// SubjectAccountID is the account the case is about, and the zero identifier once a full
	// deletion has taken it. The column is nullable for exactly that reason: the case outlives the
	// account, because the record that a request was handled is the evidence.
	SubjectAccountID shared.ID
	// SubjectEmail is who asked, for a request that has no account behind it - somebody who was
	// invited and never accepted, or a person writing about data they believe is held.
	SubjectEmail string
	ErasureMode  ErasureMode
	ReceivedAt   time.Time
	// DueAt is the statutory deadline. It is stored rather than computed, because the period is a
	// legal matter: an installation may have to answer sooner, and a case that recomputed its own
	// deadline would quietly move it.
	DueAt time.Time
	// OriginalDueAt is the deadline before an extension, and the zero time while there was none.
	// DueAt then holds the extended one, which every reader of the deadline follows unchanged.
	OriginalDueAt time.Time
	// ExtensionReason and InformedOn are set together with OriginalDueAt (data-protection.md
	// §4.1): why the period was extended, and the day the controller told the person.
	ExtensionReason ExtensionReason
	InformedOn      Day
	CompletedAt     time.Time
	HandledBy       shared.ID
	// RejectionReason is why the request was refused. A refusal without a reason is not an answer.
	RejectionReason string
	// TargetID is where an export is written, and ResultArchive is where it landed. The archive is
	// a Hubtask archive at a backup target (backup-restore.md §9) rather than a download this
	// system serves: an export *is* a restorable backup, and a target is a channel the operator
	// has already approved.
	TargetID      shared.ID
	ResultArchive string
	Notes         string
	// Refusal is why a BLOCKED case waits, kept on a case rejected while it waited, and the zero
	// value otherwise.
	Refusal Refusal
}

// NewRequestInput is one case as somebody recorded it.
type NewRequestInput struct {
	ID               shared.ID
	Kind             Kind
	Scope            Scope
	SubjectAccountID shared.ID
	SubjectEmail     string
	DueAt            time.Time
	// ReceivedOn is the day the request reached the controller, and today when nobody says. Days
	// are the workspace's: Zone is its time zone, in which "today" is read and the deadline ends.
	ReceivedOn Day
	Zone       *time.Location
	TargetID   shared.ID
	Notes      string
	Now        time.Time

	// Text brings the notes to normal form C before they are bounded and stored (i18n-l10n.md §5);
	// work.NewWorkItemInput says why it is handed in.
	Text text.Normalizer
}

// NewRequest opens a case, and refuses one nobody could answer.
//
// The subject is the refusal that matters. A case about nobody is a deadline with no work behind
// it, and the two ways of naming a person - the account they hold here, or the address they wrote
// from - are both accepted because a request from somebody who never got as far as an account is
// still a request.
func NewRequest(in NewRequestInput) (Request, error) {
	if !in.Kind.Valid() {
		return Request{}, invalid(CodeKindInvalid, "/kind")
	}

	scope := in.Scope
	if scope == "" {
		scope = ScopeTenant
	}
	if !scope.Valid() {
		return Request{}, invalid(CodeScopeInvalid, "/scope")
	}
	if scope == ScopeInstallation && in.Kind == KindErasure {
		// Refused here rather than when the job runs: a started case its own job cannot honour
		// would let the statutory deadline run with no work behind it.
		return Request{}, invalid(CodeInstallationErasure, "/scope")
	}

	email := strings.TrimSpace(in.SubjectEmail)
	if in.SubjectAccountID.IsZero() && email == "" {
		return Request{}, invalid(CodeSubjectRequired, "/subject_account_id")
	}
	if scope == ScopeInstallation && email == "" {
		// An account identifier names somebody in one workspace only. Refused here rather than by
		// the case's own job, which would fail while the statutory deadline runs.
		return Request{}, invalid(CodeSubjectRequired, "/subject_email")
	}
	notes, err := bounded(in.Notes, maxNotes, CodeNotesTooLong, "/notes", in.Text)
	if err != nil {
		return Request{}, err
	}

	zone := in.Zone
	if zone == nil {
		zone = time.UTC
	}
	today := DayOf(in.Now, zone)
	received := in.ReceivedOn
	if received.IsZero() {
		received = today
	}
	if received.After(today) {
		return Request{}, invalid(CodeReceivedInFuture, "/received_on")
	}
	// The receipt is stored as received_at: the recording instant for a request received today,
	// the start of the day for one received earlier - so that the day read back in the workspace's
	// zone is the day of receipt either way, which is what an extension's bound counts from. The
	// recording instant stays on the case's `dsr.recorded` entry.
	receivedAt := in.Now
	if received != today {
		receivedAt = received.Start(zone)
	}

	due := in.DueAt
	if due.IsZero() {
		due = received.addMonths(DefaultMonths).End(zone)
	}
	if due.Before(received.Start(zone)) {
		// A deadline before the request existed is a typing mistake, never a period. One that has
		// merely passed is accepted: a request recorded late is overdue, and the register says so.
		return Request{}, invalid(CodeDeadlineBeforeReceipt, "/due_at")
	}

	return Request{
		ID: in.ID, Kind: in.Kind, Status: StatusReceived, Scope: scope,
		SubjectAccountID: in.SubjectAccountID, SubjectEmail: email,
		ReceivedAt: receivedAt, DueAt: due, TargetID: in.TargetID, Notes: notes,
	}, nil
}

// Start moves the case to IN_PROGRESS, which is what sets the work going.
//
// It is here rather than in the use case because the refusals are the domain's: an erasure with no
// mode chosen and an export with nowhere to write are both cases that cannot be carried out, and
// finding that out after a job has started would leave a case that says it is running and is not.
func (r Request) Start(mode ErasureMode, targetID shared.ID, by shared.ID) (Request, error) {
	if !r.Status.CanMoveTo(StatusInProgress) {
		return Request{}, transitionRefused(r.Status, StatusInProgress)
	}

	started := r
	started.Status = StatusInProgress
	// Starting a waiting case again is the answer to its reason, which no longer stands.
	started.Refusal = Refusal{}
	if !by.IsZero() {
		started.HandledBy = by
	}

	if r.Kind == KindErasure {
		if mode == "" {
			mode = r.ErasureMode
		}
		if mode == "" {
			// Nobody named one, on the case or at the start. P-6 settled what happens then, and
			// it is a default rather than a refusal: a case that cannot start because a field
			// nobody filled in is empty is a statutory deadline running while an administrator
			// works out which of two words to type.
			mode = DefaultErasureMode
		}
		if !mode.Valid() {
			return Request{}, invalid(CodeErasureModeRequired, "/erasure_mode")
		}
		started.ErasureMode = mode
	}
	if r.Kind.ProducesArchive() {
		if targetID.IsZero() {
			targetID = r.TargetID
		}
		if targetID.IsZero() {
			return Request{}, invalid(CodeExportTargetRequired, "/target_id")
		}
		started.TargetID = targetID
	}
	return started, nil
}

// Complete records that the work is done, and what it left behind.
func (r Request) Complete(at time.Time, archive string) (Request, error) {
	if !r.Status.CanMoveTo(StatusCompleted) {
		return Request{}, transitionRefused(r.Status, StatusCompleted)
	}

	done := r
	done.Status = StatusCompleted
	done.CompletedAt = at
	if archive != "" {
		done.ResultArchive = archive
	}
	return done, nil
}

// Reject refuses the request, with the reason that makes it an answer.
//
// The normaliser is handed in for the reason NewRequest takes one (i18n-l10n.md §5).
func (r Request) Reject(reason string, by shared.ID, form text.Normalizer, at time.Time) (Request, error) {
	if !r.Status.CanMoveTo(StatusRejected) {
		return Request{}, transitionRefused(r.Status, StatusRejected)
	}
	text, err := bounded(reason, maxReason, CodeReasonTooLong, "/rejection_reason", form)
	if err != nil {
		return Request{}, err
	}
	if text == "" {
		return Request{}, invalid(CodeRejectionReasonRequired, "/rejection_reason")
	}

	rejected := r
	rejected.Status = StatusRejected
	rejected.RejectionReason = text
	rejected.CompletedAt = at
	if !by.IsZero() {
		rejected.HandledBy = by
	}
	return rejected, nil
}

// Block sets the case waiting with the reason the job could not carry it on.
func (r Request) Block(refusal Refusal) (Request, error) {
	if !r.Status.CanMoveTo(StatusBlocked) {
		return Request{}, transitionRefused(r.Status, StatusBlocked)
	}
	if refusal.IsZero() || refusal.At.IsZero() {
		return Request{}, shared.Internalf("privacy: a case set waiting without its reason")
	}
	blocked := r
	blocked.Status = StatusBlocked
	blocked.Refusal = refusal
	return blocked, nil
}

// Overdue reports a case whose deadline has passed while it is still open. It is what the alert
// watches, and what a list of "what is late" is built from.
func (r Request) Overdue(now time.Time) bool {
	return !r.Status.Closed() && now.After(r.DueAt)
}
