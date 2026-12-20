// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package admin

import (
	"context"
	"errors"
	"strings"

	adminrepo "github.com/Jersyfi/hubtask/core/application/repository/admin"
	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	identityservice "github.com/Jersyfi/hubtask/core/application/service/identity"
	"github.com/Jersyfi/hubtask/core/domain/event"
	domain "github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

const journalOwnerGranted = "instance.owner_granted"

// AccountByAddress finds an account of the transaction's workspace by its address; the
// transaction's workspace is the only one it can see (ADR-0010).
type AccountByAddress interface {
	FindByEmail(ctx context.Context, email string) (domain.Account, error)
}

// MemberRoles answers whether an account holds a role in the transaction's workspace, directly or
// through a group; a requester's role alone is none.
type MemberRoles interface {
	HoldsAny(ctx context.Context, accountID shared.ID) (bool, error)
}

// GrantOwnerFromMachine is `hubtask workspace grant-owner --workspace <short name> --email
// <address>` (UC-INS-03 check 6): the way back for a workspace that has no owner who counts, such
// as one whose only owner's erasure was applied again. It makes one of the workspace's own active
// members its owner, recorded in its trail and the installation's journal as the machine's.
//
// The door is access to the machine, as for RecoverWorkspace: no route and no Descriptor. The
// decision is here (rule 2): refused while an owner who counts remains, decided under the owners'
// lock in the workspace's own transaction.
type GrantOwnerFromMachine struct {
	Workspaces RecoverWorkspace
	Accounts   AccountByAddress
	Members    MemberRoles
	Owners     identityrepo.Owners
	Grants     MembershipSeeder
	Audit      audit.Sink
	Journal    adminrepo.Journal
	// Platform tells a purchase platform the owners changed (UC-INS-14); it tells nobody in
	// single mode.
	Platform   identityservice.OwnerChanges
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
}

// Execute grants OWNER at the workspace to the member an address names. The journal records the
// account and the workspace, never the address.
func (h GrantOwnerFromMachine) Execute(ctx context.Context, slug, email string) error {
	if strings.TrimSpace(slug) == "" || strings.TrimSpace(email) == "" {
		return shared.ErrValidation.WithDetail("admin.operator_incomplete")
	}
	machine, err := h.Workspaces.machine(ctx, slug)
	if err != nil {
		return err
	}
	scope := persistence.Scope{TenantID: machine.TenantID}
	return h.UnitOfWork.Within(ctx, scope, func(ctx context.Context) error {
		if err := h.Owners.LockOwners(ctx); err != nil {
			return err
		}
		paths, err := h.Owners.OwnerPaths(ctx)
		if err != nil {
			return err
		}
		if len(paths) > 0 {
			return shared.ErrConflict.WithDetail("admin.workspace_has_owner")
		}
		account, err := h.Accounts.FindByEmail(ctx, strings.TrimSpace(email))
		if errors.Is(err, shared.ErrNotFound) {
			return shared.ErrValidation.WithDetail("admin.operator_unknown_account")
		}
		if err != nil {
			return err
		}
		// Only an active person (UC-INS-03 check 6); a restricted owner still counts above.
		if account.Kind != domain.AccountUser || account.Status != domain.AccountActive {
			return shared.ErrValidation.WithDetail("admin.owner_cannot_act")
		}
		// A member holds a role in the workspace; an account alone is not one.
		member, err := h.Members.HoldsAny(ctx, account.ID)
		if err != nil {
			return err
		}
		if !member {
			return shared.ErrValidation.WithDetail("admin.owner_cannot_act")
		}

		grant, err := domain.NewGrant(h.IDs.NewID(), machine.TenantID, account.ID, shared.ID(""),
			domain.TenantScope(), domain.RoleOwner)
		if err != nil {
			return err
		}
		held, created, err := h.Grants.Grant(ctx, grant)
		if err != nil || !created {
			return err
		}
		now := h.Clock.Now()
		if err := h.Audit.Append(ctx, identityservice.GrantedEntry(ctx, held, machine, now)); err != nil {
			return err
		}
		if err := h.Journal.Record(ctx, adminrepo.InstanceEvent{
			ID: h.IDs.NewID(), OccurredAt: now, Action: journalOwnerGranted,
			TenantID: machine.TenantID, TenantSlug: machine.TenantSlug, ActorLabel: machineLabel,
			Details: map[string]any{"account_id": account.ID.String(), "door": machineLabel},
		}); err != nil {
			return err
		}
		if h.Platform == nil {
			return nil
		}
		return h.Platform.OwnersChanged(ctx, event.Actor{Kind: machine.Kind, ID: machine.AccountID}, now)
	})
}
