// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package persistence

import (
	"context"
	"errors"
	"testing"
)

type tally struct {
	name string
	ran  *[]string
	err  error
}

func (t *tally) Commit(context.Context) error {
	*t.ran = append(*t.ran, t.name)
	return t.err
}

func TestHeldPartsRunOnceInTheOrderFirstHeld(t *testing.T) {
	ctx, held := HoldBeforeCommit(t.Context())
	var ran []string
	second, _ := HeldBeforeCommit(ctx, "b", func() *tally { return &tally{name: "b", ran: &ran} })
	first, _ := HeldBeforeCommit(ctx, "a", func() *tally { return &tally{name: "a", ran: &ran} })
	again, ok := HeldBeforeCommit(ctx, "b", func() *tally { return &tally{name: "other", ran: &ran} })
	if !ok || again != second || first == second {
		t.Fatal("a key asked for twice was not the same part")
	}
	if err := held.Run(ctx); err != nil || len(ran) != 2 || ran[0] != "b" || ran[1] != "a" {
		t.Fatalf("ran %v, %v", ran, err)
	}
	if _, ok := HeldBeforeCommit(ctx, "c", func() *tally { return &tally{ran: &ran} }); ok {
		t.Error("a holder that ran took more work")
	}
}

func TestNothingIsHeldWithoutAHolder(t *testing.T) {
	if _, ok := HeldBeforeCommit(t.Context(), "a", func() *tally { return &tally{} }); ok {
		t.Error("work was held where nothing holds")
	}
	var nobody *BeforeCommit
	if err := nobody.Run(t.Context()); err != nil {
		t.Error(err)
	}
}

func TestAFailingPartStopsTheRun(t *testing.T) {
	ctx, held := HoldBeforeCommit(t.Context())
	var ran []string
	refused := errors.New("refused")
	HeldBeforeCommit(ctx, "a", func() *tally { return &tally{name: "a", ran: &ran, err: refused} })
	HeldBeforeCommit(ctx, "b", func() *tally { return &tally{name: "b", ran: &ran} })
	if err := held.Run(ctx); !errors.Is(err, refused) || len(ran) != 1 {
		t.Fatalf("ran %v, %v", ran, err)
	}
}

// A savepoint holds its own work: a part held inside it is not the transaction's.
func TestASecondHolderHoldsItsOwn(t *testing.T) {
	ctx, outer := HoldBeforeCommit(t.Context())
	var ran []string
	inner, savepoint := HoldBeforeCommit(ctx)
	HeldBeforeCommit(inner, "a", func() *tally { return &tally{name: "inner", ran: &ran} })
	if err := outer.Run(ctx); err != nil || len(ran) != 0 {
		t.Fatalf("the transaction ran the savepoint's work: %v", ran)
	}
	if err := savepoint.Run(inner); err != nil || len(ran) != 1 {
		t.Fatalf("ran %v, %v", ran, err)
	}
}
