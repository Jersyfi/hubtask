// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting

import (
	"context"
	"slices"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	SetModuleStandardSetName = "SetModuleStandardSet"

	// StandardSetChangedAction is the trail's code of a standard set saved (UC-WRK-50 check 10).
	// Stable: an auditor filters on it (audit.md §2).
	StandardSetChangedAction audit.Action = "module.standard_set_changed"
)

// SetModuleStandardSet saves which of a product's allowed options a hub gets when it adds the
// product: each named ON (in the set) or AVAILABLE (outside it), at the workspace, in one write
// (UC-WRK-50 check 10). No hub using the product changes: each storing nothing for an option keeps
// what it had as its own.
type SetModuleStandardSet struct{ Modules Modules }

// Execute writes the set and answers every option of the product at the workspace afterwards.
func (h SetModuleStandardSet) Execute(
	ctx context.Context, actor appshared.ActorContext, key module.Key, set map[string]string,
) ([]OptionRow, error) {
	m := h.Modules
	names := slices.Sorted(func(yield func(string) bool) {
		for name := range set {
			if !yield(name) {
				return
			}
		}
	})
	options := make([]module.Option, 0, len(names))
	for _, name := range names {
		option, known := module.LookupOption(module.OptionRef{Module: key, Option: name})
		if !known {
			return nil, shared.ErrNotFound.WithDetail(module.OptionUnknownCode).
				WithParams(map[string]string{"module": string(key), "option": name})
		}
		// A flag is never in a standard set: a hub adds it by a deliberate act (application §3.1).
		if value := set[name]; option.IsFlag() || (value != module.ValueOn && value != module.ValueAvailable) {
			return nil, shared.ErrValidation.WithDetail(module.OptionValueInvalidCode).
				WithFields(shared.FieldError{Path: "/options/" + name, Code: module.OptionValueInvalidCode})
		}
		options = append(options, option)
	}
	where, err := m.optionPlace(ctx, actor, "", "")
	if err != nil {
		return nil, err
	}
	if err := m.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Path: where.path, Action: StandardSetChangedAction,
		TokenScope: workspaceWriteScope, TargetType: moduleTarget, TargetID: where.target,
	}); err != nil {
		return nil, err
	}
	var rows []OptionRow
	err = m.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if m.Hold != nil {
			if err := m.Hold.Hold(ctx); err != nil {
				return err
			}
		}
		before, err := m.layers(ctx, where.walk)
		if err != nil {
			return err
		}
		now := m.Clock.Now()
		layers := before
		for _, option := range options {
			// The *Allowed* switch above the set decides what may be in it; the set changes no
			// option's allowance.
			if !module.ResolveOption(option, true, layers...).InUse {
				return domain.ErrNotAllowed(option.SettingKey())
			}
			if err := m.writeOption(ctx, actor, where, option, set[option.Key], layers, now); err != nil {
				return err
			}
			if layers, err = m.layers(ctx, where.walk); err != nil {
				return err
			}
		}
		changes := []audit.Change{}
		var kept []shared.ID
		for _, option := range options {
			from, to := optionResolution(option, before).Effective, optionResolution(option, layers).Effective
			if from != to {
				changes = append(changes, audit.Change{Field: string(option.SettingKey()), Classification: audit.Open, From: from, To: to})
			}
			pinned, err := m.keepHubsOption(ctx, where, option, before, layers, now)
			if err != nil {
				return err
			}
			kept = append(kept, pinned...)
		}
		if len(kept) > 0 {
			changes = append(changes, audit.Change{Field: "hubs_kept", Classification: audit.Open, To: len(kept)})
		}
		rows = optionRows(key, layers)
		if err := m.announcePlace(ctx, actor, where); err != nil {
			return err
		}
		if err := m.announceHubs(ctx, actor, kept); err != nil {
			return err
		}
		return m.Audit.Append(ctx, audit.Entry{
			TenantID: actor.TenantID, OccurredAt: now, Action: StandardSetChangedAction,
			Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
			ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
			TargetType: moduleTarget, TargetID: where.target,
			Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
			Changes: audit.Changes(changes...),
		})
	})
	return rows, err
}

// Descriptor is SetModuleStandardSet's catalogue entry.
func (h SetModuleStandardSet) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       SetModuleStandardSetName,
		Permission: service.PermissionStructure,
		Summary: "Saves a product's standard set: which of its allowed options a hub gets when it " +
			"adds the product, each ON (in the set) or AVAILABLE (outside it), at the workspace in " +
			"one write. An option not allowed there is refused; no hub using the product changes.",
		SideEffects: "Stores each option's value and writes one audit entry. Each hub using the product " +
			"that stores nothing for an option whose set changed keeps the value it had as its own.",
		TokenScope: workspaceWriteScope,
		Input: []usecase.Field{
			{Name: "module", Kind: usecase.KindString, Required: true, Enum: moduleEnum(), Description: "The product."},
			{Name: "options", Kind: usecase.KindObject, Required: true,
				Description: "Each option's key and ON or AVAILABLE."},
		},
		Audit: usecase.AuditDeclaration{
			Action: StandardSetChangedAction, TargetType: moduleTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a standard set is the workspace's, not an item's; the write is in the audit trail.",
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			key, err := module.Parse(in.String("module"))
			if err != nil {
				return nil, err
			}
			raw, _ := in["options"].(map[string]any)
			set := make(map[string]string, len(raw))
			for name, value := range raw {
				text, _ := value.(string)
				set[name] = text
			}
			rows, err := h.Execute(ctx, actor, key, set)
			if err != nil {
				return nil, err
			}
			return OptionsOutput(rows), nil
		}),
	}
}
