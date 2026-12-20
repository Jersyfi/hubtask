// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package importer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/Jersyfi/hubtask/core/application/archive"
	repository "github.com/Jersyfi/hubtask/core/application/repository/importer"
	"github.com/Jersyfi/hubtask/core/application/service/backup"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	backupdomain "github.com/Jersyfi/hubtask/core/domain/model/backup"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

// Runner performs one import, end to end, for the job.
//
// Claim the run, read the file back from the object store, convert it, write the records as an
// archive into memory, apply that archive through the restore's applier in MERGE mode with skip,
// finish the run with the report, advance the synchronisation epoch, mark the file for deletion.
// Every step but the conversion is one the restore performs too, which is what "one ingestion
// path" means in code.
type Runner struct {
	Runs       repository.Runs
	Objects    ObjectFinder
	Store      storage.ObjectStore
	Converters map[domain.Kind]repository.Converter
	// Containers, Buckets, Labels and Items read the collection an import lands in, where it
	// names one: whether it is still the hub's, and what it holds that the file's names meet.
	Containers ContainerFinder
	Buckets    BucketReader
	Labels     LabelReader
	Items      ItemOrders
	Applier    backup.Applier
	// Forms holds what an import into an existing collection would create to its types' forms;
	// nil holds nothing, as a build without forms does.
	Forms FormHolder
	// Ladders holds every entry the file brings to the ladder of the collection it lands in; nil
	// holds nothing, as a build without the hierarchy factory does.
	Ladders Hierarchies
	// Options asks whether the place uses what the file brings; nil asks nothing.
	Options OptionAsker
	// Statuses settles each collection a landed import wrote entries into where its workflows
	// stand: the rows carry no status of their own. Nil settles nothing.
	Statuses   StatusSettler
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// MaxBytes bounds the file read back: the upload limit, which the object cannot exceed, held
	// here again because a bound a caller has to remember is a bound somebody forgets.
	MaxBytes int64
	// SchemaVersion and ProductVersion stamp the archive's manifest, as a backup's are.
	SchemaVersion  string
	ProductVersion string
}

// StatusSettler puts a collection's entries where the workflows in force for their types stand -
// entered where they carry no status those workflows know (work.StatusSettler).
type StatusSettler interface {
	Settle(ctx context.Context, actor appshared.ActorContext, collection work.Container, now time.Time) error
}

// RunInput names the import and the tenant the job runs for.
type RunInput struct {
	ImportID shared.ID
	TenantID shared.ID
	Report   func(float64)
}

// Run performs the import. A failure of the file - the wrong kind, an unreadable document - is
// the run's outcome, recorded on it and answered as nil, so that the job finishes rather than
// retrying a file that will fail the same way; the store or the database being away is returned,
// so that the job retries and the next attempt continues the same run.
func (r Runner) Run(ctx context.Context, in RunInput) error {
	scope := persistence.Scope{TenantID: in.TenantID}

	var run domain.Run
	var object mediaObject
	var target *repository.Target
	var collection work.Container
	var gone error
	claimed := false
	err := r.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		found, err := r.Runs.Find(ctx, in.ImportID)
		if err != nil {
			return err
		}
		run = found
		if run.Status == domain.StatusSucceeded || run.Status == domain.StatusFailed {
			return nil
		}
		ok, err := r.Runs.Claim(ctx, in.ImportID, r.Clock.Now())
		if err != nil {
			return err
		}
		claimed = ok
		if !ok {
			return nil
		}
		stored, err := r.Objects.Find(ctx, run.MediaID)
		if err != nil {
			return err
		}
		object = mediaObject{key: stored.StorageKey, size: stored.ByteSize, name: stored.FileName}
		if run.CollectionID.IsZero() {
			return nil
		}
		target, collection, err = r.target(ctx, run)
		if err != nil && !isTransient(err) {
			// The collection left the hub since the import was accepted: the run's outcome.
			gone, err = err, nil
		}
		return err
	})
	if err != nil {
		return err
	}
	if !claimed {
		return nil
	}
	if gone != nil {
		return r.finish(ctx, scope, run, backupdomain.Report{}, nil, gone)
	}

	report, refused, landedIn, applied := r.perform(ctx, in, run, object, target, collection)
	if applied == nil && !run.DryRun {
		applied = r.settle(ctx, scope, run, landedIn)
	}
	if applied != nil && isTransient(applied) {
		// The store or the database being away is not the file's fault: the run stays RUNNING
		// with the progress it recorded, the job retries, and the next attempt claims the same
		// run and continues where the batches got to.
		return applied
	}
	return r.finish(ctx, scope, run, report, refused, applied)
}

type mediaObject struct {
	key  string
	size int64
	// name is the file's name as it arrived - user content, handed to the converter and never
	// to a log (rule 10).
	name string
}

// target reads the collection an import lands in, in the claim's transaction: still a live
// collection of the run's hub, its live columns and labels, and the order keys to rank after.
func (r Runner) target(ctx context.Context, run domain.Run) (*repository.Target, work.Container, error) {
	collection, err := r.Containers.Find(ctx, run.CollectionID)
	if err != nil && !errors.Is(err, shared.ErrNotFound) {
		return nil, work.Container{}, err
	}
	if err != nil || collection.Type != work.ContainerCollection || collection.ParentID != run.HubID || collection.DeletedAt != nil {
		return nil, work.Container{}, shared.ErrValidation.WithDetail(domain.CodeNotInHub)
	}
	target, err := r.targetOf(ctx, collection)
	return target, collection, err
}

func (r Runner) targetOf(ctx context.Context, collection work.Container) (*repository.Target, error) {
	target := &repository.Target{Collection: collection.ID}
	buckets, err := r.Buckets.List(ctx, collection.ID)
	if err != nil {
		return nil, err
	}
	for _, bucket := range buckets {
		target.Buckets = append(target.Buckets, repository.Named{ID: bucket.ID, Name: bucket.Name})
	}
	labels, err := r.Labels.List(ctx, collection.ID)
	if err != nil {
		return nil, err
	}
	for _, label := range labels {
		target.Labels = append(target.Labels, repository.Named{ID: label.ID, Name: label.Name})
	}
	if target.LastBucketOrder, err = r.Buckets.LastOrderKey(ctx, collection.ID); err != nil {
		return nil, err
	}
	if target.LastEntryOrder, err = r.Items.LastOrderKey(ctx, collection.ID, shared.ID("")); err != nil {
		return nil, err
	}
	return target, nil
}

// stem is the file's name without its extension, for a converter that names a collection after
// it: `errands.csv` is *errands*. Nothing else is read into it - a name is a name.
func stem(fileName string) string {
	name := strings.TrimSpace(fileName)
	if dot := strings.LastIndex(name, "."); dot > 0 {
		name = name[:dot]
	}
	return strings.TrimSpace(name)
}

// perform is the fallible middle: the file, the conversion, the archive, the apply. What it
// answers is the outcome the run records.
func (r Runner) perform(
	ctx context.Context, in RunInput, run domain.Run, object mediaObject, target *repository.Target, collection work.Container,
) (backupdomain.Report, []domain.Refusal, []shared.ID, error) {
	converter, ok := r.Converters[run.Kind]
	if !ok {
		return backupdomain.Report{}, nil, nil, shared.ErrValidation.WithDetail(domain.CodeKindUnsupported)
	}
	if r.MaxBytes > 0 && object.size > r.MaxBytes {
		return backupdomain.Report{}, nil, nil, shared.ErrValidation.WithDetail(domain.CodeFileNotKind)
	}
	stored, err := r.Store.Get(ctx, object.key)
	if err != nil {
		return backupdomain.Report{}, nil, nil, err
	}
	defer func() { _ = stored.Content.Close() }()
	content := io.Reader(stored.Content)
	if r.MaxBytes > 0 {
		content = io.LimitReader(content, r.MaxBytes+1)
	}

	// The file is read whole, once: the digest that salts the identities needs every byte, and
	// the converters parse a document rather than a stream. Bounded by the upload limit above.
	raw, err := io.ReadAll(content)
	if err != nil {
		return backupdomain.Report{}, nil, nil, err
	}
	if r.MaxBytes > 0 && int64(len(raw)) > r.MaxBytes {
		return backupdomain.Report{}, nil, nil, shared.ErrValidation.WithDetail(domain.CodeFileNotKind)
	}
	digest := sha256.Sum256(raw)

	now := r.Clock.Now()
	result, err := converter.Convert(ctx, repository.Source{
		Content: bytes.NewReader(raw), Hub: run.HubID, Into: target, Name: stem(object.name), Digest: hex.EncodeToString(digest[:]),
		Mapping: run.Mapping, Now: now, Actor: run.RequestedBy, Zone: run.Zone, Language: run.Language,
	})
	if err != nil {
		return backupdomain.Report{}, nil, nil, err
	}
	left, err := r.leaveOut(ctx, run, collection, &result)
	if err != nil {
		return backupdomain.Report{}, result.Refused, nil, err
	}
	if err := r.relevelAll(ctx, persistence.Scope{TenantID: in.TenantID}, run, collection, &result); err != nil {
		return backupdomain.Report{}, result.Refused, nil, err
	}
	if target != nil {
		if err := r.hold(ctx, persistence.Scope{TenantID: in.TenantID}, run, collection, &result); err != nil {
			return backupdomain.Report{}, result.Refused, nil, err
		}
	}

	store := newMemoryStore()
	prefix := "import-" + run.ID.String()
	var media archive.Media
	if len(result.Media) > 0 {
		media = memoryMedia(result.Media)
	}
	_, err = archive.NewWriter(store, r.Applier.Cipher, media).Write(ctx, archive.Request{
		ArchiveID: run.ID, Prefix: prefix,
		Scope:          archive.Scope{Kind: archive.ScopeTenant, ID: in.TenantID.String()},
		Mode:           archive.ModeFull,
		SnapshotAt:     now,
		SchemaVersion:  r.SchemaVersion,
		ProductVersion: r.ProductVersion,
		Encryption:     archive.Encryption{Mode: archive.EncryptionNone},
		IncludeMedia:   media != nil,
	}, recordSource{records: result.Records})
	if err != nil {
		return backupdomain.Report{}, result.Refused, nil, err
	}

	report, err := r.Applier.Ingest(ctx, backup.IngestInput{
		TenantID: in.TenantID, RunID: run.ID, Store: store, Prefix: prefix,
		Progress: func(ctx context.Context, report backupdomain.Report, decided map[string]int) error {
			return r.Runs.RecordProgress(ctx, run.ID, report, decided)
		},
		Resume: backupdomain.Restore{Progress: run.Progress, Report: run.Report},
		Report: in.Report, DryRun: run.DryRun,
	})
	if err != nil && shared.AsError(err).DetailCode == "containers.name_taken" {
		// A collection the file would create meets one the hub already holds, by name. The run's
		// outcome, in the import's own words: the applier says what collided, and the
		// person reading the run needs to know what to do about it - rename, or another hub.
		err = shared.ErrConflict.WithDetail(domain.CodeCollectionExists).WithCause(err)
	}
	// What the source carried and the product has no place for is counted with the rest of
	// what did not land, by reason, so that the person reads one report rather than two.
	// A part its place does not use is named beside them, under the option's part.
	for what, n := range left {
		if report.Withheld == nil {
			report.Withheld = map[string]int{}
		}
		report.Withheld[what] += n
	}
	for what, n := range result.Unmapped {
		if n == 0 {
			continue
		}
		if report.Withheld == nil {
			report.Withheld = map[string]int{}
		}
		report.Withheld["unmapped_"+what] += n
	}
	return report, result.Refused, landedIn(result.Records["work_items"]), err
}

// settle puts the entries the import wrote where the workflows in force stand, collection by
// collection, as the requester. Settling twice moves nothing the first time settled, so a retry
// after a failure here is safe.
func (r Runner) settle(ctx context.Context, scope persistence.Scope, run domain.Run, collections []shared.ID) error {
	if r.Statuses == nil || len(collections) == 0 {
		return nil
	}
	actor := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: run.TenantID, AccountID: run.RequestedBy}
	return r.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		for _, id := range collections {
			collection, err := r.Containers.Find(ctx, id)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if err := r.Statuses.Settle(ctx, actor, collection, r.Clock.Now()); err != nil {
				return err
			}
		}
		return nil
	})
}

// landedIn answers the collections the converted entries name, in the order first named.
func landedIn(records []archive.Record) []shared.ID {
	var out []shared.ID
	seen := map[string]bool{}
	for _, record := range records {
		id, _ := record.Data["collection_id"].(string)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		if parsed, err := shared.ParseID(id); err == nil {
			out = append(out, parsed)
		}
	}
	return out
}

// finish records the outcome, advances the epoch on success, releases the run's claim on its file
// and marks the file for deletion either way - a file somebody imported is not a file they
// attached. A dry run wrote nothing and keeps the file for the import it previews; one never
// imported is the media sweep's, as any object nothing references.
func (r Runner) finish(ctx context.Context, scope persistence.Scope, run domain.Run, report backupdomain.Report, refused []domain.Refusal, applied error) error {
	status := domain.StatusSucceeded
	code := ""
	if applied != nil {
		status = domain.StatusFailed
		code = errorCode(applied)
	}
	err := r.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		if err := r.Runs.Finish(ctx, domain.Outcome{
			ID: run.ID, Status: status, Report: report, Refused: refused, ErrorCode: code, FinishedAt: r.Clock.Now(),
		}); err != nil {
			return err
		}
		if err := r.release(ctx, run); err != nil {
			return err
		}
		if run.DryRun {
			return nil
		}
		if _, err := r.Objects.MarkDeleted(ctx, run.MediaID, r.Clock.Now()); err != nil && !errors.Is(err, shared.ErrNotFound) {
			return err
		}
		if status == domain.StatusSucceeded {
			return r.Applier.AdvanceEpoch(ctx)
		}
		return nil
	})
	// A failure of the file is the run's outcome, recorded above; the job is done with it.
	return err
}

// release gives back the count the run held on its file - its acceptance's claim, or a pass's
// recount of the waiting run - in the transaction that ends the run, which Runs.Finish allows
// once. Floored at zero, so a run nothing counted gives back nothing.
func (r Runner) release(ctx context.Context, run domain.Run) error {
	return r.Objects.AdjustRefCount(ctx, run.MediaID, -1)
}

// Abandon closes a run whose job the queue has given up on: FAILED under its own code, and the
// file marked for deletion as after any import that ran. A dry run keeps its file, as when it ends;
// a run that ended already, or is not there, is left as it is.
func (r Runner) Abandon(ctx context.Context, importID, tenantID shared.ID) error {
	err := r.UnitOfWork.Within(ctx, persistence.Scope{TenantID: tenantID}, func(ctx context.Context) error {
		run, err := r.Runs.Find(ctx, importID)
		if err != nil {
			return err
		}
		if run.Status == domain.StatusSucceeded || run.Status == domain.StatusFailed {
			return nil
		}
		if err := r.Runs.Finish(ctx, domain.Outcome{
			ID: run.ID, Status: domain.StatusFailed, Report: run.Report, ErrorCode: domain.CodeRunAbandoned, FinishedAt: r.Clock.Now(),
		}); err != nil {
			return err
		}
		if err := r.release(ctx, run); err != nil {
			return err
		}
		if run.DryRun {
			return nil
		}
		if _, err := r.Objects.MarkDeleted(ctx, run.MediaID, r.Clock.Now()); err != nil && !errors.Is(err, shared.ErrNotFound) {
			return err
		}
		return nil
	})
	if errors.Is(err, shared.ErrNotFound) || errors.Is(err, shared.ErrConflict) {
		return nil
	}
	return err
}

// errorCode is what the run records about a failure: the typed error's detail, or the category.
func errorCode(err error) string {
	var typed *shared.Error
	if errors.As(err, &typed) {
		if typed.DetailCode != "" {
			return typed.DetailCode
		}
		return typed.Code
	}
	return domain.CodeFileNotKind
}

// isTransient says whether a failure is the database or the store being away - worth a retry -
// rather than the file being what it is.
func isTransient(err error) bool {
	var typed *shared.Error
	if errors.As(err, &typed) {
		return typed.Category == shared.CategoryUnavailable || typed.Category == shared.CategoryInternal
	}
	return true
}

// recordSource hands the converter's records to the writer in the archive's entity order.
type recordSource struct {
	records map[string][]archive.Record
}

func (s recordSource) Records(_ context.Context, entity archive.Entity, _ time.Time, yield func(archive.Record) error) error {
	for _, record := range s.records[entity.Name] {
		if err := yield(record); err != nil {
			return err
		}
	}
	return nil
}

// memoryMedia hands the writer the attachments a converter read out of the file, by digest.
type memoryMedia map[string][]byte

func (m memoryMedia) Open(_ context.Context, digest string) (io.ReadCloser, error) {
	content, ok := m[digest]
	if !ok {
		return nil, shared.ErrNotFound.WithDetail(archive.CodeMediaMissing)
	}
	return io.NopCloser(bytes.NewReader(content)), nil
}
