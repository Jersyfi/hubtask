// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

type moves struct{ seen []string }

func (m *moves) Claim(_ context.Context, id shared.ID) error {
	m.seen = append(m.seen, "+"+id.String())
	return nil
}

func (m *moves) AdjustRefCount(_ context.Context, id shared.ID, delta int) error {
	m.seen = append(m.seen, "-"+id.String())
	return nil
}

var (
	low  = shared.MustParseID("0192f000-0000-7000-8000-000000000001")
	high = shared.MustParseID("0192f000-0000-7000-8000-000000000002")
)

// Every transaction takes media rows in ascending id order, as the recount does, so no two
// deadlock on them.
func TestClaimsAndReleasesGoInAscendingIDOrder(t *testing.T) {
	m := &moves{}
	ids := []shared.ID{high, low}
	if err := ClaimInOrder(context.Background(), m, ids, nil); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.seen, []string{"+" + low.String(), "+" + high.String()}) {
		t.Errorf("claimed %v, want ascending", m.seen)
	}
	if ids[0] != high {
		t.Error("the caller's slice was reordered")
	}

	for _, c := range []struct {
		name               string
		arrived, displaced shared.ID
		want               []string
	}{
		{"arriving lower", low, high, []string{"+" + low.String(), "-" + high.String()}},
		{"displaced lower", high, low, []string{"-" + low.String(), "+" + high.String()}},
		{"nothing displaced", high, "", []string{"+" + high.String()}},
		{"nothing arriving", "", low, []string{"-" + low.String()}},
	} {
		m := &moves{}
		if err := Replace(context.Background(), m, c.arrived, c.displaced); err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(m.seen, c.want) {
			t.Errorf("%s: %v, want %v", c.name, m.seen, c.want)
		}
	}
}

type refusing struct{ marked shared.ID }

func (r refusing) Claim(_ context.Context, id shared.ID) error {
	if id == r.marked {
		return shared.ErrNotFound.WithDetail("media.not_found")
	}
	return nil
}

// A copy that names a file marked for deletion is refused, naming the file by its path.
func TestARefusedClaimNamesTheFileByItsPath(t *testing.T) {
	err := ClaimInOrder(context.Background(), refusing{marked: high}, []shared.ID{low, high},
		func(id shared.ID) string { return "/files/" + id.String() })
	e := shared.AsError(err)
	if e == nil || e.DetailCode != "media.not_found" || len(e.Fields) != 1 ||
		e.Fields[0].Path != "/files/"+high.String() || e.Fields[0].Code != "media.not_found" {
		t.Fatalf("the refusal is %+v, want media.not_found naming /files/%s", e, high)
	}
}

// In a transaction that holds work before its commit, the claims and releases of every use case
// it joins are taken together, in ascending id order, only when the commit comes; a refusal then
// still names the file by its path.
func TestTheMovesOfOneTransactionAreTakenTogetherBeforeItsCommit(t *testing.T) {
	ctx, held := persistence.HoldBeforeCommit(context.Background())
	m := &moves{}
	middle := shared.MustParseID("0192f000-0000-7000-8000-000000000003")
	if err := ClaimInOrder(ctx, m, []shared.ID{middle}, nil); err != nil {
		t.Fatal(err)
	}
	if err := Replace(ctx, m, low, high); err != nil {
		t.Fatal(err)
	}
	if len(m.seen) != 0 {
		t.Fatalf("moved %v before the commit", m.seen)
	}
	if err := held.Run(ctx); err != nil {
		t.Fatal(err)
	}
	want := []string{"+" + low.String(), "-" + high.String(), "+" + middle.String()}
	if !slices.Equal(m.seen, want) {
		t.Errorf("moved %v, want %v", m.seen, want)
	}

	ctx, held = persistence.HoldBeforeCommit(context.Background())
	if err := ClaimInOrder(ctx, refusing{marked: high}, []shared.ID{high}, func(shared.ID) string { return "/cover/key" }); err != nil {
		t.Fatal(err)
	}
	e := shared.AsError(held.Run(ctx))
	if e == nil || e.DetailCode != "media.not_found" || len(e.Fields) != 1 || e.Fields[0].Path != "/cover/key" ||
		e.Params["media_id"] != high.String() {
		t.Fatalf("the refusal at the commit is %+v", e)
	}
}

// A release is held for the commit as a claim is, and taken in the same ascending order.
func TestAReleaseIsHeldForTheCommit(t *testing.T) {
	ctx, held := persistence.HoldBeforeCommit(context.Background())
	m := &moves{}
	if err := Release(ctx, m, high); err != nil {
		t.Fatal(err)
	}
	if err := ClaimInOrder(ctx, m, []shared.ID{low}, nil); err != nil {
		t.Fatal(err)
	}
	if len(m.seen) != 0 {
		t.Fatalf("moved %v before the commit", m.seen)
	}
	if err := held.Run(ctx); err != nil {
		t.Fatal(err)
	}
	if want := []string{"+" + low.String(), "-" + high.String()}; !slices.Equal(m.seen, want) {
		t.Errorf("moved %v, want %v", m.seen, want)
	}
	if err := Release(context.Background(), m, ""); err != nil || len(m.seen) != 2 {
		t.Errorf("releasing no file moved %v, %v", m.seen, err)
	}
}

type placing struct {
	moves
	holders []string
}

func (p *placing) ClaimFor(_ context.Context, id shared.ID, holder string) error {
	p.seen = append(p.seen, "+"+id.String())
	p.holders = append(p.holders, holder)
	return nil
}

// A placement names its holder to a claimer that records the first place (UC-MED-06); one that
// cannot record it claims plainly, and a claim without a placement names none.
func TestAPlacementNamesItsHolderToTheClaim(t *testing.T) {
	p := &placing{}
	if err := ClaimAllPlaced(context.Background(), p, []shared.ID{high, low}, "whiteboard:"+high.String(), nil); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(p.seen, []string{"+" + low.String(), "+" + high.String()}) || len(p.holders) != 2 || p.holders[0] != "whiteboard:"+high.String() {
		t.Errorf("claimed %v at %v", p.seen, p.holders)
	}
	if err := ClaimInOrder(context.Background(), p, []shared.ID{low}, nil); err != nil || len(p.holders) != 2 {
		t.Errorf("a claim without a placement named a holder: %v, %v", p.holders, err)
	}
	m := &moves{}
	if err := ClaimPlaced(context.Background(), m, low, "page:"+low.String(), nil); err != nil || !slices.Equal(m.seen, []string{"+" + low.String()}) {
		t.Errorf("a plain claimer: %v, %v", m.seen, err)
	}
}
