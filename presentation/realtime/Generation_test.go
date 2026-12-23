// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	realtimeservice "github.com/Jersyfi/hubtask/core/application/service/realtime"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// page is one page's live document behind the realtime service itself: the store in memory, moved as
// the database's statements move it, and what the service asks beside it. Each write rings.
type page struct {
	bytes     BudgetRate
	mu        sync.Mutex
	head      domain.Head
	updates   []domain.Update
	snapshots []domain.Snapshot
	drawn     int
	gate      bool
	rings     []chan struct{}
	seeds     []string
	closes    []int
	// meanwhile runs once between an opening's read and the connection's start.
	meanwhile func()
}

const (
	writerScope = "items:write"
	pageText    = "# The page"
)

func (p *page) ring() {
	for _, ring := range p.rings {
		select {
		case ring <- struct{}{}:
		default:
		}
	}
}

// mute leaves the connections to find out by themselves.
func (p *page) mute() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.rings = nil
}

func (p *page) holds(held int64) bool { return p.head.Exists && p.head.Generation == held }

func (p *page) Head(context.Context, domain.Ref) (domain.Head, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.head, nil
}

func (p *page) Materialize(_ context.Context, _ domain.Ref, generation int64, owed bool, _ time.Time) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.head.Exists {
		p.head = domain.Head{Exists: true, Generation: generation, SeedOwed: owed}
		p.ring()
	}
	return nil
}

func (p *page) AppendHeld(_ context.Context, _ domain.Ref, held int64, data []byte, _ shared.ID, _ time.Time) (int64, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.holds(held) || p.head.SeedOwed {
		return 0, false, nil
	}
	p.head.Seq++
	p.updates = append(p.updates, domain.Update{Seq: p.head.Seq, Data: data})
	p.ring()
	return p.head.Seq, true, nil
}

func (p *page) Seed(_ context.Context, _ domain.Ref, held int64, state []byte, _ time.Time) (int64, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.holds(held) || !p.head.SeedOwed {
		return 0, false, nil
	}
	p.head.Seq++
	p.head.SnapshotSeq, p.head.SeedOwed = p.head.Seq, false
	p.snapshots = append(p.snapshots, domain.Snapshot{UpToSeq: p.head.Seq, State: state})
	p.ring()
	return p.head.Seq, true, nil
}

func (p *page) Reset(
	_ context.Context, _ domain.Ref, generation int64, owed bool, cause domain.Cause, _ time.Time,
) (int64, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.head = domain.Head{
		Exists: true, Seq: p.head.Seq, SnapshotSeq: p.head.SnapshotSeq, BaseSeq: p.head.Seq,
		Generation: generation, SeedOwed: owed, Cause: cause,
	}
	p.ring()
	return p.head.BaseSeq, true, nil
}

func (p *page) Snapshot(_ context.Context, _ domain.Ref, base int64) (domain.Snapshot, bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if n := len(p.snapshots); n > 0 && p.snapshots[n-1].UpToSeq > base {
		return p.snapshots[n-1], true, nil
	}
	return domain.Snapshot{}, false, nil
}

func (p *page) Since(_ context.Context, _ domain.Ref, after int64, limit int) ([]domain.Update, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	from, _ := slices.BinarySearchFunc(p.updates, after+1, func(u domain.Update, seq int64) int { return int(u.Seq - seq) })
	return slices.Clone(p.updates[from:min(from+limit, len(p.updates))]), nil
}

func (p *page) StoreSnapshotHeld(_ context.Context, _ domain.Ref, held int64, snapshot domain.Snapshot) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.holds(held) || snapshot.UpToSeq <= p.head.Covered() || snapshot.UpToSeq > p.head.Seq {
		return false, nil
	}
	p.head.SnapshotSeq = snapshot.UpToSeq
	p.snapshots = append(p.snapshots, snapshot)
	return true, nil
}

func (p *page) EraseHistory(context.Context, domain.Ref, int64) error { return nil }

// Erase is the row gone, as a workspace replaced from a backup leaves it.
func (p *page) Erase(context.Context, domain.Ref) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.head, p.updates, p.snapshots = domain.Head{}, nil, nil
	p.ring()
	return nil
}

func (p *page) Reached(context.Context, int64) (bool, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.gate, nil
}

func (p *page) IntN(int) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.drawn += 7
	return p.drawn - 1
}

func (p *page) Within(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

func (p *page) WithinReadOnly(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

func (p *page) Now() time.Time { return time.Date(2026, 12, 23, 8, 0, 0, 0, time.UTC) }

func (p *page) Locate(context.Context, appshared.ActorContext, shared.ID) (realtimeservice.Place, error) {
	return realtimeservice.Place{Read: service.PermissionRead, Write: service.PermissionWriteItems}, nil
}

func (p *page) SeedText(context.Context, appshared.ActorContext, shared.ID) (string, error) {
	return pageText, nil
}

func (p *page) Permits(_ context.Context, actor appshared.ActorContext, request access.Request) (bool, error) {
	return request.Permission == service.PermissionRead || slices.Contains(actor.Scopes, writerScope), nil
}

func (p *page) Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error {
	if may, _ := p.Permits(ctx, actor, request); !may {
		return shared.ErrForbidden
	}
	return nil
}

func (p *page) SubscribeDocument(shared.ID, string, shared.ID) (<-chan struct{}, func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	ring := make(chan struct{}, 1)
	p.rings = append(p.rings, ring)
	return ring, func() {}
}

func (p *page) DocumentBacklog(context.Context, string) {}

func (p *page) DocumentSeed(_ context.Context, outcome string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.seeds = append(p.seeds, outcome)
}

func (p *page) DocumentClosed(_ context.Context, code int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closes = append(p.closes, code)
}

// overtaken is the service with something happening right after an opening has read the document.
type overtaken struct {
	realtimeservice.Documents
	page *page
}

func (o overtaken) Open(
	ctx context.Context, actor appshared.ActorContext, ref domain.Ref, stated domain.Stated,
) (realtimeservice.Opened, error) {
	opened, err := o.Documents.Open(ctx, actor, ref, stated)
	if meanwhile := o.page.meanwhile; meanwhile != nil {
		o.page.meanwhile = nil
		meanwhile()
	}
	return opened, err
}

func (p *page) service() realtimeservice.Documents {
	return realtimeservice.Documents{
		Store: p, Kinds: map[domain.Kind]realtimeservice.Locator{"page": p}, Authorizer: p, UnitOfWork: p, Clock: p,
		Random: p, Floor: p, GateMigration: 489,
	}
}

func (p *page) reset(t *testing.T, cause domain.Cause) {
	t.Helper()
	if err := p.service().Reset(t.Context(), doc, cause); err != nil {
		t.Fatal(err)
	}
}

// open connects a writer, or a reader, offering what is given beside the server's own subprotocol.
func (p *page) open(t *testing.T, writes bool, offered ...string) *websocket.Conn {
	t.Helper()
	actor := appshared.ActorContext{TenantID: tenant, Kind: shared.ActorUser, Scopes: []string{"items:read"}}
	if writes {
		actor.Scopes = append(actor.Scopes, writerScope)
	}
	// No poll and no workspace bell: what arrives was rung by the document itself.
	handler := Handler{Documents: overtaken{p.service(), p}, Relay: NewRelay(), Wakeups: bell{ring: make(chan struct{})}, DocumentWakeups: p, Signals: p, ConnectionBytes: p.bytes}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := handler.Serve(w, r, actor, doc, nil, Credential{}); err != nil {
			http.Error(w, "refused", http.StatusForbidden)
		}
	}))
	t.Cleanup(server.Close)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	conn, response, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http"),
		&websocket.DialOptions{Subprotocols: append([]string{Subprotocol}, offered...)})
	if response != nil && response.Body != nil {
		_ = response.Body.Close()
	}
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadLimit(domain.MaxSnapshotBytes)
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

// typed is an editor's update of one letter by a client.
func typed(client byte) []byte {
	return []byte{1, 1, client, 0, 4, 1, 4, 't', 'e', 'x', 't', 1, 'a', 0}
}

func seedMessage(state []byte) []byte { return appendBytes(appendUvarint(nil, messageSeed), state) }

func want(t *testing.T, conn *websocket.Conn, messages ...[]byte) {
	t.Helper()
	for i, message := range messages {
		if got := next(t, conn); !bytes.Equal(got, message) {
			t.Fatalf("message %d is %v, want %v", i+1, got, message)
		}
	}
}

// closed reads on until the connection ends and answers how, and how much was sent before.
func closed(t *testing.T, conn *websocket.Conn) (websocket.CloseError, [][]byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var before [][]byte
	for {
		_, data, err := conn.Read(ctx)
		if err == nil {
			before = append(before, data)
			continue
		}
		var end websocket.CloseError
		if !errors.As(err, &end) {
			t.Fatalf("the connection ended with %v", err)
		}
		return end, before
	}
}

func wantClosed(t *testing.T, conn *websocket.Conn, code websocket.StatusCode, reason string) {
	t.Helper()
	if end, before := closed(t, conn); end.Code != code || end.Reason != reason || len(before) != 0 {
		t.Errorf("closed with %d %q after %v, want %d %q and nothing before", end.Code, end.Reason, before, code, reason)
	}
}

// What happens to a document while a connection to it is being made rings for that connection too: an
// update and a new generation reach it at once, not with the next refresh.
func TestAChangeDuringAnOpeningIsNotMissed(t *testing.T) {
	p := &page{gate: true, head: domain.Head{Exists: true, Generation: 9}}
	p.meanwhile = func() { _, _, _ = p.AppendHeld(t.Context(), doc, 9, typed(5), "", p.Now()) }
	reader := p.open(t, false, none)
	want(t, reader, Generation(9, false, false, ""), HandedOut(0), SyncUpdate(typed(5)))

	p.meanwhile = func() { p.reset(t, domain.CauseDiscard) }
	late := p.open(t, false, none)
	want(t, late, Generation(9, false, false, ""), SyncUpdate(typed(5)), HandedOut(1))
	wantClosed(t, late, closeMoved, moved+"discard")
}

const none, legacy, moved = statedPrefix + "none", statedPrefix + "legacy", "realtime.generation_moved:"

// The first writer is told the generation it opened, that its seed is owed, and the text to make it
// from. Its seed is stored once and rung: the second writer still waiting and the reader receive it
// as the generation's state, and the seeder is told it was stored and never handed it back.
func TestAGenerationsSeedReachesEverybodyOnce(t *testing.T) {
	p := &page{gate: true}
	first := p.open(t, true, none)
	want(t, first, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	second := p.open(t, true, none)
	want(t, second, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	reader := p.open(t, false, none)
	want(t, reader, Generation(7, true, false, ""), HandedOut(0))

	send(t, first, seedMessage(typed(5)))
	want(t, first, Seeded())
	want(t, second, SyncStep2(typed(5)))
	want(t, reader, SyncStep2(typed(5)))
	send(t, second, SyncUpdate(typed(6)))
	for _, conn := range []*websocket.Conn{first, reader} {
		want(t, conn, SyncUpdate(typed(6)))
	}

	send(t, second, seedMessage(typed(6)))
	wantClosed(t, second, closeMoved, moved)
	if !slices.Equal(p.seeds, []string{"stored", "refused"}) || len(p.snapshots) != 1 || len(p.updates) != 1 {
		t.Errorf("counted %v; stored %d snapshots and %d updates", p.seeds, len(p.snapshots), len(p.updates))
	}
}

// A client that states a generation the document no longer is of is told the one that stands, and
// closed before anything else is handed out.
func TestAClientOfAnEarlierGenerationIsHandedNothing(t *testing.T) {
	p := &page{gate: true}
	writer := p.open(t, true, none)
	want(t, writer, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	send(t, writer, seedMessage(typed(5)))
	want(t, writer, Seeded())
	p.reset(t, domain.CauseRestore)

	for _, offered := range []string{statedPrefix + "7", statedPrefix + "14", legacy} {
		conn := p.open(t, true, offered)
		want(t, conn, Generation(14, true, false, ""))
		wantClosed(t, conn, closeMoved, moved+"restore")
	}
	want(t, p.open(t, true, none), Generation(14, true, true, pageText), HandedOut(1), SyncStep1())
}

// A reset under open connections ends each of them: a client that states generations opens again,
// one built before them stops. Nothing written under the generation before is stored.
func TestAResetEndsTheConnectionsOfTheGenerationBefore(t *testing.T) {
	for _, c := range []struct {
		name string
		sent []byte
	}{{"the ring", nil}, {"an update", SyncUpdate(typed(6))}, {"a seed", seedMessage(typed(6))}} {
		p := &page{gate: true, head: domain.Head{Exists: true}}
		writer, older := p.open(t, true, none), p.open(t, true)
		want(t, writer, Generation(0, false, false, ""), HandedOut(0), SyncStep1())
		want(t, older, Generation(0, false, false, ""), HandedOut(0), SyncStep1())
		if c.sent != nil {
			p.mute()
		}
		p.reset(t, domain.CauseErasure)
		if c.sent != nil {
			send(t, writer, c.sent)
			send(t, older, c.sent)
		}
		wantClosed(t, writer, closeMoved, moved+"erasure")
		wantClosed(t, older, closeForbidden, moved+"erasure")
		if len(p.updates)+len(p.snapshots) != 0 {
			t.Errorf("%s: %d updates and %d snapshots were stored", c.name, len(p.updates), len(p.snapshots))
		}
	}
}

// A client built before generations reads a document of a drawn one and may not write it.
func TestAnUnannouncedClientReadsADrawnGeneration(t *testing.T) {
	p := &page{gate: true, head: domain.Head{Exists: true, Generation: 9, Seq: 1}, updates: []domain.Update{{Seq: 1, Data: typed(5)}}}
	older := p.open(t, true)
	want(t, older, Generation(9, false, false, ""), SyncUpdate(typed(5)), HandedOut(1))
	send(t, older, SyncUpdate(typed(6)))
	wantClosed(t, older, closeForbidden, "realtime.read_only")
}

// However many places the generations before hold, a connection goes on after them.
func TestAConnectionStartsAfterTheEndedGenerations(t *testing.T) {
	p := &page{gate: true, head: domain.Head{Exists: true, Generation: 9, Seq: 2100, BaseSeq: 2100, Cause: domain.CauseImport}}
	for seq := range int64(2100) {
		p.updates = append(p.updates, domain.Update{Seq: seq + 1, Data: typed(5)})
	}
	first, second := p.open(t, true, none), p.open(t, true, none)
	for _, conn := range []*websocket.Conn{first, second} {
		want(t, conn, Generation(9, false, false, ""), HandedOut(2100), SyncStep1())
	}
	send(t, first, SyncUpdate(typed(6)))
	want(t, second, SyncUpdate(typed(6)))
}

// A connection still at the base receives the generation's newest snapshot first, whether that is
// the seed or a writer's after it, and then only what follows it.
func TestAConnectionAtTheBaseReceivesTheNewestSnapshot(t *testing.T) {
	p := &page{gate: true, head: domain.Head{Exists: true, Generation: 9, SeedOwed: true}}
	reader := p.open(t, false, none)
	want(t, reader, Generation(9, true, false, ""), HandedOut(0))

	p.mu.Lock()
	p.head = domain.Head{Exists: true, Generation: 9, Seq: 4, SnapshotSeq: 3}
	p.snapshots = []domain.Snapshot{{UpToSeq: 1, State: typed(1)}, {UpToSeq: 3, State: typed(3)}}
	for seq := range int64(3) {
		p.updates = append(p.updates, domain.Update{Seq: seq + 2, Data: typed(byte(seq + 2))})
	}
	p.ring()
	p.mu.Unlock()
	want(t, reader, SyncStep2(typed(3)), SyncUpdate(typed(4)))
}

// A writer whose seed lost the race while its network was down stores nothing of it: stating the
// generation it seeded it is handed the seed that stands, and stating none as well.
func TestASeedIsStoredOnceAcrossADrop(t *testing.T) {
	p := &page{gate: true}
	dropped := p.open(t, true, none)
	want(t, dropped, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	_ = dropped.CloseNow()
	early := p.open(t, true, statedPrefix+"7")
	want(t, early, Generation(7, true, false, ""))
	wantClosed(t, early, closeMoved, moved)

	winner := p.open(t, true, none)
	want(t, winner, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	send(t, winner, seedMessage(typed(5)))
	want(t, winner, Seeded())
	again := p.open(t, true, none)
	want(t, again, Generation(7, false, false, ""), SyncStep2(typed(5)), HandedOut(1), SyncStep1())
	send(t, again, SyncStep2([]byte{0, 0}))
	send(t, again, SyncUpdate(typed(6)))
	want(t, winner, SyncUpdate(typed(6)))
	if len(p.snapshots) != 1 || len(p.updates) != 1 || p.head.Seq != 2 {
		t.Errorf("the log holds %+v, %d snapshots and %d updates", p.head, len(p.snapshots), len(p.updates))
	}
}

// Whoever reads a document nobody has written yet stays connected when its first writer opens it,
// a client built before generations too, and receives what is written; a reset ends them.
func TestAWaitingReaderStaysThroughTheFirstOpening(t *testing.T) {
	p := &page{gate: true}
	waiting := map[string]*websocket.Conn{"a reader": p.open(t, false, none), "an older tab": p.open(t, true)}
	for _, conn := range waiting {
		want(t, conn, Generation(0, false, false, ""), HandedOut(0))
	}
	writer := p.open(t, true, none)
	want(t, writer, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	send(t, writer, seedMessage(typed(5)))
	want(t, writer, Seeded())
	for _, conn := range waiting {
		want(t, conn, SyncStep2(typed(5)))
	}
	p.reset(t, domain.CauseRestore)
	wantClosed(t, waiting["a reader"], closeMoved, moved+"restore")
	wantClosed(t, waiting["an older tab"], closeForbidden, moved+"restore")
}

// A connection that was handed a document of no generation and finds its row gone was replaced from
// a backup: it is closed, and its words start no document. While no generations are kept it writes
// on as it always did, and so does one that was handed no row.
func TestARowGoneUnderAConnectionEndsItWhereGenerationsAreKept(t *testing.T) {
	for _, c := range []struct {
		name         string
		gate, row    bool
		sends, ended bool
	}{
		{"an update after the replace", true, true, true, true},
		{"the catch-up after the replace", true, true, false, true},
		{"no generations kept", false, true, true, false},
		{"the gate opening under a connection without a row", true, false, true, false},
	} {
		p := &page{head: domain.Head{Exists: c.row}}
		writer := p.open(t, true, none)
		want(t, writer, HandedOut(0), SyncStep1())
		p.mu.Lock()
		p.gate = c.gate
		p.mu.Unlock()
		if c.sends {
			p.mute()
		}
		if c.row {
			_ = p.Erase(t.Context(), doc)
		}
		if c.sends {
			send(t, writer, SyncUpdate(typed(6)))
		}
		if c.ended {
			wantClosed(t, writer, closeMoved, moved+"import")
			if p.head.Exists {
				t.Errorf("%s: the words started a document", c.name)
			}
			continue
		}
		send(t, writer, SyncUpdate(typed(7)))
		if !eventually(func() bool { p.mu.Lock(); defer p.mu.Unlock(); return len(p.updates) == 2 }) {
			t.Errorf("%s: %d of two updates were stored", c.name, len(p.updates))
		}
		if c.gate {
			_ = p.Erase(t.Context(), doc)
			send(t, writer, SyncUpdate(typed(8)))
			wantClosed(t, writer, closeMoved, moved+"import")
		}
	}
}

// What a connection took up after its opening is as what it was handed: a waiting reader's document
// gone ends it. One that may write and opened before the gate takes no drawn generation up.
func TestAFirstGenerationIsTakenUpByAReaderAlone(t *testing.T) {
	p := &page{gate: true}
	reader := p.open(t, false, none)
	want(t, reader, Generation(0, false, false, ""), HandedOut(0))
	p.mu.Lock()
	p.gate = false
	p.mu.Unlock()
	early := p.open(t, true, none)
	want(t, early, HandedOut(0), SyncStep1())
	p.mu.Lock()
	p.gate = true
	p.mu.Unlock()

	want(t, p.open(t, true, none), Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	wantClosed(t, early, closeMoved, moved)
	if err := p.service().Reset(t.Context(), doc, ""); err != nil {
		t.Fatal(err)
	}
	wantClosed(t, reader, closeMoved, moved)
}

func eventually(holds func() bool) bool {
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if holds() {
			return true
		}
	}
	return false
}

// While no generations are kept nothing is said of them: the statement is unread and the messages
// of a seed are ones this server does not speak.
func TestWithoutGenerationsAConnectionIsAsBefore(t *testing.T) {
	p := &page{head: domain.Head{Exists: true, Seq: 1}, updates: []domain.Update{{Seq: 1, Data: typed(5)}}}
	conn := p.open(t, true, statedPrefix+"12")
	want(t, conn, SyncUpdate(typed(5)), HandedOut(1), SyncStep1())
	send(t, conn, seedMessage(typed(6)))
	send(t, conn, appendUvarint(appendUvarint(nil, messageSeedTooLarge), 1<<30))
	send(t, conn, SyncUpdate(typed(6)))
	if !eventually(func() bool { p.mu.Lock(); defer p.mu.Unlock(); return len(p.updates) == 2 }) || len(p.seeds) != 0 {
		t.Errorf("stored %d updates and counted %v", len(p.updates), p.seeds)
	}
}

// A seed its writer could not send is counted once a connection and ends nothing.
func TestASeedTooLargeIsCountedOnce(t *testing.T) {
	p := &page{gate: true}
	conn := p.open(t, true, none)
	want(t, conn, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	for range 2 {
		send(t, conn, appendUvarint(appendUvarint(nil, messageSeedTooLarge), 40<<20))
	}
	send(t, conn, seedMessage(typed(5)))
	want(t, conn, Seeded())
	if !slices.Equal(p.seeds, []string{"too_large", "stored"}) {
		t.Errorf("counted %v", p.seeds)
	}
}

// A seed is written bytes as an update is: past the connection's budget it ends the connection, and
// the generation still owes it.
func TestASeedPastTheByteBudgetIsRefusedAndNotStored(t *testing.T) {
	p := &page{gate: true, bytes: BudgetRate{PerMinute: 4, Burst: 4}}
	conn := p.open(t, true, none)
	want(t, conn, Generation(7, true, true, pageText), HandedOut(0), SyncStep1())
	send(t, conn, seedMessage(typed(5)))
	ended, _ := closed(t, conn)
	if ended.Code != closeTooFast {
		t.Errorf("closed with %v, want %d", ended, closeTooFast)
	}
	if !p.head.SeedOwed || len(p.snapshots) != 0 {
		t.Errorf("stored %v", p.snapshots)
	}
}

// Whatever a client sends in the messages of a seed ends in a close and stores nothing.
func TestAMalformedSeedEndsTheConnection(t *testing.T) {
	for name, c := range map[string]struct {
		sent   []byte
		reads  bool
		code   websocket.StatusCode
		reason string
	}{
		"no length":               {[]byte{messageSeed}, false, websocket.StatusPolicyViolation, "realtime.message_malformed"},
		"a length past the frame": {[]byte{messageSeed, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 1}, false, websocket.StatusPolicyViolation, "realtime.message_malformed"},
		"an endless integer":      {append([]byte{messageSeed}, bytes.Repeat([]byte{0x80}, 64)...), false, websocket.StatusPolicyViolation, "realtime.message_malformed"},
		"no size":                 {[]byte{messageSeedTooLarge}, false, websocket.StatusPolicyViolation, "realtime.message_malformed"},
		"nothing":                 {seedMessage(nil), false, websocket.StatusPolicyViolation, "realtime.snapshot_empty"},
		"no editor's state":       {seedMessage([]byte("garbage")), false, websocket.StatusPolicyViolation, "realtime.update_unreadable"},
		"a reader's":              {seedMessage(typed(5)), true, closeForbidden, "realtime.read_only"},
		"a frame past the bound":  {seedMessage(make([]byte, domain.MaxSnapshotBytes+64)), false, websocket.StatusMessageTooBig, ""},
	} {
		p := &page{gate: true, head: domain.Head{Exists: true, Generation: 9, SeedOwed: true}}
		conn := p.open(t, !c.reads, none)
		handedOut(t, conn, !c.reads)
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		// The server may close before it has read all of a frame past the bound.
		_ = conn.Write(ctx, websocket.MessageBinary, c.sent)
		cancel()
		end, _ := closed(t, conn)
		if end.Code != c.code || c.reason != "" && end.Reason != c.reason {
			t.Errorf("%s: closed with %d %q, want %d %q", name, end.Code, end.Reason, c.code, c.reason)
		}
		if len(p.snapshots) != 0 {
			t.Errorf("%s: a seed was stored", name)
		}
	}
}

// What a client says its document holds is read from its offer; what cannot be read counts as not
// said, which may write no drawn generation.
func TestWhatAClientStatesIsReadFromItsOffer(t *testing.T) {
	for offered, want := range map[string]domain.Stated{
		"":                                    {},
		none:                                  domain.StatedNone(),
		legacy:                                domain.StatedLegacy(),
		statedPrefix + "0":                    domain.StatedKnown(0),
		statedPrefix + "9007199254740991":     domain.StatedKnown(domain.MaxGeneration),
		none + ", " + none:                    domain.StatedNone(),
		statedPrefix:                          {},
		statedPrefix + "9007199254740992":     {},
		statedPrefix + "-1":                   {},
		statedPrefix + "+7":                   {},
		statedPrefix + "07":                   {},
		statedPrefix + "NONE":                 {},
		statedPrefix + "7, " + none:           {},
		statedPrefix + "99999999999999999999": {},
	} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
		r.Header.Add("Sec-WebSocket-Protocol", BearerPrefix+"abc")
		r.Header.Add("Sec-WebSocket-Protocol", Subprotocol+","+offered)
		if got := statedIn(r); got != want {
			t.Errorf("%q states %+v, want %+v", offered, got, want)
		}
	}
}

func FuzzAMessageIsDecodedOrRefused(f *testing.F) {
	for _, seed := range [][]byte{nil, {messageSeed}, seedMessage(typed(5)), {messageSeedTooLarge, 0x80}, compactMessage(7, typed(5)), SyncUpdate(typed(5))} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if message, err := Decode(raw); err == nil && len(message.Payload) > len(raw) {
			t.Errorf("%v was read as %d bytes", raw, len(message.Payload))
		}
	})
}
