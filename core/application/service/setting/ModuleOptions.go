// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package setting

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	ListModuleOptionsName = "ListModuleOptions"
	SetModuleOptionName   = "SetModuleOption"

	// ModuleOptionSwitchedAction is the trail's code of an option written (UC-WRK-50 check 9).
	// Stable: an auditor filters on it (audit.md §2).
	ModuleOptionSwitchedAction audit.Action = "module.option_switched"

	// OptionInherit leaves an option to the level above.
	OptionInherit = "INHERIT"
)

// OptionRow is one option as a place resolves it: the value in force with its source and lock, and
// whether it is in use there.
type OptionRow struct {
	Option     module.Option
	Resolution domain.Resolution
	InUse      bool
	// Storable is what the place may store under the levels above (module.Storable); nil for a flag.
	Storable []string
}

// optionPlaceOf finds the workspace, a hub or a collection and the places an option resolves
// through; a collection names its hub, and a hub_id beside it must be that hub.
func (m Modules) optionPlaceOf(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID) (place, error) {
	if collectionID.IsZero() {
		return m.placeOf(ctx, actor, hubID)
	}
	collection, err := m.Containers.Find(ctx, collectionID)
	if err != nil {
		return place{}, err
	}
	if collection.Type != work.ContainerCollection || (!hubID.IsZero() && hubID != collection.ParentID) {
		return place{}, shared.ErrValidation.WithDetail("usecase.input_invalid").
			WithFields(shared.FieldError{Path: "/collection_id", Code: "usecase.input_invalid"})
	}
	workspace := settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: actor.TenantID}
	hub := settingrepo.Place{Level: domain.LevelHub, ScopeID: collection.ParentID}
	at := settingrepo.Place{Level: domain.LevelCollection, ScopeID: collectionID}
	return place{
		at: at, walk: []settingrepo.Place{workspace, hub, at},
		path: service.ContainerScopes(collection), target: collectionID, collection: collection,
	}, nil
}

func (m Modules) optionPlace(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID) (place, error) {
	var where place
	err := m.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := m.optionPlaceOf(ctx, actor, hubID, collectionID)
		where = found
		return err
	})
	return where, err
}

// optionRows resolves every option of the product at the place the layers end at.
func optionRows(key module.Key, layers []domain.Layer) []OptionRow {
	on := module.SetOf(module.Resolve(layers...)).Has(key)
	options := key.Options()
	rows := make([]OptionRow, 0, len(options))
	level, above := layers[len(layers)-1].Level, layers[:len(layers)-1]
	for _, option := range options {
		inUseAbove := module.ResolveOption(option, on, above...).InUse
		rows = append(rows, OptionRow{
			Option: option, Resolution: optionResolution(option, layers),
			InUse:    module.ResolveOption(option, on, layers...).InUse,
			Storable: module.Storable(option, level, optionResolution(option, above), inUseAbove),
		})
	}
	return rows
}

// optionResolution is the value in force through the option's catalogue entry - a flag's own,
// which a hub only narrows.
func optionResolution(option module.Option, layers []domain.Layer) domain.Resolution {
	return domain.Resolve(option.Definition(), layers...)
}

// ListModuleOptions answers every option of one product at the workspace, a hub or a collection
// (specification "levels", contract §7.2).
type ListModuleOptions struct{ Modules Modules }

// Execute reads the options at the place.
func (h ListModuleOptions) Execute(
	ctx context.Context, actor appshared.ActorContext, key module.Key, hubID, collectionID shared.ID,
) ([]OptionRow, error) {
	where, err := h.Modules.optionPlace(ctx, actor, hubID, collectionID)
	if err != nil {
		return nil, err
	}
	if err := h.Modules.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Alternative: service.PermissionReadConfiguration,
		Path: where.path, Action: ModulesReadAction, TokenScope: workspaceReadScope,
		TargetType: moduleTarget, TargetID: where.target,
	}); err != nil {
		return nil, err
	}
	var rows []OptionRow
	err = h.Modules.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		layers, err := h.Modules.layers(ctx, where.walk, flagsOf(key)...)
		rows = optionRows(key, layers)
		return err
	})
	return rows, err
}

// flagAgentCode refuses an agent switching a flag option.
const flagAgentCode = "module.agent_decides_flag_not"

// SetModuleOptionCommand is the input, typed.
type SetModuleOptionCommand struct {
	Option module.OptionRef
	// Value is ON, AVAILABLE, OFF or OptionInherit.
	Value string
	// HubID and CollectionID narrow the write to a hub or a collection; both zero is the workspace.
	HubID, CollectionID shared.ID
	// HubIDs are the existing hubs a workspace's ON or AVAILABLE adds the option in as well.
	HubIDs []shared.ID
}

// SetModuleOption writes one option at the workspace, a hub or a collection, or leaves it to the
// level above (UC-WRK-50 checks 6, 7, 9 and 10). A workspace's write changes no hub using the
// product: whenever what a hub storing nothing resolves to turns, each such hub gets the value it
// had as its own, so a standard set reaches only the hubs that add the product afterwards.
type SetModuleOption struct{ Modules Modules }

// Execute writes the option and answers every option of the product at the place afterwards.
func (h SetModuleOption) Execute(ctx context.Context, actor appshared.ActorContext, cmd SetModuleOptionCommand) ([]OptionRow, error) {
	m := h.Modules
	option, known := module.LookupOption(cmd.Option)
	if !known {
		return nil, shared.ErrNotFound.WithDetail(module.OptionUnknownCode).
			WithParams(map[string]string{"module": string(cmd.Option.Module), "option": cmd.Option.Option})
	}
	if option.IsFlag() && (actor.Kind == appshared.ActorAIAgent || !actor.OnBehalfOf.IsZero()) {
		// A flag option opens something to people without an account: a person decides it.
		return nil, shared.ErrForbidden.WithDetail(flagAgentCode)
	}
	if !slices.Contains([]string{module.ValueOn, module.ValueAvailable, module.ValueOff, OptionInherit}, cmd.Value) {
		return nil, shared.ErrValidation.WithDetail(module.OptionValueInvalidCode).
			WithFields(shared.FieldError{Path: "/value", Code: module.OptionValueInvalidCode})
	}
	atWorkspace := cmd.HubID.IsZero() && cmd.CollectionID.IsZero()
	if len(cmd.HubIDs) > 0 && (!atWorkspace || (cmd.Value != module.ValueOn && cmd.Value != module.ValueAvailable)) {
		return nil, shared.ErrValidation.WithDetail("module.hubs_with_on_only").
			WithFields(shared.FieldError{Path: "/hub_ids", Code: "module.hubs_with_on_only"})
	}
	if err := module.BoundChosenHubs(len(cmd.HubIDs), "/hub_ids"); err != nil {
		return nil, err
	}
	where, err := m.optionPlace(ctx, actor, cmd.HubID, cmd.CollectionID)
	if err != nil {
		return nil, err
	}
	if err := m.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Path: where.path, Action: ModuleOptionSwitchedAction,
		TokenScope: workspaceWriteScope, TargetType: moduleTarget, TargetID: where.target,
	}); err != nil {
		return nil, err
	}
	if option.IsFlag() && atWorkspace {
		// The flag's own writer at the workspace, as its policy operation asks.
		if err := m.Authorizer.Authorize(ctx, actor, access.Request{
			Permission: service.PermissionManageMembers, Path: where.path, Action: ModuleOptionSwitchedAction,
			TokenScope: workspaceWriteScope, TargetType: moduleTarget, TargetID: where.target,
		}); err != nil {
			return nil, err
		}
	}
	chosen, err := m.chosen(ctx, actor, cmd.HubIDs)
	if err != nil {
		return nil, err
	}
	var rows []OptionRow
	err = m.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if m.Hold != nil {
			if err := m.Hold.Hold(ctx); err != nil {
				return err
			}
		}
		layers, err := m.layers(ctx, where.walk, flagsOf(option.Module)...)
		if err != nil {
			return err
		}
		now := m.Clock.Now()
		if err := m.writeOption(ctx, actor, where, option, cmd.Value, layers, now); err != nil {
			return err
		}
		after, err := m.layers(ctx, where.walk, flagsOf(option.Module)...)
		if err != nil {
			return err
		}
		kept, err := m.keepHubsOption(ctx, where, option, layers, after, now)
		if err != nil {
			return err
		}
		if err := m.addOptionAt(ctx, actor, chosen, option, after, now); err != nil {
			return err
		}
		rows = optionRows(option.Module, after)
		before := optionResolution(option, layers).Effective
		if err := m.recordOptionAudit(ctx, actor, where, option, before, optionResolution(option, after).Effective,
			reach{pinned: kept, chosen: chosen}, now); err != nil {
			return err
		}
		if err := m.announcePlace(ctx, actor, where); err != nil {
			return err
		}
		return m.announceHubs(ctx, actor, kept, chosen)
	})
	return rows, err
}

// writeOption checks the value for the place and stores it, or removes the place's own.
func (m Modules) writeOption(
	ctx context.Context, actor appshared.ActorContext, where place, option module.Option, value string,
	layers []domain.Layer, now time.Time,
) error {
	level := where.at.Level
	on := module.SetOf(module.Resolve(layers...))
	if level != domain.LevelWorkspace {
		if err := on.Require(option.Module); err != nil {
			return err
		}
	}
	above := layers[:len(layers)-1]
	if value == OptionInherit {
		// The place's own value goes; a collection still has none of an option it may not leave out.
		if err := module.CheckOptionWrite(option, level, module.ValueOff, true); err != nil {
			return err
		}
	} else {
		inUseAtHub := level == domain.LevelCollection && module.ResolveOption(option, on.Has(option.Module), above...).InUse
		if err := module.CheckOptionWrite(option, level, value, inUseAtHub); err != nil {
			return err
		}
	}
	key := option.SettingKey()
	entry := domain.Entry{Value: optionValue(option, value), Hold: domain.HoldSet, By: actor.AccountID}
	if value != OptionInherit {
		if err := domain.Check(option.Definition(), level, domain.Resolve(option.Definition(), above...), entry); err != nil {
			return err
		}
	}
	deskForms, err := m.deskNeedsForms(ctx, where)
	if err != nil {
		return err
	}
	if err := refuseUnmetOption(layers, on, key, value, entry, deskForms); err != nil {
		return err
	}
	if option.Ref() == module.Drafts && level == domain.LevelHub && value != module.ValueOn {
		if err := m.refuseWaitingDrafts(ctx, where.at.ScopeID); err != nil {
			return err
		}
	}
	if value == OptionInherit {
		_, err := m.Settings.Remove(ctx, where.at, key)
		return err
	}
	return m.Settings.Put(ctx, m.IDs.NewID(), where.at, key, entry, now)
}

// refuseWaitingDrafts refuses leaving a hub's drafts while a draft waits there: its words would be
// seen by nobody and the next write would pass it by (SetSpaceDrafts).
func (m Modules) refuseWaitingDrafts(ctx context.Context, hubID shared.ID) error {
	if m.Drafts == nil {
		return shared.ErrUnavailable.WithDetail("pages.drafts_unavailable")
	}
	pending, err := m.Drafts.Pending(ctx, hubID)
	if err != nil {
		return err
	}
	if pending > 0 {
		return shared.ErrConflict.WithDetail("pages.drafts_pending").
			WithParams(map[string]string{"count": strconv.Itoa(pending)})
	}
	return nil
}

// optionValue is the value as stored: an option's text, or a flag's true or false.
func optionValue(option module.Option, value string) any {
	if option.IsFlag() {
		return value == module.ValueOn
	}
	return value
}

// deskNeedsForms answers whether the desk needs Types and forms at the place: everywhere but at a
// collection none of whose types reaches the portal (UC-WRK-50 check 16).
func (m Modules) deskNeedsForms(ctx context.Context, where place) (bool, error) {
	if where.at.Level != domain.LevelCollection || m.PortalTypes == nil {
		return true, nil
	}
	return m.PortalTypes.OffersThroughPortal(ctx, where.collection)
}

// refuseUnmetOption refuses a write that would leave an option in use without what it needs - or
// use one whose need is not met - before anything is written. Without deskForms the desk's need
// of Types and forms is not asked.
func refuseUnmetOption(
	layers []domain.Layer, on module.Set, key domain.Key, value string, entry domain.Entry, deskForms bool,
) error {
	prospect := slices.Clone(layers)
	last := prospect[len(prospect)-1]
	entries := maps.Clone(last.Entries)
	if entries == nil {
		entries = map[domain.Key]domain.Entry{}
	}
	if value == OptionInherit {
		delete(entries, key)
	} else {
		entries[key] = entry
	}
	prospect[len(prospect)-1] = domain.Layer{Level: last.Level, Entries: entries}
	inUseOver := func(over []domain.Layer) func(module.OptionRef) bool {
		return func(ref module.OptionRef) bool {
			option, known := module.LookupOption(ref)
			return known && module.ResolveOption(option, on.Has(ref.Module), over...).InUse
		}
	}
	waived := func(product module.Key, need module.OptionRef) bool {
		return !deskForms && product == module.ServiceDesk && need == module.TypesForms
	}
	// A need unmet before the write is not this write's: at the workspace an option is in use where
	// it is allowed, so Help articles stands unmet wherever the desk is off.
	before := module.UnmetOptions(module.Options(), on, inUseOver(layers), waived)
	for _, unmet := range module.UnmetOptions(module.Options(), on, inUseOver(prospect), waived) {
		if slices.Contains(before, unmet) {
			continue
		}
		return shared.ErrConflict.WithDetail("module.needed").
			WithFields(shared.FieldError{Path: "/value", Code: "module.needed"}).
			WithParams(map[string]string{"module": unmet.Needed.String(), "needed_by": unmet.Option.String()})
	}
	return nil
}

// emptyHub is a hub that stores nothing, for what such a hub resolves to.
var emptyHub = domain.Layer{Level: domain.LevelHub, Entries: map[domain.Key]domain.Entry{}}

// keepHubsOption writes, when a workspace's write turned what a hub storing nothing for the option
// resolves to, the value such a hub had as its own at every hub that uses the product and stores
// nothing for it, and answers the hubs written (application §3.2, *Pinning*).
func (m Modules) keepHubsOption(
	ctx context.Context, where place, option module.Option, before, after []domain.Layer, now time.Time,
) ([]shared.ID, error) {
	if where.at.Level != domain.LevelWorkspace || option.IsFlag() {
		return nil, nil
	}
	was := module.ResolveOption(option, true, append(slices.Clone(before), emptyHub)...).InUse
	if was == module.ResolveOption(option, true, append(slices.Clone(after), emptyHub)...).InUse {
		return nil, nil
	}
	hubs, err := m.hubsUsing(ctx, option.Module, option.SettingKey(), after)
	if err != nil || len(hubs) == 0 {
		return nil, err
	}
	value := module.ValueOff
	if was {
		value = module.ValueOn
	}
	pin := settingrepo.HubPin{Key: option.SettingKey(), Value: value, Hubs: make([]settingrepo.PinnedHub, 0, len(hubs))}
	for _, hub := range hubs {
		pin.Hubs = append(pin.Hubs, settingrepo.PinnedHub{RowID: m.IDs.NewID(), HubID: hub})
	}
	// Not through domain.Check: the value is what the hub had, and an OFF above refuses it in use.
	return m.Settings.PinHubs(ctx, pin, now)
}

// hubsUsing answers the hubs that store nothing under the key and have the product on, given the
// layers of the workspace (installation, plan, workspace first): two reads whatever their number.
func (m Modules) hubsUsing(ctx context.Context, key module.Key, without domain.Key, workspace []domain.Layer) ([]shared.ID, error) {
	hubs, err := m.Settings.HubsWithout(ctx, without)
	if err != nil || len(hubs) == 0 {
		return nil, err
	}
	places := make([]settingrepo.Place, 0, len(hubs))
	for _, hub := range hubs {
		places = append(places, settingrepo.Place{Level: domain.LevelHub, ScopeID: hub})
	}
	stored, err := m.Settings.At(ctx, places, string(key.SettingKey()))
	if err != nil {
		return nil, err
	}
	above := workspace[:3]
	using := make([]shared.ID, 0, len(hubs))
	for i, layer := range settingrepo.LayersOf(places, stored) {
		if module.SetOf(module.Resolve(append(slices.Clone(above), layer)...)).Has(key) {
			using = append(using, hubs[i])
		}
	}
	return using, nil
}

// addOptionAt stores ON at each chosen hub, under what the workspace now allows.
func (m Modules) addOptionAt(
	ctx context.Context, actor appshared.ActorContext, chosen []shared.ID, option module.Option,
	workspace []domain.Layer, now time.Time,
) error {
	if len(chosen) == 0 {
		return nil
	}
	entry := domain.Entry{Value: optionValue(option, module.ValueOn), Hold: domain.HoldSet, By: actor.AccountID}
	if err := domain.Check(option.Definition(), domain.LevelHub, domain.Resolve(option.Definition(), workspace...), entry); err != nil {
		return err
	}
	for _, hub := range chosen {
		at := settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}
		if err := m.Settings.Put(ctx, m.IDs.NewID(), at, option.SettingKey(), entry, now); err != nil {
			return err
		}
	}
	return nil
}

func (m Modules) recordOptionAudit(
	ctx context.Context, actor appshared.ActorContext, where place, option module.Option, before, after any,
	hubs reach, now time.Time,
) error {
	changes := []audit.Change{{Field: string(option.SettingKey()), Classification: audit.Open, From: before, To: after}}
	// Counts and identifiers only (rule 10).
	kept := 0
	for _, hub := range hubs.pinned {
		if !slices.Contains(hubs.chosen, hub) {
			kept++
		}
	}
	if kept > 0 {
		changes = append(changes, audit.Change{Field: "hubs_kept", Classification: audit.Open, To: kept})
	}
	if len(hubs.chosen) > 0 {
		ids := make([]string, 0, len(hubs.chosen))
		for _, hub := range hubs.chosen {
			ids = append(ids, hub.String())
		}
		changes = append(changes, audit.Change{Field: "hub_ids", Classification: audit.Open, To: ids})
	}
	return m.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: now, Action: ModuleOptionSwitchedAction,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: moduleTarget, TargetID: where.target,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(changes...),
	})
}

func moduleEnum() []string {
	modules := make([]string, 0, len(module.Keys()))
	for _, key := range module.Keys() {
		modules = append(modules, string(key))
	}
	return modules
}

// Descriptor is ListModuleOptions' catalogue entry.
func (h ListModuleOptions) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListModuleOptionsName,
		Permission: service.PermissionStructure,
		Summary: "Lists every option of one product - a part of it a place may leave out - at the " +
			"workspace, a hub or a collection, with its value in force, which level decided and " +
			"locked it, and whether it is in use there.",
		ReadOnly:   true,
		TokenScope: workspaceReadScope,
		Input: []usecase.Field{
			{Name: "module", Kind: usecase.KindString, Required: true, Enum: moduleEnum(), Description: "The product."},
			{Name: "hub_id", Kind: usecase.KindID, Description: "A hub of the workspace; omitted is the workspace."},
			{Name: "collection_id", Kind: usecase.KindID, Description: "A collection; its hub decides with it."},
		},
		Audit: usecase.AuditDeclaration{Action: ModulesReadAction, TargetType: moduleTarget, Severity: audit.SeverityInfo},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a read changes nothing, and an option is not an item.",
		},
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
			rows, err := h.Execute(ctx, actor, key, hubID, collectionID)
			if err != nil {
				return nil, err
			}
			return OptionsOutput(rows), nil
		}),
	}
}

// Descriptor is SetModuleOption's catalogue entry.
func (h SetModuleOption) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       SetModuleOptionName,
		Permission: service.PermissionStructure,
		Summary: "Adds an option of a product, leaves it out, or leaves it to the level above, at the " +
			"workspace, a hub or a collection. At the workspace ON allows it and puts it in the " +
			"standard set a hub gets when it adds the product, AVAILABLE allows it outside that set, " +
			"OFF allows it nowhere; a hub and a collection store ON or OFF. A workspace's write " +
			"changes no hub that uses the product but those in hub_ids.",
		SideEffects: "Stores the value and writes an audit entry. Where a workspace's write turns what " +
			"a hub storing nothing would use, stores each such hub's value as the hub's own. Leaving " +
			"an option out hides what it holds and deletes nothing.",
		TokenScope: workspaceWriteScope,
		Input: []usecase.Field{
			{Name: "module", Kind: usecase.KindString, Required: true, Enum: moduleEnum(), Description: "The product."},
			{Name: "option", Kind: usecase.KindString, Required: true, Description: "The option's key, own_levels."},
			{Name: "value", Kind: usecase.KindString, Required: true,
				Enum:        []string{module.ValueOn, module.ValueAvailable, module.ValueOff, OptionInherit},
				Description: "ON, AVAILABLE (the workspace only), OFF, or INHERIT to leave it to the level above."},
			{Name: "hub_id", Kind: usecase.KindID, Description: "A hub of the workspace; omitted is the workspace."},
			{Name: "collection_id", Kind: usecase.KindID, Description: "A collection, for an option a collection may leave out."},
			{Name: "hub_ids", Kind: usecase.KindIDList,
				Description: "With ON or AVAILABLE at the workspace: the existing hubs to add the option in as well, at most 200."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ModuleOptionSwitchedAction, TargetType: moduleTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "an option is written for a place, not for an item; the write is in the audit trail.",
		},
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
			hubIDs, err := in.IDList("hub_ids")
			if err != nil {
				return nil, err
			}
			rows, err := h.Execute(ctx, actor, SetModuleOptionCommand{
				Option: module.OptionRef{Module: key, Option: in.String("option")},
				Value:  strings.ToUpper(in.String("value")), HubID: hubID, CollectionID: collectionID, HubIDs: hubIDs,
			})
			if err != nil {
				return nil, err
			}
			return OptionsOutput(rows), nil
		}),
	}
}

// OptionsOutput is the answer of the option operations: `data`, one row per option.
func OptionsOutput(rows []OptionRow) usecase.Output {
	out := make([]usecase.Output, 0, len(rows))
	for _, row := range rows {
		out = append(out, OptionOutput(row))
	}
	return usecase.Output{"data": out}
}

// OptionOutput is one option's row (contract §7.1, ModuleOption).
func OptionOutput(row OptionRow) usecase.Output {
	kind := "CHOICE"
	if row.Option.IsFlag() {
		kind = "FLAG"
	}
	needs := make([]string, 0, len(row.Option.Needs))
	for _, need := range row.Option.Needs {
		needs = append(needs, need.String())
	}
	out := usecase.Output{
		"module": string(row.Option.Module), "option": row.Option.Key, "setting": string(row.Option.SettingKey()),
		"kind": kind, "collection": row.Option.Collection, "hub_alone": row.Option.HubAlone, "standard": row.Option.Standard, "needs": needs,
		"value": row.Resolution.Effective, "on": row.InUse, "source": string(row.Resolution.Source),
	}
	if row.Storable != nil {
		out["storable"] = row.Storable
	}
	if row.Resolution.Locked() {
		out["locked_by"] = string(row.Resolution.LockedBy)
		if !row.Resolution.LockedByPerson.IsZero() {
			out["locked_by_person"] = row.Resolution.LockedByPerson.String()
		}
	}
	return out
}
