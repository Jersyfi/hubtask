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
