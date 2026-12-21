// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"encoding/json"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// MaxOwnedClients is how many awareness client identifiers one connection may own: a device holds
// one per open document, a few tabs of the same person a few more.
const MaxOwnedClients = 32

// owner is the connection an awareness client identifier belongs to, with the account and the
// right its state is stamped with: the right is the service's answer at opening (rule 2). It
// holds the owner's last own state, stamped, which is what a relay of the identifier carries.
// A released row (conn 0) stays the account's until `until`, so nobody else takes the
// identifier in the gap before the same client reconnects with it.
type owner struct {
	conn     int64
	account  shared.ID
	writable bool
	clock    uint64
	state    []byte
	until    time.Time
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

func isRemoval(state []byte) bool { return string(state) == "null" }

// Stamp reads an awareness message a connection sent and answers it as the others receive it:
// every state stamped with its owner's account, `writes` kept only for an owner that may write
// and capped at the scene version this server saves. The first entry is the sender's own:
// unowned, it is claimed for the sender while it owns fewer than MaxOwnedClients; owned by the
// same account - a reconnect - it is taken over; owned by another account, live or released
// within its read deadline, it is dropped. Clients relay each other's states, but a later entry
// owned by another connection carries that owner's last own state and clock, never the relayed
// bytes (offline-sync.md §13). Only an identifier's owner removes it: any other removal is dropped,
// as is a later entry without a live owner. Nil answers that nothing is left to relay.
func (r *Relay) Stamp(tenant shared.ID, ref domain.Ref, from int64, account shared.ID, writable bool, payload []byte) ([]byte, error) {
	entries, err := decodeAwareness(payload)
	if err != nil {
		return nil, err
	}
	// Stamped as the sender's before the lock; an entry another connection owns is replaced.
	sender := owner{account: account, writable: writable}
	for i := range entries {
		if !isRemoval(entries[i].state) {
			if entries[i].state, err = stampState(entries[i].state, sender); err != nil {
				return nil, err
			}
		}
	}
	kept := r.resolve(tenant, ref, from, account, writable, entries)
	if len(kept) == 0 {
		return nil, nil
	}
	body := appendUvarint(nil, uint64(len(kept)))
	for _, entry := range kept {
		body = appendBytes(appendUvarint(appendUvarint(body, entry.client), entry.clock), entry.state)
	}
	return body, nil
}

// resolve answers the entries as they are relayed, claiming, taking over and keeping the
// sender's own states as Stamp says.
func (r *Relay) resolve(tenant shared.ID, ref domain.Ref, from int64, account shared.ID, writable bool, entries []awarenessEntry) []awarenessEntry {
	key := relayKey{tenant: tenant, ref: ref}
	now := r.now()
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
	kept := make([]awarenessEntry, 0, len(entries))
	for i, entry := range entries {
		row, ok := table[entry.client]
		if ok && row.conn == 0 && !now.Before(row.until) {
			delete(table, entry.client)
			row, ok = owner{}, false
		}
		if i == 0 && (!ok || row.conn != from) {
			if isRemoval(entry.state) {
				// A removal claims nothing: at the sender's clock it would hide the owner's later
				// states, here or on another process.
				continue
			}
			if ok && row.account != account {
				// Another person's identifier claimed as one's own: refused.
				continue
			}
			if ownedBy(table, from) >= MaxOwnedClients {
				continue
			}
			row, ok = owner{conn: from, account: account, writable: writable}, true
		}
		switch {
		case ok && row.conn == from:
			row.clock, row.state = entry.clock, entry.state
			table[entry.client] = row
			kept = append(kept, entry)
		case ok && row.conn != 0:
			// Another connection's identifier: its own last state, whoever relays it.
			if row.state != nil && !isRemoval(entry.state) {
				kept = append(kept, awarenessEntry{client: entry.client, clock: row.clock, state: row.state})
			}
		}
	}
	return kept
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

// releasedRow names an owner row released until its hold ends.
type releasedRow struct {
	key    relayKey
	client uint64
	until  time.Time
}

// release keeps the identifiers a connection owned as its account's until the read deadline,
// and forgets the released rows past it, oldest first; the caller holds r.mu.
func (r *Relay) release(key relayKey, conn int64) {
	now := r.now()
	until := now.Add(idleTimeout)
	for client, row := range r.owners[key] {
		if row.conn == conn {
			r.owners[key][client] = owner{account: row.account, until: until}
			r.released = append(r.released, releasedRow{key: key, client: client, until: until})
		}
	}
	ended := 0
	for _, gone := range r.released {
		if now.Before(gone.until) {
			break
		}
		ended++
		// A row taken over or released again since is not this one.
		if row, ok := r.owners[gone.key][gone.client]; ok && row.conn == 0 && row.until.Equal(gone.until) {
			delete(r.owners[gone.key], gone.client)
		}
		if len(r.owners[gone.key]) == 0 {
			delete(r.owners, gone.key)
		}
	}
	r.released = r.released[ended:]
	if len(r.owners[key]) == 0 {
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
