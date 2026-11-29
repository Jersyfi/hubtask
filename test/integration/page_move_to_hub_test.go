// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// ownHub seeds a hub of the tenant through the superuser, as the planning fixtures do.
func ownHub(ctx context.Context, t *testing.T, tenant, author shared.ID) shared.ID {
	t.Helper()
	hub := freshID(t)
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO container (id, tenant_id, type, name, order_key, created_by)
		VALUES ($1, $2, 'HUB', $3, 'a0', $4)`, hub.String(), tenant.String(), freshName(t), author.String()); err != nil {
		t.Fatalf("seeding the hub: %v", err)
	}
	return hub
}

// Contract §8: a page moves to another hub with every page under it - one in the trash included -
// a daily note among them becomes an ordinary note, and a page beside it stays.
func TestAPageAndThePagesUnderItMoveToAnotherHub(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	from, to := ownHub(ctx, t, tenant, author), ownHub(ctx, t, tenant, author)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	day := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	pages := postgres.NewPageRepository()
	root, child, trashed, beside := freshID(t), freshID(t), freshID(t), freshID(t)
	page := func(id, parent shared.ID, title string) knowledge.Page {
		return knowledge.Page{
			ID: id, HubID: from, ParentID: parent, Title: title, OrderKey: "a0",
			CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
		}
	}
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		r := page(root, "", "Handbook")
		r.DailyFor = &day
		for _, p := range []knowledge.Page{r, page(child, root, "Travel"), page(trashed, child, "Old"), page(beside, "", "Stays")} {
			if err := pages.Insert(ctx, p); err != nil {
				return err
			}
		}
		_, err := pages.Trash(ctx, trashed, author, shared.ActorUser, now)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	var moved int
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		var err error
		moved, err = pages.MoveToHub(ctx, root, to, author, now.Add(time.Minute))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if moved != 3 {
		t.Errorf("moved %d pages, want the page, its child and the trashed one under it", moved)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		for id, want := range map[shared.ID]shared.ID{root: to, child: to, trashed: to, beside: from} {
			found, err := pages.Find(ctx, id)
			if err != nil {
				return err
			}
			if found.HubID != want {
				t.Errorf("%s is in %s, want %s", found.Title, found.HubID, want)
			}
			if id == root && (found.DailyFor != nil || found.Version != 2) {
				t.Errorf("the moved daily note %+v", found)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Gate SG-3: another workspace's page is not moved, whatever its id.
func TestAPageMoveToAnotherHubCannotReachAnotherTenant(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, stranger := seedOwnTenant(ctx, t)
	from, theirs := ownHub(ctx, t, tenant, author), ownHub(ctx, t, other, stranger)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	pages, id := postgres.NewPageRepository(), freshID(t)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		return pages.Insert(ctx, knowledge.Page{
			ID: id, HubID: from, Title: "Mine", OrderKey: "a0",
			CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
		})
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		moved, err := pages.MoveToHub(ctx, id, theirs, stranger, now)
		if moved != 0 {
			t.Errorf("another workspace moved %d pages", moved)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		found, err := pages.Find(ctx, id)
		if err == nil && (found.HubID != from || found.Version != 1) {
			t.Errorf("the page changed: %+v", found)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// A move of a page alone would part it from a language variant outside the pages that move, or from
// its source - a trashed variant included; a link among the pages that move parts nothing.
func TestTheLanguageLinksAMoveWouldSplitAreCounted(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, _ := seedOwnTenant(ctx, t)
	from := ownHub(ctx, t, tenant, author)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	pages, variants := postgres.NewPageRepository(), postgres.PageLanguageVariantRepository{}
	source, german, french, guide, underIt := freshID(t), freshID(t), freshID(t), freshID(t), freshID(t)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for _, p := range []struct {
			id, parent shared.ID
			title      string
		}{{source, "", "Reset"}, {german, "", "Zurücksetzen"}, {french, "", "Mot de passe"}, {guide, "", "Guide"}, {underIt, guide, "Leitfaden"}} {
			if err := pages.Insert(ctx, knowledge.Page{
				ID: p.id, HubID: from, ParentID: p.parent, Title: p.title, OrderKey: "a0",
				CreatedBy: author, CreatedAt: now, UpdatedBy: author, UpdatedAt: now, Version: 1,
			}); err != nil {
				return err
			}
		}
		for _, link := range []knowledge.LanguageLink{
			{PageID: german, SourceID: source, Language: "de"},
			{PageID: french, SourceID: source, Language: "fr"},
			{PageID: underIt, SourceID: guide, Language: "de"},
		} {
			if err := variants.Link(ctx, link); err != nil {
				return err
			}
		}
		_, err := pages.Trash(ctx, french, author, shared.ActorUser, now)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		for _, tc := range []struct {
			name string
			ids  []shared.ID
			want int
		}{
			{"the source", []shared.ID{source}, 2},
			{"a variant", []shared.ID{german}, 1},
			{"the source with its variants", []shared.ID{source, german, french}, 0},
			{"a page with its variant under it", []shared.ID{guide, underIt}, 0},
		} {
			got, err := variants.LinksAcross(ctx, tc.ids)
			if err != nil {
				return err
			}
			if got != tc.want {
				t.Errorf("%s: %d links across, want %d", tc.name, got, tc.want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// Gate SG-3: another workspace counts none of these links, whatever the ids.
	if err := read(ctx, t, other, func(ctx context.Context) error {
		got, err := variants.LinksAcross(ctx, []shared.ID{source})
		if got != 0 {
			t.Errorf("another workspace counted %d links", got)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// configuration.md §6: a template's page keeps its mark when it moves to another hub, so the old
// hub's list no longer shows it and the target's does; a key the target marks already is what
// the move is refused for. Gate SG-3: another workspace reads no key taken and moves no mark.
func TestATemplatePagesMarkMovesWithItToAnotherHub(t *testing.T) {
	ctx := context.Background()
	tenant, author := seedOwnTenant(ctx, t)
	other, stranger := seedOwnTenant(ctx, t)
	from, to, third := ownHub(ctx, t, tenant, author), ownHub(ctx, t, tenant, author), ownHub(ctx, t, tenant, author)
	theirs := ownHub(ctx, t, other, stranger)
	now := time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC)
	pages, marks := postgres.NewPageRepository(), postgres.TemplatePageRepository{}
	guide, under, elsewhere := freshID(t), freshID(t), freshID(t)
	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		for _, p := range []knowledge.Page{
			{ID: guide, HubID: from, Title: "How we work", OrderKey: "a0"},
			{ID: under, HubID: from, ParentID: guide, Title: "Glossary", OrderKey: "a0"},
			{ID: elsewhere, HubID: third, Title: "How we work here", OrderKey: "a0"},
		} {
			p.CreatedBy, p.CreatedAt, p.UpdatedBy, p.UpdatedAt, p.Version = author, now, author, now, 1
			if err := pages.Insert(ctx, p); err != nil {
				return err
			}
		}
		for _, m := range []struct {
			hub, page shared.ID
			key       string
		}{{from, guide, "how_we_work"}, {from, under, "glossary"}, {third, elsewhere, "how_we_work"}} {
			if _, err := marks.Mark(ctx, m.hub, m.page, m.key, now); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		for _, tc := range []struct {
			hub  shared.ID
			want []string
		}{{third, []string{"how_we_work"}}, {to, nil}} {
			taken, err := marks.KeysTakenAt(ctx, []shared.ID{guide, under}, tc.hub)
			if err != nil {
				return err
			}
			if !slices.Equal(taken, tc.want) {
				t.Errorf("the keys taken at %s are %v, want %v", tc.hub, taken, tc.want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, other, func(ctx context.Context) error {
		taken, err := marks.KeysTakenAt(ctx, []shared.ID{guide, under}, third)
		if len(taken) != 0 {
			t.Errorf("another workspace reads the keys %v taken", taken)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := write(ctx, t, other, func(ctx context.Context) error {
		_, err := pages.MoveToHub(ctx, guide, theirs, stranger, now)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		listed, err := marks.List(ctx, from)
		if len(listed) != 2 {
			t.Errorf("after another workspace's move the hub lists %d template pages, want 2", len(listed))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}

	if err := write(ctx, t, tenant, func(ctx context.Context) error {
		_, err := pages.MoveToHub(ctx, guide, to, author, now.Add(time.Minute))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := read(ctx, t, tenant, func(ctx context.Context) error {
		for hub, want := range map[shared.ID][]string{from: nil, to: {"glossary", "how_we_work"}, third: {"how_we_work"}} {
			listed, err := marks.List(ctx, hub)
			if err != nil {
				return err
			}
			var keys []string
			for _, p := range listed {
				keys = append(keys, p.Key)
			}
			if !slices.Equal(keys, want) {
				t.Errorf("the hub %s lists the template pages %v, want %v", hub, keys, want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
