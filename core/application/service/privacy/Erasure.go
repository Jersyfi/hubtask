// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package privacy

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	lifecyclerepo "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	repository "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	lifecycle "github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// The erasure (Art. 17, QS-19). Risk R-09 - overlooked derived data - is what the shape of this
// file is about: every storage location in the data catalogue is served by a named step, the steps
// are counted, and what could not be served is a failure rather than a silence.

const (
	// ErasedAction is the entry the erasure leaves in the trail it is exempt from.
	ErasedAction audit.Action = "dsr.erased"

	// FormerUser is the marker an anonymised account carries where a name was.
	//
	// A marker rather than an empty string, because the audit trail and the item history both
	// carry a denormalised label: a workspace reading "  " where somebody used to be is worse than
	// one reading "former user", and the label is what makes an entry still legible (audit.md §2).
	FormerUser = "former user"

	// pseudonymPrefix is what the audit trail answers instead of the erased actor's name. It says
	// nothing about the person and stays the same for all their entries, which is what lets an
	// auditor tell one actor's entries from another's without knowing who either was.
	pseudonymPrefix = "former-user-"
)

// Eraser carries out an erasure that has been decided.
//
// The application layer's half of the `privacy.request` job for an erasure case: the worker owns
// the queue and the retries, and what an erasure *is* - which storage locations, in which order,
// with what recorded - lives here.
type Eraser struct {
	Requests   repository.Requests
	Erasure    repository.Erasure
	Pseudonyms repository.Pseudonyms
	// Holds are the legal holds in force; one wins over the erasure as far as it reaches
	// (data-protection.md §4.1). Read in the erasure's own transaction, under the shared hold lock,
	// so a hold placed meanwhile either waits for the erasure or is read by it.
	Holds lifecyclerepo.LegalHolds
	// Kept records what each hold kept, in the same transaction.
	Kept repository.Kept
	// Subjects restricts an account a hold keeps (Art. 18).
	Subjects repository.Subjects
	// Statuses reads, with the row locked, whether the kept account may carry the restriction.
	Statuses repository.AccountStatuses
	// Removals writes the journal entry and the tombstone every removal owes, through the one
	// engine every removal in this system goes through (ADR-0020 §6). A comment removed without
	// them would come back from a restore, or be recreated by a device that was offline.
	Removals   lifecyclerepo.Removals
	Objects    storage.ObjectStore
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// TombstoneWindow is how long a removal's marker has to outlive it: the maximum offline
	// window, after which a device has to resynchronise from scratch anyway.
	TombstoneWindow time.Duration
	// Embeddings forgets, in the erasure's transaction, the vectors of a person a hold keeps
	// something of: what is kept is restricted, out of AI (data-protection.md §4.1). Optional.
	Embeddings RestrictedForgetter
	// LastMember trashes a private hub the erased person was the last member of (ADR-0073 §5).
	// Optional: wired without it, the retention pass finds the hub instead.
	LastMember LastMember
	// Owners holds the erasure to the last-owner rule (domain-model.md §3.2): a person who is the
	// workspace's only owner is not erased until somebody else is one. Nil skips the question.
	Owners identityrepo.Owners
	// Addresses erases what the workspace holds of an address nobody here has an account for: the
	// requester record, the mail receipts and the jumble entries it sent (accepted.md B). Nil
	// erases nothing for such a case, as before.
	Addresses AddressErasure
	// IntakeLines removes the intake's "From:" line naming the address from the entries and
	// comments filed on the requester's behalf (third answers 2). Zero removes none.
	IntakeLines StripIntakeLines
}

// AddressErasure is the requester record's and the intake's half of an erasure by address.
type AddressErasure interface {
	CountAddress(ctx context.Context, address string) (int, error)
	EraseAddress(ctx context.Context, address string, full bool) (int, error)
}

// LastMember is the work context's answer to a person leaving: which private hubs they are a member
// of, asked before their memberships go, and the trash for those nobody is left in, in the
// erasure's transaction.
type LastMember interface {
	HeldBy(ctx context.Context, accountID shared.ID) ([]shared.ID, error)
	AfterMemberLeft(ctx context.Context, tenantID shared.ID, named []shared.ID) (int, error)
}

// Erased is what one erasure did, location by location. It is what the audit entry carries and
// what an operator reads afterwards: "the person is gone" is not a statement anybody can check,
// and a count per location is.
type Erased struct {
	Mode domain.ErasureMode
	// Credentials are the tokens, feeds, devices and passkeys, and an invitation ended.
	Credentials int
	// SecondFactors to AppGrants are the ways in the sign-in step ended where the account ends;
	// Connections are the file stores and pending authorisations it ends in every erasure.
	SecondFactors int
	RecoveryCodes int
	Passwords     int
	ProviderLinks int
	Sessions      int
	AppGrants     int
	Connections   int
	Notifications int
	// AiDrafts are what AI drafted for the person alone and the words they asked with.
	AiDrafts int
	// Kudos are the acknowledgements the person gave and received.
	Kudos int
	// Arrangements are the digests, private dashboards and approval delegations in the person's name.
	Arrangements int
	// Time is what the person's time lost of its words, and their running timer; the records,
	// weeks, capacities, absences and their own cost rate are kept for the sums (accepted.md B).
	Time        int
	Assignments int
	Comments    int
	// Writings are what the person wrote outside entries - page and board comments, check-ins,
	// portfolio updates, page drafts - removed in a full deletion, or blanked where others replied.
	Writings int
	// Intake is what the person sent in by mail or captured into the jumble: removed in a full
	// deletion, and stripped of the address and the account in the mode that keeps the workspace's
	// content.
	Intake int
	// Media are the files marked for removal; their bytes go after the transaction, and one the
	// store will not release is left to the media reconciliation.
	Media int
	// AccountRemoved, AccountAnonymised and AccountKept are the three ends, and at most one of them
	// is true - none for a case about an address nobody here holds.
	AccountRemoved    bool
	AccountAnonymised bool
	AccountKept       bool
	// Kept is what each legal hold kept, empty when none kept anything.
	Kept []domain.Kept
	// Reowned is the switched-off integrations moved to ReownedTo, another owner of the workspace.
	Reowned   repository.IntegrationsAs
	ReownedTo shared.ID
}

// integrationsBlock is the refusal while integrations still act as, or name, the person.
func integrationsBlock(acting repository.IntegrationsAs) error {
	return shared.ErrConflict.
		WithDetail(domain.CodeErasureBlockedByIntegration).
		WithParams(map[string]string{
			"connectors": strconv.Itoa(acting.Connectors), "hooks": strconv.Itoa(acting.Hooks),
			"agents": strconv.Itoa(acting.Agents),
		})
}

// errCaseMovedOn is an erasure whose case was no longer in progress once its lock was granted.
var errCaseMovedOn = errors.New("privacy: the case moved on before the erasure held it")

// Erase carries out the case's erasure, as far as no legal hold keeps it.
//
// The order is the one the data catalogue's deletion paths imply, and it is deliberate: the case is
// locked and the holds are read first, so that what is kept is decided once and under the lock a
// hold placed meanwhile waits for; the credentials go next, so that nothing can act as the person
// half way through; the derived records next; the person's own content after that, with its journal
// entries and tombstones; the bytes outside the transaction, because a bucket is an external
// dependency (observability-reliability.md §8); and the account row last, because everything above
// names it. What each hold kept is recorded in the same transaction that decided it.
func (e Eraser) Erase(
	ctx context.Context, actor appshared.ActorContext, request domain.Request,
) (Erased, error) {
	return e.erase(ctx, actor, request, ErasedAction, nil)
}

// EraseAndSettle erases as Erase does and runs settle at the end of the erasure's own transaction,
// still under the case's lock: the job completes the case there, so a second job that waited at
// the lock finds it completed and erases nothing.
func (e Eraser) EraseAndSettle(
	ctx context.Context, actor appshared.ActorContext, request domain.Request,
	settle func(context.Context, Erased) error,
) (Erased, error) {
	return e.erase(ctx, actor, request, ErasedAction, settle)
}

// erase is the erasure; settle, where given, runs last inside its transaction.
func (e Eraser) erase(
	ctx context.Context, actor appshared.ActorContext, request domain.Request, action audit.Action,
	settle func(context.Context, Erased) error, extra ...audit.Change,
) (Erased, error) {
	if request.SubjectAccountID.IsZero() {
		if address := strings.ToLower(strings.TrimSpace(request.SubjectEmail)); address != "" && e.Addresses != nil {
			return e.eraseAddress(ctx, actor, request, address, action, settle, extra...)
		}
		// A case about an address nobody here holds. There is nothing in this workspace to erase,
		// and saying so is the honest answer rather than an error: the person asked, and the
		// answer is that this workspace holds nothing of theirs.
		return Erased{Mode: request.ErasureMode}, nil
	}
	if !request.ErasureMode.Valid() {
		return Erased{}, shared.ErrConflict.WithDetail(domain.CodeErasureModeRequired)
	}

	subject := request.SubjectAccountID
	now := e.Clock.Now()
	erased := Erased{Mode: request.ErasureMode}
	var orphaned []repository.Medium

	err := e.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		plan, err := e.plan(ctx, request, action == ErasedAction)
		if err != nil {
			return err
		}
		erased.Kept = plan.Kept

		if request.ErasureMode == domain.ModeFullDelete {
			// What the workspace would be left with. `automation_rule.run_as` is `ON DELETE
			// RESTRICT`, so without this the deletion reaches the database and comes back as a
			// foreign key violation - a dependency error, in a case with a statutory deadline,
			// saying nothing about what to do (PG-2 found exactly that). Refusing with the count is
			// the answer somebody can act on: the rules are re-pointed at another account or
			// removed, and the case is carried out afterwards. Asked of every full deletion, held or
			// not (check 5): a kept account is deleted by the remainder later.
			//
			// Deleting the rules here instead would be this system destroying the workspace's
			// automation because one person left, which is not a decision an erasure takes alone.
			running, err := e.Erasure.AutomationsRunningAs(ctx, subject)
			if err != nil {
				return err
			}
			if running > 0 {
				return shared.ErrConflict.
					WithDetail(domain.CodeErasureBlockedByRule).
					WithParams(map[string]string{"rules": strconv.Itoa(running)})
			}
			// The integrations that act as the person, for the same reason: none of them has a
			// foreign key to fail on, so without this the deletion succeeds and each one fails on
			// every run afterwards - a forge hook answering its forge as if it did not exist.
			acting, err := e.Erasure.IntegrationsRunningAs(ctx, subject)
			if err != nil {
				return err
			}
			if acting.Any() {
				return integrationsBlock(acting)
			}
			// The switched-off ones move to another owner of the workspace and stay off: deleting
			// them is not the erasure's decision, and left pointing at nobody the foreign keys
			// refuse the deletion (data-protection.md §4).
			if next, found, err := otherOwner(ctx, e.Owners, subject); err != nil {
				return err
			} else if found {
				if erased.Reowned, err = e.Erasure.ReownSwitchedOffIntegrations(ctx, subject, next, now); err != nil {
					return err
				}
				if erased.Reowned.Any() {
					erased.ReownedTo = next
				}
			}
			left, err := e.Erasure.IntegrationsNaming(ctx, subject)
			if err != nil {
				return err
			}
			if left.Any() {
				return integrationsBlock(left)
			}
		}

		// The last-owner rule, asked of every erasure that ends the account - removed or anonymised.
		// A kept account is still the person's and still an owner; the remainder that erases it
		// later asks again. Refused with the code an operator can act on, like a running rule:
		// somebody else is made Owner, and the case is carried out afterwards. A re-application
		// after a recovery is not asked: that erasure was carried out already, and refusing it
		// would let the rewind bring the person back.
		if plan.Account != domain.AccountKept && action != ErasureReappliedAction {
			if err := keepsAnOwner(ctx, e.Owners, subject); err != nil {
				return err
			}
		}

		// Credentials and notifications go whatever is kept: they are no evidence, and no hold in
		// this system reaches them (data-protection.md §4.1). An invitation nobody accepted ends.
		credentials, err := e.Erasure.RevokeCredentials(ctx, subject, now)
		if err != nil {
			return err
		}
		// The connections to other servers go in every erasure, for the same reason. A kept
		// account keeps its other ways in, its password and passkeys, so the person still signs
		// in (UC-PRV-03 check 13); an account that ends loses them all.
		ended, err := e.Erasure.EndSignIn(ctx, subject, plan.Account != domain.AccountKept, now)
		if err != nil {
			return err
		}
		erased.Credentials = credentials + ended.Passkeys
		erased.SecondFactors, erased.RecoveryCodes, erased.Passwords = ended.SecondFactors, ended.RecoveryCodes, ended.Passwords
		erased.ProviderLinks, erased.Sessions, erased.AppGrants = ended.ProviderLinks, ended.Sessions, ended.AppGrants
		erased.Connections = ended.Connections

		// The person's own rules are their configuration, like an AI draft for them alone: they go
		// whatever is kept. The count above is of the workspace's rules only.
		if _, err := e.Erasure.DiscardPersonalRules(ctx, subject); err != nil {
			return err
		}

		notifications, err := e.Erasure.DiscardNotifications(ctx, subject)
		if err != nil {
			return err
		}
		erased.Notifications = notifications

		// A draft AI made for the person alone is their own configuration in the making: no
		// evidence, and nothing a hold reaches - it goes with their credentials, whatever is kept.
		drafts, err := e.Erasure.DiscardAiDrafts(ctx, subject)
		if err != nil {
			return err
		}
		erased.AiDrafts = drafts

		// Kudos are no evidence either, and they name the person on one side or the other.
		kudos, err := e.Erasure.DiscardKudos(ctx, subject)
		if err != nil {
			return err
		}
		erased.Kudos = kudos

		arrangements, err := e.Erasure.DiscardArrangements(ctx, subject)
		if err != nil {
			return err
		}
		erased.Arrangements = arrangements

		// Time is kept, both modes: what accounting sums stays, under the account's identifier,
		// which is the pseudonym once the account is anonymised or gone; only the words go.
		times, err := e.Erasure.PseudonymiseTime(ctx, subject)
		if err != nil {
			return err
		}
		erased.Time = times

		assignments, err := e.Erasure.ReleaseAssignmentsOn(ctx, subject, plan.ReleaseOn, now)
		if err != nil {
			return err
		}
		erased.Assignments = assignments

		if !plan.KeepIntake {
			intake, err := e.intake(ctx, subject, request.ErasureMode)
			if err != nil {
				return err
			}
			erased.Intake = intake
		}

		removed, err := e.removeComments(ctx, subject, plan.DeleteComments, now)
		if err != nil {
			return err
		}
		erased.Comments = removed

		writings, err := e.removeWritings(ctx, subject, plan.DeleteWritings, now)
		if err != nil {
			return err
		}
		erased.Writings = writings

		orphaned, err = e.Erasure.OrphanedMedia(ctx, subject)
		if err != nil {
			return err
		}

		// Asked before the account goes: a deletion takes its memberships with it by cascade, and
		// afterwards nothing says which hubs they were on.
		var held []shared.ID
		if e.LastMember != nil {
			if held, err = e.LastMember.HeldBy(ctx, subject); err != nil {
				return err
			}
		}
		if err := e.finishAccount(ctx, subject, plan.Account, now, &erased); err != nil {
			return err
		}
		// Decided again and marked before the bytes go, the person's picture cleared by now: a
		// file placed since OrphanedMedia stays, and a marked one is claimed by nothing.
		if orphaned, err = e.Erasure.MarkMedia(ctx, orphaned, now); err != nil {
			return err
		}
		if e.LastMember != nil && (erased.AccountAnonymised || erased.AccountRemoved) {
			if _, err := e.LastMember.AfterMemberLeft(ctx, actor.TenantID, held); err != nil {
				return err
			}
		}
		if len(plan.Kept) > 0 {
			if err := forgetRestricted(ctx, e.Embeddings, subject); err != nil {
				return err
			}
		}
		if err := e.Kept.RecordKept(ctx, request.ID, plan.Kept, now); err != nil {
			return err
		}
		// The entry before the case is settled, in the same transaction: a case completed without
		// its entry would never get it (UC-PRV-03 check 7). The files are counted as marked; their
		// bytes go after the commit.
		erased.Media = len(orphaned)
		if err := e.record(ctx, actor, request, erased, action, now, extra...); err != nil {
			return err
		}
		if settle == nil {
			return nil
		}
		return settle(ctx, erased)
	})
	if err != nil {
		return Erased{}, err
	}

	// The bytes, outside every transaction. A medium whose row is gone and whose bytes are not is
	// a file nothing in this system knows about; the other order would be a row pointing at
	// nothing, which the reconciliation would then hunt for ever.
	e.discardBytes(ctx, actor, orphaned, now)
	return erased, nil
}

// plan locks the case, reads the holds and the person's rows on entries, and decides what goes.
// The job's erasure (inProgress) then reads the case under the lock: a second job of the case
// waits there for the first, and finds it completed or moved by an owner meanwhile.
func (e Eraser) plan(ctx context.Context, request domain.Request, inProgress bool) (domain.Plan, error) {
	if err := e.lock(ctx, request, inProgress); err != nil {
		return domain.Plan{}, err
	}
	return e.decide(ctx, request.SubjectAccountID, request.ErasureMode)
}

// lock takes the case's lock and, for the job's erasure (inProgress), reads the case under it.
func (e Eraser) lock(ctx context.Context, request domain.Request, inProgress bool) error {
	found, err := e.Requests.Lock(ctx, request.ID)
	if err != nil {
		return err
	}
	if !found {
		return shared.ErrNotFound.WithDetail(domain.CodeRequestNotFound)
	}
	if !inProgress {
		return nil
	}
	held, err := e.Requests.Find(ctx, request.ID)
	if err != nil && !errors.Is(err, shared.ErrNotFound) {
		return err
	}
	if err == nil && held.Status != domain.StatusInProgress {
		return errCaseMovedOn
	}
	return nil
}

// decide is the reading half of the plan, which the preview shares.
func (e Eraser) decide(
	ctx context.Context, subject shared.ID, mode domain.ErasureMode,
) (domain.Plan, error) {
	holds, err := e.Holds.Active(ctx)
	if err != nil {
		return domain.Plan{}, err
	}
	contributions, err := e.Erasure.Contributions(ctx, subject)
	if err != nil {
		return domain.Plan{}, err
	}
	rows := make([]domain.Row, 0, len(contributions))
	for _, contribution := range contributions {
		rows = append(rows, domain.Row{
			Kind: domain.RowKind(contribution.Kind), ID: contribution.ID, ItemID: contribution.ItemID,
			Path: contribution.Path, CollectionID: contribution.CollectionID,
			HubID: contribution.HubID, ItemCreatedBy: contribution.ItemCreatedBy,
		})
	}
	intake := 0
	if _, held := holds.OnTenant(); held {
		if intake, err = e.Erasure.CountIntake(ctx, subject); err != nil {
			return domain.Plan{}, err
		}
	}
	return domain.PlanErasure(domain.PlanInput{
		Subject: subject, Mode: mode, Holds: holds, Rows: rows, Intake: intake,
	}), nil
}

// intake serves the one location that knows the person by address as well as by account.
//
// The catalogue's path for `jumble_entry` is `RETENTION`, 90 days. That is right for a message
// nobody ever converted; it is not an answer to an erasure, and PG-2 is what made the difference
// visible - the address and the text were still there after everything else had gone.
func (e Eraser) intake(
	ctx context.Context, subject shared.ID, mode domain.ErasureMode,
) (int, error) {
	if mode == domain.ModeFullDelete {
		return e.Erasure.DiscardIntake(ctx, subject)
	}
	return e.Erasure.ReleaseIntake(ctx, subject)
}

// removeComments takes the comments the plan names, each with the journal entry and the tombstone
// it owes.
func (e Eraser) removeComments(
	ctx context.Context, subject shared.ID, ids []shared.ID, now time.Time,
) (int, error) {
	if len(ids) == 0 {
		return 0, nil
	}

	removals := make([]lifecycle.Removal, 0, len(ids))
	for _, id := range ids {
		removals = append(removals, lifecycle.Removal{
			Entity: "comment", EntityID: id, Reason: lifecycle.DeletedByErasure,
		})
	}
	if err := e.Removals.Record(ctx, removals, now, now.Add(e.TombstoneWindow)); err != nil {
		return 0, err
	}
	return e.Erasure.DeleteComments(ctx, subject, ids)
}

// writingTables are the tables of what a person writes outside entries, in the words the journal
// and the tombstone use, in the order they are removed.
var writingTables = []struct {
	kind  domain.RowKind
	table string
}{
	{domain.RowPageComment, "page_comment"},
	{domain.RowBoardComment, "whiteboard_comment"},
	{domain.RowCheckIn, "goal_check_in"},
	{domain.RowPortfolioUpdate, "portfolio_update"},
	{domain.RowPageDraft, "page_draft"},
	{domain.RowPostReply, "post_reply"},
}

// removeWritings takes what the person wrote outside entries that the plan names, each removed row
// with the journal entry and the tombstone it owes, so a restore does not bring it back. A blanked
// comment keeps its row; a restore brings its words back, and the recovered case's re-application
// blanks them again.
func (e Eraser) removeWritings(
	ctx context.Context, subject shared.ID, writings map[domain.RowKind][]shared.ID, now time.Time,
) (int, error) {
	total := 0
	for _, of := range writingTables {
		ids := writings[of.kind]
		if len(ids) == 0 {
			continue
		}
		gone, blanked, err := e.Erasure.DeleteWritings(
			ctx, subject, repository.ContributionKind(of.kind), ids, now)
		if err != nil {
			return 0, err
		}
		if len(gone) > 0 {
			removals := make([]lifecycle.Removal, 0, len(gone))
			for _, id := range gone {
				removals = append(removals, lifecycle.Removal{
					Entity: of.table, EntityID: id, Reason: lifecycle.DeletedByErasure,
				})
			}
			if err := e.Removals.Record(ctx, removals, now, now.Add(e.TombstoneWindow)); err != nil {
				return 0, err
			}
		}
		total += len(gone) + blanked
	}
	return total, nil
}

// finishAccount is the last step: the row goes, stays and loses everything of the person's, or -
// under a hold on the person or the workspace - stays as it is and is restricted.
func (e Eraser) finishAccount(
	ctx context.Context, subject shared.ID, fate domain.AccountFate, now time.Time, erased *Erased,
) error {
	if fate == domain.AccountKept {
		// Restricted rather than erased (Art. 18): stored and out of automatic processing; an active
		// person still signs in. No pseudonym yet - the trail names the person while the account does.
		account, found, err := e.Statuses.LockStatus(ctx, subject)
		if err != nil || !found {
			return err
		}
		// An invited or disabled account keeps its status, which RESTRICTED would turn into one
		// that may act; the kept record restricts its processing instead (data-protection.md §4.1).
		if account.Status.RestrictionApplies() {
			if _, err := e.Subjects.SetStatus(ctx, subject, string(identity.AccountRestricted), now); err != nil {
				return err
			}
		}
		erased.AccountKept = true
		return nil
	}

	// The trail is exempt from erasure and cannot be edited in place, so what happens to it is a
	// substitution at the boundary (audit.md §6). The mapping is written here, in the same
	// transaction as the erasure, because a mapping written afterwards is a window in which the
	// trail still answers a name.
	if err := e.Pseudonyms.Assign(
		ctx, subject, pseudonymFor(subject), string(lifecycle.DeletedByErasure), now,
	); err != nil {
		return err
	}

	if fate == domain.AccountAnonymised {
		anonymised, err := e.Erasure.Anonymise(ctx, subject, FormerUser, now)
		if err != nil {
			return err
		}
		erased.AccountAnonymised = anonymised
		return nil
	}

	// A full deletion owes the same two records every removal owes: without them a restore brings
	// the person back, or a device that was offline pushes a change for an account this
	// installation decided was gone.
	if err := e.Removals.Record(ctx, []lifecycle.Removal{{
		Entity: "account", EntityID: subject, Reason: lifecycle.DeletedByErasure,
	}}, now, now.Add(e.TombstoneWindow)); err != nil {
		return err
	}

	removed, err := e.Erasure.Delete(ctx, subject)
	if err != nil {
		return err
	}
	erased.AccountRemoved = removed
	return nil
}

// discardBytes removes what the object store holds, and counts what actually went.
//
// Only media MarkMedia marked arrive here, and each is asked again under its lock before its bytes
// go and before its row goes: a pass may have revived it since (data-protection.md §5). One the
// store will not release keeps its marked row and is left to the media reconciliation, which is
// the job that exists for exactly this. Failing the whole erasure over one file would leave the
// erasure half done and the case still open.
func (e Eraser) discardBytes(
	ctx context.Context, actor appshared.ActorContext, media []repository.Medium, now time.Time,
) {
	for _, medium := range media {
		var unnamed bool
		err := e.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			unnamed, err = e.Erasure.Unnamed(ctx, medium.ID)
			return err
		})
		if err != nil {
			slog.WarnContext(ctx, "an erased medium could not be asked about",
				slog.String("media_id", medium.ID.String()),
				slog.String("error", shared.AsError(err).Code))
			continue
		}
		if !unnamed {
			continue
		}
		if e.Objects != nil {
			if err := e.Objects.Delete(ctx, medium.StorageKey); err != nil {
				slog.WarnContext(ctx, "an erased medium's bytes could not be removed",
					slog.String("media_id", medium.ID.String()),
					slog.String("error", shared.AsError(err).Code))
				continue
			}
		}

		// A crash here leaves a marked row without bytes. No claim reaches a marked row, and the
		// pass takes it once its grace ends; a key that is gone deletes successfully at the store.
		err = e.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			removed, err := e.Erasure.DiscardMedium(ctx, medium.ID)
			if err != nil || !removed {
				return err
			}
			return e.Removals.Record(ctx, []lifecycle.Removal{{
				Entity: "media_object", EntityID: medium.ID, Reason: lifecycle.DeletedByErasure,
			}}, now, now.Add(e.TombstoneWindow))
		})
		if err != nil {
			slog.WarnContext(ctx, "an erased medium's row could not be removed",
				slog.String("media_id", medium.ID.String()),
				slog.String("error", shared.AsError(err).Code))
		}
	}
}

// record writes the entry the erasure owes, inside the erasure's transaction.
func (e Eraser) record(
	ctx context.Context, actor appshared.ActorContext, request domain.Request,
	erased Erased, action audit.Action, now time.Time, extra ...audit.Change,
) error {
	changes := []audit.Change{
		{Field: "mode", Classification: audit.Open, To: string(erased.Mode)},
		{Field: "credentials", Classification: audit.Open, To: erased.Credentials},
		{Field: "second_factors", Classification: audit.Open, To: erased.SecondFactors},
		{Field: "recovery_codes", Classification: audit.Open, To: erased.RecoveryCodes},
		{Field: "passwords", Classification: audit.Open, To: erased.Passwords},
		{Field: "provider_links", Classification: audit.Open, To: erased.ProviderLinks},
		{Field: "sessions", Classification: audit.Open, To: erased.Sessions},
		{Field: "app_grants", Classification: audit.Open, To: erased.AppGrants},
		{Field: "connections", Classification: audit.Open, To: erased.Connections},
		{Field: "notifications", Classification: audit.Open, To: erased.Notifications},
		{Field: "ai_drafts", Classification: audit.Open, To: erased.AiDrafts},
		{Field: "kudos", Classification: audit.Open, To: erased.Kudos},
		{Field: "arrangements", Classification: audit.Open, To: erased.Arrangements},
		{Field: "time", Classification: audit.Open, To: erased.Time},
		{Field: "assignments", Classification: audit.Open, To: erased.Assignments},
		{Field: "comments", Classification: audit.Open, To: erased.Comments},
		{Field: "writings", Classification: audit.Open, To: erased.Writings},
		{Field: "intake", Classification: audit.Open, To: erased.Intake},
		{Field: "media", Classification: audit.Open, To: erased.Media},
		{Field: "account", Classification: audit.Open, To: accountOutcome(erased)},
	}
	if erased.Reowned.Any() {
		changes = append(changes,
			audit.Change{Field: "reowned_connectors", Classification: audit.Open, To: erased.Reowned.Connectors},
			audit.Change{Field: "reowned_hooks", Classification: audit.Open, To: erased.Reowned.Hooks},
			audit.Change{Field: "reowned_agents", Classification: audit.Open, To: erased.Reowned.Agents},
			audit.Change{Field: "reowned_to", Classification: audit.Open, To: erased.ReownedTo.String()},
		)
	}
	changes = append(changes, extra...)
	if pending := pendingParts(erased.Kept); len(pending) > 0 {
		// What the holds kept, by hold, and why it may be kept: the hold's identifier says where to
		// look; its reason stays on the hold, written for the hold's own readers.
		holds := make([]string, 0, len(pending))
		var kept domain.Kept
		for _, part := range pending {
			holds = append(holds, part.HoldID.String())
			kept.Entries += part.Entries
			kept.Comments += part.Comments
			kept.Assignments += part.Assignments
			kept.Intake += part.Intake
		}
		changes = append(changes,
			audit.Change{Field: "kept_holds", Classification: audit.Open, To: strings.Join(holds, ",")},
			audit.Change{Field: "kept_entries", Classification: audit.Open, To: kept.Entries},
			audit.Change{Field: "kept_comments", Classification: audit.Open, To: kept.Comments},
			audit.Change{Field: "kept_assignments", Classification: audit.Open, To: kept.Assignments},
			audit.Change{Field: "kept_intake", Classification: audit.Open, To: kept.Intake},
			audit.Change{Field: "kept_legal_basis", Classification: audit.Open, To: domain.KeptLegalBasis},
		)
	}

	return e.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: now,
		Action: action, Outcome: audit.OutcomeSuccess, Severity: audit.SeverityCritical,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: requestTarget, TargetID: request.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		// Counts rather than identifiers, and no name anywhere: what an auditor needs is that
		// every location was served and how much went from each, which is checkable - "the
		// person is gone" is not.
		Changes:    audit.Changes(changes...),
		LegalBasis: LegalBasisOf(domain.KindErasure),
	})
}

// pendingParts are the parts a hold still keeps.
func pendingParts(kept []domain.Kept) []domain.Kept {
	pending := make([]domain.Kept, 0, len(kept))
	for _, part := range kept {
		if part.Pending() {
			pending = append(pending, part)
		}
	}
	return pending
}

func accountOutcome(erased Erased) string {
	switch {
	case erased.AccountRemoved:
		return "deleted"
	case erased.AccountAnonymised:
		return "anonymised"
	case erased.AccountKept:
		return "kept_restricted"
	default:
		return "absent"
	}
}

// pseudonymFor is the label the trail answers instead of an erased actor's name.
//
// Derived from the identifier rather than random, so that a retried erasure produces the same
// label, and short enough to read in a table. It says nothing about the person: it is the
// identifier they already had, which an auditor could see anyway, written in a form that is
// obviously not a name.
func pseudonymFor(accountID shared.ID) string {
	digest := hex.EncodeToString([]byte(accountID.String()))
	if len(digest) > 12 {
		digest = digest[len(digest)-12:]
	}
	return fmt.Sprintf("%s%s", pseudonymPrefix, digest)
}

// stripRounds bounds how often the erasure passes over the lines again because a line naming the
// address arrived while it worked.
const stripRounds = 3

// stripIntakeLines removes the intake's lines naming the address unless a hold on the workspace
// stands. Each page commits on its own, so an erasure of thousands of lines holds no transaction
// past its timeout, and a retry finds only the lines still left. The case completes only when a
// final read finds no line naming the address.
func (e Eraser) stripIntakeLines(ctx context.Context, actor appshared.ActorContext, address string) (int, error) {
	if e.IntakeLines.Lines == nil {
		return 0, nil
	}
	addresses := []string{address}
	stripped := 0
	for round := 0; round < stripRounds; round++ {
		var refusal error
		step := StripStep{More: true}
		for step.More {
			held := false
			err := e.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
				holds, err := e.Holds.Active(ctx)
				if err != nil {
					return err
				}
				if _, held = holds.OnTenant(); held {
					return nil
				}
				// The lines that went stay gone: one that cannot be changed now leaves the case
				// open, and must not take the others back with it.
				step, err = e.IntakeLines.StripPage(ctx, actor.TenantID, addresses, actor, step.Next)
				return err
			})
			if err != nil {
				return stripped, err
			}
			if held {
				return stripped, nil
			}
			stripped += step.Changed
			if step.Refusal != nil {
				refusal = step.Refusal
			}
		}
		if refusal != nil {
			return stripped, refusal
		}
		var left bool
		err := e.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			left, err = anyNamed(ctx, e.IntakeLines.Lines, addresses)
			return err
		})
		if err != nil || !left {
			return stripped, err
		}
	}
	return stripped, shared.ErrConflict.WithDetail(domain.CodeIntakeLinesRemain)
}

// addressHeld answers whether the workspace holds anything of an address: the requester record, a
// receipt, a jumble entry, or an intake line naming it.
func (e Eraser) addressHeld(ctx context.Context, subjectEmail string) (bool, error) {
	address := strings.ToLower(strings.TrimSpace(subjectEmail))
	if address == "" || e.Addresses == nil {
		return false, nil
	}
	count, err := e.Addresses.CountAddress(ctx, address)
	if err != nil || count > 0 {
		return count > 0, err
	}
	if e.IntakeLines.Lines == nil {
		return false, nil
	}
	return anyNamed(ctx, e.IntakeLines.Lines, []string{address})
}

// keptOfAddress answers whether a workspace hold is in force and what it keeps of the address -
// nothing when the address sent nothing. The one reading the erasure and its preview share.
func (e Eraser) keptOfAddress(ctx context.Context, address string, now time.Time) (bool, []domain.Kept, error) {
	holds, err := e.Holds.Active(ctx)
	if err != nil {
		return false, nil, err
	}
	hold, held := holds.OnTenant()
	if !held {
		return false, nil, nil
	}
	count, err := e.Addresses.CountAddress(ctx, address)
	if err != nil || count == 0 {
		return true, nil, err
	}
	return true, []domain.Kept{{
		HoldID: hold.ID, HoldScope: hold.Scope, HoldScopeID: hold.ScopeID, Intake: count, RecordedAt: now,
	}}, nil
}

// addressKept is the preview's half of keptOfAddress, for a case without an account.
func (e Eraser) addressKept(ctx context.Context, request domain.Request) ([]domain.Kept, error) {
	address := strings.ToLower(strings.TrimSpace(request.SubjectEmail))
	if address == "" || e.Addresses == nil {
		return nil, nil
	}
	_, kept, err := e.keptOfAddress(ctx, address, e.Clock.Now())
	return kept, err
}

// eraseAddress erases a requester without an account: the record, the mail receipts and the
// jumble entries of the address - removed in a full deletion, stripped of the address otherwise.
// The entries an account filed on their behalf are the team's and stay. A hold on the workspace
// keeps it all, recorded as kept, and the remainder erases it once the hold is released; no
// narrower hold reaches what an address sent (data-protection.md §4.1).
func (e Eraser) eraseAddress(
	ctx context.Context, actor appshared.ActorContext, request domain.Request, address string,
	action audit.Action, settle func(context.Context, Erased) error, extra ...audit.Change,
) (Erased, error) {
	if !request.ErasureMode.Valid() {
		return Erased{}, shared.ErrConflict.WithDetail(domain.CodeErasureModeRequired)
	}
	now := e.Clock.Now()
	erased := Erased{Mode: request.ErasureMode}
	inProgress := action == ErasedAction
	// The case first, under its lock, as the account's erasure reads it: a case completed or moved
	// meanwhile is left as it is.
	if err := e.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return e.lock(ctx, request, inProgress)
	}); err != nil {
		return Erased{}, err
	}
	// Then the lines, each through its own edit: a refusal leaves the case open rather than
	// reported erased while the name is still on an entry. A workspace hold keeps them.
	stripped, err := e.stripIntakeLines(ctx, actor, address)
	if err != nil {
		return Erased{}, err
	}
	err = e.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := e.lock(ctx, request, inProgress); err != nil {
			return err
		}
		held, kept, err := e.keptOfAddress(ctx, address, now)
		if err != nil {
			return err
		}
		if held {
			erased.Kept = kept
		} else {
			if erased.Intake, err = e.Addresses.EraseAddress(ctx, address, request.ErasureMode == domain.ModeFullDelete); err != nil {
				return err
			}
			erased.Intake += stripped
		}
		// What a hold kept, or nothing: a remainder that runs this marks the earlier record erased.
		if err := e.Kept.RecordKept(ctx, request.ID, erased.Kept, now); err != nil {
			return err
		}
		if err := e.record(ctx, actor, request, erased, action, now, extra...); err != nil {
			return err
		}
		if settle == nil {
			return nil
		}
		return settle(ctx, erased)
	})
	if err != nil {
		return Erased{}, err
	}
	return erased, nil
}
