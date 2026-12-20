// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// An entry that holds a copy of a file answers that copy (migration 0501), so an attach of the
// file again copies nothing; a file it holds no copy of answers none, and another workspace's
// question sees no entry of this one.
func TestAnEntryAnswersTheCopyOfAFileItHolds(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	_, collection := hubWithCollection(ctx, t, tenantA, authorA)
	task := seedTask(ctx, t, tenantA, authorA, collection)
	source := boardUpload(ctx, t, tenantA, authorA)
	other := boardUpload(ctx, t, tenantA, authorA)
	copied := media.Object{
		ID: freshID(t), TenantID: tenantA, StorageKey: "media/copy", FileName: "plan.docx",
		ByteSize: 64, Usage: media.UsageAttachment, Status: media.StatusReady,
		CreatedBy: authorA, CreatedAt: created, CopiedFrom: source,
		ContentType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := mediaRepo().Insert(ctx, copied); err != nil {
			return err
		}
		_, err := mediaRepo().Add(ctx, task, copied.ID, shared.HLC{})
		return err
	}); err != nil {
		t.Fatalf("seeding the copy: %v", err)
	}

	for name, tc := range map[string]struct {
		tenant shared.ID
		source shared.ID
		want   shared.ID
	}{
		"the copied file":        {tenantA, source, copied.ID},
		"a file not copied":      {tenantA, other, ""},
		"from another workspace": {tenantB, source, ""},
	} {
		if err := read(ctx, t, tc.tenant, func(ctx context.Context) error {
			got, found, err := mediaRepo().CopyHeld(ctx, task, tc.source)
			if err != nil || got != tc.want || found != (tc.want != "") {
				t.Errorf("%s: %q, %v, %v; want %q", name, got, found, err, tc.want)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
}
