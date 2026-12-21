// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package meta answers what this installation is and what it can do.
package meta

import (
	"context"
	"strings"

	repository "github.com/Jersyfi/hubtask/core/application/repository/meta"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/automation"
	"github.com/Jersyfi/hubtask/core/domain/model/entitlement"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/integration"
	"github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/notification"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	aiprovider "github.com/Jersyfi/hubtask/core/port/ai"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// APIVersion is the one major path of the contract (api-guidelines.md §8).
const APIVersion = "v1"

// Capabilities is the self-description clients configure themselves from instead of hard-coding
// values (api-guidelines.md §1).
//
// Nothing the schema declares is left out: an empty list reads as "this installation has none",
// which is a different statement from "this part of the contract is not implemented" - and the
// first of those, if untrue, is a lie a client would act on.
type Capabilities struct {
	ProductVersion string
	APIVersion     string
	TenancyMode    string
	// WorkspaceHosts is, in multi mode, whether a workspace answers beneath the installation's host
	// or at one the operator assigns (ADR-0095 §6); empty in single mode.
	WorkspaceHosts string
	// InstallationURL is, in multi mode, the installation's own address, where the device's list
	// of workspaces is kept (ADR-0095 §7); empty in single mode, which keeps no list.
	InstallationURL string
	ItemTypes       []work.CapabilityProfile
	// QueryFields is what POST /items:query accepts: which fields may be filtered, ordered and
	// grouped by, and with which operators (api-guidelines.md §3).
	//
	// The catalogue itself rather than a copy of it, for the reason the item types come from the
	// database: a manifest that listed a field the grammar refuses would send a client to build a
	// filter editor for a query that cannot run.
	QueryFields []view.Field
	// QueryKeys are the keys of the Hubtask query's field: value spelling (ADR-0102), the
	// catalogue the parser reads, for the same reason.
	QueryKeys []view.QueryKey
	// ViewLayouts is the set a saved view's layout is validated against. The declaration
	// is the whole of the server's involvement: a layout is stored, echoed back, and never
	// consulted, which is what makes new frontend views possible without a backend change
	// (api-guidelines.md §3).
	ViewLayouts []view.Layout
	// CompletionPolicies and AutoAssignStrategies are the closed sets a collection's policies are
	// validated against. Read from the domain: a policies form built from a copy of the enum
	// would offer a value the installation refuses on the day the domain gains one.
	CompletionPolicies   []work.CompletionPolicy
	AutoAssignStrategies []work.AutoAssignStrategy
	// EventTypes is every type this build emits, and therefore every type a webhook subscription
	// may name. Read from the domain rather than restated here, for the reason the roles
	// are: `SubscribedTypes` refuses a type this build does not emit, so a client offering a list
	// of its own would offer a choice that is refused at the end - and a subscription cannot
	// quietly wait for something that will never arrive.
	EventTypes []event.Type
	// AutomationTriggers is every way a rule may be started, and AutomationActions every use case
	// a rule may perform, named the way a rule names them (automation.md §1.1, §1.3). A rule
	// editor is built from these two lists rather than from a copy: a client with its own would be
	// wrong on the installation that has one more, and an editor built without them is complete
	// and unusable. The triggers are read from the domain, the actions handed
	// in for the reason the scopes are: the catalogue is assembled from these very use cases. The
	// engine's own flow kinds - WAIT, BRANCH, STOP - are not actions in this sense and are not in
	// the list; the contract says a client names those three itself.
	AutomationTriggers []automation.TriggerKind
	AutomationActions  []string
	// AutomationActionFields is, per action kind, what its use case declares: the same
	// declaration the MCP tool schema is built from, so that an action's form is built from the
	// manifest and never from a schema compiled into a client. Handed in with the actions.
	AutomationActionFields map[string][]usecase.Field
	// AutomationActionSummaries is, per action kind, the use case's one sentence: what a
	// rule editor's catalogue says under a kind's name. Handed in with the actions.
	AutomationActionSummaries map[string]string
	// RetentionDataKinds is the catalogue of `data-retention.md` §3, and what this build can do to
	// each. The catalogue itself rather than a copy of it, for the reason the query fields
	// are: the document says a new kind "is then immediately configurable through the API - with
	// no code change to the engine", and a client carrying its own list would be the one place
	// that still needed the code change.
	//
	// Every kind the document names, including the ones nothing sweeps yet - which is what the
	// catalogue's own comment already said this endpoint would answer. A kind with no actions is
	// named here and removed by nothing, which is a different fact from a kind that does not exist,
	// and the two are refused with different codes.
	RetentionDataKinds []lifecycle.Kind
	// SupportedLocales are the locales this installation has a catalogue for, with the metadata
	// a client needs before it has rendered anything (i18n-l10n.md §2, §6). Derived from
	// the catalogue files present - the embedded ones and an operator's directory - which is what
	// makes a new language a file rather than a release (arc42 QS-08). The account's language
	// picker is this list.
	SupportedLocales []i18n.LocaleInfo
	// TextLanguages are the languages this installation can index the text of, as BCP 47 tags
	// (ADR-0034).
	//
	// Read from the database for the reason the item types are: it is the installation's answer
	// rather than the product's, because which text search configurations exist is what its
	// PostgreSQL was built with. A client's language picker is then this list - and an entry
	// written in a language that is not in it is stored and searched word by word rather than
	// refused, which is why this is a manifest entry and not a validation rule.
	TextLanguages []string
	// NotificationCategories and NotificationChannels are what a notification-preference form
	// has rows and columns for. The categories are a closed set in a check constraint;
	// publishing them here is what lets a client render the form from data rather than from a
	// constant compiled into it, and INVITATION is in the list although no preference switches
	// it off - the form shows it and the domain ignores the switch.
	NotificationCategories []string
	NotificationChannels   []string
	// TokenScopes is every scope a credential may be granted here, sorted. Passed in rather than
	// read, for the reason AccessTokenWriter.KnownScopes gives: the catalogue is assembled from
	// these very use cases, and a package that imported it would close the circle (ADR-0001).
	TokenScopes []string
	// Roles is the role matrix as this installation enforces it (domain-model.md §3.2).
	//
	// Read from the matrix rather than restated here, for the reason the item types come from the
	// database: a second copy answers what the first one used to say. It matters most for the two
	// cells no permission name carries - a contributor writes only what is assigned to them, a
	// guest comments on what it may not change - because a client that does not know them draws
	// buttons the server refuses.
	Roles []RoleDescription
	// Limits are the numbers a client has to respect to avoid being refused.
	Limits map[string]int64
	// Features says which optional parts of the installation are configured.
	Features map[string]bool
	// InstanceReachable is whether this caller is in the operator register (ADR-0070 §1).
	//
	// It is what decides whether a client draws a way into `/instance` at all. Hubtask does not
	// draw a control somebody may not use and then refuse it - what the installation permits is
	// read, never compiled in, and a capability that is refused outright is absent rather than
	// disabled. A caller with no credential is false, which is also the honest answer.
	InstanceReachable bool
	// WorkspacePermissions is what the caller holds on the workspace itself, nil for an anonymous
	// caller. Caller-scoped like InstanceReachable and for its reason: a client decides from it
	// whether to draw the administration or the jumble at all, rather than probing a route whose
	// refusal is recorded.
	WorkspacePermissions []service.Permission
	// PrivateHubOffered is whether the caller may create a private hub of their own now, nil for an
	// anonymous caller. Caller-scoped like WorkspacePermissions and for its reason: a client offers a
	// hub of one's own to somebody without STRUCTURE only where the server would create it.
	PrivateHubOffered *bool
	// NotIncluded is what the caller's workspace's plan leaves out, nil for an anonymous caller and
	// a set - empty included - for everybody signed in (multi-tenancy.md §4.2). Caller-scoped like
	// WorkspacePermissions: a client draws "Not included in your plan" in place of the controls the
	// gate would refuse.
	NotIncluded entitlement.LeftOut
	// ModulesOn is the modules on at the caller's workspace (UC-INS-21 check 5), nil for an
	// anonymous caller.
	ModulesOn module.Set
	// AccountLink is the provider's account link, answered only to the workspace's owners and
	// administrators and only where one is in force (multi-tenancy.md §4.2); empty otherwise.
	AccountLink string
	// FrameSources are the https origins a page's embed may frame (HUBTASK_UI_FRAME_SOURCES),
	// empty - never nil - where the operator set none.
	FrameSources []string
	// Legal is the four links this installation is obliged to show, resolved for the caller's
	// workspace or - where there is none - for the installation itself (ADR-0068 §7).
	//
	// Here as well as on `/auth/sign-in-rules`, and not by duplication: that route is what a
	// *signed-out* card reads, and a footer inside the application needs the same four without
	// asking a sign-in route for them. An installation that set none answers none, because a
	// private installation owes nobody an imprint.
	Legal identity.LegalLinks
}

// RoleDescription is one row of that matrix: the columns the role carries unqualified, and how far
// it reaches into a single entry.
type RoleDescription struct {
	Role        identity.Role
	Permissions []service.Permission
	// ItemAccess is answered for every kind of access, including the ones that are AccessNone: an
	// absent key would leave a client guessing, and guessing wrong in the permissive direction is
	// the mistake this whole endpoint exists to prevent.
	ItemAccess map[service.ItemAction]service.ItemAccess
}

// roleMatrix reads the matrix out of the domain service, one row per defined role.
func roleMatrix() []RoleDescription {
	roles := identity.Roles()
	described := make([]RoleDescription, 0, len(roles))

	for _, role := range roles {
		reach := make(map[service.ItemAction]service.ItemAccess, len(service.ItemActions()))
		for _, action := range service.ItemActions() {
			reach[action] = service.ItemAccessOf(role, action)
		}
		described = append(described, RoleDescription{
			Role:        role,
			Permissions: service.PermissionsOf(role),
			ItemAccess:  reach,
		})
	}
	return described
}

// LegalPolicy answers the links an installation is obliged to show, resolved through the levels.
// An interface here rather than the resolver itself, for AiProviders' reason: the
// application layer may not import an adapter, and this package may not reach into another service's
// internals - what it needs is one question answered.
type LegalPolicy interface {
	// Legal answers the links in force for a workspace, or the installation's own where the
	// identifier is zero.
	Legal(ctx context.Context, tenantID shared.ID) (identity.LegalLinks, error)
}

// OperatorRegister answers whether one account operates this installation (ADR-0070 §1).
//
// An interface here rather than the repository, for LegalPolicy's reason: what this package needs
// is one question answered about the caller, and a package that held the register could be asked
// for the list.
type OperatorRegister interface {
	Holds(ctx context.Context, accountID shared.ID) (bool, error)
}

// WorkspacePermissions is the authoriser as the manifest asks it: what the caller holds on the
// workspace, recording nothing (access.Service.HeldOnWorkspace).
type WorkspacePermissions interface {
	HeldOnWorkspace(ctx context.Context, actor appshared.ActorContext) ([]service.Permission, error)
}

// PrivateHubOwners answers, recording nothing, whether the caller is somebody who may own a
// private hub of their own: the question creating one asks instead of STRUCTURE
// (access.Service.MayOwnPrivateHub).
type PrivateHubOwners interface {
	MayOwnPrivateHub(ctx context.Context, actor appshared.ActorContext) (bool, error)
}

// PrivateHubsRule answers whether the workspace allows new private hubs now - the switch creating
// one reads.
type PrivateHubsRule interface {
	PrivateHubsAllowed(ctx context.Context, tenantID shared.ID) (bool, error)
}

// ModulesOn answers the modules on at the actor's workspace, in a read of its own (UC-INS-21).
type ModulesOn interface {
	On(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (module.Set, error)
}

// PlanEntitlements answers what the actor's workspace's plan leaves out, in a read of its own
// (admin.EntitlementGate.LeftOut) - the same answer the registry's gate refuses by.
type PlanEntitlements interface {
	LeftOut(ctx context.Context, actor appshared.ActorContext) (entitlement.LeftOut, error)
}

// AccountLinkTold decides who is told the provider's account link, and answers it
// (identity.AccountLinkTeller): one decision for the manifest and the sign-in.
type AccountLinkTold interface {
	For(ctx context.Context, actor appshared.ActorContext) (string, error)
}

// PeopleCount answers how many people can act in the workspace: a workspace of one has nobody to
// keep a hub from, so nothing offers one there.
type PeopleCount interface {
	CountPeople(ctx context.Context) (int, error)
}

// SetupState answers whether the installation is still empty - no workspace, nobody in the operator
// register - which is the whole condition under which the first start's setup is offered (UC-INS-01).
type SetupState interface {
	Unset(ctx context.Context) (bool, error)
}

// AiProviders answers which provider the caller's workspace uses. An interface here rather
// than the adapter, because the application layer may not import one (ADR-0001) - the same
// declaration work.AiProviders and suggestion.Providers make, for the same reason.
type AiProviders interface {
	For(ctx context.Context, actor appshared.ActorContext) (aiprovider.Provider, error)
}

// GetCapabilities reads the manifest.
//
// The item types come from the database, never from a constant here: a tenant may narrow a
// profile, and a copy in code would answer the default while the database answered the override.
type GetCapabilities struct {
	Profiles  repository.CapabilityProfiles
	Languages repository.TextLanguages
	// Locales answers the catalogues present. Optional for the reason Semantic and
	// Ordering are: a build wired without it answers the source language alone, which is the
	// honest reading of "nothing here says otherwise".
	Locales i18n.Locales
	// Semantic answers whether this installation can search by meaning (ADR-0050). Optional:
	// a build wired without it answers `false`, which is the honest reading of "nothing here says
	// otherwise" and the safe direction - a client offers one control fewer rather than one that
	// will always refuse.
	Semantic repository.SemanticSearch
	// Ordering answers whether names sort under the ICU root collation here. Optional,
	// like Semantic and for the same reason: a build wired without it answers `false`, which is
	// the honest reading of "nothing here says otherwise" - names still sort, in the database's
	// own order.
	Ordering repository.NaturalOrdering
	// Providers answers what the caller's workspace can ask a model to do. Optional,
	// like Semantic and for the same reason: a build wired without it answers `false`, which is
	// the honest reading of "nothing here says otherwise".
	Providers AiProviders
	// Kept answers whose content stays out of AI: a caller kept out is offered no AI action, so
	// both AI features read false for them (UC-PRV-05 check 7, P-05). Nil keeps nobody out.
	Kept KeptOutReader
	// Legal answers the four links. Optional, like Semantic and for the same reason: a
	// build wired without it answers none, which is what an installation with no instance layer has.
	Legal LegalPolicy
	// Operators answers whether the caller may reach the level above the workspaces.
	// Optional: a build wired without it answers false, which draws no way in - the safe direction,
	// because a control that is not drawn is one nobody is refused at.
	Operators OperatorRegister
	// Workspace answers what the caller holds on the workspace. Optional: a build wired without
	// it answers nothing, which draws neither the administration nor the jumble - the safe
	// direction, for Operators' reason.
	Workspace WorkspacePermissions
	// OwnHubs, PrivateHubs and People answer `private_hub_offered` together. Optional: a build wired
	// without any of them answers false, which offers no hub of one's own - the safe direction, for
	// Operators' reason.
	OwnHubs     PrivateHubOwners
	PrivateHubs PrivateHubsRule
	People      PeopleCount
	// Setup answers `features.setup_open`. Optional: a build wired without it answers false, which
	// draws the sign-in card - the safe direction.
	Setup      SetupState
	UnitOfWork persistence.UnitOfWork
	Config     env.Config
	// Actions is every automation action kind that is a use case, handed in from the catalogue at
	// composition for the reason Scopes is; ActionFields what each of them declares.
	Actions         []string
	ActionFields    map[string][]usecase.Field
	ActionSummaries map[string]string
	// ActionEntitlements is the feature each action kind's use case uses, where it uses one: an
	// action a plan leaves out is not offered to a rule editor there.
	ActionEntitlements map[string]entitlement.Feature
	// AccountLinks answers the provider's account link to whom it is for. Optional: a build
	// without it answers none.
	AccountLinks AccountLinkTold
	// Entitlements reads what the caller's plan leaves out. Optional: a build without it answers
	// every feature included.
	Entitlements PlanEntitlements
	// Modules reads the modules on at the caller's workspace. Optional, as Entitlements is.
	Modules ModulesOn
	// Scopes is every scope a token may carry here, handed in from the catalogue at composition
	// for the reason the field on Capabilities records.
	Scopes []string
}

// Execute answers for the actor, who may be anonymous.
//
// An anonymous caller reads the installation scope: the system-defined profiles, which belong to
// no tenant. That is not a hole in the boundary but the strictest position inside it - with no
// tenant context set, every policy comparing against one is false, so no tenant's rows are
// reachable at all (multi-tenancy.md §2.1). It is what lets a client configure itself before it
// has signed in, which is what the endpoint is for (api-guidelines.md §1).
func (g GetCapabilities) Execute(ctx context.Context, actor appshared.ActorContext) (Capabilities, error) {
	scope := persistence.InstallationScope()
	if actor.IsAuthenticated() {
		scope = actor.PersistenceScope()
	}

	var (
		profiles  []work.CapabilityProfile
		languages []string
		semantic  bool
		ordering  bool
		setupOpen bool
	)
	err := g.UnitOfWork.WithinReadOnly(ctx, scope, func(ctx context.Context) error {
		var err error
		if profiles, err = g.Profiles.List(ctx); err != nil {
			return err
		}
		// In the same transaction as the profiles, because it is the same question asked of the
		// same installation - and because a second one would be a second round trip for a manifest
		// a client reads before it has signed in.
		if languages, err = g.Languages.List(ctx); err != nil {
			return err
		}
		if g.Ordering != nil {
			if ordering, err = g.Ordering.Available(ctx); err != nil {
				return err
			}
		}
		// Asked of an anonymous caller only: a credential means a workspace exists, and then the
		// answer is false without a read.
		if g.Setup != nil && !actor.IsAuthenticated() {
			if setupOpen, err = g.Setup.Unset(ctx); err != nil {
				return err
			}
		}
		if g.Semantic == nil {
			return nil
		}
		semantic, err = g.Semantic.Available(ctx)
		return err
	})
	if err != nil {
		return Capabilities{}, err
	}

	// What the workspace's provider can do, asked outside the transaction above because the
	// resolver opens its own - and asked of the resolver rather than of the row, so that "there
	// is no AI here" is decided in one place. The resolver already answers NoopAi for a workspace
	// that configured nothing, chose NOOP, or has not consented (ai-first.md §2); a second copy of
	// that rule here would eventually answer what the first one used to say.
	//
	// Only for an authenticated caller, because a provider is configured per workspace and an
	// anonymous one has no workspace to ask about. `false` is then not merely the safe direction
	// but the accurate answer: an anonymous caller can run no search and ask for no suggestion.
	// The catalogues present, read once at start and answered as they are: a file in a directory
	// is the whole of "enabling the locale" (QS-08), and a source-language-only default where
	// nothing is wired.
	supportedLocales := []i18n.LocaleInfo{{Tag: "en", Direction: "ltr", WeekStart: "SUNDAY", DecimalSeparator: "."}}
	if g.Locales != nil {
		supportedLocales = g.Locales.SupportedLocales()
	}

	// The links, resolved for the caller's workspace or for the installation where there is none.
	// Outside the transaction above for the resolver's own reason: it opens one, and a nested unit
	// of work that changes tenant is refused outright.
	var legal identity.LegalLinks
	if g.Legal != nil {
		resolved, err := g.Legal.Legal(ctx, actor.TenantID)
		if err != nil {
			return Capabilities{}, err
		}
		legal = resolved
	}

	// Whether this caller operates the installation. Only for somebody who is signed in: an
	// anonymous caller has no account to be in a register, and false is then the accurate answer
	// rather than merely the safe one.
	//
	// In the installation's own scope, because the register belongs to no workspace - and outside
	// the transaction above for the resolver's reason: a nested unit of work that changes tenant is
	// refused outright.
	instanceReachable := false
	if g.Operators != nil && actor.IsAuthenticated() && !actor.AccountID.IsZero() {
		if err := g.UnitOfWork.WithinReadOnly(ctx, persistence.InstallationScope(),
			func(ctx context.Context) error {
				held, err := g.Operators.Holds(ctx, actor.AccountID)
				instanceReachable = held
				return err
			}); err != nil {
			return Capabilities{}, err
		}
	}

	// What the caller holds on the workspace. Outside every transaction above, for the operator
	// register's reason: the authoriser opens its own read in the caller's tenant.
	var workspacePermissions []service.Permission
	if g.Workspace != nil && actor.IsAuthenticated() {
		held, err := g.Workspace.HeldOnWorkspace(ctx, actor)
		if err != nil {
			return Capabilities{}, err
		}
		workspacePermissions = held
	}

	// What the caller's plan leaves out, outside every transaction above for the register's reason,
	// and the actions it would refuse with it.
	var notIncluded entitlement.LeftOut
	actions := g.Actions
	if actor.IsAuthenticated() {
		leftOut, err := g.leftOut(ctx, actor)
		if err != nil {
			return Capabilities{}, err
		}
		notIncluded = append(entitlement.LeftOut{}, leftOut...)
		actions = g.offeredActions(leftOut)
	}
	// What each action declares, only to somebody signed in: an anonymous caller writes no rule,
	// and the declarations are most of the manifest's bytes. Empty, never absent, so a client
	// reads one shape.
	actionFields := map[string][]usecase.Field{}
	actionSummaries := map[string]string{}
	if actor.IsAuthenticated() {
		actionFields, actionSummaries = g.ActionFields, g.ActionSummaries
	}
	var modulesOn module.Set
	if actor.IsAuthenticated() && !actor.TenantID.IsZero() {
		modulesOn = module.Set{}
		if g.Modules != nil {
			on, err := g.Modules.On(ctx, actor, "")
			if err != nil {
				return Capabilities{}, err
			}
			modulesOn = on
		}
	}

	// The provider's account link, to the workspace's owners and administrators only.
	var accountLink string
	if g.AccountLinks != nil && actor.IsAuthenticated() {
		// A link that cannot be read is no link: the manifest is what every screen waits on, and the
		// sign-in answers the same failure with its refusal unchanged.
		if link, err := g.AccountLinks.For(ctx, actor); err == nil {
			accountLink = link
		}
	}

	var privateHubOffered *bool
	if actor.IsAuthenticated() {
		offered, err := g.privateHubOffered(ctx, actor)
		if err != nil {
			return Capabilities{}, err
		}
		privateHubOffered = &offered
	}

	var ai aiprovider.ProviderCapabilities
	if g.Providers != nil && actor.IsAuthenticated() {
		provider, err := g.Providers.For(ctx, actor)
		if err != nil {
			return Capabilities{}, err
		}
		ai = provider.Capabilities()
	}
	if (ai.Completion || ai.Embedding) && g.Kept != nil && !actor.AccountID.IsZero() {
		// The same predicate the asking refuses with ai.kept_out, so that nothing offered is
		// refused when taken.
		if err := g.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			kept, err := g.Kept.Read(ctx, actor.TenantID)
			if err == nil && kept.Has(actor.AccountID) {
				ai = aiprovider.ProviderCapabilities{}
			}
			return err
		}); err != nil {
			return Capabilities{}, err
		}
	}

	return Capabilities{
		ProductVersion:            g.Config.Version,
		APIVersion:                APIVersion,
		TenancyMode:               string(g.Config.Tenancy),
		WorkspaceHosts:            workspaceHostsOf(g.Config),
		InstallationURL:           installationURLOf(g.Config),
		ItemTypes:                 profiles,
		QueryFields:               view.Fields(),
		QueryKeys:                 view.QueryKeys(),
		ViewLayouts:               view.Layouts(),
		CompletionPolicies:        work.CompletionPolicies(),
		AutoAssignStrategies:      work.AutoAssignStrategies(),
		EventTypes:                event.Types(),
		AutomationTriggers:        automation.TriggerKinds(),
		AutomationActions:         actions,
		AutomationActionFields:    actionFields,
		AutomationActionSummaries: actionSummaries,
		RetentionDataKinds:        lifecycle.Catalogue(),
		TextLanguages:             languages,
		SupportedLocales:          supportedLocales,
		NotificationCategories:    notificationCategories(),
		NotificationChannels:      notificationChannels(),
		TokenScopes:               g.Scopes,
		Roles:                     roleMatrix(),
		Limits: map[string]int64{
			"max_body_bytes":            g.Config.Request.MaxBodyBytes,
			"max_upload_bytes":          g.Config.Request.MaxUploadBytes,
			"rate_limit_per_minute":     int64(g.Config.RateLimit.TokenPerMinute),
			"anonymous_rate_per_minute": int64(g.Config.RateLimit.AnonymousPerMinute),
			// The bound that makes an entry's reminder list answerable in one page. A
			// constant rather than configuration: it is a shape of the product, and a client
			// reads it here rather than discovering it by being refused.
			"max_reminders_per_item": int64(work.MaxRemindersPerItem),
			// The bound on one template's tree, and therefore on what a single instantiation
			// writes. A client that lets somebody build a template reads it here rather
			// than letting them build a tree of six hundred nodes and refusing it at the end.
			"max_template_nodes": int64(work.MaxTemplateNodes),
			// How many operations one bulk may carry (api-guidelines.md §5). A client that
			// offers a selection reads it here rather than letting somebody select six hundred
			// entries and refusing the request at the end.
			"max_bulk_operations": int64(work.MaxBulkOperations),
			// What one :export answers at most. A client that offers "download this view"
			// reads it here rather than discovering the bound from a truncated file.
			"max_export_rows": int64(view.MaxExportRows),
			// A whiteboard's limits (W-14): a board says how full it is from four fifths of
			// each, before the limit refuses a save.
			"max_board_elements":    int64(whiteboard.MaxElements),
			"max_board_scene_bytes": int64(whiteboard.MaxSceneBytes),
			"max_board_files":       int64(whiteboard.MaxFiles),
			// What a conversion reads (specification.md §4.3, §2.9): a text given inline, and a
			// native package, which a client refuses to write past these before it is saved.
			"max_convert_content": int64(whiteboard.MaxConvertContent),
			"max_package_entries": int64(whiteboard.MaxPackageEntries),
			"max_package_bytes":   int64(whiteboard.MaxArchiveYield),
			// How many entries a change of a board's level places in the structure write itself;
			// above it the write answers 202 with the job (contract.md §4).
			"max_relevel_sync": int64(work.MaxRelevelSync),
		},
		Features: map[string]bool{
			// What is configured, not what is implemented. A client uses this to decide whether
			// to offer an action at all - offering "send by email" on an installation with no
			// SMTP server is a dead end the manifest can prevent.
			"mail": g.Config.Mail.Configured(),
			// Whether the operator's receiving domain is set (ADR-0094): then a workspace's intake
			// has an address there, and a client offers to copy it.
			"mail_domain": g.Config.Mail.InboundDomain != "",
			"storage":     g.Config.Storage.Kind != "",
			"tracing":     g.Config.Tracing.Enabled,
			// Whether this installation serves the web interface at "/" (ADR-0028). A client
			// discovers it here rather than by asking for "/" and reading the answer, which is
			// the same reason every other optional part of the installation is in this map.
			"web_ui": g.Config.UI.Enabled,
			// Whether this installation can seal a backup target's credentials at all. A client that offers "add an S3 target" on an installation with no
			// encryption keyring is offering a form that will be refused at the end; the manifest
			// says so first.
			"backup_encryption": g.Config.Encryption.ActiveKeyID() != "",
			// The same keyring for every secret a workspace keeps: a webhook's signing secret
			// as much as a target's credentials. Named for what it is, so a webhook form need
			// not ask a backup's name.
			"encryption": g.Config.Encryption.ActiveKeyID() != "",
			// Whether the caller's tenant may configure a target of its own. Always true when
			// this installation serves one tenant - there the owner is the operator - and the
			// operator's switch otherwise (backup-restore.md §2).
			"backup_targets": g.Config.Tenancy != env.TenancyMulti || g.Config.Backup.TenantTargets,
			// Whether the caller's workspace can ask a model for a suggestion.
			//
			// Named `ai_suggestions` rather than `ai`, because it is the name /meta/health already
			// gives the same feature in `degraded_features` (observability-reliability.md §7) -
			// one feature, one name, whichever of the two a client reads. It is also the honest
			// scope: what a person loses is suggestions, not "AI".
			"ai_suggestions": ai.Completion,
			// Whether POST /query:ask can answer the caller (Q-6): a question in words beside the
			// query is drawn only where it can, so without AI nothing of it appears (P-14).
			"query_from_words": ai.Completion,
			// Whether the caller's workspace can search by meaning (ADR-0050).
			//
			// Both halves, because either alone is not the feature. The store is read from the
			// database rather than from configuration, for the reason the text languages are: the
			// answer is what this PostgreSQL carries, and pgvector is detected rather than
			// demanded. The provider is read from the workspace, because a database full of
			// pgvector with nobody to produce vectors embeds nothing and matches nothing - the
			// reference stack is exactly that installation until somebody configures a provider.
			//
			// An installation missing either searches lexically, which is complete - so this is a
			// manifest entry and not a warning.
			//
			// And not for a model this process knows the index cannot hold (ADR-0054): the
			// pass refused it and the search is lexical for as long as it stays configured, so a
			// control that offered meaning would offer what the product cannot do. Zero is "not
			// known yet", which is not the same as "fits", and is answered as it always was.
			"semantic_search": semantic && ai.Embedding &&
				ai.EmbeddingDimensions <= workrepo.EmbeddingWidth,
			// Whether names sort under the ICU root collation, the same on every installation
			// (i18n-l10n.md §5). Read from pg_collation rather than assumed, because
			// migration 0080 falls back to the database's own locale where PostgreSQL has no
			// ICU - names still sort then, so this is a manifest entry and not a warning, and a
			// client sorting a list itself with Intl.Collator reads here whether the server
			// already did.
			"natural_ordering": ordering,
			// Whether this installation answers `GET /auth/sign-in-rules` (ADR-0068 §7).
			//
			// The seam that let the sign-in screen land ahead of the core: without this entry a
			// client draws exactly the screen it drew before - no rules under the password field,
			// no forgotten-password link, and **no probe of a route that does not exist**. The
			// same rule every other optional part of the installation follows: what a server
			// serves is read, never compiled in.
			"sign_in_rules": true,
			// Whether `POST /search` takes a filter and answers one with no words (ADR-0064,
			// api-guidelines.md §3). A property of this version, so a constant - it is here for
			// sign_in_rules' reason: a client that also talks to an older server, which does not
			// answer the key, offers no filter there instead of probing for one.
			"search_filter": true,
			// Whether `/presets` is served, every container read answers its structure and
			// `GET /tenant` the workspace's, and both can be written (domain-model.md §2). A
			// property of this version, for search_filter's reason. It does not promise that
			// entries obey the levels and fields yet.
			"structure": true,
			// Whether entries obey their collection's levels and fields: every read marks what the
			// collection hides (`WorkItem.hidden`), and writing it is refused with
			// capability_not_supported (domain-model.md §2). A property of this version.
			"structure_enforced": true,
			// Whether `POST /sync:push` applies PAGE_MOVE, WHITEBOARD_MOVE and CONTAINER_REORDER
			// (offline-sync.md §4.2). A property of this version, for search_filter's reason: a
			// client queues a move offline only where it reads true.
			"offline_moves": true,
			// Whether naming a board's version takes `before_restore_of`, the mark of the version kept
			// before a restore (UC-CNV-06 check 3). A property of this version: a client sends the
			// mark only where it reads true, and names the kept version elsewhere.
			"whiteboard_restore_marker": true,
			// Whether the first start's setup is offered (UC-INS-01): true exactly while the
			// installation has no workspace and nobody in its register, so a client draws the
			// setup card in place of the sign-in card and never offers a setup the server refuses.
			"setup_open": setupOpen,
		},
		Legal:                legal,
		InstanceReachable:    instanceReachable,
		WorkspacePermissions: workspacePermissions,
		PrivateHubOffered:    privateHubOffered,
		NotIncluded:          notIncluded,
		ModulesOn:            modulesOn,
		AccountLink:          accountLink,
		FrameSources:         append([]string{}, g.Config.UI.FrameSources...),
	}, nil
}

func (g GetCapabilities) leftOut(ctx context.Context, actor appshared.ActorContext) (entitlement.LeftOut, error) {
	if g.Entitlements == nil {
		return nil, nil
	}
	return g.Entitlements.LeftOut(ctx, actor)
}

// offeredActions is every action kind whose feature the plan includes: the editor offers no action
// a run would only skip (P-05).
func (g GetCapabilities) offeredActions(leftOut entitlement.LeftOut) []string {
	if len(leftOut) == 0 {
		return g.Actions
	}
	offered := make([]string, 0, len(g.Actions))
	for _, kind := range g.Actions {
		if feature, uses := g.ActionEntitlements[kind]; uses && !leftOut.Includes(feature) {
			continue
		}
		offered = append(offered, kind)
	}
	return offered
}

// privateHubOffered is the condition creating a private hub without STRUCTURE applies - somebody
// who may own one, where the workspace allows them - and the one `private_hubs_offered` adds: more
// than one person. Cheapest first; the people are counted only for somebody it can still matter to.
func (g GetCapabilities) privateHubOffered(ctx context.Context, actor appshared.ActorContext) (bool, error) {
	if g.OwnHubs == nil || g.PrivateHubs == nil || g.People == nil {
		return false, nil
	}
	may, err := g.OwnHubs.MayOwnPrivateHub(ctx, actor)
	if err != nil || !may {
		return false, err
	}
	allowed, err := g.PrivateHubs.PrivateHubsAllowed(ctx, actor.TenantID)
	if err != nil || !allowed {
		return false, err
	}
	var people int
	err = g.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		people, err = g.People.CountPeople(ctx)
		return err
	})
	return people > 1, err
}

func notificationCategories() []string {
	categories := notification.Categories()
	names := make([]string, 0, len(categories))
	for _, category := range categories {
		names = append(names, string(category))
	}
	return names
}

func notificationChannels() []string {
	channels := notification.Channels()
	names := make([]string, 0, len(channels))
	for _, channel := range channels {
		names = append(names, string(channel))
	}
	return names
}

// KeptOutReader answers whose content stays out of AI, inside the caller's transaction. Declared
// here because the application layer may not import a sibling service.
type KeptOutReader interface {
	Read(ctx context.Context, tenantID shared.ID) (integration.KeptOut, error)
}

// workspaceHostsOf is the installation's way of giving a workspace its host, named only where there
// are workspaces to give one: a single-mode installation's one workspace is the installation.
func workspaceHostsOf(config env.Config) string {
	if config.Tenancy != env.TenancyMulti {
		return ""
	}
	if config.WorkspaceHosts == "" {
		return string(env.HostsSubdomain)
	}
	return string(config.WorkspaceHosts)
}

// installationURLOf is the installation's own address in multi mode, and nothing in single mode,
// where the installation's address is the one workspace's.
func installationURLOf(config env.Config) string {
	if config.Tenancy != env.TenancyMulti {
		return ""
	}
	return strings.TrimSuffix(config.BaseURL, "/")
}
