// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"context"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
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
	if err := ClaimInOrder(context.Background(), m, ids); err != nil {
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
