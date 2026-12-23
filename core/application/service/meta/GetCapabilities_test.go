// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package meta

import (
	"context"
	"errors"
	"slices"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/meta"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/automation"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/notification"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	aiprovider "github.com/Jersyfi/hubtask/core/port/ai"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/secret"
)

var tenant = shared.ID("018f2a1b-0000-7000-8000-0000000000ab")

type unitOfWork struct {
	scopes    []persistence.Scope
	readWrite bool
}

func (u *unitOfWork) Within(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	u.readWrite = true
	u.scopes = append(u.scopes, scope)
	return fn(ctx)
}

func (u *unitOfWork) WithinReadOnly(ctx context.Context, scope persistence.Scope, fn func(context.Context) error) error {
	u.scopes = append(u.scopes, scope)
	return fn(ctx)
}

type profiles struct {
	list []work.CapabilityProfile
	err  error
}

func (p profiles) List(context.Context) ([]work.CapabilityProfile, error) { return p.list, p.err }

// The manifest answers with the profiles in force, so the system defaults are not what it reads.
// The method exists because the port declares it - the hierarchy needs it (ADR-0006).
func (p profiles) ListSystem(context.Context) ([]work.CapabilityProfile, error) {
	return p.list, p.err
}

// languages is what the installation can index, as the database answers it.
type languages struct {
	tags []string
	err  error
}

func (l languages) List(context.Context) ([]string, error) { return l.tags, l.err }

func systemDefaults() []work.CapabilityProfile {
	return []work.CapabilityProfile{
		{
			Type:              work.ItemTask,
			Capabilities:      []work.Capability{work.CapabilityCompletion, work.CapabilityCover},
			AllowedChildTypes: []work.ItemType{work.ItemWorkPackage, work.ItemActivity},
			MaxDepth:          3,
		},
		{
			Type:         work.ItemActivity,
			Capabilities: []work.Capability{work.CapabilityCompletion},
			MaxDepth:     1,
		},
	}
}

func handler(store profiles, uow *unitOfWork) GetCapabilities {
	return GetCapabilities{
		Profiles:   store,
		Languages:  languages{tags: []string{"de", "en"}},
		UnitOfWork: uow,
		Config: env.Config{
			Version: "1.2.3",
			Tenancy: env.TenancySingle,
			Request: env.RequestConfig{MaxBodyBytes: 1 << 20, MaxUploadBytes: 1 << 26},
			Mail:    env.MailConfig{Host: "smtp.example.com"},
		},
	}
}

func TestTheManifestAnswersFromTheDatabase(t *testing.T) {
	uow := &unitOfWork{}

	capabilities, err := handler(profiles{list: systemDefaults()}, uow).
		Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if len(capabilities.ItemTypes) != 2 {
		t.Fatalf("%d item types", len(capabilities.ItemTypes))
	}
	if capabilities.ItemTypes[0].Type != work.ItemTask || capabilities.ItemTypes[0].MaxDepth != 3 {
		t.Errorf("first profile = %+v", capabilities.ItemTypes[0])
	}
	if !capabilities.ItemTypes[0].Allows(work.CapabilityCover) {
		t.Error("a task cannot have a cover")
	}
	if capabilities.ItemTypes[1].Allows(work.CapabilityCover) {
		t.Error("an activity can have a cover")
	}
}

// An anonymous caller reads the rows that belong to no tenant. With no tenant context set, every
// policy comparing against one is false - which is stricter than a tenant scope, not looser.
func TestAnAnonymousCallerReadsTheInstallationScope(t *testing.T) {
	uow := &unitOfWork{}

	if _, err := handler(profiles{list: systemDefaults()}, uow).
		Execute(t.Context(), appshared.Anonymous("en", "UTC")); err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if len(uow.scopes) != 1 {
		t.Fatalf("%d transactions", len(uow.scopes))
	}
	if !uow.scopes[0].Installation {
		t.Errorf("scope = %+v, want the installation scope", uow.scopes[0])
	}
	if !uow.scopes[0].TenantID.IsZero() {
		t.Error("the anonymous read claimed a tenant")
	}
}

func TestAnAuthenticatedCallerReadsItsOwnTenant(t *testing.T) {
	uow := &unitOfWork{}
	actor := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant}

	if _, err := handler(profiles{list: systemDefaults()}, uow).Execute(t.Context(), actor); err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if uow.scopes[0].Installation {
		t.Error("an authenticated caller read the installation scope and would miss its overrides")
	}
	if uow.scopes[0].TenantID != tenant {
		t.Errorf("scope = %+v", uow.scopes[0])
	}
}

// The manifest is a read. A read-write transaction would be refused under the installation scope
// anyway, and asking for one here would be the mistake that surfaces as a policy violation.
func TestTheManifestNeverOpensAWriteTransaction(t *testing.T) {
	uow := &unitOfWork{}

	if _, err := handler(profiles{list: systemDefaults()}, uow).
		Execute(t.Context(), appshared.Anonymous("en", "UTC")); err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if uow.readWrite {
		t.Error("the manifest opened a read-write transaction")
	}
}

func TestTheManifestReportsTheInstallation(t *testing.T) {
	capabilities, err := handler(profiles{list: systemDefaults()}, &unitOfWork{}).
		Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if capabilities.ProductVersion != "1.2.3" || capabilities.APIVersion != APIVersion {
		t.Errorf("versions = %q / %q", capabilities.ProductVersion, capabilities.APIVersion)
	}
	if capabilities.TenancyMode != string(env.TenancySingle) {
		t.Errorf("tenancy = %q", capabilities.TenancyMode)
	}
	if capabilities.WorkspaceHosts != "" {
		t.Errorf("a single-mode installation names a way of giving hosts: %q", capabilities.WorkspaceHosts)
	}
	if capabilities.Limits["max_body_bytes"] != 1<<20 {
		t.Errorf("limits = %v", capabilities.Limits)
	}
	// The two product-shaped bounds a client needs before it builds an editor: how many reminders
	// an entry carries, and how large a template's tree may be.
	if capabilities.Limits["max_reminders_per_item"] != int64(work.MaxRemindersPerItem) ||
		capabilities.Limits["max_template_nodes"] != int64(work.MaxTemplateNodes) ||
		capabilities.Limits["max_bulk_operations"] != int64(work.MaxBulkOperations) {
		t.Errorf("the product's own bounds are missing from %v", capabilities.Limits)
	}
	if !capabilities.Features["mail"] {
		t.Error("a configured SMTP server is not reported as a feature")
	}
}

// The origins a page's embed may frame are the operator's, answered as configured so a client frames
// exactly what the interface's policy allows; none is an empty list, never absent.
func TestTheManifestNamesTheFramedOrigins(t *testing.T) {
	use := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	capabilities, err := use.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil || capabilities.FrameSources == nil || len(capabilities.FrameSources) != 0 {
		t.Fatalf("by default: %v, %v", capabilities.FrameSources, err)
	}
	use.Config.UI.FrameSources = []string{"https://dashboards.example.org"}
	capabilities, err = use.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil || len(capabilities.FrameSources) != 1 || capabilities.FrameSources[0] != "https://dashboards.example.org" {
		t.Fatalf("configured: %v, %v", capabilities.FrameSources, err)
	}
}

// Nothing is invented when the SMTP server is absent: a client uses this to decide whether to
// offer the action at all.
func TestAnUnconfiguredFeatureIsReportedAsAbsent(t *testing.T) {
	h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	h.Config.Mail.Host = ""

	capabilities, err := h.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if capabilities.Features["mail"] {
		t.Error("mail is reported although no server is configured")
	}
}

func TestAReadFailureSurfaces(t *testing.T) {
	_, err := handler(profiles{err: shared.ErrUnavailable}, &unitOfWork{}).
		Execute(t.Context(), appshared.Anonymous("en", "UTC"))

	if !errors.Is(err, shared.ErrUnavailable) {
		t.Errorf("error = %v", err)
	}
}

// What starts a rule and what a rule may do are answered, and answered from the domain and the
// catalogue rather than from a copy - an editor with nothing here to read can save no rule.
func TestTheManifestReportsTheAutomationVocabulary(t *testing.T) {
	h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	h.Actions = []string{"COMPLETE_WORK_ITEM", "CREATE_CONTAINER"}
	manifest, err := h.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("reading the manifest: %v", err)
	}

	if !slices.Equal(manifest.AutomationTriggers, automation.TriggerKinds()) {
		t.Errorf("triggers %v, want the domain's %v", manifest.AutomationTriggers, automation.TriggerKinds())
	}
	for _, kind := range manifest.AutomationTriggers {
		if !kind.Valid() {
			t.Errorf("the manifest offers %q, which no rule may carry", kind)
		}
	}
	if !slices.Equal(manifest.AutomationActions, h.Actions) {
		t.Errorf("actions %v, want the catalogue's %v", manifest.AutomationActions, h.Actions)
	}
}

// What each action declares goes to a signed-in caller only; an anonymous one gets both maps
// present and empty, so the shape stays one.
func TestTheActionsDeclarationsAreTheSignedInCallers(t *testing.T) {
	fields := map[string][]usecase.Field{"COMPLETE_WORK_ITEM": {{Name: "item_id", Kind: usecase.KindString, Required: true}}}
	summaries := map[string]string{"COMPLETE_WORK_ITEM": "Completes an entry."}
	for _, test := range []struct {
		name  string
		actor appshared.ActorContext
		want  int
	}{
		{"anonymous", appshared.Anonymous("en", "UTC"), 0},
		{"signed in", member(), 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
			h.ActionFields, h.ActionSummaries = fields, summaries
			manifest, err := h.Execute(t.Context(), test.actor)
			if err != nil {
				t.Fatalf("reading the manifest: %v", err)
			}
			if manifest.AutomationActionFields == nil || manifest.AutomationActionSummaries == nil {
				t.Fatalf("a map is absent: fields %v, summaries %v", manifest.AutomationActionFields, manifest.AutomationActionSummaries)
			}
			if len(manifest.AutomationActionFields) != test.want || len(manifest.AutomationActionSummaries) != test.want {
				t.Errorf("fields %v, summaries %v, want %d each", manifest.AutomationActionFields, manifest.AutomationActionSummaries, test.want)
			}
		})
	}
}

// The manifest describes the role matrix, and describes it out of the matrix rather than
// from a copy - so that a client renders the actions it offers from data.
func TestTheManifestReportsTheRoleMatrix(t *testing.T) {
	manifest, err := handler(profiles{list: systemDefaults()}, &unitOfWork{}).
		Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("reading the manifest: %v", err)
	}

	if len(manifest.Roles) != len(identity.Roles()) {
		t.Fatalf("%d rows, want one per defined role", len(manifest.Roles))
	}

	described := map[identity.Role]RoleDescription{}
	for _, row := range manifest.Roles {
		described[row.Role] = row
	}

	// Every kind of access is answered for every role: an absent key would leave a client
	// guessing, and the permissive guess is what this endpoint exists to prevent.
	for role, row := range described {
		for _, action := range service.ItemActions() {
			if _, answered := row.ItemAccess[action]; !answered {
				t.Errorf("%s has no answer for %s", role, action)
			}
		}
	}

	// The two cells no permission name carries, which are the reason the section exists.
	contributor := described[identity.RoleContributor]
	if contributor.ItemAccess[service.ItemChange] != service.AccessAssigned {
		t.Errorf("a contributor's change is %q, want ASSIGNED", contributor.ItemAccess[service.ItemChange])
	}
	if contributor.ItemAccess[service.ItemCreate] != service.AccessAll {
		t.Errorf("a contributor's create is %q, want ALL", contributor.ItemAccess[service.ItemCreate])
	}

	guest := described[identity.RoleGuest]
	if guest.ItemAccess[service.ItemComment] != service.AccessAll {
		t.Errorf("a guest's comment is %q, want ALL", guest.ItemAccess[service.ItemComment])
	}
	if guest.ItemAccess[service.ItemChange] != service.AccessNone {
		t.Errorf("a guest's change is %q, want NONE", guest.ItemAccess[service.ItemChange])
	}

	// The permission half comes from the same table: an administrator ranks above a member and
	// still may not delete a container.
	admin := described[identity.RoleAdmin]
	for _, permission := range admin.Permissions {
		if permission == service.PermissionDeleteContainer {
			t.Error("the manifest gives an administrator DELETE_CONTAINER")
		}
	}
}

// The languages this installation can index come from the database, in the same transaction as
// the profiles: both are answers about this installation rather than about the product, and a
// client's language picker is built from the list rather than from a constant (ADR-0034).
func TestTheManifestAnswersWhichLanguagesCanBeIndexed(t *testing.T) {
	uow := &unitOfWork{}

	capabilities, err := handler(profiles{list: systemDefaults()}, uow).
		Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if len(capabilities.TextLanguages) != 2 || capabilities.TextLanguages[0] != "de" {
		t.Errorf("the languages are %v, want what the database answered", capabilities.TextLanguages)
	}
	// One transaction, not two: the manifest is read before a client has signed in, and a second
	// round trip for it is one every cold start pays.
	if len(uow.scopes) != 1 {
		t.Errorf("%d transactions were opened, want one", len(uow.scopes))
	}
}

// An installation whose PostgreSQL can index nothing beyond exact words says so, and the failure
// to read the list at all is a failure of the manifest rather than a silent empty one: a client
// that saw no languages would offer none.
func TestAnUnreadableLanguageListFailsTheManifest(t *testing.T) {
	handler := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	handler.Languages = languages{err: errors.New("the catalogue is unreadable")}

	if _, err := handler.Execute(t.Context(), appshared.Anonymous("en", "UTC")); err == nil {
		t.Fatal("the manifest was answered without the languages it promises")
	}
}

// The two backup flags. What is configured rather than what is implemented: a client that
// offers "add an S3 target" on an installation with no encryption keyring is offering a form that
// will be refused at the end.
func TestTheManifestSaysWhetherABackupTargetCanBeConfigured(t *testing.T) {
	answer := func(cfg env.Config) Capabilities {
		t.Helper()
		handler := handler(profiles{list: systemDefaults()}, &unitOfWork{})
		handler.Config = cfg
		capabilities, err := handler.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
		if err != nil {
			t.Fatalf("execute failed: %v", err)
		}
		return capabilities
	}

	bare := answer(env.Config{Tenancy: env.TenancySingle})
	if bare.Features["backup_encryption"] {
		t.Error("an installation with no keyring says it can seal a credential")
	}
	if bare.Features["encryption"] {
		t.Error("an installation with no keyring says it can keep a webhook's secret")
	}
	// One tenant means its owner is the operator, so there is nobody the switch could protect.
	if !bare.Features["backup_targets"] {
		t.Error("a single-tenant installation says its tenant may not configure a target")
	}

	provider := answer(env.Config{
		Tenancy: env.TenancyMulti,
		Encryption: env.EncryptionConfig{
			Keys: []env.EncryptionKey{{ID: "k2026", Material: secret.New("material")}},
		},
	})
	if !provider.Features["backup_encryption"] {
		t.Error("an installation with a keyring says it cannot seal a credential")
	}
	if !provider.Features["encryption"] {
		t.Error("an installation with a keyring says it cannot keep a webhook's secret")
	}
	if provider.Features["backup_targets"] {
		t.Error("provider operation says a tenant may configure a target with the switch off")
	}

	provider.Features = answer(env.Config{
		Tenancy: env.TenancyMulti,
		Backup:  env.BackupConfig{TenantTargets: true},
	}).Features
	if !provider.Features["backup_targets"] {
		t.Error("the switch is on and the manifest says otherwise")
	}
}

// The settings form is data: the categories a person can be told about are the domain's closed
// set, published rather than compiled into a client, and the one channel this installation sends
// on is beside them.
func TestTheManifestAnswersTheNotificationCategoriesAndChannels(t *testing.T) {
	capabilities, err := handler(profiles{list: systemDefaults()}, &unitOfWork{}).
		Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if len(capabilities.NotificationCategories) != len(notification.Categories()) {
		t.Errorf("%d categories published, want the domain's %d", len(capabilities.NotificationCategories), len(notification.Categories()))
	}
	if !slices.Contains(capabilities.NotificationCategories, "INVITATION") {
		t.Error("INVITATION is missing: the form shows it even though no preference switches it off")
	}
	if len(capabilities.NotificationChannels) != 1 || capabilities.NotificationChannels[0] != "EMAIL" {
		t.Errorf("channels %v, want EMAIL alone", capabilities.NotificationChannels)
	}
}

// providerFake is a provider that calls nothing and reports whatever it was built with, which is
// the whole of what the manifest reads (core/port/ai: "it answers from configuration rather than
// by calling anybody").
type providerFake struct {
	capabilities aiprovider.ProviderCapabilities
}

func (p providerFake) Complete(context.Context, aiprovider.CompletionRequest) (aiprovider.CompletionResult, error) {
	return aiprovider.CompletionResult{}, aiprovider.ErrUnavailable
}

func (p providerFake) Embed(context.Context, []string) (aiprovider.EmbeddingResult, error) {
	return aiprovider.EmbeddingResult{}, aiprovider.ErrUnavailable
}

func (p providerFake) Capabilities() aiprovider.ProviderCapabilities { return p.capabilities }

// resolverFake stands in for infrastructure/ai.Resolver, and records whether it was asked at all -
// which is the assertion an anonymous caller needs.
type resolverFake struct {
	provider providerFake
	asked    int
}

func (r *resolverFake) For(context.Context, appshared.ActorContext) (aiprovider.Provider, error) {
	r.asked++
	return r.provider, nil
}

// store is the embedding store's presence, as the database answers it (ADR-0050).
type store struct{ present bool }

func (s store) Available(context.Context) (bool, error) { return s.present, nil }

// aiManifest is the handler with both AI seams wired, for a signed-in caller.
func aiManifest(present bool, capabilities aiprovider.ProviderCapabilities) (GetCapabilities, *resolverFake) {
	resolver := &resolverFake{provider: providerFake{capabilities: capabilities}}
	handler := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	handler.Semantic = store{present: present}
	handler.Providers = resolver
	return handler, resolver
}

func member() appshared.ActorContext {
	return appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant}
}

// The two names one provider carries, and they are the two names /meta/health degrades under
// (observability-reliability.md §7). A client reading either learns about one feature.
func TestTheManifestNamesTheTwoFeaturesOneProviderCarries(t *testing.T) {
	handler, resolver := aiManifest(true, aiprovider.ProviderCapabilities{
		Kind: "openai_compatible", Completion: true, Embedding: true,
		CompletionModel: "gpt-4o-mini", EmbeddingModel: "text-embedding-3-small",
		EmbeddingDimensions: 1536,
	})

	capabilities, err := handler.Execute(t.Context(), member())
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if !capabilities.Features["ai_suggestions"] {
		t.Error("a workspace with a completing provider is told it cannot ask for a suggestion")
	}
	if !capabilities.Features["semantic_search"] {
		t.Error("a workspace with a store and an embedding provider is told it cannot search by meaning")
	}
	if resolver.asked != 1 {
		t.Errorf("the resolver was asked %d times, want exactly one", resolver.asked)
	}
}

// The reference stack until somebody configures a provider: deploy/docker/compose.yaml runs
// pgvector, so the store is there and always empty. Publishing `semantic_search: true` would send
// a client to render a control that silently answers a lexical search to every query.
func TestAStoreWithNobodyToFillItIsNotSemanticSearch(t *testing.T) {
	handler, _ := aiManifest(true, aiprovider.ProviderCapabilities{})

	capabilities, err := handler.Execute(t.Context(), member())
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if capabilities.Features["semantic_search"] {
		t.Error("a database carrying pgvector with no provider to fill it claims semantic search")
	}
	if capabilities.Features["ai_suggestions"] {
		t.Error("a workspace with no provider claims it can ask for a suggestion")
	}
}

// And the other way round, which is an ordinary supported configuration: an endpoint serving a
// chat model that cannot embed (core/port/ai.ProviderCapabilities). One control, not two.
func TestAProviderThatCannotEmbedOffersSuggestionsAndNotMeaning(t *testing.T) {
	handler, _ := aiManifest(true, aiprovider.ProviderCapabilities{
		Kind: "ollama", Completion: true, CompletionModel: "llama3.1",
	})

	capabilities, err := handler.Execute(t.Context(), member())
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if !capabilities.Features["ai_suggestions"] {
		t.Error("a completing provider is not offered as one")
	}
	if capabilities.Features["semantic_search"] {
		t.Error("a provider that cannot embed is offered as one that can")
	}
}

// A provider that embeds against a database with no store is the ADR-0050 half, and it is still
// not the feature: there is nowhere to put the vectors.
func TestAnEmbeddingProviderWithoutAStoreIsNotSemanticSearch(t *testing.T) {
	handler, _ := aiManifest(false, aiprovider.ProviderCapabilities{
		Kind: "openai_compatible", Completion: true, Embedding: true,
		EmbeddingModel: "text-embedding-3-small", EmbeddingDimensions: 1536,
	})

	capabilities, err := handler.Execute(t.Context(), member())
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if capabilities.Features["semantic_search"] {
		t.Error("a provider that embeds into nothing claims semantic search")
	}
}

// An anonymous caller has no workspace, so there is no provider to ask about - and asking anyway
// would run the resolver's read outside any tenant, which is a question with no answer rather than
// a permissive one. Both false, and nobody asked.
func TestAnAnonymousCallerIsToldNeither(t *testing.T) {
	handler, resolver := aiManifest(true, aiprovider.ProviderCapabilities{
		Kind: "openai_compatible", Completion: true, Embedding: true,
	})

	capabilities, err := handler.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	if capabilities.Features["ai_suggestions"] || capabilities.Features["semantic_search"] {
		t.Errorf("an anonymous caller is offered AI: %+v", capabilities.Features)
	}
	if resolver.asked != 0 {
		t.Errorf("the resolver was asked %d times for a caller with no workspace", resolver.asked)
	}
}

// Both keys are answered whichever way they come out, because an absent key and a false one are
// different statements and a client acting on the difference would be right to.
func TestBothKeysArePresentEvenWhenTheAnswerIsNo(t *testing.T) {
	handler, _ := aiManifest(false, aiprovider.ProviderCapabilities{})

	capabilities, err := handler.Execute(t.Context(), member())
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}

	for _, key := range []string{"ai_suggestions", "semantic_search"} {
		if _, answered := capabilities.Features[key]; !answered {
			t.Errorf("the manifest does not mention %q at all", key)
		}
	}
}

// Whether names sort under the ICU root collation is the database's answer, read from it, and a
// build wired without the seam says false - names still sort then, in the database's own order,
// which is why the honest default is the safe one (i18n-l10n.md §5).
func TestTheManifestSaysWhichCollationNamesSortUnder(t *testing.T) {
	for _, tc := range []struct {
		name     string
		ordering repository.NaturalOrdering
		want     bool
	}{
		{"an ICU collation", store{present: true}, true},
		{"the database's own locale", store{present: false}, false},
		{"a build without the seam", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := handler(profiles{list: systemDefaults()}, &unitOfWork{})
			handler.Ordering = tc.ordering

			capabilities, err := handler.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
			if err != nil {
				t.Fatalf("execute failed: %v", err)
			}
			if got, present := capabilities.Features["natural_ordering"]; !present || got != tc.want {
				t.Errorf("natural_ordering = %v (present %v), want %v", got, present, tc.want)
			}
		})
	}
}

// The search's filter is a property of this version: every caller, signed in or not, reads it as
// true (ADR-0064 decision 6). A client that finds it absent is talking to an older server.
func TestTheManifestSaysTheSearchTakesAFilter(t *testing.T) {
	for _, tc := range []struct {
		name  string
		actor appshared.ActorContext
	}{
		{"a member", member()},
		{"an anonymous caller", appshared.Anonymous("en", "UTC")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			handler := handler(profiles{list: systemDefaults()}, &unitOfWork{})
			capabilities, err := handler.Execute(t.Context(), tc.actor)
			if err != nil {
				t.Fatalf("execute failed: %v", err)
			}
			if got, present := capabilities.Features["search_filter"]; !present || !got {
				t.Errorf("search_filter = %v (present %v), want true", got, present)
			}
			// That entries obey their collection's structure is proven by the refusals themselves
			// (test/integration/hidden_entries_test.go); this says the manifest promises it.
			if got, present := capabilities.Features["structure_enforced"]; !present || !got {
				t.Errorf("structure_enforced = %v (present %v), want true", got, present)
			}
			// A push applies a place moved offline (UC-WRK-38 check 8): a client queues one only
			// where this is true.
			if got, present := capabilities.Features["offline_moves"]; !present || !got {
				t.Errorf("offline_moves = %v (present %v), want true", got, present)
			}
			// A board's version is marked as kept before a restore (UC-CNV-06 check 3): a client
			// sends the mark only where this is true.
			if got, present := capabilities.Features["whiteboard_restore_marker"]; !present || !got {
				t.Errorf("whiteboard_restore_marker = %v (present %v), want true", got, present)
			}
		})
	}
}

// locales stands in for the renderer: the catalogues present, as rows.
type locales []i18n.LocaleInfo

func (l locales) SupportedLocales() []i18n.LocaleInfo { return l }

// The locales are the catalogues present, in the renderer's order, and a build wired without
// the seam answers the source language alone - what every installation before 0.8.0 was.
func TestTheManifestListsTheCataloguesPresent(t *testing.T) {
	handler := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	handler.Locales = locales{
		{Tag: "en", Direction: "ltr", WeekStart: "SUNDAY", DecimalSeparator: "."},
		{Tag: "ar", Direction: "rtl", WeekStart: "SATURDAY", DecimalSeparator: "."},
		{Tag: "de", Direction: "ltr", WeekStart: "MONDAY", DecimalSeparator: ","},
	}

	capabilities, err := handler.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if len(capabilities.SupportedLocales) != 3 || capabilities.SupportedLocales[1].Direction != "rtl" {
		t.Errorf("supported locales = %+v", capabilities.SupportedLocales)
	}

	handler.Locales = nil
	capabilities, err = handler.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatalf("execute failed: %v", err)
	}
	if len(capabilities.SupportedLocales) != 1 || capabilities.SupportedLocales[0].Tag != "en" {
		t.Errorf("without the seam the manifest answers %+v, want the source language alone", capabilities.SupportedLocales)
	}
}

// A model this process knows the index cannot hold is a search that is lexical for as long as it
// stays configured (ADR-0054), and the manifest says so rather than offering a control for
// what the product cannot do. A width not yet known is not "does not fit".
func TestAModelKnownToBeTooWideOffersNoMeaning(t *testing.T) {
	for _, c := range []struct {
		name  string
		width int
		want  bool
	}{
		{"a width nobody has learned yet", 0, true},
		{"a width that fits", workrepo.EmbeddingWidth, true},
		{"a width the index cannot hold", workrepo.EmbeddingWidth + 1, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			handler, _ := aiManifest(true, aiprovider.ProviderCapabilities{
				Kind: "ollama", Embedding: true, EmbeddingModel: "an-embedding-model",
				EmbeddingDimensions: c.width,
			})
			capabilities, err := handler.Execute(t.Context(), member())
			if err != nil {
				t.Fatalf("execute failed: %v", err)
			}
			if capabilities.Features["semantic_search"] != c.want {
				t.Errorf("semantic_search = %v, want %v", capabilities.Features["semantic_search"], c.want)
			}
		})
	}
}

// setupState answers whether the installation is still empty, and counts the reads.
type setupState struct {
	unset bool
	reads int
}

func (s *setupState) Unset(context.Context) (bool, error) {
	s.reads++
	return s.unset, nil
}

// `setup_open` is the full condition of the first start's setup (P-05): true for an anonymous
// caller while nothing exists, false once something does, and false without a read for anybody
// signed in - a credential means a workspace exists.
func TestTheSetupIsOpenOnlyOnAnEmptyInstallation(t *testing.T) {
	cases := []struct {
		name  string
		actor appshared.ActorContext
		unset bool
		want  bool
		reads int
	}{
		{name: "empty, anonymous", actor: appshared.Anonymous("en", "UTC"), unset: true, want: true, reads: 1},
		{name: "set up, anonymous", actor: appshared.Anonymous("en", "UTC"), unset: false, want: false, reads: 1},
		{
			name:  "signed in",
			actor: appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenant},
			unset: true, want: false, reads: 0,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := &setupState{unset: tc.unset}
			h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
			h.Setup = state
			capabilities, err := h.Execute(t.Context(), tc.actor)
			if err != nil {
				t.Fatalf("execute failed: %v", err)
			}
			if capabilities.Features["setup_open"] != tc.want || state.reads != tc.reads {
				t.Errorf("setup_open = %v after %d reads, want %v after %d",
					capabilities.Features["setup_open"], state.reads, tc.want, tc.reads)
			}
		})
	}
}

// workspaceFake answers what the caller holds on the workspace, and counts how often it was asked.
type workspaceFake struct {
	held  []service.Permission
	err   error
	asked *int
}

func (w workspaceFake) HeldOnWorkspace(context.Context, appshared.ActorContext) ([]service.Permission, error) {
	*w.asked++
	return w.held, w.err
}

// A signed-in caller is told what they hold on the workspace - the answer a client draws the
// administration and the jumble from rather than probing routes that refuse (P-05).
func TestTheManifestAnswersWhatTheCallerHoldsOnTheWorkspace(t *testing.T) {
	asked := 0
	h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	h.Workspace = workspaceFake{held: []service.Permission{service.PermissionRead, service.PermissionWriteItems}, asked: &asked}

	capabilities, err := h.Execute(t.Context(), member())
	if err != nil {
		t.Fatal(err)
	}
	want := []service.Permission{service.PermissionRead, service.PermissionWriteItems}
	if !slices.Equal(capabilities.WorkspacePermissions, want) || asked != 1 {
		t.Errorf("workspace permissions %v (asked %d), want %v", capabilities.WorkspacePermissions, asked, want)
	}
}

// Anonymous, nobody holds anything and the authoriser is not asked: nil, which the contract
// answers as absent rather than as "nothing held".
func TestAnAnonymousCallerIsToldNothingAboutTheWorkspace(t *testing.T) {
	asked := 0
	h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	h.Workspace = workspaceFake{held: []service.Permission{service.PermissionRead}, asked: &asked}

	capabilities, err := h.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatal(err)
	}
	if capabilities.WorkspacePermissions != nil || asked != 0 {
		t.Errorf("anonymous: %v, asked %d times", capabilities.WorkspacePermissions, asked)
	}
}

// A question that could not be answered fails the manifest rather than reading as nothing held.
func TestAnUnreadableWorkspaceAnswerFailsTheManifest(t *testing.T) {
	asked := 0
	h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
	h.Workspace = workspaceFake{err: shared.ErrUnavailable.WithDetail("postgres.query_failed"), asked: &asked}

	if _, err := h.Execute(t.Context(), member()); !errors.Is(err, shared.ErrUnavailable) {
		t.Errorf("error %v, want unavailable", err)
	}
}

// ownHubsFake answers whether the caller may own a private hub, as the authoriser does: a person
// holding a role, never a service account.
type ownHubsFake struct{ holds bool }

func (o ownHubsFake) MayOwnPrivateHub(_ context.Context, actor appshared.ActorContext) (bool, error) {
	return o.holds && actor.Kind == appshared.ActorUser, nil
}

type privateHubsFake struct{ allowed bool }

func (p privateHubsFake) PrivateHubsAllowed(context.Context, shared.ID) (bool, error) {
	return p.allowed, nil
}

type peopleFake struct{ count int }

func (p peopleFake) CountPeople(context.Context) (int, error) { return p.count, nil }

// A hub of one's own is offered exactly where creating one without STRUCTURE would succeed and the
// workspace has somebody to keep it from - one row per reason it is not (P-05).
func TestTheManifestSaysWhetherAPrivateHubOfOnesOwnIsOffered(t *testing.T) {
	serviceAccount := appshared.ActorContext{Kind: appshared.ActorServiceAccount, TenantID: tenant}
	cases := []struct {
		name    string
		actor   appshared.ActorContext
		holds   bool
		allowed bool
		people  int
		wired   bool
		want    *bool
	}{
		{name: "a person holding a role, allowed, several people", actor: member(), holds: true, allowed: true, people: 2, wired: true, want: ptr(true)},
		{name: "a person holding nothing", actor: member(), holds: false, allowed: true, people: 2, wired: true, want: ptr(false)},
		{name: "a service-account token", actor: serviceAccount, holds: true, allowed: true, people: 2, wired: true, want: ptr(false)},
		{name: "private hubs switched off", actor: member(), holds: true, allowed: false, people: 2, wired: true, want: ptr(false)},
		{name: "a workspace of one", actor: member(), holds: true, allowed: true, people: 1, wired: true, want: ptr(false)},
		{name: "a build wired without the answer", actor: member(), holds: true, allowed: true, people: 2, wired: false, want: ptr(false)},
		{name: "anonymous", actor: appshared.Anonymous("en", "UTC"), holds: true, allowed: true, people: 2, wired: true, want: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
			if tc.wired {
				h.OwnHubs = ownHubsFake{holds: tc.holds}
				h.PrivateHubs = privateHubsFake{allowed: tc.allowed}
				h.People = peopleFake{count: tc.people}
			}
			capabilities, err := h.Execute(t.Context(), tc.actor)
			if err != nil {
				t.Fatal(err)
			}
			got := capabilities.PrivateHubOffered
			if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
				t.Errorf("private_hub_offered = %v, want %v", deref(got), deref(tc.want))
			}
		})
	}
}

func ptr(b bool) *bool { return &b }

func deref(b *bool) any {
	if b == nil {
		return "absent"
	}
	return *b
}

// A client asks a multi-mode installation's manifest whether creating a workspace asks for a host
// or a short name (ADR-0095 §6): the subdomain unless the operator assigns hosts.
func TestTheManifestSaysHowAWorkspaceGetsItsHost(t *testing.T) {
	for configured, want := range map[env.WorkspaceHosts]string{
		"": "subdomain", env.HostsSubdomain: "subdomain", env.HostsAssigned: "assigned",
	} {
		h := handler(profiles{list: systemDefaults()}, &unitOfWork{})
		h.Config.Tenancy, h.Config.WorkspaceHosts = env.TenancyMulti, configured
		capabilities, err := h.Execute(t.Context(), appshared.Anonymous("en", "UTC"))
		if err != nil {
			t.Fatalf("execute failed: %v", err)
		}
		if capabilities.WorkspaceHosts != want {
			t.Errorf("configured %q, the manifest says %q, want %q", configured, capabilities.WorkspaceHosts, want)
		}
	}
}

// UC-CNV-01 check 24: the manifest names a whiteboard's three limits, so that a board says how
// full it is before a save is refused.
func TestTheCapabilitiesNameTheBoardsLimits(t *testing.T) {
	capabilities, err := handler(profiles{list: systemDefaults()}, &unitOfWork{}).
		Execute(t.Context(), appshared.Anonymous("en", "UTC"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int64{
		"max_board_elements": 5000, "max_board_scene_bytes": 4194304, "max_board_files": 500,
	} {
		if got := capabilities.Limits[name]; got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
}
