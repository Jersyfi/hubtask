// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package timekeeping

import (
	"context"
	"errors"
	"testing"

	auditrepo "github.com/Jersyfi/hubtask/core/application/repository/audit"
	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// askedTrail records what a history asked of the trail.
type askedTrail struct {
	auditrepo.Trail
	asked []auditrepo.Filter
}

func (a *askedTrail) Query(_ context.Context, filter auditrepo.Filter) (auditrepo.RecordPage, error) {
	a.asked = append(a.asked, filter)
	return auditrepo.RecordPage{}, nil
}

// T-04: a record's history is read by its person and by whoever approves time at its place; to
// anybody else it is not found, and the trail is never asked for it.
func TestATimeRecordsHistoryIsReadWhereTheRecordIs(t *testing.T) {
	f := newFixture()
	r := f.log(t, ana, checkout, "2026-11-02", 90)
	asked := &askedTrail{}
	history := ListTimeRecordHistory{Keeper: f.keeper, History: trail.ObjectHistory{Trail: asked}}

	if _, err := history.Execute(t.Context(), as(ben), r.ID, "", 0); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("somebody else read the record's history: %v", err)
	}
	if len(asked.asked) != 0 {
		t.Fatalf("the trail was asked for somebody else: %+v", asked.asked)
	}
	for name, reader := range map[string]shared.ID{"its person": ana, "an approver at its hub": lead} {
		if _, err := history.Execute(t.Context(), as(reader), r.ID, "", 0); err != nil {
			t.Errorf("%s did not read the history: %v", name, err)
		}
	}
	if len(asked.asked) != 2 || asked.asked[0].TargetType != recordTarget || asked.asked[0].TargetID != r.ID {
		t.Errorf("asked %+v, want the record's acts twice", asked.asked)
	}
}
