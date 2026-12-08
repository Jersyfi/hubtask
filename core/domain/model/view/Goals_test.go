// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// A list groups by the goals its entries serve (UC-WRK-49 check 8, OKR's view by goal): the
// groups come in pages, as labels' do, and an exact count answers the total alone, since an
// entry stands in each of its goals' groups.
func TestAGroupingByGoalsIsPagedAndUncounted(t *testing.T) {
	group, err := ParseGroupBy(map[string]any{"field": FieldGoals}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	if !group.Paged() || !group.Keyed() || group.Headed() || group.Unavailable() || group.CountsGroups() || group.Listed() {
		t.Errorf("paged %v keyed %v headed %v unavailable %v counts %v listed %v", group.Paged(), group.Keyed(),
			group.Headed(), group.Unavailable(), group.CountsGroups(), group.Listed())
	}
}

// The use case reads the goals' places only for a query that names goals; it answers them on the
// query, an unread list as none.
func TestAQueryNamesGoalsByItsGroupingOrALeaf(t *testing.T) {
	leaf, err := ParseFilter(map[string]any{"op": "AND", "nodes": []any{
		map[string]any{"field": "title", "op": "EQ", "value": "x"},
		map[string]any{"field": FieldGoals, "op": "CONTAINS", "value": "33333333-3333-4333-8333-333333333333"},
	}}, "/filter")
	if err != nil {
		t.Fatal(err)
	}
	grouped, err := ParseGroupBy(map[string]any{"field": FieldGoals}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	if !(Spec{Filter: leaf}).NamesGoals() || !(Spec{GroupBy: grouped}).NamesGoals() || (Spec{}).NamesGoals() {
		t.Error("NamesGoals misread a query")
	}
	answered := Spec{}.AnswerGoals(GoalPlaces{Workspace: true})
	if answered.Goals.Hubs == nil || len(answered.Goals.Hubs) != 0 || !answered.Goals.Workspace {
		t.Errorf("answered %+v", answered.Goals)
	}
	hub := shared.ID("22222222-2222-4222-8222-222222222222")
	if got := (Spec{}).AnswerGoals(GoalPlaces{Hubs: []shared.ID{hub}}).Goals.Hubs; len(got) != 1 || got[0] != hub {
		t.Errorf("answered %v", got)
	}
}
