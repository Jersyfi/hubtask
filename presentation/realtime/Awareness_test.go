// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"context"
	"encoding/json"
	"errors"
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
	if got := statesIn(t, here)[7]; got["account"] != alice.String() || got["writes"] != float64(2) {
		t.Errorf("alice's identifier was stamped %v in her own workspace", got)
	}
}

// Clients relay each other's states (brief 7.4): an entry is stamped from its owner's row, an
// unowned one is dropped, a removal is kept.
func TestARelayedStateIsStampedFromItsOwner(t *testing.T) {
	relay := NewRelay()
	if _, err := relay.Stamp(tenant, doc, 1, alice, true, awarenessOf(t, state{client: 7, clock: 1, fields: map[string]any{"writes": 2}})); err != nil {
		t.Fatal(err)
	}
	relayed, err := relay.Stamp(tenant, doc, 2, bob, false, awarenessOf(t,
		state{client: 8, clock: 1, fields: map[string]any{"writes": 2}},
		state{client: 7, clock: 1, fields: map[string]any{"writes": 2}},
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
	if theirs := got[7]; theirs["account"] != alice.String() || theirs["writes"] != float64(2) {
		t.Errorf("alice's state relayed by bob was stamped %v", theirs)
	}
	if _, ok := got[5]; ok {
		t.Errorf("an unowned state was relayed: %v", got[5])
	}
	if removal, ok := got[4]; !ok || removal != nil {
		t.Errorf("the removal was not kept as a removal: %v", got)
	}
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
	// An identifier whose connection left is free again.
	left, _, leave := relay.Join(tenant, doc)
	if relayed, _ := relay.Stamp(tenant, doc, left, bob, true, awarenessOf(t, state{client: 11, clock: 1, fields: map[string]any{}})); relayed == nil {
		t.Fatal("a fresh identifier was not claimed")
	}
	leave()
	if relayed, _ := relay.Stamp(tenant, doc, 9, alice, true, awarenessOf(t, state{client: 11, clock: 2, fields: map[string]any{}})); relayed == nil || statesIn(t, relayed)[11]["account"] != alice.String() {
		t.Errorf("the identifier of a connection that left was not free: %v", relayed)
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
