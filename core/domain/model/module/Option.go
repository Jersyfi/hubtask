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

// String is the option as the contract spells it in a refusal and in `options_on`; a reference
// without an option is its product's key.
func (r OptionRef) String() string {
	if r.Option == "" {
		return string(r.Module)
	}
	return strings.ToLower(string(r.Module)) + "." + r.Option
}

// Option is a part of a product a place may leave out (specification "levels", application §3.1).
// A product's core is never an option.
type Option struct {
	Module Key
	Key    string
	// Standard is Hubtask's own default: in the standard set, in use where nothing is stored.
	Standard bool
	// Collection marks an option a collection may leave out; the others are chosen per hub.
	Collection bool
	// Needs is what the option cannot be in use without: another option, or a product (a reference
	// with no option).
	Needs []OptionRef
	// FlagKey is the existing flag that is the option, true or false at its levels; such an option
	// is never in a standard set, and its catalogue entry is the flag's own.
	FlagKey setting.Key
	// HubAlone marks a flag each hub decides alone, as it did before it became an option: its
	// entry is setting.HubFlag, so a value a hub stored before stays in force.
	HubAlone bool
}

// The values of an option at the installation, a plan and the workspace; a hub and a collection
// store only ValueOn and ValueOff, which narrow.
const (
	ValueOn        = "ON"
	ValueAvailable = "AVAILABLE"
	ValueOff       = "OFF"
)

// Approvals lets a hub's workflow steps wait for people's yes before they are taken, and its
// approvers decide them, alone or through a delegate (UC-SVC-08).
var Approvals = OptionRef{Module: Workflows, Option: "approvals"}

// OwnLevels lets a workspace or a hub define levels of its own beside the three system levels
// (UC-WRK-47).
var OwnLevels = OptionRef{Module: Workflows, Option: "own_levels"}

// TypesForms lets a place give its entries types of its own with their forms (UC-FLW-01); without
// it every new entry takes its level's system type.
var TypesForms = OptionRef{Module: Workflows, Option: "types_forms"}

// Estimates lets a hub size its entries in points, hours or sizes (UC-PLN-07).
var Estimates = OptionRef{Module: Planning, Option: "estimates"}

// Sprints lets a hub's teams plan time-boxed sprints over estimated entries (UC-PLN-07).
var Sprints = OptionRef{Module: Planning, Option: "sprints"}

// Releases lets a hub plan releases and gather its entries into them (UC-PLN-08).
var Releases = OptionRef{Module: Planning, Option: "releases"}

// Baselines lets a hub keep a plan's dates as baselines and hold its forecast to a tolerance
// (UC-PLN-04).
var Baselines = OptionRef{Module: Planning, Option: "baselines"}

// PageComments lets a hub discuss a page, as a whole or at a passage (UC-DOC-03).
var PageComments = OptionRef{Module: Knowledge, Option: "comments"}

// Drafts lets a hub's writers prepare changes in drafts before readers see them (UC-DOC-15): the
// hub's own switch.
var Drafts = OptionRef{Module: Knowledge, Option: "drafts"}

// Verification lets a hub keep a page known to be right by an owner and a review date, and tell
// the owner when the review falls due (UC-DOC-12). A private hub has no use for it, so it can be
// left out.
var Verification = OptionRef{Module: Knowledge, Option: "verification"}

// PublicLinks lets a page be opened read-only by a link without signing in (UC-DOC-08): the
// workspace's switch, which a hub only narrows - the Wiki's *Sharing outside*.
var PublicLinks = OptionRef{Module: Knowledge, Option: "public_links"}

// Translations lets a hub's pages carry language variants, which a portal answers in their
// language (UC-DOC-13).
var Translations = OptionRef{Module: Knowledge, Option: "translations"}

// HelpArticles lets a hub's pages be published to a service's portal, where its requesters read,
// find and rate them (UC-DOC-13); it needs the Service desk.
var HelpArticles = OptionRef{Module: Knowledge, Option: "help_articles"}

// WhiteboardComments lets a hub discuss a board in threads on it (UC-CNV-09).
var WhiteboardComments = OptionRef{Module: Whiteboard, Option: "comments"}

// WhiteboardSessions lets a hub run a session on a live board, with votes and a timer (UC-CNV-05).
// Both live in the board's live document alone, which the server cannot read apart, so the client
// holds it (known-traps.md, "an option the server cannot hold").
var WhiteboardSessions = OptionRef{Module: Whiteboard, Option: "sessions"}

// Promises lets a hub's desk hold its requests to SLA policies and report how they were kept
// (UC-SVC-02).
var Promises = OptionRef{Module: ServiceDesk, Option: "promises"}

// ReplyTemplates lets a hub's desk answer with canned replies an entry fills (UC-SVC-06).
var ReplyTemplates = OptionRef{Module: ServiceDesk, Option: "reply_templates"}

// Satisfaction lets a hub's requesters say how satisfied they were with a resolved request
// (UC-SVC-07).
var Satisfaction = OptionRef{Module: ServiceDesk, Option: "satisfaction"}

// PublicForms lets a hub's collections take requests through a public form, without signing in
// (UC-SVC-13): the workspace's switch, which a hub only narrows.
var PublicForms = OptionRef{Module: ServiceDesk, Option: "public_forms"}

// RequesterOrganisations lets a hub's desk group its requesters by mail domain into organisations
// that may share their requests (UC-SVC-11).
var RequesterOrganisations = OptionRef{Module: ServiceDesk, Option: "organisations"}

// Discovery lets a hub fill its inventory from connectors and sources, reconcile it and settle
// what a run held back (UC-AST-02, UC-AST-07).
var Discovery = OptionRef{Module: Assets, Option: "discovery"}

// Attestation lets a hub ask the owners of its objects to confirm them, campaign by campaign
// (UC-AST-10).
var Attestation = OptionRef{Module: Assets, Option: "attestation"}

// Register lets a hub keep its devices' and licences' register records through their life to
// their disposal (UC-AST-12).
var Register = OptionRef{Module: Assets, Option: "register"}

// Software lets a hub count its installed software by product, under the workspace's aliases.
var Software = OptionRef{Module: Assets, Option: "software"}

// Timesheets lets people hand in their weeks of time and have them approved (UC-TIM-02, UC-TIM-03).
var Timesheets = OptionRef{Module: Time, Option: "timesheets"}

// Capacity lets a hub lay out who has room, from people's capacities and absences (UC-TIM-06,
// UC-TIM-07).
var Capacity = OptionRef{Module: Time, Option: "capacity"}

// RatesBudgets lets a hub price its time and hold it to a budget: billing rates and budgets at
// their plan, the cost rates of people and roles at the workspace (UC-TIM-08).
var RatesBudgets = OptionRef{Module: Time, Option: "rates_budgets"}

// Portfolios lets the workspace keep portfolios of its projects with their health and roadmap
// (UC-GOL-03).
var Portfolios = OptionRef{Module: Goals, Option: "portfolios"}

// PublicRoadmaps lets a portfolio's roadmap be opened by a link without signing in (UC-GOL-03
// check 15): the workspace's switch, which a hub only narrows.
var PublicRoadmaps = OptionRef{Module: Goals, Option: "public_roadmaps"}

// ApproveEveryAct holds every act of an agent but a read for a person where it is in use, whatever
// the agent's policy says (UC-AGT-02). No operation carries it: admission asks it.
var ApproveEveryAct = OptionRef{Module: Agents, Option: "approve_every_act"}

// options is the catalogue of options, per module in Keys' order.
var options = []Option{
	{Module: Workflows, Key: TypesForms.Option, Standard: true, Collection: true},
	{Module: Workflows, Key: Approvals.Option, Collection: true},
	{Module: Workflows, Key: OwnLevels.Option},
	{Module: Planning, Key: Estimates.Option, Collection: true},
	{Module: Planning, Key: Sprints.Option, Collection: true, Needs: []OptionRef{Estimates}},
	{Module: Planning, Key: Releases.Option},
	{Module: Planning, Key: Baselines.Option},
	{Module: Knowledge, Key: PageComments.Option, Standard: true},
	{Module: Knowledge, Key: Drafts.Option, FlagKey: "knowledge.drafts", HubAlone: true},
	{Module: Knowledge, Key: Verification.Option, Standard: true},
	{Module: Knowledge, Key: PublicLinks.Option, FlagKey: "knowledge.public_links"},
	{Module: Knowledge, Key: Translations.Option},
	{Module: Knowledge, Key: HelpArticles.Option, Needs: []OptionRef{{Module: ServiceDesk}}},
	{Module: Whiteboard, Key: WhiteboardComments.Option, Standard: true},
	{Module: Whiteboard, Key: WhiteboardSessions.Option},
	{Module: ServiceDesk, Key: Promises.Option, Standard: true},
	{Module: ServiceDesk, Key: ReplyTemplates.Option, Standard: true},
	{Module: ServiceDesk, Key: Satisfaction.Option, Standard: true},
	{Module: ServiceDesk, Key: PublicForms.Option, FlagKey: "servicedesk.public_forms"},
	{Module: ServiceDesk, Key: RequesterOrganisations.Option},
	{Module: Assets, Key: Discovery.Option},
	{Module: Assets, Key: Attestation.Option},
	{Module: Assets, Key: Register.Option},
	{Module: Assets, Key: Software.Option},
	{Module: Time, Key: Timesheets.Option},
	{Module: Time, Key: Capacity.Option},
	{Module: Time, Key: RatesBudgets.Option},
	{Module: Goals, Key: Portfolios.Option, Standard: true},
	{Module: Goals, Key: PublicRoadmaps.Option, FlagKey: "goals.public_roadmaps", Needs: []OptionRef{Portfolios}},
	{Module: Agents, Key: ApproveEveryAct.Option, Standard: true},
}

// Options is every option of the catalogue.
func Options() []Option { return slices.Clone(options) }

// Options answers the module's options, in the catalogue's order.
func (k Key) Options() []Option {
	var out []Option
	for _, option := range options {
		if option.Module == k {
			out = append(out, option)
		}
	}
	return out
}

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

// SettingKey is the option's catalogue key: `module.workflows.own_levels`, or a flag's own key.
func (o Option) SettingKey() setting.Key {
	if o.IsFlag() {
		return o.FlagKey
	}
	return setting.Key(string(o.Module.SettingKey()) + "." + o.Key)
}

// IsFlag reports whether the option is an existing flag, its entry the flag's own.
func (o Option) IsFlag() bool { return o.FlagKey != "" }

// Definition is the option's catalogue entry. ON, AVAILABLE and OFF at the installation, a plan and
// the workspace, loosest first; a hub and, for an option marked Collection, a collection only
// narrow from what is allowed above. A flag's is the flag's own, which a hub only narrows, or which
// a hub alone decides.
func (o Option) Definition() setting.Definition {
	if o.IsFlag() && o.HubAlone {
		return setting.HubFlag(o.FlagKey)
	}
	if o.IsFlag() {
		return setting.PublicFlag(o.FlagKey)
	}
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

// OptionDefinitions is the entry of every option that is not a flag, in the catalogue's order; a
// flag's entry is defined beside what it switches.
func OptionDefinitions() []setting.Definition {
	out := make([]setting.Definition, 0, len(options))
	for _, option := range options {
		if !option.IsFlag() {
			out = append(out, option.Definition())
		}
	}
	return out
}

// The refusals of an option out of use, and of a write no option takes.
const (
	OptionOffCode          = "module.option_off"
	OptionUnknownCode      = "module.option_unknown"
	OptionValueInvalidCode = "module.option_value_invalid"
	OptionHubOnlyCode      = "module.option_hub_only"
	OptionNotInHubCode     = "module.option_not_in_hub"
)

// CheckOptionWrite refuses a value a place may not store for an option (contract §7.2): a hub and
// a collection store only ON and OFF, a flag only its own true or false (written as ON or OFF), a
// collection only an option marked Collection, and ON only where the hub has the option in use.
func CheckOptionWrite(option Option, level setting.Level, value string, inUseAtHub bool) error {
	invalid := shared.ErrValidation.WithDetail(OptionValueInvalidCode).
		WithFields(shared.FieldError{Path: "/value", Code: OptionValueInvalidCode})
	switch value {
	case ValueOn, ValueOff:
	case ValueAvailable:
		if option.IsFlag() || level == setting.LevelHub || level == setting.LevelCollection {
			return invalid
		}
	default:
		return invalid
	}
	if level != setting.LevelCollection {
		return nil
	}
	if !option.Collection {
		return shared.ErrValidation.WithDetail(OptionHubOnlyCode).
			WithFields(shared.FieldError{Path: "/collection_id", Code: OptionHubOnlyCode})
	}
	if value == ValueOn && !inUseAtHub {
		return shared.ErrConflict.WithDetail(OptionNotInHubCode).
			WithParams(map[string]string{"module": string(option.Module), "option": option.Key})
	}
	return nil
}

// Storable answers the values a place may store for a choice option under what the levels above
// resolve to: the questions CheckOptionWrite and setting.Check put to a write, so a plan refuses
// what its apply would. A flag answers nil - it never travels as a choice (contract §13).
func Storable(option Option, level setting.Level, above setting.Resolution, inUseAtHub bool) []string {
	if option.IsFlag() {
		return nil
	}
	out := []string{}
	for _, value := range []string{ValueOn, ValueAvailable, ValueOff} {
		if CheckOptionWrite(option, level, value, inUseAtHub) != nil {
			continue
		}
		if setting.Check(option.Definition(), level, above, setting.Entry{Value: value, Hold: setting.HoldSet}) == nil {
			out = append(out, value)
		}
	}
	return out
}

// UnmetOption answers the first option of the catalogue in use whose need is not - an option it
// needs out of use, or a product it needs off -, then the first product on whose needed option is
// out of use, named by a reference without an option. A switch may not leave that behind
// (`module.needed`).
func UnmetOption(catalogue []Option, on Set, inUse func(OptionRef) bool) (option, needed OptionRef, unmet bool) {
	return UnmetOptionWaiving(catalogue, on, inUse, nil)
}

// UnmetOptionWaiving is UnmetOption without the products' needs that waived answers true for: a
// collection whose types reach no portal does not need Types and forms for the desk
// (UC-WRK-50 check 16). A nil waived waives nothing.
func UnmetOptionWaiving(
	catalogue []Option, on Set, inUse func(OptionRef) bool, waived func(product Key, need OptionRef) bool,
) (option, needed OptionRef, unmet bool) {
	all := UnmetOptions(catalogue, on, inUse, waived)
	if len(all) == 0 {
		return OptionRef{}, OptionRef{}, false
	}
	return all[0].Option, all[0].Needed, true
}

// UnmetNeed is an option in use, or a product on (a reference without an option), and what it
// needs that is not.
type UnmetNeed struct{ Option, Needed OptionRef }

// UnmetOptions answers every need UnmetOptionWaiving answers the first of, in the same order.
func UnmetOptions(
	catalogue []Option, on Set, inUse func(OptionRef) bool, waived func(product Key, need OptionRef) bool,
) []UnmetNeed {
	var out []UnmetNeed
	for _, candidate := range catalogue {
		if !on.Has(candidate.Module) || !inUse(candidate.Ref()) {
			continue
		}
		for _, need := range candidate.Needs {
			if need.Option == "" && !on.Has(need.Module) || need.Option != "" && !inUse(need) {
				out = append(out, UnmetNeed{Option: candidate.Ref(), Needed: need})
			}
		}
	}
	for _, product := range on {
		for _, need := range product.NeedsOptions() {
			if !inUse(need) && (waived == nil || !waived(product, need)) {
				out = append(out, UnmetNeed{Option: OptionRef{Module: product}, Needed: need})
			}
		}
	}
	return out
}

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
	if option.IsFlag() {
		return resolveFlag(option, layers)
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

// resolveFlag answers a flag option by its flag's own definition: the nearest layer above the hubs
// that stores it decides, a lock there winning, false where none stores it; a hub only narrows.
// Its product is on.
func resolveFlag(option Option, layers []setting.Layer) OptionState {
	if on, _ := setting.Resolve(option.Definition(), layers...).Effective.(bool); on {
		return OptionState{Option: option, InUse: true}
	}
	return OptionState{Option: option, Code: OptionOffCode}
}
