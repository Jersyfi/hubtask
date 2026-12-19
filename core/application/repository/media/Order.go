// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"slices"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The one order every transaction moves several media rows in: ascending id, as the recount locks
// them. Two transactions that took two rows in opposite orders deadlock (SQLSTATE 40P01), so a use
// case that claims or releases more than one file goes through these two.

// Claimer counts a placement (Objects.Claim).
type Claimer interface {
	Claim(ctx context.Context, id shared.ID) error
}

// Counter claims an arriving file and releases a displaced one.
type Counter interface {
	Claimer
	AdjustRefCount(ctx context.Context, id shared.ID, delta int) error
}

// ClaimInOrder claims every file, in ascending id order.
func ClaimInOrder(ctx context.Context, claimer Claimer, ids []shared.ID) error {
	ordered := slices.Clone(ids)
	slices.Sort(ordered)
	for _, id := range ordered {
		if err := claimer.Claim(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// Replace claims the arriving file and releases the displaced one, the lower id first; a zero id
// is no file.
func Replace(ctx context.Context, counter Counter, arrived, displaced shared.ID) error {
	claim := func() error {
		if arrived.IsZero() {
			return nil
		}
		return counter.Claim(ctx, arrived)
	}
	release := func() error {
		if displaced.IsZero() {
			return nil
		}
		return counter.AdjustRefCount(ctx, displaced, -1)
	}
	first, second := claim, release
	if !displaced.IsZero() && (arrived.IsZero() || displaced < arrived) {
		first, second = release, claim
	}
	if err := first(); err != nil {
		return err
	}
	return second()
}
