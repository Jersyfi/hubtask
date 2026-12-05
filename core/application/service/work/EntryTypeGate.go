// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"slices"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// chooseEntryType answers the type key a new entry of the level is written with, and the level's
// profile narrowed by that type's behaviours (UC-FLW-01 check 3), among the types the
// collection offers on the level (nil: every one) and the entry's hub may use (check 10): another
// hub's own type is unknown here. Without a registry every entry is its level's system type and
// the profile is unchanged.
func chooseEntryType(
	ctx context.Context, types repository.EntryTypes, level domain.ItemType, key string,
	parent *domain.WorkItem, profile domain.CapabilityProfile, offered []string, hub shared.ID,
) (string, domain.CapabilityProfile, error) {
	if types == nil {
		return "", profile, nil
	}
	rows, err := types.List(ctx)
	if err != nil {
		return "", profile, err
	}
	registry := domain.NewEntryTypes(rows)
	var parentType *domain.EntryType
	if parent != nil {
		of := registry.Of(parent.Type, parent.EntryType)
		parentType = &of
	}
	chosen, err := registry.Within(hub).ChooseAmong(level, key, parentType, offered)
	if err != nil {
		return "", profile, err
	}
	return chosen, registry.Of(level, chosen).Narrow(profile), nil
}

// requireTypesForms refuses a type other than the level's own where Workflows' Types and forms is out
// of use at the entry's place (contract C-2), at the field that names it; a system type's key is
// never gated. Without options to ask it refuses, as every option lookup that cannot resolve does.
func requireTypesForms(
	ctx context.Context, options LadderOptions, actor appshared.ActorContext, key string, hub, collection shared.ID,
) error {
	if key == "" || slices.ContainsFunc(domain.SystemEntryTypes(), func(t domain.EntryType) bool { return t.Key == key }) {
		return nil
	}
	err := module.OptionRefusal(module.TypesForms, module.OptionOffCode)
	if options != nil {
		err = options.RequireOption(ctx, actor, hub, collection, module.TypesForms)
	}
	var refusal *shared.Error
	if errors.As(err, &refusal) {
		return refusal.WithFields(shared.FieldError{Path: "/entry_type", Code: refusal.DetailCode})
	}
	return err
}

// narrowByEntryType takes from an entry's profile what its type switches off. Only a type of the
// workspace's own, or a shaped system type, can: an entry of an unshaped system type keeps its
// level's profile, so a workspace without a registry row pays no read.
func narrowByEntryType(
	ctx context.Context, types repository.EntryTypes, item domain.WorkItem, profile domain.CapabilityProfile,
) (domain.CapabilityProfile, error) {
	if types == nil {
		return profile, nil
	}
	rows, err := types.List(ctx)
	if err != nil {
		return profile, err
	}
	if len(rows) == 0 {
		return profile, nil
	}
	return domain.NewEntryTypes(rows).Of(item.Type, item.EntryType).Narrow(profile), nil
}

// admitsUnder refuses an existing entry placed underneath a parent whose type leaves the entry's
// type out (UC-FLW-01 check 9). Without a registry, or with no row in it, every placement stands.
func (g EntryGate) admitsUnder(ctx context.Context, parent *domain.WorkItem, entry domain.WorkItem) error {
	if g.EntryTypes == nil || parent == nil {
		return nil
	}
	rows, err := g.EntryTypes.List(ctx)
	if err != nil || len(rows) == 0 {
		return err
	}
	return domain.NewEntryTypes(rows).AdmitsUnder(parent, entry)
}

// hubOf is the hub a collection sits in (I-C1).
func hubOf(collection domain.Container) shared.ID { return collection.ParentID }

// keepsHubTypes refuses moving an entry and its subtree out of a hub while one of them carries a
// type defined at that hub (UC-FLW-01 check 10): outside the hub nothing may use it, and changing
// it silently would drop what the type's form holds. The entries' types are changed first.
func keepsHubTypes(
	ctx context.Context, types repository.EntryTypes, item domain.WorkItem, from, to shared.ID,
) error {
	if types == nil || from == to || from.IsZero() {
		return nil
	}
	bound, err := types.OfHubUnder(ctx, item.Path, from)
	if err != nil {
		return err
	}
	if bound {
		return hubBound()
	}
	return nil
}

func hubBound() error {
	return shared.ErrConflict.WithDetail("entry_types.hub_bound").
		WithFields(shared.FieldError{Path: "/entry_type", Code: "entry_types.hub_bound"})
}

// keepsHubWorkflows refuses moving a collection out of its hub while the collection's own scheme
// row runs a workflow defined at that hub (UC-FLW-02 check 9): outside the hub nothing may run it.
// The row is changed first, which moves the entries' statuses with a preview.
func keepsHubWorkflows(ctx context.Context, workflows repository.Workflows, collection, from, to shared.ID) error {
	if workflows == nil || from == to || from.IsZero() {
		return nil
	}
	schemes, err := workflows.Schemes(ctx)
	if err != nil {
		return err
	}
	var keys []string
	for _, scheme := range schemes {
		if scheme.ContainerID == collection {
			keys = append(keys, scheme.WorkflowKey)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	rows, err := workflows.List(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if row.HubID == from && slices.Contains(keys, row.Key) {
			return shared.ErrConflict.WithDetail("workflows.hub_bound").
				WithFields(shared.FieldError{Path: "/parent_id", Code: "workflows.hub_bound"})
		}
	}
	return nil
}
