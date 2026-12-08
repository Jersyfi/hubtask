// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package lifecycle

import (
	"context"
	"log/slog"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	privacy "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// RunRetention removes what one tenant's periods say may go.
//
// Internal, and deliberately not in the use case catalogue. The catalogue is the list of things a
// person, an agent or a rule can ask for (arc42 §4), and this is not one of them: it is what the
// installation does on its own, and the way to influence it is to change the period rather than to
// call the sweep. Registering it would put a "delete everything that is due, now" action on three
// channels, which is a button nobody should be given.
//
// One pass per call. The queue's handler runs inside the transaction the runner opened
// (core/port/queue), so a run that looped would hold one transaction open across a whole deletion -
// and the batching data-retention.md §5 asks for is exactly the opposite of that. The job comes back
// for the next pass instead, which is also what makes a large deletion stoppable between passes
// rather than only by killing it.
type RunRetention struct {
	Policies repository.Policies
	Runs     repository.Runs
	Purger   Purger
	// History is the notification record's remover. A second kind rather than a second job,
	// because a tenant's periods are one thing to evaluate: two schedules would mean two leases,
	// two logs and two ways for one of them to quietly stop running.
	History NotificationHistory
	// Events is the outbox's own remover. Optional, like Rules and Sweeper below: an installation
	// wired without it sweeps exactly what it did before, which is what lets the two land in
	// separate releases.
	Events DispatchedEvents
	// Inbox is the jumble's remover. Required, not optional, on the notification history's
	// reasoning exactly: an inbox holds the least trusted text in the system - raw subject, raw
	// body and the sender's address, all of it PERSONAL_CONTENT - and one that silently stops
	// being swept is personal data kept past its period (risk R-09) in the one place nobody
	// looks at afterwards.
	Inbox JumbleInbox
	// Deliveries is the webhook delivery log's remover. Optional for the outbox's reason: an
	// installation wired without it sweeps exactly what it did before.
	Deliveries ExpiringDeliveries
	// MailReceipts is the mail intake's log's remover (ADR-0094). Optional, the deliveries' reason.
	MailReceipts ExpiringRows
	// DocumentHistory is a live document's compacted history's remover (DOCUMENT_HISTORY).
	// Optional, the deliveries' reason.
	DocumentHistory ExpiringRows
	// AgentLedger, AgentRequests and AgentJobs are the agents' rows' removers (AGENT_LEDGER,
	// AGENT_REQUEST, AGENT_JOB). Optional, the deliveries' reason.
	AgentLedger   ExpiringRows
	AgentRequests ExpiringRows
	AgentJobs     ExpiringRows
	// Timers and ConnectorRuns are the ended timers' and the connector runs' removers (TIMER,
	// CONNECTOR_RUN): bookkeeping that would otherwise only grow.
	Timers        ExpiringRows
	ConnectorRuns ExpiringRows
	// Documents are the trash of what goes on its own, page versions and boards' history (TRASH,
	// PAGE_VERSION, WHITEBOARD_HISTORY).
	Documents DocumentSweep
	// Requesters is the record of requesters without an account (REQUESTER). Optional, the
	// deliveries' reason.
	Requesters ExpiringRows
	// RequesterLines removes the intake's "From:" line of each requester the batch removes, before
	// it goes (third answers 2). Optional: without it the lines stay, as before.
	RequesterLines RequesterLines
	// Proposals is the suggestion store's remover. Optional for the outbox's reason: an
	// installation wired without it sweeps exactly what it did before, and what it would have
	// removed is a working note rather than personal content nobody looks at - a suggestion's
	// payload is a *copy* of fields the entry itself holds, and the entry has its own period.
	Proposals ExpiringSuggestions
	// Sessions is the sign-in rows' remover. Optional for the outbox's reason: an
	// installation wired without it sweeps exactly what it did before, and the rows it would
	// have removed are already unusable - the sweep forgets, revocation ends.
	Sessions ExpiredSessions
	// Devices is the synchronising devices' remover. Optional for the session's reason,
	// and with the same shape: a device silent past its period has its sign-in revoked and its
	// row removed, and an installation wired without it sweeps exactly what it did before.
	Devices ExpiredDevices
	// SyncLog is the remover of the synchronisation's records past the offline window:
	// the operation log and the tombstones. Optional for the device's reason. The change log is
	// not swept here - its months fall as partitions, the leader's duty.
	SyncLog ExpiredSyncLog
	// IdempotencyKeys is the remover of requests' stored answers past their day. Optional for the
	// session's reason: an installation wired without it sweeps exactly what it did before.
	IdempotencyKeys ExpiredIdempotencyKeys
	// KeptTexts are the deleted comments whose text a legal hold kept; the pass clears each text
	// once no hold covers it (data-retention.md §4). Optional for the session's reason: wired
	// without it, a kept text stays until a pass that has it.
	KeptTexts repository.KeptCommentTexts
	Clock     clock.Clock
	IDs       clock.IDGenerator
	// Signals is the observability slice. Optional: a run without it still runs, which is what keeps
	// a metrics adapter from being a dependency of the deletion path.
	Signals RetentionSignals
	// Rules and Sweeper are the rule-driven half of the engine. Optional together: an
	// installation wired without them sweeps the trash and the notification history exactly as
	// before, which is what makes the two halves independently deployable.
	Rules   repository.Rules
	Sweeper Sweeper
	// RuleFailures is where a pass leaves the rules it set aside and the ones it evaluated cleanly
	// (data-retention.md §2), written by Independent in a transaction of its own: the record has to
	// outlive a pass that rolls back afterwards. Optional together: wired without them, the rules
	// are set aside all the same and only the log line says so.
	RuleFailures repository.RuleFailures
	Independent  persistence.Independent
	// Remainders seeds the rest of an erasure kept under a hold no longer in force that nothing
	// seeded (data-protection.md §4.1). Optional: wired without it, a release still seeds its own.
	Remainders ErasureRemainders
	// Orphans trashes a private hub nobody is left in that the revocation or the erasure did not
	// catch - a cascade, a pod older than the rule (ADR-0073 §5). Optional: those paths trash their
	// own.
	Orphans OrphanedHubs
	// DeletedTemplates are the templates deleted while a legal hold covered them; the pass removes
	// each once no hold does (data-retention.md §4). Optional: wired without it, they stay until a
	// pass that has it.
	DeletedTemplates repository.DeletedTemplates
	// DeletedWhiteboardTemplates are the workspace's whiteboard templates deleted while a hold on the
	// workspace covered them, swept as the entry templates are.
	DeletedWhiteboardTemplates repository.DeletedTemplates
}

// OrphanedHubs is the work context's catch-all for private hubs without a member.
type OrphanedHubs interface {
	Sweep(ctx context.Context, tenantID shared.ID) (int, error)
}

// RetentionSignals is the slice of the metrics adapter a run reports through
// (data-retention.md §5, observability-reliability.md §3.2).
//
// The labels are the closed sets this package defines - the data kind and the block reasons - so
// there is no way for an unbounded label to reach a metric from here.
type RetentionSignals interface {
	RetentionDeleted(ctx context.Context, dataKind string, count int64)
	RetentionBlocked(ctx context.Context, reason string, count int64)
	RetentionRun(ctx context.Context, dataKind string, seconds float64)
	// RetentionRead counts the rows the rule sweep judged, which is what reading past what it
	// cannot act on costs (data-retention.md §5).
	RetentionRead(ctx context.Context, dataKind string, count int64)
}

// NotificationHistory is the slice of the notification repository this run removes through.
//
// Declared here rather than imported, so that what the retention engine can do to notifications is
// visible in one place: it can count what is due and remove a batch of it, and it cannot read one,
// write one or send one.
type NotificationHistory interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// DispatchedEvents is the slice of the outbox this run removes through (ADR-0007's second
// countermeasure). The same two methods as the notification history, and deliberately the same
// shape: the engine treats a third kind exactly as it treats the second.
//
// What the interface does not offer is a way to remove an *undispatched* event. That guard lives
// in the query rather than in a parameter, because it is not a policy an engine could get wrong
// once and a tenant could configure away - a row nobody has consumed is never due.
type DispatchedEvents interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)

	// DeleteExpiredConsumption removes the record of who has already consumed what. The outbox's
	// twin table, swept at the same period and by the same pass: a record whose event has been
	// swept can say nothing about an event nobody can deliver again (ADR-0007).
	DeleteExpiredConsumption(ctx context.Context, cutoff time.Time, batch int) (int, error)
}

// ExpiredSessions is the slice of the session repository this run removes through. The
// same two methods as the notification history, and deliberately the same shape: the engine
// treats a fifth kind exactly as it treats the second.
//
// Which sessions are due is the query's business rather than a parameter, for the reason the
// outbox's dispatched guard is: only a session that is already over - run out or revoked - is
// ever removed, whatever the period says, because ending sign-ins is revocation's job and the
// engine's job is forgetting.
type ExpiredSessions interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// ExpiredDevices is the slice of the device repository this run removes through
// (offline-sync.md §6): the session's two methods, and the same shape on purpose.
type ExpiredDevices interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// ExpiredSyncLog is the slice of the synchronisation's log this run removes through
// (offline-sync.md §7): the operation log rows and the tombstones past the window, in one pass
// per batch, the device's two methods and the same shape on purpose.
type ExpiredSyncLog interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// ExpiredIdempotencyKeys is the slice of the idempotency store this run removes through
// (api-guidelines.md §5): the session's two methods, and the same shape on purpose.
type ExpiredIdempotencyKeys interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// ExpiringSuggestions is the slice of the suggestion store this run removes through.
//
// The same two methods as the jumble, the notification history and the outbox, and deliberately
// the same shape: the engine treats a fifth kind exactly as it treats the second.
type ExpiringSuggestions interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// JumbleInbox is the slice of the jumble repository this run removes through.
//
// The same two methods as the notification history and the outbox, and deliberately the same
// shape: the engine treats a fourth kind exactly as it treats the second. Declared here rather
// than imported, so that what the retention engine can do to the jumble is visible in one place -
// it can count what is due and remove a batch of it, and it cannot read an entry, write one or
// convert one.
//
// Which entries are due is the query's business rather than a parameter, for the reason the
// outbox's dispatched guard is: an entry that became a work item is that item's provenance, and
// "never converted" is a correctness rule rather than a period a tenant could configure away.
type JumbleInbox interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// ExpiringDeliveries is the slice of the webhook delivery log this run removes through: the
// jumble's two methods, and which attempts are due is the statement's business - a pending attempt
// a living job still names is never due.
type ExpiringDeliveries interface{ ExpiringRows }

// ExpiringRows is a kind removed by count and batch, whose due rows its statement decides.
type ExpiringRows interface {
	DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error)
	CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error)
}

// Execute runs one pass for the tenant the transaction is bound to, and reports what it did.
//
// The whole of it inside the caller's transaction, which is the queue's contract: what the pass
// removed, the records it left and the log entry saying it happened commit together or not at all.
// A pass whose log was written separately could say it removed nothing while the rows were gone.
func (h RunRetention) Execute(
	ctx context.Context, actor appshared.ActorContext,
) (Outcome, error) {
	started := h.Clock.Now()

	// The defaults for a tenant that has none. Here rather than in a migration: a migration covers
	// the tenants that existed when it ran, and this covers the one in front of it (ADR-0020).
	if err := h.Policies.Ensure(ctx, domain.DefaultPolicies()); err != nil {
		return Outcome{}, err
	}
	policy, err := h.Policies.Find(ctx, domain.KindTrash)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindTrash, started); err != nil {
		return Outcome{}, err
	}

	outcome, sweepErr := h.Purger.Sweep(ctx, actor, Selection{
		// One reading of the clock decides the cutoff for the whole pass. Two would let a long batch
		// use two definitions of "expired", which is the kind of difference that shows up as one row
		// surviving a run for no reason anybody can reconstruct.
		Cutoff: policy.Cutoff(started),
		Reason: domain.DeletedByRetention,
		// The automatic path, so the offline window is a floor: an object may only disappear for good
		// once every known device has had the chance to learn of the deletion, and nobody asked for
		// this to happen today (offline-sync.md §7).
		ObserveTombstoneWindow: true,
		// And for the same reason a restriction of processing keeps what its person contributed
		// (UC-PRV-04 check 8): nobody asked the system to remove it.
		ObserveRestrictions: true,
	}, started)

	// Pages and boards trashed on their own share the trash's period and its log row.
	if sweepErr == nil {
		var documents Outcome
		documents, sweepErr = h.sweepTrashedDocuments(ctx, actor.TenantID, policy.Cutoff(started), started)
		outcome.add(documents)
	}

	// The log is closed either way. A failed pass that left no trace would be indistinguishable from
	// one that never ran, which is the state this log exists to make visible.
	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed, Blocked: outcome.Blocked,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindTrash, outcome, finished.Sub(started))

	// The trail gets one entry per pass rather than one per row: an audit that grew with every
	// deleted object would grow faster than the payload data it is about (data-retention.md §5).
	if outcome.Removed > 0 || len(outcome.Blocked) > 0 {
		if err := h.Purger.RecordAudit(ctx, actor, RetentionRunAction, trashTarget, runID,
			outcome, domain.DeletedByRetention, finished); err != nil {
			return outcome, err
		}
	}

	history, err := h.sweepHistory(ctx, started)
	if err != nil {
		return outcome, err
	}

	events, err := h.sweepEvents(ctx, started)
	if err != nil {
		return outcome, err
	}

	inbox, err := h.sweepInbox(ctx, started)
	if err != nil {
		return outcome, err
	}

	deliveries, err := h.sweepWebhookDeliveries(ctx, started)
	if err != nil {
		return outcome, err
	}

	receipts := Outcome{}
	if h.MailReceipts != nil {
		if receipts, err = h.sweepHeldByTenant(ctx, started, domain.KindMailReceipt, h.MailReceipts); err != nil {
			return outcome, err
		}
	}

	documents := Outcome{}
	if h.DocumentHistory != nil {
		if documents, err = h.sweepHeldByTenant(ctx, started, domain.KindDocumentHistory, h.DocumentHistory); err != nil {
			return outcome, err
		}
	}

	var agentSweeps []Outcome
	for _, each := range []struct {
		kind domain.DataKind
		rows ExpiringRows
	}{
		{domain.KindAgentLedger, h.AgentLedger}, {domain.KindAgentRequest, h.AgentRequests}, {domain.KindAgentJob, h.AgentJobs},
		{domain.KindTimer, h.Timers}, {domain.KindConnectorRun, h.ConnectorRuns},
	} {
		if each.rows == nil {
			continue
		}
		swept, err := h.sweepHeldByTenant(ctx, started, each.kind, each.rows)
		if err != nil {
			return outcome, err
		}
		agentSweeps = append(agentSweeps, swept)
	}

	versions, err := h.sweepPageVersions(ctx, started)
	if err != nil {
		return outcome, err
	}

	boards, err := h.sweepWhiteboardHistory(ctx, started)
	if err != nil {
		return outcome, err
	}

	requesters := Outcome{}
	if h.Requesters != nil {
		rows := h.Requesters
		if h.RequesterLines != nil {
			rows = requesterRows{rows: rows, lines: h.RequesterLines, tenantID: actor.TenantID}
		}
		if requesters, err = h.sweepHeldByTenant(ctx, started, domain.KindRequester, rows); err != nil {
			return outcome, err
		}
	}

	sessions, err := h.sweepSessions(ctx, started)
	if err != nil {
		return outcome, err
	}

	devices, err := h.sweepDevices(ctx, started)
	if err != nil {
		return outcome, err
	}

	syncLog, err := h.sweepSyncLog(ctx, started)
	if err != nil {
		return outcome, err
	}

	proposals, err := h.sweepProposals(ctx, started)
	if err != nil {
		return outcome, err
	}

	keys, err := h.sweepIdempotencyKeys(ctx, started)
	if err != nil {
		return outcome, err
	}

	rules, err := h.sweepRules(ctx, actor, started)
	if err != nil {
		return outcome, err
	}

	texts, err := h.sweepKeptTexts(ctx, started)
	if err != nil {
		return outcome, err
	}

	if h.Orphans != nil {
		if _, err := h.Orphans.Sweep(ctx, actor.TenantID); err != nil {
			return outcome, err
		}
	}

	if h.Remainders != nil {
		active, err := h.Purger.Holds.Active(ctx)
		if err != nil {
			return outcome, err
		}
		if err := h.Remainders.Reconcile(ctx, actor.TenantID, active); err != nil {
			return outcome, err
		}
	}

	templates, err := h.sweepDeletedTemplates(ctx, started, h.DeletedTemplates, templateTable)
	if err != nil {
		return outcome, err
	}
	outcome.add(templates)
	boardTemplates, err := h.sweepDeletedTemplates(ctx, started, h.DeletedWhiteboardTemplates, whiteboardTemplateTable)
	if err != nil {
		return outcome, err
	}
	outcome.add(boardTemplates)

	// Reported as one outcome, so that the job's decision about coming back straight away covers
	// every kind: a pass that emptied the trash and left a full batch of notifications has not
	// finished, and a job that stopped there would leave them until the next long interval.
	outcome.Matched += history.Matched
	outcome.Removed += history.Removed
	outcome.Matched += events.Matched
	outcome.Removed += events.Removed
	// add rather than the two additions the kinds above it get: the jumble is the one of the three
	// that a legal hold can stop, and a blocked count that did not reach the pass would be a run
	// reporting nothing removed and no reason why.
	outcome.add(inbox)
	outcome.add(deliveries)
	outcome.add(receipts)
	outcome.add(documents)
	for _, swept := range agentSweeps {
		outcome.add(swept)
	}
	outcome.add(versions)
	outcome.add(boards)
	outcome.add(requesters)
	outcome.add(rules)
	outcome.Matched += sessions.Matched
	outcome.Removed += sessions.Removed
	outcome.Matched += devices.Matched
	outcome.Removed += devices.Removed
	outcome.Matched += syncLog.Matched
	outcome.Removed += syncLog.Removed
	outcome.Matched += keys.Matched
	outcome.Removed += keys.Removed
	// add rather than the two additions, the jumble's reasoning: a suggestion is somebody's work
	// before anybody has filed it, so a tenant-wide hold reaches it and the blocked count has to
	// reach the pass.
	outcome.add(proposals)
	outcome.add(texts)
	return outcome, nil
}

// sweepKeptTexts clears the text of every deleted comment no legal hold covers any more
// (data-retention.md §4, UC-LIF-06 check 9).
//
// Each comment is judged by its entry, with the target a purge of that entry would use - the
// judgement the deletion made when it kept the text (work.CommentWriter). Every page in one pass
// rather than one batch: a text still held stays in the set, so a single batch of held texts would
// hide every released one behind it. The set is only what was deleted under a hold.
//
// A text still held counts as blocked, never as matched: Matched decides whether the job comes
// straight back (Exhausted), and a hold that stands for months would otherwise keep it spinning.
// No audit entry: the deletion was audited (`comment.deleted`), and the release that let the text
// go is audited (`lifecycle.hold_released`).
func (h RunRetention) sweepKeptTexts(ctx context.Context, started time.Time) (Outcome, error) {
	if h.KeptTexts == nil {
		return Outcome{}, nil
	}
	holds, err := h.Purger.Holds.Active(ctx)
	if err != nil {
		return Outcome{}, err
	}
	if _, held := holds.OnTenant(); held {
		// Everything is covered; nothing could be cleared, and reading it would say so at length.
		return Outcome{}, nil
	}

	outcome := Outcome{}
	batch := h.Purger.BatchSize
	var after shared.ID
	for {
		page, err := h.KeptTexts.Kept(ctx, after, batch)
		if err != nil {
			return outcome, err
		}
		if len(page) == 0 {
			break
		}
		items := make([]shared.ID, 0, len(page))
		for _, text := range page {
			items = append(items, text.ItemID)
		}
		// A kept text is cleared once its hold ends: the comment was already deleted by a person,
		// and a restriction does not undo a person's own act.
		contributors, err := contributorsOf(ctx, h.Purger.Holds, holds, privacy.Restricted{}, items)
		if err != nil {
			return outcome, err
		}

		released := make([]shared.ID, 0, len(page))
		for _, text := range page {
			if _, held := holds.Blocking(domain.Target{
				ItemID:          text.ItemID,
				ContainerIDs:    nonZero(text.HubID, text.CollectionID),
				AncestorItemIDs: work.PathIDs(text.Path),
				Contributors:    contributors[text.ItemID],
			}); held {
				outcome.blocked(domain.BlockedByLegalHold)
				continue
			}
			released = append(released, text.ID)
		}
		cleared, err := h.KeptTexts.Clear(ctx, released)
		if err != nil {
			return outcome, err
		}
		outcome.Matched += cleared
		outcome.Removed += cleared

		if len(page) < batch {
			break
		}
		after = page[len(page)-1].ID
	}

	if outcome.Removed > 0 || len(outcome.Blocked) > 0 {
		h.report(ctx, domain.KindComment, outcome, h.Clock.Now().Sub(started))
	}
	return outcome, nil
}

// sweepIdempotencyKeys removes one batch of requests' stored answers past their period
// (data-retention.md §3). No hold and no audit entry, on sweepSessions' reasoning: a key is
// bookkeeping about a request, and the floor - one day, FloorFor - is what keeps the replay that
// api-guidelines.md §5 promises.
func (h RunRetention) sweepIdempotencyKeys(ctx context.Context, started time.Time) (Outcome, error) {
	if h.IdempotencyKeys == nil {
		return Outcome{}, nil
	}

	policy, err := h.Policies.Find(ctx, domain.KindIdempotencyKey)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindIdempotencyKey, started); err != nil {
		return Outcome{}, err
	}

	cutoff := policy.Cutoff(started)
	matched, err := h.IdempotencyKeys.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}
	removed, sweepErr := h.IdempotencyKeys.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindIdempotencyKey, outcome, finished.Sub(started))
	return outcome, nil
}

// sweepProposals removes one batch of suggestions that are over (data-retention.md §3).
//
// Thirty days, the shortest default in the catalogue, and both decided states go with the
// proposals: an accepted suggestion has already become the entry's own history, which is where
// "why does this task say that" is answered for good. The row is the working note, not the record.
//
// A tenant-wide legal hold does stop it, the jumble's reasoning: a proposal is somebody's work
// before anybody has filed it, and "freeze this tenant" reaches it. Nothing narrower can - a
// suggestion sits in no container.
//
// A missing wiring is skipped rather than refused, which is where this parts company with the
// jumble. The difference is what each holds: an unswept inbox keeps raw subject, raw body and a
// sender's address for ever, while a suggestion's payload is a *copy* of fields the entry itself
// holds under the entry's own period - so an installation wired without this keeps a table that
// grows rather than personal data nobody notices.
func (h RunRetention) sweepProposals(ctx context.Context, started time.Time) (Outcome, error) {
	if h.Proposals == nil {
		return Outcome{}, nil
	}

	policy, err := h.Policies.Find(ctx, domain.KindAiSuggestion)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindAiSuggestion, started); err != nil {
		return Outcome{}, err
	}

	cutoff := policy.Cutoff(started)
	matched, err := h.Proposals.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}

	holds, err := h.Purger.Holds.Active(ctx)
	if err != nil {
		return Outcome{}, err
	}
	if _, held := holds.Blocking(domain.Target{}); held {
		blocked := map[string]int{domain.BlockedByLegalHold: matched}
		if err := h.Runs.Finish(ctx, runID, repository.RunResult{
			Matched: matched, Blocked: blocked,
			Status: repository.RunSucceeded, FinishedAt: h.Clock.Now(),
		}); err != nil {
			return Outcome{Blocked: blocked}, err
		}
		// The log row carries what was due and the outcome carries none of it, the jumble's
		// reasoning: under a tenant-wide hold there is nothing to come back for, and a pass
		// reporting a full batch would spin for as long as the hold stands.
		outcome := Outcome{Blocked: blocked}
		h.report(ctx, domain.KindAiSuggestion, outcome, h.Clock.Now().Sub(started))
		return outcome, nil
	}

	removed, sweepErr := h.Proposals.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindAiSuggestion, outcome, finished.Sub(started))
	return outcome, nil
}

// sweepSessions removes one batch of sessions that are over (data-retention.md §3).
//
// The refresh family goes with each row by cascade. No tombstone window, no legal hold and no
// audit entry, on sweepEvents' reasoning: a session is not an object a device holds, a hold is
// placed on tenants, containers and items, and the security event - the revocation - was audited
// when it happened. What ages out here is only bookkeeping about sign-ins that are already over.
func (h RunRetention) sweepSessions(ctx context.Context, started time.Time) (Outcome, error) {
	if h.Sessions == nil {
		return Outcome{}, nil
	}

	policy, err := h.Policies.Find(ctx, domain.KindSession)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindSession, started); err != nil {
		return Outcome{}, err
	}

	cutoff := policy.Cutoff(started)
	matched, err := h.Sessions.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}
	removed, sweepErr := h.Sessions.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindSession, outcome, finished.Sub(started))
	return outcome, nil
}

// sweepDevices removes one batch of synchronising devices silent past their period
// (data-retention.md §3, offline-sync.md §6), revoking the session each last synchronised under
// first - the adapter does both in one pass.
//
// No tombstone window, no legal hold and no audit entry, on sweepSessions' reasoning: a device
// row is bookkeeping about a client, a hold is placed on tenants, containers and items, and the
// security event - a person forgetting a device - was audited when it happened. What ages out here
// is a client nobody has heard from.
func (h RunRetention) sweepDevices(ctx context.Context, started time.Time) (Outcome, error) {
	if h.Devices == nil {
		return Outcome{}, nil
	}

	policy, err := h.Policies.Find(ctx, domain.KindDevice)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindDevice, started); err != nil {
		return Outcome{}, err
	}

	cutoff := policy.Cutoff(started)
	matched, err := h.Devices.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}
	removed, sweepErr := h.Devices.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindDevice, outcome, finished.Sub(started))
	return outcome, nil
}

// sweepSyncLog removes one batch of the synchronisation's records past the offline window
// (offline-sync.md §7, data-retention.md §4 point 5): operation log rows, whose repeats a device
// silent that long will never send because it resynchronises from scratch, and tombstones, which
// have told every device that could still be told.
//
// The window is one value: the installation's (RetentionConfig.TombstoneWindow), which the stream
// refuses cursors past and the purge writes tombstones with. A tenant's policy for the kind can
// only lengthen it - the floor is the window's default - so the cutoff is the earlier of the two.
// No legal hold and no audit entry, the device's reason: these are records about records.
func (h RunRetention) sweepSyncLog(ctx context.Context, started time.Time) (Outcome, error) {
	if h.SyncLog == nil {
		return Outcome{}, nil
	}

	policy, err := h.Policies.Find(ctx, domain.KindSyncLog)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindSyncLog, started); err != nil {
		return Outcome{}, err
	}

	cutoff := policy.Cutoff(started)
	if byWindow := started.Add(-h.Purger.TombstoneWindow); byWindow.Before(cutoff) {
		cutoff = byWindow
	}
	matched, err := h.SyncLog.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}
	removed, sweepErr := h.SyncLog.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindSyncLog, outcome, finished.Sub(started))
	return outcome, nil
}

// sweepEvents removes one batch of dispatched outbox rows (data-retention.md §3).
//
// The table the outbox pattern leaves behind: an event's job is done the moment every consumer has
// had it, and until ADR-0007's second countermeasure existed nothing ever removed the row. Seven
// days by default, the shortest period in the catalogue, because this is a debugging aid rather
// than a record - the audit trail is the record.
//
// No tombstone window, no legal hold and no audit entry, on sweepHistory's reasoning exactly: an
// event is not an object a device holds, a hold is placed on tenants, containers and items, and an
// entry per pass per tenant per hour would bury the entries that matter.
//
// A missing wiring is skipped rather than refused, which is the one place this differs from the
// notification history - and the difference is which risk each carries. A notification history
// that silently stops being swept is personal data kept past its period (risk R-09); an outbox
// that silently stops being swept is a table that grows, which the backlog alert already reports.
func (h RunRetention) sweepEvents(ctx context.Context, started time.Time) (Outcome, error) {
	if h.Events == nil {
		return Outcome{}, nil
	}

	policy, err := h.Policies.Find(ctx, domain.KindOutboxEvent)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindOutboxEvent, started); err != nil {
		return Outcome{}, err
	}

	cutoff := policy.Cutoff(started)
	matched, err := h.Events.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}
	removed, sweepErr := h.Events.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)
	if sweepErr == nil {
		// The twin table, in the same pass and at the same cutoff. Not counted into the outcome:
		// what the outcome decides is whether the job comes back straight away, and that question
		// is about events rather than about the bookkeeping beside them.
		_, sweepErr = h.Events.DeleteExpiredConsumption(ctx, cutoff, h.Purger.BatchSize)
	}

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindOutboxEvent, outcome, finished.Sub(started))
	return outcome, nil
}

// sweepHistory removes one batch of expired notification records (data-retention.md §3).
//
// No tombstone window and no legal hold, and neither is an omission. A notification is not an
// object a device holds and could recreate - offline-sync.md §4 defines no merge rule for one,
// because nothing syncs them - and a hold is placed on tenants, containers and items, which is the
// scope §4.1 names. What governs this history is its period and nothing else.
func (h RunRetention) sweepHistory(ctx context.Context, started time.Time) (Outcome, error) {
	if h.History == nil {
		// Refused rather than skipped. A retention engine that quietly sweeps one kind fewer than
		// it is configured for is exactly the overlooked derived data of risk R-09
		// (data-protection.md §5) - and it would look like a working installation for ninety days
		// before anybody could notice.
		return Outcome{}, shared.ErrInternal.WithDetail("lifecycle.history_not_wired")
	}

	policy, err := h.Policies.Find(ctx, domain.KindNotification)
	if err != nil {
		return Outcome{}, err
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindNotification, started); err != nil {
		return Outcome{}, err
	}

	cutoff := policy.Cutoff(started)
	// Counted no higher than the batch, because what the caller needs is "is there more after
	// this" and not a count of the table. Matched is what decides whether the job comes back
	// straight away, so it has to be the number of rows that were due rather than the number that
	// went - the same reading Exhausted takes of the trash.
	matched, err := h.History.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}
	removed, sweepErr := h.History.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindNotification, outcome, finished.Sub(started))
	// No audit entry. The trash's is there because a removal of somebody's work is a decision an
	// auditor looks for (audit.md §2); the expiry of the record that somebody was emailed ninety
	// days ago is the machinery doing exactly what the period says, and an entry per pass per
	// tenant per hour would bury the entries that matter.
	return outcome, nil
}

// sweepInbox removes one batch of expired jumble entries (data-retention.md §3).
//
// Ninety days from the arrival, and what is due is what was never converted: an entry that became a work item
// is that item's provenance and stays, which is why no status reaches this method as a parameter.
//
// No marking phase, no tombstone window and no audit entry, on sweepHistory's reasoning. Nobody
// can take an entry back out of a running period the way `:retain` takes an item out, so an
// announcement would be one with no action behind it; and the jumble does not synchronise offline
// at all, so no device holds an entry that a removal would have to reach (offline-sync.md §4).
//
// A legal hold it does observe, and that is where this kind parts company with the history and the
// outbox: an entry is somebody's work that nobody has filed yet, and a tenant-wide hold covers it.
//
// The attachments an entry carried are left to the media reconciliation. Removing the row drops
// the last reference to them, and MEDIA_ORPHAN is the kind that then sweeps the bytes - which is
// what keeps one removal from having to know about two stores.
func (h RunRetention) sweepInbox(ctx context.Context, started time.Time) (Outcome, error) {
	if h.Inbox == nil {
		// Refused rather than skipped, for the notification history's reason and one more of its
		// own: an unswept inbox keeps raw subject, raw body and sender for ever, and it would look
		// like a working installation for ninety days before anybody could notice.
		return Outcome{}, shared.ErrInternal.WithDetail("lifecycle.inbox_not_wired")
	}

	return h.sweepHeldByTenant(ctx, started, domain.KindJumbleEntry, h.Inbox)
}

// sweepWebhookDeliveries removes one batch of webhook delivery attempts past their period
// (data-retention.md §3), under the jumble's rule for holds: a delivery sits in no container, so a
// hold on the workspace is the one that keeps it.
func (h RunRetention) sweepWebhookDeliveries(ctx context.Context, started time.Time) (Outcome, error) {
	if h.Deliveries == nil {
		return Outcome{}, nil
	}
	return h.sweepHeldByTenant(ctx, started, domain.KindWebhookDelivery, h.Deliveries)
}

// sweepHeldByTenant is one batch of a kind that sits in no container, so that only a hold on the
// whole workspace keeps it: the jumble and the webhook delivery log.
func (h RunRetention) sweepHeldByTenant(
	ctx context.Context, started time.Time, kind domain.DataKind, rows ExpiringRows,
) (Outcome, error) {
	cutoff, sweep, err := h.tenantCutoff(ctx, started, kind)
	if err != nil || !sweep {
		return Outcome{}, err
	}
	return h.sweepHeldUntil(ctx, started, kind, cutoff, rows)
}

// RequesterLines removes the intake's lines of up to a batch of expired requesters, and answers the
// addresses whose lines are all gone and how many requesters it kept.
type RequesterLines interface {
	BeforeExpiry(ctx context.Context, tenantID shared.ID, cutoff time.Time, batch int) ([]string, int, error)
}

// holdingRows are expiring rows some of which a pass keeps for a reason the next pass meets again:
// they answer how many, which the pass counts as held (RunRetention.Exhausted).
type holdingRows interface {
	DeleteExpiredHolding(ctx context.Context, cutoff time.Time, batch int) (removed, held int, err error)
}

// ExpiringRequesters removes expired requesters by address: the ones whose intake lines are gone.
type ExpiringRequesters interface {
	DeleteExpiredAmong(ctx context.Context, cutoff time.Time, addresses []string) (int, error)
}

// requesterRows strips the batch's intake lines before the batch goes, in the same transaction and
// only when no hold stopped the sweep.
type requesterRows struct {
	rows     ExpiringRows
	lines    RequesterLines
	tenantID shared.ID
}

func (r requesterRows) CountExpired(ctx context.Context, cutoff time.Time, ceiling int) (int, error) {
	return r.rows.CountExpired(ctx, cutoff, ceiling)
}

// DeleteExpired removes only the requesters whose lines all went: one still named on an entry that
// cannot be changed now stays, so the address is never left in a note with no record of it.
func (r requesterRows) DeleteExpired(ctx context.Context, cutoff time.Time, batch int) (int, error) {
	removed, _, err := r.DeleteExpiredHolding(ctx, cutoff, batch)
	return removed, err
}

// DeleteExpiredHolding is DeleteExpired that also answers how many requesters stayed.
func (r requesterRows) DeleteExpiredHolding(ctx context.Context, cutoff time.Time, batch int) (int, int, error) {
	cleared, kept, err := r.lines.BeforeExpiry(ctx, r.tenantID, cutoff, batch)
	if err != nil {
		return 0, 0, err
	}
	among, ok := r.rows.(ExpiringRequesters)
	if !ok {
		removed, err := r.rows.DeleteExpired(ctx, cutoff, batch)
		return removed, 0, err
	}
	if len(cleared) == 0 {
		return 0, kept, nil
	}
	removed, err := among.DeleteExpiredAmong(ctx, cutoff, cleared)
	return removed, kept, err
}

// tenantCutoff is the cutoff of a kind with a default period: the workspace's TENANT-scope rule
// where it has one, raised to the kind's lower bound, else the shipped default (data-retention.md
// §4.3, third answers 10). A workspace rule that only announces, or one switched off, removes
// nothing: the workspace decided, and the default is not a fallback past its decision.
func (h RunRetention) tenantCutoff(
	ctx context.Context, started time.Time, kind domain.DataKind,
) (time.Time, bool, error) {
	rules := h.Rules
	if rules == nil {
		rules = h.Documents.Rules
	}
	if rules != nil {
		all, err := rules.List(ctx)
		if err != nil {
			return time.Time{}, false, err
		}
		for _, rule := range all {
			if rule.DataKind != kind || rule.Scope.Kind != domain.ScopeTenant {
				continue
			}
			if !rule.Enabled || rule.Action != domain.ActionHardDelete {
				return time.Time{}, false, nil
			}
			return domain.Policy{DataKind: kind, RetainDays: rule.RetainDays}.Cutoff(started), true, nil
		}
	}
	policy, err := h.Policies.Find(ctx, kind)
	if err != nil {
		return time.Time{}, false, err
	}
	return policy.Cutoff(started), true, nil
}

// sweepHeldUntil is sweepHeldByTenant past the period's reading: one batch of rows older than the
// cutoff, logged as a run and stopped by a hold on the whole workspace.
func (h RunRetention) sweepHeldUntil(
	ctx context.Context, started time.Time, kind domain.DataKind, cutoff time.Time, rows ExpiringRows,
) (Outcome, error) {
	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, kind, started); err != nil {
		return Outcome{}, err
	}

	matched, err := rows.CountExpired(ctx, cutoff, h.Purger.BatchSize)
	if err != nil {
		return Outcome{}, err
	}

	// A tenant-wide hold stops the whole sweep, which is the one thing that separates this kind
	// from the notification history and the outbox: an entry is somebody's work before anybody
	// has filed it, and "freeze this tenant" reaches it (data-retention.md §4.1). Nothing narrower
	// can - an empty target matches a tenant hold and no other scope, which is exactly the
	// question being asked. The entries are counted as blocked rather than passed over in
	// silence, so a run that removed nothing says why.
	holds, err := h.Purger.Holds.Active(ctx)
	if err != nil {
		return Outcome{}, err
	}
	if _, held := holds.Blocking(domain.Target{}); held {
		blocked := map[string]int{domain.BlockedByLegalHold: matched}
		if err := h.Runs.Finish(ctx, runID, repository.RunResult{
			Matched: matched, Blocked: blocked,
			Status: repository.RunSucceeded, FinishedAt: h.Clock.Now(),
		}); err != nil {
			return Outcome{Blocked: blocked}, err
		}
		// The log row carries what was due; the outcome carries none of it. Matched is the one
		// number that decides whether the job comes straight back (Exhausted), and under a hold
		// there is nothing to come back for: the trash's blocked rows may go one at a time as
		// holds are lifted from them, but a tenant-wide hold blocks every entry until somebody
		// lifts it, and a pass reporting a full batch would spin at the continuation interval for
		// as long as the hold stands.
		outcome := Outcome{Blocked: blocked}
		h.report(ctx, kind, outcome, h.Clock.Now().Sub(started))
		return outcome, nil
	}

	var removed, held int
	var sweepErr error
	if holding, ok := rows.(holdingRows); ok {
		removed, held, sweepErr = holding.DeleteExpiredHolding(ctx, cutoff, h.Purger.BatchSize)
		// Held only while the pass could not fill its batch: past kept rows to a full one, more
		// may wait and the job comes straight back.
		held = min(held, max(matched-removed, 0))
		if removed >= h.Purger.BatchSize {
			held = 0
		}
	} else {
		removed, sweepErr = rows.DeleteExpired(ctx, cutoff, h.Purger.BatchSize)
	}

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	outcome := Outcome{Matched: matched, Removed: removed, Held: held}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, kind, outcome, finished.Sub(started))
	return outcome, nil
}

// sweepRules is the rule-driven half: the kinds a tenant configures rather than the two the
// installation always sweeps (data-retention.md §2, §5).
//
// The carry-over comes first and runs on every pass, which is what makes an upgrade need no
// migration over tenant data: a tenant whose period lives in the old table gets a tenant-wide rule
// written for it the first time the engine reaches it, and one that has since written a rule of its
// own is left alone.
func (h RunRetention) sweepRules(
	ctx context.Context, actor appshared.ActorContext, started time.Time,
) (Outcome, error) {
	if h.Rules == nil {
		return Outcome{}, nil
	}
	for _, policy := range domain.DefaultPolicies() {
		if err := h.Rules.CarryOver(ctx, h.IDs.NewID(), policy.DataKind, started); err != nil {
			return Outcome{}, err
		}
	}

	runID := h.IDs.NewID()
	if err := h.Runs.Start(ctx, runID, domain.KindCompletedItem, started); err != nil {
		return Outcome{}, err
	}

	outcome, sweepErr := h.Sweeper.Pass(ctx, actor)
	h.recordFailures(ctx, actor, outcome)

	finished := h.Clock.Now()
	status := repository.RunSucceeded
	if sweepErr != nil {
		status = repository.RunFailed
	}
	if err := h.Runs.Finish(ctx, runID, repository.RunResult{
		Matched: outcome.Matched, Removed: outcome.Removed, Blocked: outcome.Blocked,
		Status: status, FinishedAt: finished,
	}); err != nil {
		return outcome, err
	}
	if sweepErr != nil {
		return outcome, sweepErr
	}

	h.report(ctx, domain.KindCompletedItem, outcome, finished.Sub(started))
	if h.Signals != nil {
		h.Signals.RetentionRead(ctx, string(domain.KindCompletedItem), int64(outcome.Read))
	}
	return outcome, nil
}

// recordFailures leaves on the rules what the pass found: the failure of each it set aside, and the
// end of the failure of each it evaluated cleanly. Beside the pass's transaction, which may still roll
// back; the rows are the rules', which the pass reads and never locks. A write that fails is logged
// and the next pass writes again: the failure is a display, not a guard.
func (h RunRetention) recordFailures(ctx context.Context, actor appshared.ActorContext, outcome Outcome) {
	for ruleID, failure := range outcome.SetAside {
		// The rule and the code only: never the condition or a value it failed on (rule 10).
		slog.WarnContext(ctx, "a retention rule was set aside for this pass: its condition could not be evaluated",
			slog.String("rule_id", ruleID.String()), slog.String("code", failure.Code))
	}
	if h.RuleFailures == nil || h.Independent == nil || (len(outcome.SetAside) == 0 && len(outcome.Judged) == 0) {
		return
	}
	err := h.Independent.WithinIndependent(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for ruleID, failure := range outcome.SetAside {
			if err := h.RuleFailures.RecordFailure(ctx, ruleID, failure); err != nil {
				return err
			}
		}
		return h.RuleFailures.ClearFailures(ctx, outcome.Clean())
	})
	if err != nil {
		slog.WarnContext(ctx, "the retention rules' failures could not be recorded",
			slog.String("error", shared.AsError(err).Code))
	}
}

// report publishes what the pass did.
//
// Zero is published too, and on purpose: a counter that has never been written has no series, and an
// alert on a deletion run that never happens is an alert that reads "no data" and is believed
// (observability-reliability.md §4).
func (h RunRetention) report(
	ctx context.Context, dataKind domain.DataKind, outcome Outcome, took time.Duration,
) {
	if h.Signals == nil {
		return
	}
	kind := string(dataKind)

	h.Signals.RetentionRun(ctx, kind, took.Seconds())
	h.Signals.RetentionDeleted(ctx, kind, int64(outcome.Removed))

	// The reasons this kind can be blocked by, from the catalogue rather than from a list here.
	// A kind nothing can block reports no series at all - a zero that can never be anything
	// else is a line on a dashboard that means nothing - and a kind that gains a reason gains its
	// series without anybody remembering to add it.
	entry, known := domain.FindKind(dataKind)
	if !known {
		return
	}
	for _, reason := range entry.Blockable {
		h.Signals.RetentionBlocked(ctx, reason, int64(outcome.Blocked[reason]))
	}
}

// Exhausted reports whether this pass found less than a full batch, which is how the job knows there
// is nothing left to come back for straight away.
//
// Not while a read of the rule sweep is unfinished (Outcome.Unfinished): it continues where it
// stopped, and a cycle through the workspace's rows runs back to back (data-retention.md §5).
//
// Read off what was matched rather than off what was removed, less what is held: a row a legal
// hold or the offline window keeps would be found again by a pass that came straight back, so a
// batch of them is the end for now - the trash pass reads past held rows to the due ones behind
// them, so a full batch is never made of held rows while due ones wait. A matched row that went
// or could have gone still counts: a pass that filled its batch with them has not reached the end.
func (h RunRetention) Exhausted(outcome Outcome) bool {
	return !outcome.Unfinished && outcome.Matched-outcome.Held < h.Purger.BatchSize
}

// RetentionRunAction is the audit code of a run that removed something.
const RetentionRunAction audit.Action = "retention.executed"

// sweepDeletedTemplates removes every deleted template no legal hold covers any more
// (data-retention.md §4), with the journal entry and the tombstone every removal leaves, so a
// restore does not bring one back.
//
// A deletion removes a template at once unless a hold covers it, so what is here was deleted under
// a hold - or before deletions removed at all, and those go on the first pass. Every page in one
// pass: a template still held stays in the set, and a page of them must not hide a released one
// behind it. A template still held counts as blocked, never as matched, so a hold that stands for
// months does not bring the job straight back (Exhausted). No audit entry: the deletion was
// audited (`template.deleted`), and so is the release that lets it go.
func (h RunRetention) sweepDeletedTemplates(ctx context.Context, started time.Time, deleted repository.DeletedTemplates, table string) (Outcome, error) {
	if deleted == nil {
		return Outcome{}, nil
	}
	holds, err := h.Purger.Holds.Active(ctx)
	if err != nil {
		return Outcome{}, err
	}
	if _, held := holds.OnTenant(); held {
		return Outcome{}, nil
	}

	outcome := Outcome{}
	batch := h.Purger.BatchSize
	var after shared.ID
	for {
		page, err := deleted.Deleted(ctx, after, batch)
		if err != nil {
			return outcome, err
		}
		if len(page) == 0 {
			break
		}
		released := make([]shared.ID, 0, len(page))
		for _, template := range page {
			if _, held := holds.Blocking(domain.TemplateTarget(template.ScopeID, template.HubID)); held {
				outcome.blocked(domain.BlockedByLegalHold)
				continue
			}
			released = append(released, template.ID)
		}
		removed, err := deleted.Remove(ctx, released)
		if err != nil {
			return outcome, err
		}
		removals := make([]domain.Removal, 0, len(removed))
		for _, id := range removed {
			removals = append(removals, domain.Removal{
				Entity: table, EntityID: id, Reason: domain.DeletedByRetention,
			})
		}
		if err := h.Purger.record(ctx, removals, started); err != nil {
			return outcome, err
		}
		outcome.Matched += len(removed)
		outcome.Removed += len(removed)

		if len(page) < batch {
			break
		}
		after = page[len(page)-1].ID
	}
	return outcome, nil
}

// templateTable and whiteboardTemplateTable are the templates' tables, in the words the journal
// and the tombstone use.
const (
	templateTable           = "template"
	whiteboardTemplateTable = "whiteboard_template"
)
