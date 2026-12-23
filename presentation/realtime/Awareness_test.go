// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var (
	alice     = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a001")
	bob       = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000a002")
	elsewhere = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000b009")
)

// state is one entry of an awareness message: a client, its clock and its state, nil for a removal.
type state struct {
	client uint64
	clock  uint64
	fields map[string]any
}

func awarenessOf(t testing.TB, states ...state) []byte {
	t.Helper()
	out := appendUvarint(nil, uint64(len(states)))
	for _, s := range states {
		raw := []byte("null")
		if s.fields != nil {
			var err error
			if raw, err = json.Marshal(s.fields); err != nil {
				t.Fatal(err)
			}
		}
		out = appendBytes(appendUvarint(appendUvarint(out, s.client), s.clock), raw)
	}
	return out
}

// statesIn reads a relayed message back: each client's state, nil for a removal.
func statesIn(t *testing.T, payload []byte) map[uint64]map[string]any {
	t.Helper()
	entries, err := decodeAwareness(payload)
	if err != nil {
		t.Fatalf("the relayed message does not decode: %v", err)
	}
	out := map[uint64]map[string]any{}
	for _, entry := range entries {
		var fields map[string]any
		if err := json.Unmarshal(entry.state, &fields); err != nil {
			t.Fatal(err)
		}
		out[entry.client] = fields
	}
	return out
}

// UC-CNV-05 check 7: a reader who says it writes is not taken for a writer by the others.
func TestAReadersWritesDoesNotArrive(t *testing.T) {
	docs := &documents{writable: false}
	server, _ := serving(t, docs)
	reader, other := dial(t, server), dial(t, server)
	for _, conn := range []*websocket.Conn{reader, other} {
		handedOut(t, conn, docs.writable)
	}

	send(t, reader, Awareness(awarenessOf(t, state{client: 7, clock: 1, fields: map[string]any{"name": "R", "writes": 2}})))

	got, err := Decode(next(t, other))
	if err != nil {
		t.Fatal(err)
	}
	relayed := statesIn(t, got.Payload)[7]
	if _, ok := relayed["writes"]; ok {
		t.Errorf("a reader's writes arrived: %v", relayed)
	}
	if relayed["name"] != "R" {
		t.Errorf("the reader's state lost its name: %v", relayed)
	}
}

// A malformed state ends the connection with its code, and the code is all the refusal carries
// (rule 10): nothing of the state is in it.
func TestAMalformedAwarenessStateIsRefusedByItsCode(t *testing.T) {
	docs := &documents{writable: true}
	server, _ := serving(t, docs)
	conn := dial(t, server)
	handedOut(t, conn, docs.writable)

	secret := "Ana's private cursor"
	malformed := appendBytes(appendUvarint(appendUvarint(appendUvarint(nil, 1), 7), 1), []byte(secret))
	send(t, conn, Awareness(malformed))

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, _, err := conn.Read(ctx)
	var closed websocket.CloseError
	if !errors.As(err, &closed) || closed.Code != websocket.StatusPolicyViolation || closed.Reason != "realtime.awareness_invalid" {
		t.Fatalf("closed with %v, want 1008 realtime.awareness_invalid", err)
	}

	_, refusal := NewRelay().Stamp(tenant, doc, 1, alice, true, malformed)
	if refusal == nil || strings.Contains(refusal.Error(), "cursor") {
		t.Errorf("the refusal %v carries the state", refusal)
	}
}

func TestAWritersWritesIsCappedAtTheSavedSceneVersion(t *testing.T) {
	relayed, err := NewRelay().Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 7, clock: 1, fields: map[string]any{"writes": 9}}))
	if err != nil {
		t.Fatal(err)
	}
	got := statesIn(t, relayed)[7]
	if got["writes"] != float64(2) || got["account"] != alice.String() {
		t.Errorf("stamped %v, want writes 2 and alice's account", got)
	}
}

func TestAConnectionOwnsAtMost32Identifiers(t *testing.T) {
	relay := NewRelay()
	for client := range uint64(MaxOwnedClients) {
		if relayed, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: client, clock: 1, fields: map[string]any{}})); err != nil || relayed == nil {
			t.Fatalf("identifier %d not relayed: %v", client, err)
		}
	}
	relayed, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 99, clock: 1, fields: map[string]any{}}))
	if err != nil || relayed != nil {
		t.Errorf("the 33rd identifier was relayed: %v, %v", relayed, err)
	}
}

// Cross-tenant: an identifier owned in one workspace is unknown in another, and each is stamped
// with its own workspace's owner.
func TestOwnersOfTwoWorkspacesNeverMeet(t *testing.T) {
	relay := NewRelay()
	if _, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 7, clock: 1, fields: map[string]any{}})); err != nil {
		t.Fatal(err)
	}
	there, err := relay.Stamp(elsewhere, doc, 2, bob, false, awarenessOf(t, state{client: 7, clock: 1, fields: map[string]any{}}))
	if err != nil || there == nil || statesIn(t, there)[7]["account"] != bob.String() {
		t.Fatalf("the other workspace's identifier was stamped %v (%v)", there, err)
	}
	here, err := relay.Stamp(tenant, doc, 3, bob, false, awarenessOf(t, state{client: 9, clock: 1, fields: map[string]any{}}, state{client: 7, clock: 2, fields: map[string]any{"writes": 2}}))
	if err != nil {
		t.Fatal(err)
	}
	if got := statesIn(t, here)[7]; got["account"] != alice.String() || got["writes"] != nil {
		t.Errorf("alice's identifier was relayed as %v in her own workspace, want her own state", got)
	}
}

// Clients relay each other's states (brief 7.4): an entry another connection owns carries its
// owner's own last state and clock, whatever the relaying connection wrote; an unowned one is
// dropped, and so is a removal of it.
func TestARelayedStateIsTheOwnersOwn(t *testing.T) {
	relay := NewRelay()
	if _, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 7, clock: 5, fields: map[string]any{
		"name": "Alice", "writes": 2, "summon": map[string]any{"seq": 1},
	}})); err != nil {
		t.Fatal(err)
	}
	relayed, err := relay.Stamp(tenant, doc, 2, bob, false, awarenessOf(t,
		state{client: 8, clock: 1, fields: map[string]any{"name": "Bob", "writes": 2}},
		state{client: 7, clock: 999, fields: map[string]any{
			"name": "Alice", "writes": 2, "summon": map[string]any{"seq": 2},
			"view": map[string]any{"x": 1e6, "y": 1e6, "zoom": 4},
		}},
		state{client: 5, clock: 1, fields: map[string]any{"writes": 2}},
		state{client: 4, clock: 3},
	))
	if err != nil {
		t.Fatal(err)
	}
	got := statesIn(t, relayed)
	if own := got[8]; own["account"] != bob.String() || own["writes"] != nil {
		t.Errorf("the sender's own state was stamped %v", own)
	}
	theirs := got[7]
	if theirs["account"] != alice.String() || theirs["view"] != nil || theirs["summon"].(map[string]any)["seq"] != float64(1) {
		t.Errorf("bob relayed alice's identifier as %v, want her own last state", theirs)
	}
	if clock := clockIn(t, relayed, 7); clock != 5 {
		t.Errorf("alice's state was relayed at clock %d, want her own 5", clock)
	}
	if _, ok := got[5]; ok {
		t.Errorf("an unowned state was relayed: %v", got[5])
	}
	if removal, ok := got[4]; ok {
		t.Errorf("the removal of an unowned identifier was relayed: %v", removal)
	}
}

// A removal of an identifier another connection owns is not relayed: only its owner removes it.
func TestAnotherConnectionsIdentifierIsNotRemovedByARelay(t *testing.T) {
	relay := NewRelay()
	if _, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 7, clock: 5, fields: map[string]any{"name": "Alice"}})); err != nil {
		t.Fatal(err)
	}
	relayed, err := relay.Stamp(tenant, doc, 2, bob, false, awarenessOf(t, state{client: 8, clock: 2, fields: map[string]any{}}, state{client: 7, clock: 5000}))
	if err != nil {
		t.Fatal(err)
	}
	if removal, ok := statesIn(t, relayed)[7]; ok {
		t.Errorf("bob's removal of alice's identifier was relayed: %v", removal)
	}
	if relayed, _ := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 7, clock: 6})); relayed == nil {
		t.Error("alice's own removal was not relayed")
	}
}

// A removal goes out only from the identifier's owner. One of an identifier nobody here owns -
// released within its hold, or owned on another process - would go out at the sender's clock, and
// a huge clock hides the owner's later states from every receiver.
func TestARemovalIsRelayedOnlyFromItsOwner(t *testing.T) {
	relay := NewRelay()
	send := func(conn int64, account shared.ID, states ...state) map[uint64]map[string]any {
		t.Helper()
		relayed, err := relay.Stamp(tenant, doc, conn, account, false, awarenessOf(t, states...))
		if err != nil {
			t.Fatal(err)
		}
		if relayed == nil {
			return nil
		}
		return statesIn(t, relayed)
	}
	m, _, _ := relay.Join(tenant, doc)
	if got := send(m, bob, state{client: 7, clock: 1 << 40}); got != nil {
		t.Errorf("a removal of an identifier nobody owns here went out as the sender's own: %v", got)
	}
	if _, ok := send(m, bob, state{client: 8, clock: 1, fields: map[string]any{}}, state{client: 9, clock: 1 << 40})[9]; ok {
		t.Error("a relayed removal of an identifier nobody owns here went out")
	}
	a, _, leaveA := relay.Join(tenant, doc)
	send(a, alice, state{client: 7, clock: 3, fields: map[string]any{"name": "Alice"}})
	if got := send(m, bob, state{client: 7, clock: 1 << 40}); got != nil {
		t.Errorf("another account's removal of a live identifier went out: %v", got)
	}
	leaveA()
	got := send(m, bob, state{client: 8, clock: 2, fields: map[string]any{}}, state{client: 7, clock: 1 << 40}, state{client: 7, clock: 9, fields: map[string]any{}})
	if _, ok := got[7]; ok {
		t.Errorf("a removal or a state of an identifier held for its owner went out: %v", got[7])
	}
	if got := send(m, bob, state{client: 7, clock: 1 << 40}); got != nil {
		t.Errorf("another account's removal of a held identifier went out: %v", got)
	}
	a2, _, _ := relay.Join(tenant, doc)
	relayed, err := relay.Stamp(tenant, doc, a2, alice, true, awarenessOf(t, state{client: 7, clock: 4, fields: map[string]any{"name": "Alice"}}))
	if err != nil || relayed == nil || clockIn(t, relayed, 7) != 4 {
		t.Fatalf("alice's reconnect was not relayed at her clock: %v", err)
	}
	if got := send(a2, alice, state{client: 7, clock: 5}); got == nil || got[7] != nil {
		t.Errorf("alice's own removal did not go out: %v", got)
	}
}

// A newcomer learns who is present: each one present answers with its own state first and the
// newcomer's beside it, so the newcomer reads that it is known and answers nothing back.
func TestANewcomerLearnsWhoIsPresent(t *testing.T) {
	relay := NewRelay()
	present, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 7, clock: 3, fields: map[string]any{"name": "Alice"}}))
	if err != nil || present == nil {
		t.Fatalf("alice's state was not relayed: %v", err)
	}
	if _, err := relay.Stamp(tenant, doc, 2, bob, false, awarenessOf(t, state{client: 8, clock: 1, fields: map[string]any{"name": "Bob"}})); err != nil {
		t.Fatal(err)
	}
	answer, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t,
		state{client: 7, clock: 3, fields: map[string]any{"name": "Alice"}},
		state{client: 8, clock: 1, fields: map[string]any{"name": "Bob"}},
	))
	if err != nil {
		t.Fatal(err)
	}
	got := statesIn(t, answer)
	if got[7]["name"] != "Alice" || got[7]["account"] != alice.String() {
		t.Errorf("the newcomer did not learn alice is present: %v", got)
	}
	if got[8]["name"] != "Bob" || got[8]["account"] != bob.String() || clockIn(t, answer, 8) != 1 {
		t.Errorf("the newcomer's own state did not come back as its own: %v", got)
	}
}

// clockIn reads one client's clock from a relayed message.
func clockIn(t *testing.T, payload []byte, client uint64) uint64 {
	t.Helper()
	entries, err := decodeAwareness(payload)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.client == client {
			return entry.clock
		}
	}
	t.Fatalf("no entry for %d", client)
	return 0
}

// Brief 7.5: a client keeps its identifier across a reconnect; the same account's new connection
// takes it over, another account's claim is refused.
func TestTheSameAccountsReconnectTakesItsIdentifierOver(t *testing.T) {
	relay := NewRelay()
	claim := func(conn int64, account shared.ID, writable bool) []byte {
		relayed, err := relay.Stamp(tenant, doc, conn, account, writable, awarenessOf(t, state{client: 7, clock: uint64(conn), fields: map[string]any{"writes": 2}}))
		if err != nil {
			t.Fatal(err)
		}
		return relayed
	}
	claim(1, alice, true)
	if relayed := claim(2, alice, false); relayed == nil || statesIn(t, relayed)[7]["writes"] != nil {
		t.Errorf("the same account's reconnect did not take the identifier over: %v", relayed)
	}
	if relayed := claim(3, bob, true); relayed != nil {
		t.Errorf("another account's claim was relayed: %v", statesIn(t, relayed))
	}
}

// The identifier of a connection that left stays its account's for the read deadline, so another
// account cannot take it before the same client reconnects with it; past the deadline it is free.
func TestALeftIdentifierWaitsForItsOwnersReconnect(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	relay := NewRelay()
	relay.clock = func() time.Time { return now }
	claim := func(conn int64, account shared.ID, clock uint64) []byte {
		relayed, err := relay.Stamp(tenant, doc, conn, account, true, awarenessOf(t, state{client: 7, clock: clock, fields: map[string]any{"name": "N"}}))
		if err != nil {
			t.Fatal(err)
		}
		return relayed
	}
	a, _, leaveA := relay.Join(tenant, doc)
	claim(a, alice, 1)
	m, _, _ := relay.Join(tenant, doc)
	leaveA()
	if relayed := claim(m, bob, 2); relayed != nil {
		t.Errorf("bob took alice's identifier in the gap: %v", statesIn(t, relayed))
	}
	a2, _, leaveA2 := relay.Join(tenant, doc)
	if relayed := claim(a2, alice, 3); relayed == nil || statesIn(t, relayed)[7]["account"] != alice.String() {
		t.Errorf("alice's reconnect was not relayed as hers: %v", relayed)
	}
	leaveA2()
	now = now.Add(idleTimeout)
	if relayed := claim(m, bob, 4); relayed == nil || statesIn(t, relayed)[7]["account"] != bob.String() {
		t.Errorf("the identifier was not free past the read deadline: %v", relayed)
	}
}

// One decode and encode per message (security-performance.md §5, "Budgets"): a writer's state
// of a moving pointer, as a board sends about twenty a second.
func BenchmarkTheRelaysStamp(b *testing.B) {
	relay := NewRelay()
	payload := awarenessOf(b, state{client: 1234567, clock: 42, fields: map[string]any{
		"name": "Ana Example", "writes": 2, "cursor": map[string]any{"x": 1234.5, "y": 678.25},
		"view": map[string]any{"x": -100, "y": 250, "zoom": 1.25}, "colour": "teal",
	}})
	b.ReportAllocs()
	for b.Loop() {
		if _, err := relay.Stamp(tenant, doc, 1, alice, true, payload); err != nil {
			b.Fatal(err)
		}
	}
}

// A leave among many documents' owners costs its own document's rows and the released rows past
// their hold, not every row of the process: a drain of N connections is not O(N²) under the
// relay's lock.
func BenchmarkALeaveAmongManyDocuments(b *testing.B) {
	relay := NewRelay()
	claim := awarenessOf(b, state{client: 1, clock: 1, fields: map[string]any{"name": "N"}})
	for i := range 10_000 {
		ref := doc
		ref.ID = shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-%012d", i))
		conn, _, _ := relay.Join(tenant, ref)
		if _, err := relay.Stamp(tenant, ref, conn, alice, true, claim); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		conn, _, leave := relay.Join(tenant, doc)
		if _, err := relay.Stamp(tenant, doc, conn, alice, true, claim); err != nil {
			b.Fatal(err)
		}
		leave()
	}
}

// A released row is forgotten past its hold by any later leave, whatever document it was of.
func TestReleasedRowsAreForgottenPastTheirHold(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	relay := NewRelay()
	relay.clock = func() time.Time { return now }
	a, _, leaveA := relay.Join(tenant, doc)
	if _, err := relay.Stamp(tenant, doc, a, alice, true, awarenessOf(t, state{client: 7, clock: 1, fields: map[string]any{}})); err != nil {
		t.Fatal(err)
	}
	leaveA()
	now = now.Add(idleTimeout)
	other := doc
	other.ID = elsewhere
	_, _, leave := relay.Join(tenant, other)
	leave()
	if len(relay.owners) != 0 || len(relay.released) != 0 {
		t.Errorf("released rows outlived their hold: %d tables, %d released", len(relay.owners), len(relay.released))
	}
}
