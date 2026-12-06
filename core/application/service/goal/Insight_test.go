// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

import (
	"context"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The ten dashboard and digest operations are Insight's, not Goals' (application.md §3.4,
// UC-GOL-04 check 24).
func TestTheDashboardOperationsAreInsights(t *testing.T) {
	s, _, _, _ := newSteward(t)
	for _, d := range []usecase.Descriptor{
		ListDashboards{s}.Descriptor(), ReadDashboard{s}.Descriptor(), CreateDashboard{s}.Descriptor(),
		UpdateDashboard{s}.Descriptor(), DeleteDashboard{s}.Descriptor(), ReadDashboardFigures{s}.Descriptor(),
		DraftDashboardFigures{s}.Descriptor(), ReadDashboardDigest{Steward: s}.Descriptor(),
		SetDashboardDigest{Steward: s}.Descriptor(), DeleteDashboardDigest{Steward: s}.Descriptor(),
	} {
		if d.Module != module.Insight {
			t.Errorf("%s is %q's, want Insight's", d.Name, d.Module)
		}
	}
}

// goalsAt answers Goals off at the hubs it names, on elsewhere.
type goalsAt struct {
	off   map[shared.ID]bool
	asked []module.OptionRef
}

func (g *goalsAt) RequireOption(_ context.Context, _ appshared.ActorContext, hub, _ shared.ID, ref module.OptionRef) error {
	g.asked = append(g.asked, ref)
	if ref != (module.OptionRef{Module: module.Goals}) || g.off[hub] {
		return module.Set{}.Require(module.Goals)
	}
	return nil
}

// UC-GOL-04 check 24: a dashboard's goals widget reads Goals' data: where Goals is off at the
// dashboard's place that widget alone answers module.off, and the others still draw
// (application.md §3.4).
func TestAGoalsWidgetAloneAnswersGoalsOffWhereGoalsIsOff(t *testing.T) {
	s, _, _, _ := newSteward(t)
	products := &goalsAt{off: map[shared.ID]bool{hubA: true}}
	s.Products = products
	p := period(t, s)
	g := ok(t, CreateGoal{s}.Descriptor(), ana, usecase.Input{"period_id": p, "title": "Grow"})
	widgets := []any{
		map[string]any{"title": "Goals", "chart": "PROGRESS", "source": "GOALS", "goal_ids": []any{g.String("id")}},
		map[string]any{"title": "Launch", "chart": "NUMBER", "source": "QUERY", "x": 6.0, "query": map[string]any{
			"scope_container_id": listA.String(), "aggregate": map[string]any{"function": "COUNT"},
		}},
	}
	rowsOf := func(dashboard usecase.Output) []usecase.Output {
		t.Helper()
		out := ok(t, ReadDashboardFigures{s}.Descriptor(), ana, usecase.Input{"dashboard_id": dashboard.String("id")})
		return out["widgets"].([]usecase.Output)
	}
	atHub := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Hub", "hub_id": hubA.String(), "widgets": widgets})
	if rows := rowsOf(atHub); len(rows) != 2 || rows[0]["error"] != module.OffCode || rows[1]["error"] != nil {
		t.Fatalf("with Goals off at the hub the figures are %v", rows)
	}
	if len(products.asked) == 0 {
		t.Fatal("Goals was never asked")
	}
	workspace := ok(t, CreateDashboard{s}.Descriptor(), ana, usecase.Input{"name": "Workspace", "widgets": widgets})
	if rows := rowsOf(workspace); len(rows) != 2 || rows[0]["error"] != nil || len(rows[0]["data"].([]usecase.Output)) != 1 {
		t.Fatalf("with Goals on at the workspace the figures are %v", rows)
	}
	s.Products = nil
	if rows := rowsOf(workspace); rows[0]["error"] != module.OffCode || rows[1]["error"] != nil {
		t.Fatalf("with nothing to ask the figures are %v", rows)
	}
}
