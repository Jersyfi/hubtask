// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package knowledge

import (
	"context"
	"slices"
	"testing"
	"time"

	domain "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

func findingCodes(findings []MoveFinding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.Code)
	}
	return out
}

func findingOf(findings []MoveFinding, code string) (MoveFinding, bool) {
	for _, f := range findings {
		if f.Code == code {
			return f, true
		}
	}
	return MoveFinding{}, false
}

// Contract §8: the preview names what refuses a note's move to another hub - the target hub
// without WRITE_ITEMS, the hub it already is in, a post, an article and a full space - and writes
// nothing.
func TestThePageMovePreviewNamesWhatStopsTheMove(t *testing.T) {
	for _, tc := range []struct {
		name   string
		who    shared.ID
		target shared.ID
		setup  func(f *fixture, page domain.Page)
		want   string
	}{
		{"the hub it is in", anna, hub, nil, "pages.move_same_hub"},
		{"a target hub without WRITE_ITEMS", bert, private, nil, "access.not_permitted"},
		{"a post", anna, private, func(f *fixture, page domain.Page) {
			posts := newPostStore()
			posts.posts[page.ID] = domain.Post{PageID: page.ID, HubID: hub}
			f.space.Posting = Posting{Posts: posts}
		}, "pages.move_is_post"},
		{"an article", anna, private, func(f *fixture, page domain.Page) {
			collection := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000f001")
			f.space.Articles = &shelf{articles: map[[2]shared.ID]*domain.Article{
				{page.ID, collection}: {PageID: page.ID, CollectionID: collection},
			}, pages: f.store}
		}, "pages.move_is_article"},
		{"a full space", anna, private, func(f *fixture, _ domain.Page) {
			for i := range domain.MaxPagesPerHub {
				id := shared.ID("01936f2a-7c1e-7000-8000-" + time.Unix(int64(i), 0).UTC().Format("150405") + "000000")
				f.store.pages[id] = domain.Page{ID: id, HubID: private, Title: "Full", OrderKey: "a0"}
			}
		}, "pages.space_full"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture()
			page := f.create(t, anna, hub, "", "Handbook", "")
			if tc.setup != nil {
				tc.setup(&f, page)
			}
			before := len(f.trail.entries)
			preview, err := (PreviewPageMoveToHub{Space: f.space}).Execute(context.Background(), as(tc.who), MovePageToHubCommand{
				PageID: page.ID, TargetHubID: tc.target,
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, found := findingOf(preview.Obstacles, tc.want); !found {
				t.Errorf("the obstacles %v, want %s", findingCodes(preview.Obstacles), tc.want)
			}
			if f.store.pages[page.ID].HubID != hub || len(f.trail.entries) != before {
				t.Error("the preview wrote something")
			}
		})
	}
}

// A writer of the source alone learns nothing of a target hub it may not write: the preview stops
// at access.not_permitted and names no reader, key or count of the target (T-36).
func TestThePageMovePreviewTellsNothingOfAHubTheCallerMayNotWrite(t *testing.T) {
	f := newFixture()
	page := f.create(t, anna, hub, "", "Handbook", "")
	for i := range domain.MaxPagesPerHub {
		id := shared.ID("01936f2a-7c1e-7000-8000-" + time.Unix(int64(i), 0).UTC().Format("150405") + "000000")
		f.store.pages[id] = domain.Page{ID: id, HubID: private, Title: "Full", OrderKey: "a0"}
	}
	preview, err := (PreviewPageMoveToHub{Space: f.space}).Execute(context.Background(), as(bert), MovePageToHubCommand{
		PageID: page.ID, TargetHubID: private,
	})
	if err != nil {
		t.Fatal(err)
	}
	if codes := findingCodes(preview.Obstacles); len(codes) != 1 || codes[0] != "access.not_permitted" {
		t.Errorf("the obstacles %v, want access.not_permitted alone", codes)
	}
	if len(preview.Consequences) != 0 {
		t.Errorf("the consequences %v, want none", findingCodes(preview.Consequences))
	}
}

// Contract §8: the preview of a restricted note with a page and a board under it names the page
// that goes with it, the person who would no longer read it, the person its restriction names who
// does not read the target hub, and the board that stays.
func TestThePageMovePreviewNamesWhatChanges(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	root := f.create(t, anna, hub, "", "Salaries", "")
	child := f.create(t, anna, hub, root.ID, "Band A", "")
	if _, err := (RestrictPage{Space: f.space}).Execute(ctx, as(anna), RestrictPageCommand{PageID: root.ID, AccountIDs: []shared.ID{anna, bert}}); err != nil {
		t.Fatal(err)
	}
	posts := newPostStore()
	posts.people = []shared.ID{anna, bert, carla}
	f.space.Posting = Posting{Posts: posts}
	f.space.Boards = &boardSide{board: BoardPlace{ID: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000e002"), OrderKey: "a0"}, parent: child.ID}

	preview, err := (PreviewPageMoveToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{
		PageID: root.ID, TargetHubID: private,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Obstacles) != 0 {
		t.Fatalf("obstacles %v", findingCodes(preview.Obstacles))
	}
	for code, want := range map[string]map[string]string{
		"pages.move_takes_subpages":    {"count": "1"},
		"pages.move_loses_access":      {"count": "1", "account_ids": bert.String()},
		"pages.move_drops_restriction": {"count": "1", "account_ids": bert.String()},
		"pages.move_leaves_boards":     {"count": "1"},
	} {
		got, found := findingOf(preview.Consequences, code)
		if !found {
			t.Errorf("no %s among %v", code, findingCodes(preview.Consequences))
			continue
		}
		for key, value := range want {
			if got.Params[key] != value {
				t.Errorf("%s %s = %q, want %q", code, key, got.Params[key], value)
			}
		}
	}
}

// Contract §8: a note moves to the top of another hub with the pages under it, keeping its id,
// versions and comments; a restriction keeps only the people who read the target hub, a page
// carries the restriction above it, the boards under it stay where it stood, and the move is
// refused with the preview's obstacle.
func TestAPageMovesToAnotherHubWithThePagesUnderIt(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	root := f.create(t, anna, hub, "", "Salaries", "")
	child := f.create(t, anna, hub, root.ID, "Band A", "")
	if _, err := (RestrictPage{Space: f.space}).Execute(ctx, as(anna), RestrictPageCommand{PageID: root.ID, AccountIDs: []shared.ID{anna, bert}}); err != nil {
		t.Fatal(err)
	}
	side := &boardSide{board: BoardPlace{ID: shared.MustParseID("01936f2a-7c1e-7000-8000-00000000e003"), OrderKey: "a0"}, parent: child.ID}
	f.space.Boards = side
	versions := len(f.store.versions[root.ID])

	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: root.ID, TargetHubID: hub}); code(err) != "pages.move_same_hub" {
		t.Errorf("a move to its own hub answered %v", err)
	}
	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(bert), MovePageToHubCommand{PageID: root.ID, TargetHubID: private}); err == nil || f.store.pages[root.ID].HubID != hub {
		t.Errorf("Bert moved a page to Anna's private hub: %v", err)
	}

	moved, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: child.ID, TargetHubID: private})
	if err != nil {
		t.Fatal(err)
	}
	if moved.ID != child.ID || moved.HubID != private || !moved.ParentID.IsZero() {
		t.Fatalf("moved %+v", moved)
	}
	if !slices.Contains(side.lifted.pages, child.ID) || side.lifted.parent != root.ID {
		t.Errorf("the board under the page was lifted from %v to %v", side.lifted.pages, side.lifted.parent)
	}
	readers, _ := f.store.Readers(ctx, []shared.ID{child.ID})
	if !readers[child.ID].Restricted || !readers[child.ID].Admits(anna) || readers[child.ID].Admits(bert) {
		t.Errorf("the moved page reads to %+v, want Anna alone", readers[child.ID])
	}

	moved, err = (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: root.ID, TargetHubID: private, AfterID: child.ID})
	if err != nil {
		t.Fatal(err)
	}
	if moved.HubID != private || moved.OrderKey <= f.store.pages[child.ID].OrderKey || len(f.store.versions[root.ID]) != versions {
		t.Errorf("moved %+v after %q with %d versions", moved, f.store.pages[child.ID].OrderKey, len(f.store.versions[root.ID]))
	}
	if accounts := f.store.restrictedTo[root.ID]; !slices.Equal(accounts, []shared.ID{anna}) {
		t.Errorf("the restriction names %v, want Anna alone", accounts)
	}
	last := f.trail.entries[len(f.trail.entries)-1]
	if last.Action != PageMovedToHubAction || last.TargetID != root.ID {
		t.Errorf("the last audit entry %s on %s", last.Action, last.TargetID)
	}
}

// Contract §8: the pages under a moved note go with it, and nothing of the source space points at
// the target.
func TestThePagesUnderAMovedPageGoWithIt(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	root := f.create(t, anna, hub, "", "Handbook", "")
	child := f.create(t, anna, hub, root.ID, "Travel", "")
	grandchild := f.create(t, anna, hub, child.ID, "Trains", "")
	stays := f.create(t, anna, hub, "", "Stays", "")
	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: root.ID, TargetHubID: private}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []shared.ID{root.ID, child.ID, grandchild.ID} {
		if f.store.pages[id].HubID != private {
			t.Errorf("%s stayed in %s", f.store.pages[id].Title, f.store.pages[id].HubID)
		}
	}
	if f.store.pages[grandchild.ID].ParentID != child.ID || f.store.pages[stays.ID].HubID != hub {
		t.Error("the tree under the page changed, or a page beside it moved")
	}
}

// A page and its language variants stand in one hub (pages.variant_other_space): a move that would
// part a variant from its source is refused, either way round and a trashed variant included,
// while a source moving with its variant under it moves.
func TestAMoveThatWouldPartALanguageVariantFromItsSourceIsRefused(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	links := &tongues{links: map[shared.ID]domain.LanguageLink{}, pages: f.store}
	f.space.Variants, f.space.Text = links, plain{}
	source := f.create(t, anna, hub, "", "Reset your password", "")
	german := f.create(t, anna, hub, "", "Passwort zurücksetzen", "")
	french := f.create(t, anna, hub, "", "Mot de passe", "")
	guide := f.create(t, anna, hub, "", "Guide", "")
	underIt := f.create(t, anna, hub, guide.ID, "Guide (de)", "")
	links.links[german.ID] = domain.LanguageLink{PageID: german.ID, SourceID: source.ID, Language: "de"}
	links.links[french.ID] = domain.LanguageLink{PageID: french.ID, SourceID: source.ID, Language: "fr"}
	links.links[underIt.ID] = domain.LanguageLink{PageID: underIt.ID, SourceID: guide.ID, Language: "de"}
	if _, err := (TrashPage{Space: f.space}).Execute(ctx, as(anna), french.ID); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		page  shared.ID
		count string
	}{{"the source", source.ID, "2"}, {"a variant", german.ID, "1"}} {
		preview, err := (PreviewPageMoveToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: tc.page, TargetHubID: private})
		if err != nil {
			t.Fatal(err)
		}
		got, found := findingOf(preview.Obstacles, "pages.move_has_variants")
		if !found || got.Params["count"] != tc.count {
			t.Errorf("moving %s: the obstacles %v, want pages.move_has_variants with count %s", tc.name, preview.Obstacles, tc.count)
		}
		if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: tc.page, TargetHubID: private}); code(err) != "pages.move_has_variants" {
			t.Errorf("moving %s answered %v", tc.name, err)
		}
		if f.store.pages[tc.page].HubID != hub {
			t.Errorf("%s moved", tc.name)
		}
	}
	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: guide.ID, TargetHubID: private}); err != nil {
		t.Fatalf("a source with its variant under it: %v", err)
	}
	if f.store.pages[underIt.ID].HubID != private {
		t.Error("the variant under the moved source stayed")
	}
}

// marks is the template marks by hub and key, as template_page keeps them.
type marks struct {
	marked map[shared.ID]map[string]shared.ID
}

func (m marks) KeysTakenAt(_ context.Context, ids []shared.ID, hubID shared.ID) ([]string, error) {
	var taken []string
	for hub, keys := range m.marked {
		for key, page := range keys {
			if slices.Contains(ids, page) && hub != hubID && m.marked[hubID][key] != "" {
				taken = append(taken, key)
			}
		}
	}
	slices.Sort(taken)
	return taken, nil
}

// configuration.md §6: a template's page keeps its mark when it moves to another hub, so the
// target's document reads it back; a key the target marks already for another page refuses the
// move, a free one does not.
func TestAMoveRefusesATemplateKeyTheTargetHubMarksAlready(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	guide := f.create(t, anna, hub, "", "How we work", "")
	theirs := f.create(t, anna, private, "", "How we work here", "")
	free := f.create(t, anna, hub, "", "Glossary", "")
	f.space.Marks = marks{marked: map[shared.ID]map[string]shared.ID{
		hub:     {"how_we_work": guide.ID, "glossary": free.ID},
		private: {"how_we_work": theirs.ID},
	}}

	preview, err := (PreviewPageMoveToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: guide.ID, TargetHubID: private})
	if err != nil {
		t.Fatal(err)
	}
	got, found := findingOf(preview.Obstacles, "pages.move_template_key_taken")
	if !found || got.Params["key"] != "how_we_work" {
		t.Errorf("the obstacles %v, want pages.move_template_key_taken with the key how_we_work", preview.Obstacles)
	}
	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: guide.ID, TargetHubID: private}); code(err) != "pages.move_template_key_taken" {
		t.Errorf("the move answered %v", err)
	}
	if f.store.pages[guide.ID].HubID != hub {
		t.Error("the guide moved")
	}
	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: free.ID, TargetHubID: private}); err != nil {
		t.Errorf("a page under a key the target does not mark: %v", err)
	}
}

func (s *store) MoveToHub(ctx context.Context, id, hubID, by shared.ID, at time.Time) (int, error) {
	pages, _ := s.Subtree(ctx, id, true, domain.MaxPagesPerHub)
	for _, page := range pages {
		page.HubID, page.DailyFor, page.UpdatedBy, page.UpdatedAt = hubID, nil, by, at
		page.Version++
		s.pages[page.ID] = page
	}
	return len(pages), nil
}

// A move's audit entry names the restrictions it rewrote, by page: one narrowed to the target's
// readers and one newly restricted with the restriction above it - no account and no title
// (rule 10).
func TestAMovesAuditEntryNamesTheRestrictionsItRewrote(t *testing.T) {
	ctx := context.Background()
	f := newFixture()
	root := f.create(t, anna, hub, "", "Salaries", "")
	child := f.create(t, anna, hub, root.ID, "Band A", "")
	open := f.create(t, anna, hub, root.ID, "Band B", "")
	if _, err := (RestrictPage{Space: f.space}).Execute(ctx, as(anna), RestrictPageCommand{PageID: root.ID, AccountIDs: []shared.ID{anna, bert}}); err != nil {
		t.Fatal(err)
	}
	changes := func(t *testing.T) map[string]any {
		t.Helper()
		last := f.trail.entries[len(f.trail.entries)-1]
		if last.Action != PageMovedToHubAction {
			t.Fatalf("the last audit entry is %s", last.Action)
		}
		return last.Changes
	}
	ids := func(change any) []string {
		entry, _ := change.(map[string]any)
		list, _ := entry["to"].([]string)
		return list
	}

	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: child.ID, TargetHubID: private}); err != nil {
		t.Fatal(err)
	}
	moved := changes(t)
	if got := ids(moved["restriction_added"]); !slices.Equal(got, []string{child.ID.String()}) {
		t.Errorf("restriction_added = %v, want the moved page that carries the restriction above it", moved["restriction_added"])
	}
	if _, held := moved["restriction_narrowed"]; held {
		t.Errorf("restriction_narrowed = %v, want none", moved["restriction_narrowed"])
	}

	if _, err := (MovePageToHub{Space: f.space}).Execute(ctx, as(anna), MovePageToHubCommand{PageID: root.ID, TargetHubID: private}); err != nil {
		t.Fatal(err)
	}
	moved = changes(t)
	if got := ids(moved["restriction_narrowed"]); !slices.Equal(got, []string{root.ID.String()}) {
		t.Errorf("restriction_narrowed = %v, want the page whose restriction lost Bert", moved["restriction_narrowed"])
	}
	if _, held := moved["restriction_added"]; held {
		t.Errorf("restriction_added = %v, want none", moved["restriction_added"])
	}
	for field, change := range moved {
		for _, id := range ids(change) {
			if id == anna.String() || id == bert.String() || id == open.ID.String() {
				t.Errorf("%s names %s", field, id)
			}
		}
	}
}
