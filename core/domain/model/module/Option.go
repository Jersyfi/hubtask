// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package module

import (
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/setting"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// OptionRef names one option of a module: `workflows.own_levels`. The zero value names none.
type OptionRef struct {
	Module Key
	Option string
}

// IsZero reports whether the reference names no option.
func (r OptionRef) IsZero() bool { return r.Module == "" && r.Option == "" }

// String is the option as the contract spells it in a refusal and in `options_on`.
func (r OptionRef) String() string { return strings.ToLower(string(r.Module)) + "." + r.Option }

// Option is a part of a product a place may leave out (specification "levels", application §3.1).
// A product's core is never an option.
type Option struct {
	Module Key
	Key    string
	// Standard is Hubtask's own default: in the standard set, in use where nothing is stored.
	Standard bool
	// Collection marks an option a collection may leave out; the others are chosen per hub.
	Collection bool
}

// The values of an option at the installation, a plan and the workspace; a hub and a collection
// store only ValueOn and ValueOff, which narrow.
const (
	ValueOn        = "ON"
	ValueAvailable = "AVAILABLE"
	ValueOff       = "OFF"
)

// OwnLevels lets a workspace or a hub define levels of its own beside the three system levels
// (UC-WRK-47).
var OwnLevels = OptionRef{Module: Workflows, Option: "own_levels"}

// options is the catalogue of options, per module in Keys' order.
var options = []Option{
	{Module: Workflows, Key: OwnLevels.Option},
}

// Options is every option of the catalogue.
func Options() []Option { return slices.Clone(options) }

// LookupOption answers the option a reference names.
func LookupOption(ref OptionRef) (Option, bool) {
	for _, option := range options {
		if option.Ref() == ref {
			return option, true
		}
	}
	return Option{}, false
}

// Ref is the option's reference.
func (o Option) Ref() OptionRef { return OptionRef{Module: o.Module, Option: o.Key} }

// SettingKey is the option's catalogue key: `module.workflows.own_levels`.
func (o Option) SettingKey() setting.Key {
	return setting.Key(string(o.Module.SettingKey()) + "." + o.Key)
}

// Definition is the option's catalogue entry. ON, AVAILABLE and OFF at the installation, a plan and
// the workspace, loosest first; a hub and, for an option marked Collection, a collection only
// narrow from what is allowed above.
func (o Option) Definition() setting.Definition {
	levels := []setting.Level{setting.LevelInstance, setting.LevelPlan, setting.LevelWorkspace, setting.LevelHub}
	writers := map[setting.Level]string{
		setting.LevelInstance: "admin:instance", setting.LevelPlan: "admin:instance",
		setting.LevelWorkspace: "STRUCTURE", setting.LevelHub: "STRUCTURE",
	}
	if o.Collection {
		levels = append(levels, setting.LevelCollection)
		writers[setting.LevelCollection] = "STRUCTURE"
	}
	standard := ValueAvailable
	if o.Standard {
		standard = ValueOn
	}
	return setting.Definition{
		Key: o.SettingKey(), Kind: setting.KindChoice,
		Options:  []string{ValueOn, ValueAvailable, ValueOff},
		Levels:   levels,
		Lockable: true, May: setting.MayTighten, TightenFrom: setting.LevelHub,
		Default: standard, Writers: writers,
		Tightens: func(inForce, proposed any) bool {
			return proposed == ValueOff || inForce != ValueOff
		},
	}
}

// OptionDefinitions is every option's entry, in the catalogue's order.
func OptionDefinitions() []setting.Definition {
	out := make([]setting.Definition, 0, len(options))
	for _, option := range options {
		out = append(out, option.Definition())
	}
	return out
}

// The refusals of an option out of use.
const (
	OptionOffCode = "module.option_off"
)

// OptionState is an option as a place resolves it.
type OptionState struct {
	Option Option
	InUse  bool
	// Code is why it is not in use: OffCode where its product is off, OptionOffCode otherwise.
	Code string
}

// Require refuses an option out of use, as the gate does through every door.
func (s OptionState) Require() error {
	if s.InUse {
		return nil
	}
	return OptionRefusal(s.Option.Ref(), s.Code)
}

// OptionRefusal is the refusal of an option out of use; module.off names only the product.
func OptionRefusal(ref OptionRef, code string) error {
	if code == OffCode {
		return shared.ErrForbidden.WithDetail(OffCode).WithParams(map[string]string{"module": string(ref.Module)})
	}
	return shared.ErrForbidden.WithDetail(OptionOffCode).
		WithParams(map[string]string{"module": string(ref.Module), "option": ref.Option})
}

// ResolveOption answers whether an option is in use at a place (specification "levels",
// application §3.2), given whether its product is on there and the layers from the installation
// down to the place, top-down. With no hub layer the place is the workspace, where an option is in
// use when it is allowed.
func ResolveOption(option Option, productOn bool, layers ...setting.Layer) OptionState {
	off := OptionState{Option: option, Code: OptionOffCode}
	if !productOn {
		off.Code = OffCode
		return off
	}
	key := option.SettingKey()
	value := func(layer setting.Layer) (string, setting.Hold, bool) {
		entry, held := layer.Entries[key]
		if !held {
			return "", "", false
		}
		text, _ := entry.Value.(string)
		return text, entry.Hold, text != ""
	}
	var above, hub, collection []setting.Layer
	for _, layer := range layers {
		switch layer.Level {
		case setting.LevelInstance, setting.LevelPlan, setting.LevelWorkspace:
			above = append(above, layer)
		case setting.LevelHub:
			hub = append(hub, layer)
		case setting.LevelCollection:
			collection = append(collection, layer)
		}
	}
	lockedOn := false
	for _, layer := range above {
		stored, hold, held := value(layer)
		if held && stored == ValueOff {
			return off
		}
		if held && stored == ValueOn && hold == setting.HoldLock {
			lockedOn = true
		}
	}
	if len(hub) == 0 {
		return OptionState{Option: option, InUse: true}
	}
	inUse := option.Standard
	for _, layer := range above {
		if stored, _, held := value(layer); held {
			inUse = stored == ValueOn
		}
	}
	if stored, _, held := value(hub[0]); held && !lockedOn {
		inUse = stored == ValueOn
	}
	if lockedOn {
		inUse = true
	}
	if option.Collection && len(collection) > 0 && inUse {
		if stored, _, held := value(collection[0]); held && stored == ValueOff {
			inUse = false
		}
	}
	if !inUse {
		return off
	}
	return OptionState{Option: option, InUse: true}
}
