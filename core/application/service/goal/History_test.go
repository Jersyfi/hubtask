// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

import (
	"context"
	"errors"
	"slices"
	"testing"

	auditrepo "github.com/Jersyfi/hubtask/core/application/repository/audit"
	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	"github.com/Jersyfi/hubtask/core/application/usecase"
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

// A goal's history is refused where the goal is: to a reader without READ at its hub and while it
// is in the trash; the trail is not asked for either.
func TestAGoalsHistoryIsRefusedWhereTheGoalIs(t *testing.T) {
	s, _, _, _ := newSteward(t)
	asked := &askedTrail{}
	history := ListGoalHistory{Steward: s, History: trail.ObjectHistory{Trail: asked}}
	hidden := ok(t, CreateGoal{s}.Descriptor(), ana, usecase.Input{"period_id": period(t, s), "hub_id": secret.String(), "title": "Hidden"})
	if _, err := history.Execute(t.Context(), as(ben), shared.MustParseID(hidden.String("id")), "", 0); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("Ben read the history of a goal of the secret hub: %v", err)
	}
	if _, err := history.Execute(t.Context(), as(ana), shared.MustParseID(trashed(t, s, hubA)), "", 0); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a trashed goal's history was read: %v", err)
	}
	if len(asked.asked) != 0 {
		t.Fatalf("the trail was asked: %+v", asked.asked)
	}
	if _, err := history.Execute(t.Context(), as(ana), shared.MustParseID(hidden.String("id")), "", 0); err != nil || len(asked.asked) != 1 {
		t.Errorf("Ana did not read her goal's history: %v, asked %+v", err, asked.asked)
	}
}

// A dashboard's history is refused where the dashboard is: to anybody but its owner while it is
// private, and while it is in the trash; the trail is not asked for either.
func TestADashboardsHistoryIsRefusedWhereTheDashboardIs(t *testing.T) {
	s, _, _, _ := newSteward(t)
	asked := &askedTrail{}
	history := ListDashboardHistory{Steward: s, History: trail.ObjectHistory{Trail: asked}}
	mine := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Mine", "hub_id": hubA.String()})
	if _, err := history.Execute(t.Context(), as(ben), shared.MustParseID(mine.String("id")), "", 0); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("Ben read the history of Ana's private dashboard: %v", err)
	}
	gone := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Gone", "hub_id": hubA.String()})
	ok(t, DeleteDashboard{s}.Descriptor(), ana, usecase.Input{"dashboard_id": gone.String("id"), "expected_version": 1})
	if _, err := history.Execute(t.Context(), as(ana), shared.MustParseID(gone.String("id")), "", 0); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a trashed dashboard's history was read: %v", err)
	}
	if len(asked.asked) != 0 {
		t.Fatalf("the trail was asked: %+v", asked.asked)
	}
	if _, err := history.Execute(t.Context(), as(ana), shared.MustParseID(mine.String("id")), "", 0); err != nil || len(asked.asked) != 1 {
		t.Errorf("Ana did not read her dashboard's history: %v, asked %+v", err, asked.asked)
	}
}

// A dashboard's history is its settings, as a post's is: a digest is a reader's own setting, so
// who subscribed to it or removed one stays out of it, the reader's own acts included.
func TestADashboardsHistoryLeavesTheDigestsOut(t *testing.T) {
	s, _, _, _ := newSteward(t)
	asked := &askedTrail{}
	history := ListDashboardHistory{Steward: s, History: trail.ObjectHistory{Trail: asked}}
	mine := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Mine", "hub_id": hubA.String()})
	if _, err := history.Execute(t.Context(), as(ana), shared.MustParseID(mine.String("id")), "", 0); err != nil || len(asked.asked) != 1 {
		t.Fatalf("Ana did not read her dashboard's history: %v, asked %+v", err, asked.asked)
	}
	filter := asked.asked[0]
	got := append([]string{filter.ActionPrefix}, filter.ActionAlso...)
	slices.Sort(got)
	want := []string{string(DashboardCreatedAction), string(DashboardDeletedAction), string(DashboardRestoredAction), string(DashboardUpdatedAction)}
	if !slices.Equal(got, want) {
		t.Errorf("the history asked for %v, want %v and no digest act", got, want)
	}
}
