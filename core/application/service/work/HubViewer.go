// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// HubRoles is the access service's answer to the caller's own role along several paths at once.
type HubRoles interface {
	RolesAlong(ctx context.Context, actor appshared.ActorContext, paths [][]identity.Scope) ([]identity.Role, []bool, error)
}

// HubModules is the module service's answer to the modules on at several hubs at once.
type HubModules interface {
	HubsOn(ctx context.Context, actor appshared.ActorContext, hubs []shared.ID) (map[shared.ID]module.Set, error)
}

// HubViewer fills the hub list's `viewer` (`expand=viewer`): the caller's role at each hub, the
// modules on there and how many pages there they own whose verification ran out - in one read
// each for the whole page, so a page load reads the same at 10 hubs as at 60. It tells a person
// only about themselves, and only for the hubs the list already narrowed to what they may read.
type HubViewer struct {
	Roles   HubRoles
	Modules HubModules
	Reviews repository.ReviewPages
	// PageReaders is who a restricted page admits: one that shuts its owner out is not counted, as
	// the hub's page list does not show it to them.
	PageReaders PageReaders
	UnitOfWork  persistence.UnitOfWork
	Clock       clock.Clock
}

// wired says whether every part is there; a build without one answers no viewer.
func (v HubViewer) wired() bool {
	return v.Roles != nil && v.Modules != nil && v.Reviews != nil && v.PageReaders != nil && v.UnitOfWork != nil && v.Clock != nil
}

// of answers each hub's viewer by its identifier; rows of collections carry none.
func (v HubViewer) of(
	ctx context.Context, actor appshared.ActorContext, containers []domain.Container,
) (map[shared.ID]usecase.Output, error) {
	var hubs []shared.ID
	var paths [][]identity.Scope
	for _, container := range containers {
		if container.Type == domain.ContainerHub {
			hubs = append(hubs, container.ID)
			paths = append(paths, containerPath(container))
		}
	}
	viewers := make(map[shared.ID]usecase.Output, len(hubs))
	if len(hubs) == 0 {
		return viewers, nil
	}
	roles, held, err := v.Roles.RolesAlong(ctx, actor, paths)
	if err != nil {
		return nil, err
	}
	modules, err := v.Modules.HubsOn(ctx, actor, hubs)
	if err != nil {
		return nil, err
	}
	var wiki []shared.ID
	for _, hub := range hubs {
		if modules[hub].Has(module.Knowledge) {
			wiki = append(wiki, hub)
		}
	}
	reviews, err := v.reviews(ctx, actor, wiki)
	if err != nil {
		return nil, err
	}
	for i, hub := range hubs {
		var role any
		if held[i] {
			role = string(roles[i])
		}
		on := make([]string, 0, len(modules[hub]))
		for _, key := range modules[hub] {
			on = append(on, string(key))
		}
		viewers[hub] = usecase.Output{"role": role, "modules_on": on, "pages_to_review": reviews[hub]}
	}
	return viewers, nil
}

// reviews counts, per hub, the caller's pages to review that the hub's page list would show them:
// none for a token that may not read pages, and none a restriction keeps from the caller.
func (v HubViewer) reviews(ctx context.Context, actor appshared.ActorContext, hubs []shared.ID) (map[shared.ID]int, error) {
	counts := map[shared.ID]int{}
	if len(hubs) == 0 || !actor.HasScope(itemsRead) {
		return counts, nil
	}
	now := v.Clock.Now()
	err := v.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		due, err := v.Reviews.PagesToReview(ctx, actor.AccountID, hubs, now)
		if err != nil || len(due) == 0 {
			return err
		}
		var pages []shared.ID
		for _, found := range due {
			pages = append(pages, found...)
		}
		// An unrestricted page has no row in the answer, and its zero Readers admits.
		readers, err := v.PageReaders.Readers(ctx, pages)
		if err != nil {
			return err
		}
		for hub, found := range due {
			for _, page := range found {
				if readers[page].Admits(actor.AccountID) {
					counts[hub]++
				}
			}
		}
		return nil
	})
	return counts, err
}
