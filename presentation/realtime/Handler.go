// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"context"
	"errors"
	"maps"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"

	realtimeservice "github.com/Jersyfi/hubtask/core/application/service/realtime"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/shared/concurrency"
)

// Subprotocol is what the server answers a connection with; BearerPrefix marks the subprotocol a
// browser carries its bearer in, because it cannot set a header on a WebSocket.
const (
	Subprotocol  = "hubtask.v1"
	BearerPrefix = "hubtask.bearer." //nolint:gosec // G101: the subprotocol's marker, not a credential
)

// The bounds of a connection (rule 7). A write that takes longer than writeTimeout is a reader
// that stopped reading; a connection silent for longer than idleTimeout is gone, and the pings
// every pingInterval are what keep a live one from being mistaken for it. pollInterval is the
// catch-up when no wake-up is wired.
const (
	writeTimeout = 10 * time.Second
	idleTimeout  = 90 * time.Second
	pingInterval = 30 * time.Second
	pollInterval = 2 * time.Second
	// With a document's own wake-up, a workspace's change only asks the reader's access again, at
	// most every accessRecheck; refreshInterval catches up regardless, should a wake-up be lost.
	accessRecheck   = 5 * time.Second
	refreshInterval = 30 * time.Second
)

// The close codes a client is told why with: in the range RFC 6455 leaves to applications.
const (
	closeUnauthenticated websocket.StatusCode = 4401
	closeForbidden       websocket.StatusCode = 4403
	closeNotFound        websocket.StatusCode = 4404
	// closeMoved is a client whose document is not of the store's generation: it opens again with an
	// empty one. A client that states no generation is told closeForbidden, where it stops.
	closeMoved websocket.StatusCode = 4409
	// closeTooFast is a writer past its byte budget; the client reconnects no sooner than the
	// seconds its reason names.
	closeTooFast websocket.StatusCode = 4429
)

// tooFastCode is the reason closeTooFast carries, with the seconds to wait after a colon.
const tooFastCode = "realtime.too_fast"

// movedCode is the reason closeMoved carries, with what started the generation after a colon.
const movedCode = "realtime.generation_moved"

// ProbeReason is the reason the probe's connection closes with, so its opener can tell this server
// answered and not something in front of it.
const ProbeReason = "realtime.probe"

// Probe upgrades and closes at once with ProbeReason. origins are as Handler.OriginPatterns.
func Probe(w http.ResponseWriter, r *http.Request, origins []string) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{Subprotocol}, OriginPatterns: origins})
	if err != nil {
		// Accept has answered the client already.
		return
	}
	_ = conn.Close(websocket.StatusNormalClosure, ProbeReason)
}

// Documents is the whole of what the adapter may do with a document: the realtime service.
type Documents interface {
	Open(ctx context.Context, actor appshared.ActorContext, ref domain.Ref, stated domain.Stated) (realtimeservice.Opened, error)
	Since(ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held, after int64) (realtimeservice.Caught, error)
	Append(ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held int64, data []byte) (realtimeservice.Appended, error)
	Seed(ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held int64, state []byte) (int64, error)
	Compact(ctx context.Context, actor appshared.ActorContext, ref domain.Ref, held, upTo int64, state []byte) error
	Relayable(data []byte) error
}

// Wakeups rings when the tenant's change log or a document's log moved (migration 0237).
type Wakeups interface {
	Subscribe(tenantID shared.ID) (<-chan struct{}, func())
}

// DocumentWakeups rings when one document's log moved (migration 0303).
type DocumentWakeups interface {
	SubscribeDocument(tenantID shared.ID, kind string, documentID shared.ID) (<-chan struct{}, func())
}

// Handler serves one document's connection.
type Handler struct {
	Documents Documents
	Wakeups   Wakeups
	// DocumentWakeups, where wired, wakes a connection for its own document alone; a workspace's
	// change then re-asks access at most every accessRecheck instead of catching up each time.
	DocumentWakeups DocumentWakeups
	Relay           *Relay
	// Signals is optional; nil records nothing.
	Signals Signals
	// CredentialEvery is how often a held connection asks its credential again; zero is
	// credentialRecheck. PingEvery is how often it is pinged; zero is pingInterval.
	CredentialEvery time.Duration
	PingEvery       time.Duration
	// ConnectionBytes is the byte budget of one connection's updates and snapshots; zero is
	// DefaultConnectionBytes. Workspaces is the one budget each workspace's connections on this
	// process share; nil bounds none.
	ConnectionBytes BudgetRate
	Workspaces      *Budget
	// OriginPatterns are the foreign origins a handshake admits, in the library's pattern syntax;
	// the server's own is always admitted. The composition root hands in the set the REST layer
	// admits (security.md §9), so the two never differ.
	OriginPatterns []string
}

// credentialRecheck bounds how long a revoked session, a disabled account or a signed-out device
// keeps a live document open after the fact.
const credentialRecheck = 30 * time.Second

// Credential is what the connection was admitted with, asked again while it is held: the actor is
// fixed at the upgrade, and a session revoked, signed out or expired since must not keep reading
// and writing.
type Credential struct {
	// Still answers an error once the credential no longer authenticates as the actor the
	// connection opened with. Nil asks nothing.
	Still func(ctx context.Context) error
	// Until is when the credential ends regardless - a view as somebody lapsing; zero for none.
	Until time.Time
	// Recheck rings when a credential of the account was revoked on any process; Still is asked
	// at once. Nil never rings.
	Recheck <-chan struct{}
}

// Signals counts what a document's connections meet. A log nobody compacts (A-24): an update landing past domain.BacklogAlarm
// ("overdue") and one refused at domain.MaxUncompacted ("refused").
type Signals interface {
	DocumentBacklog(ctx context.Context, outcome string)
	// DocumentSeed counts a generation's seed: stored, refused, or too_large to be sent.
	DocumentSeed(ctx context.Context, outcome string)
	// DocumentClosed counts a connection's end by its close code.
	DocumentClosed(ctx context.Context, code int)
}

// Serve opens the document and holds the connection until the client leaves, the process asks it
// to end (closing), access ends or a write stalls. An error is answered before the upgrade, as a
// problem document by the caller; after the upgrade every ending is a close code.
func (h Handler) Serve(
	w http.ResponseWriter, r *http.Request, actor appshared.ActorContext, ref domain.Ref, closing <-chan struct{},
	credential Credential,
) error {
	// Subscribed before the document is read, so that nothing written in between waits for the refresh.
	rung, unsubscribe := h.subscribeDocument(actor, ref)
	defer unsubscribe()
	stated := statedIn(r)
	opened, err := h.Documents.Open(r.Context(), actor, ref, stated)
	if err != nil {
		return err
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{Subprotocols: []string{Subprotocol}, OriginPatterns: h.OriginPatterns})
	if err != nil {
		// Accept has answered the client already.
		return nil
	}
	conn.SetReadLimit(domain.MaxSnapshotBytes + 64)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	rate := h.ConnectionBytes
	if rate.Burst <= 0 {
		rate = DefaultConnectionBytes
	}
	c := &connection{
		h: h, conn: conn, actor: actor, ref: ref, writable: opened.Writable, own: map[int64]bool{},
		credential: credential, budget: NewBudget(rate), rung: rung, announced: !stated.Unannounced(), generations: opened.Generations,
		held: opened.Head.Generation, last: opened.Head.BaseSeq,
	}
	if !opened.Head.Exists {
		c.held = domain.Unwritten
	}
	status, reason := c.run(ctx, opened, closing)
	_ = conn.Close(status, reason)
	if h.Signals != nil {
		h.Signals.DocumentClosed(r.Context(), int(status))
	}
	return nil
}

// statedPrefix begins the subprotocol a client states with what its document holds.
const statedPrefix = "hubtask.generation."

// statedIn reads what a client says its document holds from the subprotocols it offers. A name this
// server cannot read counts as none offered, like every other subprotocol it does not serve, and so
// do two that differ: such a client reads, and writes no drawn generation.
func statedIn(r *http.Request) domain.Stated {
	var found string
	for _, offered := range r.Header.Values("Sec-WebSocket-Protocol") {
		for protocol := range strings.SplitSeq(offered, ",") {
			value, stated := strings.CutPrefix(strings.TrimSpace(protocol), statedPrefix)
			if !stated || value == found {
				continue
			}
			if found != "" || value == "" {
				return domain.Stated{}
			}
			found = value
		}
	}
	switch found {
	case "none":
		return domain.StatedNone()
	case "legacy":
		return domain.StatedLegacy()
	}
	generation, err := strconv.ParseInt(found, 10, 64)
	if err != nil || generation < 0 || generation > domain.MaxGeneration || strconv.FormatInt(generation, 10) != found {
		return domain.Stated{}
	}
	return domain.StatedKnown(generation)
}

type connection struct {
	h          Handler
	conn       *websocket.Conn
	actor      appshared.ActorContext
	credential Credential
	ref        domain.Ref
	writable   bool
	// announced is a client that said what its document holds; generations, that this connection was
	// told the document's. held is the generation it was handed, or domain.Unwritten.
	announced   bool
	generations bool
	held        int64
	// tooLarge is a seed too large, counted once a connection.
	tooLarge bool
	// last is the newest update this connection has handed out or sent; own are the places of
	// its own updates, which the catch-up does not echo.
	last int64
	own  map[int64]bool
	// asked is the furthest place this connection asked its writer to snapshot; a snapshot
	// claiming more is not stored.
	asked int64
	// checked is when access was last asked (every catch-up asks it); recheck fires a deferred one.
	checked time.Time
	recheck <-chan time.Time
	// budget bounds the bytes this connection writes; h.Workspaces, its workspace's.
	budget *Budget
	// rung rings when this document's log moved; nil where no such wake-up is wired.
	rung <-chan struct{}
}

// errTooFast is a writer past a byte budget; wait is how long until it may write again.
type errTooFast struct{ wait time.Duration }

func (e errTooFast) Error() string { return tooFastCode }

// spend charges a message's bytes to the connection's and the workspace's budget before it is
// stored: past either, nothing is stored and the connection ends.
func (c *connection) spend(n int) error {
	now := time.Now()
	if wait := c.budget.Spend("", n, now); wait > 0 {
		return errTooFast{wait: wait}
	}
	if c.h.Workspaces != nil {
		if wait := c.h.Workspaces.Spend(string(c.actor.TenantID), n, now); wait > 0 {
			return errTooFast{wait: wait}
		}
	}
	return nil
}

func (c *connection) run(ctx context.Context, opened realtimeservice.Opened, closing <-chan struct{}) (websocket.StatusCode, string) {
	if opened.Generations {
		if err := c.write(ctx, Generation(opened.Head.Generation, opened.Head.SeedOwed, opened.SeedOwed, opened.SeedText)); err != nil {
			return c.ending(err)
		}
	}
	if opened.Moved {
		return c.ending(realtimeservice.GenerationMoved(opened.Head))
	}
	woken, unsubscribe := c.subscribe()
	defer unsubscribe()
	relayID, awareness, leave := c.h.Relay.Join(c.actor.TenantID, c.ref)
	defer leave()

	if err := c.start(ctx, opened); err != nil {
		return c.ending(err)
	}
	// Opening asked the reader's access.
	c.checked = time.Now()

	incoming := make(chan []byte)
	failed := make(chan error, 1)
	concurrency.Go(ctx, "realtime.read", func(ctx context.Context) { c.read(ctx, incoming, failed) })

	pingEvery := c.h.PingEvery
	if pingEvery <= 0 {
		pingEvery = pingInterval
	}
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	// A ping is awaited beside the loop, never on it: its pong is read by the reader, which waits
	// for this loop to take the message before it; awaited here, a client that keeps sending would
	// stall the connection until writeTimeout and be closed as idle.
	pinged := make(chan error, 1)
	pinging := false
	var poll <-chan time.Time
	if woken == nil {
		ticker := time.NewTicker(pollInterval)
		defer ticker.Stop()
		poll = ticker.C
	}
	var refresh <-chan time.Time
	if c.rung != nil {
		ticker := time.NewTicker(refreshInterval)
		defer ticker.Stop()
		refresh = ticker.C
	}
	var recheckCredential, credentialEnds <-chan time.Time
	if c.credential.Still != nil {
		every := c.h.CredentialEvery
		if every <= 0 {
			every = credentialRecheck
		}
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		recheckCredential = ticker.C
	}
	if !c.credential.Until.IsZero() {
		timer := time.NewTimer(time.Until(c.credential.Until))
		defer timer.Stop()
		credentialEnds = timer.C
	}
	for {
		select {
		case <-ctx.Done():
			return websocket.StatusGoingAway, ""
		case <-c.credential.Recheck:
			if c.credential.Still == nil {
				continue
			}
			checkCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := c.credential.Still(checkCtx)
			cancel()
			if err != nil {
				return closeUnauthenticated, credentialCode(err)
			}
		case <-recheckCredential:
			checkCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := c.credential.Still(checkCtx)
			cancel()
			if err != nil {
				return closeUnauthenticated, credentialCode(err)
			}
		case <-credentialEnds:
			return closeUnauthenticated, "access.token_expired"
		case <-closing:
			return websocket.StatusGoingAway, "draining"
		case err := <-failed:
			return c.ending(err)
		case raw := <-incoming:
			if err := c.receive(ctx, raw, relayID); err != nil {
				return c.ending(err)
			}
		case <-woken:
			if c.rung != nil {
				// Another change of the workspace: it may have taken the reader's access.
				if wait := accessRecheck - time.Since(c.checked); wait > 0 {
					if c.recheck == nil {
						c.recheck = time.After(wait)
					}
					continue
				}
			}
			if err := c.catchUp(ctx); err != nil {
				return c.ending(err)
			}
		case <-c.rung:
			if err := c.catchUp(ctx); err != nil {
				return c.ending(err)
			}
		case <-c.recheck:
			c.recheck = nil
			if err := c.catchUp(ctx); err != nil {
				return c.ending(err)
			}
		case <-refresh:
			if err := c.catchUp(ctx); err != nil {
				return c.ending(err)
			}
		case <-poll:
			if err := c.catchUp(ctx); err != nil {
				return c.ending(err)
			}
		case message := <-awareness:
			if err := c.write(ctx, message); err != nil {
				return c.ending(err)
			}
		case <-ping.C:
			if pinging {
				continue
			}
			pinging = true
			concurrency.Go(ctx, "realtime.ping", func(ctx context.Context) {
				pingCtx, cancel := context.WithTimeout(ctx, writeTimeout)
				defer cancel()
				pinged <- c.conn.Ping(pingCtx)
			})
		case err := <-pinged:
			pinging = false
			if err != nil {
				return c.ending(err)
			}
		}
	}
}

// start goes on from the generation's base: it hands out the snapshot and the log after it, ends the hand-out with 102, then asks a
// writer for what it holds.
func (c *connection) start(ctx context.Context, opened realtimeservice.Opened) error {
	if opened.Snapshot != nil {
		if err := c.write(ctx, SyncStep2(opened.Snapshot.State)); err != nil {
			return err
		}
		c.last = opened.Snapshot.UpToSeq
	}
	if err := c.send(ctx, opened.Updates); err != nil {
		return err
	}
	if opened.More {
		if err := c.catchUp(ctx); err != nil {
			return err
		}
	}
	if err := c.write(ctx, HandedOut(c.last)); err != nil {
		return err
	}
	if !c.writable {
		return nil
	}
	if err := c.write(ctx, SyncStep1()); err != nil {
		return err
	}
	if opened.Head.CompactionDue() {
		return c.askSnapshot(ctx)
	}
	return nil
}

// askSnapshot asks the writer for a snapshot up to what it holds: every place up to it handed out
// on this connection or written by it. Another writer's update not yet handed out stays after the
// snapshot, or every later opener would lose it behind a snapshot that never held it.
func (c *connection) askSnapshot(ctx context.Context) error {
	covered := c.last
	for c.own[covered+1] {
		covered++
	}
	c.asked = max(c.asked, covered)
	return c.write(ctx, CompactionDue(covered))
}

func (c *connection) read(ctx context.Context, incoming chan<- []byte, failed chan<- error) {
	for {
		readCtx, cancel := context.WithTimeout(ctx, idleTimeout)
		kind, data, err := c.conn.Read(readCtx)
		cancel()
		if err != nil {
			failed <- err
			return
		}
		if kind != websocket.MessageBinary {
			failed <- errMalformed
			return
		}
		select {
		case incoming <- data:
		case <-ctx.Done():
			return
		}
	}
}

// receive handles one message from the client.
func (c *connection) receive(ctx context.Context, raw []byte, relayID int64) error {
	message, err := Decode(raw)
	if err != nil {
		return err
	}
	switch {
	case message.Type == messageSync && message.Sync == syncStep1:
		// The client's state vector. The server keeps none to compare it with, and has handed out
		// the whole log already; the writer answers the server's empty one with the difference to
		// that log (SY-F).
		return nil
	case message.Type == messageSync && (message.Sync == syncStep2 || message.Sync == syncUpdate):
		if !c.writable {
			return shared.ErrForbidden.WithDetail("realtime.read_only")
		}
		if err := c.spend(len(message.Payload)); err != nil {
			return err
		}
		appended, err := c.h.Documents.Append(ctx, c.actor, c.ref, c.held, message.Payload)
		if coded := (*shared.Error)(nil); errors.As(err, &coded) && coded.DetailCode == "realtime.compaction_overdue" {
			// Not the connection's end: the writer's snapshot is its whole state, these words
			// included, and it lifts the refusal.
			c.signal(ctx, "refused")
			return c.askSnapshot(ctx)
		}
		if err != nil {
			return err
		}
		if appended.Overdue {
			c.signal(ctx, "overdue")
		}
		c.wrote(appended.Seq)
		if appended.CompactionDue {
			return c.askSnapshot(ctx)
		}
		return nil
	case message.Type == messageSeed && c.generations:
		return c.seed(ctx, message.Payload)
	case message.Type == messageSeedTooLarge && c.generations:
		if c.writable && !c.tooLarge {
			c.tooLarge = true
			c.signalSeed(ctx, "too_large")
		}
		return nil
	case message.Type == messageAwareness:
		if err := c.h.Documents.Relayable(message.Payload); err != nil {
			return err
		}
		stamped, err := c.h.Relay.Stamp(c.actor.TenantID, c.ref, relayID, c.actor.AccountID, c.writable, message.Payload)
		if err != nil || stamped == nil {
			return err
		}
		relayed := Awareness(stamped)
		c.h.Relay.Publish(c.actor.TenantID, c.ref, relayID, relayed)
		if c.h.Relay.Bus != nil {
			c.h.Relay.Bus.Publish(c.actor.TenantID, string(c.ref.Kind), c.ref.ID, relayID, relayed)
		}
		return nil
	case message.Type == messageCompact:
		if err := c.spend(len(message.Payload)); err != nil {
			return err
		}
		if message.Seq == 0 || message.Seq > uint64(c.asked) { //nolint:gosec // asked is never negative
			// Not asked for on this connection: it may name updates the writer never held.
			return nil
		}
		err := c.h.Documents.Compact(ctx, c.actor, c.ref, c.held, int64(message.Seq), message.Payload) //nolint:gosec // bounded by the head
		if errors.Is(err, shared.ErrVersionConflict) {
			// Another writer's snapshot came first; this one is not needed.
			return nil
		}
		if coded := (*shared.Error)(nil); errors.As(err, &coded) &&
			(coded.DetailCode == "realtime.snapshot_incomplete" || coded.DetailCode == "realtime.snapshot_unreadable") {
			// Not stored, and not the connection's end: the writer's updates still reach the log,
			// and the next request asks again. Counted, since the log grows meanwhile (A-24).
			c.signal(ctx, "incomplete")
			return nil
		}
		return err
	}
	return nil
}

// seed stores a writer's seed of the generation and tells it so.
func (c *connection) seed(ctx context.Context, state []byte) error {
	if !c.writable {
		return shared.ErrForbidden.WithDetail("realtime.read_only")
	}
	if err := c.spend(len(state)); err != nil {
		return err
	}
	seq, err := c.h.Documents.Seed(ctx, c.actor, c.ref, c.held, state)
	if err != nil {
		if errors.Is(err, shared.ErrConflict) || errors.Is(err, shared.ErrValidation) {
			c.signalSeed(ctx, "refused")
		}
		return err
	}
	c.signalSeed(ctx, "stored")
	c.wrote(seq)
	return c.write(ctx, Seeded())
}

// wrote marks a place as this connection's own. Where nothing of another writer's lies between, it
// is also the newest place the client holds. An update of nothing has no place.
func (c *connection) wrote(seq int64) {
	if seq == 0 {
		return
	}
	c.held = max(c.held, 0)
	c.own[seq] = true
	for c.own[c.last+1] {
		c.last++
		delete(c.own, c.last)
	}
}

func (c *connection) signalSeed(ctx context.Context, outcome string) {
	if c.h.Signals != nil {
		c.h.Signals.DocumentSeed(ctx, outcome)
	}
}

func (c *connection) signal(ctx context.Context, outcome string) {
	if c.h.Signals != nil {
		c.h.Signals.DocumentBacklog(ctx, outcome)
	}
}

// catchUp hands out what was appended since the last update this connection knows of, its own
// updates excepted. The service asks for read access again each time.
func (c *connection) catchUp(ctx context.Context) error {
	c.checked = time.Now()
	for {
		caught, err := c.h.Documents.Since(ctx, c.actor, c.ref, c.held, c.last)
		if err != nil {
			return err
		}
		if err := c.takeUp(caught.Head); err != nil {
			return err
		}
		if caught.Snapshot != nil {
			if err := c.write(ctx, SyncStep2(caught.Snapshot.State)); err != nil {
				return err
			}
			c.last = caught.Snapshot.UpToSeq
			maps.DeleteFunc(c.own, func(seq int64, _ bool) bool { return seq <= c.last })
		}
		if err := c.send(ctx, caught.Updates); err != nil {
			return err
		}
		if len(caught.Updates) < domain.MaxOpenUpdates {
			return nil
		}
	}
}

// takeUp notes the generation of a document that had no row when the connection opened. A drawn one
// reaches here only as the document's first, so a reader, who was handed nothing yet, goes on under
// it. A writer does not: words of its own document may be on their way, and are of no generation.
func (c *connection) takeUp(head domain.Head) error {
	if c.held != domain.Unwritten || !head.Exists {
		return nil
	}
	if head.Generation != 0 && c.writable {
		return realtimeservice.GenerationMoved(head)
	}
	c.held = head.Generation
	return nil
}

func (c *connection) send(ctx context.Context, updates []domain.Update) error {
	for _, update := range updates {
		c.last = update.Seq
		if c.own[update.Seq] {
			delete(c.own, update.Seq)
			continue
		}
		if err := c.write(ctx, SyncUpdate(update.Data)); err != nil {
			return err
		}
	}
	return nil
}

func (c *connection) write(ctx context.Context, message []byte) error {
	writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return c.conn.Write(writeCtx, websocket.MessageBinary, message)
}

func (h Handler) subscribeDocument(actor appshared.ActorContext, ref domain.Ref) (<-chan struct{}, func()) {
	if h.DocumentWakeups == nil {
		return nil, func() {}
	}
	return h.DocumentWakeups.SubscribeDocument(actor.TenantID, string(ref.Kind), ref.ID)
}

func (c *connection) subscribe() (<-chan struct{}, func()) {
	if c.h.Wakeups == nil {
		return nil, func() {}
	}
	return c.h.Wakeups.Subscribe(c.actor.TenantID)
}

// ending turns why a connection ends into its close code: the client is told a refusal by its
// code, a malformed or oversized message as a policy violation, and anything else as an error on
// this side. The reason is a message code, never a sentence (rule 8).
func (c *connection) ending(err error) (websocket.StatusCode, string) {
	var coded *shared.Error
	var tooFast errTooFast
	switch {
	case errors.As(err, &tooFast):
		return closeTooFast, tooFastCode + ":" + strconv.Itoa(int(math.Ceil(tooFast.wait.Seconds())))
	case websocket.CloseStatus(err) != -1:
		return websocket.StatusNormalClosure, ""
	case errors.Is(err, context.Canceled):
		return websocket.StatusGoingAway, ""
	case errors.Is(err, context.DeadlineExceeded):
		return websocket.StatusPolicyViolation, "realtime.idle"
	case errors.As(err, &coded) && coded.DetailCode == movedCode:
		reason := movedCode + ":" + coded.Params["cause"]
		if !c.announced {
			return closeForbidden, reason
		}
		return closeMoved, reason
	case errors.Is(err, shared.ErrForbidden):
		return closeForbidden, detailOf(err)
	case errors.Is(err, shared.ErrNotFound):
		return closeNotFound, detailOf(err)
	case errors.Is(err, errMalformed), errors.Is(err, shared.ErrValidation):
		return websocket.StatusPolicyViolation, detailOf(err)
	case errors.As(err, &coded):
		return websocket.StatusInternalError, coded.DetailCode
	}
	return websocket.StatusInternalError, ""
}

// credentialCode is why a held credential no longer counts: the authentication's own code, or a
// revoked credential for anything else - a database that did not answer closes the connection too,
// and the client reconnects through a fresh authentication.
func credentialCode(err error) string {
	var coded *shared.Error
	if errors.As(err, &coded) && errors.Is(err, shared.ErrUnauthenticated) {
		return coded.DetailCode
	}
	return "access.token_revoked"
}

func detailOf(err error) string {
	var coded *shared.Error
	if errors.As(err, &coded) {
		return coded.DetailCode
	}
	return "realtime.message_malformed"
}
