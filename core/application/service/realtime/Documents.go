// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package realtime serves live documents (F-8, offline-sync.md §13): who may open and write one,
// the order its updates are handed out in, and the snapshot that compacts its log.
//
// Not catalogue use cases, for the sync pull's reason: a connection is a stream of small acts on
// one document, and each is authorised here against the place the document's kind names. What a
// document belongs to - a page, a whiteboard - is the kind's; this package knows only that a kind
// can say where a document sits.
package realtime

import (
	"context"
	"strings"

	repository "github.com/Jersyfi/hubtask/core/application/repository/realtime"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// The actions a refusal is recorded under.
const (
	DocumentReadAction  audit.Action = "realtime.document.read"
	DocumentWriteAction audit.Action = "realtime.document.write"
)

// The token scopes a document needs: the entries' own, because a token's vocabulary is the
// catalogue's (catalogue.Scopes) and a live document is work like an entry is.
const (
	documentsRead  = "items:read"
	documentsWrite = "items:write"
)

// documentTarget is what a refusal names.
const documentTarget = "realtime_document"

// Place is where a document sits, as its kind says: the scope path its reader and writer are judged
// on, and the permissions each needs there.
type Place struct {
	Path  []identity.Scope
	Read  service.Permission
	Write service.Permission
	// On names the entry a document belongs to, so a role reading only its own entries is
	// judged on it as on the entry (an entry's presence).
	On access.ItemSubject
	// PresenceOnly is a document that carries awareness alone - who is here, who is replying -
	// and never an update or a snapshot: nothing of it is stored.
	PresenceOnly bool
	// Product is the product a document is part of, asked at HubID before it is opened or
	// written; empty is the base, which every place has (a note's document).
	Product module.Key
	HubID   shared.ID
}

// ModulesInUse refuses a product off at a hub (setting.Modules).
type ModulesInUse interface {
	RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error
}

// Locator is a kind's answer to "where does this document sit". It runs inside a read-only
// transaction the service opens; a document whose owner is gone answers shared.ErrNotFound.
type Locator interface {
	Locate(ctx context.Context, actor appshared.ActorContext, id shared.ID) (Place, error)
}

// Seeder is a Locator whose documents start from a text their owner holds: a page's body. It is
// asked inside a read-only transaction, after the read was authorised. A kind that is none, a
// whiteboard, starts its documents empty and owes them nothing.
type Seeder interface {
	SeedText(ctx context.Context, actor appshared.ActorContext, id shared.ID) (string, error)
}

// Authorizer records a refusal and answers it as an error; Permits answers without a record, for
// a question that is not anybody trying anything (whether to offer writing, a connection's
// re-check after a wake).
type Authorizer interface {
	Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error
	Permits(ctx context.Context, actor appshared.ActorContext, request access.Request) (bool, error)
}

// Documents is the service.
type Documents struct {
	Store      repository.Documents
	Kinds      map[domain.Kind]Locator
	Authorizer Authorizer
	// Modules answers whether a document's product is on at its hub; nil refuses every document
	// of a product.
	Modules    ModulesInUse
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// Random draws a generation.
	Random clock.RandomSource
	// Floor and GateMigration are the release gate of the generations (versioning-release.md §4):
	// an older binary hands out an earlier generation's rows and stores under none, so no document
	// starts one until the floor has reached the migration that brought them. A zero gate is closed.
	Floor         persistence.CompatibilityFloor
	GateMigration int64
}

// Opened is what a connection starts from: the snapshot, the updates after it, where the log
// stands, and whether the reader may write.
type Opened struct {
	Head     domain.Head
	Snapshot *domain.Snapshot
	Updates  []domain.Update
	// More is a log longer past its snapshot than one opening reads; the rest follows with Since.
	More     bool
	Writable bool
	// Generations says that the server keeps generations: the client is told the document's, which
	// is Head's, and every write names the one it was handed.
	Generations bool
	// Moved is a client whose document is not of the store's generation: nothing is handed out.
	// Head.Cause says what started the one that stands.
	Moved bool
	// SeedOwed asks this writer for the generation's seed, made from SeedText.
	SeedOwed bool
	SeedText string
}

// Open authorises the reader and reads the document: the generation's snapshot and the updates
// after it. Where generations are kept, a writer's opening draws the first one of a document that
// has none, and a client whose document is of another generation is handed nothing.
func (d Documents) Open(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, stated domain.Stated,
) (Opened, error) {
	place, err := d.locate(ctx, actor, ref)
	if err != nil {
		return Opened{}, err
	}
	if err := d.productOn(ctx, actor, place); err != nil {
		return Opened{}, err
	}
	if err := d.Authorizer.Authorize(ctx, actor, d.request(ref, place, place.Read, DocumentReadAction, documentsRead)); err != nil {
		return Opened{}, err
	}
	writable, err := d.mayWrite(ctx, actor, ref, place)
	if err != nil {
		return Opened{}, err
	}
	kept, err := d.KeepsGenerations(ctx)
	if err != nil {
		return Opened{}, err
	}
	opened, err := d.read(ctx, actor, ref, stated, Opened{Writable: writable, Generations: kept})
	if err != nil || !kept || !writable || stated.Unannounced() || opened.Head.Exists {
		return opened, err
	}
	if err := d.materialize(ctx, actor, ref); err != nil {
		return Opened{}, err
	}
	return d.read(ctx, actor, ref, stated, Opened{Writable: writable, Generations: kept})
}

// read fills an opening from the store. Its statements each see what is committed when they run, so
// the head is read again after the rows: where a generation started or was seeded meanwhile, the
// rows may be of both, and the document is read anew.
func (d Documents) read(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, stated domain.Stated, asked Opened,
) (Opened, error) {
	var opened Opened
	err := d.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for {
			opened = asked
			if err := d.fill(ctx, actor, ref, stated, &opened); err != nil || !opened.Generations || opened.Moved {
				return err
			}
			head, err := d.Store.Head(ctx, ref)
			if err != nil {
				return err
			}
			if head.Generation == opened.Head.Generation && head.SeedOwed == opened.Head.SeedOwed {
				return nil
			}
		}
	})
	if err != nil {
		return Opened{}, err
	}
	opened.More = len(opened.Updates) == domain.MaxOpenUpdates
	return opened, nil
}

// fill reads the head, admits the client, and reads the generation's snapshot and what follows it.
func (d Documents) fill(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, stated domain.Stated, opened *Opened,
) error {
	var err error
	if opened.Head, err = d.Store.Head(ctx, ref); err != nil {
		return err
	}
	if opened.Generations {
		if err := d.admit(ctx, actor, ref, stated, opened); err != nil || opened.Moved {
			return err
		}
	}
	snapshot, found, err := d.Store.Snapshot(ctx, ref, opened.Head.BaseSeq)
	if err != nil {
		return err
	}
	after := opened.Head.BaseSeq
	if found {
		opened.Snapshot, after = &snapshot, snapshot.UpToSeq
	}
	opened.Updates, err = d.Store.Since(ctx, ref, after, domain.MaxOpenUpdates)
	return err
}

// admit judges what the client's document holds against the store's, and hands a writer of an
// owed generation the text to seed it from. A client of an earlier release is never told that a
// generation moved before it opened: it reads the document, and writes it only at generation 0.
func (d Documents) admit(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, stated domain.Stated, opened *Opened,
) error {
	if stated.Unannounced() {
		opened.Writable = opened.Writable && opened.Head.Exists && opened.Head.Admits(stated, false)
		return nil
	}
	text := ""
	if seeder, seeds := d.seeder(ref); seeds && opened.Head.SeedOwed && opened.Writable {
		var err error
		if text, err = seeder.SeedText(ctx, actor, ref.ID); err != nil {
			return err
		}
	}
	if !opened.Head.Admits(stated, strings.TrimSpace(text) == "") {
		opened.Moved = true
		return nil
	}
	if opened.Head.SeedOwed && opened.Writable {
		opened.SeedOwed, opened.SeedText = true, text
	}
	return nil
}

// materialize draws the first generation of a document that has no row; of two writers opening at
// once the first one's stands.
func (d Documents) materialize(ctx context.Context, actor appshared.ActorContext, ref domain.Ref) error {
	_, seeds := d.seeder(ref)
	return d.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		return d.Store.Materialize(ctx, ref, d.draw(), seeds, d.Clock.Now())
	})
}

func (d Documents) seeder(ref domain.Ref) (Seeder, bool) {
	seeder, seeds := d.Kinds[ref.Kind].(Seeder)
	return seeder, seeds
}

// draw answers a generation; 0, the generation of a document made before they were kept, is never
// drawn.
func (d Documents) draw() int64 { return int64(d.Random.IntN(int(domain.MaxGeneration))) + 1 }

// KeepsGenerations reports whether the release gate is open.
func (d Documents) KeepsGenerations(ctx context.Context) (bool, error) {
	if d.Floor == nil || d.GateMigration == 0 {
		return false, nil
	}
	return d.Floor.Reached(ctx, d.GateMigration)
}

// Caught is what a connection has missed: the generation's snapshot where it was handed nothing of
// the generation yet and there is one, then the updates after that or after the place it stands at.
type Caught struct {
	Head     domain.Head
	Snapshot *domain.Snapshot
	Updates  []domain.Update
}

// Since answers what a connection has missed after a place, woken by a write or catching up. The
// product and the reader are asked again, the reader without a record: a product switched off or
// access ended while connected ends the connection on the next update rather than at the next
// opening. A connection whose document is no longer the store's is answered
// realtime.generation_moved, and nothing else; held is as Append takes it. One that was handed
// nothing of a document without a row takes the document's first generation up: nothing was
// replaced, and Head names it.
func (d Documents) Since(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held, after int64,
) (Caught, error) {
	place, err := d.locate(ctx, actor, ref)
	if err != nil {
		return Caught{}, err
	}
	if err := d.productOn(ctx, actor, place); err != nil {
		return Caught{}, err
	}
	may, err := d.Authorizer.Permits(ctx, actor, d.request(ref, place, place.Read, DocumentReadAction, documentsRead))
	if err != nil {
		return Caught{}, err
	}
	if !may {
		return Caught{}, shared.ErrForbidden.WithDetail("realtime.access_ended")
	}
	var out Caught
	err = d.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		out, err = d.missed(ctx, ref, held, after)
		return err
	})
	if err != nil {
		return Caught{}, err
	}
	return out, nil
}

// missed reads the updates and then the head: while the head answers the generation the connection
// holds, every row read before it is of that generation. A place at or below the base is before the
// generation's own rows; the snapshot, or else the base, is where it goes on, and the rows are read
// again from there.
func (d Documents) missed(ctx context.Context, ref domain.Ref, held, after int64) (Caught, error) {
	var out Caught
	for {
		var err error
		if out.Updates, err = d.Store.Since(ctx, ref, after, domain.MaxOpenUpdates); err != nil {
			return out, err
		}
		if out.Head, err = d.Store.Head(ctx, ref); err != nil {
			return out, err
		}
		if held != domain.Unwritten || out.Head.Cause != "" {
			if err := d.stands(ctx, out.Head, held); err != nil {
				return out, err
			}
		}
		base := out.Head.BaseSeq
		if after > base {
			return out, nil
		}
		snapshot, found := domain.Snapshot{}, false
		if out.Head.SnapshotSeq > base {
			if snapshot, found, err = d.Store.Snapshot(ctx, ref, base); err != nil {
				return out, err
			}
		}
		switch {
		case found:
			out.Snapshot, after = &snapshot, snapshot.UpToSeq
		case after < base:
			after = base
		default:
			return out, nil
		}
	}
}

// stands refuses a connection that holds another document than the store's. Where generations are
// kept, a row goes only with its page or board, or with a workspace replaced from a backup: a
// connection that was handed one and finds none is told the import.
func (d Documents) stands(ctx context.Context, head domain.Head, held int64) error {
	if head.Exists {
		if head.Generation == max(held, 0) {
			return nil
		}
		return GenerationMoved(head)
	}
	if held == domain.Unwritten {
		return nil
	}
	if held == 0 {
		if kept, err := d.KeepsGenerations(ctx); err != nil || !kept {
			return err
		}
	}
	head.Cause = domain.CauseImport
	return GenerationMoved(head)
}

// Appended is where an update landed, and whether the writer should send a snapshot.
type Appended struct {
	Seq           int64
	CompactionDue bool
	// Overdue is a log asked five rounds over without a snapshot (domain.BacklogAlarm), counted
	// for the alert that warns before reconnects slow down.
	Overdue bool
}

// Append stores one update from a writer of the generation it was handed, 0 where it was told none
// and domain.Unwritten where the store held no row of the document, unless the editors could not read it (realtime.update_unreadable), the document is of another
// generation or owes its seed (realtime.generation_moved), or the log has reached
// domain.MaxUncompacted without a snapshot (realtime.compaction_overdue): then nothing is stored. An
// update of nothing is answered as stored and takes no place.
func (d Documents) Append(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held int64, data []byte,
) (Appended, error) {
	if err := domain.CheckUpdate(data); err != nil {
		return Appended{}, err
	}
	if err := d.authorizeWrite(ctx, actor, ref); err != nil {
		return Appended{}, err
	}
	if domain.IsEmptyUpdate(data) {
		return Appended{}, nil
	}
	if _, err := ReadCoverage(data); err != nil {
		return Appended{}, err
	}
	var out Appended
	err := d.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		head, err := d.Store.Head(ctx, ref)
		if err != nil {
			return err
		}
		if err := d.stands(ctx, head, held); err != nil {
			return err
		}
		if err := head.CheckAppend(); err != nil {
			return err
		}
		now := d.Clock.Now()
		if !head.Exists {
			// Generation 0: the gate is closed, or opened under a connection that was handed no row.
			if err := d.Store.Materialize(ctx, ref, 0, false, now); err != nil {
				return err
			}
		}
		seq, stored, err := d.Store.AppendHeld(ctx, ref, max(held, 0), data, actor.AccountID, now)
		if err != nil {
			return err
		}
		if !stored {
			return d.moved(ctx, ref)
		}
		head.Seq = seq
		out = Appended{Seq: seq, CompactionDue: head.CompactionDue(), Overdue: head.Overdue()}
		return nil
	})
	return out, err
}

// Seed stores a writer's state as the first of the generation that owes one, and answers its place.
// The second of two is refused (realtime.generation_moved): its client discards what it seeded.
func (d Documents) Seed(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held int64, state []byte,
) (int64, error) {
	if err := domain.CheckSeed(state); err != nil {
		return 0, err
	}
	if err := d.authorizeWrite(ctx, actor, ref); err != nil {
		return 0, err
	}
	if _, err := ReadCoverage(state); err != nil {
		return 0, err
	}
	var seq int64
	err := d.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var stored bool
		var err error
		if seq, stored, err = d.Store.Seed(ctx, ref, held, state, d.Clock.Now()); err != nil {
			return err
		}
		if !stored {
			return d.moved(ctx, ref)
		}
		return nil
	})
	return seq, err
}

// Compact stores a writer's snapshot of its generation up to an update, unless it lacks part of what
// the log held up to there (realtime.snapshot_incomplete). The updates it covers stay until the
// history's retention period has passed (DOCUMENT_HISTORY).
func (d Documents) Compact(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held, upTo int64, state []byte,
) error {
	if err := d.authorizeWrite(ctx, actor, ref); err != nil {
		return err
	}
	snapshot := domain.Snapshot{UpToSeq: upTo, State: state, At: d.Clock.Now()}
	return d.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		head, err := d.Store.Head(ctx, ref)
		if err != nil {
			return err
		}
		if head.Generation != held {
			return GenerationMoved(head)
		}
		if err := domain.CheckSnapshot(snapshot, head.Seq, head.Covered()); err != nil {
			return err
		}
		log, err := d.logUpTo(ctx, ref, head, upTo)
		if err != nil {
			return err
		}
		if err := CheckCovers(state, log); err != nil {
			return err
		}
		stored, err := d.Store.StoreSnapshotHeld(ctx, ref, held, snapshot)
		if err != nil || stored {
			return err
		}
		if head, err = d.Store.Head(ctx, ref); err != nil {
			return err
		}
		if head.Generation != held {
			return GenerationMoved(head)
		}
		return shared.ErrVersionConflict.WithDetail("realtime.snapshot_superseded")
	})
}

// Reset starts a new generation of a document whose owner's text another use case just replaced, in
// that use case's unit of work: it authorised the write and holds the owner's lock, and nothing is
// authorised here. An erasure leaves nothing of the generations before. Behind a closed gate a
// document has no generation to start; an erasure removes it whole.
func (d Documents) Reset(ctx context.Context, ref domain.Ref, cause domain.Cause) error {
	kept, err := d.KeepsGenerations(ctx)
	if err != nil {
		return err
	}
	if !kept {
		if cause == domain.CauseErasure {
			return d.Store.Erase(ctx, ref)
		}
		return nil
	}
	_, seeds := d.seeder(ref)
	generation, now := d.draw(), d.Clock.Now()
	base, reset, err := d.Store.Reset(ctx, ref, generation, seeds, cause, now)
	if err == nil && !reset {
		// The draw is the generation held; the next number is not.
		base, reset, err = d.Store.Reset(ctx, ref, generation%domain.MaxGeneration+1, seeds, cause, now)
	}
	if err != nil {
		return err
	}
	if !reset {
		return d.moved(ctx, ref)
	}
	if cause == domain.CauseErasure {
		return d.Store.EraseHistory(ctx, ref, base)
	}
	return nil
}

// Generation answers a document's head to another use case that holds a save to its generation, in
// that use case's unit of work.
func (d Documents) Generation(ctx context.Context, ref domain.Ref) (domain.Head, error) {
	return d.Store.Head(ctx, ref)
}

// SaveOf reads what a save of an owner's text says of its live document: `live_generation`, and
// `client_build`, which a first-party client alone names.
func SaveOf(in usecase.Input) domain.Save {
	save := domain.Save{FirstParty: in.String("client_build") != ""}
	if in.Present("live_generation") {
		generation := int64(in.Int("live_generation"))
		save.Generation = &generation
	}
	return save
}

// CheckSave refuses a save of an owner's text whose generation is not the document's
// (realtime.generation_moved): it would write back what a reset replaced.
func CheckSave(head domain.Head, save domain.Save) error {
	if head.AdmitsSave(save) {
		return nil
	}
	return GenerationMoved(head)
}

// moved is the refusal of a write whose generation ended while it was stored.
func (d Documents) moved(ctx context.Context, ref domain.Ref) error {
	head, err := d.Store.Head(ctx, ref)
	if err != nil {
		return err
	}
	return GenerationMoved(head)
}

// GenerationMoved is the refusal of a client whose document is not the store's, naming what started
// the one that stands.
func GenerationMoved(head domain.Head) error {
	return shared.ErrConflict.WithDetail("realtime.generation_moved").
		WithParams(map[string]string{"cause": string(head.Cause)})
}

// logUpTo reads what the generation's snapshot and the updates after it up to a place cover, a page
// at a time. A row the editors could not read - stored before updates were checked - holds nothing an
// editor applied, so it asks nothing of a snapshot.
func (d Documents) logUpTo(ctx context.Context, ref domain.Ref, head domain.Head, upTo int64) (Coverage, error) {
	var log Coverage
	if head.SnapshotSeq > head.BaseSeq {
		held, found, err := d.Store.Snapshot(ctx, ref, head.BaseSeq)
		if err != nil {
			return log, err
		}
		if c, err := ReadCoverage(held.State); found && err == nil {
			log.Add(c)
		}
	}
	for after := head.Covered(); after < upTo; {
		updates, err := d.Store.Since(ctx, ref, after, domain.MaxOpenUpdates)
		if err != nil {
			return log, err
		}
		for _, update := range updates {
			if update.Seq > upTo {
				return log, nil
			}
			if c, err := ReadCoverage(update.Data); err == nil {
				log.Add(c)
			}
			after = update.Seq
		}
		if len(updates) < domain.MaxOpenUpdates {
			return log, nil
		}
	}
	return log, nil
}

// Relayable answers whether an awareness message may be relayed: a reader's cursor and name go to
// the other readers of the document, bounded, never stored.
func (d Documents) Relayable(data []byte) error { return domain.CheckAwareness(data) }

func (d Documents) authorizeWrite(ctx context.Context, actor appshared.ActorContext, ref domain.Ref) error {
	place, err := d.locate(ctx, actor, ref)
	if err != nil {
		return err
	}
	if place.PresenceOnly {
		return shared.ErrForbidden.WithDetail("realtime.read_only")
	}
	if err := d.productOn(ctx, actor, place); err != nil {
		return err
	}
	return d.Authorizer.Authorize(ctx, actor, d.request(ref, place, place.Write, DocumentWriteAction, documentsWrite))
}

func (d Documents) mayWrite(ctx context.Context, actor appshared.ActorContext, ref domain.Ref, place Place) (bool, error) {
	if place.PresenceOnly || actor.RequireScope(documentsWrite) != nil {
		return false, nil
	}
	return d.Authorizer.Permits(ctx, actor, d.request(ref, place, place.Write, DocumentWriteAction, documentsWrite))
}

// productOn refuses a document whose product is off at its hub, as the module gate refuses the
// product's operations there (application §6): no catalogue operation carries a live document.
func (d Documents) productOn(ctx context.Context, actor appshared.ActorContext, place Place) error {
	if place.Product == "" {
		return nil
	}
	ref := module.OptionRef{Module: place.Product}
	if d.Modules == nil {
		return module.OptionRefusal(ref, module.OffCode)
	}
	return d.Modules.RequireOption(ctx, actor, place.HubID, "", ref)
}

// locate asks the document's kind where it sits. An unknown kind is not found: a client cannot
// tell a kind this build does not serve from a document that is not there.
func (d Documents) locate(ctx context.Context, actor appshared.ActorContext, ref domain.Ref) (Place, error) {
	locator, known := d.Kinds[ref.Kind]
	if !known {
		return Place{}, shared.ErrNotFound.WithDetail("realtime.document_not_found")
	}
	var place Place
	err := d.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		place, err = locator.Locate(ctx, actor, ref.ID)
		return err
	})
	return place, err
}

func (d Documents) request(
	ref domain.Ref, place Place, permission service.Permission, action audit.Action, scope string,
) access.Request {
	return access.Request{
		Permission: permission, Path: place.Path, Action: action, TokenScope: scope,
		TargetType: documentTarget, TargetID: ref.ID, On: place.On,
	}
}
