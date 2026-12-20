// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package worker

import (
	"context"
	"log/slog"
	"time"

	auditrepo "github.com/Jersyfi/hubtask/core/application/repository/audit"
	streams "github.com/Jersyfi/hubtask/core/application/repository/streams"
	auditservice "github.com/Jersyfi/hubtask/core/application/service/audit"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/mail"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/queue"

	backupservice "github.com/Jersyfi/hubtask/core/application/service/backup"
	quotaservice "github.com/Jersyfi/hubtask/core/application/service/quota"
)

// SchedulerSignals is the slice of the metrics adapter the scheduler uses.
//
// Both of these are measurements of the installation rather than of a process, which is why the
// leader takes them: every replica reporting the same queue depth would leave a dashboard summing
// one number over N instances and calling it a backlog.
type SchedulerSignals interface {
	QueueDepth(ctx context.Context, kind string, pending int64)
	SchedulerTickLag(ctx context.Context, seconds float64)
	// SchedulerTicked is when the leader last ran its duties - alert A-30's number.
	SchedulerTicked(ctx context.Context, at time.Time)
	// BackupLastSuccess is when a target last had a backup that worked - alert A-12's number
	// (observability-reliability.md §10).
	BackupLastSuccess(ctx context.Context, targetID string, at time.Time)
	// BackupCadence is how often a target is owed a backup by its schedules - what A-12 measures
	// the last success against.
	BackupCadence(ctx context.Context, targetID string, every time.Duration)
	// WebhookRetryBacklog is the deliveries waiting out their backoff
	// (observability-reliability.md §4).
	WebhookRetryBacklog(ctx context.Context, waiting int64)
	// PlatformDeadLetters is the installation's deliveries to a purchase platform waiting to be
	// redelivered - alert A-21's number (UC-INS-14).
	PlatformDeadLetters(ctx context.Context, waiting int64)
	// MediaScanHeldWorkspaces is how many workspaces hold uploads a scan has not settled - alert
	// A-23's number (UC-MED-01 check 10).
	MediaScanHeldWorkspaces(ctx context.Context, workspaces int64)
	// JobsPurged counts the finished jobs the leader removed, by terminal state - never a kind's
	// payload or a tenant (rule 10).
	JobsPurged(ctx context.Context, state string, count int64)
	// AuditPartitionsHeld is how many of the trail's months past their period a legal hold keeps
	// whole - for every workspace in them (data-retention.md §3).
	AuditPartitionsHeld(ctx context.Context, months int64)
	// AuditDefaultAgedRows is how many entries in the trail's default partition are past their
	// period: rows no partition drop can reach, which an operator moves out (data-retention.md §3).
	AuditDefaultAgedRows(ctx context.Context, rows int64)
	// OldestTransaction is the age of the database's oldest open transaction - alert A-25's
	// number: vacuum cannot reclaim what changed after it began.
	OldestTransaction(ctx context.Context, seconds float64)
	// DatabaseHorizon is the share of the NOTIFY queue in use and the transaction-ID age vacuum
	// has not frozen - alerts A-36 and A-37: each, at its limit, stops every write - and the
	// database's size on disk, alert A-42's number.
	DatabaseHorizon(ctx context.Context, notifyQueueUsage float64, xidAge, databaseBytes int64)
	// InvalidIndexes is how many indexes PostgreSQL holds invalid - alert A-28's number.
	InvalidIndexes(ctx context.Context, count int64)
	// MailApp is one installation mail app's mailboxes and the failing ones - alert A-29's numbers.
	MailApp(ctx context.Context, app string, connected, failing int64)
	// SAMLCertificatesEnding is the installation's SAML providers by their certificates' end.
	SAMLCertificatesEnding(ctx context.Context, count identity.SAMLCertificateCount)
}

// QuotaCensus counts the workspaces near and at each bounded quota (quota.Census).
type QuotaCensus interface {
	Count(ctx context.Context) (map[string]quotaservice.Band, []quotaservice.Near, error)
}

// QuotaCensusSignals publishes the census: two series per quota, never a tenant.
type QuotaCensusSignals interface {
	QuotaWorkspaces(ctx context.Context, quota string, approaching, atLimit int64)
}

// quotaCensusEvery is how often the census reads every workspace's standing: often enough for a
// 15-minute alert, rarely enough that a count over every workspace is not the leader's whole tick.
const quotaCensusEvery = 5 * time.Minute

// SAMLCertificateEnds counts the installation's SAML providers by their certificates' end.
type SAMLCertificateEnds interface {
	SAMLCertificatesEnding(ctx context.Context) (identity.SAMLCertificateCount, error)
}

// InstallationMailApps answers how the installation's own mail apps fare across workspaces.
type InstallationMailApps interface {
	InstallationApps(ctx context.Context) ([]mail.AppHealth, error)
}

// InvalidIndexes answers how many indexes PostgreSQL holds invalid.
type InvalidIndexes interface {
	InvalidIndexCount(ctx context.Context) (int64, error)
}

// OldestTransactions answers the age of the database's oldest open transaction, in seconds.
type OldestTransactions interface {
	OldestTransactionSeconds(ctx context.Context) (float64, error)
}

// DatabaseHorizons answers the share of the NOTIFY queue in use, the unfrozen transaction-ID age
// and the database's size on disk.
type DatabaseHorizons interface {
	DatabaseHorizon(ctx context.Context) (notifyQueueUsage float64, xidAge, databaseBytes int64, err error)
}

// FinishedJobs removes the jobs whose catalogue period has run out. The queue's own table, read
// and written in the installation's scope: it has no tenant to scope by (multi-tenancy.md §2.1).
type FinishedJobs interface {
	PurgeFinished(ctx context.Context, before time.Time, batch int) (map[string]int, error)
}

// DeadDuties brings duties back from the dead letter (queue.Perpetual), in the installation's
// scope: the job table has no tenant (multi-tenancy.md §2.1).
type DeadDuties interface {
	ReviveDeadDuties(ctx context.Context, kinds []queue.Kind, batch int) (map[queue.Kind]int, error)
}

// deadDutyBatch bounds one revival pass.
const deadDutyBatch = 1_000

// UsageSweep removes the use counts older than the day it is given, inside workspaces and in the
// installation's ledger (multi-tenancy.md §4.3).
type UsageSweep interface {
	SweepUsage(ctx context.Context, before time.Time) (int64, error)
}

// UsageMonths is how long a use count is kept: 13 months, also after the workspace's purge (the
// data catalogue's `usage_record`).
const UsageMonths = 13

// FinishedJobPeriod is how long a finished job is kept: the data catalogue's seven days after
// completion. A payload names people by identifier, which is why the period exists at all.
const FinishedJobPeriod = 7 * 24 * time.Hour

// finishedJobBatch bounds one run of the purge. A backlog clears over hours rather than in one
// statement that holds the leader's tick.
const finishedJobBatch = 10_000

// finishedJobStates are the states the purge reports, so that each has a series from its first run.
var finishedJobStates = []string{"SUCCEEDED", "FAILED", "DEAD_LETTER", "CANCELLED"}

// PlatformDeadLetters answers how many deliveries to a purchase platform wait to be redelivered,
// read from the installation's own table under the system scope.
type PlatformDeadLetters interface {
	DeadLetters(ctx context.Context) (int64, error)
}

// RetryBacklog answers how many jobs of one kind wait for a future moment. One series reads it
// today: a webhook retry is exactly one scheduled job - one attempt, one row - so the queue is
// where hubtask_webhook_retry_backlog is honestly counted, and no tenant-bounded table is crossed.
type RetryBacklog interface {
	ScheduledBacklog(ctx context.Context, kind queue.Kind) (int, error)
}

// UnsettledDuties answers how many keys of one duty kind have work left: an open job, or a dead
// letter no later success of its key settled. A media.scan duty is one per workspace and lives
// exactly while that workspace holds unscanned uploads, so this is the held backlog without
// crossing a tenant-bounded table - and a dead letter waiting for its revival still counts.
type UnsettledDuties interface {
	UnsettledDuties(ctx context.Context, kind queue.Kind) (int, error)
}

// InstanceBackups is the slice of the schedule pass the leader runs: the instance-wide schedules,
// which belong to no tenant and which nothing else can fire.
type InstanceBackups interface {
	Run(ctx context.Context, scope persistence.Scope) (backupservice.PassResult, error)
}

// BackupFreshness answers when each target last had a backup that worked, and how often its
// schedules owe one.
type BackupFreshness interface {
	LastSuccessPerTarget(ctx context.Context) (map[shared.ID]time.Time, error)
	CadencePerTarget(ctx context.Context) (map[shared.ID]time.Duration, error)
}

// EnvironmentOperators is the operator list the installation's environment names.
type EnvironmentOperators interface {
	Apply(ctx context.Context) ([]env.OperatorEntry, error)
}

// AuditPartitions keeps the audit trail's partitions conforming (audit.md §3).
type AuditPartitions interface {
	Ensure(ctx context.Context, month time.Time) (string, error)
}

// Scheduler is the role that may run in several replicas but act in only one (ADR-0008).
//
// It does no work itself beyond deciding what has to happen: everything it decides becomes a job,
// which is what lets the workers scale while the deciding stays single. That split is also what
// keeps the tick short - a leader holding a lock for a long-running task is a leader nobody can
// replace while it holds it.
//
// In 0.1.0 the tick has one duty, and the rest of the schedule - reminders, recurrence,
// retention - registers here as those arrive. The duty it has is not a placeholder: the queue
// depth is the number alert A-06 watches, and it is a property of the installation, so exactly one
// process should be reporting it.
type Scheduler struct {
	Leadership queue.Leadership
	Queue      queue.Queue
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	Signals    SchedulerSignals
	// Quotas counts the workspaces near and at each bounded quota every five minutes, for A-18:
	// the guard's own ratio is written on a create and carries whichever workspace created last.
	// Nil samples nothing.
	Quotas       QuotaCensus
	QuotaSignals QuotaCensusSignals
	// PlatformDeliveries counts the dead letters waiting for a purchase platform. Nil samples
	// nothing: an installation without the feed has none.
	PlatformDeliveries PlatformDeadLetters
	// Kinds are the job kinds this installation knows. They are published at zero when the queue
	// holds none of them, because a gauge that has never been written has no series - and an
	// alert on a backlog that never appears is an alert that reads "no data" and is believed
	// (observability-reliability.md §4, alert A-06). The same reasoning seeds the panic counter.
	Kinds []queue.Kind

	// Backlog is where the webhook retry ladder is counted. Optional, like everything
	// below: a build without it publishes no backlog series rather than a wrong one.
	Backlog RetryBacklog
	// Unsettled is where the workspaces with held uploads are counted. Optional, like Backlog.
	Unsettled UnsettledDuties
	// Transactions answers the oldest open transaction's age. Optional, like Backlog.
	Transactions OldestTransactions
	// Horizon answers the NOTIFY queue's use and the unfrozen transaction-ID age. Optional.
	Horizon DatabaseHorizons
	// Indexes answers the indexes held invalid. Optional, like Backlog.
	Indexes InvalidIndexes
	// MailApps answers the installation mail apps' mailboxes. Optional, like Backlog.
	MailApps InstallationMailApps
	// SAMLProviders answers the SAML providers' certificate ends. Optional, like Backlog.
	SAMLProviders SAMLCertificateEnds

	// InstanceBackups fires the schedules that belong to no tenant. Optional: an installation
	// without it simply never has one, which is the state every installation is in today.
	InstanceBackups InstanceBackups
	// BackupFreshness is the reading behind alert A-12.
	BackupFreshness BackupFreshness
	// AuditPartitions makes sure next month's partition of `audit_log` exists before the first
	// entry of it does, and carries its own policy and its own revokes. Optional, like the two
	// above: an installation without it keeps writing into the default partition, which has both.
	AuditPartitions AuditPartitions
	// StreamPartitions is the same duty for the four monthly streams: activity
	// entries, outbox events, rule runs and the change log. Nil skips, ensureAuditPartitions'
	// contract.
	StreamPartitions streams.Partitions
	// inDefault is which stream months have been reported in the default partition; Run sets it.
	inDefault *reportedMonths
	// OfflineWindow is the installation's offline window (RetentionConfig.TombstoneWindow), the
	// floor of the change log's drop: a month of it falls only once every device that was offline
	// could have pulled it (offline-sync.md §7). Zero leaves the catalogue's default as the
	// floor.
	OfflineWindow time.Duration
	// StreamEvidence records a dropped partition where a per-tenant trail cannot: a partition
	// holds every tenant's rows, so the evidence is the instance journal's (audit.md §6). Nil
	// records nothing.
	StreamEvidence StreamEvidence

	// FinishedJobs removes finished jobs past FinishedJobPeriod, on the first tick of every hour.
	// Nil skips.
	FinishedJobs FinishedJobs
	// DeadDuties revives the dead-lettered jobs of DutyKinds, on the first tick of every hour: a
	// mailbox's poll, a connector's pull or a workspace's sweep that died is a duty nothing else
	// re-seeds, and an outage or a fixed defect must not end it for good. Nil skips.
	DeadDuties DeadDuties
	// DutyKinds are the kinds whose handler is queue.Perpetual.
	DutyKinds []queue.Kind
	// Usage removes the use counts older than UsageMonths, on the first tick of every day. Nil
	// skips.
	Usage UsageSweep
	// AuditTrail lets the trail's months past their period go, on the first tick of every hour,
	// and queues the entry each workspace's own trail gets. Nil skips.
	AuditTrail auditrepo.TrailRetention

	// Operators applies HUBTASK_OPERATORS, on the first tick of every minute: an entry whose account
	// did not exist at start is put into the register once it does (UC-INS-02 check 4). Nil skips.
	Operators EnvironmentOperators

	// SchemaBehind is the runner's: while the database lacks a migration this build embeds, this
	// process neither takes leadership nor keeps it, so the duties fall to an instance whose
	// schema is complete. Nil acts as before.
	SchemaBehind func(ctx context.Context) bool

	// TickInterval is how often the leader looks at the clock. It is also how quickly a standby
	// notices that the leader is gone, because a standby tries the lock on every tick of its own.
	TickInterval time.Duration
}

// Run is the loop. It returns when the context ends, and gives leadership up on the way out so
// that a standby takes over at once rather than waiting for a socket to time out.
func (s Scheduler) Run(ctx context.Context) {
	if err := s.validate(); err != nil {
		slog.ErrorContext(ctx, "the scheduler did not start", slog.String("error", err.Error()))
		return
	}
	defer s.release(ctx)
	s.inDefault = &reportedMonths{}

	slog.InfoContext(ctx, "scheduler ready", slog.Duration("tick_interval", s.TickInterval))

	leading := false
	// The first tick is due immediately, and it is not late.
	due := s.Clock.Now()
	for {
		leading = s.tick(ctx, leading, due)

		due = due.Add(s.TickInterval)
		if !wait(ctx, s.TickInterval) {
			return
		}
	}
}

// tick is one round: confirm or take leadership, and if it is ours, do the duties. It reports
// whether this process is the leader, which is only used to keep the log quiet - the decision
// itself is made against the database every time.
func (s Scheduler) tick(ctx context.Context, wasLeading bool, due time.Time) bool {
	leadingCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	if s.SchemaBehind != nil && s.SchemaBehind(leadingCtx) {
		if wasLeading {
			// Given up rather than kept: a leader that does nothing would keep a complete
			// instance from taking over.
			slog.WarnContext(ctx, "scheduler stands by: the database lacks migrations this build needs")
			s.release(ctx)
		}
		return false
	}

	leading, err := s.Leadership.Confirm(leadingCtx)
	if err != nil {
		slog.WarnContext(ctx, "confirming leadership failed", slog.String("error", shared.AsError(err).Code))
		return false
	}
	if !leading {
		leading, err = s.Leadership.Acquire(leadingCtx)
		if err != nil {
			slog.WarnContext(ctx, "acquiring leadership failed", slog.String("error", shared.AsError(err).Code))
			return false
		}
	}

	switch {
	case leading && !wasLeading:
		slog.InfoContext(ctx, "scheduler is the leader")
	case !leading && wasLeading:
		// The lock was lost rather than given up: the connection carrying it went away. Another
		// instance has it by now, and this one stands by - continuing to act would be exactly the
		// double execution the lock exists to prevent.
		slog.WarnContext(ctx, "scheduler lost leadership and is standing by")
	}
	if !leading {
		return false
	}

	// The lag is measured against when the tick was due, not against the last one: a tick that ran
	// late and then on time again would otherwise look punctual, and what an operator wants to know
	// is whether the schedule is drifting (observability-reliability.md §4).
	if s.Signals != nil {
		lag := s.Clock.Now().Sub(due)
		if lag < 0 {
			lag = 0
		}
		s.Signals.SchedulerTickLag(ctx, lag.Seconds())
		s.Signals.SchedulerTicked(ctx, s.Clock.Now())
	}

	s.sampleQueueDepth(ctx)
	s.sampleRetryBacklog(ctx)
	s.sampleHeldScans(ctx)
	s.sampleOldestTransaction(ctx)
	s.sampleDatabaseHorizon(ctx)
	s.sampleInvalidIndexes(ctx)
	s.sampleMailApps(ctx)
	s.sampleSAMLCertificates(ctx)
	s.sampleQuotaCensus(ctx, due)
	s.samplePlatformDeadLetters(ctx)
	s.fireInstanceBackups(ctx)
	s.sampleBackupFreshness(ctx)
	s.ensureAuditPartitions(ctx)
	s.ensureStreamPartitions(ctx)
	s.dropAgedStreamPartitions(ctx)
	s.applyOperators(ctx, due)
	s.reviveDeadDuties(ctx, due)
	s.purgeFinishedJobs(ctx, due)
	s.sweepUsage(ctx, due)
	s.dropAgedAuditPartitions(ctx, due)
	return true
}

// auditPeriodDays is the catalogue's audit period, the floor of the trail's horizon: the longest
// period a workspace configured raises it, nothing lowers it.
func auditPeriodDays() int {
	if kind, known := lifecycle.FindKind(lifecycle.KindAudit); known {
		return kind.DefaultDays
	}
	return 0
}

// dropAgedAuditPartitions keeps the trail for its period and no longer (audit.md §3): whole months
// go, a hold keeps a month for every workspace in it, and each workspace that had entries in a
// month that went gets an entry in its own trail - queued in the transaction that dropped it, so a
// month never goes unrecorded. The instance journal gets the drop's total afterwards, as a stream
// drop's does.
func (s Scheduler) dropAgedAuditPartitions(ctx context.Context, due time.Time) {
	if s.AuditTrail == nil {
		return
	}
	if due.Truncate(time.Hour).Equal(due.Add(-s.TickInterval).Truncate(time.Hour)) {
		return
	}
	dutyCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	s.moveStrayAuditMonth(ctx, dutyCtx)

	var drops []auditrepo.TrailDrop
	err := s.UnitOfWork.Within(dutyCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		if drops, err = s.AuditTrail.DropAged(txCtx, auditPeriodDays()); err != nil {
			return err
		}
		for _, drop := range drops {
			if drop.Outcome != auditrepo.TrailDropped || drop.Workspace.IsZero() {
				continue
			}
			removal := auditservice.TrailRemoval{
				TenantID: drop.Workspace, Partition: drop.Partition,
				Month: drop.Month.Format("2006-01"), Entries: drop.Entries,
			}
			if _, err := s.Queue.Enqueue(txCtx, queue.Request{
				Kind: queue.KindAuditTrailRemoved, TenantID: drop.Workspace,
				DedupeKey: "trail-removed:" + drop.Partition + ":" + drop.Workspace.String(),
				Payload:   removal.Payload(),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "aged audit partitions could not be dropped", slog.String("error", shared.AsError(err).Code))
		}
		return
	}

	var held, defaultAged int64
	totals := map[string]int64{}
	for _, drop := range drops {
		switch drop.Outcome {
		case auditrepo.TrailDropped:
			totals[drop.Partition] += drop.Entries
		case auditrepo.TrailHeld:
			held++
		case auditrepo.TrailDefaultAged:
			defaultAged = drop.Entries
		case auditrepo.TrailUnreadable:
			slog.WarnContext(ctx, "the trail's months were not dropped: the database owner cannot read across workspaces")
		}
	}
	for partition, entries := range totals {
		slog.InfoContext(ctx, "an aged audit partition was dropped",
			slog.String("partition", partition), slog.Int64("rows", entries))
		if s.StreamEvidence == nil {
			continue
		}
		if err := s.StreamEvidence.PartitionDropped(dutyCtx, "audit_log", partition, entries); err != nil {
			slog.WarnContext(ctx, "a partition drop could not be evidenced",
				slog.String("partition", partition), slog.String("error", shared.AsError(err).Code))
		}
	}
	if s.Signals != nil {
		s.Signals.AuditPartitionsHeld(ctx, held)
		s.Signals.AuditDefaultAgedRows(ctx, defaultAged)
	}
}

// moveStrayAuditMonth moves one month of entries out of the trail's catch-all partition into the
// month's own (RB-A34), before the drop, so that an aged month then goes whole like any other. In
// a transaction of its own: the move holds the lock every audit write waits on until it commits,
// about 80 ms for 10,000 entries. A month a gone workspace's entry keeps is recorded as left over
// and skipped from then on; the gauge and A-34 stay up for it.
func (s Scheduler) moveStrayAuditMonth(ctx, dutyCtx context.Context) {
	var move auditrepo.TrailMove
	err := s.UnitOfWork.Within(dutyCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		move, err = s.AuditTrail.MoveDefaultMonth(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "a stray month of the trail could not be moved", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	month := slog.String("month", move.Month.Format("2006-01"))
	switch move.Outcome {
	case auditrepo.TrailMoved:
		slog.InfoContext(ctx, "a stray month of the trail moved into its partition", month, slog.Int64("rows", move.Entries))
		if s.StreamEvidence != nil {
			err = s.StreamEvidence.DefaultMonthMoved(dutyCtx, "audit_log", move.Month, move.Entries)
		}
	case auditrepo.TrailLeftOver:
		slog.WarnContext(ctx, "a stray month of the trail is left over: an entry of a workspace that no longer exists keeps it",
			month, slog.String("outcome", move.Outcome))
		if s.StreamEvidence != nil {
			err = s.StreamEvidence.DefaultMonthLeftOver(dutyCtx, "audit_log", move.Month)
		}
	}
	if err != nil {
		slog.WarnContext(ctx, "a stray month's move could not be evidenced", month, slog.String("error", shared.AsError(err).Code))
	}
}

// reviveDeadDuties puts dead-lettered duties back to work: hourly and stateless, like the purge,
// before it, so a duty dead for a week is revived rather than purged. Each revival doubles the
// next wait (an hour to a day), so a duty that fails for good costs a few attempts a day; the
// dead letter's alert (A-07) still fires each time it dies.
func (s Scheduler) reviveDeadDuties(ctx context.Context, due time.Time) {
	if s.DeadDuties == nil || len(s.DutyKinds) == 0 {
		return
	}
	if due.Truncate(time.Hour).Equal(due.Add(-s.TickInterval).Truncate(time.Hour)) {
		return
	}
	dutyCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	var revived map[queue.Kind]int
	err := s.UnitOfWork.Within(dutyCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		revived, err = s.DeadDuties.ReviveDeadDuties(txCtx, s.DutyKinds, deadDutyBatch)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "dead duties could not be revived", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	for kind, count := range revived {
		slog.WarnContext(ctx, "dead duties revived", slog.String("kind", string(kind)), slog.Int("count", count))
	}
}

// purgeFinishedJobs keeps the catalogue's promise for the queue's own rows: a finished job goes
// seven days after it ended, whatever its state. Hourly and stateless - the first tick of each
// hour - so a new leader keeps the pace and an idle installation pays one bounded statement an
// hour. A dead letter goes too: A-07 fired when it arrived, a week before (RB-A07).
func (s Scheduler) purgeFinishedJobs(ctx context.Context, due time.Time) {
	if s.FinishedJobs == nil {
		return
	}
	if due.Truncate(time.Hour).Equal(due.Add(-s.TickInterval).Truncate(time.Hour)) {
		return
	}
	dutyCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	var purged map[string]int
	err := s.UnitOfWork.Within(dutyCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		purged, err = s.FinishedJobs.PurgeFinished(txCtx, s.Clock.Now().Add(-FinishedJobPeriod), finishedJobBatch)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "finished jobs could not be purged", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	if s.Signals == nil {
		return
	}
	for _, state := range finishedJobStates {
		s.Signals.JobsPurged(ctx, state, int64(purged[state]))
	}
}

// sweepUsage keeps the catalogue's 13 months for the use counts: daily and stateless - the first
// tick of each UTC day - so a new leader keeps the pace, in the installation's scope, where the one
// door that reaches every workspace's counts answers.
func (s Scheduler) sweepUsage(ctx context.Context, due time.Time) {
	if s.Usage == nil {
		return
	}
	day := 24 * time.Hour
	if due.UTC().Truncate(day).Equal(due.Add(-s.TickInterval).UTC().Truncate(day)) {
		return
	}
	dutyCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()
	before := s.Clock.Now().UTC().Truncate(day).AddDate(0, -UsageMonths, 0)
	err := s.UnitOfWork.Within(dutyCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		_, err := s.Usage.SweepUsage(txCtx, before)
		return err
	})
	if err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "the use counts could not be swept", slog.String("error", shared.AsError(err).Code))
	}
}

// sampleQuotaCensus publishes how many workspaces stand near and at each quota (A-18), on the
// first tick of every five minutes - stateless, so a new leader keeps the pace.
func (s Scheduler) sampleQuotaCensus(ctx context.Context, due time.Time) {
	if s.Quotas == nil || s.QuotaSignals == nil {
		return
	}
	if due.Truncate(quotaCensusEvery).Equal(due.Add(-s.TickInterval).Truncate(quotaCensusEvery)) {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, 4*bookkeepingTimeout)
	defer cancel()
	bands, _, err := s.Quotas.Count(sampleCtx)
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "the quota census failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	for quota, band := range bands {
		s.QuotaSignals.QuotaWorkspaces(ctx, quota, band.Approaching, band.AtLimit)
	}
}

// applyOperators is HUBTASK_OPERATORS again, on the first tick of each minute - stateless, so a new
// leader keeps the pace: the list is short and a pass adds nothing that is already there, but a pass
// every ten seconds would still be a pass nobody needs.
func (s Scheduler) applyOperators(ctx context.Context, due time.Time) {
	if s.Operators == nil {
		return
	}
	if due.Truncate(time.Minute).Equal(due.Add(-s.TickInterval).Truncate(time.Minute)) {
		return
	}
	passCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()
	if _, err := s.Operators.Apply(passCtx); err != nil && ctx.Err() == nil {
		slog.WarnContext(ctx, "the operators named in the environment could not be applied",
			slog.String("error", shared.AsError(err).Code))
	}
}

// fireInstanceBackups is the leader's one duty beyond measurement.
//
// An instance-wide backup schedule - `scope_kind = 'INSTANCE'`, `tenant_id IS NULL`, which
// `0001_init`'s check constraint ties together - is not a tenant's work at all, so nothing seeds a
// job for it and the index `backup_schedule_due_idx ON (next_run_at) WHERE enabled` exists for a
// leader to read. That is a legitimate leader duty and the first one this scheduler has beyond
// sampling. It is emphatically **not** a licence to enumerate tenants: every tenant-scoped schedule
// is fired by that tenant's own poller, seeded by the write that created it, and this pass cannot
// see one even if it wanted to.
//
// It cannot, and the reason is worth writing down where the code is. The pass runs under a system
// scope, which sets an empty tenant context; every tenant-scoped table compares `tenant_id =
// current_tenant_id()` and NULL matches nothing, so the only rows this could reach are the ones
// with no tenant. Where there are none, this duty is correct, cheap, and finds nothing - which is
// the honest state rather than a stub.
func (s Scheduler) fireInstanceBackups(ctx context.Context) {
	if s.InstanceBackups == nil {
		return
	}
	passCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	result, err := s.InstanceBackups.Run(passCtx, persistence.SystemScope())
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "the instance-wide backup schedules could not be read",
				slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	if result.Started > 0 {
		slog.InfoContext(ctx, "instance-wide backups started", slog.Int("count", result.Started))
	}
}

// ensureAuditPartitions is the leader's second real duty, and it is a correctness matter rather
// than housekeeping (audit.md §3).
//
// A partition of `audit_log` does not inherit the parent's row level security policy when it is
// addressed directly, and `REVOKE UPDATE, DELETE, TRUNCATE` on the parent does not reach it either
// - both measured and written down in `0001_init`. A partition created without them is a
// cross-tenant leak with a date on it, and an audit trail the application role can rewrite.
//
// The leader's rather than a tenant's, because a partition belongs to the installation: it covers
// every tenant's entries, and nothing in this system may enumerate tenants anyway. Next month as
// well as this one, so that the partition exists before the first entry of it does - a month whose
// entries have already gone into the default partition cannot be split out afterwards, and the duty
// says so by answering an empty name rather than by failing every minute.
//
// In the steady state it reads the catalogue and writes nothing, which is what makes it safe to run
// on every tick.
func (s Scheduler) ensureAuditPartitions(ctx context.Context) {
	if s.AuditPartitions == nil {
		return
	}
	dutyCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	for _, month := range thisMonthAndNext(s.Clock.Now()) {
		name, err := s.AuditPartitions.Ensure(dutyCtx, month)
		if err != nil {
			if ctx.Err() == nil {
				slog.WarnContext(ctx, "the audit partition could not be ensured",
					slog.String("month", month.Format("2006-01")),
					slog.String("error", shared.AsError(err).Code))
			}
			return
		}
		if name == "" {
			slog.InfoContext(ctx, "the audit entries of that month are in the default partition",
				slog.String("month", month.Format("2006-01")))
		}
	}
}

// thisMonthAndNext counts from the first of the month: AddDate on the 31st overflows a short month,
// so 31 October plus one month would be December and November never ensured ahead.
func thisMonthAndNext(now time.Time) []time.Time {
	now = now.UTC()
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	return []time.Time{first, first.AddDate(0, 1, 0)}
}

// ensureStreamPartitions is the audit duty for the four partitioned streams:
// activity_entry, outbox_event, rule_run and change_log get this month and next kept existing, policies and
// grants repaired - ensureAuditPartitions' reasoning verbatim, over ensure_stream_partition.
func (s Scheduler) ensureStreamPartitions(ctx context.Context) {
	if s.StreamPartitions == nil {
		return
	}
	dutyCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	months := thisMonthAndNext(s.Clock.Now())
	for _, table := range streams.Tables() {
		for _, month := range months {
			name, err := s.StreamPartitions.Ensure(dutyCtx, table, month)
			if err != nil {
				if ctx.Err() == nil {
					slog.WarnContext(ctx, "a stream partition could not be ensured",
						slog.String("table", table),
						slog.String("month", month.Format("2006-01")),
						slog.String("error", shared.AsError(err).Code))
				}
				return
			}
			if name == "" && s.inDefault.firstTime(table, month) {
				slog.InfoContext(ctx, "the stream's month is in the default partition",
					slog.String("table", table),
					slog.String("month", month.Format("2006-01")))
			}
		}
	}
}

// reportedMonths keeps a state that holds for a whole month from being logged on every tick. Only
// the loop's own goroutine touches it, one tick after another.
type reportedMonths struct{ seen map[string]bool }

// firstTime is true once per table and month; a nil set (a tick outside Run) always reports.
func (r *reportedMonths) firstTime(table string, month time.Time) bool {
	if r == nil {
		return true
	}
	key := table + " " + month.Format("2006-01")
	if r.seen[key] {
		return false
	}
	if r.seen == nil {
		r.seen = map[string]bool{}
	}
	r.seen[key] = true
	return true
}

// StreamEvidence is the instance journal's slice the drop duty writes through.
type StreamEvidence interface {
	PartitionDropped(ctx context.Context, table, partition string, rows int64) error
	// DefaultMonthMoved and DefaultMonthLeftOver record a move out of the trail's catch-all
	// partition; a month recorded as left over is skipped by the next moves.
	DefaultMonthMoved(ctx context.Context, table string, month time.Time, rows int64) error
	DefaultMonthLeftOver(ctx context.Context, table string, month time.Time) error
}

// dropAgedStreamPartitions is the retention half of the stream duty: an aged-out month of a
// partitioned stream is a dropped partition, not a million-row DELETE. The leader's act, not a tenant
// sweep's - a partition holds every tenant's rows, and the drop function holds a month back
// until every tenant's configured retention for the kind has passed. The tenant sweeps keep
// deleting rows inside the newest months exactly as before; what changes is that a month whose
// every row has aged out for everybody falls in one catalog act.
func (s Scheduler) dropAgedStreamPartitions(ctx context.Context) {
	if s.StreamPartitions == nil {
		return
	}
	dutyCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	for _, table := range streams.Tables() {
		defaultDays := s.floorOf(table)
		if defaultDays <= 0 {
			continue
		}
		dropped, err := s.StreamPartitions.DropAged(dutyCtx, table, defaultDays)
		if err != nil {
			if ctx.Err() == nil {
				slog.WarnContext(ctx, "aged stream partitions could not be dropped",
					slog.String("table", table),
					slog.String("error", shared.AsError(err).Code))
			}
			return
		}
		for _, fell := range dropped {
			slog.InfoContext(ctx, "an aged stream partition was dropped",
				slog.String("table", table),
				slog.String("partition", fell.Name),
				slog.Int64("rows", fell.Rows))
			if s.StreamEvidence == nil {
				continue
			}
			if err := s.StreamEvidence.PartitionDropped(dutyCtx, table, fell.Name, fell.Rows); err != nil {
				slog.WarnContext(ctx, "a partition drop could not be evidenced",
					slog.String("partition", fell.Name),
					slog.String("error", shared.AsError(err).Code))
			}
		}
	}
}

// floorOf is the stream's drop floor: the catalogue's default, and for the change log the
// installation's offline window when that is longer - the window is one value, and a month of
// the change log falling inside it would let a device that was offline recreate what was deleted.
func (s Scheduler) floorOf(table string) int {
	days := streams.DefaultDays(table)
	if table != streams.ChangeLog || s.OfflineWindow <= 0 {
		return days
	}
	window := int(s.OfflineWindow / (24 * time.Hour))
	if s.OfflineWindow%(24*time.Hour) != 0 {
		window++
	}
	return max(days, window)
}

// sampleBackupFreshness publishes when each target last had a backup that worked - the number alert
// A-12 watches (observability-reliability.md §10).
//
// The leader takes it for the reason it takes the queue depth: it is a measurement of the
// installation rather than of a process, and every replica reporting the same value would leave a
// dashboard summing one number over N instances.
//
// A target that has never had a successful backup is absent rather than zero. A gauge of zero reads
// as 1970 on every dashboard, which is an alert that fires for a target nobody has ever backed up -
// true, but not what A-12 means, and the `/meta/health` warning already says that one.
func (s Scheduler) sampleBackupFreshness(ctx context.Context) {
	if s.Signals == nil || s.BackupFreshness == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	moments, err := s.BackupFreshness.LastSuccessPerTarget(sampleCtx)
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the backup freshness failed",
				slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	for targetID, at := range moments {
		s.Signals.BackupLastSuccess(ctx, targetID.String(), at)
	}
	cadences, err := s.BackupFreshness.CadencePerTarget(sampleCtx)
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the backup cadence failed",
				slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	for targetID, every := range cadences {
		s.Signals.BackupCadence(ctx, targetID.String(), every)
	}
}

// sampleQueueDepth publishes the backlog per job kind.
func (s Scheduler) sampleQueueDepth(ctx context.Context) {
	if s.Signals == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	var depths []queue.Depth
	err := s.UnitOfWork.WithinReadOnly(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		depths, err = s.Queue.Depth(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the queue depth failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}

	measured := map[queue.Kind]bool{}
	for _, depth := range depths {
		measured[depth.Kind] = true
		s.Signals.QueueDepth(ctx, depth.Kind.String(), int64(depth.Pending))
	}
	// A kind with nothing waiting is not absent from the queue - it is empty, and that is the
	// state an operator most wants to be able to see.
	for _, kind := range s.Kinds {
		if !measured[kind] {
			s.Signals.QueueDepth(ctx, kind.String(), 0)
		}
	}
}

// sampleOldestTransaction publishes how long the oldest open transaction has run (A-25). A backup's
// or an export's snapshot held for hours is the usual one, and the cost is invisible until the
// tables have bloated: vacuum keeps every row version that snapshot might still read.
func (s Scheduler) sampleOldestTransaction(ctx context.Context) {
	if s.Signals == nil || s.Transactions == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()
	var seconds float64
	// On the primary, never a replica: a replica's sessions are not the ones that pin its vacuum.
	err := s.UnitOfWork.Within(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		seconds, err = s.Transactions.OldestTransactionSeconds(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the oldest transaction failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	s.Signals.OldestTransaction(ctx, seconds)
}

// sampleDatabaseHorizon publishes how close the database is to the two limits that stop every
// write (A-36, A-37): a NOTIFY queue a stuck listener filled fails each notifying transaction at
// commit, and an unfrozen transaction-ID age near two billion makes PostgreSQL refuse writes.
func (s Scheduler) sampleDatabaseHorizon(ctx context.Context) {
	if s.Signals == nil || s.Horizon == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()
	var usage float64
	var age, size int64
	// On the primary: its queue is the one writers notify into.
	err := s.UnitOfWork.Within(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		usage, age, size, err = s.Horizon.DatabaseHorizon(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the database's horizon failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	s.Signals.DatabaseHorizon(ctx, usage, age, size)
}

// sampleInvalidIndexes publishes how many indexes are invalid (A-28): an interrupted concurrent
// build leaves one that every write maintains, no query uses and, if unique, nothing enforces.
func (s Scheduler) sampleInvalidIndexes(ctx context.Context) {
	if s.Signals == nil || s.Indexes == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()
	var count int64
	err := s.UnitOfWork.WithinReadOnly(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		count, err = s.Indexes.InvalidIndexCount(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "counting the invalid indexes failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	s.Signals.InvalidIndexes(ctx, count)
}

// sampleMailApps publishes each installation mail app's mailboxes and failing ones (A-29): when an
// app's secret runs out every workspace's mailbox on it fails, and only the operator can fix it.
func (s Scheduler) sampleMailApps(ctx context.Context) {
	if s.Signals == nil || s.MailApps == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()
	var apps []mail.AppHealth
	err := s.UnitOfWork.WithinReadOnly(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		apps, err = s.MailApps.InstallationApps(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "counting the installation's mail apps failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	for _, app := range apps {
		s.Signals.MailApp(ctx, app.App, app.Connected, app.Failing)
	}
}

// sampleSAMLCertificates publishes how many workspaces' SAML sign-in ends soon or has ended
// (identity.md §26.1): each workspace's administrators are told, and the operator sees the sum.
func (s Scheduler) sampleSAMLCertificates(ctx context.Context) {
	if s.Signals == nil || s.SAMLProviders == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()
	var count identity.SAMLCertificateCount
	err := s.UnitOfWork.WithinReadOnly(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		count, err = s.SAMLProviders.SAMLCertificatesEnding(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "counting the SAML certificates' ends failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	s.Signals.SAMLCertificatesEnding(ctx, count)
}

// sampleRetryBacklog publishes the webhook retries waiting out their backoff. The queue depth
// above counts what is due; what this adds is the ladder - deliveries that failed and wait for
// their next rung, which is the number that says a target is down before the dead letters do.
func (s Scheduler) sampleRetryBacklog(ctx context.Context) {
	if s.Signals == nil || s.Backlog == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	var waiting int
	err := s.UnitOfWork.WithinReadOnly(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		waiting, err = s.Backlog.ScheduledBacklog(txCtx, queue.KindWebhookDeliver)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the retry backlog failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	s.Signals.WebhookRetryBacklog(ctx, int64(waiting))
}

// sampleHeldScans publishes the workspaces whose uploads wait for a scan. Unsettled duties rather
// than due jobs: the job is due for a moment every five minutes, and a gauge falling to zero then
// would reset A-23's waiting period each time; a dead letter counts until its revival settles it,
// or A-23 would resolve while the files stay held.
func (s Scheduler) sampleHeldScans(ctx context.Context) {
	if s.Signals == nil || s.Unsettled == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	var open int
	err := s.UnitOfWork.WithinReadOnly(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		open, err = s.Unsettled.UnsettledDuties(txCtx, queue.KindMediaScan)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the held uploads failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	s.Signals.MediaScanHeldWorkspaces(ctx, int64(open))
}

// samplePlatformDeadLetters publishes the dead letters waiting for a purchase platform. Sampled
// rather than counted when they happen: the gauge has to say how many wait now, after a
// redelivery and after a restart alike, for A-21 to resolve when they are gone and not before.
func (s Scheduler) samplePlatformDeadLetters(ctx context.Context) {
	if s.Signals == nil || s.PlatformDeliveries == nil {
		return
	}
	sampleCtx, cancel := context.WithTimeout(ctx, bookkeepingTimeout)
	defer cancel()

	var waiting int64
	err := s.UnitOfWork.WithinReadOnly(sampleCtx, persistence.SystemScope(), func(txCtx context.Context) error {
		var err error
		waiting, err = s.PlatformDeliveries.DeadLetters(txCtx)
		return err
	})
	if err != nil {
		if ctx.Err() == nil {
			slog.WarnContext(ctx, "sampling the platform's dead letters failed", slog.String("error", shared.AsError(err).Code))
		}
		return
	}
	s.Signals.PlatformDeadLetters(ctx, waiting)
}

// release gives leadership up on the way out.
//
// It strips the cancellation from the loop's context rather than taking a fresh one: the context
// that arrives here is the one that just ended, and a release that cannot reach the database is
// the difference between a standby taking over now and one taking over when the socket dies. What
// is kept is everything else the context carries - the trace, the request identifiers - because
// this is still the same shutdown.
func (s Scheduler) release(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), bookkeepingTimeout)
	defer cancel()

	if err := s.Leadership.Release(ctx); err != nil {
		slog.WarnContext(ctx, "releasing leadership failed", slog.String("error", shared.AsError(err).Code))
	}
}

func (s Scheduler) validate() error {
	switch {
	case s.Leadership == nil || s.Queue == nil || s.UnitOfWork == nil || s.Clock == nil:
		return shared.ErrInternal.WithDetail("queue.scheduler_incomplete")
	case s.TickInterval <= 0:
		return shared.ErrInternal.WithDetail("queue.tick_interval_invalid")
	}
	return nil
}
