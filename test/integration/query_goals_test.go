// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/goal"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// goalsQuery groups one collection's entries by the goals they serve, in the places given.
func goalsQuery(
	ctx context.Context, t *testing.T, tenant, collection shared.ID, places view.GoalPlaces, cursor string,
) repository.ItemQueryResult {
	t.Helper()
	terms, err := view.ParseSort(nil, "/sort")
	if err != nil {
		t.Fatal(err)
	}
	group := map[string]any{"field": "goals", "limit_per_group": 50.0}
	if cursor != "" {
		group["groups_cursor"] = cursor
	}
	grouping, err := view.ParseGroupBy(group, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	var result repository.ItemQueryResult
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		result, err = itemRepo().Query(ctx, repository.ItemSearch{
			Anchor: repository.Anchor{
				Kind: repository.AnchorCollection, CollectionID: collection, IncludeDescendants: true,
			},
			Spec: view.Spec{Sort: terms, GroupBy: grouping, Size: 50}.AnswerGoals(places),
		})
		return err
	}); err != nil {
		t.Fatalf("the query failed: %v", err)
	}
	return result
}

// UC-WRK-49 check 8 (OKR's view by goal) against the database: an entry stands in the group of each
// goal it serves - linked, or the entry of a milestone key result - among the live goals of the
// places answered, in the goals' order, at most MaxGroups a page; the entries serving none of them
// come once, last, a trashed goal's and an unread place's entries among them. Tenant B, naming A's
// collection, reads no group, and the goals' places stay in their workspace.
func TestAGroupingByGoalsPagesTheGoalsTheEntriesServe(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	store := postgres.NewGoalRepository()
	hub, collection, planned := seedPlan(ctx, t, tenantA)
	other := hubFor(ctx, t, tenantA, authorA)
	wearer, milestone, bare, onlyTrashed, onlyHidden := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	period := goal.Period{ID: freshID(t), Name: "Q4", StartOn: 20393, EndOn: 20483}
	start := time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC)
	hubGoals := make([]goal.Goal, view.MaxGroups+1)
	workspaceGoal := goal.Goal{
		ID: freshID(t), PeriodID: period.ID, Title: "Workspace", Status: goal.StatusNone,
		KeyResults: []goal.KeyResult{{ID: freshID(t), Title: "Shipped", Kind: goal.ResultMilestone, EntryID: milestone}},
	}
	trashed := goal.Goal{ID: freshID(t), PeriodID: period.ID, HubID: hub, Title: "Trashed", Status: goal.StatusNone}
	hidden := goal.Goal{ID: freshID(t), PeriodID: period.ID, HubID: other, Title: "Hidden", Status: goal.StatusNone}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, id := range []shared.ID{wearer, milestone, bare, onlyTrashed, onlyHidden} {
			if _, err := itemRepo().Insert(ctx, taskIn(tenantA, authorA, collection, id, freshName(t), "a0")); err != nil {
				return err
			}
		}
		if err := store.InsertPeriod(ctx, period, authorA, start); err != nil {
			return err
		}
		for i := range hubGoals {
			hubGoals[i] = goal.Goal{ID: freshID(t), PeriodID: period.ID, HubID: hub, Title: "Goal", Status: goal.StatusNone}
			if err := store.InsertGoal(ctx, hubGoals[i], authorA, start.Add(time.Duration(i)*time.Minute)); err != nil {
				return err
			}
			if err := store.LinkEntries(ctx, hubGoals[i].ID, []shared.ID{wearer}, authorA, start); err != nil {
				return err
			}
		}
		late := start.Add(time.Duration(len(hubGoals)) * time.Minute)
		for _, g := range []goal.Goal{workspaceGoal, trashed, hidden} {
			if err := store.InsertGoal(ctx, g, authorA, late); err != nil {
				return err
			}
		}
		if err := store.LinkEntries(ctx, trashed.ID, []shared.ID{onlyTrashed}, authorA, late); err != nil {
			return err
		}
		if err := store.LinkEntries(ctx, hidden.ID, []shared.ID{onlyHidden}, authorA, late); err != nil {
			return err
		}
		return store.TrashGoal(ctx, trashed, 1, "", "", late)
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}
	places := view.GoalPlaces{Hubs: []shared.ID{hub}, Workspace: true}

	first := goalsQuery(ctx, t, tenantA, collection, places, "")
	if len(first.Groups) != view.MaxGroups || !first.GroupsInfo.HasMore || first.GroupsInfo.NextCursor == "" {
		t.Fatalf("the first page holds %d groups, walk %+v", len(first.Groups), first.GroupsInfo)
	}
	for i, group := range first.Groups {
		if group.Absent || group.Key != hubGoals[i].ID.String() || !sameEntries(group.Items, wearer) {
			t.Fatalf("group %d is %s holding %v, want %s", i, group.Key, entryIDs(group.Items), hubGoals[i].ID)
		}
	}

	second := goalsQuery(ctx, t, tenantA, collection, places, first.GroupsInfo.NextCursor)
	if second.GroupsInfo.HasMore || len(second.Groups) != 3 {
		t.Fatalf("the second page holds %+v, walk %+v", second.Groups, second.GroupsInfo)
	}
	if last := second.Groups[0]; last.Key != hubGoals[len(hubGoals)-1].ID.String() || !sameEntries(last.Items, wearer) {
		t.Errorf("the last hub goal is %s holding %v", last.Key, entryIDs(last.Items))
	}
	if ws := second.Groups[1]; ws.Key != workspaceGoal.ID.String() || !sameEntries(ws.Items, milestone) {
		t.Errorf("the workspace goal is %s holding %v", ws.Key, entryIDs(ws.Items))
	}
	if without := second.Groups[2]; !without.Absent || !sameEntries(without.Items, append([]shared.ID{bare, onlyTrashed, onlyHidden}, planned...)...) {
		t.Errorf("without a goal: absent %v, key %q, holding %v", without.Absent, without.Key, entryIDs(without.Items))
	}

	// The workspace's goals unread, its milestone's entry stands without a goal.
	narrow := goalsQuery(ctx, t, tenantA, collection, view.GoalPlaces{Hubs: []shared.ID{}}, "")
	if len(narrow.Groups) != 1 || !narrow.Groups[0].Absent || len(narrow.Groups[0].Items) != 5+len(planned) {
		t.Errorf("no place read: %+v", narrow.Groups)
	}

	stranger := goalsQuery(ctx, t, tenantB, collection, places, "")
	if len(stranger.Groups) != 0 || stranger.GroupsInfo.HasMore {
		t.Errorf("tenant B read A's groups: %+v", stranger.Groups)
	}

	var hubs []shared.ID
	var workspace bool
	if err := read(ctx, t, tenantA, func(ctx context.Context) (err error) {
		hubs, workspace, err = store.GoalPlaces(ctx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(hubs, hub) || !slices.Contains(hubs, other) || !workspace {
		t.Errorf("A's goal places: %v, workspace %v", hubs, workspace)
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) (err error) {
		hubs, workspace, err = store.GoalPlaces(ctx)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(hubs, hub) || slices.Contains(hubs, other) {
		t.Errorf("tenant B read A's goal places: %v", hubs)
	}
}
