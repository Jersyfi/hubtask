// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package retention

import (
	"context"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// DOCUMENT_HISTORY for a page whose text was replaced (data-retention.md §3, offline-sync.md §13):
// what its live document held before goes thirty days after the reset that ended it, although no
// snapshot covers it and no writer came back - and further resets of a document nobody wrote in
// between start no new period. What the generation that stands holds is not history, and a legal hold
// keeps all of it.
func TestAnEndedGenerationGoesThirtyDaysAfterItsReset(t *testing.T) {
	type document struct {
		name   string
		resets []int // days ago
		typed  bool  // seeded and written on right after the first reset
		left   int   // rows after the pass
	}
	documents := []document{
		{"reset past the period", []int{31}, false, 0},
		{"reset inside the period", []int{29}, false, 2},
		{"reset again and again, nothing written between", []int{70, 45, 20, 1}, false, 0},
		{"reset past the period and written on", []int{40}, true, 2},
		// The first text is behind a snapshot that old; what the last reset ended has ended yesterday.
		{"reset past the period, written on, and reset yesterday", []int{40, 1}, true, 2},
		{"never reset", nil, false, 2},
	}
	for _, held := range []bool{false, true} {
		s := newSuite(t, 24*time.Hour)
		repo := postgres.NewRealtimeRepository()
		refs := make([]realtime.Ref, len(documents))
		for i, d := range documents {
			ref := realtime.Ref{Kind: "page", ID: freshID(t)}
			refs[i] = ref
			if err := s.uow.Within(s.ctx, persistence.Scope{TenantID: s.tenant}, func(ctx context.Context) error {
				long := now.AddDate(0, 0, -100)
				if err := repo.Materialize(ctx, ref, 1, false, long); err != nil {
					return err
				}
				for range 2 {
					if _, _, err := repo.AppendHeld(ctx, ref, 1, []byte{1}, s.author, long); err != nil {
						return err
					}
				}
				for i, ago := range d.resets {
					generation, at := int64(i)+2, now.AddDate(0, 0, -ago)
					if _, _, err := repo.Reset(ctx, ref, generation, true, realtime.CauseRestore, at); err != nil {
						return err
					}
					if i > 0 || !d.typed {
						continue
					}
					if _, _, err := repo.Seed(ctx, ref, generation, []byte{0, 0}, at); err != nil {
						return err
					}
					if _, _, err := repo.AppendHeld(ctx, ref, generation, []byte{2}, s.author, at); err != nil {
						return err
					}
				}
				return nil
			}); err != nil {
				t.Fatalf("%s: %v", d.name, err)
			}
		}
		if held {
			if _, err := s.admin.Exec(s.ctx, `INSERT INTO legal_hold (id, tenant_id, scope_kind, scope_id, reason, placed_by)
				VALUES ($1, $2, 'TENANT', NULL, 'Litigation', $3)`, freshID(t).String(), s.tenant.String(), s.author.String()); err != nil {
				t.Fatalf("placing the hold: %v", err)
			}
		}

		s.sweep(t)

		for i, d := range documents {
			want := d.left
			if held {
				want = 2
				if d.typed {
					want = 4
				}
			}
			if got := s.count(t, `SELECT (SELECT count(*) FROM realtime_update WHERE document_id = $1)
				+ (SELECT count(*) FROM realtime_snapshot WHERE document_id = $1)`, refs[i].ID.String()); got != want {
				t.Errorf("under a hold %t, %s: %d rows are left, want %d", held, d.name, got, want)
			}
		}
	}
}
