// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package goal

import (
	"context"

	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	ListGoalHistoryName      = "ListGoalHistory"
	ListDashboardHistoryName = "ListDashboardHistory"
)

// historyNote is what a history read says of itself in every catalogue entry of this package.
const historyNote = " Read from the audit trail without the request's context; a value only as the entry holds it."

// ListGoalHistory reads a goal's history from the trail, for whoever reads the goal.
type ListGoalHistory struct {
	Steward Steward
	History trail.ObjectHistory
}

// Execute reads one page.
func (h ListGoalHistory) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, cursor string, size int) (trail.Page, error) {
	g, err := h.Steward.readable(ctx, actor, id)
	if err != nil {
		return trail.Page{}, err
	}
	return h.Steward.history(ctx, actor, h.History, goalTarget, g.ID, nil, cursor, size)
}

// Descriptor is the catalogue entry.
func (h ListGoalHistory) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListGoalHistoryName, Permission: service.PermissionRead, ReadOnly: true, InTrash: true,
		Summary: "A goal's history, newest first: who made, changed, trashed, restored, linked or checked it " +
			"in, and when." + historyNote + " A goal the caller may not read answers not found.",
		SideEffects: "None. Reads only.", TokenScope: itemsRead,
		Input:   trail.HistoryFields(usecase.Field{Name: "goal_id", Kind: usecase.KindID, Required: true, Description: "The goal."}),
		Audit:   usecase.AuditDeclaration{Action: GoalReadAction},
		Handler: trail.HistoryHandler("goal_id", h.Execute),
	}, goalTarget)
}

// ListDashboardHistory reads a dashboard's history from the trail, for whoever sees the dashboard.
type ListDashboardHistory struct {
	Steward Steward
	History trail.ObjectHistory
}

// Execute reads one page.
func (h ListDashboardHistory) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, cursor string, size int) (trail.Page, error) {
	d, err := h.Steward.dashboard(ctx, actor, id)
	if err != nil {
		return trail.Page{}, err
	}
	return h.Steward.history(ctx, actor, h.History, dashboardTarget, d.ID, dashboardSettingActs, cursor, size)
}

// Descriptor is the catalogue entry.
func (h ListDashboardHistory) Descriptor() usecase.Descriptor {
	return descriptorInsight(usecase.Descriptor{
		Name: ListDashboardHistoryName, Permission: service.PermissionRead, ReadOnly: true, InTrash: true,
		Summary: "A dashboard's history, newest first: who made, changed, trashed or restored it, and when; not " +
			"who subscribed to its digest or removed one." + historyNote + " One the caller does not see answers not found.",
		SideEffects: "None. Reads only.", TokenScope: containersRead,
		Input:   trail.HistoryFields(usecase.Field{Name: "dashboard_id", Kind: usecase.KindID, Required: true, Description: "The dashboard."}),
		Audit:   usecase.AuditDeclaration{Action: DashboardReadAction},
		Handler: trail.HistoryHandler("dashboard_id", h.Execute),
	}, dashboardTarget)
}

// dashboardSettingActs are a dashboard's own acts. A digest is a reader's own setting, so who
// subscribed to one or removed it stays out of the dashboard's history, as a post's readers stay
// out of the post's.
var dashboardSettingActs = []audit.Action{
	DashboardCreatedAction, DashboardUpdatedAction, DashboardDeletedAction, DashboardRestoredAction,
}

// history reads the object's page of the trail in a read-only transaction; empty actions read
// every act on it.
func (s Steward) history(
	ctx context.Context, actor appshared.ActorContext, history trail.ObjectHistory, target string, id shared.ID,
	actions []audit.Action, cursor string, size int,
) (trail.Page, error) {
	var page trail.Page
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = history.Read(ctx, trail.HistoryQuery{TargetType: target, TargetID: id, Actions: actions, Cursor: cursor, Size: size})
		return err
	})
	return page, err
}
