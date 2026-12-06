// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"strconv"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// answerReadable answers a query's parent leaves with the parents they name that the reader may
// read, its goals leaves and grouping with the places whose goals the reader reads, and its
// ancestor leaves and grouping by parent or ancestor with the collections the reader reads, so that a parent in another place matches, or heads a group, only where S1 would show its
// id (UC-WRK-48). A door without the reading refuses the key rather
// than answering it unbounded.
func (h QueryItems) answerReadable(ctx context.Context, actor appshared.ActorContext, spec view.Spec) (view.Spec, error) {
	if view.NeedsOf(spec.Filter).Readable {
		if !h.Parts.Reads() {
			return view.Spec{}, shared.ErrValidation.WithDetail("query.key_not_here").
				WithParams(map[string]string{"field": view.FieldParent})
		}
		permitted, err := h.Parts.Permitted(ctx, actor, view.ParentsNamed(spec.Filter))
		if err != nil {
			return view.Spec{}, err
		}
		answered := spec.Filter.AnswerReadable(permitted)
		spec.Filter = &answered
	}
	if asker := spec.CollectionsAskedBy(); asker != "" {
		readable, err := h.readableCollections(ctx, actor, asker)
		if err != nil {
			return view.Spec{}, err
		}
		spec = spec.AnswerCollections(readable)
	}
	if spec.NamesGoals() {
		places, err := h.readableGoalPlaces(ctx, actor)
		if err != nil {
			return view.Spec{}, err
		}
		spec = spec.AnswerGoals(places)
	}
	return spec, nil
}

// GoalPlaces answers the hubs that hold a live goal, and whether the workspace holds one.
type GoalPlaces interface {
	GoalPlaces(ctx context.Context) ([]shared.ID, bool, error)
}

// readableGoalPlaces are the places holding a goal where the reader reads goals: READ at the
// goal's place, the goals module's rule (visibleGoals). Unwired, it refuses the field.
func (h QueryItems) readableGoalPlaces(ctx context.Context, actor appshared.ActorContext) (view.GoalPlaces, error) {
	if h.GoalPlaces == nil || h.Reader == nil || h.GoalsInUse == nil {
		return view.GoalPlaces{}, shared.ErrValidation.WithDetail("query.key_not_here").
			WithParams(map[string]string{"field": view.FieldGoals})
	}
	var (
		hubs      []shared.ID
		workspace bool
	)
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		hubs, workspace, err = h.GoalPlaces.GoalPlaces(ctx)
		return err
	})
	if err != nil {
		return view.GoalPlaces{}, err
	}
	paths := make([][]identity.Scope, 0, len(hubs)+1)
	for _, hub := range hubs {
		paths = append(paths, placeOf(hub))
	}
	if workspace {
		paths = append(paths, placeOf(""))
	}
	readable := view.GoalPlaces{Hubs: []shared.ID{}}
	if len(paths) == 0 {
		return readable, nil
	}
	allowed, err := h.Reader.Permitted(ctx, actor, access.Request{
		Permission: service.PermissionRead, Action: ItemReadAction, TokenScope: itemsRead, TargetType: "goal",
	}, paths)
	if err != nil {
		return view.GoalPlaces{}, err
	}
	for i, hub := range hubs {
		if i < len(allowed) && allowed[i] {
			on, err := h.goalsOn(ctx, actor, hub)
			if err != nil {
				return view.GoalPlaces{}, err
			}
			if on {
				readable.Hubs = append(readable.Hubs, hub)
			}
		}
	}
	if workspace && len(allowed) > len(hubs) && allowed[len(hubs)] {
		if readable.Workspace, err = h.goalsOn(ctx, actor, ""); err != nil {
			return view.GoalPlaces{}, err
		}
	}
	return readable, nil
}

// goalsOn answers whether Goals is in use at a goal's hub, or at the workspace for "": where it is
// off its goals are read by nothing (T-35). A refusal that is not the reader's fails the read.
func (h QueryItems) goalsOn(ctx context.Context, actor appshared.ActorContext, hub shared.ID) (bool, error) {
	err := h.GoalsInUse.RequireOption(ctx, actor, hub, "", module.OptionRef{Module: module.Goals})
	var refusal *shared.Error
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &refusal) && refusal.Category != shared.CategoryUnavailable && refusal.Category != shared.CategoryInternal:
		return false, nil
	default:
		return false, err
	}
}

// collectionsPage is the largest page the adapter answers in one statement: the readable collections
// at MaxSummaryCollections are two statements, not ten.
const collectionsPage = 1000

// readableCollections are the workspace's collections, archived ones included, that the reader
// may read, asked as one batch. At most MaxSummaryCollections: the list is one bound parameter.
// Unwired, it refuses the field that asked.
func (h QueryItems) readableCollections(ctx context.Context, actor appshared.ActorContext, asker string) ([]shared.ID, error) {
	if h.Collections == nil || h.Reader == nil {
		return nil, shared.ErrValidation.WithDetail("query.key_not_here").
			WithParams(map[string]string{"field": asker})
	}
	var rows []repository.CollectionInHub
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		page := repository.Page{Size: collectionsPage}
		for {
			read, err := h.Collections.InOrder(ctx, repository.CollectionQuery{
				IncludePrivate: true, IncludeArchived: true, Page: page,
			})
			if err != nil {
				return err
			}
			rows = append(rows, read.Collections...)
			if len(rows) > MaxSummaryCollections {
				return shared.ErrValidation.WithDetail("query.workspace_too_large").
					WithParams(map[string]string{"maximum": strconv.Itoa(MaxSummaryCollections)})
			}
			if !read.Info.HasMore {
				return nil
			}
			page.Cursor = read.Info.NextCursor
		}
	})
	if err != nil {
		return nil, err
	}
	readable := []shared.ID{}
	if len(rows) == 0 {
		return readable, nil
	}
	paths := make([][]identity.Scope, 0, len(rows))
	for _, row := range rows {
		paths = append(paths, containerPath(row.Collection))
	}
	allowed, err := h.Reader.Permitted(ctx, actor, access.Request{
		Permission: service.PermissionRead, Action: ItemReadAction, TokenScope: itemsRead, TargetType: containerTarget,
	}, paths)
	if err != nil {
		return nil, err
	}
	for i, row := range rows {
		if i < len(allowed) && allowed[i] {
			readable = append(readable, row.Collection.ID)
		}
	}
	return readable, nil
}
