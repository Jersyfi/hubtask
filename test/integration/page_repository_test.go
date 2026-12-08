// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/integration"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/shared/secret"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

func seedSpace(ctx context.Context, t *testing.T) (hub, root, child shared.ID) {
	t.Helper()
	seedContainerTenants(ctx, t)
	hub, root, child = freshID(t), freshID(t), freshID(t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if _, err := containerRepo().Insert(ctx, containerIn(tenantA, authorA, hub, freshName(t), "a0")); err != nil {
			return err
		}
		for _, page := range []knowledge.Page{
			{ID: root, HubID: hub, Title: "Handbook", Body: "Our budget plan, see [x](hubtask:page/" + child.String() + ")",
				OrderKey: "a0", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1},
			{ID: child, HubID: hub, ParentID: root, Title: "Onboarding", Body: "Day one",
				OrderKey: "a0", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1},
		} {
			if err := repo.Insert(ctx, page); err != nil {
				return err
			}
		}
		return repo.InsertVersion(ctx, knowledge.Version{PageID: root, Seq: 1, Title: "Handbook", Body: "x", AuthorID: authorA, CreatedAt: at})
	}); err != nil {
		t.Fatal(err)
	}
	return hub, root, child
}

// A space's tree, a page's ancestors and subtree, search, backlinks, trash and restore read what
// was written (migration 0238); a word finds the page with its passage and a trashed page is left
// out (UC-DOC-01 check 3).
func TestASpaceIsReadAsItWasWritten(t *testing.T) {
	ctx := context.Background()
	hub, root, child := seedSpace(ctx, t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 29, 10, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		tree, err := repo.List(ctx, hub, false, false, false, 100)
		if err != nil || len(tree) != 2 || tree[0].ID != root || tree[0].Body != "" || tree[1].Head != "Day one" {
			t.Errorf("tree %+v, %v", tree, err)
		}
		ancestors, err := repo.Ancestors(ctx, child)
		if err != nil || len(ancestors) != 1 || ancestors[0].ID != root {
			t.Errorf("ancestors %+v, %v", ancestors, err)
		}
		hits, err := repo.Search(ctx, repository.PageQuery{Text: "budget", HubIDs: []shared.ID{hub}, Limit: 10})
		if err != nil || len(hits) != 1 || hits[0].ID != root {
			t.Errorf("hits %+v, %v", hits, err)
		}
		backlinks, err := repo.Backlinks(ctx, "PAGE", child, 10)
		if err != nil || len(backlinks) != 1 || backlinks[0].SourceID != root || backlinks[0].HubID != hub {
			t.Errorf("backlinks %+v, %v", backlinks, err)
		}
		if n, err := repo.Trash(ctx, root, authorA, shared.ActorUser, at); err != nil || n != 2 {
			t.Errorf("trashed %d, %v; want the page and the one under it", n, err)
		}
		if tree, _ := repo.List(ctx, hub, true, false, false, 100); len(tree) != 0 {
			t.Errorf("a trashed page stayed in the tree: %+v", tree)
		}
		if n, err := repo.Restore(ctx, root, authorA, at, at.Add(time.Minute)); err != nil || n != 2 {
			t.Errorf("restored %d, %v", n, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Another workspace finds no page, no version, no comment and no hit, and changes nothing.
func TestAPageIsInvisibleToTheWorkspaceNextDoor(t *testing.T) {
	ctx := context.Background()
	hub, root, child := seedSpace(ctx, t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 29, 10, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := repo.Find(ctx, root); err == nil {
			t.Error("the workspace next door found the page")
		}
		if _, err := repo.FindForUpdate(ctx, root); err == nil {
			t.Error("the workspace next door locked the page")
		}
		if err := repo.Update(ctx, knowledge.Page{ID: root, Title: "x", OrderKey: "a0", UpdatedBy: authorB, UpdatedAt: at}, 1); err == nil {
			t.Error("the workspace next door wrote the page")
		}
		if tree, _ := repo.List(ctx, hub, true, false, false, 100); len(tree) != 0 {
			t.Error("the workspace next door read the tree")
		}
		if n, _ := repo.Count(ctx, hub); n != 0 {
			t.Error("the workspace next door counted the pages")
		}
		if trashed, _ := repo.Trashed(ctx, hub, 10); len(trashed) != 0 {
			t.Error("the workspace next door read the trash")
		}
		if up, _ := repo.Ancestors(ctx, child); len(up) != 0 {
			t.Error("the workspace next door read the ancestors")
		}
		if down, _ := repo.Subtree(ctx, root, true, 10); len(down) != 0 {
			t.Error("the workspace next door read the subtree")
		}
		if key, _ := repo.LastOrderKey(ctx, hub, ""); key != "" {
			t.Error("the workspace next door read the order")
		}
		if n, _ := repo.Trash(ctx, root, authorB, shared.ActorUser, at); n != 0 {
			t.Error("the workspace next door trashed the page")
		}
		if n, _ := repo.Restore(ctx, root, authorB, at, at); n != 0 {
			t.Error("the workspace next door restored the page")
		}
		if hits, _ := repo.Search(ctx, repository.PageQuery{Text: "budget", HubIDs: []shared.ID{hub}, Limit: 10}); len(hits) != 0 {
			t.Error("the workspace next door searched the page")
		}
		if summaries, _ := repo.Summaries(ctx, []shared.ID{root}); len(summaries) != 0 {
			t.Error("the workspace next door resolved the page")
		}
		if backlinks, _ := repo.Backlinks(ctx, "PAGE", child, 10); len(backlinks) != 0 {
			t.Error("the workspace next door read the backlinks")
		}
		if _, found, _ := repo.LastVersion(ctx, root); found {
			t.Error("the workspace next door read the history")
		}
		if versions, _ := repo.Versions(ctx, root, 0, 10); len(versions) != 0 {
			t.Error("the workspace next door listed the history")
		}
		if _, err := repo.Version(ctx, root, 1); err == nil {
			t.Error("the workspace next door read a version")
		}
		if err := repo.NameVersion(ctx, root, 1, "x"); err == nil {
			t.Error("the workspace next door named a version")
		}
		if comments, _ := repo.Comments(ctx, root, 10); len(comments) != 0 {
			t.Error("the workspace next door read the comments")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// A comment on another workspace's page meets no page to belong to.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return repo.InsertComment(ctx, knowledge.Comment{ID: freshID(t), PageID: root, AuthorID: authorB, Body: "x", CreatedAt: at})
	}); err == nil {
		t.Error("the workspace next door commented on the page")
	}
}

// The initial sync's page walk (offline reading) answers a workspace's own living pages with their
// bodies, and none of the workspace next door's.
func TestThePageWalkStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	_, root, child := seedSpace(ctx, t)
	snapshot := postgres.NewSnapshotRepository()
	seen := func(tenant shared.ID) map[shared.ID]string {
		found := map[shared.ID]string{}
		if err := write(ctx, t, tenant, func(ctx context.Context) error {
			pages, err := snapshot.Pages(ctx, "", 5000)
			for _, page := range pages {
				found[page.ID] = page.Body
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return found
	}
	own := seen(tenantA)
	if own[child] != "Day one" || own[root] == "" {
		t.Errorf("the workspace's walk holds %v, want both pages with their bodies", own)
	}
	next := seen(tenantB)
	if _, found := next[root]; found {
		t.Errorf("the workspace next door walked the page: %v", next)
	}
	if _, found := next[child]; found {
		t.Errorf("the workspace next door walked the page: %v", next)
	}
}

// A restriction narrows down the tree and keeps the page off the walk; a share and a personal
// space are read back; the workspace next door sees none of them (migration 0268).
func TestAPagesAccessIsReadAsWrittenAndStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	hub, root, child := seedSpace(ctx, t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 29, 11, 0, 0, 0, time.UTC)
	day := time.Date(2026, 10, 30, 0, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		page, err := repo.Find(ctx, root)
		if err != nil {
			return err
		}
		page.Restricted, page.UpdatedBy, page.UpdatedAt = true, authorA, at
		if err := repo.Restrict(ctx, page, []shared.ID{authorA}, page.Version); err != nil {
			return err
		}
		readers, err := repo.Readers(ctx, []shared.ID{root, child})
		if err != nil || !readers[child].Restricted || !readers[child].Admits(authorA) || readers[child].Admits(authorB) {
			t.Errorf("readers %+v, %v", readers, err)
		}
		// Other tests keep pages in the same workspace; none of this hub's may be on the walk.
		walked, _ := postgres.NewSnapshotRepository().Pages(ctx, "", 1000)
		for _, page := range walked {
			if page.HubID == hub {
				t.Errorf("the walk carried a restricted page: %+v", page)
			}
		}
		if added, err := repo.InsertShare(ctx, knowledge.Share{PageID: child, AccountID: authorA, GrantedBy: authorA, GrantedAt: at}); err != nil || !added {
			t.Errorf("share %v, %v", added, err)
		}
		if held, _ := repo.SharedWith(ctx, child, authorA); !held {
			t.Error("the share was not read back")
		}
		if claimed, err := repo.ClaimPersonalSpace(ctx, authorA, hub, at); err != nil || claimed != hub {
			t.Errorf("claimed %v, %v", claimed, err)
		}
		note := knowledge.Page{ID: freshID(t), HubID: hub, Title: "2026-10-30", OrderKey: "b0", DailyFor: &day,
			CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1}
		if err := repo.Insert(ctx, note); err != nil {
			return err
		}
		if id, found, err := repo.DailyNote(ctx, hub, day); err != nil || !found || id != note.ID {
			t.Errorf("daily note %v %v, %v", id, found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if readers, _ := repo.Readers(ctx, []shared.ID{child}); readers[child].Restricted {
			t.Error("the workspace next door read the restriction")
		}
		if to, _ := repo.RestrictedTo(ctx, root); len(to) != 0 {
			t.Error("the workspace next door read who the page is restricted to")
		}
		if held, _ := repo.SharedWith(ctx, child, authorA); held {
			t.Error("the workspace next door read the share")
		}
		if shares, _ := repo.Shares(ctx, child, 10); len(shares) != 0 {
			t.Error("the workspace next door listed the shares")
		}
		if _, found, _ := repo.PersonalSpace(ctx, authorA); found {
			t.Error("the workspace next door read the personal space")
		}
		if _, found, _ := repo.DailyNote(ctx, hub, day); found {
			t.Error("the workspace next door read the daily note")
		}
		if removed, _ := repo.DeleteShare(ctx, child, authorA); removed {
			t.Error("the workspace next door removed the share")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-DOC-08 check 4: a public link is found by its token in its own workspace alone, a new one
// replaces the old, and taking it away leaves nothing to find (migration 0269).
func TestAPagesPublicLinkIsFoundByItsTokenInItsWorkspaceAlone(t *testing.T) {
	ctx := context.Background()
	_, root, _ := seedSpace(ctx, t)
	links := postgres.NewPagePublicLinkRepository(security.NewPageLinkHasher(secret.New(feedSecret)))
	at := time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)
	mint := func(tenant shared.ID, fill byte) integration.PageLinkToken {
		token, err := integration.NewPageLinkToken(tenant, bytes.Repeat([]byte{fill}, integration.PageLinkTokenSecretBytes))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	first, second := mint(tenantA, 1), mint(tenantA, 2)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		link := knowledge.PublicLink{PageID: root, CreatedBy: authorA, CreatedAt: at}
		if err := links.Put(ctx, link, first); err != nil {
			return err
		}
		if found, err := links.FindByToken(ctx, first); err != nil || found.PageID != root || found.CreatedBy != authorA {
			t.Errorf("by token %+v, %v", found, err)
		}
		if err := links.Put(ctx, link, second); err != nil {
			return err
		}
		if _, err := links.FindByToken(ctx, first); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the replaced token still answers: %v", err)
		}
		if _, found, err := links.Find(ctx, root); err != nil || !found {
			t.Errorf("find %v, %v", found, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := links.FindByToken(ctx, second); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("the workspace next door found the link: %v", err)
		}
		if removed, _ := links.Delete(ctx, root); removed {
			t.Error("the workspace next door removed the link")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if removed, err := links.Delete(ctx, root); err != nil || !removed {
			t.Errorf("delete %v, %v", removed, err)
		}
		if _, err := links.FindByToken(ctx, second); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("a removed link answers: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-DOC-13: an article is published to one service, found by its words there, counted and
// rated, and read in its own workspace alone (migration 0271).
func TestAnArticleIsFoundInItsServiceAndStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	_, root, child := seedSpace(ctx, t)
	collection := collectionFor(ctx, t, tenantA, authorA)
	articles := postgres.NewPageArticleRepository()
	at := time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, page := range []shared.ID{root, child} {
			if added, err := articles.Publish(ctx, knowledge.Article{PageID: page, CollectionID: collection, PublishedBy: authorA, PublishedAt: at}); err != nil || !added {
				t.Errorf("publish %v, %v", added, err)
			}
		}
		hits, err := articles.Search(ctx, collection, "budget", nil, 10)
		if err != nil || len(hits) != 1 || hits[0].PageID != root {
			t.Errorf("search %+v, %v", hits, err)
		}
		if err := articles.CountView(ctx, child, collection); err != nil {
			return err
		}
		if err := articles.Rate(ctx, child, collection, authorA, true, at); err != nil {
			return err
		}
		if err := articles.Rate(ctx, child, collection, authorA, false, at); err != nil {
			return err
		}
		of, err := articles.Of(ctx, child)
		if err != nil || len(of) != 1 || of[0].Views != 1 || of[0].Helpful != 0 || of[0].Unhelpful != 1 {
			t.Errorf("of %+v, %v", of, err)
		}
		if top, _ := articles.Search(ctx, collection, "", nil, 10); len(top) != 2 || top[0].PageID != child {
			t.Errorf("the most read does not come first: %+v", top)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if hits, _ := articles.Search(ctx, collection, "", nil, 10); len(hits) != 0 {
			t.Error("the workspace next door found the articles")
		}
		if source, _ := articles.Source(ctx, root, collection); !source.IsZero() {
			t.Error("the workspace next door read the publication")
		}
		if removed, _ := articles.Unpublish(ctx, root, collection); removed {
			t.Error("the workspace next door unpublished the article")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-DOC-13 check 5 (PO-4, migration 0420): a page shared as a space reaches its service with
// every live page under it - found, read through the space - except a restricted page and what
// lies under it; the workspace next door neither reads nor lists it.
func TestASpaceReachesItsServiceWithoutItsRestrictedBranch(t *testing.T) {
	ctx := context.Background()
	hub, root, child := seedSpace(ctx, t)
	collection := collectionFor(ctx, t, tenantA, authorA)
	articles := postgres.NewPageArticleRepository()
	pages := postgres.NewPageRepository()
	at := time.Date(2026, 11, 14, 9, 0, 0, 0, time.UTC)
	secret, below := freshID(t), freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, page := range []knowledge.Page{
			{ID: secret, HubID: hub, ParentID: root, Title: "Internal budget", Body: "budget for the team",
				OrderKey: "a1", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1},
			{ID: below, HubID: hub, ParentID: secret, Title: "Below", Body: "budget detail",
				OrderKey: "a0", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1},
		} {
			if err := pages.Insert(ctx, page); err != nil {
				return err
			}
		}
		restricted := knowledge.Page{ID: secret, UpdatedBy: authorA, UpdatedAt: at}
		if err := pages.Restrict(ctx, restricted, []shared.ID{authorA}, 1); err != nil {
			return err
		}
		if added, err := articles.Publish(ctx, knowledge.Article{PageID: root, CollectionID: collection, PublishedBy: authorA, PublishedAt: at}); err != nil || !added {
			t.Errorf("publish %v, %v", added, err)
		}
		if source, err := articles.Source(ctx, child, collection); err != nil || !source.IsZero() {
			t.Errorf("a single article carried its subpage: %v, %v", source, err)
		}
		if again, err := articles.Publish(ctx, knowledge.Article{PageID: root, CollectionID: collection, PublishedBy: authorA, PublishedAt: at}); err != nil || again {
			t.Errorf("publishing twice the same way changed %v, %v", again, err)
		}
		if widened, err := articles.Publish(ctx, knowledge.Article{PageID: root, CollectionID: collection, WithSubpages: true, PublishedBy: authorA, PublishedAt: at}); err != nil || !widened {
			t.Errorf("sharing as a space %v, %v", widened, err)
		}
		if source, err := articles.Source(ctx, child, collection); err != nil || source != root {
			t.Errorf("the subpage is read through %v, %v", source, err)
		}
		for _, hidden := range []shared.ID{secret, below} {
			if source, _ := articles.Source(ctx, hidden, collection); source != root {
				t.Errorf("the source of a restricted branch is the application's to refuse, got %v", source)
			}
		}
		hits, err := articles.Search(ctx, collection, "day", nil, 10)
		if err != nil || len(hits) != 1 || hits[0].PageID != child {
			t.Errorf("search under the space %+v, %v", hits, err)
		}
		if hits, _ := articles.Search(ctx, collection, "detail", nil, 10); len(hits) != 0 {
			t.Errorf("the restricted branch was found: %+v", hits)
		}
		spaces, err := articles.Shared(ctx, collection)
		if err != nil || len(spaces) != 1 || spaces[0].PageID != root || !spaces[0].WithSubpages ||
			len(spaces[0].Pages) != 1 || spaces[0].Pages[0].PageID != child || spaces[0].Pages[0].ParentID != root {
			t.Errorf("shared %+v, %v", spaces, err)
		}
		of, err := articles.Of(ctx, root)
		if err != nil || len(of) != 1 || !of[0].WithSubpages {
			t.Errorf("of %+v, %v", of, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if spaces, _ := articles.Shared(ctx, collection); len(spaces) != 0 {
			t.Error("the workspace next door listed the space")
		}
		if source, _ := articles.Source(ctx, child, collection); !source.IsZero() {
			t.Error("the workspace next door read a page under the space")
		}
		if hits, _ := articles.Search(ctx, collection, "day", nil, 10); len(hits) != 0 {
			t.Error("the workspace next door found a page under the space")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A page written in another language is linked to its source under one tag each, offered and
// found in the reader's language - the exact tag, then the language alone, then the source - and
// the workspace next door neither reads nor changes the link (migration 0321, UC-DOC-13 check 4).
func TestAnArticlesLanguageVariantIsOfferedInItsWorkspaceAlone(t *testing.T) {
	ctx := context.Background()
	hub, root, _ := seedSpace(ctx, t)
	collection := collectionFor(ctx, t, tenantA, authorA)
	pages, articles, variants := postgres.NewPageRepository(), postgres.NewPageArticleRepository(), postgres.PageLanguageVariantRepository{}
	german, austrian := freshID(t), freshID(t)
	at := time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for _, page := range []knowledge.Page{
			{ID: german, HubID: hub, Title: "Haushalt", Body: "Unser Haushaltsplan", ContentLanguage: "de",
				OrderKey: "a1", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1},
			{ID: austrian, HubID: hub, Title: "Budget (AT)", Body: "Unser Budgetplan in Wien", ContentLanguage: "de-AT",
				OrderKey: "a2", CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1},
		} {
			if err := pages.Insert(ctx, page); err != nil {
				return err
			}
		}
		for _, link := range []knowledge.LanguageLink{
			{PageID: german, SourceID: root, Language: "de"},
			{PageID: austrian, SourceID: root, Language: "de-AT"},
		} {
			if err := variants.Link(ctx, link); err != nil {
				return err
			}
		}
		_, err := articles.Publish(ctx, knowledge.Article{PageID: root, CollectionID: collection, PublishedBy: authorA, PublishedAt: at})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return variants.Link(ctx, knowledge.LanguageLink{PageID: austrian, SourceID: root, Language: "DE"})
	}); detailOf(err) != "pages.variant_language_taken" {
		t.Fatalf("a second page under one tag answered %v", err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		source, tag, err := variants.SourceOf(ctx, austrian)
		if err != nil || source != root || tag != "de-AT" {
			t.Errorf("SourceOf %v %q %v", source, tag, err)
		}
		if listed, err := variants.VariantsOf(ctx, root); err != nil || len(listed) != 2 || listed[0].PageID != german {
			t.Errorf("VariantsOf %+v %v", listed, err)
		}
		for _, tc := range []struct {
			languages []string
			text      string
			title     string
			language  string
		}{
			{[]string{"de-at", "de"}, "", "Budget (AT)", "de-AT"},
			{[]string{"de-ch", "de"}, "Haushaltsplan", "Haushalt", "de"},
			{[]string{"fr"}, "budget", "Handbook", ""},
			{nil, "", "Handbook", ""},
		} {
			hits, err := articles.Search(ctx, collection, tc.text, tc.languages, 10)
			if err != nil || len(hits) != 1 || hits[0].PageID != root || hits[0].Title != tc.title || hits[0].ContentLanguage != tc.language {
				t.Errorf("search in %v for %q: %+v %v", tc.languages, tc.text, hits, err)
			}
		}
		if hits, _ := articles.Search(ctx, collection, "Haushaltsplan", []string{"fr"}, 10); len(hits) != 0 {
			t.Errorf("a variant's words found the article in another language: %+v", hits)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if source, _, _ := variants.SourceOf(ctx, austrian); !source.IsZero() {
			t.Error("the workspace next door read the link")
		}
		if listed, _ := variants.VariantsOf(ctx, root); len(listed) != 0 {
			t.Error("the workspace next door listed the variants")
		}
		if removed, _ := variants.Unlink(ctx, german); removed {
			t.Error("the workspace next door unlinked the variant")
		}
		if err := variants.Link(ctx, knowledge.LanguageLink{PageID: german, SourceID: root, Language: "fr"}); err == nil {
			t.Error("the workspace next door linked the page")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if removed, err := variants.Unlink(ctx, german); err != nil || !removed {
			t.Errorf("Unlink %v %v", removed, err)
		}
		if removed, _ := variants.Unlink(ctx, german); removed {
			t.Error("a page of its own was unlinked again")
		}
		hits, err := articles.Search(ctx, collection, "", []string{"de-ch", "de"}, 10)
		if err != nil || len(hits) != 1 || hits[0].Title != "Handbook" {
			t.Errorf("an unlinked variant was offered: %+v %v", hits, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A picture a page holds is counted once and found through the page, a trashed page serves it no
// more, and the workspace next door neither attaches nor finds it (migration 0272,
// UC-DOC-14 check 4).
func TestAPagesPicturesStayInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	_, root, _ := seedSpace(ctx, t)
	picture := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `INSERT INTO media_object (id, tenant_id, storage_key, mime_type, byte_size, usage, status)
		VALUES ($1, $2, $3, 'image/png', 12, 'ATTACHMENT', 'READY')`,
		picture.String(), tenantA.String(), "test/"+picture.String()); err != nil {
		t.Fatalf("the picture: %v", err)
	}
	repo := postgres.NewPageRepository()
	media := postgres.NewMediaRepository(pageCursors())
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		for range 2 {
			if err := repo.AttachMedia(ctx, root, picture); err != nil {
				return err
			}
		}
		if n, err := repo.CountMedia(ctx, root); err != nil || n != 1 {
			t.Errorf("held %d, %v", n, err)
		}
		pages, err := media.ReferencingPages(ctx, picture)
		if err != nil || len(pages) != 1 || pages[0] != root {
			t.Errorf("pages %v, %v", pages, err)
		}
		if _, err := repo.Trash(ctx, root, authorA, shared.ActorUser, time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)); err != nil {
			return err
		}
		if pages, _ := media.ReferencingPages(ctx, picture); len(pages) != 0 {
			t.Errorf("a trashed page served the picture: %v", pages)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The refused attach aborts its transaction, so it is the transaction's answer.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return repo.AttachMedia(ctx, root, picture)
	}); err == nil {
		t.Error("the workspace next door attached a picture to the page")
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		if pages, _ := media.ReferencingPages(ctx, picture); len(pages) != 0 {
			t.Error("the workspace next door found the page holding the picture")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A page's labels are written as a set, narrow a search - alone, with a text, by first author and
// by the moment of the last change - and count in the space's facet; the workspace next door
// neither writes, reads, counts nor finds them (migration 0304, UC-DOC-01 check 9).
func TestAPagesLabelsNarrowASearchInItsWorkspaceAlone(t *testing.T) {
	ctx := context.Background()
	hub, root, child := seedSpace(ctx, t)
	repo := postgres.NewPageRepository()
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := repo.SetLabels(ctx, root, []string{"hr", "how-to"}); err != nil {
			return err
		}
		if err := repo.SetLabels(ctx, root, []string{"hr", "policy"}); err != nil {
			return err
		}
		if err := repo.SetLabels(ctx, child, []string{"hr"}); err != nil {
			return err
		}
		labels, err := repo.Labels(ctx, []shared.ID{root, child})
		if err != nil || len(labels[root]) != 2 || labels[root][0] != "hr" || labels[root][1] != "policy" || len(labels[child]) != 1 {
			t.Errorf("labels %v, %v", labels, err)
		}
		rows, err := repo.SpaceLabels(ctx, hub, 100)
		if err != nil || len(rows) != 3 {
			t.Errorf("the space's labels %v, %v", rows, err)
		}
		if hits, err := repo.Search(ctx, repository.PageQuery{HubIDs: []shared.ID{hub}, Label: "policy", Limit: 10}); err != nil ||
			len(hits) != 1 || hits[0].ID != root || hits[0].Excerpt != "" {
			t.Errorf("by label alone %+v, %v", hits, err)
		}
		if hits, _ := repo.Search(ctx, repository.PageQuery{Text: "budget", HubIDs: []shared.ID{hub}, Label: "hr", AuthorID: authorA, Limit: 10}); len(hits) != 1 ||
			hits[0].CreatedBy != authorA || hits[0].CreatedAt.IsZero() {
			t.Errorf("by text, label and author %+v", hits)
		}
		later := time.Date(2026, 10, 29, 10, 0, 0, 0, time.UTC)
		if hits, _ := repo.Search(ctx, repository.PageQuery{HubIDs: []shared.ID{hub}, Label: "hr", UpdatedFrom: &later, Limit: 10}); len(hits) != 0 {
			t.Errorf("changed after the window opened %+v", hits)
		}
		if hits, _ := repo.Search(ctx, repository.PageQuery{HubIDs: []shared.ID{hub}, AuthorID: authorB, Limit: 10}); len(hits) != 0 {
			t.Errorf("another author's pages %+v", hits)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The page's key is deferred to the commit, so the refusal arrives there.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		return repo.SetLabels(ctx, root, []string{"stolen"})
	}); err == nil {
		t.Error("the workspace next door labelled the page")
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if labels, _ := repo.Labels(ctx, []shared.ID{root}); len(labels) != 0 {
			t.Errorf("the workspace next door read the labels %v", labels)
		}
		if rows, _ := repo.SpaceLabels(ctx, hub, 100); len(rows) != 0 {
			t.Errorf("the workspace next door counted the labels %v", rows)
		}
		if hits, _ := repo.Search(ctx, repository.PageQuery{HubIDs: []shared.ID{hub}, Label: "hr", Limit: 10}); len(hits) != 0 {
			t.Errorf("the workspace next door found %+v", hits)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// UC-DOC-15: a page's draft is read as written, replaced by the next, counted for its space while
// it waits on a published page, and invisible to the workspace next door (migration 0313).
func TestAPagesDraftIsReadAsWrittenAndStaysInItsWorkspace(t *testing.T) {
	ctx := context.Background()
	hub, root, child := seedSpace(ctx, t)
	drafts := postgres.NewPageDraftRepository()
	at := time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if err := drafts.Put(ctx, knowledge.Draft{PageID: root, Title: "Handbook", Body: "v2", UpdatedBy: authorA, UpdatedAt: at}); err != nil {
			return err
		}
		if err := drafts.Put(ctx, knowledge.Draft{PageID: root, Title: "Handbook", Body: "v3", UpdatedBy: authorA, UpdatedAt: at}); err != nil {
			return err
		}
		if err := drafts.Put(ctx, knowledge.Draft{PageID: child, Unpublished: true, UpdatedBy: authorA, UpdatedAt: at}); err != nil {
			return err
		}
		if found, ok, err := drafts.Find(ctx, root); err != nil || !ok || found.Body != "v3" || found.Unpublished {
			t.Errorf("draft %+v, %v, %v", found, ok, err)
		}
		if found, ok, err := drafts.Find(ctx, child); err != nil || !ok || !found.Unpublished || found.Body != "" {
			t.Errorf("mark %+v, %v, %v", found, ok, err)
		}
		if pending, err := drafts.Pending(ctx, hub); err != nil || pending != 1 {
			t.Errorf("pending %d, %v", pending, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, ok, err := drafts.Find(ctx, root); err != nil || ok {
			t.Errorf("the workspace next door read the draft: %v, %v", ok, err)
		}
		if removed, _ := drafts.Delete(ctx, root); removed {
			t.Error("the workspace next door removed the draft")
		}
		if pending, _ := drafts.Pending(ctx, hub); pending != 0 {
			t.Errorf("the workspace next door counted %d drafts", pending)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if removed, err := drafts.Delete(ctx, root); err != nil || !removed {
			t.Errorf("delete %v, %v", removed, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A second daily note of one day is refused by the day's index as taken, not as a failed query,
// so that the open which lost the race reads the one written.
func TestASecondDailyNoteOfADayIsTaken(t *testing.T) {
	ctx := context.Background()
	hub, _, _ := seedSpace(ctx, t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)
	day := time.Date(2026, 10, 30, 0, 0, 0, 0, time.UTC)
	note := func() knowledge.Page {
		return knowledge.Page{ID: freshID(t), HubID: hub, Title: "2026-10-30", OrderKey: "c0", DailyFor: &day,
			CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1}
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Insert(ctx, note()) }); err != nil {
		t.Fatal(err)
	}
	err := write(ctx, t, tenantA, func(ctx context.Context) error { return repo.Insert(ctx, note()) })
	if problem := shared.AsError(err); problem == nil || problem.DetailCode != "pages.daily_note_taken" {
		t.Fatalf("the second note answered %v", err)
	}
}

// A page written again under an identifier already taken - an offline create replayed, a client's
// id reused - is refused as taken, a conflict to look up rather than a failure to retry.
func TestAPageUnderATakenIdentifierIsRefusedAsTaken(t *testing.T) {
	ctx := context.Background()
	hub, root, _ := seedSpace(ctx, t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 30, 9, 0, 0, 0, time.UTC)
	err := write(ctx, t, tenantA, func(ctx context.Context) error {
		return repo.Insert(ctx, knowledge.Page{ID: root, HubID: hub, Title: "Again", OrderKey: "z0",
			CreatedBy: authorA, CreatedAt: at, UpdatedBy: authorA, UpdatedAt: at, Version: 1})
	})
	if problem := shared.AsError(err); problem == nil || problem.DetailCode != "pages.id_taken" {
		t.Fatalf("the second page answered %v", err)
	}
}

// UC-WRK-18 check 10. Among pages that match equally well, the verified one comes first - also against a newer
// unverified one; a page past its review date counts as unverified. The order changes, not what
// is found (E-8, UC-DOC-01 check 3).
func TestAVerifiedPageRanksBeforeAnEquallyGoodUnverifiedOne(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	hub := freshID(t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)
	verified, lapsed, plain := freshID(t), freshID(t), freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		if _, err := containerRepo().Insert(ctx, containerIn(tenantA, authorA, hub, freshName(t), "a0")); err != nil {
			return err
		}
		for i, id := range []shared.ID{verified, lapsed, plain} {
			// The later a page was written, the higher it stood before: plain is the newest.
			written := at.Add(time.Duration(i) * time.Hour)
			page := knowledge.Page{ID: id, HubID: hub, Title: "Travel", Body: "travel expenses claim",
				OrderKey: "a" + string(rune('0'+i)), CreatedBy: authorA, CreatedAt: written, UpdatedBy: authorA, UpdatedAt: written, Version: 1}
			if err := repo.Insert(ctx, page); err != nil {
				return err
			}
		}
		future, past := at.AddDate(0, 3, 0), at.AddDate(0, -1, 0)
		for id, until := range map[shared.ID]time.Time{verified: future, lapsed: past} {
			page, err := repo.Find(ctx, id)
			if err != nil {
				return err
			}
			page.VerifiedUntil, page.VerifiedAt, page.VerifiedBy, page.OwnerID = &until, &at, authorA, authorA
			page.UpdatedAt = at
			if err := repo.Update(ctx, page, 1); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		hits, err := repo.Search(ctx, repository.PageQuery{Text: "travel", HubIDs: []shared.ID{hub}, Limit: 10, At: at.Add(24 * time.Hour)})
		if err != nil {
			return err
		}
		if len(hits) != 3 || hits[0].ID != verified {
			t.Fatalf("hits %+v, want the verified page first of three", hits)
		}
		if hits[0].VerifiedUntil == nil || hits[1].ID == verified || hits[2].ID == verified {
			t.Errorf("the verified page's date is not answered: %+v", hits)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A page's cover is read as it was written and taken away again (migration 0400, UC-DOC-16 checks 3 and 4); the
// workspace next door neither reads nor writes it.
func TestAPagesCoverIsReadAsWrittenInItsWorkspaceAlone(t *testing.T) {
	ctx := context.Background()
	_, root, _ := seedSpace(ctx, t)
	repo := postgres.NewPageRepository()
	at := time.Date(2026, 10, 29, 11, 0, 0, 0, time.UTC)
	cover := knowledge.Cover{Source: knowledge.CoverGradient, Key: "indigo-teal", Position: 30}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		page, err := repo.FindForUpdate(ctx, root)
		if err != nil {
			return err
		}
		page.Cover, page.UpdatedAt = &cover, at
		return repo.Update(ctx, page, page.Version)
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		page, err := repo.Find(ctx, root)
		if err != nil || page.Cover == nil || *page.Cover != cover {
			t.Errorf("the cover read back: %+v, %v", page.Cover, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		if _, err := repo.Find(ctx, root); err == nil {
			t.Error("the workspace next door read the covered page")
		}
		if err := repo.Update(ctx, knowledge.Page{ID: root, Title: "x", OrderKey: "a0", UpdatedBy: authorB, UpdatedAt: at, Version: 2}, 2); err == nil {
			t.Error("the workspace next door took the cover away")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		page, err := repo.FindForUpdate(ctx, root)
		if err != nil || page.Cover == nil {
			t.Errorf("the workspace next door changed the cover: %+v, %v", page.Cover, err)
			return err
		}
		page.Cover = nil
		if err := repo.Update(ctx, page, page.Version); err != nil {
			return err
		}
		again, err := repo.Find(ctx, root)
		if err != nil || again.Cover != nil {
			t.Errorf("the cover taken away: %+v, %v", again.Cover, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Without the Wiki a hub's pages are its notes alone (specification "levels", application §3.3):
// the flat list leaves out templates and language variants, the tree keeps them; a workspace next
// door naming the hub reads nothing (gate SG-3).
func TestAFlatListOfPagesLeavesTheWikisOut(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	tenant, author := seedOwnTenant(ctx, t)
	foreign, _ := seedOwnTenant(ctx, t)
	admin := adminPool(ctx, t)
	hub, _ := hubWithCollection(ctx, t, tenant, author)
	page := func(parent, source shared.ID, template bool) shared.ID {
		t.Helper()
		id := freshID(t)
		var under, from, tag any
		if !parent.IsZero() {
			under = parent.String()
		}
		if !source.IsZero() {
			from, tag = source.String(), "de"
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, parent_id, title, order_key, template,
			created_by, created_at, updated_by, updated_at, language_source_id, language_variant)
			VALUES ($1, $2, $3, $4, 'P', $9, $5, $6, now(), $6, now(), $7, $8)`,
			id.String(), tenant.String(), hub.String(), under, template, author.String(), from, tag, id.String()); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
		return id
	}
	root := page("", "", false)
	child := page(root, "", false)
	page("", "", true)
	page("", root, false)

	list := func(tenant shared.ID, flat bool) []shared.ID {
		t.Helper()
		var ids []shared.ID
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			pages, err := postgres.NewPageRepository().List(ctx, hub, false, false, flat, 100)
			for _, p := range pages {
				ids = append(ids, p.ID)
			}
			return err
		}); err != nil {
			t.Fatalf("listing the pages: %v", err)
		}
		return ids
	}
	if got := list(tenant, true); len(got) != 2 || !slices.Contains(got, root) || !slices.Contains(got, child) {
		t.Errorf("the flat list holds %v, want the two notes", got)
	}
	if got := list(tenant, false); len(got) != 4 {
		t.Errorf("the tree holds %v, want all four pages", got)
	}
	if got := list(foreign, false); len(got) != 0 {
		t.Errorf("another workspace, naming the hub, reads %v", got)
	}
}
