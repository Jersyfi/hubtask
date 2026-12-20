// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package persistence

import (
	"context"
	"sync"
)

// BeforeCommit holds work a transaction runs in itself once its own work is done, just before it
// commits: what several use cases joined in one transaction owe together rather than each in turn,
// such as the media claims every transaction takes in one order (data-protection.md §5).
//
// A helper beside the unit of work, as Afterwards is: the adapter that opens a read-write
// transaction, or a savepoint, holds it in the context and runs it before the commit; where nothing
// holds - a test's fake - the caller does its work at once.
type BeforeCommit struct {
	mu    sync.Mutex
	parts map[any]Committing
	order []any
	ran   bool
}

// Committing is one part of the work held before a commit.
type Committing interface {
	Commit(ctx context.Context) error
}

type beforeCommitKey struct{}

// HoldBeforeCommit returns a context that holds work before a commit, and the holder. Unlike
// HoldAfterwards it always opens a holder of its own: a savepoint runs its own work before it is
// released, so a refusal there rolls back to the savepoint only.
func HoldBeforeCommit(ctx context.Context) (context.Context, *BeforeCommit) {
	held := &BeforeCommit{}
	return context.WithValue(ctx, beforeCommitKey{}, held), held
}

// HeldBeforeCommit answers the part held under key for the transaction ctx belongs to, made by
// fresh the first time it is asked for; false where nothing holds, or the holder has run already.
func HeldBeforeCommit[P Committing](ctx context.Context, key any, fresh func() P) (P, bool) {
	var none P
	held, ok := ctx.Value(beforeCommitKey{}).(*BeforeCommit)
	if !ok || held == nil {
		return none, false
	}
	held.mu.Lock()
	defer held.mu.Unlock()
	if held.ran {
		return none, false
	}
	if part, ok := held.parts[key]; ok {
		typed, ok := part.(P)
		return typed, ok
	}
	part := fresh()
	if held.parts == nil {
		held.parts = map[any]Committing{}
	}
	held.parts[key] = part
	held.order = append(held.order, key)
	return part, true
}

// Run runs each part once, in the order they were first held, and stops at the first that fails.
// A nil holder runs nothing.
func (b *BeforeCommit) Run(ctx context.Context) error {
	if b == nil {
		return nil
	}
	b.mu.Lock()
	b.ran = true
	parts := make([]Committing, 0, len(b.order))
	for _, key := range b.order {
		parts = append(parts, b.parts[key])
	}
	b.mu.Unlock()
	for _, part := range parts {
		if err := part.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}
