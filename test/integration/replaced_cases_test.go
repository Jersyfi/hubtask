// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/privacy"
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
