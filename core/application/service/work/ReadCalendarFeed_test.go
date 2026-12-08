// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	feed "github.com/Jersyfi/hubtask/core/domain/model/integration"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// accountShelf is the identity port's fake, cut to the one method a feed read needs.
type accountShelf struct {
	stored map[shared.ID]identity.Account
}

func (a *accountShelf) Find(_ context.Context, id shared.ID) (identity.Account, error) {
	found, ok := a.stored[id]
	if !ok {
		return identity.Account{}, shared.ErrNotFound.WithDetail("accountShelf.not_found")
	}
	return found, nil
}

func (a *accountShelf) FindByEmail(context.Context, string) (identity.Account, error) {
	return identity.Account{}, shared.ErrNotFound
}

// AcceptInvitation is not this fixture's concern: nothing here accepts an invitation.
func (a *accountShelf) AcceptInvitation(context.Context, shared.ID, time.Time) (bool, error) {
	return false, nil
}
func (a *accountShelf) Insert(context.Context, identity.Account) error { return nil }

// Nothing here lists accounts by kind; the method exists so the port is implemented.
func (a *accountShelf) ListOfKind(context.Context, identity.AccountKind) ([]identity.Account, error) {
	return nil, nil
}

func (a *accountShelf) UpdatePreferences(context.Context, identity.Account, time.Time) error {
	return nil
}

// Restricted answers from the shelf's own statuses, so that a test can put somebody under a
// restriction of processing by storing them that way.
func (a *accountShelf) Restricted(
	_ context.Context, accountIDs []shared.ID,
) (map[shared.ID]bool, error) {
	restricted := map[shared.ID]bool{}
	for _, accountID := range accountIDs {
		if account, found := a.stored[accountID]; found && !account.Status.ProcessingAllowed() {
			restricted[accountID] = true
		}
	}
	return restricted, nil
}

type feedReadHarness struct {
	read         ReadCalendarFeed
	feeds        *calendarFeeds
	views        *savedViews
	items        *items
	containers   *containers
	accountShelf *accountShelf
	permits      *permitting
	authorizer   *authorizer
}

func newFeedReadHarness(t *testing.T) *feedReadHarness {
	t.Helper()

	h := &feedReadHarness{
		feeds:        newCalendarFeeds(),
		views:        &savedViews{stored: map[shared.ID]view.SavedView{}},
		items:        &items{stored: map[shared.ID]domain.WorkItem{}, lastKey: "a0"},
		containers:   &containers{stored: map[shared.ID]domain.Container{}},
		accountShelf: &accountShelf{stored: map[shared.ID]identity.Account{}},
		permits:      &permitting{},
		authorizer:   &authorizer{},
	}

	h.read = ReadCalendarFeed{
		Feeds: h.feeds, Accounts: h.accountShelf,
		Export: ExportView{
			Views: h.views, Containers: h.containers, Permits: h.permits,
			Query: QueryItems{
				Items: h.items, ItemLabels: &itemLabels{}, Containers: h.containers,
				Authorizer: h.authorizer, UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now),
			},
			ItemLabels: &itemLabels{}, Audit: &sink{}, UnitOfWork: &unitOfWork{},
			Clock: clock.Fixed(now),
		},
		UnitOfWork: &unitOfWork{},
	}

	h.containers.stored[hubID] = domain.Container{
		ID: hubID, TenantID: tenantID, Type: domain.ContainerHub, Name: "Private",
		OrderKey: "a0", CreatedBy: accountID, CreatedAt: now, Version: 1,
	}
	h.containers.stored[collectionID] = domain.Container{
		ID: collectionID, TenantID: tenantID, Type: domain.ContainerCollection, ParentID: hubID,
		Name: "Shopping", OrderKey: "a0", CreatedBy: accountID, CreatedAt: now, Version: 1,
	}
	h.accountShelf.stored[accountID] = identity.Account{
		ID: accountID, TenantID: tenantID, Kind: identity.AccountUser,
		DisplayName: "Anna Beispiel", Status: identity.AccountActive, TimeZone: "Europe/Berlin",
	}
	return h
}

// subscribe puts a view, a feed and a token in place, and answers the token.
func (h *feedReadHarness) subscribe(t *testing.T, owner shared.ID, kind ...feed.FeedKind) feed.FeedToken {
	t.Helper()
	var asked feed.FeedKind
	if len(kind) > 0 {
		asked = kind[0]
	}

	saved, err := view.NewSavedView(view.NewSavedViewInput{
		ID: savedViewID, TenantID: tenantID, OwnerID: owner,
		ScopeType: view.ViewScopeCollection, ScopeID: collectionID,
		Name: "This week", Layout: "LIST_EXPANDED",
		Query:   map[string]any{"scope_container_id": collectionID.String()},
		Sharing: view.SharingPrivate,
		Now:     now,
	})
	if err != nil {
		t.Fatalf("the view was refused: %v", err)
	}
	h.views.stored[saved.ID] = saved

	subscription, err := feed.NewCalendarFeed(feed.NewCalendarFeedInput{
		ID: shared.MustParseID("0192f000-0000-7000-8000-0000000000f1"), TenantID: tenantID,
		AccountID: owner, ViewID: saved.ID, Kind: asked, Now: now,
	})
	if err != nil {
		t.Fatalf("the feed was refused: %v", err)
	}

	entropy, err := clock.FixedEntropy{Seed: 0x30}.Bytes(feed.FeedTokenSecretBytes)
	if err != nil {
		t.Fatal(err)
	}
	token, err := feed.NewFeedToken(tenantID, entropy)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.feeds.Insert(t.Context(), subscription, token); err != nil {
		t.Fatal(err)
	}
	return token
}

// The plain fetch: the owner's rows, read as the owner, in the owner's zone.
func TestAFeedAnswersTheOwnersRows(t *testing.T) {
	h := newFeedReadHarness(t)
	token := h.subscribe(t, accountID)
	h.items.result = repository.ItemQueryResult{Items: exportedItems(2)}

	exported, err := h.read.Execute(t.Context(), token)
	if err != nil {
		t.Fatalf("the fetch failed: %v", err)
	}
	if len(exported.Items) != 2 {
		t.Errorf("the feed answered %d entries", len(exported.Items))
	}
	if exported.View.Name != "This week" {
		t.Errorf("the feed is called %q", exported.View.Name)
	}
	if exported.TimeZone != "Europe/Berlin" {
		t.Errorf("the selection ran in zone %q, and the owner's is Europe/Berlin", exported.TimeZone)
	}
}

// Every refusal is the same refusal. That is the security content of this route: an oracle here
// tells whoever is trying tokens which guesses are close (T-21).
func TestEveryReasonAFeedWillNotServeLooksTheSame(t *testing.T) {
	unknown, err := feed.NewFeedToken(tenantID, mustEntropy(t, 0x90))
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]func(*feedReadHarness) feed.FeedToken{
		"a token that names nothing": func(h *feedReadHarness) feed.FeedToken {
			h.subscribe(t, accountID)
			return unknown
		},
		"a revoked feed": func(h *feedReadHarness) feed.FeedToken {
			token := h.subscribe(t, accountID)
			for id := range h.feeds.stored {
				if _, err := h.feeds.Revoke(t.Context(), id, now); err != nil {
					t.Fatal(err)
				}
			}
			return token
		},
		"a feed whose view was deleted": func(h *feedReadHarness) feed.FeedToken {
			token := h.subscribe(t, accountID)
			for id, subscription := range h.feeds.stored {
				subscription.ViewID = ""
				h.feeds.stored[id] = subscription
			}
			return token
		},
		"an owner who is gone": func(h *feedReadHarness) feed.FeedToken {
			token := h.subscribe(t, accountID)
			delete(h.accountShelf.stored, accountID)
			return token
		},
		"an owner who is disabled": func(h *feedReadHarness) feed.FeedToken {
			token := h.subscribe(t, accountID)
			account := h.accountShelf.stored[accountID]
			account.Status = identity.AccountDisabled
			h.accountShelf.stored[accountID] = account
			return token
		},
		"an owner who may no longer see the view": func(h *feedReadHarness) feed.FeedToken {
			token := h.subscribe(t, otherOwner)
			h.accountShelf.stored[otherOwner] = identity.Account{
				ID: otherOwner, TenantID: tenantID, Kind: identity.AccountUser,
				DisplayName: "Bert", Status: identity.AccountActive,
			}
			// The view is shared into a scope this owner has since been removed from.
			saved := h.views.stored[savedViewID]
			saved.OwnerID = accountID
			saved.Sharing = view.SharingScope
			h.views.stored[savedViewID] = saved
			h.permits.allow = false
			return token
		},
		"the empty token": func(h *feedReadHarness) feed.FeedToken {
			return feed.FeedToken{}
		},
	}

	for name, arrange := range cases {
		t.Run(name, func(t *testing.T) {
			h := newFeedReadHarness(t)
			token := arrange(h)

			_, err := h.read.Execute(t.Context(), token)
			refusal := shared.AsError(err)
			if refusal == nil || refusal.DetailCode != "calendar.feed_not_found" {
				t.Fatalf("refused as %v", err)
			}
			// And nothing in the answer says which of the six it was.
			if len(refusal.Params) != 0 || len(refusal.Fields) != 0 {
				t.Errorf("the refusal carries %v / %v", refusal.Params, refusal.Fields)
			}
		})
	}
}

// The feed narrows with its owner: the rows are selected under the owner's authorisation, so a
// query the owner may no longer run answers nothing rather than what it answered last year.
func TestTheFeedReadsAsItsOwnerAtFetchTime(t *testing.T) {
	h := newFeedReadHarness(t)
	token := h.subscribe(t, accountID)
	h.items.result = repository.ItemQueryResult{Items: exportedItems(1)}

	if _, err := h.read.Execute(t.Context(), token); err != nil {
		t.Fatalf("the fetch failed: %v", err)
	}
	if len(h.items.searched) != 1 {
		t.Fatalf("the query ran %d times", len(h.items.searched))
	}
	// The scope the owner's view names, resolved as the owner rather than as nobody.
	if h.items.searched[0].Spec.Scope.ContainerID != collectionID {
		t.Errorf("the query was anchored at %s", h.items.searched[0].Spec.Scope.ContainerID)
	}

	// And what it asked for is a read. A feed is a subscription rather than a token somebody
	// chose scopes for, so the synthetic actor carries exactly the two reads a fetch performs -
	// which is what makes "read-only on one view" true rather than merely intended (T-21).
	if len(h.authorizer.requests) != 1 {
		t.Fatalf("the authorisation was asked %d times", len(h.authorizer.requests))
	}
	asked := h.authorizer.requests[0]
	if asked.Permission != service.PermissionRead || asked.TokenScope != itemsRead {
		t.Errorf("the feed asked for %s / %s", asked.Permission, asked.TokenScope)
	}
}

func mustEntropy(t *testing.T, seed byte) []byte {
	t.Helper()
	drawn, err := clock.FixedEntropy{Seed: seed}.Bytes(feed.FeedTokenSecretBytes)
	if err != nil {
		t.Fatal(err)
	}
	return drawn
}

// A data feed's token opens the view's rows on the data route and nothing on the calendar's, and
// a calendar's token nothing on the data route (UC-INT-15 check 4).
func TestAFeedTokenOpensItsOwnRouteAlone(t *testing.T) {
	h := newFeedReadHarness(t)
	token := h.subscribe(t, accountID, feed.DataKind)
	h.items.result = repository.ItemQueryResult{Items: exportedItems(2)}

	if _, err := h.read.Execute(t.Context(), token); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("the calendar route served a data feed: %v", err)
	}
	data := h.read
	data.Kind = feed.DataKind
	exported, err := data.Execute(t.Context(), token)
	if err != nil || len(exported.Items) != 2 {
		t.Errorf("the data route answered %d rows, %v", len(exported.Items), err)
	}

	calendar := newFeedReadHarness(t)
	calendarToken := calendar.subscribe(t, accountID)
	other := calendar.read
	other.Kind = feed.DataKind
	if _, err := other.Execute(t.Context(), calendarToken); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("the data route served a calendar feed: %v", err)
	}
}

// UC-INT-15 check 5: a data feed reads as its owner at every fetch - it answers while the owner
// may read, and a lost membership, a disabled owner or a revocation stops it at the next fetch.
func TestADataFeedReadsAsItsOwnerAtEveryFetch(t *testing.T) {
	cases := map[string]func(*feedReadHarness){
		"revoked": func(h *feedReadHarness) {
			for id := range h.feeds.stored {
				if _, err := h.feeds.Revoke(t.Context(), id, now); err != nil {
					t.Fatal(err)
				}
			}
		},
		"its owner disabled": func(h *feedReadHarness) {
			account := h.accountShelf.stored[otherOwner]
			account.Status = identity.AccountDisabled
			h.accountShelf.stored[otherOwner] = account
		},
		"its owner no longer a member where the view looks": func(h *feedReadHarness) {
			h.permits.allow = false
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			h := newFeedReadHarness(t)
			// The feed's owner reads a view somebody else shared into a scope.
			token := h.subscribe(t, otherOwner, feed.DataKind)
			h.accountShelf.stored[otherOwner] = identity.Account{
				ID: otherOwner, TenantID: tenantID, Kind: identity.AccountUser,
				DisplayName: "Bert", Status: identity.AccountActive,
			}
			saved := h.views.stored[savedViewID]
			saved.OwnerID = accountID
			saved.Sharing = view.SharingScope
			h.views.stored[savedViewID] = saved
			h.permits.allow = true
			h.items.result = repository.ItemQueryResult{Items: exportedItems(2)}
			data := h.read
			data.Kind = feed.DataKind

			if exported, err := data.Execute(t.Context(), token); err != nil || len(exported.Items) != 2 {
				t.Fatalf("before: %d rows, %v", len(exported.Items), err)
			}
			change(h)
			if _, err := data.Execute(t.Context(), token); !errors.Is(err, shared.ErrNotFound) {
				t.Errorf("after: the feed still answered (%v)", err)
			}
		})
	}
}

// UC-INT-15 check 6. A data feed's $filter is a Hubtask query in either spelling that narrows the view's rows and
// never widens them; a sort or a kind beyond entries in it, or a query that does not parse, is
// refused (P-08, UC-INT-15).
func TestADataFeedsFilterNarrowsTheViewWithAQuery(t *testing.T) {
	h := newFeedReadHarness(t)
	token := h.subscribe(t, accountID, feed.DataKind)
	h.items.result = repository.ItemQueryResult{Items: exportedItems(2)}
	data := h.read
	data.Kind = feed.DataKind

	for _, line := range []string{"is: open -title: draft", "is_completed = false AND title ~ invoice"} {
		h.items.searched = nil
		if _, err := data.ExecuteFiltered(t.Context(), token, line); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		if len(h.items.searched) == 0 || h.items.searched[0].Spec.Filter == nil {
			t.Fatalf("%q: the rows were read without the filter", line)
		}
		filter := h.items.searched[0].Spec.Filter
		if filter.Op != view.OpAnd || !strings.Contains(fmt.Sprint(filter), string(view.FieldIsCompleted)) || !strings.Contains(fmt.Sprint(filter), string(view.FieldTitle)) {
			t.Errorf("%q narrowed with %+v", line, filter)
		}
	}
	for _, refused := range []string{"is: open sort: -updated", "type: page", "due: <<", "is:"} {
		if _, err := data.ExecuteFiltered(t.Context(), token, refused); !errors.Is(err, shared.ErrValidation) {
			t.Errorf("%q answered %v, want a validation error", refused, err)
		}
	}
}

// UC-WRK-48 check 2 at the data feed (contract §11): a row names its parent in another place only
// where the feed's owner may read that parent; a parent in a collection the owner cannot read, or
// one that is gone, leaves the row without one.
func TestADataFeedNamesAParentInAnotherPlaceOnlyToItsReaders(t *testing.T) {
	h := newFeedReadHarness(t)
	token := h.subscribe(t, accountID, feed.DataKind)
	for _, id := range []shared.ID{awayID, hiddenID} {
		c := h.containers.stored[collectionID]
		c.ID = id
		h.containers.stored[id] = c
	}
	parentIn := func(id, collection shared.ID) {
		h.items.stored[id] = domain.WorkItem{ID: id, TenantID: tenantID, CollectionID: collection,
			Type: domain.ItemTask, Level: "epic", Title: "Epic", OrderKey: "a0", Version: 1}
	}
	parentIn(otherEpicID, awayID)
	parentIn(hiddenEpicID, hiddenID)
	rows := exportedItems(4)
	rows[0].PartOf, rows[1].PartOf, rows[2].PartOf = otherEpicID, hiddenEpicID, trashedEpicID
	h.items.result = repository.ItemQueryResult{Items: rows}
	data := h.read
	data.Kind = feed.DataKind
	data.Parts = PartsReading{
		Items: h.items, Parts: partStore{items: h.items}, Containers: h.containers, Anchored: h.authorizer,
		Reader: placeSight{hidden: hiddenID}, UnitOfWork: &unitOfWork{},
	}

	exported, err := data.Execute(t.Context(), token)
	if err != nil {
		t.Fatalf("the fetch failed: %v", err)
	}
	if got := exported.PartOf[rows[0].ID]; got != otherEpicID {
		t.Errorf("the readable parent is %q", got)
	}
	for _, row := range rows[1:] {
		if got, ok := exported.PartOf[row.ID]; ok {
			t.Errorf("row %s names the parent %q", row.ID, got)
		}
	}
}
