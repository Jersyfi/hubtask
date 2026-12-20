// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"

	adminservice "github.com/Jersyfi/hubtask/core/application/service/admin"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// UC-INS-03 check 6 against PostgreSQL and as the app role: a workspace whose only owner was
// erased - the account an applied erasure leaves, ANONYMIZED and still holding OWNER - gets an
// active member as its owner from the machine, in its trail, the journal and the platform's feed
// as the machine's; another workspace's account is not found, an account of the workspace that
// holds no role in it is refused, and a second grant is refused because an owner who counts now
// exists.
func TestTheMachineGivesAnOwnerlessWorkspaceAnOwner(t *testing.T) {
	ctx := context.Background()
	admin := adminPool(ctx, t)
	uow := postgres.NewUnitOfWork(appPool(ctx, t))

	tenant, neighbour := seedWorkspace(ctx, t, "ownerless"), seedWorkspace(ctx, t, "neighbour")
	erased, member, stranger, outsider := freshID(t), freshID(t), freshID(t), freshID(t)
	digits := strings.ReplaceAll(member.String(), "-", "")
	memberAddress := "mia-" + digits + "@example.org"
	strangerAddress := "sam-" + digits + "@example.org"
	outsiderAddress := "noa-" + digits + "@example.org"
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO account (id, tenant_id, email, display_name, status)
		  VALUES ($1, $2, NULL, 'Erased', 'ANONYMIZED')`, []any{erased.String(), tenant.String()}},
		{`INSERT INTO account (id, tenant_id, email, display_name, status) VALUES ($1, $2, $3, 'Mia', 'ACTIVE')`,
			[]any{member.String(), tenant.String(), memberAddress}},
		{`INSERT INTO account (id, tenant_id, email, display_name, status) VALUES ($1, $2, $3, 'Sam', 'ACTIVE')`,
			[]any{stranger.String(), neighbour.String(), strangerAddress}},
		{`INSERT INTO account (id, tenant_id, email, display_name, status) VALUES ($1, $2, $3, 'Noa', 'ACTIVE')`,
			[]any{outsider.String(), tenant.String(), outsiderAddress}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, role) VALUES ($1, $2, $3, 'TENANT', 'OWNER')`,
			[]any{freshID(t).String(), tenant.String(), erased.String()}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, role) VALUES ($1, $2, $3, 'TENANT', 'MEMBER')`,
			[]any{freshID(t).String(), tenant.String(), member.String()}},
	} {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding: %v\n%s", err, statement.sql)
		}
	}
	var slug string
	if err := admin.QueryRow(ctx, `SELECT slug FROM tenant WHERE id = $1`, tenant.String()).Scan(&slug); err != nil {
		t.Fatalf("reading the short name: %v", err)
	}

	tenants := postgres.NewAdminTenantRepository()
	grants := postgres.NewMembershipGrantRepository(pageCursors())
	machine := adminservice.GrantOwnerFromMachine{
		Workspaces: adminservice.RecoverWorkspace{Tenants: tenants, UnitOfWork: uow},
		Accounts:   postgres.NewAccountRepository(), Members: postgres.NewMembershipRepository(),
		Owners: grants, Grants: grants,
		Audit: postgres.NewAuditSink(generator{t}), Journal: postgres.NewInstanceJournal(pageCursors()),
		Platform: platformRecorder(generator{t}), UnitOfWork: uow, Clock: systemClock{}, IDs: generator{t},
	}
	start := lastPlatformNumber(ctx, t)

	if err := machine.Execute(ctx, slug, strangerAddress); shared.AsError(err).DetailCode != "admin.operator_unknown_account" {
		t.Errorf("another workspace's account answered %v, want admin.operator_unknown_account", err)
	}
	if err := machine.Execute(ctx, slug, outsiderAddress); err == nil || shared.AsError(err).DetailCode != "admin.owner_cannot_act" {
		t.Errorf("an account without a role in the workspace answered %v, want admin.owner_cannot_act", err)
	}
	if err := machine.Execute(ctx, slug, strings.ToUpper(memberAddress)); err != nil {
		t.Fatalf("granting: %v", err)
	}

	var owners int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM membership WHERE tenant_id = $1 AND account_id = $2
		AND scope_type = 'TENANT' AND role = 'OWNER'`, tenant.String(), member.String()).Scan(&owners); err != nil || owners != 1 {
		t.Errorf("the member holds OWNER %d times (%v), want once", owners, err)
	}
	var trail, journalled int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM audit_log WHERE tenant_id = $1 AND action = 'membership.granted'
		AND actor_type = 'SYSTEM' AND actor_id IS NULL AND actor_label = 'machine'`,
		tenant.String()).Scan(&trail); err != nil || trail != 1 {
		t.Errorf("the trail holds %d grants by the machine (%v), want 1", trail, err)
	}
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM instance_event WHERE tenant_id = $1
		AND action = 'instance.owner_granted' AND actor_label = 'machine' AND tenant_slug = $2
		AND details->>'account_id' = $3 AND details::text NOT LIKE '%@%'`,
		tenant.String(), slug, member.String()).Scan(&journalled); err != nil || journalled != 1 {
		t.Errorf("the journal holds %d owner grants by the machine without the address (%v), want 1", journalled, err)
	}
	told := 0
	for _, e := range platformEventsOf(ctx, t, uow, start, tenant, neighbour) {
		if e.Envelope.Type == event.WorkspaceOwnerChanged && e.Envelope.TenantID == tenant {
			told++
		}
	}
	if told != 1 {
		t.Errorf("the feed holds %d owner_changed for the workspace, want 1", told)
	}

	if err := machine.Execute(ctx, slug, memberAddress); shared.AsError(err).DetailCode != "admin.workspace_has_owner" {
		t.Errorf("a second grant answered %v, want admin.workspace_has_owner", err)
	}
}

// Today a role at any scope makes an account a member the machine may name the owner: a guest of
// one collection is one, as an auditor is. Pinned so that a narrower rule, the workspace's own
// roles from member up, changes this answer visibly.
func TestAGuestOfOneCollectionCountsAsAMember(t *testing.T) {
	ctx := context.Background()
	admin := adminPool(ctx, t)
	uow := postgres.NewUnitOfWork(appPool(ctx, t))
	tenant := seedWorkspace(ctx, t, "guestonly")
	guest := freshID(t)
	for _, statement := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO account (id, tenant_id, email, display_name, status) VALUES ($1, $2, $3, 'Gil', 'ACTIVE')`,
			[]any{guest.String(), tenant.String(), "gil-" + strings.ReplaceAll(guest.String(), "-", "") + "@example.org"}},
		{`INSERT INTO membership (id, tenant_id, account_id, scope_type, scope_id, role)
		  VALUES ($1, $2, $3, 'COLLECTION', $4, 'GUEST')`,
			[]any{freshID(t).String(), tenant.String(), guest.String(), freshID(t).String()}},
	} {
		if _, err := admin.Exec(ctx, statement.sql, statement.args...); err != nil {
			t.Fatalf("seeding: %v\n%s", err, statement.sql)
		}
	}
	var held bool
	err := uow.Within(ctx, persistence.Scope{TenantID: tenant}, func(ctx context.Context) error {
		var err error
		held, err = postgres.NewMembershipRepository().HoldsAny(ctx, guest)
		return err
	})
	if err != nil || !held {
		t.Errorf("a guest of one collection holds a role: %v (%v), want true", held, err)
	}
}
