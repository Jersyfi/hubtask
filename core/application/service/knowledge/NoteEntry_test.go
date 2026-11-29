// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"errors"
	"strings"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

var (
	noteCollection = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000b0c1")
	madeEntry      = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000b0c2")
	aboutEntry     = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000b0c3")
)

// entryCatalogue performs the entry use cases a note's operations call, and records them.
type entryCatalogue struct {
	invoked []string
	inputs  []usecase.Input
	trashed bool
	err     error
}

func (c *entryCatalogue) Invoke(
	_ context.Context, name string, _ appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	c.invoked, c.inputs = append(c.invoked, name), append(c.inputs, in)
	if c.err != nil {
		return nil, c.err
	}
	switch name {
	case "CreateWorkItem":
		return usecase.Output{"id": madeEntry.String(), "title": in["title"]}, nil
	case "GetWorkItem":
		out := usecase.Output{
			"id": aboutEntry.String(), "title": "Fix [the] login", "collection_id": noteCollection.String(),
			"deleted_at": nil,
		}
		if c.trashed {
			out["deleted_at"] = start
		}
		return out, nil
	}
	return nil, shared.ErrInternal
}

// withCollection is the fixture's hubs with one collection in the shared hub.
type withCollection struct{ hubs }

func (w withCollection) Find(ctx context.Context, id shared.ID) (work.Container, error) {
	if id == noteCollection {
		return work.Container{ID: id, Type: work.ContainerCollection, ParentID: hub}, nil
	}
	return w.hubs.Find(ctx, id)
}

// UC-DOC-19 check 6: an entry made from a note carries the note's title and text, and its notes
// point at the note; the note stays as it was and lists the entry among its backlinks.
func TestAnEntryIsMadeFromANote(t *testing.T) {
	f := newFixture()
	note := f.create(t, anna, hub, "", "Supplier delay", "They promised Friday.")
	entries := &entryCatalogue{}

	out, err := (MakeEntryFromNote{Space: f.space, Catalogue: entries}).Execute(context.Background(), as(bert),
		MakeEntryCommand{PageID: note.ID, CollectionID: noteCollection, Level: "story"})
	if err != nil {
		t.Fatalf("making the entry: %v", err)
	}
	if out.String("id") != madeEntry.String() || len(entries.invoked) != 1 || entries.invoked[0] != "CreateWorkItem" {
		t.Fatalf("answered %v after %v", out, entries.invoked)
	}
	in := entries.inputs[0]
	if in["title"] != "Supplier delay" || in["collection_id"] != noteCollection.String() ||
		in["type"] != "TASK" || in["level"] != "story" {
		t.Errorf("the create was asked %v", in)
	}
	notes, _ := in["notes"].(string)
	if !strings.Contains(notes, "They promised Friday.") {
		t.Errorf("the notes lost the note's text: %q", notes)
	}
	found := reference.Extract(notes)
	if len(found) != 1 || found[0].Reference.Kind != reference.KindPage || found[0].Reference.ID != note.ID {
		t.Errorf("the notes point at %+v, want the note", found)
	}
	if kept := f.store.pages[note.ID]; kept.Body != "They promised Friday." || kept.Version != note.Version {
		t.Errorf("the note changed: %+v", kept)
	}
}

// Making an entry asks READ on the note first: a note out of reach makes nothing.
func TestAnEntryIsNotMadeFromANoteOutOfReach(t *testing.T) {
	f := newFixture()
	note := f.create(t, anna, private, "", "Mine", "only mine")
	entries := &entryCatalogue{}
	if _, err := (MakeEntryFromNote{Space: f.space, Catalogue: entries}).Execute(context.Background(), as(bert),
		MakeEntryCommand{PageID: note.ID, CollectionID: noteCollection}); err == nil {
		t.Fatal("an entry was made from a note its maker cannot read")
	}
	if len(entries.invoked) != 0 {
		t.Errorf("the create was asked %v", entries.invoked)
	}
}

// UC-DOC-19 check 6: a note about an entry opens with a line pointing at it, in the entry's hub by
// default; the entry lists it among its backlinks through that line.
func TestANoteIsWrittenAboutAnEntry(t *testing.T) {
	f := newFixture()
	f.space.Containers = withCollection{}
	entries := &entryCatalogue{}

	page, err := (WriteNoteAboutEntry{Space: f.space, Catalogue: entries}).Execute(context.Background(), as(bert),
		WriteNoteCommand{ItemID: aboutEntry})
	if err != nil {
		t.Fatalf("writing the note: %v", err)
	}
	if len(entries.invoked) != 1 || entries.invoked[0] != "GetWorkItem" || entries.inputs[0]["item_id"] != aboutEntry.String() {
		t.Errorf("the entry was read by %v %v", entries.invoked, entries.inputs)
	}
	if page.HubID != hub || page.Title != "Fix [the] login" {
		t.Errorf("the note reads %+v", page)
	}
	first, _, _ := strings.Cut(page.Body, "\n")
	found := reference.Extract(first)
	if len(found) != 1 || found[0].Reference.Kind != reference.KindEntry || found[0].Reference.ID != aboutEntry {
		t.Errorf("the first line %q points at %+v, want the entry", first, found)
	}
}

// A note about an entry asks READ on the entry and WRITE_ITEMS on the hub; a trashed entry is not
// found, and a hub the writer may not write refuses.
func TestANoteAboutAnEntryNeedsItsReadAndTheHubsWrite(t *testing.T) {
	f := newFixture()
	f.space.Containers = withCollection{}

	refused := &entryCatalogue{err: shared.ErrNotFound.WithDetail("items.not_found")}
	if _, err := (WriteNoteAboutEntry{Space: f.space, Catalogue: refused}).Execute(context.Background(), as(bert),
		WriteNoteCommand{ItemID: aboutEntry}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("an entry out of reach answered %v", err)
	}
	trashed := &entryCatalogue{trashed: true}
	if _, err := (WriteNoteAboutEntry{Space: f.space, Catalogue: trashed}).Execute(context.Background(), as(bert),
		WriteNoteCommand{ItemID: aboutEntry}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a trashed entry answered %v", err)
	}
	if _, err := (WriteNoteAboutEntry{Space: f.space, Catalogue: &entryCatalogue{}}).Execute(context.Background(), as(bert),
		WriteNoteCommand{ItemID: aboutEntry, HubID: private, Title: "Elsewhere"}); err == nil {
		t.Error("a note was written in a hub its writer may not write")
	}
	if len(f.store.pages) != 0 {
		t.Errorf("a refused note was written: %d pages", len(f.store.pages))
	}
}
