// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package admin holds the control plane's use cases: the lifecycle of a tenant, as
// multi-tenancy.md §5 draws it.
//
// Authorisation here is the scope alone, checked in this layer (rule 2): the role matrix is a
// tenant's internal order, and the operator acting on the control plane is deliberately not a
// member of the tenants they administer. `admin:tenants` is carried only by a personal access
// token minted for exactly this - never by a session (identity.md §15.4, catalogue.SessionScopes).
package admin

import (
	"context"
	"encoding/base32"
	"errors"
	"strings"
	"time"

	adminrepo "github.com/Jersyfi/hubtask/core/application/repository/admin"
	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	knowledgeservice "github.com/Jersyfi/hubtask/core/application/service/knowledge"
	"github.com/Jersyfi/hubtask/core/application/service/platform"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	domain "github.com/Jersyfi/hubtask/core/domain/model/identity"
	knowledge "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	work "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/queue"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
	"github.com/Jersyfi/hubtask/core/shared/secret"
)

const (
	ProvisionTenantName = "ProvisionTenant"
	tenantTarget        = "tenant"
	adminTenantsScope   = "admin:tenants"
	// provisioningScope is the purchase platform's subset of adminTenantsScope (api-guidelines.md
	// §7, UC-INS-06 check 6): the verbs that declare it as their AlsoScope admit it, nothing else.
	provisioningScope = "admin:provisioning"

	// TenantProvisionedAction is the audit code, written into the new tenant's own trail: its
	// members are entitled to see how their workspace began (audit.md §6).
	TenantProvisionedAction audit.Action = "tenant.provisioned"

	// The instance journal's action vocabulary. Strings rather than audit.Actions: the journal
	// is not the trail, and its reader is the operator at the database.
	journalProvisioned = "tenant.provisioned"
)

// RedemptionTokens is the one-method slice provisioning needs of the sign-in accounts: storing
// the owner's way in.
type RedemptionTokens interface {
	SetRedemptionToken(
		ctx context.Context, accountID shared.ID, presented domain.Token,
		expiresAt, now time.Time,
	) (bool, error)
}

// The remaining collaborators, each as the one-method slice provisioning actually uses - a seeded
// row is inserted and never read back, and a fake of one method is a test that stays about
// provisioning.
type (
	AccountSeeder interface {
		Insert(ctx context.Context, account domain.Account) error
	}
	MembershipSeeder interface {
		Grant(ctx context.Context, grant domain.Grant) (held domain.Grant, created bool, err error)
	}
	ContainerSeeder interface {
		Insert(ctx context.Context, container work.Container) (work.Container, error)
	}
	BucketSeeder interface {
		Insert(ctx context.Context, bucket work.Bucket) error
	}
	LabelSeeder interface {
		Insert(ctx context.Context, label work.Label) error
	}
	// NoteSeeder is the page store's write of a note and of its first version.
	NoteSeeder interface {
		Insert(ctx context.Context, page knowledge.Page) error
		InsertVersion(ctx context.Context, version knowledge.Version) error
	}
	// StructureInForce is the resolver every reader of a structure uses (the work service's
	// StructureResolver), asked inside the provisioning transaction.
	StructureInForce interface {
		InForce(ctx context.Context, container work.Container) (work.EffectiveStructure, error)
	}
)

// ProvisionTenantCommand is the input, typed.
type ProvisionTenantCommand struct {
	// Slug is the short name. Required with subdomains; with assigned hosts it may be empty and is
	// then made from the host.
	Slug string
	// Host is the host the workspace answers at, asked only where the installation assigns hosts
	// (ADR-0095 §6).
	Host            string
	DisplayName     string
	DefaultLocale   string
	DefaultTimeZone string
	OwnerEmail      string
	// OwnerDisplayName may be empty; the address stands in until the person introduces
	// themselves.
	OwnerDisplayName string
	// Plan is the short name of the plan the workspace starts on, empty for none
	// (multi-tenancy.md §4.2).
	Plan string
	// ExternalReference is a purchase platform's own reference for the workspace, empty for none
	// (multi-tenancy.md §4.3).
	ExternalReference string
}

// ProvisionedTenant is what the one answer carries - including the owner's redemption token,
// shown for the only time (T-18's "shown once").
type ProvisionedTenant struct {
	Tenant domain.Tenant
	// Host is the workspace's main address, as its row was written; empty where none was.
	Host string
	// Plan is the plan the workspace started on, and Version the row's version once it is there.
	Plan              string
	ExternalReference string
	Version           int
	OwnerAccountID    shared.ID
	// OwnerDelivery is how the owner's way in travels: MAIL, the invitation queued, or LINK, the
	// redemption token in this answer (UC-INS-07 check 3). Never both - see MailsOwner.
	OwnerDelivery       string
	OwnerRedemption     secret.Secret
	DefaultHubID        shared.ID
	ExampleCollectionID shared.ID
}

// ProvisionTenant creates a workspace with its defaults, exactly the §5 table: the tenant row,
// the owner as an invited account with a redemption token, the OWNER membership, a default hub,
// an example collection with the standard labels, and its board's columns where the board is the
// view it opens on - one transaction, so a workspace either
// exists whole or not at all. Idempotent under `Idempotency-Key` through the middleware every
// POST already has.
type ProvisionTenant struct {
	Tenants adminrepo.Tenants
	// Plans holds the plan a workspace starts on. Nil provisions on none, as an installation
	// without plans does.
	Plans    adminrepo.Plans
	Journal  adminrepo.Journal
	Accounts AccountSeeder
	// Domains brings the owner's address to its stored form.
	Domains text.DomainEncoder
	// Text brings the seeded names to normal form C: they are rendered from the catalogue in the
	// workspace's language, and a translator's file is as free to carry combining marks as a
	// keyboard is (i18n-l10n.md §5).
	Text       text.Normalizer
	Redemption RedemptionTokens
	Grants     MembershipSeeder
	Containers ContainerSeeder
	Buckets    BucketSeeder
	Labels     LabelSeeder
	// Notes writes the seeded hub's one note (UC-WRK-50 check 1). Nil is a build without the page
	// store, which only a test makes: the hub then starts without a note.
	Notes NoteSeeder
	// Structure answers the structure in force for the example collection, whose columns follow
	// the rule every new collection's do (work.StartingColumns, UC-WRK-31 check 1). Nil is a build
	// without the resolver, which only a test makes: the collection then starts without columns,
	// as under the default structure.
	Structure StructureInForce
	Events    outbox.Events
	Changes   changelog.ChangeLog
	Audit     audit.Sink
	// Platform tells a purchase platform the workspace exists (UC-INS-14).
	Platform platform.Recorder
	// Renderer names the seeded structure in the workspace's own locale: the names are content
	// once created, so they are written in the language the workspace declared, not in a code
	// (i18n-l10n.md §2, rule 8 - the backend renders here because creation is the boundary).
	Renderer   i18n.Renderer
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	HLC        clock.HLCSource
	Entropy    clock.Entropy
	// Tenancy is the installation's mode. Provisioning a second workspace only exists in multi
	// mode: single mode's whole contract is "exactly one tenant, no selection" (§1).
	Tenancy env.TenancyMode
	// WorkspaceHosts is where a workspace of a multi-mode installation answers: beneath the
	// installation's host under its short name, or at the host the operator names (ADR-0095 §6).
	WorkspaceHosts env.WorkspaceHosts
	// Hosts records the one host the new workspace answers at. Optional: a build wired
	// without it provisions without a host - nothing resolves through the table, so a missing row
	// costs nothing.
	Hosts identityrepo.TenantHosts
	// Jobs seeds the new workspace's retention sweep in the provisioning transaction
	// (data-retention.md §5): nothing may enumerate tenants (multi-tenancy.md §2.1), so the write
	// that creates the workspace asks for it. Nil is a build without a queue, which only a test makes.
	Jobs JobQueue
	// RetentionInterval is the sweep's own cadence, the first run one interval out.
	RetentionInterval time.Duration
	// InstallationHost is this installation's own host, from which the canonical one is derived: the
	// slug in front of it in multi mode, and the host itself in single mode. From the configured
	// base URL at composition, never from a request - a host a caller chooses is a host a caller
	// could claim.
	InstallationHost string
	// Instance is the installation's level, whose language and zone a workspace provisioned without
	// its own starts with. Nil is a build without the level: `en` and `UTC`.
	Instance identityrepo.InstanceSettings
	// MailsOwner is whether this installation sends mail (`features.mail`): then the owner's
	// invitation is queued as mail and no token is answered. Never both, because the mail mints a
	// token of its own at delivery and the newest voids the one answered here.
	MailsOwner bool
}

// Owner deliveries, as the answer and the journal name them (the identity service's words).
const (
	ownerDeliveryMail = "MAIL"
	ownerDeliveryLink = "LINK"
)

// Execute provisions the workspace and answers the owner's way in.
func (h ProvisionTenant) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd ProvisionTenantCommand,
) (ProvisionedTenant, error) {
	if err := actor.RequireAnyScope(platformScopes...); err != nil {
		return ProvisionedTenant{}, err
	}
	if h.Tenancy != env.TenancyMulti {
		return ProvisionedTenant{}, shared.ErrForbidden.WithDetail("admin.multi_mode_required")
	}
	if cmd.ExternalReference != "" {
		if err := domain.ValidTenantReference(cmd.ExternalReference); err != nil {
			return ProvisionedTenant{}, err
		}
	}

	host, slug, err := domain.AddressAtCreation(
		h.WorkspaceHosts == env.HostsAssigned, cmd.Host, cmd.Slug, h.InstallationHost, h.Domains)
	if err != nil {
		return ProvisionedTenant{}, err
	}

	level, err := installationLevel(ctx, h.UnitOfWork, h.Instance)
	if err != nil {
		return ProvisionedTenant{}, err
	}
	locale, zone := domain.StartingLocalisation(level.Localisation, cmd.DefaultLocale, cmd.DefaultTimeZone)

	now := h.Clock.Now()
	tenant, err := domain.NewTenant(domain.NewTenantInput{
		ID: h.IDs.NewID(), Slug: slug, DisplayName: cmd.DisplayName,
		DefaultLocale: locale, DefaultTimeZone: zone, Now: now,
		Text: h.Text,
	})
	if err != nil {
		return ProvisionedTenant{}, err
	}
	// Only a new name is asked: a workspace already carrying one reserved later keeps it.
	if err := domain.RefuseReservedShortName(tenant.Slug, level.ReservedShortNames); err != nil {
		return ProvisionedTenant{}, err
	}

	ownerName := cmd.OwnerDisplayName
	if ownerName == "" {
		ownerName = cmd.OwnerEmail
	}
	owner, err := domain.Invite(h.IDs.NewID(), tenant.ID, cmd.OwnerEmail, ownerName, h.Domains, h.Text)
	if err != nil {
		return ProvisionedTenant{}, err
	}

	// The mail needs the queue; a build without one hands the token over.
	mails := h.MailsOwner && h.Jobs != nil
	result := ProvisionedTenant{Tenant: tenant, OwnerAccountID: owner.ID, OwnerDelivery: ownerDeliveryMail}
	var redemption domain.Token
	if !mails {
		material, err := h.Entropy.Bytes(domain.TokenSecretBytes)
		if err != nil {
			return ProvisionedTenant{}, shared.ErrInternal.
				WithDetail("auth.session_unmintable").WithCause(err)
		}
		if redemption, err = domain.NewRedemptionToken(tenant.ID, material); err != nil {
			return ProvisionedTenant{}, err
		}
		result.OwnerDelivery, result.OwnerRedemption = ownerDeliveryLink, secret.New(redemption.Secret())
	}

	// The new tenant's own scope: the first write it ever sees is already bounded to it, and
	// the tenant_self policy's WITH CHECK is what lets the row land (migration 0067).
	scope := persistence.Scope{TenantID: tenant.ID, ActorID: actor.AccountID}
	err = h.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		// The plan first: an unknown one is refused before anything is written, and the one named
		// is held against a removal until the workspace is on it.
		var planID shared.ID
		if cmd.Plan != "" {
			if h.Plans == nil {
				return unknownPlan(cmd.Plan)
			}
			held, err := h.Plans.Hold(ctx, cmd.Plan)
			if errors.Is(err, shared.ErrNotFound) {
				return unknownPlan(cmd.Plan)
			}
			if err != nil {
				return err
			}
			planID = held
		}

		hubID, collectionID, err := h.SeedWorkspace(ctx, actor, tenant, owner, host, now)
		if err != nil {
			return err
		}
		result.DefaultHubID = hubID
		result.ExampleCollectionID = collectionID
		result.Version = 1
		// The row was written in this transaction at its first version, so nothing can have moved
		// it: a refused guard here is a defect, never a race. A reference another workspace holds is
		// the index's refusal, and rolls the whole workspace back.
		if cmd.ExternalReference != "" {
			written, err := h.Tenants.SetReference(ctx, cmd.ExternalReference, result.Version, now)
			if err != nil {
				return err
			}
			if !written {
				return shared.ErrInternal.WithDetail("admin.provisioning_incomplete")
			}
			result.ExternalReference, result.Version = cmd.ExternalReference, result.Version+1
		}
		if !planID.IsZero() {
			written, err := h.Tenants.SetPlan(ctx, planID, result.Version, now)
			if err != nil {
				return err
			}
			if !written {
				return shared.ErrInternal.WithDetail("admin.provisioning_incomplete")
			}
			result.Plan, result.Version = cmd.Plan, result.Version+1
		}

		if mails {
			// No inviter: the control plane is no person of the new workspace.
			if _, err := h.Jobs.Enqueue(ctx, queue.Request{
				Kind: queue.KindInvitationEmail, TenantID: tenant.ID, DedupeKey: owner.ID.String(),
				Payload: map[string]any{"account_id": owner.ID.String()},
			}); err != nil {
				return err
			}
		} else if _, err := h.Redemption.SetRedemptionToken(
			ctx, owner.ID, redemption, now.Add(domain.RedemptionLifetime).UTC(), now,
		); err != nil {
			return err
		}
		if err := h.Journal.Record(ctx, adminrepo.InstanceEvent{
			ID: h.IDs.NewID(), OccurredAt: now, Action: journalProvisioned,
			TenantID: tenant.ID, TenantSlug: tenant.Slug, ActorLabel: actor.AccountName,
			Details: map[string]any{
				"owner_account_id": owner.ID.String(),
				"default_hub_id":   hubID.String(),
				"plan":             cmd.Plan,
				"owner_delivery":   result.OwnerDelivery,
			},
		}); err != nil {
			return err
		}
		return h.Platform.Record(ctx, event.WorkspaceCreated, event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, nil)
	})
	if err != nil {
		return ProvisionedTenant{}, err
	}
	result.Host = host
	if host == "" && h.Hosts != nil {
		result.Host = domain.CanonicalHostOf(tenant.Slug, h.InstallationHost, true)
	}
	return result, nil
}

// SeedWorkspace writes a new workspace as multi-tenancy.md §5 draws it, inside the caller's
// transaction, which must run in the new tenant's own scope: the tenant row, the owner account as
// given, the OWNER membership, the canonical host, the default hub and the example collection with
// its labels and starting columns, the provisioning in the new trail and the first retention sweep.
// It answers the default hub and the example collection.
//
// Provisioning and the first start's setup both call it, so a workspace is the same however it
// began; what differs - the owner's way in and the journal's entry - stays with each caller.
func (h ProvisionTenant) SeedWorkspace(
	ctx context.Context, actor appshared.ActorContext, tenant domain.Tenant, owner domain.Account,
	host string, now time.Time,
) (shared.ID, shared.ID, error) {
	if err := h.Tenants.Insert(ctx, adminrepo.TenantRecord{
		ID: tenant.ID, Slug: tenant.Slug, DisplayName: tenant.DisplayName,
		Status: tenant.Status, DefaultLocale: tenant.DefaultLocale,
		DefaultTimeZone: tenant.DefaultTimeZone, CreatedAt: tenant.CreatedAt,
	}); err != nil {
		return "", "", err
	}
	if err := h.Accounts.Insert(ctx, owner); err != nil {
		return "", "", err
	}

	grant, err := domain.NewGrant(
		h.IDs.NewID(), tenant.ID, owner.ID, shared.ID(""), domain.TenantScope(), domain.RoleOwner)
	if err != nil {
		return "", "", err
	}
	// The workspace was made in this transaction, so the owner's grant is always new.
	if _, _, err := h.Grants.Grant(ctx, grant); err != nil {
		return "", "", err
	}

	if err := h.seedHost(ctx, tenant, host, now); err != nil {
		return "", "", err
	}

	hubID, collectionID, err := h.seedStructure(ctx, tenant, owner, actor, now)
	if err != nil {
		return "", "", err
	}

	if err := h.recordAudit(ctx, tenant, owner, actor, now); err != nil {
		return "", "", err
	}
	if h.Jobs != nil {
		if _, err := h.Jobs.Enqueue(ctx, queue.RetentionSweep(tenant.ID, now.Add(h.RetentionInterval))); err != nil {
			return "", "", err
		}
	}
	return hubID, collectionID, nil
}

// seedStructure writes the §5 defaults: a hub, a collection inside it, four labels and the
// columns the collection's board starts with where the structure in force opens it on the board -
// none under the default structure, which opens the list - each with the event and the change
// entry any creation owes, so a synchronising
// client's first pull sees the same workspace the API answers (offline-sync.md §3.1).
func (h ProvisionTenant) seedStructure(
	ctx context.Context, tenant domain.Tenant, owner domain.Account,
	actor appshared.ActorContext, now time.Time,
) (shared.ID, shared.ID, error) {
	eventActor := event.Actor{Kind: actor.Kind, ID: actor.AccountID}
	name := func(code string) string {
		return h.Renderer.Render(tenant.DefaultLocale, code, nil)
	}

	hub, err := h.seedContainer(ctx, work.NewContainerInput{
		ID: h.IDs.NewID(), TenantID: tenant.ID, Type: work.ContainerHub,
		Name: name(seedHubName), OrderKey: firstOrderKey(), Text: h.Text,
		CreatedBy: owner.ID, Now: now,
	}, eventActor, now)
	if err != nil {
		return "", "", err
	}

	collection, err := h.seedContainer(ctx, work.NewContainerInput{
		ID: h.IDs.NewID(), TenantID: tenant.ID, Type: work.ContainerCollection,
		ParentID: hub.ID, Name: name(seedCollectionName), OrderKey: firstOrderKey(), Text: h.Text,
		CreatedBy: owner.ID, Now: now,
	}, eventActor, now)
	if err != nil {
		return "", "", err
	}

	var columns []work.StartingColumn
	if h.Structure != nil {
		inForce, err := h.Structure.InForce(ctx, collection)
		if err != nil {
			return "", "", err
		}
		columns = work.StartingColumns(inForce.Values)
	}
	orderKey := ""
	for _, column := range columns {
		next, err := service.OrderKeyAfter(orderKey)
		if err != nil {
			return "", "", err
		}
		orderKey = next
		if err := h.seedBucket(ctx, work.NewBucketInput{
			ID: h.IDs.NewID(), TenantID: tenant.ID, CollectionID: collection.ID,
			Name: name(column.NameCode), OrderKey: orderKey, Text: h.Text,
			WipLimit: &column.WipLimit, IsDoneBucket: column.IsDoneBucket, ColorToken: column.ColorToken,
		}, eventActor, now); err != nil {
			return "", "", err
		}
	}

	for _, label := range []struct{ code, color string }{
		{"seed.label.important", "red"},
		{"seed.label.waiting", "amber"},
		{"seed.label.quick_win", "green"},
		{"seed.label.idea", "violet"},
	} {
		if err := h.seedLabel(ctx, work.NewLabelInput{
			ID: h.IDs.NewID(), TenantID: tenant.ID, CollectionID: collection.ID,
			Name: name(label.code), ColorToken: label.color, Text: h.Text,
		}, eventActor, now); err != nil {
			return "", "", err
		}
	}

	if err := h.seedNote(ctx, tenant, owner, actor, hub.ID, name, now); err != nil {
		return "", "", err
	}
	return hub.ID, collection.ID, nil
}

// The seeded note's codes. Rendered once, in the workspace's language: the owner's redemption
// renames the structure (LocaliseSeed), not a note, whose words are its writer's from then on.
const (
	seedNoteTitle = "app.notes.seed_title"
	seedNoteBody  = "app.notes.seed_body"
)

// seedNote writes the hub's one note as a written note stands: its first version, its change
// entry for the hub's devices and its trail entry, the words as fingerprints (rule 10).
func (h ProvisionTenant) seedNote(
	ctx context.Context, tenant domain.Tenant, owner domain.Account, actor appshared.ActorContext,
	hubID shared.ID, name func(string) string, now time.Time,
) error {
	if h.Notes == nil {
		return nil
	}
	note, err := knowledge.NewPage(knowledge.NewPageInput{
		ID: h.IDs.NewID(), TenantID: tenant.ID, HubID: hubID,
		Title: name(seedNoteTitle), Body: name(seedNoteBody), OrderKey: firstOrderKey(),
		CreatedBy: owner.ID, Now: now, Text: h.Text,
	})
	if err != nil {
		return err
	}
	if err := h.Notes.Insert(ctx, note); err != nil {
		return err
	}
	version, _ := knowledge.Snapshot(nil, note, owner.ID, now)
	if err := h.Notes.InsertVersion(ctx, version); err != nil {
		return err
	}
	if err := h.Changes.Record(ctx, changelog.Change{
		TenantID: tenant.ID, Entity: knowledge.DocumentKind, EntityID: note.ID,
		Op: changelog.Upsert, ContainerID: hubID, ActorID: owner.ID,
		HLC: h.HLC.Next(), Payload: knowledgeservice.PageOutput(note, true, now),
	}); err != nil {
		return err
	}
	return h.Audit.Append(ctx, audit.Entry{
		TenantID: tenant.ID, OccurredAt: now, Action: knowledgeservice.PageCreatedAction,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: knowledge.DocumentKind, TargetID: note.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{Field: knowledge.FieldTitle, Classification: audit.Sensitive, To: note.Title},
			audit.Change{Field: knowledge.FieldBody, Classification: audit.Sensitive, To: note.Body},
		),
	})
}

func (h ProvisionTenant) seedContainer(
	ctx context.Context, in work.NewContainerInput, actor event.Actor, now time.Time,
) (work.Container, error) {
	container, err := work.NewContainer(in)
	if err != nil {
		return work.Container{}, err
	}
	if container, err = h.Containers.Insert(ctx, container); err != nil {
		return work.Container{}, err
	}
	announcement, err := event.NewContainerCreated(h.IDs.NewID(), container, actor, now, event.Cause{})
	if err != nil {
		return work.Container{}, err
	}
	if err := h.Events.Append(ctx, announcement); err != nil {
		return work.Container{}, err
	}
	visibility := container.ParentID
	if visibility.IsZero() {
		visibility = container.ID
	}
	return container, h.Changes.Record(ctx, changelog.Change{
		TenantID: container.TenantID, Entity: "container", EntityID: container.ID,
		Op: changelog.Upsert, ContainerID: visibility, ActorID: in.CreatedBy,
		HLC: h.HLC.Next(), Payload: announcement.Payload,
	})
}

func (h ProvisionTenant) seedBucket(
	ctx context.Context, in work.NewBucketInput, actor event.Actor, now time.Time,
) error {
	bucket, err := work.NewBucket(in)
	if err != nil {
		return err
	}
	if err := h.Buckets.Insert(ctx, bucket); err != nil {
		return err
	}
	announcement, err := event.NewBucketCreated(h.IDs.NewID(), bucket, actor, now, event.Cause{})
	if err != nil {
		return err
	}
	if err := h.Events.Append(ctx, announcement); err != nil {
		return err
	}
	return h.Changes.Record(ctx, changelog.Change{
		TenantID: bucket.TenantID, Entity: "bucket", EntityID: bucket.ID,
		Op: changelog.Upsert, ContainerID: bucket.CollectionID, ActorID: actor.ID,
		HLC: h.HLC.Next(), Payload: announcement.Payload,
	})
}

func (h ProvisionTenant) seedLabel(
	ctx context.Context, in work.NewLabelInput, actor event.Actor, now time.Time,
) error {
	label, err := work.NewLabel(in)
	if err != nil {
		return err
	}
	if err := h.Labels.Insert(ctx, label); err != nil {
		return err
	}
	announcement, err := event.NewLabelCreated(h.IDs.NewID(), label, actor, now, event.Cause{})
	if err != nil {
		return err
	}
	if err := h.Events.Append(ctx, announcement); err != nil {
		return err
	}
	return h.Changes.Record(ctx, changelog.Change{
		TenantID: label.TenantID, Entity: "label", EntityID: label.ID,
		Op: changelog.Upsert, ContainerID: label.CollectionID, ActorID: actor.ID,
		HLC: h.HLC.Next(), Payload: announcement.Payload,
	})
}

// recordAudit writes the provisioning into the new tenant's own trail: its members are entitled
// to see how their workspace began, and by whom (audit.md §6).
func (h ProvisionTenant) recordAudit(
	ctx context.Context, tenant domain.Tenant, owner domain.Account,
	actor appshared.ActorContext, now time.Time,
) error {
	return h.Audit.Append(ctx, audit.Entry{
		TenantID: tenant.ID, OccurredAt: now, Action: TenantProvisionedAction,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: tenantTarget, TargetID: tenant.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{Field: "slug", Classification: audit.Open, To: tenant.Slug},
			audit.Change{Field: "display_name", Classification: audit.Sensitive, To: tenant.DisplayName},
			audit.Change{Field: "owner_account_id", Classification: audit.Open, To: owner.ID.String()},
		),
	})
}

func firstOrderKey() string {
	key, err := service.OrderKeyAfter("")
	if err != nil {
		// OrderKeyAfter("") cannot fail; the signature says error because later keys can.
		return "m"
	}
	return key
}

// Descriptor is the catalogue entry (usecase.Descriptor's contract).
func (h ProvisionTenant) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name: ProvisionTenantName,
		Summary: "Creates a workspace with its defaults: the tenant, an invited owner whose " +
			"invitation is mailed where this installation sends mail and whose redemption token " +
			"is answered once where it does not, a default hub, an example collection with the " +
			"standard labels, and the starting columns only where the structure in force opens " +
			"the collection on its board. Multi mode only, and idempotent under an Idempotency-Key.",
		SideEffects: "Writes the tenant and its seeded structure, queues the owner's invitation " +
			"mail where this installation sends mail, announces the structure's events, records the provisioning in the new tenant's audit trail and in the " +
			"instance journal.",
		TokenScope: adminTenantsScope,
		AlsoScope:  provisioningScope,
		Input: []usecase.Field{
			{
				Name: "slug", Kind: usecase.KindString,
				Description: "The workspace's short name: 3-40 characters of lower-case letters, " +
					"digits and hyphens, unique across the installation. With subdomains it is " +
					"required and the subdomain the workspace answers on; with assigned hosts it " +
					"is made from the host when omitted.",
			},
			{
				Name: "host", Kind: usecase.KindString,
				Description: "The full host name the workspace answers at, required where the " +
					"installation assigns hosts and refused where it does not. No DNS is checked.",
			},
			{Name: "display_name", Kind: usecase.KindString, Required: true},
			{
				Name: "default_locale", Kind: usecase.KindString,
				Description: "BCP 47; the installation's default when omitted.",
			},
			{
				Name: "default_time_zone", Kind: usecase.KindString,
				Description: "An IANA name; UTC when omitted.",
			},
			{Name: "owner_email", Kind: usecase.KindString, Required: true},
			{Name: "owner_display_name", Kind: usecase.KindString},
			{Name: "plan", Kind: usecase.KindString,
				Description: "The short name of the plan the workspace starts on; absent for none."},
			{Name: "external_reference", Kind: usecase.KindString,
				Description: "A purchase platform's own reference for the workspace, unique on the installation."},
		},
		Audit: usecase.AuditDeclaration{
			Action: TenantProvisionedAction, TargetType: tenantTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "the control plane acts on workspaces, not on items; the history is an " +
				"item's. The evidence lives in the audit trail and the " +
				"instance journal instead.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h ProvisionTenant) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	provisioned, err := h.Execute(ctx, actor, ProvisionTenantCommand{
		Slug:              in.String("slug"),
		Host:              in.String("host"),
		DisplayName:       in.String("display_name"),
		DefaultLocale:     in.String("default_locale"),
		DefaultTimeZone:   in.String("default_time_zone"),
		OwnerEmail:        in.String("owner_email"),
		OwnerDisplayName:  in.String("owner_display_name"),
		Plan:              in.String("plan"),
		ExternalReference: in.String("external_reference"),
	})
	if err != nil {
		return nil, err
	}

	out := adminTenantOutput(adminrepo.TenantRecord{
		ID: provisioned.Tenant.ID, Slug: provisioned.Tenant.Slug,
		DisplayName: provisioned.Tenant.DisplayName, Status: provisioned.Tenant.Status,
		DefaultLocale:   provisioned.Tenant.DefaultLocale,
		DefaultTimeZone: provisioned.Tenant.DefaultTimeZone,
		CreatedAt:       provisioned.Tenant.CreatedAt,
		PlanName:        provisioned.Plan, Version: provisioned.Version,
		ExternalReference: provisioned.ExternalReference,
		Host:              provisioned.Host,
	})
	out["owner_account_id"] = provisioned.OwnerAccountID.String()
	out["owner_delivery"] = provisioned.OwnerDelivery
	// The one appearance of the owner's way in (T-18's "shown once"), where no mail carries it.
	if provisioned.OwnerDelivery == ownerDeliveryLink {
		out["owner_redemption_token"] = provisioned.OwnerRedemption.Reveal()
	}
	out["default_hub_id"] = provisioned.DefaultHubID.String()
	out["example_collection_id"] = provisioned.ExampleCollectionID.String()
	return out, nil
}

// adminTenantOutput is the AdminTenant shape of the contract, shared by the listing and the
// provisioning answer.
func adminTenantOutput(record adminrepo.TenantRecord) usecase.Output {
	out := usecase.Output{
		"id":                record.ID.String(),
		"slug":              record.Slug,
		"display_name":      record.DisplayName,
		"status":            string(record.Status),
		"default_locale":    record.DefaultLocale,
		"default_time_zone": record.DefaultTimeZone,
		"created_at":        record.CreatedAt,
		"purge_after":       nil,
		"legal_hold":        record.LegalHold,
		"plan":              nil,
	}
	if record.PlanName != "" {
		out["plan"] = record.PlanName
	}
	if record.ExternalReference != "" {
		out["external_reference"] = record.ExternalReference
	}
	if record.Host != "" {
		out["host"] = record.Host
	}
	if record.Version > 0 {
		out["version"] = record.Version
	}
	if !record.PurgeAfter.IsZero() {
		out["purge_after"] = record.PurgeAfter
	}
	if !record.PurgeStartedAt.IsZero() {
		out["purge_started_at"] = record.PurgeStartedAt
	}
	// The operator's opening, where the caller judged it in force (ADR-0078 §3): a record whose
	// opening has ended is handed in with it cleared, so this answers only what stands.
	if opening := record.PasswordOpening; !opening.Until.IsZero() {
		out["password_opening"] = usecase.Output{
			"until": opening.Until, "requester": opening.Requester, "reason": opening.Reason,
		}
	}
	return out
}

// seedHost writes the one host the new workspace answers at: the assigned host where one is given,
// else the subdomain its short name makes.
//
// ACTIVE and canonical on arrival: a subdomain is the installation's own host with this workspace's
// slug in front of it, so the installation already answers at it and there is nobody to prove
// anything to; an assigned host is the operator's, whose DNS and certificate are theirs (ADR-0095 §6).
// The mark is drawn all the same, through the entropy port (rule 4), so that promoting a custom host
// to canonical later is one update rather than a column that has to be filled in first.
//
// Silent where the store or the host is not wired: the next start of a multi-mode server writes a
// missing main row (`ensure_main_hosts`, ADR-0095 §1).
//
// Multi mode only. Single mode's whole contract is one workspace and no selection, and its
// `tenant_host` therefore stays empty: nothing resolves through it there. The first start's setup seeds a single-mode workspace
// through here too, and the installation's own host is often one no workspace host may be
// (`localhost`), so the mode is asked here rather than assumed from the caller.
func (h ProvisionTenant) seedHost(
	ctx context.Context, tenant domain.Tenant, assigned string, now time.Time,
) error {
	if h.Tenancy != env.TenancyMulti {
		return nil
	}
	if assigned != "" && h.Hosts == nil {
		// No later start writes an assigned host: a workspace without it would answer nowhere.
		return shared.ErrInternal.WithDetail("admin.provisioning_incomplete")
	}
	if h.Hosts == nil || (assigned == "" && h.InstallationHost == "") {
		return nil
	}
	host := assigned
	if host == "" {
		host = domain.CanonicalHostOf(tenant.Slug, h.InstallationHost, true)
	}
	if host == "" {
		return nil
	}

	material, err := h.Entropy.Bytes(domain.TokenSecretBytes)
	if err != nil {
		return shared.ErrInternal.WithDetail("auth.session_unmintable").WithCause(err)
	}
	canonical, err := domain.NewCanonicalHost(domain.NewCanonicalHostInput{
		TenantID: tenant.ID, Host: host,
		Verification: domain.HostVerificationPrefix + base32Mark(material),
		Now:          now,
	})
	if err != nil {
		return err
	}
	return h.Hosts.Insert(ctx, canonical)
}

// base32Mark renders the drawn bytes as something a person can read out of a DNS record: no case to
// get wrong, and no character a zone file has an opinion about.
func base32Mark(material []byte) string {
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(material))
}

// installationLevel reads what the installation decided that a new workspace meets: the language
// and zone it starts with where the caller named none (UC-INS-09, "what every workspace starts
// with") and the operator's reserved short names (multi-tenancy.md §3.1). Read before the write's
// transaction and under the installation's scope - `instance_setting` carries no policy, and the
// write that follows runs in a scope of its own. Nil reads nothing: the product's own defaults and
// the product's list alone.
func installationLevel(
	ctx context.Context, unitOfWork persistence.UnitOfWork, instance identityrepo.InstanceSettings,
) (identityrepo.InstanceLevel, error) {
	var level identityrepo.InstanceLevel
	if instance == nil {
		return level, nil
	}
	err := unitOfWork.WithinReadOnly(ctx, persistence.InstallationScope(), func(ctx context.Context) error {
		var err error
		level, err = instance.Read(ctx)
		return err
	})
	return level, err
}

// unknownPlan is the refusal of a plan that does not exist or was removed, at the field that named
// it - the move and provisioning say it alike.
func unknownPlan(name string) error {
	return shared.ErrValidation.WithDetail("admin.plan_unknown").
		WithParams(map[string]string{"plan": name}).
		WithFields(shared.FieldError{Path: "/plan", Code: "admin.plan_unknown"})
}

// platformScopes are what an operation open to a purchase platform accepts: the control plane's
// whole scope and the platform's subset of it.
var platformScopes = []string{adminTenantsScope, provisioningScope}
