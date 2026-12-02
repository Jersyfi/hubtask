// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

type goalPlaces struct {
	hubs      []shared.ID
	workspace bool
	reads     int
}

func (g *goalPlaces) GoalPlaces(context.Context) ([]shared.ID, bool, error) {
	g.reads++
	return g.hubs, g.workspace, nil
}

func goalsGrouping() usecase.Input {
	return usecase.Input{
		"scope_container_id": readCollectionID.String(), "group_by": map[string]any{"field": view.FieldGoals},
	}
}

// Grouped by goals (UC-WRK-49 check 8, OKR's view by goal), a goal heads a group only where the
// reader reads goals: READ at its hub, or at the workspace for a goal of no hub, asked as the goal
// list asks it, in one batch.
func TestAGroupingByGoalsReadsTheGoalsWhereTheReaderReadsThem(t *testing.T) {
	store, containerStore, uow := queryFixture()
	read, hidden := shared.MustParseID("0192f000-0000-7000-8000-0000000000b1"),
		shared.MustParseID("0192f000-0000-7000-8000-0000000000b2")
	places := &goalPlaces{hubs: []shared.ID{read, hidden}, workspace: true}
	permits := &reader{permit: map[shared.ID]bool{read: true, "": true}}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.GoalPlaces, handler.Reader = places, permits

	out, err := handler.invoke(t.Context(), actorFixture(), goalsGrouping())
	if err != nil {
		t.Fatal(err)
	}
	if places.reads != 1 || len(permits.asked) != 3 || permits.request.TargetType != "goal" {
		t.Fatalf("%d reads, %d paths asked as %+v", places.reads, len(permits.asked), permits.request)
	}
	answered := store.searched[0].Spec.Goals
	if len(answered.Hubs) != 1 || answered.Hubs[0] != read || !answered.Workspace {
		t.Errorf("the places answered %+v", answered)
	}
	if _, paged := out["groups_page"]; !paged {
		t.Errorf("no groups_page: %v", out)
	}
}

// A workspace without a goal reads none and asks no permission; a workspace goal the reader may not
// read stays out.
func TestAGroupingByGoalsWithoutAReadableGoalReadsNone(t *testing.T) {
	store, containerStore, uow := queryFixture()
	permits := &reader{permit: map[shared.ID]bool{}}
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	handler.GoalPlaces, handler.Reader = &goalPlaces{workspace: true}, permits
	if _, err := handler.invoke(t.Context(), actorFixture(), goalsGrouping()); err != nil {
		t.Fatal(err)
	}
	if answered := store.searched[0].Spec.Goals; answered.Workspace || answered.Hubs == nil || len(answered.Hubs) != 0 {
		t.Errorf("the places answered %+v", answered)
	}
	handler.GoalPlaces = &goalPlaces{}
	permits.asked = nil
	if _, err := handler.invoke(t.Context(), actorFixture(), goalsGrouping()); err != nil {
		t.Fatal(err)
	}
	if len(permits.asked) != 0 {
		t.Errorf("asked %v without a goal", permits.asked)
	}
}

// A door without the goals' places refuses the field rather than answering every goal.
func TestAGroupingByGoalsIsRefusedWhereThePlacesAreUnwired(t *testing.T) {
	store, containerStore, uow := queryFixture()
	handler := queryHandler(store, containerStore, uow, &authorizer{})
	_, err := handler.invoke(t.Context(), actorFixture(), goalsGrouping())
	if !isDetail(err, "query.key_not_here") || len(store.searched) != 0 {
		t.Fatalf("an unwired grouping by goals answered %v", err)
	}
}
