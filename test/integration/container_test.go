// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/secret"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

var (
	authorA = shared.MustParseID("01936f2a-7c1e-7000-8000-0000000000a1")
	authorB = shared.MustParseID("01936f2a-7c1e-7000-8000-0000000000a2")
	created = time.Date(2026, 8, 17, 9, 0, 0, 0, time.UTC)

	// The whole package shares one database, so identifiers and names are handed out rather than
	// written down: two tests that both wrote "Private" into tenant A would fail on each other's
	// rows rather than on what they are testing.
	fixtureCounter atomic.Uint64
)

// freshID hands out an identifier from a namespace of its own: the variant segment is 8f00, where every
// hand-written fixture constant in this package uses 8000.
//
// That separation is not cosmetic. The counter walks upwards through the low bytes, and the constants sit
// in the same low bytes - authorA is ...0000000000a1, so without it the 161st generated identifier would
// *be* authorA. Nothing notices until a test file pushes the counter past 161, and then two unrelated
// identity tests fail with "that address is taken" because an account insert collided on its primary
// key. A namespace makes that impossible rather than unlikely.
func freshID(t *testing.T) shared.ID {
	t.Helper()
	return shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8f00-%012x", fixtureCounter.Add(1)))
}

// The namespace has to stay a namespace. A constant added later in the generated range would reintroduce
// exactly the collision the segment exists to prevent, and it would show up as an unrelated test failing
// on the primary key of a row it never wrote.
func TestNoFixtureConstantSitsInTheGeneratedRange(t *testing.T) {
	const generatedVariant = "8f00"

	sources, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatalf("listing the test files: %v", err)
	}

	// Every UUID literal in the package, wherever it is written.
	literal := regexp.MustCompile(`[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-([0-9a-f]{4})-[0-9a-f]{12}`)
	for _, source := range sources {
		content, err := os.ReadFile(source)
		if err != nil {
			t.Fatalf("reading %s: %v", source, err)
		}
		for _, match := range literal.FindAllStringSubmatch(string(content), -1) {
			if match[1] == generatedVariant {
				t.Errorf("%s writes %s by hand, which is in freshID's namespace (variant %s)",
					source, match[0], generatedVariant)
			}
		}
	}
}

func freshName(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("Fixture %d", fixtureCounter.Add(1))
}

// seedContainerTenants gives both tenants an account, so that created_by points at something
// plausible. The containers themselves are written through the repository under test.
func seedContainerTenants(ctx context.Context, t *testing.T) {
	t.Helper()
	admin := adminPool(ctx, t)

	if _, err := admin.Exec(ctx, `
		INSERT INTO tenant (id, slug, display_name) VALUES ($1, 'tenant-a', 'A'), ($2, 'tenant-b', 'B')
		ON CONFLICT (id) DO NOTHING`, tenantA.String(), tenantB.String()); err != nil {
		t.Fatalf("seeding tenants: %v", err)
	}
	if _, err := admin.Exec(ctx, `
		INSERT INTO account (id, tenant_id, display_name) VALUES ($1, $3, 'Anna'), ($2, $4, 'Bert')
		ON CONFLICT (id) DO NOTHING`,
		authorA.String(), authorB.String(), tenantA.String(), tenantB.String()); err != nil {
		t.Fatalf("seeding accounts: %v", err)
	}
}

func containerIn(tenant, author shared.ID, id shared.ID, name, orderKey string) work.Container {
	return work.Container{
		ID: id, TenantID: tenant, Type: work.ContainerHub, Name: name,
		OrderKey: orderKey, CreatedBy: author, CreatedAt: created, UpdatedAt: created, Version: 1,
	}
}

// pageCursors is the cursor codec the list repositories page with. A fixed secret rather than a
// random one, so that a cursor printed in a failing test is the same value on a rerun.
func pageCursors() security.CursorCodec {
	return security.NewCursorCodec(secret.New("integration test installation secret"))
}

// containerRepo and itemRepo exist so that the codec is wired in one place: a test that built its
// own would page with a different key, and every cursor it produced would be refused by the next.
func containerRepo() postgres.ContainerRepository {
	return postgres.NewContainerRepository(pageCursors())
}

func itemRepo() postgres.ItemRepository { return postgres.NewItemRepository(pageCursors()) }

// write runs fn in a read-write transaction for the tenant, which is the only way a repository
// method can be called at all.
func write(ctx context.Context, t *testing.T, tenant shared.ID, fn func(context.Context) error) error {
	t.Helper()
	return postgres.NewUnitOfWork(appPool(ctx, t)).
		Within(ctx, persistence.Scope{TenantID: tenant}, fn)
}

func read(ctx context.Context, t *testing.T, tenant shared.ID, fn func(context.Context) error) error {
	t.Helper()
	return postgres.NewUnitOfWork(appPool(ctx, t)).
		WithinReadOnly(ctx, persistence.Scope{TenantID: tenant}, fn)
}

func TestAContainerIsWrittenAndReadBack(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()

	id, name := freshID(t), freshName(t)
	hub := containerIn(tenantA, authorA, id, name, "a0")
	hub.Description, hub.Icon, hub.ColorToken = "Everything personal", "home", "blue"

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, hub)
		return err
	}); err != nil {
		t.Fatalf("writing the hub: %v", err)
	}

	var stored work.Container
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		stored, err = repo.Find(ctx, id)
		return err
	}); err != nil {
		t.Fatalf("reading the hub: %v", err)
	}

	if stored.Name != name || stored.Type != work.ContainerHub || stored.Version != 1 {
		t.Errorf("unexpected container: %+v", stored)
	}
	if !stored.ParentID.IsZero() {
		t.Errorf("a hub came back with a parent: %s", stored.ParentID)
	}
	if stored.TenantID != tenantA {
		t.Errorf("the row was written into tenant %s", stored.TenantID)
	}
	if stored.Description != "Everything personal" || stored.ColorToken != "blue" {
		t.Errorf("the optional fields did not survive: %+v", stored)
	}
	if stored.IsArchived() || stored.IsTrashed() {
		t.Errorf("a new container is archived or trashed: %+v", stored)
	}
	if !stored.CreatedAt.Equal(created) {
		t.Errorf("created at %v, want %v", stored.CreatedAt, created)
	}
}

// The cross-tenant negative test for Find (gate SG-3): a container is invisible from another
// tenant, and invisible is the same answer as absent.
func TestAContainerIsInvisibleFromAnotherTenant(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()

	id := freshID(t)
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantA, authorA, id, freshName(t), "a0"))
		return err
	}); err != nil {
		t.Fatalf("writing the hub: %v", err)
	}

	err := read(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := repo.Find(ctx, id)
		return err
	})
	if !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("tenant B read tenant A's hub: %v", err)
	}
}

// The cross-tenant negative test for Insert: the tenant comes from the transaction, not from the
// object, so a container built for another tenant lands in the caller's own - it cannot be
// smuggled across the boundary.
func TestInsertCannotWriteIntoAnotherTenant(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()
	smuggled := freshID(t)

	// The object claims tenant A, the transaction belongs to tenant B.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantA, authorB, smuggled, freshName(t), "a1"))
		return err
	}); err != nil {
		t.Fatalf("writing the hub: %v", err)
	}

	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Find(ctx, smuggled)
		return err
	}); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("the row landed in tenant A although the transaction was tenant B's: %v", err)
	}
	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := repo.Find(ctx, smuggled)
		return err
	}); err != nil {
		t.Fatalf("the row is not in the tenant that wrote it: %v", err)
	}
}

// The cross-tenant negative test for LastOrderKey: ranks are counted per tenant, so a busy
// neighbour cannot push a container to the end of somebody else's list.
func TestTheLastOrderKeyIsPerTenant(t *testing.T) {
	// A valid key, far above any tenant A reaches: a malformed one would stay behind in tenant B
	// and break every later test that ranks a hub there.
	const farKey = "yzzzzzzzzzzzzzzzzzzzzzzzzz"
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()

	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantB, authorB, freshID(t), freshName(t), farKey))
		return err
	}); err != nil {
		t.Fatalf("writing tenant B's hub: %v", err)
	}

	var key string
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		key, err = repo.LastOrderKey(ctx, "")
		return err
	}); err != nil {
		t.Fatalf("reading the last order key: %v", err)
	}
	if key == farKey {
		t.Error("tenant A ranks its hubs after tenant B's")
	}
}

// An empty level answers with nothing rather than with an error - the first container at a level
// has nothing to sort after.
func TestAnEmptyLevelHasNoLastOrderKey(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()
	emptyHub := freshID(t)

	var key string
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		key, err = repo.LastOrderKey(ctx, emptyHub)
		return err
	}); err != nil {
		t.Fatalf("reading the last order key: %v", err)
	}
	if key != "" {
		t.Errorf("an empty level answered %q", key)
	}
}

// The ranks the domain produces have to sort in the database the way they sort in Go: the whole
// point of a lexicographic key is that the index does the ordering.
func TestTheRanksSortInTheDatabaseAsTheyDoInTheDomain(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()
	parent := freshID(t)

	// The hub has to exist: a collection references it, and the database says so.
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantA, authorA, parent, freshName(t), "a0"))
		return err
	}); err != nil {
		t.Fatalf("writing the hub: %v", err)
	}

	previous := ""
	for i := range 5 {
		key, err := service.OrderKeyAfter(previous)
		if err != nil {
			t.Fatalf("ranking: %v", err)
		}
		container := containerIn(tenantA, authorA, freshID(t), freshName(t), key)
		container.Type, container.ParentID = work.ContainerCollection, parent

		if err := write(ctx, t, tenantA, func(ctx context.Context) error {
			_, err := repo.Insert(ctx, container)
			return err
		}); err != nil {
			t.Fatalf("writing collection %d: %v", i, err)
		}
		previous = key
	}

	var last string
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		last, err = repo.LastOrderKey(ctx, parent)
		return err
	}); err != nil {
		t.Fatalf("reading the last order key: %v", err)
	}
	if last != previous {
		t.Errorf("the database ranks %q last, the domain ranks %q last", last, previous)
	}
}

// The unique index is the name check, and it answers as a conflict rather than as a driver error.
func TestASecondContainerWithTheSameNameIsAConflict(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()
	first, second, name := freshID(t), freshID(t), freshName(t)

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantA, authorA, first, name, "a0"))
		return err
	}); err != nil {
		t.Fatalf("writing the first hub: %v", err)
	}

	err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantA, authorA, second, name, "a1"))
		return err
	})
	if !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("error %v, want a conflict", err)
	}
	if code := shared.AsError(err).DetailCode; code != "containers.name_taken" {
		t.Errorf("detail code %s, want containers.name_taken", code)
	}

	// The same name in another tenant is not a duplicate: uniqueness is per tenant and level.
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantB, authorB, freshID(t), name, "a0"))
		return err
	}); err != nil {
		t.Fatalf("the name is taken across tenants: %v", err)
	}
}

// The name is stored NFC normalised, which is what makes the unique index see one name where a
// person sees one name - the composed and the decomposed spelling of "Übersicht".
func TestNamesAreNormalisedBeforeTheyAreCompared(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	repo := containerRepo()

	composed := "\u00dcbersicht"    // "Übersicht" with Ü as one code point
	decomposed := "U\u0308bersicht" // the same word with a combining diaeresis
	first := shared.MustParseID("01936f2a-7c1e-7000-8000-0000000000f1")
	second := shared.MustParseID("01936f2a-7c1e-7000-8000-0000000000f2")

	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantA, authorA, first, decomposed, "a0"))
		return err
	}); err != nil {
		t.Fatalf("writing the first hub: %v", err)
	}

	var stored work.Container
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		stored, err = repo.Find(ctx, first)
		return err
	}); err != nil {
		t.Fatalf("reading the hub: %v", err)
	}
	if stored.Name != composed {
		t.Errorf("the stored name is %q, want the composed form", stored.Name)
	}

	err := write(ctx, t, tenantA, func(ctx context.Context) error {
		_, err := repo.Insert(ctx, containerIn(tenantA, authorA, second, composed, "a1"))
		return err
	})
	if !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("two spellings of one name were accepted as two names: %v", err)
	}
}

// insertErr drops what an insert answers back, for a seed that only needs to know it worked.
func insertErr[T any](_ T, err error) error { return err }

// pageToReview writes a page of the hub owned by owner, verified until `until`; how changes it.
func pageToReview(ctx context.Context, t *testing.T, tenant, hub, owner shared.ID, until time.Time, how string) {
	t.Helper()
	if _, err := adminPool(ctx, t).Exec(ctx, `
		INSERT INTO page (id, tenant_id, hub_id, title, order_key, owner_id, verified_until,
		                  created_by, created_at, updated_by, updated_at)
		VALUES ($1, $2, $3, 'Review', 'a', $4, $5, $4, now(), $4, now())`,
		freshID(t).String(), tenant.String(), hub.String(), owner.String(), until); err != nil {
		t.Fatalf("writing a page: %v", err)
	}
	if how == "" {
		return
	}
	if _, err := adminPool(ctx, t).Exec(ctx,
		"UPDATE page SET "+how+" WHERE tenant_id = $1 AND hub_id = $2 AND owner_id = $3 AND title = 'Review' AND verified_until = $4",
		tenant.String(), hub.String(), owner.String(), until); err != nil {
		t.Fatalf("changing a page: %v", err)
	}
}

// The pages the hub list's review count counts (Container.viewer.pages_to_review): a page whose verification ran
// out at this very moment counts, as knowledge.Page.DueForReview says; only the owner's, only
// content; and a hub of another workspace is never counted (the cross-tenant case).
func TestThePagesToReviewAreCountedPerHubWithinTheWorkspace(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	now := time.Now().UTC().Truncate(time.Second)
	first, _ := hubWithCollection(ctx, t, tenantA, authorA)
	second, _ := hubWithCollection(ctx, t, tenantA, authorA)
	other := seedAccount(ctx, t, tenantA)

	pageToReview(ctx, t, tenantA, first, authorA, now.Add(-time.Hour), "")
	pageToReview(ctx, t, tenantA, first, authorA, now, "")
	pageToReview(ctx, t, tenantA, first, authorA, now.Add(time.Hour), "")
	pageToReview(ctx, t, tenantA, first, other, now.Add(-time.Hour), "")
	pageToReview(ctx, t, tenantA, first, authorA, now.Add(-2*time.Hour), "template = true")
	pageToReview(ctx, t, tenantA, first, authorA, now.Add(-3*time.Hour), "archived_at = now()")
	pageToReview(ctx, t, tenantA, first, authorA, now.Add(-4*time.Hour), "deleted_at = now()")
	pageToReview(ctx, t, tenantA, first, authorA, now.Add(-5*time.Hour), "daily_for = current_date")
	pageToReview(ctx, t, tenantA, second, authorA, now.Add(-time.Minute), "")

	repo := postgres.NewReviewPageRepository()
	var counted map[shared.ID][]shared.ID
	if err := read(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		counted, err = repo.PagesToReview(ctx, authorA, []shared.ID{first, second}, now)
		return err
	}); err != nil {
		t.Fatalf("counting: %v", err)
	}
	if len(counted[first]) != 2 || len(counted[second]) != 1 || len(counted) != 2 {
		t.Fatalf("counted %v, want 2 in the first hub (one ran out at this moment) and 1 in the second", counted)
	}

	if err := read(ctx, t, tenantB, func(ctx context.Context) error {
		var err error
		counted, err = repo.PagesToReview(ctx, authorA, []shared.ID{first, second}, now)
		return err
	}); err != nil {
		t.Fatalf("counting from another workspace: %v", err)
	}
	if len(counted) != 0 {
		t.Fatalf("another workspace counted %v of this workspace's pages", counted)
	}
}
