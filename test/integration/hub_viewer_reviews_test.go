// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/presentation/rest"
)

// wikiEverywhere has the Wiki on at every hub: which modules a hub has on is not this suite's.
type wikiEverywhere struct{}

func (wikiEverywhere) HubsOn(_ context.Context, _ appshared.ActorContext, hubs []shared.ID) (map[shared.ID]module.Set, error) {
	on := map[shared.ID]module.Set{}
	for _, hub := range hubs {
		on[hub] = module.Set{module.Knowledge}
	}
	return on, nil
}

// The hub list's review count through its route against PostgreSQL (Container.viewer): a due page
// counts for its owner only where the hub's page list would show it to them - not where a
// restriction on it, or on a page above it, leaves the owner out, and not for a token without
// `items:read`.
func TestTheHubListCountsNoPageItsOwnerMayNotRead(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	now := time.Now().UTC().Truncate(time.Second)
	other := seedAccount(ctx, t, tenantB)
	admin := adminPool(ctx, t)
	hub, _ := hubWithCollection(ctx, t, tenantB, authorB)
	restrictTo := func(page string, reader shared.ID) {
		t.Helper()
		if _, err := admin.Exec(ctx, `UPDATE page SET restricted = true WHERE id = $1`, page); err != nil {
			t.Fatalf("restricting the page: %v", err)
		}
		if _, err := admin.Exec(ctx, `INSERT INTO page_restriction (tenant_id, page_id, account_id, granted_by, granted_at)
			VALUES ($1, $2, $3, $3, now())`, tenantB.String(), page, reader.String()); err != nil {
			t.Fatalf("naming the reader: %v", err)
		}
	}
	due := func(hours int) string {
		t.Helper()
		until := now.Add(-time.Duration(hours) * time.Hour)
		pageToReview(ctx, t, tenantB, hub, authorB, until, "")
		var page string
		if err := admin.QueryRow(ctx, `SELECT id::text FROM page WHERE hub_id = $1 AND verified_until = $2`, hub.String(), until).Scan(&page); err != nil {
			t.Fatalf("finding the page: %v", err)
		}
		return page
	}
	due(1)
	restrictTo(due(2), authorB)
	closed := due(3)
	restrictTo(closed, other)
	if _, err := admin.Exec(ctx, `UPDATE page SET parent_id = $2 WHERE id = $1`, due(4), closed); err != nil {
		t.Fatalf("putting a page under the restricted one: %v", err)
	}

	unitOfWork, fixed := postgres.NewUnitOfWork(appPool(ctx, t)), portclock.Fixed(now)
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork,
		Audit: postgres.NewAuditSink(clockadapter.NewUUIDv7(fixed)), Clock: fixed,
	}
	registry, err := usecase.NewRegistry(nil, work.ListContainers{
		Containers: containerRepo(), Authorizer: authorizer, Reader: authorizer, UnitOfWork: unitOfWork,
		Viewer: work.HubViewer{
			Roles: authorizer, Modules: wikiEverywhere{}, Reviews: postgres.NewReviewPageRepository(),
			PageReaders: postgres.NewPageRepository(), UnitOfWork: unitOfWork, Clock: fixed,
		},
	}.Descriptor())
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	counted := func(scopes ...string) int {
		t.Helper()
		actor := structureActor(tenantB, authorB)
		actor.Scopes = scopes
		controller := rest.NewRestController()
		controller.UseCases = registry
		recorder := httptest.NewRecorder()
		controller.Routes().ServeHTTP(recorder, httptest.NewRequestWithContext(appshared.ContextWithActor(ctx, actor),
			http.MethodGet, rest.APIBasePath+"/containers?type=HUB&page_size=200&expand=viewer", nil))
		var body struct {
			Data []struct {
				ID     string
				Viewer struct {
					PagesToReview int `json:"pages_to_review"`
				}
			}
		}
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || recorder.Code != http.StatusOK {
			t.Fatalf("the hub list answered %d: %s", recorder.Code, recorder.Body)
		}
		for _, row := range body.Data {
			if row.ID == hub.String() {
				return row.Viewer.PagesToReview
			}
		}
		t.Fatal("the hub is not listed")
		return 0
	}

	if got := counted("containers:read", "items:read"); got != 2 {
		t.Errorf("%d pages to review, want the 2 their owner may read", got)
	}
	if got := counted("containers:read"); got != 0 {
		t.Errorf("a token that reads no page was told of %d", got)
	}
}
