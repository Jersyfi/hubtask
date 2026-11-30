// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/identity"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	identityservice "github.com/Jersyfi/hubtask/core/application/service/identity"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/text"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// freshEmail keeps the tests independent of each other: the address is unique per tenant, and a
// suite that reused one would pass or fail depending on what ran before it.
func freshEmail(t *testing.T) string {
	t.Helper()
	return freshID(t).String() + "@example.org"
}

func invitedIn(t *testing.T, tenant shared.ID) identity.Account {
	t.Helper()
	account, err := identity.Invite(freshID(t), tenant, freshEmail(t), "Anna", nil, nil)
	if err != nil {
		t.Fatalf("building the account: %v", err)
	}
	if err := write(context.Background(), t, tenant, func(ctx context.Context) error {
		return postgres.NewAccountRepository().Insert(ctx, account)
	}); err != nil {
		t.Fatalf("writing the account: %v", err)
	}
	return account
}

func TestAnAccountIsFoundByIdentifierAndByAddress(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	var byID, byEmail identity.Account
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		accounts := postgres.NewAccountRepository()
		var err error
		if byID, err = accounts.Find(ctx, account.ID); err != nil {
			return err
		}
		// Upper case on the way in: the index compares lower case, and so must the lookup.
		byEmail, err = accounts.FindByEmail(ctx, account.Email)
		return err
	}); err != nil {
		t.Fatalf("reading the account: %v", err)
	}

	if byID.Email != account.Email || byID.Status != identity.AccountInvited {
		t.Errorf("read %+v, want the invited account", byID)
	}
	// The round trip carries the workspace: an account rebuilt without it builds trail entries the
	// sink refuses, which rolled back *New codes* and the connection by mail on every real server.
	if byID.TenantID != tenantA || byEmail.TenantID != tenantA {
		t.Errorf("read back in workspace %q and %q, want %q", byID.TenantID, byEmail.TenantID, tenantA)
	}
	if byEmail.ID != account.ID {
		t.Errorf("the address found %s, want %s", byEmail.ID, account.ID)
	}
}

// The cross-tenant negative test for the account repository: neither lookup reaches another
// tenant's account, and the answer is "not found" rather than "forbidden" - anything else confirms
// that it exists (multi-tenancy.md §2).
func TestAnAccountOfAnotherTenantIsNotFound(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := postgres.NewAccountRepository().Find(ctx, account.ID)
		return err
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("finding by identifier across tenants: %v, want not found", err)
	}

	err = write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := postgres.NewAccountRepository().FindByEmail(ctx, account.Email)
		return err
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("finding by address across tenants: %v, want not found", err)
	}
}

// The same address in two tenants is two people, and both are allowed. The uniqueness is per
// tenant, which is what makes a workspace a boundary rather than a namespace.
func TestTheSameAddressCanExistInTwoTenants(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	address := freshEmail(t)

	for _, tenant := range []shared.ID{tenantA, tenantB} {
		account, err := identity.Invite(freshID(t), tenant, address, "Anna", nil, nil)
		if err != nil {
			t.Fatalf("building: %v", err)
		}
		if err := write(ctx, t, tenant, func(ctx context.Context) error {
			return postgres.NewAccountRepository().Insert(ctx, account)
		}); err != nil {
			t.Fatalf("writing into %s: %v", tenant, err)
		}
	}
}

// Twice in one tenant is one person invited twice, and the index says so.
func TestTheSameAddressTwiceInOneTenantIsAConflict(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	first := invitedIn(t, tenantA)

	second, err := identity.Invite(freshID(t), tenantA, first.Email, "Anna again", nil, nil)
	if err != nil {
		t.Fatalf("building: %v", err)
	}
	err = write(ctx, t, tenantA, func(ctx context.Context) error {
		return postgres.NewAccountRepository().Insert(ctx, second)
	})

	if !errors.Is(err, shared.ErrConflict) || shared.AsError(err).DetailCode != "accounts.email_taken" {
		t.Fatalf("error %v, want a conflict naming the address", err)
	}
}

// Two hubs hidden in the sidebar: identifiers only, which the account keeps whether or not the hub
// is still there.
const (
	hiddenHub      = "01a0e2e0-0000-7000-8000-000000000101"
	otherHiddenHub = "01a0e2e0-0000-7000-8000-000000000102"
)

func TestPreferencesAreWrittenAndReadBack(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	updated, err := account.WithPreferences(identity.Preferences{
		Locale: "de-AT", TimeZone: "Europe/Vienna", WeekStart: "MONDAY",
		Celebrations: "false", OnboardingCompletedAt: "2026-09-17T08:00:00Z",
		ProductsSeen: []string{"SERVICE_DESK", "TIME"},
		Nav: identity.NavPreferences{
			Products: []string{"TIME", "PLANNING"}, ProductsHidden: []string{"AGENTS"},
			HubsHidden: []string{hiddenHub, otherHiddenHub}, HubsOrder: "NAME", ContentsMode: "RECENT",
		},
		Today: identity.TodaySections{Order: []string{"TIME", "OVERDUE"}, Hidden: []string{"INBOX", "RECENT"}},
	})
	if err != nil {
		t.Fatalf("applying: %v", err)
	}

	var read identity.Account
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		accounts := postgres.NewAccountRepository()
		if err := accounts.UpdatePreferences(ctx, updated, created); err != nil {
			return err
		}
		read, err = accounts.Find(ctx, account.ID)
		return err
	}); err != nil {
		t.Fatalf("writing the preferences: %v", err)
	}

	if read.Locale != "de-AT" || read.TimeZone != "Europe/Vienna" || read.WeekStart != "MONDAY" {
		t.Errorf("read back %+v", read)
	}
	// The moments: a switch and an instant, read back in their own types.
	if read.Celebrations == nil || *read.Celebrations {
		t.Errorf("celebrations read back %v, want false", read.Celebrations)
	}
	if read.OnboardingCompletedAt == nil || !read.OnboardingCompletedAt.Equal(time.Date(2026, 9, 17, 8, 0, 0, 0, time.UTC)) {
		t.Errorf("onboarding completed at read back %v", read.OnboardingCompletedAt)
	}
	if strings.Join(read.ProductsSeen, ",") != "SERVICE_DESK,TIME" {
		t.Errorf("products seen read back %v", read.ProductsSeen)
	}
	// The sidebar's preferences, which another device reads back (navigation concept §7.5).
	nav := read.Nav
	if strings.Join(nav.Products, ",") != "TIME,PLANNING" || strings.Join(nav.ProductsHidden, ",") != "AGENTS" ||
		strings.Join(nav.HubsHidden, ",") != hiddenHub+","+otherHiddenHub || nav.HubsOrder != "NAME" || nav.ContentsMode != "RECENT" {
		t.Errorf("the sidebar's preferences read back %+v", nav)
	}
	// Today's sections, which another device reads back too (work-surface concept E-17).
	if strings.Join(read.Today.Order, ",") != "TIME,OVERDUE" || strings.Join(read.Today.Hidden, ",") != "INBOX,RECENT" {
		t.Errorf("Today's sections read back %+v", read.Today)
	}

	// Cleared: both columns back to NULL, which is the default and "the tour has not been taken".
	cleared, err := read.WithPreferences(identity.Preferences{Locale: "de-AT", TimeZone: "Europe/Vienna", WeekStart: "MONDAY"})
	if err != nil {
		t.Fatalf("clearing: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		accounts := postgres.NewAccountRepository()
		if err := accounts.UpdatePreferences(ctx, cleared, created); err != nil {
			return err
		}
		read, err = accounts.Find(ctx, account.ID)
		return err
	}); err != nil {
		t.Fatalf("clearing the moments: %v", err)
	}
	if read.Celebrations != nil || read.OnboardingCompletedAt != nil || len(read.ProductsSeen) != 0 || len(read.Nav.HubsHidden) != 0 || read.Nav.HubsOrder != "" ||
		len(read.Today.Order) != 0 || len(read.Today.Hidden) != 0 {
		t.Errorf("after clearing, read back celebrations %v, completed at %v, products seen %v", read.Celebrations, read.OnboardingCompletedAt, read.ProductsSeen)
	}
}

// Every module has a home or a hub's row once Insight has its own place, so the products a person
// has seen, orders and hides in the sidebar may name all eleven.
func TestTheProductListsHoldEveryModule(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)
	every := []string{"WORKFLOWS", "PLANNING", "KNOWLEDGE", "POSTS", "WHITEBOARD", "SERVICE_DESK", "ASSETS", "TIME", "GOALS", "INSIGHT", "AGENTS"}
	updated, err := account.WithPreferences(identity.Preferences{
		ProductsSeen: every,
		Nav:          identity.NavPreferences{Products: every, ProductsHidden: every},
	})
	if err != nil {
		t.Fatalf("applying: %v", err)
	}
	var read identity.Account
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		accounts := postgres.NewAccountRepository()
		if err := accounts.UpdatePreferences(ctx, updated, created); err != nil {
			return err
		}
		read, err = accounts.Find(ctx, account.ID)
		return err
	}); err != nil {
		t.Fatalf("writing every module: %v", err)
	}
	if len(read.ProductsSeen) != 11 || len(read.Nav.Products) != 11 || len(read.Nav.ProductsHidden) != 11 {
		t.Errorf("read back %d seen, %d ordered, %d hidden; want eleven each", len(read.ProductsSeen), len(read.Nav.Products), len(read.Nav.ProductsHidden))
	}
}

// The cross-tenant negative test for the write: another tenant's account cannot be changed, and
// the caller is told nothing was there rather than that it succeeded.
func TestPreferencesOfAnotherTenantCannotBeWritten(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	updated, err := account.WithPreferences(identity.Preferences{
		Locale: "nl", Nav: identity.NavPreferences{HubsHidden: []string{hiddenHub}},
		Today: identity.TodaySections{Hidden: []string{"OVERDUE"}},
	})
	if err != nil {
		t.Fatalf("applying: %v", err)
	}

	err = write(ctx, t, tenantB, func(ctx context.Context) error {
		return postgres.NewAccountRepository().UpdatePreferences(ctx, updated, created)
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("error %v, want not found", err)
	}

	var read identity.Account
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		read, err = postgres.NewAccountRepository().Find(ctx, account.ID)
		return err
	}); err != nil {
		t.Fatalf("reading back: %v", err)
	}
	if read.Locale != "" || len(read.Nav.HubsHidden) != 0 || len(read.Today.Hidden) != 0 {
		t.Errorf("tenant B changed tenant A's locale to %q, its hidden hubs to %v and Today's hidden sections to %v", read.Locale, read.Nav.HubsHidden, read.Today.Hidden)
	}
}

// A rename writes the name and leaves every other column; another tenant's account is not found
// and keeps its name (the cross-tenant negative test of Rename).
func TestARenameWritesTheNameAndStaysInItsTenant(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	renamed, err := account.WithDisplayName("Anna Renamed", nil)
	if err != nil {
		t.Fatalf("applying: %v", err)
	}

	err = write(ctx, t, tenantB, func(ctx context.Context) error {
		return postgres.NewAccountRepository().Rename(ctx, renamed, created)
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("from tenant B: error %v, want not found", err)
	}

	var read identity.Account
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		accounts := postgres.NewAccountRepository()
		if err := accounts.Rename(ctx, renamed, created); err != nil {
			return err
		}
		read, err = accounts.Find(ctx, account.ID)
		return err
	}); err != nil {
		t.Fatalf("renaming: %v", err)
	}
	if read.DisplayName != "Anna Renamed" || read.Email != account.Email || read.Status != account.Status {
		t.Errorf("read back %+v", read)
	}
}

// The cross-tenant negative test of reading the own account, about the use case rather than the
// repository.
//
// `TestAnAccountOfAnotherTenantIsNotFound` above proves `Accounts.Find` respects the boundary.
// This proves the thing a client actually calls does: `GetOwnAccount` performs no permission check
// of its own by design - the row is the caller's by definition - so the *only* thing standing
// between a token of tenant B and an account of tenant A is the scope the unit of work opens
// (ADR-0010). A regression that dropped `PersistenceScope` for a bare pool would pass every unit
// test in the package and fail here.
func TestOwnAccountOfAnotherTenantDoesNotResolve(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	// One unit of work for both halves: a helper per call opens a pool per call, and a handful of
	// those exhausts PostgreSQL's connection slots.
	handler := identityservice.GetOwnAccount{
		Accounts:   postgres.NewAccountRepository(),
		UnitOfWork: postgres.NewUnitOfWork(appPool(ctx, t)),
	}

	// The same account id, carried by an actor whose tenant is the other one. This is what a
	// stolen or misrouted token looks like from the inside.
	foreign := ownAccountActor(tenantB, account.ID)
	if _, err := handler.Execute(ctx, foreign); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("error = %v, want not found - an account of another tenant must not resolve", err)
	}

	// And the same call from the account's own tenant does answer, so the test above is about the
	// boundary rather than about a handler that never works.
	own, err := handler.Execute(ctx, ownAccountActor(tenantA, account.ID))
	if err != nil {
		t.Fatalf("reading the own account: %v", err)
	}
	if own.ID != account.ID {
		t.Errorf("account = %s, want %s", own.ID, account.ID)
	}
}

func ownAccountActor(tenant, accountID shared.ID) appshared.ActorContext {
	return appshared.ActorContext{
		Kind: appshared.ActorUser, TenantID: tenant, AccountID: accountID,
		AccountName: "Anna", Scopes: []string{"accounts:read"},
	}
}

func groupIn(t *testing.T, tenant shared.ID) identity.Group {
	t.Helper()
	group, err := identity.NewGroup(identity.NewGroupInput{
		ID: freshID(t), TenantID: tenant, Name: freshName(t),
	})
	if err != nil {
		t.Fatalf("building the group: %v", err)
	}
	if err := write(context.Background(), t, tenant, func(ctx context.Context) error {
		return postgres.NewGroupRepository(pageCursors()).Insert(ctx, group)
	}); err != nil {
		t.Fatalf("writing the group: %v", err)
	}
	return group
}

func TestAGroupKeepsItsMembersAndItsVersion(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	group := groupIn(t, tenantA)
	member := invitedIn(t, tenantA)

	var members []shared.ID
	var read identity.Group
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		groups := postgres.NewGroupRepository(pageCursors())
		if err := groups.AddMember(ctx, group.ID, member.ID); err != nil {
			return err
		}
		// Idempotent: a retried request is not a second membership.
		if err := groups.AddMember(ctx, group.ID, member.ID); err != nil {
			return err
		}
		var err error
		if members, err = groups.Members(ctx, group.ID); err != nil {
			return err
		}
		read, err = groups.Find(ctx, group.ID)
		return err
	}); err != nil {
		t.Fatalf("working with the group: %v", err)
	}

	if len(members) != 1 || members[0] != member.ID {
		t.Errorf("members %v, want exactly the one added twice", members)
	}
	if read.Version != 1 {
		t.Errorf("version %d, want 1", read.Version)
	}
	// The workspace travels with the row: the trail entry of a rename or a deletion is written
	// under it, and an entry without one is refused (audit.entry_incomplete).
	if read.TenantID != tenantA {
		t.Errorf("workspace %q, want %q", read.TenantID, tenantA)
	}
}

// Optimistic locking against the real row: the second writer of two loses cleanly.
func TestAGroupUpdateWithAStaleVersionIsRefused(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	group := groupIn(t, tenantA)

	renamed, err := group.Rename(freshName(t), text.Composing{})
	if err != nil {
		t.Fatalf("renaming: %v", err)
	}

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return postgres.NewGroupRepository(pageCursors()).Update(ctx, renamed, 1)
	}); err != nil {
		t.Fatalf("the first update: %v", err)
	}

	err = write(ctx, t, tenantA, func(ctx context.Context) error {
		return postgres.NewGroupRepository(pageCursors()).Update(ctx, renamed, 1)
	})
	if !errors.Is(err, shared.ErrVersionConflict) {
		t.Fatalf("the second update: %v, want a version conflict", err)
	}
}

// The cross-tenant negative test for the group repository: not readable, not writable, not
// deletable from another tenant.
func TestAGroupOfAnotherTenantIsUnreachable(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	group := groupIn(t, tenantA)

	err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := postgres.NewGroupRepository(pageCursors()).Find(ctx, group.ID)
		return err
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("reading across tenants: %v, want not found", err)
	}

	renamed, _ := group.Rename("taken over", text.Composing{})
	err = write(ctx, t, tenantB, func(ctx context.Context) error {
		return postgres.NewGroupRepository(pageCursors()).Update(ctx, renamed, 1)
	})
	if !errors.Is(err, shared.ErrVersionConflict) {
		t.Errorf("writing across tenants: %v, want the update to match nothing", err)
	}

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return postgres.NewGroupRepository(pageCursors()).Delete(ctx, group.ID)
	}); err != nil {
		t.Fatalf("deleting across tenants reported an error rather than deleting nothing: %v", err)
	}

	var survived identity.Group
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		survived, err = postgres.NewGroupRepository(pageCursors()).Find(ctx, group.ID)
		return err
	}); err != nil {
		t.Fatalf("the group did not survive tenant B's attempts: %v", err)
	}
	if survived.Name != group.Name {
		t.Errorf("the group is now named %q - tenant B changed it", survived.Name)
	}
}

func TestAMembershipIsGrantedFoundAndRevoked(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	grant, err := identity.NewGrant(freshID(t), tenantA, account.ID, "",
		identity.TenantScope(), identity.RoleMember)
	if err != nil {
		t.Fatalf("building the grant: %v", err)
	}

	var found identity.Grant
	var removed bool
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		grants := postgres.NewMembershipGrantRepository(pageCursors())
		if _, _, err := grants.Grant(ctx, grant); err != nil {
			return err
		}
		// Idempotent: the same grant twice is one membership.
		if _, _, err := grants.Grant(ctx, grant); err != nil {
			return err
		}
		var err error
		if found, err = grants.Find(ctx, grant.ID); err != nil {
			return err
		}
		removed, err = grants.Revoke(ctx, grant.ID)
		return err
	}); err != nil {
		t.Fatalf("working with the membership: %v", err)
	}

	if found.Role != identity.RoleMember || found.AccountID != account.ID {
		t.Errorf("found %+v", found)
	}
	// The tenant is a column the statement could leave out and row level security would not
	// notice: it bounds the read either way. The grant read back is what the revocation writes
	// its audit entry from, and an entry without a tenant is refused by the port - so revoking a
	// real membership would answer 500 with nothing in the log.
	if found.TenantID != tenantA {
		t.Errorf("the grant came back without its tenant: %+v", found)
	}
	if !removed {
		t.Error("the revocation reported that nothing was there")
	}
}

// The use case, not the repository: with the real audit sink behind it, which is what turns a
// missing column into a 500. The grant is read in one transaction and the entry is written from
// what came back, so a repository that answers a grant without its tenant produces an entry the
// port refuses - and the caller sees `internal` on a membership that plainly exists.
func TestRevokingAMembershipRemovesItAndRecordsIt(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	account := invitedIn(t, tenantA)

	grant, err := identity.NewGrant(freshID(t), tenantA, account.ID, "",
		identity.TenantScope(), identity.RoleMember)
	if err != nil {
		t.Fatalf("building the grant: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, _, err := postgres.NewMembershipGrantRepository(pageCursors()).Grant(ctx, grant)
		return err
	}); err != nil {
		t.Fatalf("granting: %v", err)
	}

	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	fixed := portclock.Fixed(created)
	sink := postgres.NewAuditSink(clockadapter.NewUUIDv7(fixed))
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(),
		UnitOfWork:  unitOfWork,
		Audit:       sink,
		Clock:       fixed,
	}
	revoke := identityservice.RevokeMembership{
		Grants:      postgres.NewMembershipGrantRepository(pageCursors()),
		Authorizer:  authorizer,
		Revocations: revocationsFor(t, authorizer),
		Audit:       sink, UnitOfWork: unitOfWork, Clock: fixed,
	}

	if err := revoke.Execute(ctx, memberAdministrator(tenantA, authorA),
		identityservice.RevokeMembershipCommand{MembershipID: grant.ID}); err != nil {
		t.Fatalf("revoking a membership that exists: %v", err)
	}

	if rows := countIn(ctx, t,
		`SELECT count(*) FROM membership WHERE id = $1`, grant.ID.String()); rows != 0 {
		t.Errorf("the membership is still there")
	}
	if rows := countIn(ctx, t,
		`SELECT count(*) FROM audit_log WHERE target_id = $1 AND action = 'membership.revoked'`,
		grant.ID.String()); rows != 1 {
		t.Errorf("%d audit entries for the revocation, want 1", rows)
	}
}

// The actor the membership operations ask for: an administrator of the workspace, with the token
// scope those use cases declare.
func memberAdministrator(tenant, account shared.ID) appshared.ActorContext {
	actor := administrator(tenant, account)
	actor.Scopes = []string{"members:write", "members:read"}
	return actor
}

// A granted membership takes effect on the next request, and a revoked one stops applying - read
// through the resolution the authorisation service uses, which is what the acceptance asks.
func TestAGrantTakesEffectAndARevocationEndsIt(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)
	path := []identity.Scope{identity.TenantScope()}

	grant, err := identity.NewGrant(freshID(t), tenantA, account.ID, "",
		identity.TenantScope(), identity.RoleAdmin)
	if err != nil {
		t.Fatalf("building: %v", err)
	}

	var before, during, after []identity.Membership
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		memberships := postgres.NewMembershipRepository()
		grants := postgres.NewMembershipGrantRepository(pageCursors())

		var err error
		if before, err = memberships.Along(ctx, account.ID, path); err != nil {
			return err
		}
		if _, _, err := grants.Grant(ctx, grant); err != nil {
			return err
		}
		if during, err = memberships.Along(ctx, account.ID, path); err != nil {
			return err
		}
		if _, err := grants.Revoke(ctx, grant.ID); err != nil {
			return err
		}
		after, err = memberships.Along(ctx, account.ID, path)
		return err
	}); err != nil {
		t.Fatalf("granting and revoking: %v", err)
	}

	if len(before) != 0 {
		t.Errorf("the account held %v before anything was granted", before)
	}
	if len(during) != 1 || during[0].Role != identity.RoleAdmin {
		t.Errorf("after the grant the account holds %v, want the role", during)
	}
	if len(after) != 0 {
		t.Errorf("after the revocation the account still holds %v", after)
	}
}

// A right held through a group reaches the resolution as the account's own, which is the rule the
// whole group mechanism rests on.
func TestARoleHeldThroughAGroupReachesTheAccount(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)
	group := groupIn(t, tenantA)

	grant, err := identity.NewGrant(freshID(t), tenantA, "", group.ID,
		identity.TenantScope(), identity.RoleViewer)
	if err != nil {
		t.Fatalf("building: %v", err)
	}

	var held []identity.Membership
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := postgres.NewGroupRepository(pageCursors()).AddMember(ctx, group.ID, account.ID); err != nil {
			return err
		}
		if _, _, err := postgres.NewMembershipGrantRepository(pageCursors()).Grant(ctx, grant); err != nil {
			return err
		}
		var err error
		held, err = postgres.NewMembershipRepository().
			Along(ctx, account.ID, []identity.Scope{identity.TenantScope()})
		return err
	}); err != nil {
		t.Fatalf("granting through the group: %v", err)
	}

	if len(held) != 1 || held[0].Role != identity.RoleViewer {
		t.Errorf("the account holds %v, want the role its group was given", held)
	}
}

// The cross-tenant negative test for the membership write side.
func TestAMembershipOfAnotherTenantIsUnreachable(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)

	grant, err := identity.NewGrant(freshID(t), tenantA, account.ID, "",
		identity.TenantScope(), identity.RoleOwner)
	if err != nil {
		t.Fatalf("building: %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, _, err := postgres.NewMembershipGrantRepository(pageCursors()).Grant(ctx, grant)
		return err
	}); err != nil {
		t.Fatalf("granting: %v", err)
	}

	err = write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := postgres.NewMembershipGrantRepository(pageCursors()).Find(ctx, grant.ID)
		return err
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("reading across tenants: %v, want not found", err)
	}

	var removed bool
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		var err error
		removed, err = postgres.NewMembershipGrantRepository(pageCursors()).Revoke(ctx, grant.ID)
		return err
	}); err != nil {
		t.Fatalf("revoking across tenants: %v", err)
	}
	if removed {
		t.Fatal("tenant B revoked tenant A's membership")
	}

	var held []identity.Membership
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		held, err = postgres.NewMembershipRepository().
			Along(ctx, account.ID, []identity.Scope{identity.TenantScope()})
		return err
	}); err != nil {
		t.Fatalf("reading back: %v", err)
	}
	if len(held) != 1 {
		t.Errorf("the account holds %v after tenant B's attempt, want its role intact", held)
	}
}

// Deleting a group takes the memberships it granted with it - one statement rather than three that
// could half-run - and leaves what its members hold in their own right.
func TestDeletingAGroupTakesItsMembershipsAndNothingElse(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	account := invitedIn(t, tenantA)
	group := groupIn(t, tenantA)

	throughGroup, err := identity.NewGrant(freshID(t), tenantA, "", group.ID,
		identity.TenantScope(), identity.RoleViewer)
	if err != nil {
		t.Fatalf("building: %v", err)
	}
	ownRight, err := identity.NewGrant(freshID(t), tenantA, account.ID, "",
		identity.TenantScope(), identity.RoleGuest)
	if err != nil {
		t.Fatalf("building: %v", err)
	}

	var held []identity.Membership
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		groups := postgres.NewGroupRepository(pageCursors())
		grants := postgres.NewMembershipGrantRepository(pageCursors())

		if err := groups.AddMember(ctx, group.ID, account.ID); err != nil {
			return err
		}
		if _, _, err := grants.Grant(ctx, throughGroup); err != nil {
			return err
		}
		if _, _, err := grants.Grant(ctx, ownRight); err != nil {
			return err
		}
		if err := groups.Delete(ctx, group.ID); err != nil {
			return err
		}
		var err error
		held, err = postgres.NewMembershipRepository().
			Along(ctx, account.ID, []identity.Scope{identity.TenantScope()})
		return err
	}); err != nil {
		t.Fatalf("deleting the group: %v", err)
	}

	if len(held) != 1 || held[0].Role != identity.RoleGuest {
		t.Errorf("the account holds %v, want only what it holds in its own right", held)
	}
}

var (
	_ repository.Accounts         = postgres.NewAccountRepository()
	_ repository.Groups           = postgres.NewGroupRepository(pageCursors())
	_ repository.MembershipGrants = postgres.NewMembershipGrantRepository(pageCursors())
)
