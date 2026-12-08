// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package jumble

import (
	"context"
	"errors"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	domain "github.com/Jersyfi/hubtask/core/domain/model/jumble"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

var (
	noteHub   = shared.ID("01936f2a-7c1e-7000-8000-000000001040")
	filedNote = shared.ID("01936f2a-7c1e-7000-8000-000000001041")
)

// pageCatalogue performs CreatePage and records what it was asked.
type pageCatalogue struct {
	invoked []usecase.Input
	actor   appshared.ActorContext
	err     error
}

func (r *pageCatalogue) Invoke(
	_ context.Context, name string, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	if name != "CreatePage" {
		return nil, shared.ErrInternal.WithDetail("jumble.entry_incomplete")
	}
	r.invoked, r.actor = append(r.invoked, in), actor
	if r.err != nil {
		return nil, r.err
	}
	return usecase.Output{"id": filedNote.String()}, nil
}

// A captured line is filed as a note in the named hub, through the page create as the caller; the
// entry is settled with the note, announced and audited (UC-DOC-19 check 6).
func TestACapturedLineIsFiledAsANote(t *testing.T) {
	h := newHarness()
	pages := &pageCatalogue{}
	seedEntry(t, h, "Ask the supplier about the delay.\nThey promised Friday.")

	entry, err := (FileJumbleEntryAsNote{Writer: h.writer, Catalogue: pages}).
		Execute(context.Background(), actor(), FileCommand{EntryID: entryID, HubID: noteHub})
	if err != nil {
		t.Fatalf("filing: %v", err)
	}
	if entry.Status != domain.StatusProcessed || entry.TargetPageID != filedNote ||
		!entry.TargetItemID.IsZero() {
		t.Errorf("the filed entry reads %+v", entry)
	}
	if len(pages.invoked) != 1 {
		t.Fatalf("the page create was invoked %d times", len(pages.invoked))
	}
	in := pages.invoked[0]
	if in["hub_id"] != noteHub.String() || in["title"] != "Order #42" ||
		in["body"] != "Ask the supplier about the delay.\nThey promised Friday." {
		t.Errorf("the page create was asked %v", in)
	}
	if pages.actor.AccountID != account {
		t.Errorf("the page create ran as %s", pages.actor.AccountID)
	}
	if stored := h.store.rows[entryID]; stored.TargetPageID != filedNote {
		t.Errorf("the stored entry reads %+v", stored)
	}
	if len(h.events.envelopes) != 1 || h.events.envelopes[0].Type != event.JumbleEntryFiled ||
		h.events.envelopes[0].Payload["target_page_id"] != filedNote.String() {
		t.Errorf("announced %+v", h.events.envelopes)
	}
	if len(h.sink.entries) != 1 || h.sink.entries[0].Action != EntryFiledAction {
		t.Errorf("audited %+v", h.sink.entries)
	}
}

// The caller's title wins; a filing needs a hub, and the hub's rights are the page create's.
func TestAFilingNamesItsHubAndTheHubsRightsDecide(t *testing.T) {
	h := newHarness()
	pages := &pageCatalogue{}
	seedEntry(t, h, "body")
	if _, err := (FileJumbleEntryAsNote{Writer: h.writer, Catalogue: pages}).
		Execute(context.Background(), actor(), FileCommand{EntryID: entryID}); !errors.Is(err, shared.ErrValidation) {
		t.Errorf("a filing without a hub answered %v", err)
	}
	if len(pages.invoked) != 0 {
		t.Error("a filing without a hub wrote a page")
	}

	pages.err = shared.ErrForbidden
	if _, err := (FileJumbleEntryAsNote{Writer: h.writer, Catalogue: pages}).
		Execute(context.Background(), actor(), FileCommand{EntryID: entryID, HubID: noteHub, Title: "Mine"}); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("a filing the hub refuses answered %v", err)
	}
	if len(pages.invoked) != 1 || pages.invoked[0]["title"] != "Mine" {
		t.Errorf("the page create was asked %v", pages.invoked)
	}
	if h.store.rows[entryID].Status != domain.StatusNew {
		t.Error("a refused filing settled the entry")
	}
}

// An entry is filed once: a converted entry, or one filed before, is refused and writes no page.
func TestASettledEntryIsNotFiled(t *testing.T) {
	h := newHarness()
	seedEntry(t, h, "body")
	if _, err := (FileJumbleEntryAsNote{Writer: h.writer, Catalogue: &pageCatalogue{}}).
		Execute(context.Background(), actor(), FileCommand{EntryID: entryID, HubID: noteHub}); err != nil {
		t.Fatalf("filing: %v", err)
	}
	pages := &pageCatalogue{}
	if _, err := (FileJumbleEntryAsNote{Writer: h.writer, Catalogue: pages}).
		Execute(context.Background(), actor(), FileCommand{EntryID: entryID, HubID: noteHub}); !errors.Is(err, shared.ErrConflict) {
		t.Errorf("a second filing answered %v, want a conflict", err)
	}
	if len(pages.invoked) != 0 {
		t.Error("a second filing wrote a page")
	}
}

// Filing settles the inbox, so it asks the inbox's own right first.
func TestFilingNeedsTheInboxRight(t *testing.T) {
	h := newHarness()
	h.auth.refuse = shared.ErrForbidden
	pages := &pageCatalogue{}
	seedEntry(t, h, "body")
	if _, err := (FileJumbleEntryAsNote{Writer: h.writer, Catalogue: pages}).
		Execute(context.Background(), actor(), FileCommand{EntryID: entryID, HubID: noteHub}); !errors.Is(err, shared.ErrForbidden) {
		t.Errorf("answered %v", err)
	}
	if len(pages.invoked) != 0 {
		t.Error("a refused filing wrote a page")
	}
}
