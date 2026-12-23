// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"slices"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

type viewerRoles struct {
	asked [][]identity.Scope
	calls int
}

func (r *viewerRoles) RolesAlong(_ context.Context, _ appshared.ActorContext, paths [][]identity.Scope) ([]identity.Role, []bool, error) {
	r.asked, r.calls = paths, r.calls+1
	roles, held := make([]identity.Role, len(paths)), make([]bool, len(paths))
	if len(paths) > 0 {
		roles[0], held[0] = identity.RoleAdmin, true
	}
	return roles, held, nil
}

type viewerModules struct {
	on    map[shared.ID]module.Set
	calls int
}

func (m *viewerModules) HubsOn(_ context.Context, _ appshared.ActorContext, hubs []shared.ID) (map[shared.ID]module.Set, error) {
	m.calls++
	found := map[shared.ID]module.Set{}
	for _, hub := range hubs {
		found[hub] = m.on[hub]
	}
	return found, nil
}

type viewerReviews struct {
	owner shared.ID
	hubs  []shared.ID
	now   time.Time
	calls int
}

func (r *viewerReviews) PagesToReview(_ context.Context, owner shared.ID, hubs []shared.ID, now time.Time) (map[shared.ID][]shared.ID, error) {
	r.owner, r.hubs, r.now, r.calls = owner, hubs, now, r.calls+1
	found := map[shared.ID][]shared.ID{}
	for _, hub := range hubs {
		found[hub] = []shared.ID{duePage, sharedPage, closedPage, secondDuePage}
	}
	return found, nil
}

var _ repository.ReviewPages = (*viewerReviews)(nil)

var (
	duePage       = shared.MustParseID("0192f000-0000-7000-8000-000000000241")
	secondDuePage = shared.MustParseID("0192f000-0000-7000-8000-000000000242")
	// sharedPage is restricted to the caller among others, closedPage to somebody else.
	sharedPage = shared.MustParseID("0192f000-0000-7000-8000-000000000243")
	closedPage = shared.MustParseID("0192f000-0000-7000-8000-000000000244")
)

type viewerReaders struct{ calls int }

func (r *viewerReaders) Readers(context.Context, []shared.ID) (map[shared.ID]knowledge.Readers, error) {
	r.calls++
	return map[shared.ID]knowledge.Readers{
		sharedPage: {Restricted: true, Accounts: []shared.ID{accountID}},
		closedPage: {Restricted: true, Accounts: []shared.ID{shared.MustParseID("0192f000-0000-7000-8000-000000000245")}},
	}, nil
}

// expand=viewer (Container.viewer): each hub the caller may read carries their own role, the
// modules on there and their pages to review, counted only where the Wiki is on; a hub they may not
// read is neither listed nor asked about; every part is one read for the whole page; without the
// word no hub carries it.
func TestTheHubListAnswersTheCallersViewOfEachHubItMayRead(t *testing.T) {
	wiki := shared.MustParseID("0192f000-0000-7000-8000-000000000231")
	plain := shared.MustParseID("0192f000-0000-7000-8000-000000000232")
	hidden := shared.MustParseID("0192f000-0000-7000-8000-000000000233")
	store := &containers{page: repository.ContainerPage{Containers: []domain.Container{
		hubFixture(wiki, "Wiki", "a0"), hubFixture(plain, "Plain", "a1"), hubFixture(hidden, "Hidden", "a2"),
	}}}
	roles := &viewerRoles{}
	modules := &viewerModules{on: map[shared.ID]module.Set{wiki: {module.Knowledge, module.Planning}, plain: {module.Planning}}}
	reviews, readers := &viewerReviews{}, &viewerReaders{}
	list := ListContainers{
		Containers: store, Authorizer: &authorizer{}, Reader: &reader{permit: map[shared.ID]bool{wiki: true, plain: true}},
		UnitOfWork: &unitOfWork{},
		Viewer:     HubViewer{Roles: roles, Modules: modules, Reviews: reviews, PageReaders: readers, UnitOfWork: &unitOfWork{}, Clock: clock.Fixed(now)},
	}

	reader := actorFixture()
	reader.Scopes = []string{"containers:read", "items:read"}

	out, err := list.invoke(t.Context(), reader, usecase.Input{"expand_viewer": true})
	if err != nil {
		t.Fatalf("listing: %v", err)
	}
	data := out["data"].([]usecase.Output)
	if len(data) != 2 {
		t.Fatalf("listed %d hubs, want the two the caller may read", len(data))
	}
	first, second := data[0]["viewer"].(usecase.Output), data[1]["viewer"].(usecase.Output)
	if first["role"] != "ADMIN" || second["role"] != nil {
		t.Errorf("roles %v and %v, want ADMIN and none", first["role"], second["role"])
	}
	if !slices.Equal(first["modules_on"].([]string), []string{"KNOWLEDGE", "PLANNING"}) {
		t.Errorf("modules %v", first["modules_on"])
	}
	if first["pages_to_review"] != 3 || second["pages_to_review"] != 0 {
		t.Errorf("pages to review %v and %v, want the 3 a restriction does not keep from the caller where the Wiki is on and 0 where it is off", first["pages_to_review"], second["pages_to_review"])
	}
	if len(roles.asked) != 2 || roles.calls != 1 || modules.calls != 1 || reviews.calls != 1 || readers.calls != 1 {
		t.Errorf("asked %d paths in %d, %d, %d and %d reads, want 2 in one each", len(roles.asked), roles.calls, modules.calls, reviews.calls, readers.calls)
	}
	if reviews.owner != accountID || !slices.Equal(reviews.hubs, []shared.ID{wiki}) || !reviews.now.Equal(now) {
		t.Errorf("counted for %s in %v at %s, want the caller's own in the Wiki hub now", reviews.owner, reviews.hubs, reviews.now)
	}

	// The hub's page list needs `items:read`; a token without it learns no count of its pages.
	reader.Scopes = []string{"containers:read"}
	out, err = list.invoke(t.Context(), reader, usecase.Input{"expand_viewer": true})
	if err != nil {
		t.Fatalf("listing without items:read: %v", err)
	}
	if got := out["data"].([]usecase.Output)[0]["viewer"].(usecase.Output)["pages_to_review"]; got != 0 || reviews.calls != 1 {
		t.Errorf("a token that reads no page was told of %v, in %d reads", got, reviews.calls)
	}

	out, err = list.invoke(t.Context(), actorFixture(), usecase.Input{})
	if err != nil {
		t.Fatalf("listing without the word: %v", err)
	}
	for _, row := range out["data"].([]usecase.Output) {
		if _, carried := row["viewer"]; carried {
			t.Errorf("a hub carries viewer without expand=viewer: %v", row)
		}
	}
}
