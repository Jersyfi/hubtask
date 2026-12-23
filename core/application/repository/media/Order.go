// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// The one order every transaction moves several media rows in: ascending id, as the recount locks
// them. Two transactions that took two rows in opposite orders deadlock (SQLSTATE 40P01). Every
// claim and release goes through these three: in a transaction the unit of
// work holds work for (persistence.HeldBeforeCommit) they are taken together, every use case the
// transaction joins included, in ascending id order just before the commit; elsewhere at once.

// Claimer counts a placement (Objects.Claim).
type Claimer interface {
	Claim(ctx context.Context, id shared.ID) error
}

// HolderClaimer counts a placement that names its holder, which becomes the object's first place
// where it has none (UC-MED-06): `item:<id>`, `whiteboard:<id>`, `page:<id>` or `ci:<id>`.
type HolderClaimer interface {
	ClaimFor(ctx context.Context, id shared.ID, holder string) error
}

// Releaser gives back a count (Objects.AdjustRefCount).
type Releaser interface {
	AdjustRefCount(ctx context.Context, id shared.ID, delta int) error
}

// Counter claims an arriving file and releases a displaced one.
type Counter interface {
	Claimer
	Releaser
}

// ClaimInOrder claims every file, in ascending id order. A file marked for deletion is refused
// with media.not_found; where path is given, the refusal names the file by path(id) in its
// fields, so a copy that names many files says which one is gone.
func ClaimInOrder(ctx context.Context, claimer Claimer, ids []shared.ID, path func(shared.ID) string) error {
	var moves []move
	for _, id := range ids {
		named := ""
		if path != nil {
			named = path(id)
		}
		moves = append(moves, move{id: id, claimer: claimer, path: named})
	}
	return apply(ctx, moves)
}

// ClaimPlaced claims one file a placement put at holder, as ClaimInOrder does; a claimer that
// cannot record a holder claims it plainly.
func ClaimPlaced(ctx context.Context, claimer Claimer, id shared.ID, holder string, path func(shared.ID) string) error {
	return ClaimAllPlaced(ctx, claimer, []shared.ID{id}, holder, path)
}

// ClaimAllPlaced claims the files one placement put at holder, in ascending id order.
func ClaimAllPlaced(ctx context.Context, claimer Claimer, ids []shared.ID, holder string, path func(shared.ID) string) error {
	var moves []move
	for _, id := range ids {
		named := ""
		if path != nil {
			named = path(id)
		}
		moves = append(moves, move{id: id, claimer: claimer, path: named, holder: holder})
	}
	return apply(ctx, moves)
}

// Replace claims the arriving file and releases the displaced one, the lower id first; a zero id
// is no file.
func Replace(ctx context.Context, counter Counter, arrived, displaced shared.ID) error {
	var moves []move
	if !arrived.IsZero() {
		moves = append(moves, move{id: arrived, claimer: counter})
	}
	if !displaced.IsZero() {
		moves = append(moves, move{id: displaced, releaser: counter})
	}
	return apply(ctx, moves)
}

// Release gives back the count of a file a holding no longer names.
func Release(ctx context.Context, releaser Releaser, id shared.ID) error {
	if id.IsZero() {
		return nil
	}
	return apply(ctx, []move{{id: id, releaser: releaser}})
}

// move is one claim, or one release where releaser is set.
type move struct {
	id       shared.ID
	claimer  Claimer
	releaser Releaser
	path     string
	holder   string
}

// pendingKey is the key the moves of one transaction are held under.
type pendingKey struct{}

// pending are the moves one transaction holds until just before its commit.
type pending struct{ moves []move }

func (p *pending) Commit(ctx context.Context) error {
	moves := p.moves
	p.moves = nil
	return run(ctx, moves)
}

// apply holds the moves for the transaction's commit where it holds work, and runs them at once
// otherwise.
func apply(ctx context.Context, moves []move) error {
	if len(moves) == 0 {
		return nil
	}
	if held, ok := persistence.HeldBeforeCommit(ctx, pendingKey{}, func() *pending { return &pending{} }); ok {
		held.moves = append(held.moves, moves...)
		return nil
	}
	return run(ctx, moves)
}

// run takes the moves in ascending id order; the moves of one file keep the order they were made in.
func run(ctx context.Context, moves []move) error {
	ordered := slices.Clone(moves)
	slices.SortStableFunc(ordered, func(a, b move) int { return strings.Compare(string(a.id), string(b.id)) })
	for _, each := range ordered {
		if each.releaser != nil {
			if err := each.releaser.AdjustRefCount(ctx, each.id, -1); err != nil {
				return err
			}
			continue
		}
		err := claimOne(ctx, each)
		if err == nil {
			continue
		}
		if errors.Is(err, shared.ErrNotFound) {
			refusal := shared.ErrNotFound.WithDetail("media.not_found").
				WithParams(map[string]string{"media_id": each.id.String()})
			if each.path != "" {
				refusal = refusal.WithFields(shared.FieldError{Path: each.path, Code: "media.not_found"})
			}
			return refusal
		}
		return err
	}
	return nil
}

// claimOne claims a move's file, naming its holder where the move and the claimer carry one.
func claimOne(ctx context.Context, each move) error {
	if placed, ok := each.claimer.(HolderClaimer); ok && each.holder != "" {
		return placed.ClaimFor(ctx, each.id, each.holder)
	}
	return each.claimer.Claim(ctx, each.id)
}
