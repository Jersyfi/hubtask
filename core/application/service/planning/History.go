// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package planning

import (
	"context"

	trail "github.com/Jersyfi/hubtask/core/application/service/audit"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

const (
	ListSprintHistoryName  = "ListSprintHistory"
	ListReleaseHistoryName = "ListReleaseHistory"
)

// ListSprintHistory reads a sprint's history from the trail, for whoever reads the sprint.
type ListSprintHistory struct {
	Planner Planner
	History trail.ObjectHistory
}

// Execute reads one page.
func (h ListSprintHistory) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, cursor string, size int) (trail.Page, error) {
	sprint, err := h.Planner.sprint(ctx, actor, id, service.PermissionRead, SprintReadAction, itemsRead)
	if err != nil {
		return trail.Page{}, err
	}
	return h.Planner.history(ctx, actor, h.History, sprintTarget, sprint.ID, cursor, size)
}

// Descriptor is the catalogue entry.
func (h ListSprintHistory) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListSprintHistoryName, Permission: service.PermissionRead, Option: module.Sprints, InTrash: true,
		Summary: "A sprint's history, newest first: who planned, changed, started, closed, trashed or restored " +
			"it and moved entries in and out, and when. Read from the audit trail without the request's " +
			"context; a value only as the entry holds it.",
		SideEffects: "None. Reads only.", TokenScope: itemsRead, ReadOnly: true,
		Input:   trail.HistoryFields(usecase.Field{Name: "sprint_id", Kind: usecase.KindID, Required: true, Description: "The sprint."}),
		Audit:   usecase.AuditDeclaration{Action: SprintReadAction},
		Handler: trail.HistoryHandler("sprint_id", h.Execute),
	}, sprintTarget)
}

// ListReleaseHistory reads a release's history from the trail, for whoever reads the release.
type ListReleaseHistory struct {
	Planner Planner
	History trail.ObjectHistory
}

// Execute reads one page.
func (h ListReleaseHistory) Execute(ctx context.Context, actor appshared.ActorContext, id shared.ID, cursor string, size int) (trail.Page, error) {
	release, err := h.Planner.release(ctx, actor, id, service.PermissionRead, ReleaseReadAction, itemsRead)
	if err != nil {
		return trail.Page{}, err
	}
	return h.Planner.history(ctx, actor, h.History, releaseTarget, release.ID, cursor, size)
}

// Descriptor is the catalogue entry.
func (h ListReleaseHistory) Descriptor() usecase.Descriptor {
	return descriptor(usecase.Descriptor{
		Name: ListReleaseHistoryName, Permission: service.PermissionRead, Option: module.Releases, InTrash: true,
		Summary: "A release's history, newest first: who planned, changed, published, trashed or restored it " +
			"and moved entries in and out, and when. Read from the audit trail without the request's " +
			"context; a value only as the entry holds it.",
		SideEffects: "None. Reads only.", TokenScope: itemsRead, ReadOnly: true,
		Input:   trail.HistoryFields(usecase.Field{Name: "release_id", Kind: usecase.KindID, Required: true, Description: "The release."}),
		Audit:   usecase.AuditDeclaration{Action: ReleaseReadAction},
		Handler: trail.HistoryHandler("release_id", h.Execute),
	}, releaseTarget)
}

// history reads the object's page of the trail in a read-only transaction.
func (p Planner) history(
	ctx context.Context, actor appshared.ActorContext, history trail.ObjectHistory, target string, id shared.ID,
	cursor string, size int,
) (trail.Page, error) {
	var page trail.Page
	err := p.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		page, err = history.Read(ctx, trail.HistoryQuery{TargetType: target, TargetID: id, Cursor: cursor, Size: size})
		return err
	})
	return page, err
}
