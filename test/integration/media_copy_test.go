// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"fmt"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// An entry that holds a copy of a file answers that copy (migration 0501), so an attach of the
// file again copies nothing; a file it holds no copy of answers none, a copy marked for deletion
// answers none, and another workspace's question sees no entry of this one.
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
	marked := boardUpload(ctx, t, tenantA, authorA)
	markedCopy := copied
	markedCopy.ID, markedCopy.StorageKey, markedCopy.CopiedFrom = freshID(t), "media/marked", marked
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, object := range []media.Object{copied, markedCopy} {
			if err := mediaRepo().Insert(ctx, object); err != nil {
				return err
			}
		}
		// Marked while no entry held it, then held: the mark is what the read is about.
		if marked, err := mediaRepo().MarkDeleted(ctx, markedCopy.ID, created); err != nil || !marked {
			return fmt.Errorf("marking the copy: %t, %w", marked, err)
		}
		for _, object := range []media.Object{copied, markedCopy} {
			if _, err := mediaRepo().Add(ctx, task, object.ID, shared.HLC{}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding the copy: %v", err)
	}

	for name, tc := range map[string]struct {
		tenant shared.ID
		source shared.ID
		want   shared.ID
	}{
		"the copied file":            {tenantA, source, copied.ID},
		"a file not copied":          {tenantA, other, ""},
		"a copy marked for deletion": {tenantA, marked, ""},
		"from another workspace":     {tenantB, source, ""},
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
