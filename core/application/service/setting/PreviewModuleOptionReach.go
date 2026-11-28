// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting

import (
	"context"
	"maps"
	"slices"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	PreviewModuleOptionReachName = "PreviewModuleOptionReach"

	// ModuleOptionReachPreviewedAction is the code a refused preview is recorded under.
	ModuleOptionReachPreviewedAction audit.Action = "module.option_reach_previewed"
)

// PreviewModuleOptionReach answers what leaving an option out at a place hides, before the write
// (UC-WRK-50 check 8, *Hide <option>*): how many people reach the place while the option is in use
// there, and how many objects of each kind it holds; nothing where it is out of use already.
// Counts, never who (rule 10).
type PreviewModuleOptionReach struct {
	Modules Modules
	People  People
	Objects settingrepo.OptionReach
}

// OptionReach is the answer.
type OptionReach struct {
	Option              module.OptionRef
	HubID, CollectionID shared.ID
	On                  bool
	People              int
	Objects             map[string]int
}

// Execute counts in one read-only transaction, asked as the option's read is.
func (h PreviewModuleOptionReach) Execute(
	ctx context.Context, actor appshared.ActorContext, ref module.OptionRef, hubID, collectionID shared.ID,
) (OptionReach, error) {
	m := h.Modules
	option, known := module.LookupOption(ref)
	if !known {
		return OptionReach{}, shared.ErrNotFound.WithDetail(module.OptionUnknownCode).
			WithParams(map[string]string{"module": string(ref.Module), "option": ref.Option})
	}
	if !collectionID.IsZero() && !option.Collection {
		return OptionReach{}, shared.ErrValidation.WithDetail(module.OptionHubOnlyCode).
			WithFields(shared.FieldError{Path: "/collection_id", Code: module.OptionHubOnlyCode})
	}
	where, err := m.optionPlace(ctx, actor, hubID, collectionID)
	if err != nil {
		return OptionReach{}, err
	}
	if err := m.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Alternative: service.PermissionReadConfiguration,
		Path: where.path, Action: ModuleOptionReachPreviewedAction, TokenScope: workspaceReadScope,
		TargetType: moduleTarget, TargetID: where.target,
	}); err != nil {
		return OptionReach{}, err
	}
	if h.People == nil || h.Objects == nil {
		return OptionReach{}, shared.ErrInternal.WithDetail("module.reach_unwired")
	}
	if !collectionID.IsZero() && hubID.IsZero() {
		hubID = where.walk[1].ScopeID
	}
	reach := OptionReach{Option: ref, HubID: hubID, CollectionID: collectionID, Objects: map[string]int{}}
	err = m.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		layers, err := m.layers(ctx, where.walk, flagsOf(ref.Module)...)
		if err != nil {
			return err
		}
		reach.On = slices.ContainsFunc(optionRows(ref.Module, layers), func(row OptionRow) bool {
			return row.Option.Key == ref.Option && row.InUse
		})
		if !reach.On {
			return nil
		}
		if reach.People, err = h.People.PeopleReaching(ctx, hubID); err != nil {
			return err
		}
		reach.Objects, err = h.Objects.CountOptionReach(ctx, ref, hubID, collectionID)
		return err
	})
	return reach, err
}

// Descriptor is the catalogue entry.
func (h PreviewModuleOptionReach) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       PreviewModuleOptionReachName,
		Permission: service.PermissionStructure,
		Summary: "Answers what leaving an option of a product out at the workspace, a hub or a " +
			"collection would hide, before the write: how many people reach the place while the " +
			"option is in use there, and how many objects of each kind it holds; nothing where it " +
			"is out of use already. Counts, never who.",
		SideEffects: "None.",
		ReadOnly:    true,
		TokenScope:  workspaceReadScope,
		Input: []usecase.Field{
			{Name: "module", Kind: usecase.KindString, Required: true, Enum: moduleEnum(), Description: "The product."},
			{Name: "option", Kind: usecase.KindString, Required: true, Description: "The option's key, own_levels."},
			{Name: "hub_id", Kind: usecase.KindID, Description: "A hub of the workspace; omitted is the workspace."},
			{Name: "collection_id", Kind: usecase.KindID, Description: "A collection, for an option a collection may leave out."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ModuleOptionReachPreviewedAction, TargetType: moduleTarget, Severity: audit.SeverityInfo,
		},
		Activity: usecase.ActivityDeclaration{Exempt: "a preview writes nothing."},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			key, err := module.Parse(in.String("module"))
			if err != nil {
				return nil, err
			}
			hubID, err := optionalID(in, "hub_id")
			if err != nil {
				return nil, err
			}
			collectionID, err := optionalID(in, "collection_id")
			if err != nil {
				return nil, err
			}
			reach, err := h.Execute(ctx, actor, module.OptionRef{Module: key, Option: in.String("option")}, hubID, collectionID)
			if err != nil {
				return nil, err
			}
			objects := make([]usecase.Output, 0, len(reach.Objects))
			for _, kind := range slices.Sorted(maps.Keys(reach.Objects)) {
				objects = append(objects, usecase.Output{"kind": kind, "count": reach.Objects[kind]})
			}
			out := usecase.Output{
				"module": string(reach.Option.Module), "option": reach.Option.Option, "on": reach.On,
				"people": reach.People, "objects": objects,
			}
			if !reach.HubID.IsZero() {
				out["hub_id"] = reach.HubID.String()
			}
			if !reach.CollectionID.IsZero() {
				out["collection_id"] = reach.CollectionID.String()
			}
			return out, nil
		}),
	}
}
