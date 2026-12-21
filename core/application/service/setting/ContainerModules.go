// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting

import (
	"context"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	settingdomain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	ListContainerModulesName = "ListContainerModules"

	containersReadScope = "containers:read"
	containerTarget     = "container"
)

// ListContainerModules answers the modules on at a hub, or at the hub a collection is in, to
// whoever may read it (UC-INS-21 check 3): the set a hub's and a collection's screens are drawn
// for, where the capabilities' `modules_on` is the workspace's. ListModules answers the same
// resolution with its sources, and only to whoever may shape the workspace.
type ListContainerModules struct{ Modules Modules }

// Execute reads the place, asks for READ on it and resolves its hub's modules.
func (h ListContainerModules) Execute(ctx context.Context, actor appshared.ActorContext, containerID shared.ID) (module.Set, error) {
	on, _, err := h.Here(ctx, actor, containerID)
	return on, err
}

// Here is Execute with the options in use at the place: at the hub, or at the collection itself.
func (h ListContainerModules) Here(
	ctx context.Context, actor appshared.ActorContext, containerID shared.ID,
) (module.Set, []module.OptionRef, error) {
	var container work.Container
	err := h.Modules.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := h.Modules.Containers.Find(ctx, containerID)
		container = found
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	if err := h.Modules.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRead, Path: service.ContainerScopes(container),
		Action: ModulesReadAction, TokenScope: containersReadScope,
		TargetType: containerTarget, TargetID: container.ID,
	}); err != nil {
		return nil, nil, err
	}
	if h.Modules.Settings == nil || actor.TenantID.IsZero() {
		return module.Set{}, nil, nil
	}
	where := GatePlace{Hub: container.ID}
	if container.Type != work.ContainerHub {
		where = GatePlace{Hub: container.ParentID, Collection: container.ID}
	}
	var on module.Set
	var options []module.OptionRef
	err = h.Modules.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, layers, err := h.Modules.at(ctx, actor, where, flagsOf()...)
		if err != nil {
			return err
		}
		on = found
		for _, option := range module.Options() {
			if module.ResolveOption(option, on.Has(option.Module), layers...).InUse {
				options = append(options, option.Ref())
			}
		}
		return nil
	})
	return on, options, err
}

// HubsOn answers the modules on at each hub named, as Here answers one hub's, in one read of the
// settings: the hub list's `viewer`. It authorises nothing: the caller has asked READ on each hub.
func (m Modules) HubsOn(ctx context.Context, actor appshared.ActorContext, hubs []shared.ID) (map[shared.ID]module.Set, error) {
	found := make(map[shared.ID]module.Set, len(hubs))
	if m.Settings == nil || actor.TenantID.IsZero() || len(hubs) == 0 {
		for _, hub := range hubs {
			found[hub] = module.Set{}
		}
		return found, nil
	}
	walk := []settingrepo.Place{{Level: settingdomain.LevelWorkspace, ScopeID: actor.TenantID}}
	for _, hub := range hubs {
		walk = append(walk, settingrepo.Place{Level: settingdomain.LevelHub, ScopeID: hub})
	}
	err := m.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		layers, err := m.layers(ctx, walk)
		if err != nil {
			return err
		}
		// The installation's, the plan's and the workspace's layers, then one per hub.
		for i, hub := range hubs {
			found[hub] = module.SetOf(module.Resolve(layers[0], layers[1], layers[2], layers[3+i]))
		}
		return nil
	})
	return found, err
}

// Descriptor is ListContainerModules' catalogue entry.
func (h ListContainerModules) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListContainerModulesName,
		Permission: service.PermissionRead,
		Summary: "Lists the modules of the suite on at a hub, or at the hub a collection is in: what " +
			"its screens, menus and fields are drawn for, with the options in use there - at a " +
			"collection, at the collection itself. A hub narrows the workspace.",
		SideEffects: "None. Reads only.",
		ReadOnly:    true,
		TokenScope:  containersReadScope,
		Input: []usecase.Field{
			{Name: "container_id", Kind: usecase.KindID, Required: true, Description: "The hub or collection."},
		},
		Audit: usecase.AuditDeclaration{Action: ModulesReadAction, TargetType: containerTarget, Severity: audit.SeverityInfo},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a read changes nothing, and a module is not an item.",
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			id, err := in.ID("container_id")
			if err != nil {
				return nil, err
			}
			on, options, err := h.Here(ctx, actor, id)
			if err != nil {
				return nil, err
			}
			keys := make([]string, 0, len(on))
			for _, key := range on {
				keys = append(keys, string(key))
			}
			names := make([]string, 0, len(options))
			for _, option := range options {
				names = append(names, option.String())
			}
			return usecase.Output{"modules_on": keys, "options_on": names}, nil
		}),
	}
}
