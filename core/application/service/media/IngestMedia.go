// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"bytes"
	"context"
	"errors"
	"log/slog"

	repository "github.com/Jersyfi/hubtask/core/application/repository/media"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/port/storage"
	"github.com/Jersyfi/hubtask/core/port/text"
)

// IngestMedia is the pipeline's other end: the three steps, run by this server, for bytes
// that arrived here rather than from a client that could be told where to put them.
//
// The three-step flow exists because the server does not carry a client's bytes (arc42 §8.4). A
// mail intake is the case where it does: the message came in whole, over somebody else's bridge,
// and there is nobody to hand a presigned URL to. So the same three steps run here in order -
// staged, written, sealed - through the same repository, the same store and the same guard.
// Nothing about what an object has to survive changes; what changes is who performs the steps.
//
// Not a catalogue entry, for IntakeJumbleEntry's reason: there is no actor to authorise. The
// tenant comes from the intake's token and from nowhere else, and the object records no uploader -
// naming an account would invent a person who did this.
//
// An ingest that stages and then fails leaves bytes and a PENDING record behind, and that is what
// the reconciliation is for. It is seeded here for the same reason the staging seeds it:
// nothing in this system may enumerate tenants, so a tenant whose only uploads arrive by mail
// would otherwise have a reclaimer nobody ever started (multi-tenancy.md §2.1).
type IngestMedia struct {
	Objects repository.Objects
	Store   storage.ObjectStore
	Guard   storage.Guard
	// Jobs is the half of the queue this needs: an ingest asks for the reclaimer to run and never
	// claims any work itself, which is the same cut every other service that seeds a job makes.
	Jobs Enqueuer
	// UnitOfWork opens the two short transactions this needs. Two rather than one, and the byte
	// write between them rather than inside them: an object store is somebody else's machine, and
	// a transaction waiting on one holds a connection for as long as they feel like taking
	// (observability-reliability.md §8).
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	Config     env.Config
	// Text brings the file name to normal form C on the way in (i18n-l10n.md §5).
	Text text.Normalizer
	// Scanner checks the bytes before they are stored; nil scans nothing.
	Scanner storage.Scanner
}

// Enqueuer is the half of the queue an ingest needs: it asks for work and never claims any.
type Enqueuer interface {
	Enqueue(ctx context.Context, request queue.Request) (shared.ID, error)
}

// seedReconciliation is scheduleReconciliation for a caller with no actor. The same request, and
// the same tolerance of a build wired without a queue.
func seedReconciliation(ctx context.Context, jobs Enqueuer, tenantID shared.ID) error {
	if jobs == nil {
		return nil
	}
	_, enqueued := jobs.Enqueue(ctx, queue.Request{
		Kind:      queue.KindMediaReconcile,
		TenantID:  tenantID,
		DedupeKey: tenantID.String(),
	})
	return enqueued
}

// IngestedFile is one file the server already holds.
type IngestedFile struct {
	// ID is the object's identifier, minted by the caller where it has to name the object before
	// it is stored (a converted board's pictures); zero mints one.
	ID shared.ID
	// UploadedBy is the account the object is recorded as uploaded by: the person who brought the
	// file in, where there is one. Zero records none, as for a mail.
	UploadedBy shared.ID
	FileName   string
	// ClaimedType is what the sender called it. Held against the sniff by the guard and never
	// trusted on its own, exactly as a client's claim is (T-11).
	ClaimedType string
	Content     []byte
}

// Execute stores each file and answers the identifiers, in the order they were given.
//
// One file that cannot be stored does not lose the rest: it is skipped and the ones that worked
// are answered, because what this serves is an inbox entry, and an entry with three of its four
// attachments is worth more than no entry at all. What it does not do is answer an identifier for
// something unsealed - a caller attaching one of these attaches a READY object, or one held for a
// scan, which serves nothing until the scan clears it.
func (h IngestMedia) Execute(
	ctx context.Context, tenantID shared.ID, files []IngestedFile,
) ([]shared.ID, error) {
	if tenantID.IsZero() {
		return nil, shared.ErrInternal.WithDetail("media.ingest_without_tenant")
	}

	stored := make([]shared.ID, 0, len(files))
	for _, file := range files {
		id, err := h.one(ctx, tenantID, file)
		if err != nil {
			// Logged with the identifier and the reason, never with the file name: a name off a
			// mail is user content, and rule 10 keeps it out of every log.
			slog.WarnContext(ctx, "an inbound attachment was not stored",
				slog.String("tenant_id", tenantID.String()),
				slog.String("error", err.Error()))
			continue
		}
		stored = append(stored, id)
	}
	return stored, nil
}

// one runs the three steps for a single file.
func (h IngestMedia) one(
	ctx context.Context, tenantID shared.ID, file IngestedFile,
) (shared.ID, error) {
	stored, err := h.IngestOne(ctx, tenantID, file)
	return stored.ID, err
}

// Stored is one file the ingest stored: its object, and whether it waits for the scanner.
type Stored struct {
	ID   shared.ID
	Held bool
}

// IngestOne runs the three steps for a single file and answers what became of it: an infected file is
// refused media.infected, bytes the guard refuses with the guard's code.
func (h IngestMedia) IngestOne(
	ctx context.Context, tenantID shared.ID, file IngestedFile,
) (Stored, error) {
	now := h.Clock.Now()
	scope := persistence.Scope{TenantID: tenantID}
	id := file.ID
	if id.IsZero() {
		id = h.IDs.NewID()
	}

	object, err := media.NewPendingObject(media.NewObjectInput{
		ID:           id,
		TenantID:     tenantID,
		FileName:     file.FileName,
		ClaimedType:  file.ClaimedType,
		DeclaredSize: int64(len(file.Content)),
		SizeLimit:    h.Config.Request.MaxUploadBytes,
		Usage:        media.UsageAttachment,
		// No uploader for a mail: the intake authenticates the tenant and nobody else, and an
		// account there would be an author this system invented.
		CreatedBy: file.UploadedBy,
		Now:       now,
		Text:      h.Text,
	})
	if err != nil {
		return Stored{}, err
	}

	if err := h.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		if err := h.Objects.Insert(ctx, object); err != nil {
			return err
		}
		return seedReconciliation(ctx, h.Jobs, tenantID)
	}); err != nil {
		return Stored{}, err
	}

	held, err := h.scan(ctx, object, file.Content)
	if err != nil {
		return Stored{}, err
	}
	sealed, err := h.write(ctx, object, file.Content, held)
	if err != nil {
		// The bytes are removed where they got as far as being written, and the PENDING record is
		// left to the reconciliation. Removing the record here would be a second deletion path for
		// media, and media deletion is kept in one place.
		h.discard(ctx, object)
		return Stored{}, err
	}

	if err := h.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		if err := h.Objects.Seal(ctx, sealed); err != nil {
			return err
		}
		if held {
			return seedScan(ctx, h.Jobs, tenantID)
		}
		return nil
	}); err != nil {
		return Stored{}, err
	}
	return Stored{ID: sealed.ID, Held: held}, nil
}

// scan judges the bytes before anything is stored and reports whether the file is to be held: the
// scanner could not answer. A malicious file is refused and never reaches the store.
func (h IngestMedia) scan(ctx context.Context, object media.Object, content []byte) (bool, error) {
	if h.Scanner == nil {
		return false, nil
	}
	verdict, err := h.Scanner.Scan(ctx, bytes.NewReader(content))
	if errors.Is(err, shared.ErrUnavailable) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	if verdict.Malicious {
		slog.WarnContext(ctx, "an inbound attachment was refused as malicious",
			slog.String("media_id", object.ID.String()), slog.String("signature", verdict.Signature))
		return false, media.Infected()
	}
	return false, nil
}

// write judges the bytes and puts them in the store, and answers the object as it will be sealed.
//
// The guard runs before the write rather than after it, which is what a local-storage installation
// already does on its content route: the bytes pass through this process either way, so judging
// them on the way in means unacceptable bytes never reach the store at all (T-11, T-17). What the
// confirmation does for a presigned upload - read back and judge - has nothing left to add here,
// because nothing between the judgement and the write could have changed them.
func (h IngestMedia) write(
	ctx context.Context, object media.Object, content []byte, held bool,
) (media.Object, error) {
	inspection, err := h.Guard.Inspect(
		bytes.NewReader(content), object.ContentType, h.Config.Request.MaxUploadBytes)
	if err != nil {
		return media.Object{}, err
	}

	if err := h.Store.Put(ctx, storage.Upload{
		Key:         object.StorageKey,
		ContentType: inspection.ContentType,
		Size:        object.ByteSize,
		Content:     inspection.Content,
	}); err != nil {
		return media.Object{}, err
	}
	if held {
		return object.HeldForScan(inspection.ContentType, object.ByteSize)
	}
	return object.Sealed(inspection.ContentType, object.ByteSize)
}

// discard removes the bytes of an ingest that failed after writing them.
func (h IngestMedia) discard(ctx context.Context, object media.Object) {
	if err := h.Store.Delete(ctx, object.StorageKey); err != nil {
		slog.WarnContext(ctx, "removing the bytes of a failed ingest failed",
			slog.String("media_id", object.ID.String()),
			slog.String("error", err.Error()))
	}
}
