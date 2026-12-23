// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

var (
	tenant   = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a001")
	account  = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a002")
	document = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a003")
	now      = time.Date(2026, 10, 29, 12, 0, 0, 0, time.UTC)
)

type passthrough struct{}

func (passthrough) Within(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

func (passthrough) WithinReadOnly(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return now }

// memory is the store in memory: one document's head, its log and its snapshots, moved as the
// database's statements move them.
type memory struct {
	head      domain.Head
	updates   []domain.Update
	snapshots []domain.Snapshot
	compacted map[int64]bool
}

func (m *memory) put(data []byte, author shared.ID, at time.Time) int64 {
	m.head.Exists = true
	m.head.Seq++
	m.updates = append(m.updates, domain.Update{Seq: m.head.Seq, Data: data, AuthorID: author, At: at})
	return m.head.Seq
}

func (m *memory) holds(held int64) bool { return m.head.Exists && m.head.Generation == held }

func (m *memory) Head(context.Context, domain.Ref) (domain.Head, error) { return m.head, nil }

func (m *memory) Materialize(_ context.Context, _ domain.Ref, generation int64, owed bool, _ time.Time) error {
	if !m.head.Exists {
		m.head = domain.Head{Exists: true, Generation: generation, SeedOwed: owed}
	}
	return nil
}

func (m *memory) AppendHeld(
	_ context.Context, _ domain.Ref, held int64, data []byte, author shared.ID, at time.Time,
) (int64, bool, error) {
	if !m.holds(held) || m.head.SeedOwed {
		return 0, false, nil
	}
	return m.put(data, author, at), true, nil
}

func (m *memory) Seed(_ context.Context, _ domain.Ref, held int64, state []byte, at time.Time) (int64, bool, error) {
	if !m.holds(held) || !m.head.SeedOwed {
		return 0, false, nil
	}
	m.head.Seq++
	m.head.SnapshotSeq, m.head.SeedOwed = m.head.Seq, false
	m.snapshots = append(m.snapshots, domain.Snapshot{UpToSeq: m.head.Seq, State: state, At: at})
	return m.head.Seq, true, nil
}

func (m *memory) Reset(
	_ context.Context, _ domain.Ref, generation int64, owed bool, cause domain.Cause, _ time.Time,
) (int64, bool, error) {
	if m.holds(generation) {
		return 0, false, nil
	}
	m.head = domain.Head{
		Exists: true, Seq: m.head.Seq, SnapshotSeq: m.head.SnapshotSeq, BaseSeq: m.head.Seq,
		Generation: generation, SeedOwed: owed, Cause: cause,
	}
	return m.head.BaseSeq, true, nil
}

func (m *memory) EraseHistory(_ context.Context, _ domain.Ref, base int64) error {
	m.updates = slices.DeleteFunc(m.updates, func(u domain.Update) bool { return u.Seq <= base })
	m.snapshots = slices.DeleteFunc(m.snapshots, func(s domain.Snapshot) bool { return s.UpToSeq <= base })
	return nil
}

func (m *memory) Snapshot(_ context.Context, _ domain.Ref, base int64) (domain.Snapshot, bool, error) {
	if n := len(m.snapshots); n > 0 && m.snapshots[n-1].UpToSeq > base {
		return m.snapshots[n-1], true, nil
	}
	return domain.Snapshot{}, false, nil
}

func (m *memory) Since(_ context.Context, _ domain.Ref, after int64, limit int) ([]domain.Update, error) {
	var out []domain.Update
	for _, update := range m.updates {
		if update.Seq > after && len(out) < limit {
			out = append(out, update)
		}
	}
	return out, nil
}

func (m *memory) StoreSnapshotHeld(_ context.Context, _ domain.Ref, held int64, snapshot domain.Snapshot) (bool, error) {
	if !m.holds(held) || snapshot.UpToSeq <= max(m.head.SnapshotSeq, m.head.BaseSeq) || snapshot.UpToSeq > m.head.Seq {
		return false, nil
	}
	m.head.SnapshotSeq = snapshot.UpToSeq
	m.snapshots = append(m.snapshots, snapshot)
	if m.compacted == nil {
		m.compacted = map[int64]bool{}
	}
	for seq := int64(1); seq <= snapshot.UpToSeq; seq++ {
		m.compacted[seq] = true
	}
	return true, nil
}

func (m *memory) Erase(context.Context, domain.Ref) error {
	*m = memory{}
	return nil
}

// gate answers by permission: what the reader holds at the document's place.
type gate struct {
	held     map[service.Permission]bool
	refused  int
	asked    []service.Permission
	silently int
}

func (g *gate) Authorize(_ context.Context, _ appshared.ActorContext, request access.Request) error {
	g.asked = append(g.asked, request.Permission)
	if !g.held[request.Permission] {
		g.refused++
		return shared.ErrForbidden.WithDetail("authz.forbidden")
	}
	return nil
}

func (g *gate) Permits(_ context.Context, _ appshared.ActorContext, request access.Request) (bool, error) {
	g.silently++
	return g.held[request.Permission], nil
}

type pageLocator struct{ err error }

func (l pageLocator) Locate(context.Context, appshared.ActorContext, shared.ID) (Place, error) {
	if l.err != nil {
		return Place{}, l.err
	}
	return Place{
		Path: []identity.Scope{identity.TenantScope()},
		Read: service.PermissionRead, Write: service.PermissionWriteItems,
	}, nil
}

func documents(held ...service.Permission) (Documents, *memory, *gate) {
	store := &memory{}
	g := &gate{held: map[service.Permission]bool{}}
	for _, p := range held {
		g.held[p] = true
	}
	return Documents{
		Store: store, Kinds: map[domain.Kind]Locator{"page": pageLocator{}},
		Authorizer: g, UnitOfWork: passthrough{}, Clock: fixedClock{},
	}, store, g
}

func reader() appshared.ActorContext {
	return appshared.ActorContext{TenantID: tenant, AccountID: account, Kind: shared.ActorUser,
		Scopes: []string{"items:read", "items:write"}}
}

var page = domain.Ref{Kind: "page", ID: document}

func TestAWriterAppendsInOrderAndAReaderOpensFromTheSnapshot(t *testing.T) {
	docs, store, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	for i := range 4 {
		appended, err := docs.Append(t.Context(), reader(), page, 0, edit(i))
		if err != nil {
			t.Fatal(err)
		}
		if appended.Seq != int64(i+1) {
			t.Fatalf("update %d landed at %d", i+1, appended.Seq)
		}
	}
	if err := docs.Compact(t.Context(), reader(), page, 0, 3, state(3)); err != nil {
		t.Fatal(err)
	}

	opened, err := docs.Open(t.Context(), reader(), page, domain.StatedNone())
	if err != nil {
		t.Fatal(err)
	}
	if opened.Snapshot == nil || opened.Snapshot.UpToSeq != 3 {
		t.Fatalf("opened from %+v, want the snapshot at 3", opened.Snapshot)
	}
	if len(opened.Updates) != 1 || opened.Updates[0].Seq != 4 {
		t.Errorf("opened with updates %+v, want only the one after the snapshot", opened.Updates)
	}
	if !opened.Writable || opened.Head.Seq != 4 {
		t.Errorf("opened %+v, want writable at head 4", opened)
	}
	if !store.compacted[3] || store.compacted[4] {
		t.Errorf("compacted %v, want the snapshot's updates and no later one", store.compacted)
	}
	if len(store.updates) != 4 {
		t.Errorf("the snapshot removed history: %d updates left, want 4 until retention", len(store.updates))
	}
}

// UC-DOC-02 check 1: a reader of the document's place opens it and writes nothing.
func TestAReaderMayOpenButNotWrite(t *testing.T) {
	docs, store, g := documents(service.PermissionRead)

	opened, err := docs.Open(t.Context(), reader(), page, domain.StatedNone())
	if err != nil {
		t.Fatal(err)
	}
	if opened.Writable {
		t.Error("a reader was offered writing")
	}
	_, err = docs.Append(t.Context(), reader(), page, 0, edit(0))
	if !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a reader's update answered %v, want forbidden", err)
	}
	if err := docs.Compact(t.Context(), reader(), page, 0, 1, state(1)); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a reader's snapshot answered %v, want forbidden", err)
	}
	if len(store.updates) != 0 || g.refused != 2 {
		t.Errorf("%d updates stored and %d refusals recorded, want none and two", len(store.updates), g.refused)
	}
}

// UC-DOC-02 check 1: somebody who may not read the place is refused, and the refusal recorded.
func TestSomebodyWithoutReadIsRefusedAndRecorded(t *testing.T) {
	docs, _, g := documents()

	if _, err := docs.Open(t.Context(), reader(), page, domain.StatedNone()); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("open answered %v, want forbidden", err)
	}
	if g.refused != 1 {
		t.Errorf("%d refusals recorded, want one", g.refused)
	}
}

func TestAccessEndedWhileConnectedEndsTheCatchUp(t *testing.T) {
	docs, _, g := documents(service.PermissionRead, service.PermissionWriteItems)
	if _, err := docs.Append(t.Context(), reader(), page, 0, edit(0)); err != nil {
		t.Fatal(err)
	}
	caught, err := docs.Since(t.Context(), reader(), page, 0, 0)
	if err != nil || len(caught.Updates) != 1 {
		t.Fatalf("catching up answered %+v, %v", caught, err)
	}

	delete(g.held, service.PermissionRead)
	if _, err := docs.Since(t.Context(), reader(), page, 0, 0); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("catching up after access ended answered %v, want forbidden", err)
	}
}

func TestAnUnknownKindIsNotFound(t *testing.T) {
	docs, _, _ := documents(service.PermissionRead)
	_, err := docs.Open(t.Context(), reader(), domain.Ref{Kind: "whiteboard", ID: document}, domain.StatedNone())
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("an unregistered kind answered %v, want not found", err)
	}
}

func TestASnapshotPastTheHeadOrBehindTheLastIsRefused(t *testing.T) {
	docs, _, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	for range 3 {
		if _, err := docs.Append(t.Context(), reader(), page, 0, edit(0)); err != nil {
			t.Fatal(err)
		}
	}
	if err := docs.Compact(t.Context(), reader(), page, 0, 4, state(4)); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("a snapshot past the head answered %v", err)
	}
	if err := docs.Compact(t.Context(), reader(), page, 0, 2, state(2)); err != nil {
		t.Fatal(err)
	}
	if err := docs.Compact(t.Context(), reader(), page, 0, 2, state(2)); !errors.Is(err, shared.ErrVersionConflict) {
		t.Errorf("a second snapshot at the same place answered %v, want a conflict", err)
	}
}

func TestAnOversizedUpdateIsRefusedBeforeAnythingIsAsked(t *testing.T) {
	docs, _, g := documents(service.PermissionRead, service.PermissionWriteItems)
	_, err := docs.Append(t.Context(), reader(), page, 0, make([]byte, domain.MaxUpdateBytes+1))
	if !errors.Is(err, shared.ErrValidation) || len(g.asked) != 0 {
		t.Errorf("an oversized update answered %v after %d questions", err, len(g.asked))
	}
}

func TestTheWriterIsToldWhenCompactionIsDue(t *testing.T) {
	docs, _, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	var last Appended
	for range domain.CompactAfter {
		var err error
		if last, err = docs.Append(t.Context(), reader(), page, 0, edit(0)); err != nil {
			t.Fatal(err)
		}
	}
	if !last.CompactionDue {
		t.Error("the writer was not asked for a snapshot after the bound")
	}
}

// presenceLocator places an entry's presence: read as the entry, never written.
type presenceLocator struct{ on access.ItemSubject }

func (l presenceLocator) Locate(context.Context, appshared.ActorContext, shared.ID) (Place, error) {
	return Place{
		Path: []identity.Scope{identity.TenantScope()}, Read: service.PermissionRead,
		PresenceOnly: true, On: l.on,
	}, nil
}

// recordingGate keeps the requests it was asked, to see what they name.
type recordingGate struct {
	gate
	requests []access.Request
}

func (g *recordingGate) Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error {
	g.requests = append(g.requests, request)
	return g.gate.Authorize(ctx, actor, request)
}

func TestAPresenceOnlyDocumentIsOpenedButNeverWritten(t *testing.T) {
	entry := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a004")
	subject := access.ItemSubject{Does: service.ItemRead, ID: entry}
	store := &memory{}
	g := &recordingGate{gate: gate{held: map[service.Permission]bool{
		service.PermissionRead: true, service.PermissionWriteItems: true,
	}}}
	docs := Documents{
		Store: store, Kinds: map[domain.Kind]Locator{"entry": presenceLocator{on: subject}},
		Authorizer: g, UnitOfWork: passthrough{}, Clock: fixedClock{},
	}
	ref := domain.Ref{Kind: "entry", ID: entry}

	opened, err := docs.Open(t.Context(), reader(), ref, domain.StatedNone())
	if err != nil {
		t.Fatal(err)
	}
	if opened.Writable {
		t.Error("a presence-only document was offered for writing")
	}
	if len(g.requests) != 1 || g.requests[0].On != subject {
		t.Errorf("the opening asked %+v, want one request naming the entry", g.requests)
	}
	if _, err := docs.Append(t.Context(), reader(), ref, 0, edit(0)); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("an update to a presence-only document answered %v, want forbidden", err)
	}
	if err := docs.Compact(t.Context(), reader(), ref, 0, 1, state(1)); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a snapshot of a presence-only document answered %v, want forbidden", err)
	}
	if len(store.updates) != 0 || len(store.snapshots) != 0 {
		t.Errorf("stored %d updates and %d snapshots, want none", len(store.updates), len(store.snapshots))
	}
}

// A log nobody compacts is reported overdue past BacklogAlarm and refuses updates at
// MaxUncompacted, storing nothing; the writer's snapshot lifts the refusal.
func TestALogNobodyCompactsRefusesUpdatesUntilASnapshot(t *testing.T) {
	docs, store, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	for seq := 1; seq <= domain.MaxUncompacted; seq++ {
		store.put(edit(seq-1), account, now)
	}
	_, err := docs.Append(t.Context(), reader(), page, 0, edit(0))
	if !errors.Is(err, shared.ErrConflict) || len(store.updates) != domain.MaxUncompacted {
		t.Fatalf("appended past the ceiling: %v, %d updates", err, len(store.updates))
	}
	if err := docs.Compact(t.Context(), reader(), page, 0, domain.MaxUncompacted, state(domain.MaxUncompacted)); err != nil {
		t.Fatal(err)
	}
	appended, err := docs.Append(t.Context(), reader(), page, 0, edit(0))
	if err != nil || appended.Seq != domain.MaxUncompacted+1 || appended.CompactionDue || appended.Overdue {
		t.Fatalf("after the snapshot: %+v %v", appended, err)
	}

	docs, store, _ = documents(service.PermissionRead, service.PermissionWriteItems)
	for seq := 1; seq < domain.BacklogAlarm; seq++ {
		store.put(edit(seq-1), account, now)
	}
	if appended, err := docs.Append(t.Context(), reader(), page, 0, edit(0)); err != nil || !appended.Overdue || !appended.CompactionDue {
		t.Fatalf("past the alarm: %+v %v", appended, err)
	}
}

// edit is one editor's update: a character of writer 5 at a clock, in the editors' encoding.
func edit(clock int) []byte {
	out := []byte{1, 1, 5}
	out = binary.AppendUvarint(out, uint64(clock))
	return append(out, 4, 1, 4, 't', 'e', 'x', 't', 1, 'a', 0)
}

// state is a writer's whole state holding the first n of those characters.
func state(n int) []byte {
	if n == 0 {
		return []byte{0, 0}
	}
	out := binary.AppendUvarint([]byte{1, 1, 5, 0, 4, 1, 4, 't', 'e', 'x', 't'}, uint64(n))
	return append(append(out, bytes.Repeat([]byte{'a'}, n)...), 0)
}

func TestASnapshotThatLacksPartOfTheLogIsNotStored(t *testing.T) {
	docs, store, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	for i := range 4 {
		if _, err := docs.Append(t.Context(), reader(), page, 0, edit(i)); err != nil {
			t.Fatal(err)
		}
	}
	err := docs.Compact(t.Context(), reader(), page, 0, 3, state(2))
	if !errors.Is(err, shared.ErrValidation) || len(store.snapshots) != 0 {
		t.Fatalf("a snapshot without the third update: %v, stored %v", err, store.snapshots)
	}
	// More than the log up to its place is a writer's words not yet sent.
	if err := docs.Compact(t.Context(), reader(), page, 0, 3, state(4)); err != nil {
		t.Fatal(err)
	}
	// The next one is held to the stored snapshot too, not only to the updates after it.
	if _, err := docs.Append(t.Context(), reader(), page, 0, edit(4)); err != nil {
		t.Fatal(err)
	}
	if err := docs.Compact(t.Context(), reader(), page, 0, 5, edit(4)); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("a snapshot of only the last update: %v", err)
	}
}

func TestAnUpdateTheEditorsCouldNotReadIsNotStored(t *testing.T) {
	docs, store, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	if _, err := docs.Append(t.Context(), reader(), page, 0, []byte("not an update")); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("appended garbage: %v", err)
	}
	if len(store.updates) != 0 {
		t.Fatalf("%d updates stored", len(store.updates))
	}
	// A row stored before updates were read holds nothing an editor applied.
	store.put([]byte{1}, account, now)
	if err := docs.Compact(t.Context(), reader(), page, 0, 1, state(0)); err != nil {
		t.Fatalf("an unreadable row asked something of the snapshot: %v", err)
	}
}

// boardLocator places a whiteboard's live document at its hub, as the Whiteboards product's.
type boardLocator struct{ hub shared.ID }

func (l boardLocator) Locate(context.Context, appshared.ActorContext, shared.ID) (Place, error) {
	return Place{
		Path: []identity.Scope{identity.TenantScope()}, Product: module.Whiteboard, HubID: l.hub,
		Read: service.PermissionRead, Write: service.PermissionWriteItems,
	}, nil
}

// switchedOff answers every product off and records the hub it was asked at.
type switchedOff struct{ asked []shared.ID }

func (s *switchedOff) RequireOption(_ context.Context, _ appshared.ActorContext, hubID, _ shared.ID, ref module.OptionRef) error {
	s.asked = append(s.asked, hubID)
	return module.Set{}.Require(ref.Module)
}

// Application §6: a whiteboard's live document is opened and written only where Whiteboards is on
// at the board's hub; a note's document is the base and asks no product.
func TestAWhiteboardsLiveDocumentIsRefusedWhereWhiteboardsIsOff(t *testing.T) {
	board := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a005")
	docs, store, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	off := &switchedOff{}
	docs.Modules = off
	docs.Kinds["whiteboard"] = boardLocator{hub: board}
	ref := domain.Ref{Kind: "whiteboard", ID: document}

	var refusal *shared.Error
	if _, err := docs.Open(t.Context(), reader(), ref, domain.StatedNone()); !errors.As(err, &refusal) || refusal.DetailCode != module.OffCode {
		t.Fatalf("opening a board with Whiteboards off answered %v, want module.off", err)
	}
	if refusal.Params["module"] != string(module.Whiteboard) {
		t.Errorf("the refusal names %v, want WHITEBOARD", refusal.Params)
	}
	if _, err := docs.Append(t.Context(), reader(), ref, 0, edit(0)); !errors.As(err, &refusal) || refusal.DetailCode != module.OffCode {
		t.Fatalf("an update to a board with Whiteboards off answered %v, want module.off", err)
	}
	if len(store.updates) != 0 {
		t.Fatalf("a refused update was stored: %d", len(store.updates))
	}
	for _, at := range off.asked {
		if at != board {
			t.Fatalf("Whiteboards was asked at %v, want the board's hub", off.asked)
		}
	}

	if _, err := docs.Open(t.Context(), reader(), page, domain.StatedNone()); err != nil {
		t.Fatalf("a note's document with every product off: %v", err)
	}
	if _, err := docs.Append(t.Context(), reader(), page, 0, edit(0)); err != nil {
		t.Fatalf("an update to a note's document with every product off: %v", err)
	}
	if len(off.asked) != 2 {
		t.Errorf("a product was asked %d times, want once for each act on the board", len(off.asked))
	}

	docs.Modules = nil
	if _, err := docs.Open(t.Context(), reader(), ref, domain.StatedNone()); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a board with nobody to ask answered %v, want refused", err)
	}
}

// switchable answers a product on until off is set, as a hub whose Whiteboards goes off while a
// board is open.
type switchable struct{ off bool }

func (s *switchable) RequireOption(_ context.Context, _ appshared.ActorContext, _, _ shared.ID, ref module.OptionRef) error {
	if s.off {
		return module.Set{}.Require(ref.Module)
	}
	return nil
}

// Application §6: an open board stops receiving updates once Whiteboards goes off at its hub; the
// next catch-up is refused module.off, as an opening is.
func TestAnOpenBoardStopsOnceWhiteboardsGoesOff(t *testing.T) {
	docs, _, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	products := &switchable{}
	docs.Modules = products
	docs.Kinds["whiteboard"] = boardLocator{hub: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a005")}
	ref := domain.Ref{Kind: "whiteboard", ID: document}
	if _, err := docs.Open(t.Context(), reader(), ref, domain.StatedNone()); err != nil {
		t.Fatal(err)
	}
	if _, err := docs.Append(t.Context(), reader(), ref, 0, edit(0)); err != nil {
		t.Fatal(err)
	}
	if caught, err := docs.Since(t.Context(), reader(), ref, 0, 0); err != nil || len(caught.Updates) != 1 {
		t.Fatalf("with Whiteboards on the catch-up answered %+v (%v), want 1 update", caught, err)
	}

	products.off = true
	var refusal *shared.Error
	caught, err := docs.Since(t.Context(), reader(), ref, 0, 0)
	if !errors.As(err, &refusal) || refusal.DetailCode != module.OffCode || refusal.Params["module"] != string(module.Whiteboard) {
		t.Fatalf("with Whiteboards off the catch-up answered %v, want module.off for WHITEBOARD", err)
	}
	if len(caught.Updates) != 0 {
		t.Errorf("a refused catch-up handed out %d updates", len(caught.Updates))
	}
}

// reached is the release gate, open or closed.
type reached bool

func (r reached) Reached(_ context.Context, migration int64) (bool, error) {
	return bool(r) && migration == 489, nil
}

// draws answers one number after another, the last one for ever.
type draws struct {
	next  []int
	drawn int
}

func (d *draws) IntN(int) int {
	n := d.next[min(d.drawn, len(d.next)-1)]
	d.drawn++
	return n
}

// seedingLocator is a kind whose documents start from a text.
type seedingLocator struct {
	pageLocator
	text  *string
	asked *int
}

func (l seedingLocator) SeedText(context.Context, appshared.ActorContext, shared.ID) (string, error) {
	*l.asked++
	return *l.text, nil
}

type generations struct {
	Documents
	store *memory
	gate  *gate
	text  string
	asked int
}

// kept is a service that keeps generations: a page starts from a text, a board from nothing. The
// first generation drawn is 7, the next 9.
func kept(held ...service.Permission) *generations {
	docs, store, g := documents(held...)
	out := &generations{Documents: docs, store: store, gate: g, text: "# The page"}
	out.Kinds = map[domain.Kind]Locator{"page": seedingLocator{text: &out.text, asked: &out.asked}, "whiteboard": pageLocator{}}
	out.Random, out.Floor, out.GateMigration = &draws{next: []int{6, 8}}, reached(true), 489
	return out
}

func writer(t *testing.T) *generations {
	t.Helper()
	return kept(service.PermissionRead, service.PermissionWriteItems)
}

func (g *generations) open(t *testing.T, ref domain.Ref, stated domain.Stated) Opened {
	t.Helper()
	opened, err := g.Open(t.Context(), reader(), ref, stated)
	if err != nil {
		t.Fatalf("opening: %v", err)
	}
	return opened
}

func (g *generations) seed(t *testing.T, held int64) {
	t.Helper()
	if _, err := g.Seed(t.Context(), reader(), page, held, state(1)); err != nil {
		t.Fatalf("seeding: %v", err)
	}
}

func (g *generations) reset(t *testing.T, cause domain.Cause) {
	t.Helper()
	if err := g.Reset(t.Context(), page, cause); err != nil {
		t.Fatalf("resetting: %v", err)
	}
}

// moved reports the refusal of a write under another generation, and its cause.
func moved(err error) (string, bool) {
	var coded *shared.Error
	if !errors.Is(err, shared.ErrConflict) || !errors.As(err, &coded) || coded.DetailCode != "realtime.generation_moved" {
		return "", false
	}
	return coded.Params["cause"], true
}

var board = domain.Ref{Kind: "whiteboard", ID: document}

// A writer's first opening draws the document's generation, and a page's owes the seed made from
// its text; a board owes none and is written at once.
func TestAFirstOpeningStartsAGeneration(t *testing.T) {
	g := writer(t)
	opened := g.open(t, page, domain.StatedNone())
	if !opened.Generations || opened.Moved || !opened.Writable || opened.Head.Generation != 7 ||
		!opened.SeedOwed || opened.SeedText != "# The page" {
		t.Errorf("a page opened as %+v", opened)
	}
	g.seed(t, 7)
	opened = g.open(t, page, domain.StatedKnown(7))
	if opened.Moved || opened.SeedOwed || opened.SeedText != "" || opened.Head.Generation != 7 ||
		opened.Snapshot == nil || opened.Snapshot.UpToSeq != 1 || g.asked != 1 {
		t.Errorf("a seeded page opened as %+v, its text asked %d times", opened, g.asked)
	}

	b := writer(t)
	opened = b.open(t, board, domain.StatedNone())
	if opened.SeedOwed || opened.Head.Generation != 7 || !opened.Writable {
		t.Errorf("a board opened as %+v", opened)
	}
	if appended, err := b.Append(t.Context(), reader(), board, 7, edit(0)); err != nil || appended.Seq != 1 {
		t.Errorf("a board's first update answered %+v, %v", appended, err)
	}
}

// A reader draws nothing, is asked for no seed and is not handed the text of one.
func TestAReadersOpeningStartsNothing(t *testing.T) {
	g := kept(service.PermissionRead)
	opened := g.open(t, page, domain.StatedNone())
	if opened.Writable || opened.SeedOwed || opened.Head.Exists || g.store.head.Exists || !opened.Generations {
		t.Errorf("a reader's opening answered %+v and left %+v", opened, g.store.head)
	}
	g.store.head = domain.Head{Exists: true, Generation: 7, SeedOwed: true}
	if opened = g.open(t, page, domain.StatedNone()); opened.SeedOwed || opened.SeedText != "" || opened.Moved {
		t.Errorf("a reader of an owed page was answered %+v", opened)
	}
	if g.asked != 0 {
		t.Errorf("the text was read %d times for a reader", g.asked)
	}
}

// seededMeanwhile is a store another writer seeds between an opening's reading the head and its
// reading the rows.
type seededMeanwhile struct {
	*memory
	done bool
}

func (s *seededMeanwhile) Snapshot(ctx context.Context, ref domain.Ref, base int64) (domain.Snapshot, bool, error) {
	if !s.done {
		s.done = true
		if _, _, err := s.Seed(ctx, ref, s.head.Generation, state(1), now); err != nil {
			return domain.Snapshot{}, false, err
		}
	}
	return s.memory.Snapshot(ctx, ref, base)
}

// A page seeded while a second writer's opening is read is handed out as seeded: with its seed, and
// without the request to make one.
func TestAnOpeningOvertakenByASeedAsksForNone(t *testing.T) {
	g := writer(t)
	g.store.head = domain.Head{Exists: true, Generation: 7, SeedOwed: true}
	g.Store = &seededMeanwhile{memory: g.store}
	opened := g.open(t, page, domain.StatedNone())
	if opened.SeedOwed || opened.SeedText != "" || opened.Head.SeedOwed || opened.Snapshot == nil || opened.Snapshot.UpToSeq != 1 {
		t.Errorf("the page opened as %+v, want the seed and no request for one", opened)
	}
}

// After a reset an opening hands out nothing of the generation before, and a client that still
// holds it is handed nothing at all.
func TestAnOpeningAfterAResetStartsFromItsBase(t *testing.T) {
	g := writer(t)
	g.open(t, page, domain.StatedNone())
	g.seed(t, 7)
	for i := range 3 {
		if _, err := g.Append(t.Context(), reader(), page, 7, edit(i)); err != nil {
			t.Fatal(err)
		}
	}
	g.text = "# Restored"
	g.reset(t, domain.CauseRestore)

	opened := g.open(t, page, domain.StatedKnown(7))
	if !opened.Moved || opened.Head.Cause != domain.CauseRestore || opened.Head.Generation != 9 ||
		opened.Snapshot != nil || len(opened.Updates) != 0 || opened.SeedText != "" {
		t.Errorf("a client of the generation before was answered %+v", opened)
	}
	opened = g.open(t, page, domain.StatedNone())
	if opened.Moved || !opened.SeedOwed || opened.SeedText != "# Restored" || opened.Snapshot != nil || len(opened.Updates) != 0 {
		t.Errorf("a fresh opening after the reset was answered %+v", opened)
	}
	caught, err := g.Since(t.Context(), reader(), page, opened.Head.Generation, 0)
	if err != nil || caught.Head.Generation != 9 || len(caught.Updates) != 0 {
		t.Errorf("a catch-up from the start answered %+v, %v", caught, err)
	}
}

// Words a device kept before generations were told start a page nobody wrote, and only one whose
// text is blank: over a text they are another generation's.
func TestWordsKeptWithoutAGenerationStartABlankPageAlone(t *testing.T) {
	g := writer(t)
	g.text = " \n"
	if opened := g.open(t, page, domain.StatedLegacy()); opened.Moved || !opened.SeedOwed {
		t.Errorf("legacy words on a blank page were answered %+v", opened)
	}
	g = writer(t)
	if opened := g.open(t, page, domain.StatedLegacy()); !opened.Moved || opened.SeedText != "" {
		t.Errorf("legacy words over a page's text were answered %+v", opened)
	}
}

// A client of an earlier release says nothing: it reads every document and writes those of
// generation 0, and it starts none.
func TestAnUnannouncedClientWritesGenerationZeroAlone(t *testing.T) {
	g := writer(t)
	if opened := g.open(t, page, domain.Stated{}); opened.Writable || opened.Moved || g.store.head.Exists {
		t.Errorf("a page without a document opened as %+v for an older client", opened)
	}
	g.store.head = domain.Head{Exists: true, Seq: 2}
	if opened := g.open(t, page, domain.Stated{}); !opened.Writable || opened.Moved {
		t.Errorf("a document of generation 0 opened as %+v for an older client", opened)
	}
	g.store.head = domain.Head{Exists: true, Seq: 1, SnapshotSeq: 1, Generation: 7}
	g.store.snapshots = []domain.Snapshot{{UpToSeq: 1, State: state(1)}}
	if opened := g.open(t, page, domain.Stated{}); opened.Writable || opened.Moved || opened.Snapshot == nil || opened.SeedOwed {
		t.Errorf("a document of a drawn generation opened as %+v for an older client; want it read-only", opened)
	}
}

// Nothing written under a generation that ended is stored: no update, no seed, no snapshot. The
// refusal names what started the one that stands.
func TestNothingOfAnEndedGenerationIsStored(t *testing.T) {
	g := writer(t)
	g.open(t, page, domain.StatedNone())
	g.seed(t, 7)
	if _, err := g.Append(t.Context(), reader(), page, 7, edit(0)); err != nil {
		t.Fatal(err)
	}
	g.reset(t, domain.CauseDiscard)
	before := g.store.head

	_, appendErr := g.Append(t.Context(), reader(), page, 7, edit(1))
	_, seedErr := g.Seed(t.Context(), reader(), page, 7, state(1))
	for name, err := range map[string]error{
		"an update": appendErr, "a seed": seedErr,
		"a snapshot": g.Compact(t.Context(), reader(), page, 7, 2, state(1)),
	} {
		if cause, ok := moved(err); !ok || cause != "discard" {
			t.Errorf("%s of the generation before answered %v", name, err)
		}
	}
	if _, err := g.Append(t.Context(), reader(), page, 9, edit(1)); err == nil {
		t.Error("an update was stored before the generation's seed")
	}
	if g.store.head != before || len(g.store.updates) != 1 {
		t.Errorf("the document moved from %+v to %+v with %d updates", before, g.store.head, len(g.store.updates))
	}
}

// Of two seeds of one generation the first is stored, as a snapshot and no update.
func TestAGenerationIsSeededOnce(t *testing.T) {
	g := writer(t)
	g.open(t, page, domain.StatedNone())
	seq, err := g.Seed(t.Context(), reader(), page, 7, []byte{0, 0})
	if err != nil || seq != 1 {
		t.Fatalf("an empty page's seed answered %d, %v", seq, err)
	}
	if _, err := g.Seed(t.Context(), reader(), page, 7, state(1)); err == nil {
		t.Error("a second seed was stored")
	} else if _, ok := moved(err); !ok {
		t.Errorf("a second seed answered %v", err)
	}
	if len(g.store.snapshots) != 1 || len(g.store.updates) != 0 {
		t.Errorf("stored %d snapshots and %d updates", len(g.store.snapshots), len(g.store.updates))
	}
	for name, sent := range map[string][]byte{"nothing": nil, "garbage": []byte("not a state")} {
		if _, err := g.Seed(t.Context(), reader(), page, 7, sent); !errors.Is(err, shared.ErrValidation) {
			t.Errorf("%s as a seed answered %v", name, err)
		}
	}
	r := kept(service.PermissionRead)
	r.store.head = domain.Head{Exists: true, Generation: 7, SeedOwed: true}
	if _, err := r.Seed(t.Context(), reader(), page, 7, state(1)); !errors.Is(err, shared.ErrForbidden) || !r.store.head.SeedOwed {
		t.Errorf("a reader's seed answered %v", err)
	}
}

// An update of nothing is answered as stored and takes no place, whoever may write.
func TestAnUpdateOfNothingIsNotStored(t *testing.T) {
	docs, store, g := documents(service.PermissionRead, service.PermissionWriteItems)
	if appended, err := docs.Append(t.Context(), reader(), page, 0, []byte{0, 0}); err != nil || appended != (Appended{}) || store.head.Exists {
		t.Errorf("an update of nothing answered %+v, %v and left %+v", appended, err, store.head)
	}
	delete(g.held, service.PermissionWriteItems)
	if _, err := docs.Append(t.Context(), reader(), page, 0, []byte{0, 0}); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a reader's update of nothing answered %v", err)
	}
}

// A connection opened before the gate goes on writing a document that has no generation, with a
// row and without one; a drawn generation refuses it.
func TestTheGateOpeningUnderAConnectionLosesNothing(t *testing.T) {
	docs, store, _ := documents(service.PermissionRead, service.PermissionWriteItems)
	if opened, err := docs.Open(t.Context(), reader(), page, domain.StatedNone()); err != nil || opened.Generations || store.head.Exists {
		t.Fatalf("before the gate the page opened as %+v, %v", opened, err)
	}
	g := writer(t)
	for want := int64(1); want <= 2; want++ {
		held := domain.Unwritten
		if want > 1 {
			held = 0
		}
		if appended, err := g.Append(t.Context(), reader(), page, held, edit(int(want-1))); err != nil || appended.Seq != want {
			t.Errorf("an update after the gate opened answered %+v, %v; want place %d", appended, err, want)
		}
	}
	if err := g.Compact(t.Context(), reader(), page, 0, 2, state(2)); err != nil {
		t.Errorf("a snapshot after the gate opened answered %v", err)
	}
	g.reset(t, domain.CauseImport)
	if cause, ok := moved(second(g.Append(t.Context(), reader(), page, 0, edit(2)))); !ok || cause != "import" {
		t.Error("an update of generation 0 entered a drawn one")
	}
}

// A catch-up is of the generation the connection holds or of none. Below the base it goes on from
// the base, however long the log before; at the base it starts from the generation's snapshot.
func TestACatchUpIsOfTheGenerationHeld(t *testing.T) {
	g := writer(t)
	g.store.head = domain.Head{Exists: true, Generation: 7, Seq: 2101, BaseSeq: 2100, Cause: domain.CauseImport}
	for seq := range int64(2101) {
		g.store.updates = append(g.store.updates, domain.Update{Seq: seq + 1, Data: edit(0)})
	}
	since := func(held, after int64) (Caught, error) { return g.Since(t.Context(), reader(), page, held, after) }
	for _, after := range []int64{0, 2100} {
		if caught, err := since(7, after); err != nil || caught.Snapshot != nil || len(caught.Updates) != 1 || caught.Updates[0].Seq != 2101 {
			t.Errorf("after %d: %d updates, %v; want the generation's one", after, len(caught.Updates), err)
		}
	}
	g.store.snapshots = []domain.Snapshot{{UpToSeq: 2101, State: state(1)}}
	g.store.head.SnapshotSeq = 2101
	if caught, err := since(7, 2100); err != nil || caught.Snapshot == nil || len(caught.Updates) != 0 {
		t.Errorf("at the base: %+v, %v; want the snapshot alone", caught, err)
	}
	if caught, err := since(7, 2101); err != nil || caught.Snapshot != nil || len(caught.Updates) != 0 {
		t.Errorf("past the snapshot: %+v, %v; want nothing", caught, err)
	}
	for _, held := range []int64{0, 9, domain.Unwritten} {
		if caught, err := since(held, 0); len(caught.Updates) != 0 || caught.Snapshot != nil {
			t.Errorf("held %d was handed %+v", held, caught)
		} else if cause, ok := moved(err); !ok || cause != "import" {
			t.Errorf("held %d was answered %v", held, err)
		}
	}
	g.store.head.Cause = ""
	if caught, err := since(domain.Unwritten, 0); err != nil || caught.Head.Generation != 7 || caught.Snapshot == nil {
		t.Errorf("a document's first generation reached a waiting reader as %+v, %v", caught, err)
	}
}

// A row that is gone ends whoever was handed it, once generations are kept: nothing is written into
// a new one, and the cause is the replace that removed it. Before, a writer writes on.
func TestARowGoneRefusesWhoeverWasHandedIt(t *testing.T) {
	g := writer(t)
	for _, held := range []int64{0, 7} {
		_, appended := g.Append(t.Context(), reader(), page, held, edit(0))
		_, caught := g.Since(t.Context(), reader(), page, held, 0)
		for name, err := range map[string]error{"an update": appended, "a catch-up": caught} {
			if cause, ok := moved(err); !ok || cause != "import" {
				t.Errorf("%s of generation %d was answered %v", name, held, err)
			}
		}
	}
	if g.store.head.Exists {
		t.Error("an update started a document whose row was gone")
	}
	g.Floor = reached(false)
	if _, err := g.Since(t.Context(), reader(), page, 0, 0); err != nil {
		t.Errorf("a catch-up while none are kept was answered %v", err)
	}
	if appended, err := g.Append(t.Context(), reader(), page, 0, edit(0)); err != nil || appended.Seq != 1 {
		t.Errorf("an update while none are kept was answered %+v, %v", appended, err)
	}
}

func second[A any](_ A, err error) error { return err }

// While the gate is closed an opening says nothing of generations and reads nothing of what the
// client states, and a reset starts none; an erasure removes the document, as before.
func TestAClosedGateKeepsNoGenerations(t *testing.T) {
	g := writer(t)
	g.Floor = reached(false)
	if _, err := g.Append(t.Context(), reader(), page, 0, edit(0)); err != nil {
		t.Fatal(err)
	}
	for _, stated := range []domain.Stated{{}, domain.StatedNone(), domain.StatedKnown(7), domain.StatedLegacy()} {
		if opened := g.open(t, page, stated); opened.Generations || opened.Moved || opened.SeedOwed || !opened.Writable || len(opened.Updates) != 1 {
			t.Errorf("%+v opened as %+v", stated, opened)
		}
	}
	before := g.store.head
	g.reset(t, domain.CauseRestore)
	if g.store.head != before {
		t.Errorf("a reset behind the gate left %+v", g.store.head)
	}
	g.reset(t, domain.CauseErasure)
	if g.store.head.Exists || len(g.store.updates) != 0 {
		t.Errorf("an erasure behind the gate left %+v", g.store.head)
	}
	g.Floor, g.GateMigration = nil, 0
	if opened := g.open(t, page, domain.StatedNone()); opened.Generations {
		t.Error("a service without a gate keeps generations")
	}
}

// A reset draws anew when it drew the generation held, creates the head of a document that has
// none, and an erasure removes what stood before it.
func TestAResetStartsAGeneration(t *testing.T) {
	g := writer(t)
	g.open(t, page, domain.StatedNone())
	g.seed(t, 7)
	if _, err := g.Append(t.Context(), reader(), page, 7, edit(0)); err != nil {
		t.Fatal(err)
	}
	g.Random = &draws{next: []int{6}}
	g.reset(t, domain.CauseRestore)
	want := domain.Head{Exists: true, Seq: 2, SnapshotSeq: 1, BaseSeq: 2, SeedOwed: true, Cause: domain.CauseRestore}
	if got := g.store.head; got.Generation == 7 || got.Generation == 0 {
		t.Errorf("the reset kept generation %d", got.Generation)
	} else if want.Generation = got.Generation; got != want {
		t.Errorf("the reset left %+v, want %+v", got, want)
	}
	if len(g.store.updates) != 1 || len(g.store.snapshots) != 1 {
		t.Error("a restore removed the history of the generation before")
	}
	g.Random = &draws{next: []int{8}}
	g.reset(t, domain.CauseErasure)
	if len(g.store.updates) != 0 || len(g.store.snapshots) != 0 || !g.store.head.SeedOwed {
		t.Errorf("an erasure left %d updates and %d snapshots", len(g.store.updates), len(g.store.snapshots))
	}

	b := writer(t)
	if err := b.Reset(t.Context(), board, domain.CauseImport); err != nil || !b.store.head.Exists || b.store.head.SeedOwed {
		t.Errorf("a board's reset answered %v and left %+v", err, b.store.head)
	}
	if head, err := b.Generation(t.Context(), board); err != nil || head != b.store.head {
		t.Errorf("the generation read is %+v, %v", head, err)
	}
	for _, drawn := range []int{0, 1<<53 - 2} {
		b.Random = &draws{next: []int{drawn}}
		if err := b.Reset(t.Context(), board, domain.CauseImport); err != nil || b.store.head.Generation != int64(drawn)+1 {
			t.Errorf("a draw of %d started generation %d, %v", drawn, b.store.head.Generation, err)
		}
	}
}

// A new generation is compacted from its base: the log before it asks nothing of the snapshot.
func TestAGenerationIsCompactedOnItsOwn(t *testing.T) {
	g := writer(t)
	g.open(t, page, domain.StatedNone())
	g.seed(t, 7)
	for i := range 4 {
		if _, err := g.Append(t.Context(), reader(), page, 7, edit(i)); err != nil {
			t.Fatal(err)
		}
	}
	g.reset(t, domain.CauseRestore)
	if _, err := g.Seed(t.Context(), reader(), page, 9, []byte{0, 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Append(t.Context(), reader(), page, 9, edit(0)); err != nil {
		t.Fatal(err)
	}
	if err := g.Compact(t.Context(), reader(), page, 9, 7, state(1)); err != nil {
		t.Errorf("the generation's snapshot answered %v", err)
	}
	if err := g.Compact(t.Context(), reader(), page, 9, 7, state(1)); !errors.Is(err, shared.ErrVersionConflict) {
		t.Errorf("a second snapshot answered %v", err)
	}
}
