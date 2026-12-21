// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package realtime

import (
	"sync"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// relayBuffer is how many awareness messages a slow reader may fall behind by before the next is
// dropped for it. Awareness is the latest cursor, not a log: a dropped one is replaced by the next.
const relayBuffer = 16

// Relay hands awareness from one connection to the other connections of the same document in this
// process, and through Bus to those on the other processes (offline-sync.md §13). Awareness is
// never stored.
type Relay struct {
	mu     sync.Mutex
	next   int64
	joined map[relayKey]map[int64]chan []byte
	// owners is each document's owner table: which connection owns an awareness client
	// identifier, with the account and the right its states are stamped with (Stamp).
	owners map[relayKey]map[uint64]owner
	// released lists the released owner rows in the order their hold ends, which is the order
	// they were released in: a leave forgets the ended ones without walking every table.
	released []releasedRow
	// Bus carries awareness to the other processes; nil keeps it in this one.
	Bus AwarenessBus
	// clock is the time a released identifier is held by; nil is the wall clock.
	clock func() time.Time
}

func (r *Relay) now() time.Time {
	if r.clock != nil {
		return r.clock()
	}
	return time.Now()
}

// AwarenessBus relays a document's awareness to its connections on the other processes, best
// effort: a message lost is replaced by the next. Publish never blocks; the bus keeps the newest
// message of each connection (from) and sends them together.
type AwarenessBus interface {
	Publish(tenantID shared.ID, kind string, documentID shared.ID, from int64, message []byte)
}

// Deliver hands a message another process relayed to every reader of the document here.
func (r *Relay) Deliver(tenant shared.ID, kind string, documentID shared.ID, message []byte) {
	r.Publish(tenant, domain.Ref{Kind: domain.Kind(kind), ID: documentID}, 0, message)
}

type relayKey struct {
	tenant shared.ID
	ref    domain.Ref
}

// NewRelay answers an empty relay.
func NewRelay() *Relay { return &Relay{joined: map[relayKey]map[int64]chan []byte{}} }

// Join adds a connection to the document's readers; leave takes it out again and may be called
// more than once.
func (r *Relay) Join(tenant shared.ID, ref domain.Ref) (id int64, messages <-chan []byte, leave func()) {
	key := relayKey{tenant: tenant, ref: ref}
	inbox := make(chan []byte, relayBuffer)
	r.mu.Lock()
	r.next++
	id = r.next
	if r.joined[key] == nil {
		r.joined[key] = map[int64]chan []byte{}
	}
	r.joined[key][id] = inbox
	r.mu.Unlock()

	var once sync.Once
	return id, inbox, func() {
		once.Do(func() {
			r.mu.Lock()
			defer r.mu.Unlock()
			delete(r.joined[key], id)
			if len(r.joined[key]) == 0 {
				delete(r.joined, key)
			}
			r.release(key, id)
		})
	}
}

// Publish hands a message to every other reader of the document, never blocking: a reader whose
// buffer is full misses this one.
func (r *Relay) Publish(tenant shared.ID, ref domain.Ref, from int64, message []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, inbox := range r.joined[relayKey{tenant: tenant, ref: ref}] {
		if id == from {
			continue
		}
		select {
		case inbox <- message:
		default:
		}
	}
}
