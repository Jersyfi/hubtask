// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"errors"
	"testing"

	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// UC-DOC-06 check 4: whoever has the page open continues from the version brought back, so its live
// document starts a new generation in the restore's transaction - of a page and of its draft alike.
func TestARestoreStartsTheLiveDocumentAnew(t *testing.T) {
	ctx := context.Background()
	for name, drafts := range map[string]bool{"a live space": false, "a space with drafts": true} {
		f := draftsFixture()
		page := f.create(t, anna, hub, "", "Handbook", "v1")
		body := "v2"
		if _, err := (UpdatePage{Space: f.space}).Execute(ctx, as(bert), UpdatePageCommand{PageID: page.ID, Change: domain.Change{Body: &body}}); err != nil {
			t.Fatal(err)
		}
		if drafts {
			if _, err := (SetSpaceDrafts{Space: f.space}).Execute(ctx, as(anna), SetSpaceDraftsCommand{HubID: hub, Drafts: true}); err != nil {
				t.Fatal(err)
			}
		}
		live := f.written(page.ID)
		written, err := (RestorePageVersion{Space: f.space}).restore(ctx, as(anna), page.ID, 1, 0)
		if err != nil || (written.Draft != nil) != drafts {
			t.Fatalf("%s: restoring answered %+v, %v", name, written, err)
		}
		if head := live.heads[pageDocument(page.ID)]; head.Generation == 7 || !head.SeedOwed || head.Cause != realtime.CauseRestore {
			t.Errorf("%s: the live document stands at %+v, want a new generation that owes its seed", name, head)
		}
	}
}

// A restore that is refused leaves the live document as it stands.
func TestARefusedRestoreLeavesTheLiveDocument(t *testing.T) {
	f := newFixture()
	page := f.create(t, anna, hub, "", "Handbook", "v1")
	live := f.written(page.ID)
	if _, err := (RestorePageVersion{Space: f.space}).Execute(context.Background(), as(anna), page.ID, 1, 9); !errors.Is(err, shared.ErrVersionConflict) {
		t.Fatalf("a restore over another version answered %v", err)
	}
	if head := live.heads[pageDocument(page.ID)]; head.Generation != 7 {
		t.Errorf("the live document moved to %+v", head)
	}
}
