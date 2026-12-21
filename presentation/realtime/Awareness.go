// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"encoding/json"

	domain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// MaxOwnedClients is how many awareness client identifiers one connection may own: a device holds
// one per open document, a few tabs of the same person a few more.
const MaxOwnedClients = 32

// owner is the connection an awareness client identifier belongs to, with the account and the
// right its state is stamped with: the right is the service's answer at opening (rule 2).
type owner struct {
	conn     int64
	account  shared.ID
	writable bool
}

// awarenessEntry is one client's state in an awareness message: its identifier, its clock and its
// state as JSON, `null` for a removal.
type awarenessEntry struct {
	client uint64
	clock  uint64
	state  []byte
}

func awarenessInvalid() error {
	return shared.ErrValidation.WithDetail("realtime.awareness_invalid")
}

// Stamp reads an awareness message a connection sent and answers it as the others receive it:
// every state stamped with its owner's account, `writes` kept only for an owner that may write
// and capped at the scene version this server saves. Clients relay each other's states, so an
// entry is stamped from its identifier's owner, never from the connection that relays it (C-108).
// The first entry is the sender's own: unowned, it is claimed for the sender while it owns fewer
// than MaxOwnedClients; owned by another connection of the same account - a reconnect - it is
// taken over; owned by another account, it is dropped. Any later entry without an owner is
// dropped. A removal is kept as a removal. Nil answers that nothing is left to relay.
func (r *Relay) Stamp(tenant shared.ID, ref domain.Ref, from int64, account shared.ID, writable bool, payload []byte) ([]byte, error) {
	entries, err := decodeAwareness(payload)
	if err != nil {
		return nil, err
	}
	owners := r.ownersOf(tenant, ref, from, account, writable, entries)
	kept := uint64(0)
	var body []byte
	for i, entry := range entries {
		state := entry.state
		if string(state) != "null" {
			o, ok := owners[i]
			if !ok {
				continue
			}
			if state, err = stampState(state, o); err != nil {
				return nil, err
			}
		}
		kept++
		body = appendUvarint(body, entry.client)
		body = appendUvarint(body, entry.clock)
		body = appendBytes(body, state)
	}
	if kept == 0 {
		return nil, nil
	}
	return append(appendUvarint(make([]byte, 0, len(body)+4), kept), body...), nil
}

// ownersOf answers the owner of each entry that has one, claiming and taking over as Stamp says.
func (r *Relay) ownersOf(tenant shared.ID, ref domain.Ref, from int64, account shared.ID, writable bool, entries []awarenessEntry) map[int]owner {
	key := relayKey{tenant: tenant, ref: ref}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.owners == nil {
		r.owners = map[relayKey]map[uint64]owner{}
	}
	table := r.owners[key]
	if table == nil {
		table = map[uint64]owner{}
		r.owners[key] = table
	}
	found := map[int]owner{}
	for i, entry := range entries {
		row, ok := table[entry.client]
		if i == 0 && ok && row.conn != from && row.account != account {
			// Another person's identifier claimed as one's own: refused.
			continue
		}
		if i == 0 && (!ok || row.conn != from) {
			if ownedBy(table, from) >= MaxOwnedClients {
				continue
			}
			row, ok = owner{conn: from, account: account, writable: writable}, true
			table[entry.client] = row
		}
		if ok {
			found[i] = row
		}
	}
	return found
}

func ownedBy(table map[uint64]owner, conn int64) int {
	n := 0
	for _, row := range table {
		if row.conn == conn {
			n++
		}
	}
	return n
}

// release drops the identifiers a connection owned; the caller holds r.mu.
func (r *Relay) release(key relayKey, conn int64) {
	table := r.owners[key]
	for client, row := range table {
		if row.conn == conn {
			delete(table, client)
		}
	}
	if len(table) == 0 {
		delete(r.owners, key)
	}
}

func decodeAwareness(payload []byte) ([]awarenessEntry, error) {
	count, rest, err := readUvarint(payload)
	// Each entry takes three bytes at least, so a count beyond them is a lie.
	if err != nil || count == 0 || count > uint64(len(rest))/3 {
		return nil, awarenessInvalid()
	}
	entries := make([]awarenessEntry, 0, count)
	for range count {
		var entry awarenessEntry
		if entry.client, rest, err = readUvarint(rest); err != nil {
			return nil, awarenessInvalid()
		}
		if entry.clock, rest, err = readUvarint(rest); err != nil {
			return nil, awarenessInvalid()
		}
		if entry.state, rest, err = readBytes(rest); err != nil {
			return nil, awarenessInvalid()
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

// stampState sets the owner's account and right on one state; a state that is not a JSON object
// is refused.
func stampState(state []byte, o owner) ([]byte, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(state, &fields); err != nil || fields == nil {
		return nil, awarenessInvalid()
	}
	fields["account"], _ = json.Marshal(o.account.String())
	if raw, ok := fields["writes"]; ok {
		var version float64
		switch {
		case !o.writable || json.Unmarshal(raw, &version) != nil:
			delete(fields, "writes")
		case version > whiteboard.LatestSceneVersion:
			fields["writes"], _ = json.Marshal(whiteboard.LatestSceneVersion)
		}
	}
	return json.Marshal(fields)
}
