// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package setting holds the use cases of the settings catalogue (domain-model.md §2, "The settings catalogue"): reading
// what a place resolves, and writing one level's entry, with the module switches first
// (UC-INS-21).
package setting

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"time"

	settingrepo "github.com/Jersyfi/hubtask/core/application/repository/setting"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	domain "github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	ListModulesName = "ListModules"
	SetModuleName   = "SetModule"

	// ModuleSwitchedAction is the trail's code of a switch (UC-INS-21 check 8). Stable: an auditor
	// filters on it (audit.md §2).
	ModuleSwitchedAction audit.Action = "module.switched"
	// ModulesReadAction is the code a refused read is recorded under.
	ModulesReadAction audit.Action = "module.read"

	// Entity is the change log's name for a place's module switches (offline-sync.md §3.1): one
	// record for the workspace and one for each hub, identified by the place.
	Entity = "setting"

	moduleTarget        = "module"
	workspaceReadScope  = "workspace:read"
	workspaceWriteScope = "workspace:manage"
)

// Authorizer is the one authorisation question this package asks.
type Authorizer interface {
	Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error
}

// Containers is the one read of the container store this package needs: whether a hub is one.
type Containers interface {
	Find(ctx context.Context, id shared.ID) (work.Container, error)
}

// Modules is what both module use cases and the gate share: where a place's entries are, and how
// they resolve.
type Modules struct {
	Settings   settingrepo.Settings
	Containers Containers
	Authorizer Authorizer
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	// Epochs is the workspace's synchronisation epoch, advanced when a module whose records leave
	// a device's copy turns on or off at the workspace (offline-sync.md §8). Nil advances nothing.
	Epochs Epochs
	// Hold holds the workspace's configuration, the modules among it, for a switch's transaction:
	// two switches at once otherwise each judge what a module needs on what the other has not
	// committed yet. Nil holds nothing.
	Hold Holder
	// Changes and HLC tell the other devices of a switch, so that a module switched off leaves
	// them without a reload (UC-INS-21 check 12). A nil Changes records nothing.
	Changes changelog.ChangeLog
	HLC     clock.HLCSource
	// Hubs counts the hubs using each module for the workspace's read (ModuleState.hubs_using).
	// Nil counts nothing.
	Hubs settingrepo.HubCounts
	// Drafts counts the drafts waiting in a hub's space: Drafts and verification leaves a hub only
	// once none waits, as SetSpaceDrafts asks. Nil refuses leaving it.
	Drafts PendingDrafts
	// Bundles names the template that switched each product on at a place (ModuleState.bundle).
	// Nil names none.
	Bundles AppliedBundles
	// PortalTypes answers whether a collection's types carry a portal channel: only there does the
	// desk need Types and forms at the collection (UC-WRK-50 check 16). Nil counts every
	// collection's types as reaching the portal.
	PortalTypes PortalTypes
}

// PortalTypes answers whether a requester can raise one of a collection's types through the
// portal. It reads inside the caller's unit of work and authorises nothing.
type PortalTypes interface {
	OffersThroughPortal(ctx context.Context, collection work.Container) (bool, error)
}

// AppliedBundles names, per product, the template@version whose applied part switched it on at a
// hub or, with a zero place, at the workspace (config.TakenTemplates). It reads inside the
// caller's unit of work and authorises nothing.
type AppliedBundles interface {
	Bundles(ctx context.Context, place shared.ID) (map[module.Key]string, error)
}

// PendingDrafts counts the drafts waiting in a hub's space (knowledge.Drafts).
type PendingDrafts interface {
	Pending(ctx context.Context, hubID shared.ID) (int, error)
}

// Holder holds the workspace's configuration until the transaction ends.
type Holder interface {
	Hold(ctx context.Context) error
}

// Epochs advances the workspace's synchronisation epoch inside the caller's transaction.
type Epochs interface {
	Advance(ctx context.Context) (int64, error)
}

// place is the workspace or one hub of it, with the places a resolution walks through.
type place struct {
	at     settingrepo.Place
	walk   []settingrepo.Place
	path   []identity.Scope
	target shared.ID
	// collection is the collection the place is, where it is one.
	collection work.Container
}

func (m Modules) placeOf(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (place, error) {
	workspace := settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: actor.TenantID}
	if hubID.IsZero() {
		return place{
			at: workspace, walk: []settingrepo.Place{workspace},
			path: []identity.Scope{identity.TenantScope()}, target: actor.TenantID,
		}, nil
	}
	hub, err := m.Containers.Find(ctx, hubID)
	if err != nil {
		return place{}, err
	}
	if hub.Type != work.ContainerHub {
		// A module is switched for a hub and never for one collection (UC-INS-21, *Where it ends*).
		return place{}, hubOnly("/hub_id")
	}
	at := settingrepo.Place{Level: domain.LevelHub, ScopeID: hubID}
	return place{
		at: at, walk: []settingrepo.Place{workspace, at},
		path: service.ContainerScopes(hub), target: hubID,
	}, nil
}

const hubOnlyCode = "module.hub_only"

func hubOnly(path string) error {
	return shared.ErrValidation.WithDetail(hubOnlyCode).WithFields(shared.FieldError{Path: path, Code: hubOnlyCode})
}

// read finds the place in its own read, so that a refusal's audit entry is written outside the
// transaction that would roll it back.
func (m Modules) read(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (place, error) {
	var where place
	err := m.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := m.placeOf(ctx, actor, hubID)
		where = found
		return err
	})
	return where, err
}

// layers reads every layer a place resolves through, top-down: the modules and their options, and
// each flag named - a flag option is stored under its flag's own key, outside the module area.
func (m Modules) layers(ctx context.Context, walk []settingrepo.Place, flags ...domain.Key) ([]domain.Layer, error) {
	read := func(prefix string) ([]domain.Layer, error) {
		instance, plan, err := m.Settings.Above(ctx, prefix)
		if err != nil {
			return nil, err
		}
		stored, err := m.Settings.At(ctx, walk, prefix)
		if err != nil {
			return nil, err
		}
		return append([]domain.Layer{instance, plan}, settingrepo.LayersOf(walk, stored)...), nil
	}
	layers, err := read(module.Area + ".")
	if err != nil {
		return nil, err
	}
	for _, flag := range flags {
		more, err := read(string(flag))
		if err != nil {
			return nil, err
		}
		for index := range layers {
			if layers[index].Entries == nil {
				layers[index].Entries = map[domain.Key]domain.Entry{}
			}
			if entry, held := more[index].Entries[flag]; held {
				layers[index].Entries[flag] = entry
			}
		}
	}
	return layers, nil
}

// flagsOf answers the flag keys of the options of the modules named, or of every module where none
// is named.
func flagsOf(keys ...module.Key) []domain.Key {
	var flags []domain.Key
	for _, option := range module.Options() {
		if option.IsFlag() && (len(keys) == 0 || slices.Contains(keys, option.Module)) {
			flags = append(flags, option.FlagKey)
		}
	}
	return flags
}

// flagsAsked answers the flag keys a gated call's options are stored under: only an operation whose
// option is a flag reads more than the module area.
func flagsAsked(refs ...module.OptionRef) []domain.Key {
	var flags []domain.Key
	for _, ref := range refs {
		if option, known := module.LookupOption(ref); known && option.IsFlag() && !slices.Contains(flags, option.FlagKey) {
			flags = append(flags, option.FlagKey)
		}
	}
	return flags
}

// On answers the modules on at a place - the workspace, or the hub when one is named - in the
// transaction the caller runs in: the gate's and the capabilities' question.
func (m Modules) On(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (module.Set, error) {
	if m.Settings == nil || m.UnitOfWork == nil || actor.TenantID.IsZero() {
		return module.Set{}, nil
	}
	var on module.Set
	err := m.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		where, err := m.placeOf(ctx, actor, hubID)
		if err != nil {
			return err
		}
		layers, err := m.layers(ctx, where.walk)
		on = module.SetOf(module.Resolve(layers...))
		return err
	})
	return on, err
}

// ListModules answers every module at the workspace or one hub with its source, its lock and what
// is left to the place below (patterns A1, A2).
type ListModules struct{ Modules Modules }

// ModuleRow is one module at a place with its options there.
type ModuleRow struct {
	State   module.State
	Options []OptionRow
	// HubsUsing is how many live hubs use the module, counted at the workspace only.
	HubsUsing *int
	// Bundle is the template@version that switched the module on at the place, while it is on.
	Bundle string
}

// Execute reads the modules at the place.
func (h ListModules) Execute(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) ([]module.State, error) {
	rows, err := h.Rows(ctx, actor, hubID)
	states := make([]module.State, 0, len(rows))
	for _, row := range rows {
		states = append(states, row.State)
	}
	return states, err
}

// Rows reads the modules at the place, each with its options there, from one read of the layers.
func (h ListModules) Rows(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) ([]ModuleRow, error) {
	where, err := h.Modules.read(ctx, actor, hubID)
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
	var rows []ModuleRow
	err = h.Modules.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		layers, err := h.Modules.layers(ctx, where.walk, flagsOf()...)
		if err != nil {
			return err
		}
		bundles := map[module.Key]string{}
		if h.Modules.Bundles != nil {
			if bundles, err = h.Modules.Bundles.Bundles(ctx, hubID); err != nil {
				return err
			}
		}
		for _, state := range module.Resolve(layers...) {
			row := ModuleRow{State: state, Options: optionRows(state.Module, layers)}
			if state.On() {
				row.Bundle = bundles[state.Module]
			}
			rows = append(rows, row)
		}
		if !hubID.IsZero() || h.Modules.Hubs == nil {
			return nil
		}
		return h.Modules.countHubsUsing(ctx, layers, rows)
	})
	return rows, err
}

// countHubsUsing counts, per module, the live hubs it is on in: one statement counts what the hubs
// store, and each of a stored true, a stored false and nothing resolves through the layers above,
// so a lock above the hubs decides as it does for one hub.
func (m Modules) countHubsUsing(ctx context.Context, workspace []domain.Layer, rows []ModuleRow) error {
	keys := make([]domain.Key, 0, len(rows))
	for _, row := range rows {
		keys = append(keys, row.State.Module.SettingKey())
	}
	counts, err := m.Hubs.CountHubs(ctx, keys)
	if err != nil {
		return err
	}
	onWith := func(key module.Key, stored map[domain.Key]domain.Entry) bool {
		hub := domain.Layer{Level: domain.LevelHub, Entries: stored}
		on, _ := domain.Resolve(key.Definition(), append(slices.Clone(workspace), hub)...).Effective.(bool)
		return on
	}
	for i, row := range rows {
		key := row.State.Module
		count := counts[key.SettingKey()]
		using := 0
		if onWith(key, map[domain.Key]domain.Entry{key.SettingKey(): {Value: true, Hold: domain.HoldSet}}) {
			using += count.StoredOn
		}
		if onWith(key, map[domain.Key]domain.Entry{key.SettingKey(): {Value: false, Hold: domain.HoldSet}}) {
			using += count.StoredOff
		}
		if onWith(key, map[domain.Key]domain.Entry{}) {
			using += count.Hubs - count.StoredOn - count.StoredOff
		}
		rows[i].HubsUsing = &using
	}
	return nil
}

// Switch is what a place says about one module: on, off, or left to the level above.
type Switch string

const (
	SwitchOn      Switch = "ON"
	SwitchOff     Switch = "OFF"
	SwitchInherit Switch = "INHERIT"
)

// SetModuleCommand is the input, typed.
type SetModuleCommand struct {
	Module module.Key
	Switch Switch
	// HubID narrows the switch to one hub; zero is the workspace.
	HubID shared.ID
	// HubIDs are the existing hubs a workspace's switch on switches the module on in as well.
	HubIDs []shared.ID
}

// SetModule switches one module on or off for the workspace or one hub, or leaves it to the level
// above. Off hides the module's screens, fields and actions and deletes nothing (UC-INS-21
// check 4); a lock above refuses with its origin (check 6); a hub decides inside what the
// workspace has on (check 3). A workspace's switch changes no hub that exists but the chosen
// ones, and off then on gives each hub the state it had (check 13): whenever what the workspace
// resolves to turns, every hub storing no value of its own gets the state it had as its own.
type SetModule struct{ Modules Modules }

// Execute writes the switch and answers every module at the place afterwards.
func (h SetModule) Execute(ctx context.Context, actor appshared.ActorContext, cmd SetModuleCommand) ([]module.State, error) {
	m := h.Modules
	if !cmd.Module.Valid() || (cmd.Switch != SwitchOn && cmd.Switch != SwitchOff && cmd.Switch != SwitchInherit) {
		return nil, shared.ErrValidation.WithDetail("module.switch_invalid").
			WithFields(shared.FieldError{Path: "/switch", Code: "module.switch_invalid"})
	}
	if len(cmd.HubIDs) > 0 && (cmd.Switch != SwitchOn || !cmd.HubID.IsZero()) {
		return nil, shared.ErrValidation.WithDetail("module.hubs_with_on_only").
			WithFields(shared.FieldError{Path: "/hub_ids", Code: "module.hubs_with_on_only"})
	}
	if err := module.BoundChosenHubs(len(cmd.HubIDs), "/hub_ids"); err != nil {
		return nil, err
	}
	where, err := m.authorised(ctx, actor, cmd.HubID)
	if err != nil {
		return nil, err
	}
	chosen, err := m.chosen(ctx, actor, cmd.HubIDs)
	if err != nil {
		return nil, err
	}
	var states []module.State
	err = m.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if m.Hold != nil {
			if err := m.Hold.Hold(ctx); err != nil {
				return err
			}
		}
		layers, err := m.layers(ctx, where.walk)
		if err != nil {
			return err
		}
		now := m.Clock.Now()
		var written []shared.ID
		if cmd.Switch == SwitchOn {
			// What the module needs first, so a lock on it refuses before anything is written.
			for _, needed := range cmd.Module.Needs() {
				hubs, err := m.switchOnNeeded(ctx, actor, where, layers, needed, chosen, now)
				if err != nil {
					return err
				}
				written = append(written, hubs...)
			}
			if layers, err = m.layers(ctx, where.walk); err != nil {
				return err
			}
		}
		definition := cmd.Module.Definition()
		above := domain.Resolve(definition, layers[:len(layers)-1]...)
		before := domain.Resolve(definition, layers...)
		if cmd.Switch == SwitchInherit {
			if err := refuseUnmet(layers, definition.Key, cmd.Switch); err != nil {
				return err
			}
			if _, err := m.Settings.Remove(ctx, where.at, definition.Key); err != nil {
				return err
			}
		} else {
			entry := domain.Entry{Value: cmd.Switch == SwitchOn, Hold: domain.HoldSet, By: actor.AccountID}
			if err := domain.Check(definition, where.at.Level, above, entry); err != nil {
				return err
			}
			if cmd.Switch == SwitchOff {
				if err := refuseUnmet(layers, definition.Key, cmd.Switch); err != nil {
					return err
				}
			}
			if err := m.Settings.Put(ctx, m.IDs.NewID(), where.at, definition.Key, entry, now); err != nil {
				return err
			}
		}
		if layers, err = m.layers(ctx, where.walk, flagsOf()...); err != nil {
			return err
		}
		states = module.Resolve(layers...)
		after := domain.Resolve(definition, layers...)
		pinned, err := m.keepHubs(ctx, where, cmd.Module, before, after, now)
		if err != nil {
			return err
		}
		if err := m.switchOnChosen(ctx, actor, chosen, cmd.Module, after, now); err != nil {
			return err
		}
		if err := m.pinAddedOptions(ctx, actor, cmd, where, layers, chosen, now); err != nil {
			return err
		}
		if err := m.resynchronise(ctx, cmd, before, after); err != nil {
			return err
		}
		if err := m.recordAudit(ctx, actor, where, cmd, before, after, reach{pinned: pinned, chosen: chosen}, now); err != nil {
			return err
		}
		if err := m.announce(ctx, actor, where.target, where.at, states, layers); err != nil {
			return err
		}
		return m.announceHubs(ctx, actor, append(written, pinned...), chosen)
	})
	return states, err
}

// authorised finds the place and asks whether the actor may shape it, outside the transaction a
// refusal's audit entry would be rolled back with.
func (m Modules) authorised(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (place, error) {
	where, err := m.read(ctx, actor, hubID)
	if err != nil {
		return place{}, err
	}
	return where, m.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionStructure, Path: where.path, Action: ModuleSwitchedAction,
		TokenScope: workspaceWriteScope, TargetType: moduleTarget, TargetID: where.target,
	})
}

// chosen answers the hubs a workspace's switch names, each once and each one the actor may shape:
// one that is not refuses the whole switch (rule 2).
func (m Modules) chosen(ctx context.Context, actor appshared.ActorContext, hubs []shared.ID) ([]shared.ID, error) {
	chosen := make([]shared.ID, 0, len(hubs))
	for _, hub := range hubs {
		if hub.IsZero() {
			return nil, shared.ErrValidation.WithDetail("usecase.field_required").
				WithFields(shared.FieldError{Path: "/hub_ids", Code: "usecase.field_required"})
		}
		if slices.Contains(chosen, hub) {
			continue
		}
		if _, err := m.authorised(ctx, actor, hub); err != nil {
			// A collection among them is refused at the list that named it.
			var refusal *shared.Error
			if errors.As(err, &refusal) && refusal.DetailCode == hubOnlyCode {
				return nil, hubOnly("/hub_ids")
			}
			return nil, err
		}
		chosen = append(chosen, hub)
	}
	return chosen, nil
}

// reach is what a workspace's switch did to the hubs, for the trail: those given their state as
// their own, and those chosen.
type reach struct {
	pinned []shared.ID
	chosen []shared.ID
}

// keepHubs writes, when the workspace's switch turned what the workspace resolves to, the state
// each hub had as the hub's own value where it stores none, and answers the hubs written: off
// before the module comes on, so no existing hub changes; on before it goes off, so that on again
// gives each hub the state it had (UC-INS-21 check 13).
func (m Modules) keepHubs(
	ctx context.Context, where place, key module.Key, before, after domain.Resolution, now time.Time,
) ([]shared.ID, error) {
	was, _ := before.Effective.(bool)
	is, _ := after.Effective.(bool)
	if where.at.Level != domain.LevelWorkspace || was == is {
		return nil, nil
	}
	hubs, err := m.Settings.HubsWithout(ctx, key.SettingKey())
	if err != nil || len(hubs) == 0 {
		return nil, err
	}
	pin := settingrepo.HubPin{Key: key.SettingKey(), Value: was, Hubs: make([]settingrepo.PinnedHub, 0, len(hubs))}
	for _, hub := range hubs {
		pin.Hubs = append(pin.Hubs, settingrepo.PinnedHub{RowID: m.IDs.NewID(), HubID: hub})
	}
	if !was {
		// A hub that stores on for a module needing this one keeps this one on with it, or that
		// module would come back without what it needs.
		for _, other := range module.Keys() {
			if slices.Contains(other.Needs(), key) {
				pin.OnWhere = append(pin.OnWhere, other.SettingKey())
			}
		}
	}
	// Not through domain.Check, which refuses a hub's on under a workspace's off: the value is the
	// hub's state for when the workspace has the module on again, and resolves to off until then.
	return m.Settings.PinHubs(ctx, pin, now)
}

// switchOnChosen switches the module on in each chosen hub, under what the workspace now resolves
// to.
func (m Modules) switchOnChosen(
	ctx context.Context, actor appshared.ActorContext, chosen []shared.ID, key module.Key,
	workspace domain.Resolution, now time.Time,
) error {
	if len(chosen) == 0 {
		return nil
	}
	definition := key.Definition()
	entry := domain.Entry{Value: true, Hold: domain.HoldSet, By: actor.AccountID}
	if err := domain.Check(definition, domain.LevelHub, workspace, entry); err != nil {
		return err
	}
	for _, hub := range chosen {
		at := settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}
		if err := m.Settings.Put(ctx, m.IDs.NewID(), at, definition.Key, entry, now); err != nil {
			return err
		}
	}
	return nil
}

// pinAddedOptions pins the options of the module a switch turns on, and of each it needs, at the
// hub the switch is for and at each chosen hub; layers are the place's after the switch.
func (m Modules) pinAddedOptions(
	ctx context.Context, actor appshared.ActorContext, cmd SetModuleCommand, where place, layers []domain.Layer, chosen []shared.ID, now time.Time,
) error {
	if cmd.Switch != SwitchOn {
		return nil
	}
	hubs := slices.Clone(chosen)
	if where.at.Level == domain.LevelHub {
		hubs = append(hubs, where.at.ScopeID)
	}
	for _, key := range append([]module.Key{cmd.Module}, cmd.Module.Needs()...) {
		if err := m.pinOptions(ctx, key, layers[:3], hubs, now); err != nil {
			return err
		}
	}
	return m.addNeededOptions(ctx, actor, cmd.Module, layers[:3], hubs, now)
}

// addNeededOptions writes ON, at each hub the module is switched on in, every option the module
// needs (UC-WRK-50 check 6: the desk adds Types and forms), and refuses the switch where the
// workspace or a level above does not allow one.
func (m Modules) addNeededOptions(
	ctx context.Context, actor appshared.ActorContext, key module.Key, workspace []domain.Layer, hubs []shared.ID, now time.Time,
) error {
	for _, ref := range key.NeedsOptions() {
		option, known := module.LookupOption(ref)
		if !known {
			return module.OptionRefusal(ref, module.OptionOffCode)
		}
		if err := module.ResolveOption(option, true, workspace...).Require(); err != nil {
			return err
		}
		entry := domain.Entry{Value: module.ValueOn, Hold: domain.HoldSet, By: actor.AccountID}
		for _, hub := range hubs {
			if err := m.Settings.Put(ctx, m.IDs.NewID(), settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}, option.SettingKey(), entry, now); err != nil {
				return err
			}
		}
	}
	return nil
}

// pinOptions writes, at each hub the product is switched on in, every option's value in force
// there as the hub's own where it stores none (application §3.2, *Pinning*): a hub gets the
// standard set as it stands when it adds the product, and a later change of the set leaves it.
func (m Modules) pinOptions(ctx context.Context, key module.Key, workspace []domain.Layer, hubs []shared.ID, now time.Time) error {
	if len(hubs) == 0 {
		return nil
	}
	for _, option := range key.Options() {
		if option.IsFlag() {
			continue
		}
		value := module.ValueOff
		if module.ResolveOption(option, true, append(slices.Clone(workspace), emptyHub)...).InUse {
			value = module.ValueOn
		}
		pin := settingrepo.HubPin{Key: option.SettingKey(), Value: value, Hubs: make([]settingrepo.PinnedHub, 0, len(hubs))}
		for _, hub := range hubs {
			pin.Hubs = append(pin.Hubs, settingrepo.PinnedHub{RowID: m.IDs.NewID(), HubID: hub})
		}
		if _, err := m.Settings.PinHubs(ctx, pin, now); err != nil {
			return err
		}
	}
	return nil
}

// announce records a place's switches as they now stand: filed under the hub for a hub's, under
// no container for the workspace's, which every member receives.
func (m Modules) announce(
	ctx context.Context, actor appshared.ActorContext, target shared.ID, at settingrepo.Place, states []module.State,
	layers []domain.Layer,
) error {
	return m.record(ctx, actor, target, at, SwitchesRecord(at, states, layers))
}

func (m Modules) record(
	ctx context.Context, actor appshared.ActorContext, target shared.ID, at settingrepo.Place, payload map[string]any,
) error {
	if m.Changes == nil {
		return nil
	}
	change := changelog.Change{
		TenantID: actor.TenantID, Entity: Entity, EntityID: target, Op: changelog.Upsert,
		ActorID: actor.AccountID, HLC: m.HLC.Next(), Payload: payload,
	}
	if at.Level == domain.LevelHub || at.Level == domain.LevelCollection {
		change.ContainerID = target
	}
	return m.Changes.Record(ctx, change)
}

// AnnounceWorkspace records the workspace's switches as they stand, inside the caller's transaction,
// when something else every member draws changed - the workspace's name or look (ADR-0112). The
// record is the one a switch writes, with the same content and the same receivers (ADR-0108): a
// device that receives it reads the workspace again.
func (m Modules) AnnounceWorkspace(ctx context.Context, actor appshared.ActorContext) error {
	if m.Changes == nil {
		return nil
	}
	records, err := m.Records(ctx, actor, nil)
	if err != nil {
		return err
	}
	workspace := settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: actor.TenantID}
	return m.record(ctx, actor, actor.TenantID, workspace, records[actor.TenantID])
}

// announceHubs records the switches of each hub a workspace's switch wrote a value into, so that
// the record a device holds of a hub is the hub's own decision from then on.
func (m Modules) announceHubs(ctx context.Context, actor appshared.ActorContext, written ...[]shared.ID) error {
	if m.Changes == nil {
		return nil
	}
	hubs := slices.Concat(written...)
	slices.Sort(hubs)
	hubs = slices.Compact(hubs)
	if len(hubs) == 0 {
		return nil
	}
	records, err := m.Records(ctx, actor, hubs)
	if err != nil {
		return err
	}
	for _, hub := range hubs {
		at := settingrepo.Place{Level: domain.LevelHub, ScopeID: hub}
		if err := m.record(ctx, actor, hub, at, records[hub]); err != nil {
			return err
		}
	}
	return nil
}

// SwitchesRecord is a place's module switches as a device holds them: each module, whether it is
// on there and each of its options with whether it is in use there - what the capabilities and
// ListContainerModules answer whoever reads the place. Keys and booleans only: which level decided
// or locked a module is ListModules' to answer, to whoever may shape the place. layers run from
// the installation to the place, the flag options' keys among them.
func SwitchesRecord(at settingrepo.Place, states []module.State, layers []domain.Layer) map[string]any {
	out := map[string]any{"hub_id": nil, "collection_id": nil, "modules": moduleRows(states, layers, nil)}
	if at.Level == domain.LevelHub {
		out["hub_id"] = at.ScopeID.String()
	}
	return out
}

// CollectionRecord is a collection's switches as a device holds them, filed under the collection
// and naming its hub: each module as the collection resolves it, with only the options a
// collection may decide (contract §16 of the levels concept); the rest it answers as its hub.
func CollectionRecord(hubID, collectionID shared.ID, states []module.State, layers []domain.Layer) map[string]any {
	return map[string]any{
		"hub_id": hubID.String(), "collection_id": collectionID.String(),
		"modules": moduleRows(states, layers, func(option module.Option) bool { return option.Collection }),
	}
}

// moduleRows is each module with whether it is on and its options with whether each is in use,
// the options kept by keep where it is given.
func moduleRows(states []module.State, layers []domain.Layer, keep func(module.Option) bool) []any {
	rows := make([]any, 0, len(states))
	for _, state := range states {
		options := make([]any, 0, len(state.Module.Options()))
		for _, option := range state.Module.Options() {
			if keep != nil && !keep(option) {
				continue
			}
			options = append(options, map[string]any{
				"option": option.Key, "on": module.ResolveOption(option, state.On(), layers...).InUse,
			})
		}
		rows = append(rows, map[string]any{"module": string(state.Module), "on": state.On(), "options": options})
	}
	return rows
}

// announcePlace records the switches of the place an option's write changed, as they now stand.
func (m Modules) announcePlace(ctx context.Context, actor appshared.ActorContext, where place) error {
	if m.Changes == nil {
		return nil
	}
	layers, err := m.layers(ctx, where.walk, flagsOf()...)
	if err != nil {
		return err
	}
	states := module.Resolve(layers...)
	payload := SwitchesRecord(where.at, states, layers)
	if where.at.Level == domain.LevelCollection {
		payload = CollectionRecord(where.collection.ParentID, where.target, states, layers)
	}
	return m.record(ctx, actor, where.target, where.at, payload)
}

// CollectionRecords answers the record of each collection named that stores an option of its own,
// keyed by the collection, inside the caller's transaction: what a device starting from nothing is
// handed beside its hub's (choice 299's proposal). One read decides which store one; a collection
// storing none answers as its hub, so it has no record.
func (m Modules) CollectionRecords(
	ctx context.Context, actor appshared.ActorContext, collections []work.Container,
) (map[shared.ID]map[string]any, error) {
	if len(collections) == 0 {
		return nil, nil
	}
	places := make([]settingrepo.Place, 0, len(collections))
	for _, collection := range collections {
		places = append(places, settingrepo.Place{Level: domain.LevelCollection, ScopeID: collection.ID})
	}
	stored, err := m.Settings.At(ctx, places, module.Area+".")
	if err != nil {
		return nil, err
	}
	decides := map[domain.Key]bool{}
	var flags []domain.Key
	for _, option := range module.Options() {
		if option.Collection {
			decides[option.SettingKey()] = true
			if option.IsFlag() {
				flags = append(flags, option.FlagKey)
			}
		}
	}
	own := map[shared.ID]bool{}
	for _, row := range stored {
		if decides[row.Key] {
			own[row.Place.ScopeID] = true
		}
	}
	if len(own) == 0 {
		return nil, nil
	}
	walk := []settingrepo.Place{{Level: domain.LevelWorkspace, ScopeID: actor.TenantID}}
	hubAt := map[shared.ID]int{}
	for _, collection := range collections {
		if _, known := hubAt[collection.ParentID]; own[collection.ID] && !known {
			hubAt[collection.ParentID] = len(walk)
			walk = append(walk, settingrepo.Place{Level: domain.LevelHub, ScopeID: collection.ParentID})
		}
	}
	collectionAt := map[shared.ID]int{}
	for _, collection := range collections {
		if own[collection.ID] {
			collectionAt[collection.ID] = len(walk)
			walk = append(walk, settingrepo.Place{Level: domain.LevelCollection, ScopeID: collection.ID})
		}
	}
	layers, err := m.layers(ctx, walk, flags...)
	if err != nil {
		return nil, err
	}
	// The walk's place i is layer i+2, the installation and the plan first.
	above := layers[:3]
	records := make(map[shared.ID]map[string]any, len(own))
	for _, collection := range collections {
		if !own[collection.ID] {
			continue
		}
		chain := append(slices.Clone(above), layers[2+hubAt[collection.ParentID]], layers[2+collectionAt[collection.ID]])
		records[collection.ID] = CollectionRecord(collection.ParentID, collection.ID, module.Resolve(chain...), chain)
	}
	return records, nil
}

// Records answers the switches' record of the workspace and of each hub named, keyed by the
// place, inside the caller's transaction: what a device starting from nothing is handed. Who
// receives which is the reader's to decide.
func (m Modules) Records(ctx context.Context, actor appshared.ActorContext, hubs []shared.ID) (map[shared.ID]map[string]any, error) {
	workspace := settingrepo.Place{Level: domain.LevelWorkspace, ScopeID: actor.TenantID}
	places := make([]settingrepo.Place, 0, len(hubs)+1)
	places = append(places, workspace)
	for _, hub := range hubs {
		places = append(places, settingrepo.Place{Level: domain.LevelHub, ScopeID: hub})
	}
	layers, err := m.layers(ctx, places, flagsOf()...)
	if err != nil {
		return nil, err
	}
	above := layers[:3]
	records := make(map[shared.ID]map[string]any, len(places))
	records[actor.TenantID] = SwitchesRecord(workspace, module.Resolve(above...), above)
	for i, hub := range hubs {
		chain := append(slices.Clone(above), layers[3+i])
		records[hub] = SwitchesRecord(places[i+1], module.Resolve(chain...), chain)
	}
	return records, nil
}

// refuseUnmet refuses a switch off, or back to the level above, that would leave a module on
// without one it needs (a desk without its workflows), before anything is written.
func refuseUnmet(layers []domain.Layer, key domain.Key, to Switch) error {
	prospect := slices.Clone(layers)
	last := prospect[len(prospect)-1]
	entries := maps.Clone(last.Entries)
	if entries == nil {
		entries = map[domain.Key]domain.Entry{}
	}
	if to == SwitchInherit {
		delete(entries, key)
	} else {
		entries[key] = domain.Entry{Value: false, Hold: domain.HoldSet}
	}
	prospect[len(prospect)-1] = domain.Layer{Level: last.Level, Entries: entries}
	on, needed, unmet := module.Unmet(module.Resolve(prospect...))
	if !unmet {
		return nil
	}
	return shared.ErrConflict.WithDetail("module.needed").
		WithFields(shared.FieldError{Path: "/switch", Code: "module.needed"}).
		WithParams(map[string]string{"module": string(needed), "needed_by": string(on)})
}

// switchOnNeeded switches on at the place a module another one needs, where it is not on already,
// and in each chosen hub, with its own audit entry for either; it answers the hubs it wrote a kept
// state into.
func (m Modules) switchOnNeeded(
	ctx context.Context, actor appshared.ActorContext, where place, layers []domain.Layer, needed module.Key,
	chosen []shared.ID, now time.Time,
) ([]shared.ID, error) {
	definition := needed.Definition()
	before := domain.Resolve(definition, layers...)
	if on, _ := before.Effective.(bool); on {
		if len(chosen) == 0 {
			return nil, nil
		}
		if err := m.switchOnChosen(ctx, actor, chosen, needed, before, now); err != nil {
			return nil, err
		}
		// The place had it on, the chosen hubs gain it: the trail names it with them (check 8).
		cmd := SetModuleCommand{Module: needed, Switch: SwitchOn}
		return nil, m.recordAudit(ctx, actor, where, cmd, before, before, reach{chosen: chosen}, now)
	}
	entry := domain.Entry{Value: true, Hold: domain.HoldSet, By: actor.AccountID}
	if err := domain.Check(definition, where.at.Level, domain.Resolve(definition, layers[:len(layers)-1]...), entry); err != nil {
		return nil, err
	}
	if err := m.Settings.Put(ctx, m.IDs.NewID(), where.at, definition.Key, entry, now); err != nil {
		return nil, err
	}
	stored, err := m.layers(ctx, where.walk)
	if err != nil {
		return nil, err
	}
	after := domain.Resolve(definition, stored...)
	pinned, err := m.keepHubs(ctx, where, needed, before, after, now)
	if err != nil {
		return nil, err
	}
	if err := m.switchOnChosen(ctx, actor, chosen, needed, after, now); err != nil {
		return nil, err
	}
	cmd := SetModuleCommand{Module: needed, Switch: SwitchOn}
	return pinned, m.recordAudit(ctx, actor, where, cmd, before, after, reach{pinned: pinned, chosen: chosen}, now)
}

// resynchronise advances the epoch when the workspace's switch of a module the replica narrows
// changes what it resolves to: every device walks again, and holds the module's records exactly
// while it is on - a delta could not hand back what the stream withheld while it was off.
func (m Modules) resynchronise(ctx context.Context, cmd SetModuleCommand, before, after domain.Resolution) error {
	if m.Epochs == nil || !cmd.HubID.IsZero() || !cmd.Module.NarrowsReplica() {
		return nil
	}
	was, _ := before.Effective.(bool)
	is, _ := after.Effective.(bool)
	if was == is {
		return nil
	}
	_, err := m.Epochs.Advance(ctx)
	return err
}

func (m Modules) recordAudit(
	ctx context.Context, actor appshared.ActorContext, where place, cmd SetModuleCommand,
	before, after domain.Resolution, hubs reach, now time.Time,
) error {
	changes := []audit.Change{{
		Field: string(cmd.Module.SettingKey()), Classification: audit.Open,
		From: before.Effective, To: after.Effective,
	}}
	// Counts and identifiers only (rule 10). A chosen hub was written twice - its state kept, then
	// switched on - and counts as chosen.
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
		TenantID: actor.TenantID, OccurredAt: now, Action: ModuleSwitchedAction,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: moduleTarget, TargetID: where.target,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(changes...),
	})
}

// Descriptor is ListModules' catalogue entry.
func (h ListModules) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ListModulesName,
		Permission: service.PermissionStructure,
		Summary: "Lists every module of the suite at the workspace, or at one hub, with whether it " +
			"is on, which level decided it, which level locked it, and its options there.",
		ReadOnly:   true,
		TokenScope: workspaceReadScope,
		Input: []usecase.Field{
			{Name: "hub_id", Kind: usecase.KindID, Description: "A hub of the workspace; omitted is the workspace."},
		},
		Audit: usecase.AuditDeclaration{Action: ModulesReadAction, TargetType: moduleTarget, Severity: audit.SeverityInfo},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a read changes nothing, and a module is not an item.",
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			hubID, err := optionalID(in, "hub_id")
			if err != nil {
				return nil, err
			}
			rows, err := h.Rows(ctx, actor, hubID)
			if err != nil {
				return nil, err
			}
			return RowsOutput(rows), nil
		}),
	}
}

// RowsOutput is ListModules' answer: StatesOutput's rows, each with its options.
func RowsOutput(rows []ModuleRow) usecase.Output {
	states := make([]module.State, 0, len(rows))
	for _, row := range rows {
		states = append(states, row.State)
	}
	out := StatesOutput(states)
	modules, _ := out["modules"].([]usecase.Output)
	for i, row := range modules {
		row["options"] = OptionsOutput(rows[i].Options)["data"]
		if rows[i].HubsUsing != nil {
			row["hubs_using"] = *rows[i].HubsUsing
		}
		row["bundle"] = nil
		if rows[i].Bundle != "" {
			row["bundle"] = rows[i].Bundle
		}
	}
	return out
}

// Descriptor is SetModule's catalogue entry.
func (h SetModule) Descriptor() usecase.Descriptor {
	modules := make([]string, 0, len(module.Keys()))
	for _, key := range module.Keys() {
		modules = append(modules, string(key))
	}
	return usecase.Descriptor{
		Name:       SetModuleName,
		Permission: service.PermissionStructure,
		Summary: "Switches one module of the suite on or off for the workspace or one hub, or " +
			"leaves it to the level above. On at the workspace allows the module and is what a hub " +
			"made afterwards starts with; it changes no existing hub but those in hub_ids. Off at " +
			"the workspace takes it from every hub, and on again gives each hub the state it had. " +
			"A hub never switches on what the workspace has off; a module a plan or the " +
			"installation locks is refused as setting.locked.",
		SideEffects: "Stores the switch and writes an audit entry. Where the workspace's switch " +
			"turns the module on or off, stores each hub's state as the hub's own value where it " +
			"has none. A hub it switches on stores the standard set of the module's options as its own. " +
			"Switching off hides the module and deletes none of its data.",
		TokenScope: workspaceWriteScope,
		Input: []usecase.Field{
			{Name: "module", Kind: usecase.KindString, Required: true, Enum: modules,
				Description: "The module."},
			{Name: "switch", Kind: usecase.KindString, Required: true,
				Enum:        []string{string(SwitchOn), string(SwitchOff), string(SwitchInherit)},
				Description: "ON, OFF, or INHERIT to leave it to the level above."},
			{Name: "hub_id", Kind: usecase.KindID, Description: "A hub of the workspace; omitted is the workspace."},
			{Name: "hub_ids", Kind: usecase.KindIDList,
				Description: "With switch ON at the workspace: the existing hubs to switch the module on in as well, at most 200."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ModuleSwitchedAction, TargetType: moduleTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a module is switched for a place, not for an item; the switch is in the audit trail.",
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
			hubIDs, err := in.IDList("hub_ids")
			if err != nil {
				return nil, err
			}
			states, err := h.Execute(ctx, actor, SetModuleCommand{
				Module: key, Switch: Switch(strings.ToUpper(in.String("switch"))), HubID: hubID, HubIDs: hubIDs,
			})
			if err != nil {
				return nil, err
			}
			return StatesOutput(states), nil
		}),
	}
}

// StatesOutput is the answer both use cases give: `modules`, one row per module.
func StatesOutput(states []module.State) usecase.Output {
	rows := make([]usecase.Output, 0, len(states))
	for _, state := range states {
		row := usecase.Output{
			"module": string(state.Module),
			"on":     state.On(),
			"source": string(state.Resolution.Source),
		}
		if state.Resolution.Locked() {
			row["locked_by"] = string(state.Resolution.LockedBy)
			if !state.Resolution.LockedByPerson.IsZero() {
				row["locked_by_person"] = state.Resolution.LockedByPerson.String()
			}
		}
		rows = append(rows, row)
	}
	return usecase.Output{"modules": rows}
}

func optionalID(in usecase.Input, field string) (shared.ID, error) {
	if in.String(field) == "" {
		return "", nil
	}
	return in.ID(field)
}

// ModuleGate refuses an operation whose module or option is out of use where it acts (UC-INS-21
// checks 3 and 5; specification "levels", application §3.2): one place, on the registry every
// door comes through - REST, MCP, `hubctl` and a rule's action - with one message code each, the
// way the plan's EntitlementGate refuses a feature.
//
// Where it acts is the hub or collection the operation's input names, directly or through an entry
// or a module's own object (GateFields); an operation that names none is judged at the workspace.
// A module whose place cannot be found is judged at the workspace too, and the handler answers for
// it - the gate is no second way to learn whether something exists. An option is not: a lookup
// that fails refuses it (T-35).
type ModuleGate struct {
	Modules Modules
	// Items finds the collection an entry is in. Nil leaves an operation that names only an entry
	// unlocated.
	Items GateItems
	// Objects finds the container a module's own object is in by the input field naming it, read
	// after the places: one entry per key of GateObjectFields.
	Objects map[string]GateObject
	// Trashed finds the container of an object in the trash, for an operation that names one there
	// (usecase.Descriptor.InTrash): one entry per key of GateTrashFields. The other operations'
	// lookups keep the trash out, so a trashed object stays unfound to them.
	Trashed map[string]GateObject
}

// GateObject answers the container an object is in: its hub, or its collection where it belongs
// to one. Empty with no error is an object of the workspace itself.
type GateObject func(ctx context.Context, id shared.ID) (shared.ID, error)

// GateItems is the one read of the item store the gate needs.
type GateItems interface {
	Find(ctx context.Context, id shared.ID) (work.WorkItem, error)
}

// GatePlace is where an operation acts: the workspace with both empty, a hub, or a collection and
// its hub.
type GatePlace struct {
	Hub, Collection shared.ID
}

// placeFields are the input fields that locate an operation's place, in the order they are read:
// a hub, a container (a collection, or a plan that is a hub or a collection), an entry.
var placeFields = []struct {
	name       string
	kind       string
	collection bool
}{
	{"hub_id", "container", false}, {"collection_id", "container", true}, {"container_id", "container", false},
	{"plan_id", "container", false}, {"item_id", "item", true}, {"entry_id", "item", true},
}

// objectFields are the module objects the composition root's Objects resolves; collection marks
// those always in a collection, of those whose name another module's objects share as well, such
// as a comment's.
var objectFields = []struct {
	name       string
	collection bool
	of         module.Key
}{
	{"page_id", false, ""}, {"source_page_id", false, ""}, {"whiteboard_id", false, ""}, {"ci_id", false, ""},
	{"goal_id", false, ""}, {"release_id", false, ""}, {"dashboard_id", false, ""}, {"baseline_id", false, ""},
	{"sprint_id", true, ""}, {"approval_id", true, ""}, {"comment_id", false, module.Whiteboard},
	{"comment_id", false, module.Knowledge},
	{"connector_id", false, module.Assets}, {"run_id", false, module.Assets}, {"hold_id", false, module.Assets},
	{"duplicate_id", false, module.Assets}, {"campaign_id", false, module.Assets},
}

// trashFields are the objects of objectFields the composition root's Trashed finds in the trash.
var trashFields = []string{"goal_id", "dashboard_id", "sprint_id", "release_id"}

// GateTrashFields is the keys Trashed must answer.
func GateTrashFields() []string { return slices.Clone(trashFields) }

// GateObjectKey is the key of Objects that resolves the field for an operation of the module: the
// field's name, or for a field of one module's objects alone the module and the name.
func GateObjectKey(of module.Key, field string) string {
	if of == "" {
		return field
	}
	return string(of) + "." + field
}

// GateObjectFields is the keys Objects must answer.
func GateObjectFields() []string {
	out := make([]string, 0, len(objectFields))
	for _, field := range objectFields {
		out = append(out, GateObjectKey(field.of, field.name))
	}
	return out
}

// GateFields answers the input fields the gate locates an operation of the module by, and of them
// those that always locate a collection - what an option a collection may leave out needs.
func GateFields(of module.Key) (place, collection []string) {
	for _, field := range placeFields {
		place = append(place, field.name)
		if field.collection {
			collection = append(collection, field.name)
		}
	}
	for _, field := range objectFields {
		if field.of != "" && field.of != of {
			continue
		}
		place = append(place, field.name)
		if field.collection {
			collection = append(collection, field.name)
		}
	}
	return place, collection
}

// declaresCollection reports whether the operation declares an input that always locates a
// collection.
func declaresCollection(descriptor usecase.Descriptor) bool {
	_, collection := GateFields(descriptor.Module)
	return slices.ContainsFunc(descriptor.Input, func(field usecase.Field) bool {
		return slices.Contains(collection, field.Name)
	})
}

// placeOf answers the place an operation's input locates, and false where it names one the gate
// cannot find.
func (g ModuleGate) placeOf(ctx context.Context, descriptor usecase.Descriptor, in usecase.Input) (GatePlace, bool) {
	declared := map[string]bool{}
	for _, field := range descriptor.Input {
		declared[field.Name] = true
	}
	for _, field := range placeFields {
		if !declared[field.name] || in.String(field.name) == "" {
			continue
		}
		id, err := in.ID(field.name)
		if err != nil {
			return GatePlace{}, false
		}
		if field.kind == "item" {
			if g.Items == nil {
				return GatePlace{}, false
			}
			item, err := g.Items.Find(ctx, id)
			if err != nil {
				return GatePlace{}, false
			}
			id = item.CollectionID
		}
		return g.containerPlace(ctx, id)
	}
	for _, field := range descriptor.Input {
		find, ok := g.Objects[GateObjectKey(descriptor.Module, field.Name)]
		if !ok {
			find, ok = g.Objects[field.Name]
		}
		if !ok || in.String(field.Name) == "" {
			continue
		}
		id, err := in.ID(field.Name)
		if err != nil {
			return GatePlace{}, false
		}
		container, err := find(ctx, id)
		if trashed, ok := g.trashedFind(descriptor, field.Name); err != nil && ok {
			container, err = trashed(ctx, id)
		}
		if err != nil {
			return GatePlace{}, false
		}
		if container.IsZero() {
			return GatePlace{}, true
		}
		return g.containerPlace(ctx, container)
	}
	return GatePlace{}, true
}

// trashedFind is the lookup of a trashed object the field names, for an operation that declares
// it reaches the trash.
func (g ModuleGate) trashedFind(descriptor usecase.Descriptor, field string) (GateObject, bool) {
	if !descriptor.InTrash {
		return nil, false
	}
	find, ok := g.Trashed[GateObjectKey(descriptor.Module, field)]
	if !ok {
		find, ok = g.Trashed[field]
	}
	return find, ok
}

func (g ModuleGate) containerPlace(ctx context.Context, id shared.ID) (GatePlace, bool) {
	container, err := g.Modules.Containers.Find(ctx, id)
	if err != nil {
		return GatePlace{}, false
	}
	if container.Type == work.ContainerHub {
		return GatePlace{Hub: container.ID}, true
	}
	return GatePlace{Hub: container.ParentID, Collection: container.ID}, true
}

// at reads the modules on at a place and the layers its options resolve through, in the caller's
// transaction: modules and options are one prefix read.
func (m Modules) at(
	ctx context.Context, actor appshared.ActorContext, where GatePlace, flags ...domain.Key,
) (module.Set, []domain.Layer, error) {
	walk := []settingrepo.Place{{Level: domain.LevelWorkspace, ScopeID: actor.TenantID}}
	if !where.Hub.IsZero() {
		walk = append(walk, settingrepo.Place{Level: domain.LevelHub, ScopeID: where.Hub})
	}
	if !where.Collection.IsZero() {
		walk = append(walk, settingrepo.Place{Level: domain.LevelCollection, ScopeID: where.Collection})
	}
	layers, err := m.layers(ctx, walk, flags...)
	if err != nil {
		return nil, nil, err
	}
	return module.SetOf(module.Resolve(layers...)), layers, nil
}

// optionAt refuses an option out of use at a place; found false is a place nobody could find. A
// reference naming a product alone is refused where the product is off, as a module is. closed
// says the operation declares an input that locates a collection.
func optionAt(ref module.OptionRef, on module.Set, layers []domain.Layer, where GatePlace, found, closed bool) error {
	if ref.Option == "" && ref.Module != "" {
		return on.Require(ref.Module)
	}
	option, known := module.LookupOption(ref)
	if !known {
		return module.OptionRefusal(ref, module.OptionOffCode)
	}
	return optionIn(option, on, layers, where, found, closed)
}

// optionIn is optionAt for an option already looked up. An option a collection may leave out is
// judged at the collection the input names; where the operation declares such an input and the
// call names none it is refused, never answered by the hub. An operation that declares none acts
// above the collections and is judged at its hub or the workspace (choice 196's proposal).
func optionIn(option module.Option, on module.Set, layers []domain.Layer, where GatePlace, found, closed bool) error {
	if !found || (option.Collection && closed && where.Collection.IsZero()) {
		return module.OptionRefusal(option.Ref(), module.OptionOffCode)
	}
	if err := module.ResolveOption(option, on.Has(option.Module), layers...).Require(); err != nil {
		return err
	}
	// A product it needs may be switched off after the option was chosen; no switch refuses that,
	// so the gate does (choice 255).
	for _, need := range option.Needs {
		if need.Option == "" {
			if err := on.Require(need.Module); err != nil {
				return err
			}
		}
	}
	return nil
}

// RequireOption refuses an option out of use at a hub or a collection of it, or at the workspace
// with both empty: the question of a use case whose place the gate cannot read from its input.
func (m Modules) RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error {
	if m.Settings == nil || m.UnitOfWork == nil || actor.TenantID.IsZero() {
		return module.OptionRefusal(ref, module.OptionOffCode)
	}
	where := GatePlace{Hub: hubID, Collection: collectionID}
	return m.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		on, layers, err := m.at(ctx, actor, where, flagsAsked(ref)...)
		if err != nil {
			return err
		}
		return optionAt(ref, on, layers, where, true, false)
	})
}

// OptionAtPlace answers whether an option is in use where an operation's input places it, read as
// the gate reads a descriptor's place: the question of a use case that asks an option no operation
// carries. At the workspace it is in use where it is in the standard set. located is false where the
// input names a place nobody can find.
func (g ModuleGate) OptionAtPlace(
	ctx context.Context, actor appshared.ActorContext, descriptor usecase.Descriptor, in usecase.Input, ref module.OptionRef,
) (inUse, located bool, err error) {
	if g.Modules.Settings == nil || g.Modules.UnitOfWork == nil || actor.TenantID.IsZero() {
		return false, false, nil
	}
	err = g.Modules.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		where := GatePlace{}
		located = true
		if g.Modules.Containers != nil {
			where, located = g.placeOf(ctx, descriptor, in)
		}
		if !located {
			return nil
		}
		on, layers, err := g.Modules.at(ctx, actor, where, flagsAsked(ref)...)
		if err != nil {
			return err
		}
		if where.Hub.IsZero() {
			// An act of the workspace uses what a hub storing nothing would: the standard set, not
			// merely what is allowed, which the gate asks of an operation there.
			layers = append(layers, domain.Layer{Level: domain.LevelHub})
		}
		refusal := optionAt(ref, on, layers, where, true, declaresCollection(descriptor))
		if errors.Is(refusal, shared.ErrForbidden) {
			return nil
		}
		inUse = refusal == nil
		return refusal
	})
	return inUse, located, err
}

// admit reads the place the operation acts at and what is in use there in one transaction, so a
// gated call costs one pool acquisition before the handler's own, not two.
func (g ModuleGate) admit(
	ctx context.Context, actor appshared.ActorContext, descriptor usecase.Descriptor, in usecase.Input,
	fields []usecase.Field,
) error {
	if g.Modules.Settings == nil || g.Modules.UnitOfWork == nil || actor.TenantID.IsZero() {
		return g.judge(descriptor, fields, module.Set{}, nil, GatePlace{}, false)
	}
	return g.Modules.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		where, found := GatePlace{}, true
		if g.Modules.Containers != nil {
			where, found = g.placeOf(ctx, descriptor, in)
		}
		judged := where
		if !found {
			judged = GatePlace{}
		}
		refs := []module.OptionRef{descriptor.Option}
		for _, field := range fields {
			refs = append(refs, field.Option)
		}
		on, layers, err := g.Modules.at(ctx, actor, judged, flagsAsked(refs...)...)
		if err != nil {
			return err
		}
		return g.judge(descriptor, fields, on, layers, where, found)
	})
}

func (g ModuleGate) judge(
	descriptor usecase.Descriptor, fields []usecase.Field, on module.Set, layers []domain.Layer, where GatePlace, found bool,
) error {
	if descriptor.Module != "" {
		if err := on.Require(descriptor.Module); err != nil {
			return err
		}
	}
	if !descriptor.Option.IsZero() {
		if err := optionAt(descriptor.Option, on, layers, where, found, declaresCollection(descriptor)); err != nil {
			return err
		}
	}
	for _, field := range fields {
		if err := optionAt(field.Option, on, layers, where, found, declaresCollection(descriptor)); err != nil {
			var refusal *shared.Error
			if errors.As(err, &refusal) {
				return refusal.WithFields(shared.FieldError{Path: "/" + field.Name, Code: refusal.DetailCode})
			}
			return err
		}
	}
	return nil
}

// Wrap puts the gate inside the composition root's middleware.
func (g ModuleGate) Wrap(observe usecase.Middleware) usecase.Middleware {
	return func(descriptor usecase.Descriptor, next usecase.Handler) usecase.Handler {
		handler := next
		var optioned []usecase.Field
		for _, field := range descriptor.Input {
			if !field.Option.IsZero() {
				optioned = append(optioned, field)
			}
		}
		if descriptor.Module != "" || !descriptor.Option.IsZero() || len(optioned) > 0 {
			handler = usecase.HandlerFunc(func(
				ctx context.Context, actor appshared.ActorContext, in usecase.Input,
			) (usecase.Output, error) {
				var present []usecase.Field
				for _, field := range optioned {
					if in.Present(field.Name) {
						present = append(present, field)
					}
				}
				if err := g.admit(ctx, actor, descriptor, in, present); err != nil {
					return nil, err
				}
				return next.Invoke(ctx, actor, in)
			})
		}
		if observe == nil {
			return handler
		}
		return observe(descriptor, handler)
	}
}
