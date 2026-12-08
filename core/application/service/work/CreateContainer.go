// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package work holds the work management use cases: containers and the items inside them.
package work

import (
	"context"
	"errors"
	"time"

	identityrepository "github.com/Jersyfi/hubtask/core/application/repository/identity"
	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	identityservice "github.com/Jersyfi/hubtask/core/application/service/identity"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/i18n"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// The identity of this use case, in the one place that decides it. The registry derives the REST
// operation, the MCP tool and the automation action from the name (usecase.Descriptor).
const (
	CreateContainerName = "CreateContainer"
	containerTarget     = "container"
	containersWrite     = "containers:write"

	// ContainerCreatedAction is the audit code. Stable: an auditor filters on it and a SIEM rule
	// matches on it (audit.md §2).
	ContainerCreatedAction audit.Action = "container.created"
)

// Authorizer is the slice of the authorisation service this use case needs. An interface rather
// than the service, so the use case can be tested without a membership table.
type Authorizer interface {
	Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error
}

// OwnHubs is the authorisation question a private hub of one's own asks instead of STRUCTURE
// (ADR-0073 §2).
type OwnHubs interface {
	AuthorizeOwnPrivateHub(ctx context.Context, actor appshared.ActorContext, request access.Request) error
}

// PrivateHubsRule answers whether the workspace allows new private hubs now: *Private hubs allowed*
// at the workspace, the plan and the installation, resolved (ADR-0073 §6).
type PrivateHubsRule interface {
	PrivateHubsAllowed(ctx context.Context, tenantID shared.ID) (bool, error)
}

// allowPrivateHubs refuses a new private hub where the rule in force does not allow one. Every
// private hub already there stays private; only making one is refused. A build without the rule
// refuses rather than guessing which way the workspace decided.
func allowPrivateHubs(ctx context.Context, rule PrivateHubsRule, tenantID shared.ID) error {
	if rule == nil {
		return shared.ErrInternal.WithDetail("containers.private_hubs_unwired")
	}
	allowed, err := rule.PrivateHubsAllowed(ctx, tenantID)
	if err != nil {
		return err
	}
	if !allowed {
		return domain.ErrPrivateHubsOff()
	}
	return nil
}

// Anchored is the slice of the authorisation service a list anchored to a container needs: not
// "may I read this", but "how much of it may I read".
//
// Its own interface rather than a method on Authorizer, for the reason that split Visibility and
// Moderation off: only the two lists over a collection's entries ask it, and every other use case
// would have to satisfy it in its test for nothing.
type Anchored interface {
	ReachInto(
		ctx context.Context, actor appshared.ActorContext, request access.Request,
		containerID shared.ID,
	) (access.Reach, error)
}

// CreateContainerCommand is the input, typed. The registry hands the use case an untyped map from
// whichever channel the call arrived through; this is what that map becomes once, here.
type CreateContainerCommand struct {
	// ID is the identifier an offline client minted, or zero for the server's.
	ID       shared.ID
	Type     domain.ContainerType
	ParentID shared.ID
	Name     string

	Description string
	Icon        string
	ColorToken  string

	// Private makes a new hub private, its creator its owner (ADR-0073 §2).
	Private bool

	// Preset is the preset the new container starts from, empty for none: a hub then takes the
	// workspace's default, a collection follows its hub (domain-model.md §2).
	Preset domain.PresetKey
}

// CreateContainer creates a hub or a collection.
//
// It is the reference use case: everything a write in this system owes is
// visible in one Execute - the permission check before the transaction, the invariants in the
// domain, and inside one transaction the row, the event, the change log entry for offline clients
// and the audit entry. A later use case that leaves one of them out is visibly different from
// this one, which is the point of having a reference at all.
type CreateContainer struct {
	Containers repository.Containers
	Authorizer Authorizer
	// OwnHubs answers who may make a private hub; Grants makes its creator its owner. Both are
	// needed only for a private hub, and a build without them refuses one rather than making a hub
	// nobody holds.
	OwnHubs OwnHubs
	Grants  identityrepository.MembershipGrants
	// PrivateHubs is the workspace's switch, read only for a private hub.
	PrivateHubs PrivateHubsRule
	Events      outbox.Events
	Changes     changelog.ChangeLog
	Audit       audit.Sink
	UnitOfWork  persistence.UnitOfWork
	Clock       clock.Clock
	IDs         clock.IDGenerator
	HLC         clock.HLCSource
	// Text brings the names people type to normal form C on the way in (i18n-l10n.md §5).
	Text text.Normalizer
	// Structure resolves and seeds the new container's structure (domain-model.md §2). A build
	// without it creates containers with no layer of their own and answers no structure.
	Structure StructureResolver
	// Buckets, Workspaces and Renderer give a new collection the columns its board starts with
	// (domain.StartingColumns), named in the creating account's language, else the workspace's
	// (ActorContext.NamingLocale): the names are content once created, so the backend renders them
	// where they are created, as provisioning does. A build
	// without them creates collections with no column.
	Buckets    BucketInserter
	Workspaces WorkspaceReader
	Renderer   i18n.Renderer
	// Workflow and Statuses give a collection created under a workflow one column per status,
	// each showing its own (§3.5a). A build without them starts it as the structure says.
	Workflow WorkflowGate
	Statuses repository.BucketStatuses
}

// BucketInserter is the one method the starting columns need of the buckets.
type BucketInserter interface {
	Insert(ctx context.Context, bucket domain.Bucket) error
}

// WorkspaceReader reads the workspace the transaction is bound to, for the language it declared.
type WorkspaceReader interface {
	Find(ctx context.Context) (identity.Workspace, error)
}

// Execute creates the container and returns it.
func (h CreateContainer) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd CreateContainerCommand,
) (domain.Container, error) {
	created, _, err := h.create(ctx, actor, cmd)
	return created, err
}

// create is Execute with the structure in force beside the container, for the answer.
func (h CreateContainer) create(
	ctx context.Context, actor appshared.ActorContext, cmd CreateContainerCommand,
) (domain.Container, *domain.EffectiveStructure, error) {
	if cmd.Private && cmd.Type != domain.ContainerHub {
		// Before the permission, so that the answer is the same for everybody: the request asks for
		// something that does not exist.
		return domain.Container{}, nil, domain.ErrPrivateOnlyHubs()
	}
	if err := h.authorize(ctx, actor, cmd); err != nil {
		return domain.Container{}, nil, err
	}
	return h.createAuthorized(ctx, actor, cmd)
}

// createAuthorized is create once its caller has asked what the container needs, before the
// transaction it may be part of: nothing in it refuses for a permission.
func (h CreateContainer) createAuthorized(
	ctx context.Context, actor appshared.ActorContext, cmd CreateContainerCommand,
) (domain.Container, *domain.EffectiveStructure, error) {
	var created domain.Container
	var structure *domain.EffectiveStructure
	err := h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if err := h.checkParent(ctx, cmd); err != nil {
			return err
		}

		orderKey, err := h.nextOrderKey(ctx, cmd.ParentID)
		if err != nil {
			return err
		}

		now := h.Clock.Now()
		id, err := mintedOr(cmd.ID, h.IDs)
		if err != nil {
			return err
		}
		container, err := domain.NewContainer(domain.NewContainerInput{
			ID:          id,
			TenantID:    actor.TenantID,
			Type:        cmd.Type,
			ParentID:    cmd.ParentID,
			Name:        cmd.Name,
			Description: cmd.Description,
			Icon:        cmd.Icon,
			ColorToken:  cmd.ColorToken,
			OrderKey:    orderKey,
			CreatedBy:   actor.AccountID,
			Now:         now,
			Text:        h.Text,
			Private:     cmd.Private,
		})
		if err != nil {
			return err
		}

		// The structure is seeded with the row, the hub's and the workspace's rows held so that a
		// change to either waits for this one and the next fan-out finds it (domain-model.md §2).
		reading := h.Structure.within(repository.LayerShared)
		if h.Structure.Wired() {
			if container.Structure, err = h.seedStructure(ctx, reading, actor, container, cmd.Preset); err != nil {
				return err
			}
		} else if cmd.Preset != "" {
			return shared.ErrInternal.WithDetail("containers.structure_unwired")
		}

		if container, err = h.Containers.Insert(ctx, container); err != nil {
			return err
		}

		// One snapshot, two recipients. The event goes outwards as a public contract, the change
		// log goes to synchronising clients (offline-sync.md §10) - but they describe the same
		// state, and building it twice is how the two come to disagree.
		announcement, err := event.NewContainerCreated(
			h.IDs.NewID(), container, event.Actor{Kind: actor.Kind, ID: actor.AccountID},
			now, event.Cause{})
		if err != nil {
			return err
		}
		if err := h.Events.Append(ctx, announcement); err != nil {
			return err
		}
		if err := h.recordChange(ctx, container, actor, announcement.Payload); err != nil {
			return err
		}
		if h.Structure.Wired() {
			effective, err := reading.Of(ctx, container)
			if err != nil {
				return err
			}
			if err := recordStructure(ctx, h.Changes, h.HLC, container, actor, effective); err != nil {
				return err
			}
			structure = &effective
		}
		if container.Type == domain.ContainerCollection {
			if err := h.startColumns(ctx, container, actor, structure, now); err != nil {
				return err
			}
		}
		if err := h.recordAudit(ctx, container, actor, now); err != nil {
			return err
		}
		if container.Private {
			if err := h.ownedBy(ctx, container, actor, now); err != nil {
				return err
			}
		}

		created = container
		return nil
	})
	if err != nil {
		return domain.Container{}, nil, err
	}
	return created, structure, nil
}

// startColumns writes the columns the new collection's board starts with (UC-WRK-31 check 1),
// each with the event and the change entry any column owes, so a synchronising client's next pull
// sees the board the API answers. Under a workflow for its tasks they are one per status, each
// showing its own (§3.5a); otherwise the structure's.
func (h CreateContainer) startColumns(
	ctx context.Context, collection domain.Container, actor appshared.ActorContext,
	structure *domain.EffectiveStructure, now time.Time,
) error {
	if h.Buckets == nil || h.Workspaces == nil || h.Renderer == nil {
		return nil
	}
	var columns []domain.StartingColumn
	shape, runs, err := h.boardWorkflow(ctx, collection, structure)
	switch {
	case err != nil:
		return err
	case runs:
		columns = domain.WorkflowStartingColumns(shape)
	case structure != nil:
		columns = domain.StartingColumns(structure.Values)
	}
	if len(columns) == 0 {
		return nil
	}
	var mapping []domain.ColumnStatus
	workspace, err := h.Workspaces.Find(ctx)
	if err != nil {
		return err
	}
	eventActor := event.Actor{Kind: actor.Kind, ID: actor.AccountID}
	orderKey := ""
	for _, column := range columns {
		if orderKey, err = service.OrderKeyAfter(orderKey); err != nil {
			return err
		}
		name := column.Name
		if name == "" {
			name = h.Renderer.Render(actor.NamingLocale(workspace.DefaultLocale), column.NameCode, nil)
		}
		bucket, err := domain.NewBucket(domain.NewBucketInput{
			ID: h.IDs.NewID(), TenantID: collection.TenantID, CollectionID: collection.ID,
			Name: name, OrderKey: orderKey,
			WipLimit: &column.WipLimit, IsDoneBucket: column.IsDoneBucket, ColorToken: column.ColorToken,
			Text: h.Text,
		})
		if err != nil {
			return err
		}
		if err := h.Buckets.Insert(ctx, bucket); err != nil {
			return err
		}
		if column.Status != "" {
			mapping = append(mapping, domain.ColumnStatus{BucketID: bucket.ID, Status: column.Status})
		}
		announcement, err := event.NewBucketCreated(h.IDs.NewID(), bucket, eventActor, now, event.Cause{})
		if err != nil {
			return err
		}
		if err := h.Events.Append(ctx, announcement); err != nil {
			return err
		}
		if err := h.Changes.Record(ctx, changelog.Change{
			TenantID: bucket.TenantID, Entity: bucketTarget, EntityID: bucket.ID,
			Op: changelog.Upsert, ContainerID: bucket.CollectionID, ActorID: actor.AccountID,
			HLC: h.HLC.Next(), Payload: announcement.Payload,
		}); err != nil {
			return err
		}
	}
	if len(mapping) == 0 || h.Statuses == nil {
		return nil
	}
	return h.Statuses.Replace(ctx, collection.ID, mapping)
}

// boardWorkflow answers the statuses a new board's columns show: the task's workflow in force,
// else those of the board level's entry types - a template maps its own types (story, bug), not
// the system task -, each status once in the order the types name them.
func (h CreateContainer) boardWorkflow(
	ctx context.Context, collection domain.Container, structure *domain.EffectiveStructure,
) (domain.WorkflowShape, bool, error) {
	workflow, runs, err := h.Workflow.InForce(ctx, collection, domain.SystemEntryTypeKey(domain.ItemTask))
	if err != nil || runs || structure == nil {
		return workflow.Published, runs, err
	}
	var merged domain.WorkflowShape
	seen := map[string]bool{}
	for _, rung := range structure.Values.Levels {
		if !rung.Board {
			continue
		}
		types, _ := structure.Values.EntryTypesOf(rung)
		for _, entryType := range types {
			workflow, runs, err := h.Workflow.InForce(ctx, collection, entryType)
			if err != nil {
				return domain.WorkflowShape{}, false, err
			}
			if !runs {
				continue
			}
			for _, status := range workflow.Published.Statuses {
				if !seen[status.Key] {
					seen[status.Key] = true
					merged.Statuses = append(merged.Statuses, status)
				}
			}
		}
	}
	return merged, len(merged.Statuses) > 0, nil
}

// seedStructure is the new container's own layer (domain-model.md §2). A preset chosen is
// copied, held to the installation and to the workspace's locks. A hub without one starts from the
// workspace's default preset; a collection without one, or with its hub's, stores nothing and
// follows its hub - so a later change of the hub reaches it.
func (h CreateContainer) seedStructure(
	ctx context.Context, reading *layerReading, actor appshared.ActorContext, container domain.Container,
	preset domain.PresetKey,
) (domain.StructureLayer, error) {
	workspace, _, err := reading.Workspace(ctx)
	if err != nil {
		return domain.StructureLayer{}, err
	}
	if container.Type == domain.ContainerHub && preset == "" {
		preset = workspace.DefaultPreset
	}
	// A workspace that chose no default starts from the installation's (UC-INS-18 check 3).
	if container.Type == domain.ContainerHub && preset == "" {
		bound, err := reading.Bound(ctx)
		if err != nil {
			return domain.StructureLayer{}, err
		}
		preset = bound.Installation().Default
	}
	if container.Type == domain.ContainerCollection {
		hub, err := reading.hub(ctx, container.ParentID)
		if err != nil {
			return domain.StructureLayer{}, err
		}
		if preset == "" || preset == hub.Structure.Preset {
			return domain.StructureLayer{}, nil
		}
	}
	if preset == "" {
		return domain.StructureLayer{}, nil
	}
	layer, _, err := choosePreset(ctx, reading, actor, container, preset)
	return layer, err
}

// authorize asks the question the container decides: STRUCTURE where it is created, or - for a
// private hub - the question a hub of one's own asks (ADR-0073 §2).
//
// Before the transaction, deliberately: a refusal writes an audit entry, and an entry written
// inside the transaction would be rolled back together with the refusal (audit.md §7).
func (h CreateContainer) authorize(
	ctx context.Context, actor appshared.ActorContext, cmd CreateContainerCommand,
) error {
	request := access.Request{
		Permission: service.PermissionStructure,
		Path:       authorizationPath(cmd.ParentID),
		Action:     ContainerCreatedAction,
		TokenScope: containersWrite,
		TargetType: containerTarget,
		// The container does not exist yet, so the refusal names what it would have been created
		// in. For a hub that is the tenant itself, which the entry already carries.
		TargetID: cmd.ParentID,
	}
	if !cmd.Private {
		return h.Authorizer.Authorize(ctx, actor, request)
	}
	if h.OwnHubs == nil || h.Grants == nil {
		return shared.ErrInternal.WithDetail("containers.private_hubs_unwired")
	}
	if err := h.OwnHubs.AuthorizeOwnPrivateHub(ctx, actor, request); err != nil {
		return err
	}
	// After the permission, so that somebody who may not make one is told that rather than how
	// the workspace is set up.
	return allowPrivateHubs(ctx, h.PrivateHubs, actor.TenantID)
}

// ownedBy makes the creator of a private hub its owner, in the hub's own transaction: a private
// hub is reached only through a membership on it, and one made without would be reached by
// nobody (ADR-0073 §2). Audited as the grant it is.
func (h CreateContainer) ownedBy(
	ctx context.Context, hub domain.Container, actor appshared.ActorContext, now time.Time,
) error {
	grant, err := identity.NewGrant(
		h.IDs.NewID(), hub.TenantID, actor.AccountID, "", identity.HubScope(hub.ID), identity.RoleOwner)
	if err != nil {
		return err
	}
	// The hub was made in this transaction, so nobody holds a role on it yet and the grant is new.
	if _, created, err := h.Grants.Grant(ctx, grant); err != nil || !created {
		return err
	}
	return h.Audit.Append(ctx, identityservice.GrantedEntry(ctx, grant, actor, now))
}

// checkParent enforces I-C1 and I-C3 against the container the new one would sit in.
func (h CreateContainer) checkParent(ctx context.Context, cmd CreateContainerCommand) error {
	if cmd.ParentID.IsZero() {
		// A hub sits in the tenant, which needs no lookup. That a hub may not name a parent is
		// the constructor's business, and it is checked there.
		return nil
	}

	parent, err := h.Containers.Find(ctx, cmd.ParentID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			// The same answer whether it does not exist or belongs to another tenant. Anything
			// else would confirm the existence of another tenant's data (multi-tenancy.md §2).
			return shared.ErrNotFound.
				WithDetail("containers.parent_not_found").
				WithParams(map[string]string{"parent_id": cmd.ParentID.String()})
		}
		return err
	}
	return parent.EnsureAcceptsChildren(cmd.Type)
}

// nextOrderKey ranks the new container after its last sibling.
func (h CreateContainer) nextOrderKey(ctx context.Context, parentID shared.ID) (string, error) {
	last, err := h.Containers.LastOrderKey(ctx, parentID)
	if err != nil {
		return "", err
	}
	return service.OrderKeyAfter(last)
}

// recordChange writes what an offline client has to be told (offline-sync.md §3.1).
//
// The merge rule for every field here is last writer wins per field, decided by the HLC - which
// is the rule the Definition of Done asks to be stated for each new field. A container has no set
// and no ordered collection of its own; `order_key` is a fractional index and merges by itself,
// and `version` is derived server-side and never merged.
func (h CreateContainer) recordChange(
	ctx context.Context, container domain.Container, actor appshared.ActorContext, snapshot map[string]any,
) error {
	return h.Changes.Record(ctx, changelog.Change{
		TenantID: container.TenantID,
		Entity:   containerTarget,
		EntityID: container.ID,
		Op:       changelog.Upsert,
		// The visibility filter a pull applies: the container itself. A reader that wants the hub's
		// subtree resolves the parent from the container it loads for the permission check anyway,
		// and a grant on a collection alone is on the path of the collection and not of its hub
		// (core/application/repository/sync/Port.go).
		ContainerID: container.ID,
		ActorID:     actor.AccountID,
		HLC:         h.HLC.Next(),
		Payload:     snapshot,
	})
}

// recordAudit writes the evidence, inside the same transaction as the change (test AT-5).
//
// There is no target label. A container's name is user content, and user content stays out of the
// trail (rule 10) - it is recorded below as a fingerprint, which is enough to see that two
// entries concern the same name and not enough to read it (audit.md §4).
func (h CreateContainer) recordAudit(
	ctx context.Context, container domain.Container, actor appshared.ActorContext, now time.Time,
) error {
	var parent any
	if !container.ParentID.IsZero() {
		parent = container.ParentID.String()
	}

	return h.Audit.Append(ctx, audit.Entry{
		TenantID:   container.TenantID,
		OccurredAt: now,
		Action:     ContainerCreatedAction,
		Outcome:    audit.OutcomeSuccess,
		Severity:   audit.SeverityInfo,
		ActorKind:  actor.Kind,
		ActorID:    actor.AccountID,
		ActorLabel: actor.AccountName,
		TargetType: containerTarget,
		TargetID:   container.ID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{Field: "type", Classification: audit.Open, To: string(container.Type)},
			audit.Change{Field: "parent_id", Classification: audit.Open, To: parent},
			audit.Change{Field: "name", Classification: audit.Sensitive, To: container.Name},
		),
	})
}

func authorizationPath(parentID shared.ID) []identity.Scope {
	path := []identity.Scope{identity.TenantScope()}
	if !parentID.IsZero() {
		path = append(path, identity.HubScope(parentID))
	}
	return path
}

// containerOutput is the shape every channel returns: the field names of the contract
// (api/openapi.yaml, schema Container), so that a REST response, an MCP tool result and an
// automation action result describe the container in the same words.
func containerOutput(container domain.Container) usecase.Output {
	out := usecase.Output{
		"id":        container.ID.String(),
		"type":      string(container.Type),
		"parent_id": nil,
		"name":      container.Name,
		"order_key": container.OrderKey,
		// The lifecycle timestamps are always present, as null when unset. A create never sets
		// either, but the read side returns the same projection - and a field that appears only
		// once a container has been archived is a field a client cannot rely on (I-C2, I-C3).
		"archived_at": timeOrNil(container.ArchivedAt),
		// Whether the container is read-only, which is not derivable from the fields above: a
		// collection in an archived hub carries no stamp of its own (I-C3). `archived_at` beside it
		// says which of the two it is, so a client offers "unarchive" on the right object.
		"effective_archived": container.IsEffectivelyArchived(),
		"deleted_at":         timeOrNil(container.DeletedAt),
		// The policies document, with the keys that have a use case. It is always here rather than
		// only on a configured collection, so that a client reads the behaviour off the response
		// instead of knowing what an absent document means.
		"policies": map[string]any{
			"completion_policy": string(container.CompletionPolicy.OrDefault()),
			"auto_assign":       autoAssignOutput(container.AutoAssign),
		},
		"created_at": container.CreatedAt,
		"updated_at": container.UpdatedAt,
		"version":    container.Version,
		// Always present, so a client reads a hub's privacy off every response (ADR-0073 §1).
		"private": container.Private,
		// The container's short name and stable key (ADR-0094, migration 0293): the word a mail
		// subject, a plus address and a ticket key use for a collection, and the configuration
		// document's name for a hub or a collection.
		"handle": stringOrNil(container.Handle),
		// The word its entries' keys start with (migration 0363); null where they read with the
		// handle.
		"key_prefix": stringOrNil(container.KeyPrefix),
	}
	if !container.ParentID.IsZero() {
		out["parent_id"] = container.ParentID.String()
	}
	for field, value := range map[string]string{
		"description": container.Description,
		"icon":        container.Icon,
		"color_token": container.ColorToken,
	} {
		if value != "" {
			out[field] = value
		}
	}
	return out
}

// autoAssignOutput is the auto_assign key of the policies document: null for no policy, the
// definition without the rotation state for one - the state is the server's bookkeeping, not part
// of what a client configures. The same shape every channel and the event snapshot carry.
func autoAssignOutput(policy *domain.AutoAssignDefinition) any {
	if policy == nil {
		return nil
	}
	candidates := make([]any, 0, len(policy.Candidates))
	for _, candidate := range policy.Candidates {
		candidates = append(candidates, map[string]any{
			"kind": string(candidate.Kind), "id": candidate.ID.String(),
		})
	}
	return map[string]any{
		"strategy":   string(policy.Strategy),
		"candidates": candidates,
		"enabled":    policy.Enabled,
	}
}

// timeOrNil is how an optional instant reaches a projection: the value, or an explicit null. Nothing
// here decides that an absent timestamp means anything - the field says "not archived" by being null,
// and leaving it out entirely would say "this server does not know about archiving".
func timeOrNil(at *time.Time) any {
	if at == nil {
		return nil
	}
	return *at
}

// stringOrNil is the same for an optional text: the value, or an explicit null for one nobody
// stated. Empty is not the answer - "" would say the language is the empty string.
func stringOrNil(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// Descriptor is the catalogue entry: what the use case is called, what it needs, what it records,
// and how to run it. Registering it is what makes it reachable through REST, MCP and automation
// at once (arc42 §4).
func (h CreateContainer) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       CreateContainerName,
		Permission: service.PermissionStructure,
		Summary: "Creates a hub or a collection. A hub is a top level workspace and takes no " +
			"parent; a collection takes the identifier of the hub it belongs to. The name has to " +
			"be unique among the containers at the same level.",
		SideEffects: "Writes the container, announces " + string(event.ContainerCreated) +
			", records a change for offline clients, and writes an audit entry. A collection whose " +
			"board is offered starts with its columns, each announced as " + string(event.BucketCreated) + ".",
		TokenScope: containersWrite,
		Input: []usecase.Field{
			clientIDField,
			{
				Name: "type", Kind: usecase.KindString, Required: true,
				Enum:        []string{string(domain.ContainerHub), string(domain.ContainerCollection)},
				Description: "HUB for a top level workspace, COLLECTION for a list inside one.",
			},
			{
				Name: "name", Kind: usecase.KindString, Required: true,
				Description: "Up to 200 characters, on one line, unique among its siblings.",
			},
			{
				Name: "parent_id", Kind: usecase.KindID,
				Description: "The hub a collection belongs to. Omitted for a hub.",
			},
			{Name: "description", Kind: usecase.KindString},
			{Name: "icon", Kind: usecase.KindString},
			{
				Name: "color_token", Kind: usecase.KindString,
				Description: "A theme token rather than a colour value, so clients render it in their own palette.",
			},
			{
				Name: "preset", Kind: usecase.KindString,
				Enum: []string{
					string(domain.PresetList), string(domain.PresetTasks),
					string(domain.PresetProject), string(domain.PresetFlow),
				},
				Description: "The preset the container starts from; its settings are copied. " +
					"A collection given its hub's preset, or none, follows its hub instead. A hub " +
					"given none starts from the workspace's default preset where one is set.",
			},
			presetIDField("preset_id", "preset"),
			{
				Name: "private", Kind: usecase.KindBool,
				Description: "A hub reached only by its own members, the workspace's administrators " +
					"included; the creator becomes its owner. Any person holding a role in the " +
					"workspace may create one. Refused on a collection.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ContainerCreatedAction, TargetType: containerTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a container is not an item, and the history is an item's: `ActivityEntry` is " +
				"keyed on `itemId` and `/items/{id}/activity` is its only reader. A container's " +
				"own history has nowhere to be read from.",
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

// invoke is the adapter between the catalogue's untyped input and the typed command. It is the
// only place that mapping happens, for all three channels.
func (h CreateContainer) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	parentID, err := in.ID("parent_id")
	if err != nil {
		return nil, err
	}

	preset, err := presetFrom(in, "preset", "preset_id")
	if err != nil {
		return nil, err
	}
	id, err := in.ID("id")
	if err != nil {
		return nil, err
	}
	container, structure, err := h.create(ctx, actor, CreateContainerCommand{
		ID:          id,
		Type:        domain.ContainerType(in.String("type")),
		ParentID:    parentID,
		Name:        in.String("name"),
		Description: in.String("description"),
		Icon:        in.String("icon"),
		ColorToken:  in.String("color_token"),
		Private:     in.Bool("private"),
		Preset:      preset,
	})
	if err != nil {
		return nil, err
	}
	out := containerOutput(container)
	if structure != nil {
		out["structure"] = effectiveStructureOutput(*structure)
	}
	return out, nil
}

// int64OrNil is stringOrNil for a count the store assigns: null until it has.
func int64OrNil(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}
