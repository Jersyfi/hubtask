// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package backup

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/Jersyfi/hubtask/core/application/archive"
	repository "github.com/Jersyfi/hubtask/core/application/repository/backup"
	lifecyclerepo "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	"github.com/Jersyfi/hubtask/core/application/service/platform"
	"github.com/Jersyfi/hubtask/core/domain/event"
	domain "github.com/Jersyfi/hubtask/core/domain/model/backup"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/backupstorage"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/crypto"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

// SafetyBackup takes the copy §8.3 step 4 asks for before a destructive mode.
//
// An interface rather than the performer itself, so that the restore can be tested without a
// backup target underneath it - and so that the ordering the step is about, the copy *before* the
// destruction, is visible as a call rather than buried in a struct.
type SafetyBackup interface {
	Perform(ctx context.Context, in PerformInput) (domain.Run, error)
}

// Applier performs one restore, end to end (backup-restore.md §8.3).
//
// The procedure of §8.3 is a checklist and this follows it in order: pre-check, dry run with a
// report, the confirmation and the step-up (which the use case has already refused without), the
// safety copy, execution in batches, and then the follow-up. Each step is a method, and the order
// they are called in is the order the document lists them.
type Applier struct {
	Restores  repository.Restores
	Targets   repository.Targets
	Import    repository.Import
	Journal   repository.Journal
	Opener    backupstorage.Opener
	Encryptor crypto.Encryptor
	Keys      crypto.KeyMaterialiser
	// Deriver turns the passphrase a restore holds into the key of an archive encrypted to one.
	Deriver crypto.KeyDeriver
	Cipher  crypto.StreamCipher
	Objects storage.ObjectStore
	// Holds are the workspace's legal holds in force. A replace reads them in the transaction that
	// empties the workspace, under the shared hold lock, and refuses while any stands
	// (backup-restore.md §8.2): a hold placed after the request is met here.
	Holds lifecyclerepo.LegalHolds
	// Safety takes the copy before a destructive mode. Optional: an installation with no target
	// to write it to refuses the destructive mode rather than proceeding without the copy.
	Safety     SafetyBackup
	UnitOfWork persistence.UnitOfWork
	// Epochs is the workspace's synchronisation epoch (backup-restore.md §12 B-5): a
	// restore into an existing workspace advances it as it succeeds, in the same transaction, so
	// that every cursor minted before is refused and the devices resynchronise by themselves -
	// the rows a restore wrote are in no change log entry. A restore into a new workspace advances
	// nothing: no device holds its cursor yet.
	Epochs EpochAdvancer
	// Platform tells a purchase platform a workspace was restored in place, or created by a
	// restore into a new one (multi-tenancy.md §4.3). Its zero value tells nobody.
	Platform platform.Recorder
	Clock    clock.Clock
	IDs      clock.IDGenerator
	// Clocks re-arm the durable timers of what a restore wrote: the archive carries no timers
	// (§8.4), so a goal, an approval or a page review it brought back would otherwise never fire.
	Clocks []ClockRearmer
	// Live are the live documents of the pages and boards a restore writes into a living workspace;
	// nil starts none anew.
	Live LiveDocuments
	// SchemaVersion is the migration this build stands at. An archive from a newer one is refused
	// rather than half-read: a restore migrates upwards and cannot go the other way.
	SchemaVersion string
	// Batch is how many records one transaction writes. §8.3 asks for "rollback within a
	// transaction per batch size", which is what this is: a cancelled restore loses the batch in
	// flight and keeps everything before it.
	Batch int
}

// ClockRearmer arms again, from the records a restore wrote, the clocks of one purpose in the
// workspace the transaction is in.
type ClockRearmer interface {
	Rearm(ctx context.Context, tenant shared.ID) error
}

// LiveDocuments is what a restore asks of the live documents (offline-sync.md §13).
type LiveDocuments interface {
	// Reset starts a page's or a board's document anew, in the transaction that wrote its owner.
	Reset(ctx context.Context, ref realtime.Ref, cause realtime.Cause) error
	// KeepsGenerations reports whether a document written now has a generation.
	KeepsGenerations(ctx context.Context) (bool, error)
}

// EpochAdvancer is the slice of the synchronisation epoch a restore moves.
type EpochAdvancer interface {
	Advance(ctx context.Context) (int64, error)
}

// DefaultRestoreBatch is how many records one transaction writes unless the installation says
// otherwise. Large enough that a tenant is not written in thousands of transactions, small enough
// that a cancellation costs a fraction of a second's work.
const DefaultRestoreBatch = 200

// ApplyInput is one restore, as the job's payload describes it.
type ApplyInput struct {
	RestoreID shared.ID
	// TenantID is the tenant that asked, which is the one the run row lives in.
	TenantID shared.ID
	// Report is how far along the restore is, between 0 and 1. It may be nil, and losing a
	// progress reading is never a reason to fail a restore.
	Report func(fraction float64)
}

// Apply runs one restore and records what it did.
//
// The outcome is recorded whichever way it came out, including a refusal: a run left RUNNING would
// hold the tenant's restore lock until somebody noticed, and "what happened to the restore I
// started" is a question the row has to answer.
func (a Applier) Apply(ctx context.Context, in ApplyInput) (domain.Report, error) {
	ready, err := a.claim(ctx, in)
	if err != nil {
		return domain.Report{}, err
	}

	report, err := a.run(ctx, in, ready)
	if err != nil {
		// The report goes in with the failure. A restore that got through half the archive and
		// then lost its worker has an account of that half, and throwing it away would make the
		// next attempt's report describe a fraction of what was done.
		if closing := a.fail(ctx, in, report, err); closing != nil {
			return domain.Report{}, closing
		}
		return domain.Report{}, err
	}
	return report, a.succeed(ctx, in, report, ready)
}

// claimed is everything the restore needs, read once.
type claimed struct {
	restore domain.Restore
	store   backupstorage.Store
	// into is the tenant the rows land in: the target tenant, which differs from the asking one
	// only for NEW_TENANT.
	into        persistence.Scope
	safetyRunID shared.ID
	// passphrase is the sealed passphrase the run holds, zero where it was asked without one.
	passphrase crypto.Sealed
}

// claim takes the tenant's restore lock and reads the run's surroundings, in one short
// transaction.
func (a Applier) claim(ctx context.Context, in ApplyInput) (claimed, error) {
	var out claimed
	asking := persistence.Scope{TenantID: in.TenantID}

	err := a.UnitOfWork.Within(ctx, asking, func(ctx context.Context) error {
		got, err := a.Restores.Claim(ctx, in.RestoreID, a.Clock.Now())
		if err != nil {
			return err
		}
		if !got {
			// Another restore holds the tenant, or this one is already over. Neither is a failure
			// to retry into: the work the caller asked for is either happening or finished.
			return shared.ErrConflict.WithDetail(domain.CodeRestoreTargetBusy).
				WithParams(map[string]string{"restore_id": in.RestoreID.String()})
		}

		restore, err := a.Restores.Find(ctx, in.RestoreID)
		if err != nil {
			return err
		}
		out.restore = restore
		out.safetyRunID = restore.SafetyRunID
		if out.passphrase, err = a.Restores.Passphrase(ctx, in.RestoreID); err != nil {
			return err
		}

		target, err := a.Targets.Find(ctx, restore.TargetID)
		if err != nil {
			return err
		}
		sealed, err := a.Targets.Credential(ctx, restore.TargetID)
		if err != nil {
			return err
		}
		credentials, err := unsealCredentials(ctx, a.Encryptor, restore.TargetID, sealed)
		if err != nil {
			return err
		}
		out.store, err = a.Opener.Open(ctx, backupstorage.Spec{
			Kind: target.Kind, Config: target.Config, Credentials: credentials,
		})
		return err
	})
	if err != nil {
		return claimed{}, err
	}

	// The tenant the rows land in. For NEW_TENANT it is one that did not exist when the restore
	// was asked for, and the elevation is safe because the identifier was minted by the use case
	// rather than supplied by the caller: there is nothing of anybody else's under it.
	out.into = persistence.Scope{TenantID: out.restore.TenantID}
	if out.restore.TenantID.IsZero() {
		out.into = asking
	}
	return out, nil
}

// run is §8.3 in order.
func (a Applier) run(ctx context.Context, in ApplyInput, ready claimed) (domain.Report, error) {
	reader := archive.NewReader(ready.store, a.Cipher)

	// Opened here rather than at the claim, so that a passphrase that no longer opens fails the
	// run, and the run's end empties it.
	passphrase, err := heldPassphrase(ctx, a.Encryptor, ready.passphrase, in.RestoreID)
	if err != nil {
		return domain.Report{}, err
	}
	given := ArchivePassphrase{Deriver: a.Deriver, Passphrase: passphrase}
	chain, keys, err := a.precheck(ctx, reader, ready.restore, in.TenantID, given)
	if err != nil {
		return domain.Report{}, err
	}

	plan := plan{
		restore: ready.restore, chain: chain, keys: keys,
		reader: reader, scope: ready.into, asker: in.TenantID, report: in.Report,
		progress: func(ctx context.Context, report domain.Report, decided map[string]int) error {
			return a.Restores.RecordProgress(ctx, ready.restore.ID, report, decided)
		},
		// NEW_TENANT copies a workspace whose rows still live in this installation, and every
		// identity in the schema is a global one - so the copy derives a new identity for every
		// row and follows the references, the way DUPLICATE does for a collision. Without this the
		// first insert collides with the source.
		remapAll: ready.restore.Mode == domain.RestoreNewTenant,
	}

	// A dry run and an INSPECT are the same thing said twice: INSPECT is the mode that cannot
	// write, and `dry_run` is the flag that says not to. Either way nothing below opens a writing
	// transaction, which is what makes "changes nothing" a property of the code rather than a
	// promise.
	plan.dry = ready.restore.DryRun || !ready.restore.Mode.Writes()

	if !plan.dry && ready.restore.Mode == domain.RestoreNewTenant {
		if err := a.assertFresh(ctx, ready.into); err != nil {
			return domain.Report{}, err
		}
	}
	if !plan.dry && ready.restore.Mode.Destructive() {
		if err := a.takeSafetyCopy(ctx, in, &ready); err != nil {
			return domain.Report{}, err
		}
	}
	report, err := a.apply(ctx, plan)
	if err != nil || plan.dry {
		return report, err
	}
	return report, a.rearm(ctx, ready.into)
}

// rearm arms the clocks of what the restore wrote, in one transaction of the workspace the rows
// landed in. Idempotent - each clock replaces what stands under its name - so a restore resumed
// after a failure here re-arms the same clocks once.
func (a Applier) rearm(ctx context.Context, into persistence.Scope) error {
	if len(a.Clocks) == 0 {
		return nil
	}
	return a.UnitOfWork.Within(ctx, into, func(ctx context.Context) error {
		for _, clocks := range a.Clocks {
			if err := clocks.Rearm(ctx, into.TenantID); err != nil {
				return err
			}
		}
		return nil
	})
}

// IngestInput is what an importer hands the applier (backup-restore.md §9).
type IngestInput struct {
	// TenantID is the workspace the records land in - the importer's own, always.
	TenantID shared.ID
	// RunID salts the derived identities and names the row Progress writes to.
	RunID shared.ID
	// Store holds the archive the converter wrote, in memory; Prefix is its name there.
	Store  backupstorage.Store
	Prefix string
	// Progress and Report are the import run's, the way a restore's are the restore run's.
	Progress func(ctx context.Context, report domain.Report, decided map[string]int) error
	Resume   domain.Restore
	Report   func(float64)
	// DryRun decides every record and writes none, as a restore's dry run does.
	DryRun bool
}

// Ingest applies an archive somebody built rather than backed up: the importer's records, in
// MERGE mode with skip, into the tenant that asked.
//
// The same apply as a restore's - the same decisions per record, the same batches, the same
// journal check - with the procedure around it absent, because nothing is being brought back:
// no target to open, no chain to verify, no safety copy. Identities are the converter's, derived
// from the source, and skip is what makes the same file twice a no-op. The rows land without
// change log entries exactly as a restore's do, which is why the caller advances the epoch when
// the import succeeds (AdvanceEpoch), as a MERGE restore does: a device learns the imported rows
// on its next full synchronisation rather than never (backup-restore.md §12 B-5).
func (a Applier) Ingest(ctx context.Context, in IngestInput) (domain.Report, error) {
	reader := archive.NewReader(in.Store, a.Cipher)
	description, err := reader.Describe(ctx, in.Prefix)
	if err != nil {
		return domain.Report{}, err
	}
	restore := in.Resume
	restore.ID = in.RunID
	restore.Mode = domain.RestoreMerge
	restore.ConflictRule = domain.ConflictSkip
	restore.TenantID = in.TenantID
	p := plan{
		restore: restore, chain: []archive.Description{description},
		reader: reader, scope: persistence.Scope{TenantID: in.TenantID}, asker: in.TenantID,
		report: in.Report, progress: in.Progress, dry: in.DryRun,
	}
	return a.apply(ctx, p)
}

// AdvanceEpoch is the epoch half of a successful import, for the caller's own transaction: the
// rows an import wrote are in no change log entry, so every cursor minted before is refused and
// the devices resynchronise, as after a MERGE restore (backup-restore.md §12 B-5).
func (a Applier) AdvanceEpoch(ctx context.Context) error {
	_, err := a.Epochs.Advance(ctx)
	return err
}

// precheck is §8.3 step 1: is this archive this tenant's, can this build read it, and is the chain
// complete.
//
// Every one of these is a refusal rather than a warning. A restore that starts and stops half way
// through leaves a tenant in a state that was never a state - and the pre-check is cheap: it reads
// manifests, not data.
func (a Applier) precheck(
	ctx context.Context, reader *archive.Reader, restore domain.Restore, asking shared.ID,
	given ArchivePassphrase,
) ([]archive.Description, archive.Keys, error) {
	chain, err := reader.Chain(ctx, restore.SourceArchive)
	if err != nil {
		return nil, nil, err
	}
	newest := chain[0]

	// INSTANCE stays refused, and the refusal says what to do instead. No writer here
	// produces an instance-scoped archive, and a tenant archive under the INSTANCE mode would be
	// an approximation §8's table does not allow - but the reason it will not simply arrive one
	// day is B-2's answer: a system restore is the operator's, from the database's own continuous
	// archive, with a person in front of it (backup-restore.md §8.5, ADR-0046). Answering
	// "that archive belongs to another workspace" would say the wrong thing about an archive that
	// belongs to nobody, and send the reader looking for a permission problem.
	if restore.Mode == domain.RestoreInstance {
		return nil, nil, shared.ErrValidation.
			WithDetail(domain.CodeRestoreInstanceIsTheOperators).
			WithParams(map[string]string{"archive": restore.SourceArchive})
	}

	// BK-10 at the dry run and at the execution, not only at the listing. The archive's scope is
	// in its manifest, and the manifest is the one member nobody can forge without the target's
	// credentials.
	//
	// The manifest is compared against the tenant that *asked* - the one the run row lives in -
	// because BK-10 protects the archive's owner, and the owner question is the same in every
	// mode. Where the rows land is a separate question: for every mode but NEW_TENANT it is the
	// asker itself (StartRestore refuses any other), and for NEW_TENANT it is an identifier the
	// use case minted a moment ago, guarded by assertFresh below. Comparing against the
	// destination instead would mean a NEW_TENANT restore could never match its own archive.
	// NEW_TENANT also takes an archive of a workspace this installation does not hold - the
	// provider-migration path (§8.2) - and no mode takes one of another workspace held here.
	origin, err := originOf(ctx, a.UnitOfWork, a.Import, newest.Manifest.Scope, asking)
	if err != nil {
		return nil, nil, err
	}
	if !restore.Mode.Accepts(origin) {
		return nil, nil, shared.ErrValidation.
			WithDetail(domain.CodeRestoreArchiveScopeMismatch).
			WithParams(map[string]string{"archive": restore.SourceArchive})
	}
	// An archive keyed to the target that wrote it opens only through that target's row, which
	// an installation that does not hold the workspace never had: refused by name rather than
	// left to fail as a decryption error. One that carries its salt opens wherever the master key
	// it names is held - the case of an installation rebuilt after its database was lost (§4).
	if origin == domain.ArchiveOfUnknownWorkspace && boundToATarget(chain) {
		return nil, nil, shared.ErrValidation.
			WithDetail(domain.CodeRestoreForeignArchiveEncrypted).
			WithParams(map[string]string{"archive": restore.SourceArchive})
	}

	// An archive from a newer schema than this build has migrated to. A restore reads JSON Lines
	// and migrates upwards; downwards it cannot go, and guessing which columns a future migration
	// added is how a restore writes a row that is silently wrong (§3).
	if newest.Manifest.SchemaVersion > a.SchemaVersion {
		return nil, nil, shared.ErrConflict.WithDetail(domain.CodeRestoreSchemaAhead).
			WithParams(map[string]string{
				"archive": newest.Manifest.SchemaVersion, "installed": a.SchemaVersion,
			})
	}

	// Decryptability, before anything is read. An archive that cannot be opened is worth finding
	// out about now rather than after the first batch has landed.
	keys, err := openableKeys(ctx, a.Keys, reader, chain, restore.TargetID, given)
	if err != nil {
		return nil, nil, err
	}
	return chain, keys, nil
}

// assertFresh refuses a NEW_TENANT restore whose destination already exists.
//
// The mode's whole safety argument is that its destination was minted by the use case a moment
// ago, so nothing of anybody else's can be under it. A run row naming a living tenant - however it
// came to - is a row that argument no longer covers, and the honest outcome is a refusal before
// the first row is written rather than a write into somebody's workspace.
func (a Applier) assertFresh(ctx context.Context, into persistence.Scope) error {
	held, err := holdsWorkspace(ctx, a.UnitOfWork, a.Import, into.TenantID)
	if err != nil {
		return err
	}
	if held {
		return shared.ErrConflict.WithDetail(domain.CodeRestoreTenantNotNew)
	}
	return nil
}

// holdsWorkspace answers whether a workspace exists on this installation.
//
// The read runs in that workspace's own scope, where row level security lets a tenant see exactly
// its own row: a tenant that does not exist answers nothing, which is the answer this wants, and the
// read never sees a row of any other workspace.
func holdsWorkspace(
	ctx context.Context, uow persistence.UnitOfWork, tenants repository.Holder, id shared.ID,
) (bool, error) {
	var held bool
	err := uow.WithinReadOnly(ctx, persistence.Scope{TenantID: id}, func(ctx context.Context) error {
		var err error
		held, err = tenants.Holds(ctx, tenantTable, map[string]any{"id": id.String()})
		return err
	})
	return held, err
}

// originOf is whose an archive is, seen from the workspace that asks (backup-restore.md §8.2).
//
// A scope that is not a workspace's, or not an identifier, has no origin and every mode refuses it.
// The asker's own archive needs no read; any other is looked up, because whether it belongs to a
// workspace of this installation is what keeps BK-10 between them.
func originOf(
	ctx context.Context, uow persistence.UnitOfWork, tenants repository.Holder,
	scope archive.Scope, asking shared.ID,
) (domain.ArchiveOrigin, error) {
	if scope.Kind != archive.ScopeTenant {
		return 0, nil
	}
	if scope.ID == asking.String() {
		return domain.ArchiveOfOwnWorkspace, nil
	}
	id, err := shared.ParseID(scope.ID)
	if err != nil {
		return 0, nil //nolint:nilerr // an unreadable scope is no workspace's, and refused as such
	}
	held, err := holdsWorkspace(ctx, uow, tenants, id)
	if err != nil {
		return 0, err
	}
	if held {
		return domain.ArchiveOfLocalWorkspace, nil
	}
	return domain.ArchiveOfUnknownWorkspace, nil
}

// takeSafetyCopy is §8.3 step 4: a copy of the current state before a destructive mode.
//
// Refused rather than skipped when there is nowhere to write it. A destructive restore with no way
// back is the situation the step exists to prevent, and "the target was full" is not a reason to
// proceed - it is the reason to stop.
func (a Applier) takeSafetyCopy(ctx context.Context, in ApplyInput, ready *claimed) error {
	if !ready.restore.CreateSafetyBackup {
		return nil
	}
	if !ready.safetyRunID.IsZero() {
		// A resumed restore has already taken one. Taking a second would copy the half-restored
		// state, which is the one state nobody wants a copy of (BK-7).
		return nil
	}
	if a.Safety == nil {
		return shared.ErrConflict.WithDetail(domain.CodeRestoreSafetyCopyUnavailable).
			WithParams(map[string]string{"restore_id": in.RestoreID.String()})
	}

	runID := a.IDs.NewID()
	run, err := a.Safety.Perform(ctx, PerformInput{
		RunID: runID, TargetID: ready.restore.TargetID, TenantID: ready.into.TenantID,
		Mode: domain.ModeFull, Trigger: domain.TriggerPreRestore,
		IncludeMedia: true, IncludeAudit: true,
	})
	if err != nil {
		return err
	}

	// Recorded before the mode runs, so the way back is findable from the run even if the run
	// then fails.
	if err := a.UnitOfWork.Within(ctx, persistence.Scope{TenantID: in.TenantID},
		func(ctx context.Context) error {
			return a.Restores.RecordSafetyCopy(ctx, in.RestoreID, run.ID)
		}); err != nil {
		return err
	}
	ready.safetyRunID = run.ID
	return nil
}

// succeed records what the restore did.
func (a Applier) succeed(
	ctx context.Context, in ApplyInput, report domain.Report, ready claimed,
) error {
	wrote := !ready.restore.DryRun && ready.restore.Mode.Writes()
	if wrote && ready.restore.Mode == domain.RestoreNewTenant {
		// The new workspace's own transaction: the event reads the row it is about, and the
		// restore's row is the asker's. Keyed by the restore, so a resumed one writes it once.
		if err := a.UnitOfWork.Within(ctx, ready.into, func(ctx context.Context) error {
			return a.tellPlatform(ctx, event.WorkspaceCreated, in.RestoreID)
		}); err != nil {
			return err
		}
	}
	return a.UnitOfWork.Within(ctx, persistence.Scope{TenantID: in.TenantID}, func(ctx context.Context) error {
		if err := a.Restores.Finish(ctx, domain.RestoreOutcome{
			ID: in.RestoreID, Status: domain.RestoreSucceeded, Report: report,
			SafetyRunID: ready.safetyRunID, FinishedAt: a.Clock.Now(),
		}); err != nil {
			return err
		}
		// The epoch moves with the success and in its transaction: rows that were restored are
		// in no change log entry, and every cursor minted before this moment - during the restore
		// included - has to be refused (backup-restore.md §12 B-5). Not on a dry run, which wrote
		// nothing, and not into a new workspace, whose cursor nobody holds.
		if !wrote || ready.restore.Mode == domain.RestoreNewTenant {
			return nil
		}
		if _, err := a.Epochs.Advance(ctx); err != nil {
			return err
		}
		return a.tellPlatform(ctx, event.WorkspaceRestored, in.RestoreID)
	})
}

// tellPlatform writes the installation event about the transaction's workspace, once per restore.
func (a Applier) tellPlatform(ctx context.Context, eventType event.Type, restoreID shared.ID) error {
	_, err := a.Platform.RecordOnce(ctx, eventType, event.Actor{Kind: shared.ActorSystem}, a.Clock.Now(),
		nil, "restore:"+restoreID.String())
	return err
}

// Abandon closes a restore whose job the queue has given up on.
//
// The open row - PENDING or RUNNING - holds the one-restore-per-tenant lock: InProgress refuses
// every later restore while it stands, and the worker that would have closed it is not coming
// back. Closed as FAILED under its own code; a row already terminal answers a conflict this
// treats as done.
func (a Applier) Abandon(ctx context.Context, restoreID, tenantID shared.ID) error {
	err := a.UnitOfWork.Within(ctx, persistence.Scope{TenantID: tenantID}, func(ctx context.Context) error {
		return a.Restores.Finish(ctx, domain.RestoreOutcome{
			ID: restoreID, Status: domain.RestoreFailed,
			FinishedAt: a.Clock.Now(), ErrorCode: domain.CodeRestoreAbandoned,
		})
	})
	if err != nil && !errors.Is(err, shared.ErrConflict) && !errors.Is(err, shared.ErrNotFound) {
		return err
	}
	return nil
}

// fail closes a restore that did not work, with the code and nothing else.
//
// The code and never a message: an error's text can carry a bucket name, a host or a path, and a
// dashboard is a place a lot of people look (rules 8 and 10).
func (a Applier) fail(ctx context.Context, in ApplyInput, report domain.Report, cause error) error {
	// A restore that never got the lock left no row of its own to close.
	var domainErr *shared.Error
	if errors.As(cause, &domainErr) && domainErr.DetailCode == domain.CodeRestoreTargetBusy {
		return nil
	}

	err := a.UnitOfWork.Within(ctx, persistence.Scope{TenantID: in.TenantID}, func(ctx context.Context) error {
		return a.Restores.Finish(ctx, domain.RestoreOutcome{
			ID: in.RestoreID, Status: domain.RestoreFailed, Report: report,
			FinishedAt: a.Clock.Now(), ErrorCode: restoreFailureCode(cause),
		})
	})
	if err != nil && !errors.Is(err, shared.ErrConflict) {
		// A restore that is no longer RUNNING was cancelled, and a cancelled restore stays
		// cancelled.
		return err
	}
	return nil
}

// restoreFailureCode is the message code of a failure, and `backup.restore_failed` for anything
// unclassified - never the text, which can carry a host or a path.
func restoreFailureCode(err error) string {
	var domainErr *shared.Error
	if errors.As(err, &domainErr) && domainErr.DetailCode != "" {
		return domainErr.DetailCode
	}
	return domain.CodeRestoreFailed
}

// plan is one restore's reading of the world, fixed before the first record is applied.
type plan struct {
	restore domain.Restore
	// chain is the archives to read, newest first, back to the full archive at the root.
	chain  []archive.Description
	keys   archive.Keys
	reader *archive.Reader
	scope  persistence.Scope
	// asker is the tenant that asked, which is where the run row lives. It differs from scope only
	// for NEW_TENANT.
	asker shared.ID
	// remapAll is the NEW_TENANT identity rule: every row with an identity of its own gets a
	// derived new one and every reference follows, because the source rows still live in this
	// installation and every identity in the schema is global. Derived rather than drawn, for the
	// reason DuplicateID gives: a resumed attempt has to produce the same identifiers.
	remapAll bool
	dry      bool
	report   func(float64)
	// progress records how far a batch got and the report so far, in the batch's transaction:
	// the restore run's row for a restore, the import run's for an import. Nil for a
	// caller that keeps no row.
	progress func(ctx context.Context, report domain.Report, decided map[string]int) error
}

// newest is the archive the restore represents: the one that was asked for.
func (p plan) newest() archive.Description { return p.chain[0] }

// asking is the scope of the tenant that asked for the restore, which is where the run row lives.
func (p plan) asking() persistence.Scope { return persistence.Scope{TenantID: p.asker} }

// apply reads the chain and writes what the mode says to write.
func (a Applier) apply(ctx context.Context, p plan) (domain.Report, error) {
	state, err := a.prepare(ctx, p)
	if err != nil {
		return domain.Report{}, err
	}

	// Only before the first batch: a resumed attempt skips what an earlier one recorded, so
	// emptying again would remove exactly that part of the archive for good (BK-7). The emptying
	// commits before any batch, so recorded progress means it already happened.
	if !p.dry && p.restore.Mode == domain.RestoreReplaceTenant && len(p.restore.Progress) == 0 {
		if err := a.emptyTenant(ctx, p); err != nil {
			return domain.Report{}, err
		}
	}

	entities := archive.RestoredEntities()
	for index, entity := range entities {
		if err := a.applyEntity(ctx, p, state, entity); err != nil {
			return state.report, err
		}
		if err := state.settleDeferred(ctx, entity); err != nil {
			return state.report, err
		}
		if p.report != nil {
			p.report(float64(index+1) / float64(len(entities)))
		}
	}
	if err := state.flush(ctx); err != nil {
		return state.report, err
	}
	return state.report, nil
}

// emptyTenant is what REPLACE_TENANT is made of: the tenant is reset to the archive, so what the
// archive does not name goes.
//
// In reverse order, children before parents, so that a cascade never has to be relied on - a
// cascade is the database deciding what else should go, and "what else should go" is exactly the
// question a destructive mode must not answer implicitly.
func (a Applier) emptyTenant(ctx context.Context, p plan) error {
	entities := archive.RestoredEntities()
	slices.Reverse(entities)

	return a.UnitOfWork.Within(ctx, p.scope, func(ctx context.Context) error {
		if err := refuseUnderHold(ctx, a.Holds); err != nil {
			return err
		}
		for _, entity := range entities {
			// The tenant's own row is not emptied - it is the row the transaction is standing
			// inside - and it is overwritten by the archive's copy like everything else.
			if entity.Table == tenantTable {
				continue
			}
			// Nor are the workspace's legal holds: the replace keeps them and takes none of the
			// archive's (backup-restore.md §8.2).
			if entity.Table == legalHoldTable {
				continue
			}
			if _, err := a.Import.Clear(ctx, entity.Table); err != nil {
				return err
			}
		}
		return nil
	})
}

const (
	tenantTable    = "tenant"
	legalHoldTable = "legal_hold"
)

// refuseUnderHold refuses while any legal hold of the transaction's workspace is in force. Active
// takes the shared hold lock for the rest of the transaction, so a hold placed concurrently waits
// for the caller or is read by it. Unwired is refused rather than waved through: a reset that
// cannot ask is one that might destroy what a hold keeps.
func refuseUnderHold(ctx context.Context, holds lifecyclerepo.LegalHolds) error {
	if holds == nil {
		return shared.ErrInternal.WithDetail(domain.CodeRestoreHoldsNotWired)
	}
	inForce, err := holds.Active(ctx)
	if err != nil {
		return err
	}
	if len(inForce) > 0 {
		return lifecycle.WorkspaceUnderHold()
	}
	return nil
}

// state is what one restore accumulates while it reads: what it may not bring back, what it was
// asked for, what it has already given a new identity to, and the batch waiting to be written.
type state struct {
	applier Applier
	plan    plan
	report  domain.Report
	// withheld is what may not come back, by table. It starts as the deletion journal (§7) and
	// grows: a record that references a withheld object is withheld too, or the restore would
	// write a row pointing at something it deliberately did not create.
	withheld map[string]map[string]bool
	// withheldKeys is the same for what other rows name by key (archive.Entity.ByKey), by table
	// and "column=value": a link type the journal keeps out keeps out the links naming it, which
	// its identity alone cannot do.
	withheldKeys map[string]map[string]bool
	// selected is a SELECTIVE restore's closure, by table. Nil when everything is selected, which
	// is every other mode - a nil map answers "not selected" for everything, so the check has to
	// ask whether the map exists at all rather than what it says.
	selected map[string]map[string]bool
	// remap is the identity a duplicated object was given, by table and old identity.
	remap map[string]string
	// live caches whether the tenant already holds an object, which the DUPLICATE remap asks once
	// per referenced identity rather than once per reference.
	live map[string]bool
	// decided is how many of each entity's records this restore has settled, including the ones it
	// withheld, by the archive's entity name. It is what a resumed attempt skips, and it is
	// written with each batch.
	decided map[string]int
	// passed counts what this attempt has read past, which is how the skipping is done: what has
	// to be the same across attempts is the position in the file.
	passed map[string]int
	// resumeFrom is what an earlier attempt had already decided when it died.
	resumeFrom map[string]int
	// pending is the batch waiting for a transaction, and media the transfers waiting for one to
	// commit.
	pending []staged
	media   []transfer
	// landed is what this restore has written or found in place, by table and identity as
	// written, so that a row whose parent is in an earlier batch is told so without a query.
	landed map[string]map[string]bool
	// bases is, by live document, the last place of its generations before the one it was archived
	// at, where there are any; endedLogs says that those places are written back too.
	bases     map[string]float64
	endedLogs bool
	// deferred is what could not be written yet because its parent in the same table is neither
	// in the target nor written so far - a child the export ordered before its parent. By
	// entity name, in the order staged, each with the position it was read at.
	deferred map[string][]staged
}

// transfer is one attachment on its way back into the object store: the content address it is
// stored under in the archive, and the key this installation keeps it under.
type transfer struct {
	blob archive.Blob
	key  string
}

// staged is one record on its way into a transaction, with the entity it belongs to and the
// position it was read at, which is what a resumed attempt counts by.
type staged struct {
	entity   archive.Entity
	record   archive.Record
	position int
}

// prepare reads what the restore has to know before it writes anything: the deletions it may not
// undo, and - for a SELECTIVE restore - what "the collection I named" actually covers.
func (a Applier) prepare(ctx context.Context, p plan) (*state, error) {
	out := &state{
		applier: a, plan: p,
		withheld: map[string]map[string]bool{},
		remap:    map[string]string{},
		live:     map[string]bool{},
		decided:  map[string]int{},
		landed:   map[string]map[string]bool{},
		deferred: map[string][]staged{},
		passed:   map[string]int{},

		withheldKeys: map[string]map[string]bool{},
		bases:        map[string]float64{},
		// What an earlier attempt got through, and the report it had counted by then. A resumed
		// restore continues both rather than starting either again (BK-7).
		resumeFrom: p.restore.Progress,
		report:     p.restore.Report,
	}
	for entity, count := range p.restore.Progress {
		out.decided[entity] = count
	}

	// §7's measure, and the most effective one because it works without access to old archives:
	// what was deleted between the archive and now does not come back.
	err := a.UnitOfWork.WithinReadOnly(ctx, p.scope, func(ctx context.Context) error {
		return a.Journal.DeletedSince(ctx, p.newest().Manifest.SnapshotAt,
			func(entry repository.Deletion) error {
				out.withhold(entry.Entity, entry.EntityID.String())
				return nil
			})
	})
	if err != nil {
		return nil, err
	}

	// A document written without a generation has no base either, and would hand out the places of
	// the generations before with its own. An attempt before this one may have written it so.
	if a.Live != nil && p.restore.Progress[liveDocumentEntity] == 0 {
		if out.endedLogs, err = a.Live.KeepsGenerations(ctx); err != nil {
			return nil, err
		}
	}

	if p.restore.Mode == domain.RestoreSelective {
		selected, err := a.selectionOf(ctx, p)
		if err != nil {
			return nil, err
		}
		out.selected = selected
	}
	return out, nil
}

// selectionOf is what a SELECTIVE restore actually covers.
//
// The named containers, everything beneath them, and the named items. The descendants need a pass
// of their own because the archive's order within an entity is by change time rather than by depth
// - a sub-collection can be written before its hub - so a closure computed as the records go past
// would miss whichever children happened to come first. Containers are few and the pass is cheap;
// everything else is decided as it is read, through the reference graph.
func (a Applier) selectionOf(ctx context.Context, p plan) (map[string]map[string]bool, error) {
	parents := map[string]string{}
	entity, known := archive.FindEntityByTable(containerTable)
	if !known {
		return nil, shared.Internalf("backup: no container entity in the archive's list")
	}

	err := a.eachRecord(ctx, p, entity, func(record archive.Record) error {
		if record.Op != archive.OpUpsert {
			return nil
		}
		parent, _ := record.Data["parent_id"].(string)
		parents[record.ID] = parent
		return nil
	})
	if err != nil {
		return nil, err
	}

	selected := map[string]map[string]bool{
		containerTable: {},
		workItemTable:  {},
	}
	for _, id := range p.restore.Selection.ContainerIDs {
		selected[containerTable][id.String()] = true
	}
	for _, id := range p.restore.Selection.ItemIDs {
		selected[workItemTable][id.String()] = true
	}

	// Walk each container up to a named one. Bounded by the number of containers, which is also
	// what stops a cycle - a row whose parent chain does not terminate is one the walk gives up on
	// rather than one it follows for ever.
	for id := range parents {
		at, depth := id, 0
		for at != "" && depth <= len(parents) {
			if selected[containerTable][at] {
				selected[containerTable][id] = true
				break
			}
			at, depth = parents[at], depth+1
		}
	}
	return selected, nil
}

const (
	containerTable = "container"
	workItemTable  = "work_item"
)

// applyEntity reads one entity out of the chain and stages every record it decides to keep.
func (a Applier) applyEntity(ctx context.Context, p plan, out *state, entity archive.Entity) error {
	return a.eachRecord(ctx, p, entity, func(record archive.Record) error {
		return out.stage(ctx, entity, record)
	})
}

// eachRecord hands one entity's records to yield, newest line first.
//
// **Newest first, and each identity only once.** Within one entity a later line supersedes an
// earlier one, so reading the chain from the newest archive backwards and ignoring an identity
// that has already been seen gives the same answer as reading it forwards and overwriting - with
// two differences that matter. A DELETE line seen first keeps the row out, which is what makes an
// incremental chain honest (BK-3, BK-6). And nothing is written twice, so the report counts each
// object once rather than once per archive it appears in.
//
// The set of identities is held only while an entity is being read, and only when the chain has
// more than one archive: a restore from a full archive needs no set at all.
//
// An entity written whole is read from the newest archive alone. Its older copies are superseded
// rather than merged - that is what Whole means, and reading them would restore a row the newest
// archive deliberately no longer has.
func (a Applier) eachRecord(
	ctx context.Context, p plan, entity archive.Entity, yield func(archive.Record) error,
) error {
	sources := p.chain
	if entity.Whole || len(p.chain) == 1 {
		sources = p.chain[:1]
	}

	var seen map[string]bool
	if len(sources) > 1 {
		seen = map[string]bool{}
	}

	for _, description := range sources {
		err := p.reader.Records(ctx, description, entity, p.keys.Of(description), func(record archive.Record) error {
			if seen != nil {
				if seen[record.ID] {
					return nil
				}
				seen[record.ID] = true
			}
			if record.Op == archive.OpDelete {
				// A tombstone is not a row to write. It is the newest word about that identity,
				// and having been seen it now shadows every older line for the same one.
				return nil
			}
			return yield(record)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// withhold marks one object as one that may not come back.
func (s *state) withhold(table, id string) {
	if s.withheld[table] == nil {
		s.withheld[table] = map[string]bool{}
	}
	s.withheld[table][id] = true
}

// withholdRecord keeps a record out that is gone since the archive, by its identity and by every
// key another entity names it by.
func (s *state) withholdRecord(entity archive.Entity, record archive.Record) {
	s.withhold(entity.Table, record.ID)
	for _, column := range namedByKey[entity.Table] {
		value, named := record.Data[column].(string)
		if !named || value == "" {
			continue
		}
		if s.withheldKeys[entity.Table] == nil {
			s.withheldKeys[entity.Table] = map[string]bool{}
		}
		s.withheldKeys[entity.Table][column+"="+value] = true
	}
}

// namedByKey is, by table, the columns some entity names that table's rows by.
var namedByKey = func() map[string][]string {
	out := map[string][]string{}
	for _, entity := range archive.Entities() {
		for _, named := range entity.ByKey {
			if !slices.Contains(out[named.Table], named.Key) {
				out[named.Table] = append(out[named.Table], named.Key)
			}
		}
	}
	return out
}()

// stage decides one record and puts it in the batch.
//
// A record an earlier attempt already decided is skipped rather than decided again. The archive is
// immutable and the read order is fixed, so "the first N records of this entity" names the same N
// on every attempt - which is what makes DUPLICATE resumable at all: without it, the second attempt
// would meet the rows the first one wrote and duplicate them (BK-7).
func (s *state) stage(ctx context.Context, entity archive.Entity, record archive.Record) error {
	s.learnBase(entity, record)
	if s.skip(entity) {
		// Decided and counted by an earlier attempt, but what it kept out still keeps out what
		// points at it: the journal names only the deleted rows themselves.
		if _, out := s.keptOut(entity, record); out {
			s.withholdRecord(entity, record)
			return nil
		}
		return s.recallIdentity(ctx, entity, record.ID)
	}
	s.decided[entity.Name]++

	// §7 first, before anything else is asked. An object deleted after the archive was taken does
	// not come back, and neither does anything that would point at it.
	if reason, out := s.keptOut(entity, record); out {
		s.withholdRecord(entity, record)
		s.report.Withhold(reason)
		return nil
	}
	// Before the owner is asked for: a page outside a selection was not deleted.
	if s.keepsLiveLog(entity, record) {
		s.report.Withhold(domain.WithheldExcluded)
		return nil
	}
	if s.ownerKeptOut(entity, record) {
		s.report.Withhold(domain.WithheldDeleted)
		return nil
	}
	s.clearWithheld(entity, record)
	// A workspace's legal holds are its obligations now, not the archive's: a hold placed since
	// stays, one released since stays released (backup-restore.md §8.2). A new workspace has none
	// of its own and takes the archive's along with the data they cover.
	if !s.plan.remapAll && entity.Table == legalHoldTable {
		s.withhold(entity.Table, record.ID)
		s.report.Withhold(domain.WithheldLegalHoldKept)
		return nil
	}
	if !s.inSelection(entity, record) {
		s.withhold(entity.Table, record.ID)
		s.report.Withhold(domain.WithheldNotSelected)
		return nil
	}
	// A calendar feed is a credential: its token hash is unique across the installation, and a
	// copy of a workspace that duplicated it would make one URL read two workspaces - §8.4's
	// reasoning, and the same unique index would refuse the row anyway. The copy mints its own
	// feeds the way it mints its own tokens: by somebody asking for one.
	if s.plan.remapAll && entity.Table == calendarFeedTable {
		s.withhold(entity.Table, record.ID)
		s.report.Withhold(domain.WithheldExcluded)
		return nil
	}

	s.pending = append(s.pending, staged{entity: entity, record: record, position: s.decided[entity.Name]})
	if len(s.pending) < s.batch() {
		return nil
	}
	return s.flush(ctx)
}

// learnBase remembers where a live document's archived generation starts. The documents come before
// their updates and snapshots, and a resumed attempt reads them again.
func (s *state) learnBase(entity archive.Entity, record archive.Record) {
	if entity.Name != liveDocumentEntity {
		return
	}
	if base, _ := record.Data["base_seq"].(float64); base > 0 {
		s.bases[liveDocumentKey(record)] = base
	}
}

// keepsLiveLog answers whether a live document's row stays out: every one of them where the
// workspace lives on - its own documents have grown since, and each page and board written starts
// one anew instead - and, where no document has a generation yet, the rows of an ended one.
func (s *state) keepsLiveLog(entity archive.Entity, record archive.Record) bool {
	if !entity.RestoredWhole {
		return false
	}
	if s.intoLiving() {
		return true
	}
	if s.endedLogs {
		return false
	}
	place, named := record.Data["seq"].(float64)
	if !named {
		place, named = record.Data["up_to_seq"].(float64)
	}
	return named && place <= s.bases[liveDocumentKey(record)]
}

func liveDocumentKey(record archive.Record) string {
	id, _ := record.Data["document_id"].(string)
	kind, _ := record.Data["kind"].(string)
	return kind + "/" + id
}

// intoLiving answers whether the restore writes beside what the workspace holds.
func (s *state) intoLiving() bool {
	return s.plan.restore.Mode == domain.RestoreMerge || s.plan.restore.Mode == domain.RestoreSelective
}

// liveOwners are the tables whose rows hold a live document's text, by the kind of the document and
// the column naming it.
var liveOwners = map[string]struct {
	kind  realtime.Kind
	field string
}{
	"page":       {knowledge.DocumentKind, "id"},
	"page_draft": {knowledge.DocumentKind, "page_id"},
	"whiteboard": {whiteboard.DocumentKind, "id"},
}

// followOwner names the copied page or board a live document's row belongs to: the document carries
// its owner's identity, and in a copy of a workspace every page and board has a new one.
func (s *state) followOwner(data map[string]any) {
	id, _ := data["document_id"].(string)
	kind, _ := data["kind"].(string)
	for table, owner := range liveOwners {
		if string(owner.kind) != kind || owner.field != "id" {
			continue
		}
		if entity, known := archive.FindEntityByTable(table); known {
			data["document_id"] = domain.DuplicateID(s.plan.restore.ID, entity.Name, id).String()
		}
	}
}

// startLiveAnew starts the live document of a page or board just written anew, so that no editor
// open meanwhile writes back what the restore replaced.
func (s *state) startLiveAnew(ctx context.Context, table string, data map[string]any) error {
	owner, owns := liveOwners[table]
	if !owns || s.applier.Live == nil || !s.intoLiving() {
		return nil
	}
	raw, _ := data[owner.field].(string)
	id, err := shared.ParseID(raw)
	if err != nil {
		return err
	}
	return s.applier.Live.Reset(ctx, realtime.Ref{Kind: owner.kind, ID: id}, realtime.CauseImport)
}

// settleDeferred writes what the entity's stream left behind: the children that arrived before
// their parents. In rounds, because a chain of three levels may need three; a round that
// settles nothing is a parent that is in neither the archive nor the target, and what points at
// it is withheld the way a row pointing at a journalled deletion is.
func (s *state) settleDeferred(ctx context.Context, entity archive.Entity) error {
	// The stream's tail is still pending, and a deferral happens at write time, so it goes in
	// first: only then is what waited known, a round holds nothing but deferred rows, and the
	// entity is whole before the next one's rows point at it.
	if err := s.flush(ctx); err != nil {
		return err
	}
	for len(s.deferred[entity.Name]) > 0 {
		waiting := s.deferred[entity.Name]
		s.deferred[entity.Name] = nil
		s.pending = append(s.pending, waiting...)
		if err := s.flush(ctx); err != nil {
			return err
		}
		if len(s.deferred[entity.Name]) < len(waiting) {
			continue
		}
		for _, item := range s.deferred[entity.Name] {
			s.withhold(entity.Table, item.record.ID)
			s.report.Withhold(domain.WithheldOrphaned)
		}
		s.deferred[entity.Name] = nil
		// The cut the last batch recorded ended before the first orphan; now that they are
		// decided, the progress says so, or a resumed attempt would withhold them a second time.
		if err := s.recordProgress(ctx); err != nil {
			return err
		}
	}
	return nil
}

// settled is the progress a resumed attempt may trust: each entity's decided count, cut back to
// the position of its first deferred record where one is still waiting, so that a crash between
// the deferral and the settling re-reads the child rather than skipping it.
func (s *state) settled() map[string]int {
	out := maps.Clone(s.decided)
	for name, waiting := range s.deferred {
		if len(waiting) > 0 && waiting[0].position-1 < out[name] {
			// The position is one-based - the count after the record was staged - so the
			// settled prefix ends just before it.
			out[name] = waiting[0].position - 1
		}
	}
	return out
}

// parentLanded answers whether a same-table parent the row names is there to point at: written
// by this restore, or already in the target. Only for a table that references itself.
func (s *state) parentLanded(ctx context.Context, entity archive.Entity, data map[string]any) (bool, error) {
	for _, reference := range entity.References {
		if reference.Table != entity.Table {
			continue
		}
		parent, named := data[reference.Field].(string)
		if !named || parent == "" {
			continue
		}
		if s.landed[entity.Table][parent] {
			continue
		}
		held, err := s.applier.Import.Holds(ctx, entity.Table, map[string]any{"id": parent})
		if err != nil {
			return false, err
		}
		if !held {
			return false, nil
		}
		s.land(entity.Table, parent)
	}
	return true, nil
}

// land remembers a row that is now there to be pointed at.
func (s *state) land(table, id string) {
	if s.landed[table] == nil {
		s.landed[table] = map[string]bool{}
	}
	s.landed[table][id] = true
}

// skip answers whether this record was already decided by an earlier attempt.
//
// It counts rather than remembering identities: what has to be the same across attempts is the
// position in the file, and a set of identifiers would be a set as large as the archive.
func (s *state) skip(entity archive.Entity) bool {
	s.passed[entity.Name]++
	return s.passed[entity.Name] <= s.resumeFrom[entity.Name]
}

func (s *state) batch() int {
	if s.applier.Batch > 0 {
		return s.applier.Batch
	}
	return DefaultRestoreBatch
}

// keptOut answers whether the deletion journal - or an earlier withholding - keeps this record
// out, and why.
func (s *state) keptOut(entity archive.Entity, record archive.Record) (string, bool) {
	if s.withheld[entity.Table][record.ID] {
		return domain.WithheldDeleted, true
	}
	// A row whose key is made of references - every join table - is named in the journal by
	// neither part, so it is kept out by what it points at. That is also BK-6's second half: an
	// attachment whose medium was erased does not come back either.
	for _, reference := range entity.References {
		id, named := record.Data[reference.Field].(string)
		if named && !reference.Clearable && s.withheld[reference.Table][id] {
			return domain.WithheldDeleted, true
		}
	}
	// A key names the row as surely as an identity does. Every one of them is a reference the
	// row cannot lose and stay itself - an entry's type, a link's kind, a policy's calendar.
	for _, named := range entity.ByKey {
		value, given := record.Data[named.Field].(string)
		if given && s.withheldKeys[named.Table][named.Key+"="+value] {
			return domain.WithheldDeleted, true
		}
	}
	return "", false
}

// clearWithheld empties the clearable references that point at a withheld record: the row comes
// back without what was erased since, rather than staying away with it.
func (s *state) clearWithheld(entity archive.Entity, record archive.Record) {
	for _, reference := range entity.References {
		id, named := record.Data[reference.Field].(string)
		if named && reference.Clearable && s.withheld[reference.Table][id] {
			record.Data[reference.Field] = nil
		}
	}
}

// inSelection answers whether a SELECTIVE restore asked for this record.
//
// Either it was named, or it points at something that was. The reference graph does the work: a
// bucket names its collection, an item names its collection, a comment names its item - so
// "everything below the collection I named" falls out of the declarations rather than out of a
// second traversal per entity.
func (s *state) inSelection(entity archive.Entity, record archive.Record) bool {
	if s.selected == nil {
		return true
	}
	if s.selected[entity.Table][record.ID] {
		return true
	}
	for _, reference := range entity.References {
		id, named := record.Data[reference.Field].(string)
		if named && s.selected[reference.Table][id] {
			s.remember(entity.Table, record.ID)
			return true
		}
	}
	return false
}

func (s *state) remember(table, id string) {
	if s.selected[table] == nil {
		s.selected[table] = map[string]bool{}
	}
	s.selected[table][id] = true
}

// flush writes the batch, in one transaction, and then transfers the media it referenced.
//
// The transaction is per batch, which is what §8.3 step 5 asks for: "on cancellation, rollback
// within a transaction per batch size". A restore that is stopped loses the batch in flight and
// keeps everything before it.
//
// The media go afterwards rather than inside. Reading an attachment out of the archive and writing
// it into the object store is two calls to somebody else's machine, and a transaction waiting on
// those holds a pool connection the API shares (observability-reliability.md §8).
func (s *state) flush(ctx context.Context) error {
	if len(s.pending) == 0 {
		return nil
	}
	batch := s.pending
	s.pending = nil

	within := s.applier.UnitOfWork.Within
	if s.plan.dry {
		// A dry run reads and cannot write, and the database is what enforces that rather than a
		// branch: a write that slipped into this path fails loudly instead of quietly succeeding.
		within = s.applier.UnitOfWork.WithinReadOnly
	}

	err := within(ctx, s.plan.scope, func(ctx context.Context) error {
		for _, item := range batch {
			if err := s.write(ctx, item); err != nil {
				return err
			}
		}
		// The marker goes in with the batch, in the same transaction, so that "these records are
		// decided" cannot commit without the records or the other way round. For a NEW_TENANT
		// restore the run row lives in the tenant that asked and the rows land in the one being
		// created, so the two are separate transactions - and it costs nothing, because nothing in
		// a tenant that did not exist a moment ago can collide with what a resumed attempt writes.
		if s.plan.dry {
			return nil
		}
		// The run row lives in the tenant that asked, so "same transaction" is only available
		// when the batch is landing there too - the comparison is against the asker, not against
		// the row's target tenant, which for NEW_TENANT is the same minted identity the batch
		// lands in and exactly the scope the row is invisible from.
		if s.plan.scope.TenantID == s.plan.asker && s.plan.progress != nil {
			return s.plan.progress(ctx, s.report, s.settled())
		}
		return nil
	})
	if err != nil {
		return err
	}
	if s.plan.scope.TenantID != s.plan.asker {
		if err := s.recordProgress(ctx); err != nil {
			return err
		}
	}
	return s.transferMedia(ctx)
}

// recordProgress writes the settled progress from the asking tenant, in a transaction of its own:
// the batch that landed elsewhere has committed, or nothing was written at all.
func (s *state) recordProgress(ctx context.Context) error {
	if s.plan.dry || s.plan.progress == nil {
		return nil
	}
	return s.applier.UnitOfWork.Within(ctx, s.plan.asking(), func(ctx context.Context) error {
		return s.plan.progress(ctx, s.report, s.settled())
	})
}

// write settles one record against the conflict rule and puts it in.
func (s *state) write(ctx context.Context, item staged) error {
	data := maps.Clone(item.record.Data)
	if data == nil {
		data = map[string]any{}
	}

	// The archive's tenant row carries the identity of the tenant it was taken from, and this
	// restore may be going somewhere else. Row level security would refuse the insert either way -
	// the policy on `tenant` compares the row's own id against the current tenant - so rewriting
	// it here is what turns a refusal into a restore.
	if item.entity.Table == tenantTable {
		if s.plan.scope.TenantID.IsZero() {
			return nil
		}
		data["id"] = s.plan.scope.TenantID.String()
		// The slug is unique across the installation, and a copy that kept the source's could
		// never be inserted beside it. A technical one derived from the minted identity - stable
		// across resumed attempts, renameable afterwards - is what a copy deserves.
		if s.plan.remapAll {
			data["slug"] = domain.RestoredSlug(s.plan.scope.TenantID)
		}
	}

	// The NEW_TENANT identity rule (see plan.remapAll): the copy's rows get identities of their
	// own, minted before anything reads data["id"] - the media storage key below is derived from
	// it, and a key minted from the source's identity would collide the way the row would.
	if s.plan.remapAll && item.entity.HasOwnIdentity() && item.entity.Table != tenantTable {
		s.mint(item.entity, data, item.record.ID)
	}
	if s.plan.remapAll && item.entity.RestoredWhole {
		s.followOwner(data)
	}

	// A medium's storage key is minted from the tenant it belongs to, and this restore may be
	// going somewhere else. Keeping the archive's key would put two tenants' rows on one object,
	// where deleting either one takes the other's bytes with it.
	storageKey := ""
	if item.entity.Table == mediaObjectTable && !s.plan.scope.TenantID.IsZero() {
		if id, named := data["id"].(string); named {
			mediaID, err := shared.ParseID(id)
			if err != nil {
				return err
			}
			storageKey = media.StorageKeyFor(s.plan.scope.TenantID, mediaID)
			data["storage_key"] = storageKey
		}
	}

	// §8.4's second prohibition, applied where the row is written rather than afterwards: a
	// reminder whose moment passed while the data sat in an archive is marked lapsed, so the
	// scheduler's next pass does not send every one of them at once.
	s.lapse(item.entity, data)

	collided, err := s.applier.Import.Holds(ctx, item.entity.Table, data)
	if err != nil {
		return err
	}

	// The references are remapped whether or not this row collides. A row that is new but points
	// at a container that was duplicated belongs in the duplicate, not beside it.
	rewritten, err := s.remapReferences(ctx, item.entity, data)
	if err != nil {
		return err
	}
	// A child whose parent is not there yet waits for it: the export orders rows by when
	// they changed, and a parent edited after its child - or a tree imported in one instant -
	// arrives after it. Deferred rather than written, because the foreign key is immediate and
	// a batch that fails is a restore that fails.
	if !s.plan.dry {
		landed, err := s.parentLanded(ctx, item.entity, data)
		if err != nil {
			return err
		}
		if !landed {
			s.deferred[item.entity.Name] = append(s.deferred[item.entity.Name], item)
			return nil
		}
		owned, err := s.ownerLanded(ctx, item.entity, data)
		if err != nil {
			return err
		}
		if !owned {
			s.report.Withhold(domain.WithheldOrphaned)
			return nil
		}
	}

	rule := ruleOf(s.plan.restore)
	outcome := domain.ConflictSkip
	switch {
	case collided && rule == domain.ConflictOverwrite:
		outcome = domain.ConflictOverwrite
	case collided && rule == domain.ConflictDuplicate && item.entity.Duplicable:
		if !s.duplicable(item.entity, rewritten) {
			break // falls back to SKIP, and the report counts it as one
		}
		outcome = domain.ConflictDuplicate
		s.mint(item.entity, data, item.record.ID)
		s.settleUniques(item.entity, data, rewritten)
	}

	written := !collided || outcome != domain.ConflictSkip
	if written && !s.plan.dry {
		written, err = s.applier.Import.Write(ctx, item.entity.Table, data,
			outcome == domain.ConflictOverwrite)
		if err != nil {
			return err
		}
		if written {
			if err := s.startLiveAnew(ctx, item.entity.Table, data); err != nil {
				return err
			}
		}
	}
	if !written {
		// Nothing went in. Either the rule said to leave the living object alone, or the row's key
		// still belonged to something after the remap - which is the same answer to whoever is
		// reading the report.
		outcome, collided = domain.ConflictSkip, true
	}

	s.report.Count(outcome, collided)
	if written {
		s.report.Contributed(item.entity.Name)
		for _, blob := range item.record.Blobs {
			s.media = append(s.media, transfer{blob: blob, key: storageKey})
		}
	}
	if id, named := data["id"].(string); named && (written || collided) {
		s.land(item.entity.Table, id)
	}
	if outcome != domain.ConflictDuplicate {
		s.keepIdentity(item.entity, item.record.ID)
	}
	return nil
}

// keepIdentity remembers that a row kept its original identity - written new, or left alone - so
// that what points at it keeps pointing there. Without it the remap's question "does the tenant
// hold this?" would answer yes for a row this restore just wrote, and a comment on a new entry in
// a duplicated collection would be pointed at a copy of the entry nobody writes.
func (s *state) keepIdentity(entity archive.Entity, id string) {
	if s.plan.remapAll || ruleOf(s.plan.restore) != domain.ConflictDuplicate || !entity.HasOwnIdentity() {
		return
	}
	s.live[entity.Table+"/"+id] = false
}

// recallIdentity is keepIdentity for a record an earlier attempt decided: the copy it would have
// been given is in the tenant if and only if it was duplicated, because a copy is written in the
// batch that decides its original.
func (s *state) recallIdentity(ctx context.Context, entity archive.Entity, id string) error {
	if s.plan.remapAll || ruleOf(s.plan.restore) != domain.ConflictDuplicate ||
		!entity.Duplicable || !entity.HasOwnIdentity() {
		return nil
	}
	copied := domain.DuplicateID(s.plan.restore.ID, entity.Name, id).String()
	held, err := s.applier.Import.Holds(ctx, entity.Table, map[string]any{"id": copied})
	if err != nil {
		return err
	}
	if held {
		s.remap[entity.Table+"/"+id] = copied
		return nil
	}
	s.live[entity.Table+"/"+id] = false
	return nil
}

// lapse marks a restored reminder whose moment has gone (backup-restore.md §8.4).
//
// Only a pending one: a reminder that had already been sent, or that somebody cancelled, says
// something about what happened and a restore does not rewrite that. And only one whose moment is
// actually in the past - a restore of last week's archive can carry reminders for next week, and
// those are the ones that should still fire.
func (s *state) lapse(entity archive.Entity, data map[string]any) {
	if entity.Table != reminderTable {
		return
	}
	if state, _ := data["state"].(string); state != string(work.ReminderPending) {
		return
	}
	fireAt, named := data["fire_at"].(string)
	if !named || fireAt == "" {
		// A reminder with no moment yet - a relative one on an item with no due date - has nothing
		// to have missed.
		return
	}
	at, err := time.Parse(time.RFC3339Nano, fireAt)
	if err != nil {
		return
	}
	if at.Before(s.applier.Clock.Now()) {
		data["state"] = string(work.ReminderLapsed)
	}
}

const (
	reminderTable     = "reminder"
	calendarFeedTable = "calendar_feed"
	// liveDocumentEntity is the archive's name of the live documents' heads.
	liveDocumentEntity = "realtime_documents"
)

// mint gives a duplicated row an identity of its own.
//
// Derived rather than drawn, for the reason domain.DuplicateID gives: a resumed restore has to
// produce the same identifiers, or the half it wrote before it died becomes a second copy nobody
// can tell from the first.
//
// A row whose identity is made of references - every join table - gets no new identity here. Its
// key has already changed, because the rows it joins were remapped, and nothing points at a join
// row for the remap to have to follow.
func (s *state) mint(entity archive.Entity, data map[string]any, originalID string) {
	if !entity.HasOwnIdentity() {
		return
	}
	minted := domain.DuplicateID(s.plan.restore.ID, entity.Name, originalID).String()
	data["id"] = minted
	s.remap[entity.Table+"/"+originalID] = minted
}

// settleUniques changes the columns a copy may not carry unchanged.
//
// mint gives the copy an identity, and that alone is not enough: a duplicated collection would
// arrive under the living one's name, meet `container_name_uq` and land nothing. The identity is not the only uniqueness in the schema, and the entity declares
// the rest (archive.Entity.Unique) rather than the applier knowing three tables by name.
//
// Here rather than in mint, because mint is also NEW_TENANT's: every one of these indexes is per
// tenant, and that mode's copy lands in a tenant that did not exist a moment ago. Renaming there
// would disfigure a migration for a collision that cannot happen, and it is the same argument that
// lets a migrated work item keep the calendar UID a duplicated one has to give up.
func (s *state) settleUniques(entity archive.Entity, data map[string]any, rewritten map[string]bool) {
	for _, unique := range entity.Unique {
		if scopeMoved(unique, rewritten) {
			// The copy already stands somewhere the value is free: a duplicated collection lands
			// under the duplicated hub, a duplicated bucket inside the duplicated collection. What
			// reaches the rule below is the top of the tree, which has no scope to follow.
			continue
		}
		switch unique.Rule {
		case archive.UniqueRename:
			// Absent rather than empty is the case worth reading: an archive written before the
			// column existed has no value to suffix, and a name invented here would be a name
			// nobody chose. The row is left as it was and refused by the index, which is the
			// honest answer to an archive this build cannot duplicate.
			current, named := data[unique.Field].(string)
			if !named || current == "" {
				continue
			}
			data[unique.Field] = domain.DuplicatedName(
				s.plan.restore.ID, s.plan.restore.StartedAt, current)
		case archive.UniqueClear:
			data[unique.Field] = nil
		case archive.UniqueSkip:
			// Settled before the mint, by duplicable below: the row is not copied at all.
		}
	}
}

// duplicable reports whether this row's uniquenesses can be settled at all.
//
// Entity.Duplicable answers the question for a table - an account is who somebody is, a medium is
// its bytes - and this answers what is left of it for one row, because Within makes the answer
// depend on where the row lands. A tenant-wide custom field is the whole of it today: its key is
// unique across the workspace, and neither renaming nor emptying it leaves a field the copied
// values are still stored under.
//
// Asked before the mint rather than after, so that nothing enters the remap pointing at a copy
// that was never written.
func (s *state) duplicable(entity archive.Entity, rewritten map[string]bool) bool {
	for _, unique := range entity.Unique {
		if unique.Rule == archive.UniqueSkip && !scopeMoved(unique, rewritten) {
			return false
		}
	}
	return true
}

// scopeMoved reports a uniqueness this row has already left the scope of, because the remap
// pointed one of the index's reference columns at a duplicate.
func scopeMoved(unique archive.UniqueField, rewritten map[string]bool) bool {
	for _, field := range unique.Within {
		if rewritten[field] {
			return true
		}
	}
	return false
}

// remapReferences points a duplicated object's references at the other duplicates rather than at
// the originals.
//
// The rule is one question per reference: does the tenant already hold what this points at? If it
// does, that object collided too and was - or will be - duplicated under an identity this function
// can derive without having seen it. That is what makes the remap independent of order, which
// matters because the archive's order within an entity is by change time: a parent can be written
// after its child, and a map built as the records went past would miss it.
func (s *state) remapReferences(
	ctx context.Context, entity archive.Entity, data map[string]any,
) (map[string]bool, error) {
	rewritten := map[string]bool{}
	if s.plan.remapAll {
		return rewritten, s.remapEveryReference(entity, data)
	}
	if ruleOf(s.plan.restore) != domain.ConflictDuplicate {
		return rewritten, nil
	}

	for _, reference := range entity.References {
		id, named := data[reference.Field].(string)
		if !named || id == "" {
			continue
		}
		target, known := archive.FindEntityByTable(reference.Table)
		if !known || !target.Duplicable || !target.HasOwnIdentity() {
			// A reference to something that is never duplicated - an account, a label, a medium -
			// keeps pointing where it pointed. That is the whole reason those are not duplicable:
			// the copy shares the tenant's identities and its attachments rather than doubling
			// them.
			continue
		}
		if minted, mapped := s.remap[reference.Table+"/"+id]; mapped {
			data[reference.Field] = minted
			rewritten[reference.Field] = true
			continue
		}
		live, err := s.holds(ctx, reference.Table, id)
		if err != nil {
			return nil, err
		}
		if !live {
			continue
		}
		minted := domain.DuplicateID(s.plan.restore.ID, target.Name, id).String()
		s.remap[reference.Table+"/"+id] = minted
		data[reference.Field] = minted
		rewritten[reference.Field] = true
	}
	return rewritten, nil
}

// remapEveryReference is the NEW_TENANT half of the remap: every reference to an entity with an
// identity of its own follows the derivation, unconditionally.
//
// No liveness question and no memory of what was seen, because the answer does not depend on
// either: the copy's identity for a row is a function of the restore, the entity and the original,
// so a reference can be rewritten before or after its target went past and land on the same value.
// That is also what makes a self-reference written child-first - a comment thread, a container
// tree - safe without a second pass.
func (s *state) remapEveryReference(entity archive.Entity, data map[string]any) error {
	for _, reference := range entity.References {
		id, named := data[reference.Field].(string)
		if !named || id == "" {
			continue
		}
		target, known := archive.FindEntityByTable(reference.Table)
		if !known || !target.HasOwnIdentity() || reference.Table == tenantTable {
			continue
		}
		data[reference.Field] = domain.DuplicateID(s.plan.restore.ID, target.Name, id).String()
	}
	return nil
}

// holds asks once per referenced identity rather than once per reference to it.
func (s *state) holds(ctx context.Context, table, id string) (bool, error) {
	key := table + "/" + id
	if answer, asked := s.live[key]; asked {
		return answer, nil
	}
	answer, err := s.applier.Import.Holds(ctx, table, map[string]any{"id": id})
	if err != nil {
		return false, err
	}
	s.live[key] = answer
	return answer, nil
}

// transferMedia puts the attachments the batch referenced back into the object store.
//
// Content-addressed on the way out and keyed on the way in: the archive stores a medium under the
// SHA-256 of its content, and the row says which storage key this installation keeps it under. That
// indirection is what makes an archive restorable somewhere else at all - a storage key carries a
// tenant, a prefix and whatever the bucket layout was that year.
func (s *state) transferMedia(ctx context.Context) error {
	blobs := s.media
	s.media = nil
	if len(blobs) == 0 {
		return nil
	}

	for _, waiting := range blobs {
		s.report.Media++
		if s.plan.dry || waiting.key == "" {
			continue
		}
		if err := s.transferOne(ctx, waiting); err != nil {
			return err
		}
	}
	return nil
}

func (s *state) transferOne(ctx context.Context, waiting transfer) error {
	content, err := s.plan.reader.Medium(ctx, s.plan.chain, waiting.blob.Digest, s.plan.keys)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			// The row says the bytes were there and the archive does not have them. The row is
			// restored all the same and the attachment is not: an object whose content is gone is
			// the honest outcome, and refusing the whole restore over one missing file would be
			// the wrong trade on the day this is being used.
			s.report.Withhold(domain.WithheldMediaMissing)
			return nil
		}
		return err
	}
	defer func() { _ = content.Close() }()

	return s.applier.Objects.Put(ctx, storage.Upload{
		Key: waiting.key, Content: content, Size: waiting.blob.Bytes,
		ContentType: mediaContentType,
	})
}

// mediaContentType is what the object store is told an archived attachment is.
//
// The row carries the sniffed type and the store keeps its own; re-sniffing here would mean reading
// the whole attachment twice over somebody else's network to learn what the row already says. The
// generic type is what the port asks for and what the download path replaces from the row.
const mediaContentType = "application/octet-stream"

// ruleOf is the conflict rule a stored restore applies, SKIP unless another was named. The same
// default the request has, read from the row rather than from the request - the row is what the job
// picks up minutes later.
func ruleOf(restore domain.Restore) domain.ConflictRule {
	if restore.ConflictRule == "" {
		return domain.ConflictSkip
	}
	return restore.ConflictRule
}
