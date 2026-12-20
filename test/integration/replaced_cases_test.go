// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// UC-BAK-08 check 3, the cases' half: a case a rewind took is written as it stood - its state, its
// deadline, its extension and the reason it waited - and a held one moves on only from the state
// the caller compared. Neither reaches another workspace's case (backup-restore.md §8.5, rule 3).
func TestARewoundCaseIsWrittenAgainInItsOwnWorkspaceOnly(t *testing.T) {
	ctx := context.Background()
	here := seedSubject(ctx, t, "replaced-"+freshID(t).String()+"@example.org")
	elsewhere := seedSubject(ctx, t, "replaced-"+freshID(t).String()+"@example.org")

	refusal, err := domain.RefusalOf(domain.CodeErasureBlockedByRule, map[string]string{"rules": "2"}, created)
	if err != nil {
		t.Fatalf("refusal: %v", err)
	}
	day, err := domain.ParseDay("2026-09-02")
	if err != nil {
		t.Fatal(err)
	}
	lost := domain.Request{
		ID: freshID(t), Kind: domain.KindErasure, Status: domain.StatusBlocked,
		Scope: domain.ScopeTenant, SubjectAccountID: here.account, ErasureMode: domain.ModeAnonymize,
		ReceivedAt: created.Add(-48 * time.Hour), DueAt: created.Add(60 * 24 * time.Hour),
		OriginalDueAt: created.Add(28 * 24 * time.Hour), ExtensionReason: domain.ReasonComplexity,
		InformedOn: day, Notes: "asked by mail", Refusal: refusal,
	}

	var written bool
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		written, err = privacyRepo().InsertCase(ctx, lost)
		return err
	}); err != nil || !written {
		t.Fatalf("the workspace could not write its case: %v, %v", written, err)
	}
	if err := write(ctx, t, elsewhere.tenant, func(ctx context.Context) error {
		written, err = privacyRepo().InsertCase(ctx, lost)
		return err
	}); err != nil || written {
		t.Fatalf("another workspace wrote over the case: %v, %v", written, err)
	}

	var read domain.Request
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		read, err = privacyRepo().Find(ctx, lost.ID)
		return err
	}); err != nil {
		t.Fatalf("reading: %v", err)
	}
	if read.Status != domain.StatusBlocked || read.Refusal.Params["rules"] != 2 ||
		!read.OriginalDueAt.Equal(lost.OriginalDueAt) || read.InformedOn != day || !read.DueAt.Equal(lost.DueAt) {
		t.Errorf("written as %+v", read)
	}

	started := lost
	started.Status, started.Refusal = domain.StatusInProgress, domain.Refusal{}
	var moved bool
	if err := write(ctx, t, elsewhere.tenant, func(ctx context.Context) error {
		moved, err = privacyRepo().AdvanceCase(ctx, started, domain.StatusBlocked)
		return err
	}); err != nil || moved {
		t.Fatalf("another workspace moved the case: %v, %v", moved, err)
	}
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		moved, err = privacyRepo().AdvanceCase(ctx, started, domain.StatusReceived)
		return err
	}); err != nil || moved {
		t.Fatalf("a case moved from a state it does not stand in: %v, %v", moved, err)
	}
	if err := write(ctx, t, here.tenant, func(ctx context.Context) error {
		if moved, err = privacyRepo().AdvanceCase(ctx, started, domain.StatusBlocked); err != nil {
			return err
		}
		read, err = privacyRepo().Find(ctx, lost.ID)
		return err
	}); err != nil || !moved {
		t.Fatalf("the workspace could not move its case on: %v, %v", moved, err)
	}
	if read.Status != domain.StatusInProgress || !read.Refusal.IsZero() {
		t.Errorf("moved to %s with %+v", read.Status, read.Refusal)
	}
}

// UC-BAK-08 check 3, the cases' source: the cases one workspace received or moved after the
// recovery point, read from a database standing in for the cluster recovered to the end of the WAL
// archive - for that workspace only, as the application role and as a superuser. An erasure
// completed after the point is the erasures' re-run, and is left out; the workspace's own deletion
// is reported (backup-restore.md §8.5).
func TestTheCasesOfARewoundPeriodAreReadFromTheTemporaryCluster(t *testing.T) {
	ctx := context.Background()
	const name = "hubtask_recovered_cases"
	adminDSN, appDSN := recoveredCluster(ctx, t, name)
	cluster, err := pgxpool.New(ctx, adminDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer cluster.Close()

	point := created
	at := func(hours int) time.Time { return point.Add(time.Duration(hours) * time.Hour) }
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := cluster.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seeding the temporary cluster: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO tenant (id, slug, display_name, status) VALUES ($1, 'cases-a', 'A', 'PENDING_DELETION'),
	      ($2, 'cases-b', 'B', 'ACTIVE')`, tenantA.String(), tenantB.String())
	lost, waited, finished, before, erased, theirs := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	caseOf := func(tenant, id shared.ID, kind, status string, received time.Time, completed, refused any) {
		t.Helper()
		exec(`INSERT INTO data_subject_request
		        (id, tenant_id, subject_email, kind, status, received_at, due_at, completed_at,
		         refusal_code, refusal_params, refused_at)
		      VALUES ($1, $2, 'someone@example.org', $3, $4, $5, $5::timestamptz + interval '30 days', $6,
		              CASE WHEN $7::timestamptz IS NULL THEN NULL ELSE 'privacy.erasure_gave_up' END,
		              CASE WHEN $7::timestamptz IS NULL THEN NULL ELSE '{}'::jsonb END, $7)`,
			id.String(), tenant.String(), kind, status, received, completed, refused)
	}
	caseOf(tenantA, lost, "ACCESS", "IN_PROGRESS", at(1), nil, nil)
	caseOf(tenantA, waited, "ERASURE", "BLOCKED", at(-5), nil, at(2))
	caseOf(tenantA, finished, "PORTABILITY", "COMPLETED", at(-5), at(3), nil)
	caseOf(tenantA, before, "ACCESS", "COMPLETED", at(-5), at(-1), nil)
	caseOf(tenantA, erased, "ERASURE", "COMPLETED", at(1), at(4), nil)
	caseOf(tenantB, theirs, "ACCESS", "IN_PROGRESS", at(1), nil, nil)

	for role, dsn := range map[string]string{"application role": appDSN, "superuser": adminDSN} {
		t.Run(role, func(t *testing.T) {
			read, err := postgres.ReadRecoveredCases(ctx, dsn, tenantA, point, time.Minute)
			if err != nil {
				t.Fatalf("reading: %v", err)
			}
			var ids []shared.ID
			for _, request := range read.Cases {
				ids = append(ids, request.ID)
			}
			want := map[shared.ID]bool{lost: true, waited: true, finished: true}
			if len(ids) != len(want) {
				t.Fatalf("read %v, want %v", ids, want)
			}
			for _, id := range ids {
				if !want[id] {
					t.Errorf("read %s, which the rewind did not take", id)
				}
			}
			for _, request := range read.Cases {
				if request.ID == waited && request.Refusal.Code != "privacy.erasure_gave_up" {
					t.Errorf("the waiting case lost its reason: %+v", request.Refusal)
				}
			}
			if read.Deletion != "PENDING_DELETION" {
				t.Errorf("deletion %q", read.Deletion)
			}
		})
	}
}
