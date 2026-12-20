// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package privacy declares what data subject rights need stored: the case, the consent, and the
// two marks an erasure leaves on things it does not delete.
package privacy

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Requests stores the cases (data-protection.md §4).
type Requests interface {
	// Insert records a new case.
	Insert(ctx context.Context, request domain.Request) error

	// Find answers one case, or ErrNotFound.
	Find(ctx context.Context, id shared.ID) (domain.Request, error)

	// Save writes a case back after the domain has moved it. It answers false when the row is not
	// there, which is a case somebody deleted under the caller rather than a failure to write.
	Save(ctx context.Context, request domain.Request) (bool, error)

	// Block sets a case waiting with its refusal, as the domain decided it, but only while it is
	// still in progress. False means another writer moved it first, or it is not there.
	Block(ctx context.Context, request domain.Request) (bool, error)

	// Extend writes the extension the domain decided onto the case - the new deadline, the reason
	// and the informed day; the stored deadline becomes the original - but only while the case is
	// still open, unextended and before its deadline at now. False means one of those no longer
	// held, or the case is not there: the caller reads it again to say which.
	Extend(ctx context.Context, request domain.Request, now time.Time) (bool, error)

	// List answers one page, soonest deadline first.
	List(ctx context.Context, filter Filter) (Page, error)

	// Deadlines is the reading behind alert A-19: how many open cases are past their deadline, how
	// many are open at all, and when the next one falls due.
	Deadlines(ctx context.Context, now time.Time) (Deadlines, error)

	// Lock takes the case's row for the rest of the transaction, and answers false when there is
	// none. The erasure and its remainder take it first, so one case has one writer at a time.
	Lock(ctx context.Context, id shared.ID) (bool, error)
}

// Kept stores what legal holds kept from each erasure (data-protection.md §4.1).
type Kept interface {
	// RecordKept makes the case's pending parts exactly these: each is written, pending again if it had
	// been erased, and every other pending part is marked erased at the given moment.
	RecordKept(ctx context.Context, requestID shared.ID, kept []domain.Kept, at time.Time) error

	// KeptOf answers the parts of each case named, pending or erased, oldest first.
	KeptOf(ctx context.Context, requestIDs []shared.ID) (map[shared.ID][]domain.Kept, error)

	// PendingKept answers the cases something is still kept for, under one hold or, with the zero
	// identifier, under any.
	PendingKept(ctx context.Context, holdID shared.ID) ([]PendingKept, error)

	// BlockKept records why the rest of a case could not be erased, on every part still pending.
	BlockKept(ctx context.Context, requestID shared.ID, code string, params map[string]string) error

	// KeepsAccount reports whether a case still keeps this account because of a hold.
	KeepsAccount(ctx context.Context, accountID shared.ID) (bool, error)
}

// PendingKept is one case and one hold that still keeps something of it.
type PendingKept struct {
	RequestID shared.ID
	HoldID    shared.ID
}

// Filter narrows a listing. Every field is optional; the zero filter is "what do we still owe",
// which is what somebody opening the list is asking.
type Filter struct {
	Status domain.Status
	Kind   domain.Kind
	// DueBefore keeps the cases whose deadline falls before an instant, overdue ones included.
	DueBefore time.Time
	// IncludeClosed adds the answered and refused ones, which is a different question: what did we
	// do, rather than what do we owe.
	IncludeClosed bool
	Cursor        string
	Size          int
}

// Page is one page of cases.
type Page struct {
	Requests []domain.Request
	Info     PageInfo
}

// PageInfo is the walk's own state.
type PageInfo struct {
	NextCursor string
	HasMore    bool
}

// Deadlines is what the alert reads.
type Deadlines struct {
	Overdue int
	Open    int
	// NextDueAt is when the soonest open case falls due, and the zero time when none is open.
	NextDueAt time.Time
}

// Consents stores what somebody agreed to and what they took back (Art. 21).
//
// A consent is never updated into a different consent: what an operator has to be able to show is
// not "is this allowed now" but "was it allowed then", so ending one and recording one are two
// separate acts here as well.
type Consents interface {
	// Withdraw ends every standing consent of an account for a purpose, and answers how many it
	// ended. Zero is not an error: withdrawing a consent nobody granted is a legitimate act, and
	// the record of the refusal is written either way.
	Withdraw(ctx context.Context, accountID shared.ID, purpose string, at time.Time) (int, error)

	// Record writes one consent record.
	Record(ctx context.Context, consent domain.Consent) error

	// Latest answers the most recent record for an account and a purpose, or ErrNotFound.
	Latest(ctx context.Context, accountID shared.ID, purpose string) (domain.Consent, error)

	// Standing answers every person whose newest record for a purpose is a withdrawal, ordered by
	// name. An empty list is not an error.
	Standing(ctx context.Context, purpose string) ([]Objector, error)
}

// Objector is a person whose newest record for a purpose is a withdrawal. The names and the
// address are what a prompt builder replaces in what remains; nothing else answers them.
type Objector struct {
	AccountID   shared.ID
	DisplayName string
	Email       string
	SignInName  string
	// Since is when the withdrawal standing now was recorded, and Source who recorded it.
	Since  time.Time
	Source string
}

// AiNotices records that a person was told their objection to AI stopped taking effect
// (data-protection.md §4.1).
type AiNotices interface {
	// NoticedAt answers when the person last acknowledged it, the zero time where never.
	NoticedAt(ctx context.Context, accountID shared.ID) (time.Time, error)

	// Notice records an acknowledgement. It only ever moves the moment forwards.
	Notice(ctx context.Context, accountID shared.ID, at time.Time) error
}

// RecoveredCases is what carrying out again the erasures of a rewound period needs beyond the
// ordinary case store (backup-restore.md §8.5 step 5).
type RecoveredCases interface {
	// InsertAsItWas writes an erasure case the recovery rewound away, open, with its own
	// identifier, moments, deadline and extension; false when the workspace holds the case already.
	InsertAsItWas(ctx context.Context, request domain.Request) (bool, error)

	// CompleteIfOpen completes the case at the given moment, with its mode and the subject it still
	// names (zero for none), while it is open; false when it no longer is.
	CompleteIfOpen(
		ctx context.Context, id shared.ID, mode domain.ErasureMode, completedAt time.Time, subject shared.ID,
	) (bool, error)

	// SubjectExists answers whether the workspace has the account.
	SubjectExists(ctx context.Context, accountID shared.ID) (bool, error)
}

// ReplacedCases is what writing again the cases of a rewound period needs beyond the ordinary case
// store (backup-restore.md §8.5).
type ReplacedCases interface {
	// InsertCase writes a case of any kind as it stood at the end of the archive, with its own
	// identifier, state, moments, deadline, extension and refusal; false when the identifier is
	// taken.
	InsertCase(ctx context.Context, request domain.Request) (bool, error)

	// AdvanceCase moves a held case to the state and fields given, while it still stands in the
	// state held; false when it no longer does.
	AdvanceCase(ctx context.Context, request domain.Request, held domain.Status) (bool, error)

	// SubjectExists answers whether the workspace has the account.
	SubjectExists(ctx context.Context, accountID shared.ID) (bool, error)
}

// Subjects is what an erasure and a restriction reach for: the account behind the case.
//
// Its own port rather than a method on the identity repository, because these two writes are not
// ordinary account maintenance - one stops processing and the other ends a person's presence in a
// workspace, and both are answerable to a legal deadline.
type Subjects interface {
	// SetStatus writes an account's status - RESTRICTED, ANONYMIZED, or back to ACTIVE - and
	// answers false when there is no such account here.
	SetStatus(ctx context.Context, id shared.ID, status string, at time.Time) (bool, error)

	// Tenants answers the workspaces of this installation in which one address is a member.
	//
	// The one cross-tenant question in the system (data-protection.md §4). It takes an address
	// rather than a tenant, and it answers identifiers rather than rows: what follows is one
	// ordinary transaction per tenant, under that tenant's own context.
	Tenants(ctx context.Context, email string) ([]shared.ID, error)
}

// OwnKudos is what a person's own copy of their data reads of the kudos (UC-WRK-29 checks 5 and 6).
//
// Its own port rather than a table of the archive: no workspace archive carries kudos, because an
// administrator reads those, and the person's copy carries the ones about them as a section of its
// own (data-protection.md §4).
type OwnKudos interface {
	// KudosOf hands every kudos the account gave or received to yield - and none between two
	// other people.
	KudosOf(ctx context.Context, accountID shared.ID, yield func(work.Kudos) error) error
}

// AccountStatuses is what a restriction and an erasure's kept account read before they write: the
// status the account starts from.
type AccountStatuses interface {
	// LockStatus answers an account's status and locks its row until the transaction ends, so
	// that what the caller decides on it still holds when it writes; false when there is no such
	// account here.
	LockStatus(ctx context.Context, id shared.ID) (LockedAccount, bool, error)
}

// LockedAccount is what a restriction and an erasure decide on.
type LockedAccount struct {
	Status identity.AccountStatus
	// InvitationOpen is an invitation nobody has accepted yet. An account that holds one and is not
	// INVITED was never accepted, and lifting its restriction gives the invitation back.
	InvitationOpen bool
}

// Restrictions answers whose processing is restricted (Art. 18, data-protection.md §4): the one
// read the rule engine and the AI exclusion share, so that the two cannot disagree about a person.
type Restrictions interface {
	// RestrictedPeople answers every account in the RESTRICTED state, and every account a legal hold
	// still keeps contributions of, whatever its status. An empty list is not an error.
	RestrictedPeople(ctx context.Context) ([]domain.RestrictedPerson, error)
}

// Erasure is every storage location a person's data sits in, as the one thing that has to serve
// them all (data-protection.md §5, risk R-09).
//
// A method per location rather than one `Erase`: the two modes use different subsets of them, what
// each one removed has to be counted for the record, and a location added later is a method added
// here - which the catalogue's own test reconciles against the document. A single procedure would
// be a place to forget one silently, which is exactly how "a clean deletion concept becomes untrue
// over two years" (ADR-0018).
type Erasure interface {
	// Anonymise keeps the row and takes everything of the person's out of it, leaving the marker
	// the audit trail and the item history read as a name.
	Anonymise(ctx context.Context, accountID shared.ID, marker string, at time.Time) (bool, error)

	// Delete removes the account, and the cascades of `0001_init` take the memberships, the
	// credentials, the feeds, the devices, the consents and the notifications with it.
	Delete(ctx context.Context, accountID shared.ID) (bool, error)

	// DiscardPersonalRules removes the person's own rules (scope PERSON), their configuration,
	// with their runs. AutomationsRunningAs counts the workspace's rules alone.
	DiscardPersonalRules(ctx context.Context, accountID shared.ID) (int, error)
	// AutomationsRunningAs counts the automation rules that act as the person.
	//
	// It is asked before a full deletion is attempted, because `automation_rule.run_as` is the one
	// reference to an account the schema declares `ON DELETE RESTRICT`: a rule that acts as
	// somebody must not quietly start acting as nobody. The deletion is refused with that count
	// rather than attempted and failed on a foreign key (PG-2).
	AutomationsRunningAs(ctx context.Context, accountID shared.ID) (int, error)
	// IntegrationsRunningAs counts the switched-on integrations that act as the person, asked
	// before a full deletion for the reason AutomationsRunningAs is.
	IntegrationsRunningAs(ctx context.Context, accountID shared.ID) (IntegrationsAs, error)
	// ReownSwitchedOffIntegrations moves the switched-off connectors and code hooks that run as
	// `from`, and `from`'s retired agents, to `to`; they stay off.
	ReownSwitchedOffIntegrations(ctx context.Context, from, to shared.ID, at time.Time) (IntegrationsAs, error)
	// IntegrationsNaming counts every connector, code hook and agent that still names the account,
	// switched on or off.
	IntegrationsNaming(ctx context.Context, accountID shared.ID) (IntegrationsAs, error)

	// RevokeCredentials removes every token, calendar feed and sync device of the person, and ends
	// an invitation nobody accepted at the given moment. Called in both modes and for a kept
	// account: an anonymised account keeps its row and must not keep a credential that still works.
	RevokeCredentials(ctx context.Context, accountID shared.ID, at time.Time) (int, error)
	// EndSignIn removes the connections that act for the person on another server - file store
	// connections, pending file store and calendar authorisations - in every erasure. Where the
	// account ends it also removes every other way in: the second factor, the recovery codes, the
	// earlier passwords, the provider links and the passkeys, and revokes the open sessions and the
	// app grants at the given moment (data-protection.md §4.1).
	EndSignIn(ctx context.Context, accountID shared.ID, accountEnds bool, at time.Time) (SignInEnded, error)

	// DiscardNotifications removes what was sent to them and what was about to be.
	DiscardNotifications(ctx context.Context, accountID shared.ID) (int, error)

	// DiscardAiDrafts removes what AI drafted for the person alone - a rule drafted from their
	// sentence, a suggestion about their own account - and the words they asked with that a job
	// still holds.
	DiscardAiDrafts(ctx context.Context, accountID shared.ID) (int, error)

	// DiscardKudos removes the kudos the person gave and received: an acknowledgement between two
	// people, about both, and evidence of nothing (UC-WRK-29 check 5).
	DiscardKudos(ctx context.Context, accountID shared.ID) (int, error)

	// DiscardArrangements removes what stands in the person's name alone - which posts they saw,
	// confirmed and reacted to among it: the digests mailed to
	// them, the dashboards only they see and the approval delegations by and to them.
	DiscardArrangements(ctx context.Context, accountID shared.ID) (int, error)

	// PseudonymiseTime keeps the person's time - records, weeks, capacities, absences and their own
	// cost rate - so that the sums accounting reads stay (accepted.md B), and removes the words: the
	// notes on their records and a rejection's reason on their weeks. Their running timer goes. It
	// reports what it cleared and removed.
	PseudonymiseTime(ctx context.Context, accountID shared.ID) (int, error)

	// CountIntake answers how much of the intake carries the person's address or names them as
	// its submitter.
	CountIntake(ctx context.Context, accountID shared.ID) (int, error)

	// DiscardIntake removes what the person sent in by mail, matched by their address, which is
	// all an inbound message carries, and what they captured, matched by the account that
	// submitted it, and the mail intake's receipts of the address. Only `FULL_DELETE` calls it.
	DiscardIntake(ctx context.Context, accountID shared.ID) (int, error)

	// ReleaseIntake is the same in the mode that keeps the workspace's content: the text stays and
	// stops being anybody's; the receipts of the address go all the same.
	ReleaseIntake(ctx context.Context, accountID shared.ID) (int, error)

	// OrphanedMedia answers the media the person uploaded that nothing points at any more, with
	// the key their bytes live under. A file anything kept names - an entry, a kept intake entry,
	// a colleague's version, a board, a picture - is the workspace's content and is not here.
	OrphanedMedia(ctx context.Context, accountID shared.ID) ([]Medium, error)

	// MarkMedia asks again, once any placement holding one of the media has committed, and marks
	// for deletion those nothing holds; it answers them. A marked file is claimed by no placement,
	// so the decision stands while its bytes go. The others stay live, bytes and all.
	MarkMedia(ctx context.Context, media []Medium, at time.Time) ([]Medium, error)

	// Unnamed locks one medium and answers whether it is still marked and nothing names it: a
	// pass may have revived it since MarkMedia. Asked before its bytes go.
	Unnamed(ctx context.Context, mediaID shared.ID) (bool, error)

	// DiscardMedium removes one medium's row if it is still marked and nothing names it, under its
	// lock, and answers whether it went. The bytes are removed by the caller, outside the
	// transaction, because a bucket is an external dependency (observability-reliability.md §8).
	DiscardMedium(ctx context.Context, mediaID shared.ID) (bool, error)

	// Contributions answers the person's rows that sit on an entry - their comments, the entries
	// assigned to them, the entries they created - each with where its entry is, which is what a
	// legal hold is judged against.
	Contributions(ctx context.Context, accountID shared.ID) ([]Contribution, error)

	// DeleteComments removes the person's comments named, and no others.
	DeleteComments(ctx context.Context, accountID shared.ID, ids []shared.ID) (int, error)

	// DeleteWritings removes what the person wrote outside entries, of one kind (a page or board
	// comment, a check-in, a portfolio update, a page draft), named and no others. It answers the
	// identifiers removed, which owe a journal entry and a tombstone, and how many were blanked
	// instead: a page or board comment others replied to loses its words and its author and stays
	// as a removed comment, because removing it would take the replies with it.
	DeleteWritings(ctx context.Context, accountID shared.ID, kind ContributionKind, ids []shared.ID, at time.Time) ([]shared.ID, int, error)

	// ReleaseAssignmentsOn hands the entries named back to nobody, where they are assigned to the
	// person.
	ReleaseAssignmentsOn(ctx context.Context, accountID shared.ID, itemIDs []shared.ID, at time.Time) (int, error)
}

// ContributionKind is what a contribution row is.
type ContributionKind string

const (
	ContributedComment    ContributionKind = "COMMENT"
	ContributedAssignment ContributionKind = "ASSIGNMENT"
	ContributedEntry      ContributionKind = "ENTRY"

	ContributedPageComment     ContributionKind = "PAGE_COMMENT"
	ContributedBoardComment    ContributionKind = "WHITEBOARD_COMMENT"
	ContributedCheckIn         ContributionKind = "GOAL_CHECK_IN"
	ContributedPortfolioUpdate ContributionKind = "PORTFOLIO_UPDATE"
	ContributedPageDraft       ContributionKind = "PAGE_DRAFT"
	ContributedPostReply       ContributionKind = "POST_REPLY"
)

// Contribution is one row of the person's on an entry, and where that entry is.
type Contribution struct {
	Kind ContributionKind
	// ID is the comment's identifier, or the entry's for an assignment and an entry.
	ID           shared.ID
	ItemID       shared.ID
	Path         string
	CollectionID shared.ID
	HubID        shared.ID
	// ItemCreatedBy is who created the entry, which a hold on another person is judged against.
	ItemCreatedBy shared.ID
}

// Medium is one uploaded file: the row and the key its bytes live under.
type Medium struct {
	ID         shared.ID
	StorageKey string
}

// Pseudonyms is the substitution the audit trail reads at the boundary (audit.md §6).
//
// The trail is exempt from erasure and cannot be edited in place - the grants, the trigger and the
// hash chain all refuse it - so what an erasure leaves is a mapping from an actor to a label with
// no meaning outside the workspace.
type Pseudonyms interface {
	// Assign maps one actor to one pseudonym. Idempotent: an erasure that is retried records the
	// same pseudonym rather than a second one.
	//
	// Not `Record`, which is what a consent is written with: one adapter serves both ports, and
	// two methods of one name on one type is a collision rather than a symmetry.
	Assign(ctx context.Context, actorID shared.ID, pseudonym, reason string, at time.Time) error

	// For answers the pseudonyms of the actors named, and nothing for the actors that have none.
	For(ctx context.Context, actorIDs []shared.ID) (map[shared.ID]string, error)
}

// IntakeLine is an entry's notes, a comment or a page whose first line may be the mail intake's
// "From:" line for a requester; WrittenBy is the account that filed it on their behalf. A page's
// Text is the first of its body, its draft and its versions, newest first, that may hold the line;
// ID and ItemID are then the page's.
type IntakeLine struct {
	Comment   bool
	Page      bool
	ID        shared.ID
	ItemID    shared.ID
	WrittenBy shared.ID
	Text      string
}

// IntakeCursor is where a page of intake lines ends: comments come before entries and entries
// before pages, each by id. The zero cursor is before the first line.
type IntakeCursor struct {
	Started bool
	Comment bool
	Page    bool
	ID      shared.ID
}

// After is the cursor just past the line.
func (l IntakeLine) After() IntakeCursor {
	return IntakeCursor{Started: true, Comment: l.Comment, Page: l.Page, ID: l.ID}
}

// IntakePageTexts are the texts of one page an intake line may stand in: the body, the draft's
// body where a draft holds one, and the versions whose body opens with the intake's prefix.
type IntakePageTexts struct {
	Body     string
	Draft    *string
	Versions map[int]string
}

// IntakePages reads and rewrites a page's texts for the removal of an intake line (sixth answers
// 11): written directly, since a version is history no use case edits.
type IntakePages interface {
	// PageTexts answers the page's texts, locked for the transaction; found false for no page.
	PageTexts(ctx context.Context, pageID shared.ID) (IntakePageTexts, bool, error)
	// WritePageTexts writes the texts back: the body as the page's next version, the draft where
	// one is given, and each version given by its number.
	WritePageTexts(ctx context.Context, pageID shared.ID, texts IntakePageTexts) error
}

// IntakeLines finds the intake's lines naming a requester's address (third answers 2).
type IntakeLines interface {
	// IntakeLinesFrom answers a page of at most limit live entries and comments whose first line
	// names one of the addresses, in key order after the cursor (the zero cursor starts at the
	// first); the caller judges the exact line.
	IntakeLinesFrom(ctx context.Context, addresses []string, after IntakeCursor, limit int) ([]IntakeLine, error)
	// ExpiredAddresses answers a page of the addresses of requesters past the cutoff, oldest
	// first, past the first skip of them.
	ExpiredAddresses(ctx context.Context, cutoff time.Time, skip, batch int) ([]string, error)
}

// MailReceipt is one line of the mail intake's log of an address: when a mail from it arrived,
// its subject, and what the intake made of it.
type MailReceipt struct {
	ID         shared.ID
	MessageID  string
	ReceivedAt time.Time
	Sender     string
	Subject    string
	Outcome    string
	Reason     string
	// ItemID and EntryID are the entry or jumble entry the mail became, zero when none.
	ItemID  shared.ID
	EntryID shared.ID
	Door    string
}

// RatingLink is a resolution mail's rating link sent to an address, without its token.
type RatingLink struct {
	ItemID    shared.ID
	CreatedAt time.Time
	ExpiresAt time.Time
	// UsedAt is when it was answered, nil while it was not.
	UsedAt *time.Time
}

// AddressMail is what a person's own copy reads of the mail an address sent and was sent, which no
// workspace archive carries: the intake's log and the rating links (data-protection.md §4.1).
type AddressMail interface {
	// MailReceiptsFrom answers the intake's log of mails whose sender is the address.
	MailReceiptsFrom(ctx context.Context, address string) ([]MailReceipt, error)
	// RatingLinksTo answers the rating links mailed to the requester of the address.
	RatingLinksTo(ctx context.Context, address string) ([]RatingLink, error)
}

// IntegrationsAs is how many of each integration act as one account: the inventory connectors and
// forge hooks switched on with it as run_as, and the agents it owns that are not retired.
type IntegrationsAs struct {
	Connectors int
	Hooks      int
	Agents     int
}

// Any reports whether one of them acts as the account.
func (i IntegrationsAs) Any() bool { return i.Connectors+i.Hooks+i.Agents > 0 }

// SignInEnded is what EndSignIn removed or revoked, by kind. Connections counts the file store
// connections with the pending file store and calendar authorisations.
type SignInEnded struct {
	SecondFactors int
	RecoveryCodes int
	Passwords     int
	ProviderLinks int
	Sessions      int
	AppGrants     int
	Passkeys      int
	Connections   int
}
