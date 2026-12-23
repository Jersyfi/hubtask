// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package admin

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	adminrepo "github.com/Jersyfi/hubtask/core/application/repository/admin"
	identityrepo "github.com/Jersyfi/hubtask/core/application/repository/identity"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/event"
	domain "github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

var (
	ownerlessTenant = shared.ID("018f2a1b-0000-7000-8000-0000000000c1")
	neighbourTenant = shared.ID("018f2a1b-0000-7000-8000-0000000000c2")
	memberAccount   = shared.ID("018f2a1b-0000-7000-8000-0000000000c3")
)

// addressBook answers an address inside the transaction's workspace only, as row level security
// answers it: an account of another workspace is not found.
type addressBook struct {
	work     *unitOfWork
	accounts []domain.Account
}

func (b addressBook) FindByEmail(_ context.Context, email string) (domain.Account, error) {
	tenant := b.work.scopes[len(b.work.scopes)-1].TenantID
	for _, account := range b.accounts {
		if account.TenantID == tenant && strings.EqualFold(account.Email, email) {
			return account, nil
		}
	}
	return domain.Account{}, shared.ErrNotFound.WithDetail("accounts.not_found")
}

// memberRoles answers that the listed accounts hold a role in the workspace.
type memberRoles struct{ holding map[shared.ID]bool }

func (m memberRoles) HoldsAny(_ context.Context, accountID shared.ID) (bool, error) {
	return m.holding[accountID], nil
}

// lockedOwners answers the paths of owners who count, and records that the lock came first.
type lockedOwners struct {
	paths []identityrepo.OwnerPath
	calls []string
}

func (o *lockedOwners) LockOwners(context.Context) error {
	o.calls = append(o.calls, "lock")
	return nil
}

func (o *lockedOwners) OwnerPaths(context.Context) ([]identityrepo.OwnerPath, error) {
	o.calls = append(o.calls, "paths")
	return o.paths, nil
}

type ownersTold struct{ actors []event.Actor }

func (o *ownersTold) OwnersChanged(_ context.Context, actor event.Actor, _ time.Time) error {
	o.actors = append(o.actors, actor)
	return nil
}

type grantOwnerFixture struct {
	work    *unitOfWork
	owners  *lockedOwners
	grants  *grantsStore
	audit   *auditSink
	journal *journalStore
	told    *ownersTold
	handler GrantOwnerFromMachine
}

// newGrantOwnerFixture is an installation of two workspaces: `acme`, whose owners are the given
// paths, and `other`. The member's account is acme's, with the given status; `else@example.com`
// is an account of the other workspace.
func newGrantOwnerFixture(status domain.AccountStatus, paths ...identityrepo.OwnerPath) *grantOwnerFixture {
	work := &unitOfWork{}
	tenants := &tenantsStore{listed: []adminrepo.TenantRecord{
		{ID: neighbourTenant, Slug: "other"}, {ID: ownerlessTenant, Slug: "acme"},
	}}
	f := &grantOwnerFixture{
		work: work, owners: &lockedOwners{paths: paths}, grants: &grantsStore{},
		audit: &auditSink{}, journal: &journalStore{}, told: &ownersTold{},
	}
	f.handler = GrantOwnerFromMachine{
		Workspaces: RecoverWorkspace{Tenants: tenants, UnitOfWork: work},
		Accounts: addressBook{work: work, accounts: []domain.Account{
			{ID: memberAccount, TenantID: ownerlessTenant, Kind: domain.AccountUser, Status: status,
				Email: "member@example.com"},
			{ID: shared.ID("018f2a1b-0000-7000-8000-0000000000c4"), TenantID: neighbourTenant,
				Kind: domain.AccountUser, Status: domain.AccountActive, Email: "else@example.com"},
		}},
		Members: memberRoles{holding: map[shared.ID]bool{memberAccount: true}},
		Owners:  f.owners, Grants: f.grants, Audit: f.audit, Journal: f.journal, Platform: f.told,
		UnitOfWork: work, Clock: clock.Fixed(now), IDs: &sequentialIDs{},
	}
	return f
}

// UC-INS-03 check 6: an active member of a workspace without an owner who counts becomes its
// owner, in the workspace's trail and the installation's journal as the machine's, and the
// purchase platform hears that the owners changed.
func TestTheMachineGrantsAnOwnerlessWorkspaceAnOwner(t *testing.T) {
	for _, status := range []domain.AccountStatus{domain.AccountActive} {
		t.Run(string(status), func(t *testing.T) {
			f := newGrantOwnerFixture(status)

			if err := f.handler.Execute(t.Context(), " Acme ", "Member@Example.com"); err != nil {
				t.Fatalf("granting: %v", err)
			}
			if got := strings.Join(f.owners.calls, ","); got != "lock,paths" {
				t.Errorf("the owners were asked %q, want the lock before the paths", got)
			}
			if len(f.work.scopes) == 0 || f.work.scopes[len(f.work.scopes)-1].TenantID != ownerlessTenant {
				t.Errorf("scopes %+v, want the grant in the workspace's transaction", f.work.scopes)
			}
			if len(f.grants.grants) != 1 {
				t.Fatalf("grants %+v, want one", f.grants.grants)
			}
			grant := f.grants.grants[0]
			if grant.AccountID != memberAccount || grant.TenantID != ownerlessTenant ||
				grant.Role != domain.RoleOwner || grant.Scope != domain.TenantScope() || grant.ID.IsZero() {
				t.Errorf("grant %+v, want OWNER of the workspace for the member", grant)
			}
			if len(f.audit.entries) != 1 {
				t.Fatalf("audit %+v, want one entry", f.audit.entries)
			}
			entry := f.audit.entries[0]
			if entry.Action != "membership.granted" || entry.ActorKind != appshared.ActorSystem ||
				entry.ActorLabel != machineLabel || !entry.ActorID.IsZero() ||
				entry.TenantID != ownerlessTenant || entry.TargetID != grant.ID {
				t.Errorf("audit entry %+v, want the grant as the machine's", entry)
			}
			if len(f.journal.entries) != 1 {
				t.Fatalf("journal %+v, want one entry", f.journal.entries)
			}
			journal := f.journal.entries[0]
			if journal.Action != "instance.owner_granted" || journal.ActorLabel != machineLabel ||
				journal.TenantID != ownerlessTenant || journal.TenantSlug != "acme" ||
				journal.Details["account_id"] != memberAccount.String() {
				t.Errorf("journal entry %+v", journal)
			}
			for key, value := range journal.Details {
				if s, ok := value.(string); ok && strings.Contains(strings.ToLower(s), "@") {
					t.Errorf("the journal holds the address under %q", key)
				}
			}
			if len(f.told.actors) != 1 || f.told.actors[0].Kind != appshared.ActorSystem {
				t.Errorf("the platform was told %+v, want owner_changed once, by the system", f.told.actors)
			}
		})
	}
}

// The machine names an owner only among the workspace's own active members, and never while an
// owner who counts remains: each refusal changes nothing.
func TestTheMachineGrantsNoOwnerItMayNot(t *testing.T) {
	cases := []struct {
		name   string
		status domain.AccountStatus
		paths  []identityrepo.OwnerPath
		slug   string
		email  string
		code   string
		kind   error
		// outside: the account holds no role in the workspace.
		outside bool
	}{
		{
			name: "an owner who counts", status: domain.AccountActive,
			paths: []identityrepo.OwnerPath{{AccountID: shared.ID("018f2a1b-0000-7000-8000-0000000000c9")}},
			slug:  "acme", email: "member@example.com", code: "admin.workspace_has_owner", kind: shared.ErrConflict,
		},
		{
			name: "an account of another workspace", status: domain.AccountActive,
			slug: "acme", email: "else@example.com", code: "admin.operator_unknown_account", kind: shared.ErrValidation,
		},
		{
			name: "no such address", status: domain.AccountActive,
			slug: "acme", email: "nobody@example.com", code: "admin.operator_unknown_account", kind: shared.ErrValidation,
		},
		{
			name: "a disabled account", status: domain.AccountDisabled,
			slug: "acme", email: "member@example.com", code: "admin.owner_cannot_act", kind: shared.ErrValidation,
		},
		{
			name: "an account without a membership", status: domain.AccountActive, outside: true,
			slug: "acme", email: "member@example.com", code: "admin.owner_cannot_act", kind: shared.ErrValidation,
		},
		{
			name: "a restricted account", status: domain.AccountRestricted,
			slug: "acme", email: "member@example.com", code: "admin.owner_cannot_act", kind: shared.ErrValidation,
		},
		{
			name: "an invitation never redeemed", status: domain.AccountInvited,
			slug: "acme", email: "member@example.com", code: "admin.owner_cannot_act", kind: shared.ErrValidation,
		},
		{
			name: "no such workspace", status: domain.AccountActive,
			slug: "nope", email: "member@example.com", code: "admin.tenant_not_found", kind: shared.ErrNotFound,
		},
		{
			name: "no address", status: domain.AccountActive,
			slug: "acme", email: " ", code: "admin.operator_incomplete", kind: shared.ErrValidation,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newGrantOwnerFixture(tc.status, tc.paths...)
			if tc.outside {
				f.handler.Members = memberRoles{}
			}

			err := f.handler.Execute(t.Context(), tc.slug, tc.email)
			if !errors.Is(err, tc.kind) || shared.AsError(err).DetailCode != tc.code {
				t.Fatalf("answered %v, want %s", err, tc.code)
			}
			if len(f.grants.grants) != 0 || len(f.audit.entries) != 0 || len(f.journal.entries) != 0 ||
				len(f.told.actors) != 0 {
				t.Errorf("a refusal changed something: grants %v, audit %v, journal %v, told %v",
					f.grants.grants, f.audit.entries, f.journal.entries, f.told.actors)
			}
		})
	}
}

// A service account is not a person: it cannot hold a workspace together.
func TestTheMachineMakesNoServiceAccountTheOwner(t *testing.T) {
	f := newGrantOwnerFixture(domain.AccountActive)
	book := f.handler.Accounts.(addressBook)
	book.accounts[0].Kind = domain.AccountServiceAccount

	err := f.handler.Execute(t.Context(), "acme", "member@example.com")
	if shared.AsError(err).DetailCode != "admin.owner_cannot_act" || len(f.grants.grants) != 0 {
		t.Fatalf("answered %v with grants %v, want admin.owner_cannot_act and none", err, f.grants.grants)
	}
}
