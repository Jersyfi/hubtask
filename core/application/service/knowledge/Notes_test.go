// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// The notes in the base (UC-DOC-19): what a hub's notes are without the Wiki, who reads and
// writes them, and a person's own notes where private hubs are not allowed.

// collectionGate answers as a hub's roles would: the writer writes, the member reads, and the guest
// of one collection reads only what stands in that collection - never the hub itself.
type collectionGate struct{}

func (collectionGate) allows(actor appshared.ActorContext, request access.Request) bool {
	switch actor.AccountID {
	case writer:
		return true
	case member:
		return request.Permission == service.PermissionRead
	case guest:
		return request.Permission == service.PermissionRead && len(request.Path) > 2
	}
	return false
}

func (g collectionGate) Authorize(_ context.Context, actor appshared.ActorContext, request access.Request) error {
	if !g.allows(actor, request) {
		return shared.ErrNotFound.WithDetail("containers.not_found")
	}
	return nil
}

func (g collectionGate) Permits(_ context.Context, actor appshared.ActorContext, request access.Request) (bool, error) {
	return g.allows(actor, request), nil
}

func (g collectionGate) Permitted(_ context.Context, actor appshared.ActorContext, request access.Request, paths [][]identity.Scope) ([]bool, error) {
	out := make([]bool, len(paths))
	for i := range paths {
		request.Path = paths[i]
		out[i] = g.allows(actor, request)
	}
	return out, nil
}

// UC-DOC-19 check 1: with the Wiki off a note is written, found by search, trashed and restored,
// and none of the four use cases is switched by a product or held by an option.
func TestANoteIsWrittenFoundTrashedAndRestoredWithoutTheWiki(t *testing.T) {
	for _, d := range []usecase.Descriptor{
		(CreatePage{}).Descriptor(), (SearchPages{}).Descriptor(), (TrashPage{}).Descriptor(), (RestorePage{}).Descriptor(),
	} {
		if d.Module != "" || d.Option != (module.OptionRef{}) {
			t.Errorf("%s is switched by %q %v, want neither: notes are the base", d.Name, d.Module, d.Option)
		}
	}

	f := newFixture()
	f.space.Options = wikiOff{}
	ctx := context.Background()
	note := f.create(t, anna, hub, "", "Plumber", "the plumber's quote")

	hits, err := (SearchPages{Space: f.space}).Execute(ctx, as(anna), SearchPagesQuery{Text: "plumber", HubID: hub})
	if err != nil || len(hits) != 1 || hits[0].ID != note.ID {
		t.Fatalf("the search answered %+v, %v, want the note", hits, err)
	}
	if _, err := (TrashPage{Space: f.space}).Execute(ctx, as(anna), note.ID); err != nil {
		t.Fatalf("trashing the note: %v", err)
	}
	if _, err := (ReadPage{Space: f.space}).Execute(ctx, as(anna), note.ID); err == nil {
		t.Error("the trashed note is still read")
	}
	if _, err := (RestorePage{Space: f.space}).Execute(ctx, as(anna), note.ID); err != nil {
		t.Fatalf("restoring the note: %v", err)
	}
	if read, err := (ReadPage{Space: f.space}).Execute(ctx, as(anna), note.ID); err != nil || read.Page.Body != note.Body {
		t.Errorf("the restored note reads %+v, %v", read, err)
	}
}

// UC-DOC-19 check 7: a hub's notes are read by whoever may read the hub and written by whoever may
// write its entries; a guest of one collection does not see them.
func TestAHubsNotesAreReadByItsReadersAndWrittenByItsWriters(t *testing.T) {
	f := newFixture()
	f.space.Authorizer, f.space.Reader, f.space.Options = collectionGate{}, collectionGate{}, wikiOff{}
	ctx := context.Background()
	note := f.create(t, writer, hub, "", "Minutes", "agreed")

	if read, err := (ReadPage{Space: f.space}).Execute(ctx, as(member), note.ID); err != nil || read.Page.Body != "agreed" || read.Writable {
		t.Errorf("the member reads %+v, %v", read, err)
	}
	body := "changed"
	if _, err := (UpdatePage{Space: f.space}).Execute(ctx, as(member), UpdatePageCommand{
		PageID: note.ID, Change: domain.Change{Body: &body},
	}); err == nil {
		t.Error("a member who may not write entries wrote the note")
	}
	if _, err := (CreatePage{Space: f.space}).Execute(ctx, as(member), CreatePageCommand{HubID: hub, Title: "Mine"}); err == nil {
		t.Error("a member who may not write entries wrote a note")
	}

	if _, err := (ReadPage{Space: f.space}).Execute(ctx, as(guest), note.ID); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("the guest of one collection read the hub's note: %v", err)
	}
	if pages, err := (ListPages{Space: f.space}).Execute(ctx, as(guest), ListPagesQuery{HubID: hub}); err == nil && len(pages) > 0 {
		t.Errorf("the guest of one collection lists %+v", pages)
	}
}

// UC-DOC-19 check 3: a note keeps its earlier versions, which its writer reads and restores, in a
// hub without the Wiki.
func TestANoteKeepsItsVersionsWithoutTheWiki(t *testing.T) {
	f := newFixture()
	f.space.Options = wikiOff{}
	ctx := context.Background()
	note := f.create(t, anna, hub, "", "Plan", "one")
	for _, body := range []string{"two", "three"} {
		f.clock.at = f.clock.at.Add(time.Hour)
		if _, err := (UpdatePage{Space: f.space}).Execute(ctx, as(anna), UpdatePageCommand{
			PageID: note.ID, Change: domain.Change{Body: &body},
		}); err != nil {
			t.Fatal(err)
		}
	}
	versions, err := (ListPageVersions{Space: f.space}).Execute(ctx, as(anna), note.ID, 0, 10)
	if err != nil || len(versions) < 2 {
		t.Fatalf("versions %+v, %v, want the earlier ones", versions, err)
	}
	restored, err := (RestorePageVersion{Space: f.space}).Execute(ctx, as(anna), note.ID, 1, 0)
	if err != nil || restored.Body != f.store.versions[note.ID][0].Body {
		t.Fatalf("restored %+v, %v", restored, err)
	}
}

// UC-DOC-19 check 5: switching the Wiki off keeps every page readable as a note and loses nothing;
// the hub's notes are one flat list then, and the tree is back with the Wiki on.
func TestSwitchingTheWikiOffKeepsEveryPageANote(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	root := f.create(t, anna, hub, "", "Handbook", "rules")
	child := f.create(t, anna, hub, root.ID, "Travel", "trains")

	f.space.Options = wikiOff{}
	for _, page := range []domain.Page{root, child} {
		if read, err := (ReadPage{Space: f.space}).Execute(ctx, as(bert), page.ID); err != nil || read.Page.Body != page.Body {
			t.Errorf("with the Wiki off %s reads %+v, %v", page.Title, read, err)
		}
	}
	flat, err := (ListPages{Space: f.space}).Execute(ctx, as(bert), ListPagesQuery{HubID: hub})
	if err != nil || len(flat) != 2 {
		t.Fatalf("the flat list %+v, %v", flat, err)
	}
	for _, page := range flat {
		if !page.ParentID.IsZero() {
			t.Errorf("%s stands under %s in the flat list", page.Title, page.ParentID)
		}
	}
	if stored := f.store.pages[child.ID]; stored.ParentID != root.ID {
		t.Errorf("the flat list lost the page's place: %+v", stored)
	}

	f.space.Options = wikiOn{}
	tree, err := (ListPages{Space: f.space}).Execute(ctx, as(bert), ListPagesQuery{HubID: hub})
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range tree {
		if page.ID == child.ID && page.ParentID != root.ID {
			t.Errorf("with the Wiki on again the page stands under %s", page.ParentID)
		}
	}
}

// privateHubsOff refuses a private hub, as a workspace that does not allow them does.
type privateHubsOff struct{ asked int }

func (p *privateHubsOff) MakePrivateHub(context.Context, appshared.ActorContext, string) (shared.ID, error) {
	p.asked++
	return "", work.ErrPrivateHubsOff()
}

// UC-DOC-19 check 2: where private hubs are not allowed, the person's own notes are not offered and
// nothing fails: no space is answered, a hub's note is written as ever, and opening a day's note
// is refused without writing anything.
func TestWithoutPrivateHubsNoOwnNotesAreOfferedAndNothingFails(t *testing.T) {
	f := newFixture()
	hubs := &privateHubsOff{}
	f.space.PersonalHubs, f.space.Words, f.space.Options = hubs, words{}, wikiOff{}
	ctx := context.Background()

	out, err := (ReadPersonalSpace{Space: f.space}).Descriptor().Handler.Invoke(ctx, as(anna), usecase.Input{})
	if err != nil || out["hub_id"] != nil {
		t.Errorf("the own notes answer %v, %v, want none", out, err)
	}
	note := f.create(t, anna, hub, "", "Minutes", "x")
	if note.HubID != hub {
		t.Errorf("the note stands in %s", note.HubID)
	}
	before := len(f.store.pages)
	if _, err := (OpenDailyNote{Space: f.space}).Execute(ctx, as(anna), ""); code(err) != "containers.private_hubs_off" {
		t.Errorf("opening a day's note answered %v, want containers.private_hubs_off", err)
	}
	if len(f.store.pages) != before {
		t.Errorf("the refused daily note wrote %d pages", len(f.store.pages)-before)
	}
}

// UC-WRK-50 check 18: a post's page is exported as any note, by whoever the post is for; one its
// reader may not see yet - a draft - is not found, as when it is read.
func TestAPostsPageIsExportedByItsAudience(t *testing.T) {
	f := newPostFixture()
	f.space.Options = wikiOff{}
	ctx := context.Background()
	published := f.post(t, usecase.Input{"publish_at": start.Format(time.RFC3339)})
	draft := f.post(t, usecase.Input{})
	for _, id := range []shared.ID{published, draft} {
		f.store.pages[id] = domain.Page{ID: id, HubID: hub, Title: "Release 4.2", Body: "shipped", Version: 1}
	}

	files, err := (ExportPage{Space: f.space}).Execute(ctx, actorOf(member), published, false, domain.FormatMarkdown)
	if err != nil || len(files) != 1 || !strings.Contains(string(files[0].Content), "shipped") {
		t.Fatalf("the member exports %+v, %v", files, err)
	}
	if _, err := (ExportPage{Space: f.space}).Execute(ctx, actorOf(member), draft, false, domain.FormatMarkdown); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("the member exported a draft post: %v", err)
	}
	if _, err := (ExportPage{Space: f.space}).Execute(ctx, actorOf(writer), draft, false, domain.FormatMarkdown); err != nil {
		t.Errorf("the post's writer exports the draft: %v", err)
	}
	if _, err := (ExportPage{Space: f.space}).Execute(ctx, actorOf(requester), published, false, domain.FormatMarkdown); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a reader without READ exported the post: %v", err)
	}
}

// UC-WRK-50 check 18: with the Wiki off a note is exported within the reader's rights alone.
func TestANoteIsNotExportedToAReaderWithoutRead(t *testing.T) {
	f := newFixture()
	f.space.Options = wikiOff{}
	note := f.create(t, anna, private, "", "Mine", "x")
	if _, err := (ExportPage{Space: f.space}).Execute(context.Background(), as(bert), note.ID, false, domain.FormatMarkdown); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a reader without READ exported the note: %v", err)
	}
	if files, err := (ExportPage{Space: f.space}).Execute(context.Background(), as(anna), note.ID, false, domain.FormatMarkdown); err != nil || len(files) != 1 {
		t.Errorf("its writer exports %+v, %v", files, err)
	}
}
