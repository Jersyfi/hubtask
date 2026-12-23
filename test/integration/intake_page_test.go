// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	privacyrepo "github.com/Jersyfi/hubtask/core/application/repository/privacy"
	"github.com/Jersyfi/hubtask/core/application/service/knowledge"
	privacyservice "github.com/Jersyfi/hubtask/core/application/service/privacy"
	realtimeservice "github.com/Jersyfi/hubtask/core/application/service/realtime"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	knowledgemodel "github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// noEntryEdits stands for the catalogue: the pages below hold the only lines.
type noEntryEdits struct{}

func (noEntryEdits) Invoke(context.Context, string, appshared.ActorContext, usecase.Input) (usecase.Output, error) {
	return usecase.Output{}, nil
}

// UC-PRV-01 check 13 against the real statements: a page's intake line is found by its body, its
// draft or a version, removed from each text that opens with it, the body written as the page's
// next version, and its live document erased, as long as no document has generations - in this
// workspace alone.
func TestAPagesIntakeLineIsRemovedInItsWorkspaceAlone(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	pool := adminPool(ctx, t)
	address := "page-" + freshID(t).String()[28:] + "@shop.test"
	pages := map[shared.ID]shared.ID{}
	for tenant, author := range map[shared.ID]shared.ID{tenantA: authorA, tenantB: authorB} {
		collection := collectionFor(ctx, t, tenant, author)
		var hub string
		if err := pool.QueryRow(ctx, `SELECT parent_id::text FROM container WHERE id = $1`, collection.String()).Scan(&hub); err != nil {
			t.Fatalf("reading the hub: %v", err)
		}
		page := freshID(t)
		pages[tenant] = page
		at := time.Now().UTC()
		if _, err := pool.Exec(ctx, `INSERT INTO page (id, tenant_id, hub_id, title, body, order_key, created_by,
			created_at, updated_by, updated_at) VALUES ($1, $2, $3, 'P', $4, 'a', $5, $6, $5, $6)`,
			page.String(), tenant.String(), hub, "Our own words", author.String(), at); err != nil {
			t.Fatalf("writing a page: %v", err)
		}
		// The body no longer holds the line; the draft and the first version do.
		if _, err := pool.Exec(ctx, `INSERT INTO page_draft (tenant_id, page_id, title, body, updated_by, updated_at)
			VALUES ($1, $2, 'P', $3, $4, $5)`, tenant.String(), page.String(),
			"From: Erika <"+address+">\n\nDraft words", author.String(), at); err != nil {
			t.Fatalf("writing the draft: %v", err)
		}
		for seq, body := range map[int]string{1: "From: " + address + "\n\nFirst", 2: "Our own words"} {
			if _, err := pool.Exec(ctx, `INSERT INTO page_version (tenant_id, page_id, seq, title, body, author_id, created_at)
				VALUES ($1, $2, $3, 'P', $4, $5, $6)`, tenant.String(), page.String(), seq, body, author.String(), at); err != nil {
				t.Fatalf("writing a version: %v", err)
			}
		}
		if err := write(ctx, t, tenant, func(ctx context.Context) error {
			_, err := appendLive(ctx, postgres.NewRealtimeRepository(), realtime.Ref{Kind: "page", ID: page}, []byte{1}, author, at)
			return err
		}); err != nil {
			t.Fatalf("writing the live document: %v", err)
		}
	}

	strip := privacyservice.StripIntakeLines{
		Lines: postgres.RequesterRepository{IDs: freshIDs{t}}, Entries: noEntryEdits{},
		Pages: postgres.IntakePageRepository{}, Documents: realtimeservice.Documents{Store: postgres.NewRealtimeRepository()},
	}
	t.Run("another workspace", func(t *testing.T) {
		if err := write(ctx, t, tenantB, func(ctx context.Context) error {
			if _, found, err := (postgres.IntakePageRepository{}).PageTexts(ctx, pages[tenantA]); err != nil || found {
				t.Errorf("another workspace read the page's texts (found %v, %v)", found, err)
			}
			if err := (postgres.IntakePageRepository{}).WritePageTexts(ctx, pages[tenantA], privacyrepo.IntakePageTexts{Body: "x"}); err == nil {
				t.Error("another workspace wrote the page's body")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	})

	var lines []privacyrepo.IntakeLine
	if err := write(ctx, t, tenantA, func(ctx context.Context) error {
		var err error
		if lines, err = (postgres.RequesterRepository{}).IntakeLinesFrom(ctx, []string{address}, privacyrepo.IntakeCursor{}, 500); err != nil {
			return err
		}
		changed, err := strip.Strip(ctx, tenantA, []string{address}, appshared.ActorContext{})
		if changed != 1 {
			t.Errorf("%d texts changed, want the one page", changed)
		}
		return err
	}); err != nil {
		t.Fatalf("stripping: %v", err)
	}
	if len(lines) != 1 || !lines[0].Page || lines[0].ID != pages[tenantA] {
		t.Fatalf("the lines found are %+v, want this workspace's page", lines)
	}

	texts := func(page shared.ID) (body, draft, first string, version int) {
		t.Helper()
		if err := pool.QueryRow(ctx, `SELECT p.body, d.body, v.body, p.version FROM page p
			JOIN page_draft d ON d.page_id = p.id JOIN page_version v ON v.page_id = p.id AND v.seq = 1
			WHERE p.id = $1`, page.String()).Scan(&body, &draft, &first, &version); err != nil {
			t.Fatalf("reading the page: %v", err)
		}
		return body, draft, first, version
	}
	if body, draft, first, version := texts(pages[tenantA]); body != "Our own words" || draft != "Draft words" ||
		first != "First" || version != 2 {
		t.Errorf("the page reads %q, draft %q, first version %q at version %d", body, draft, first, version)
	}
	if _, draft, first, version := texts(pages[tenantB]); draft == "Draft words" || first == "First" || version != 1 {
		t.Error("the other workspace's page was stripped")
	}
	heads := map[shared.ID]realtime.Head{}
	for tenant, page := range pages {
		if err := read(ctx, t, tenant, func(ctx context.Context) error {
			var err error
			heads[tenant], err = postgres.NewRealtimeRepository().Head(ctx, realtime.Ref{Kind: "page", ID: page})
			return err
		}); err != nil {
			t.Fatalf("reading the live document: %v", err)
		}
	}
	if heads[tenantA].Seq != 0 || heads[tenantB].Seq == 0 {
		t.Errorf("the live documents stand at %+v, want this workspace's erased alone", heads)
	}
}

// UC-PRV-01 check 13: a writer connected while the line is removed has it on screen and in its
// document. Neither its next update, its snapshot nor its save is stored, and nothing of the live
// document of before is left - so the address is in none of the page's texts afterwards.
func TestAConnectedWriterDoesNotBringAnErasedLineBack(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	docs, work, actor := liveService(ctx, t, postgres.NewRealtimeRepository(), "")
	space := livePages(docs, work, t)
	docs.Kinds["page"] = knowledge.Locator{Space: space}
	page, address := pageWithIntakeLine(ctx, t)
	ref := realtime.Ref{Kind: "page", ID: page}
	line := "From: " + address

	opened, err := docs.Open(ctx, actor, ref, realtime.StatedNone())
	if err != nil || !opened.SeedOwed {
		t.Fatalf("opening the page: %+v, %v", opened, err)
	}
	held := opened.Head.Generation
	if _, err := docs.Seed(ctx, actor, ref, held, typedText(5, line)); err != nil {
		t.Fatal(err)
	}
	if _, err := docs.Append(ctx, actor, ref, held, typedText(6, "and "+address)); err != nil {
		t.Fatal(err)
	}

	stripAddress(ctx, t, work, docs, address)

	_, appended := docs.Append(ctx, actor, ref, held, typedText(7, address))
	body := line + "\n\nFirst, and more"
	_, saved := knowledge.UpdatePage{Space: space}.Execute(ctx, actor, knowledge.UpdatePageCommand{
		PageID: page, Change: knowledgemodel.Change{Body: &body}, Save: realtime.Save{Generation: &held, FirstParty: true},
	})
	_, unnamed := knowledge.UpdatePage{Space: space}.Execute(ctx, actor, knowledge.UpdatePageCommand{
		PageID: page, Change: knowledgemodel.Change{Body: &body}, Save: realtime.Save{FirstParty: true},
	})
	for name, err := range map[string]error{
		"update": appended, "snapshot": docs.Compact(ctx, actor, ref, held, 2, typedText(5, line)),
		"save": saved, "save of an older tab": unnamed,
	} {
		coded := shared.AsError(err)
		if coded == nil || coded.DetailCode != "realtime.generation_moved" || coded.Params["cause"] != "erasure" {
			t.Errorf("the %s of the connected writer answered %v", name, err)
		}
	}
	if n := namings(ctx, t, page, address); n != 0 {
		t.Errorf("%d of the page's texts, versions and live rows name the address", n)
	}
	opened, err = docs.Open(ctx, actor, ref, realtime.StatedNone())
	if err != nil || !opened.SeedOwed || opened.SeedText != "First" || opened.Snapshot != nil || len(opened.Updates) != 0 {
		t.Errorf("the next opening was answered %+v, %v; want the stripped body to start from", opened, err)
	}
}

// Before documents have generations the erasure removes the document whole. What a device kept of
// it is still no page's text once they do: the page is seeded from its stripped body.
func TestKeptWordsOfBeforeAnErasureAreNotJoinedOnceGenerationsAreKept(t *testing.T) {
	ctx := context.Background()
	seedContainerTenants(ctx, t)
	docs, work, actor := liveService(ctx, t, postgres.NewRealtimeRepository(), "")
	docs.Kinds["page"] = knowledge.Locator{Space: livePages(docs, work, t)}
	before := docs
	before.GateMigration = 0
	page, address := pageWithIntakeLine(ctx, t)
	ref := realtime.Ref{Kind: "page", ID: page}
	if _, err := before.Append(ctx, actor, ref, 0, typedText(5, address)); err != nil {
		t.Fatal(err)
	}

	stripAddress(ctx, t, work, before, address)

	if n := namings(ctx, t, page, address); n != 0 {
		t.Errorf("%d of the page's texts, versions and live rows name the address", n)
	}
	opened, err := docs.Open(ctx, actor, ref, realtime.StatedLegacy())
	if err != nil || !opened.Moved {
		t.Errorf("the device's document was answered %+v, %v; want it refused", opened, err)
	}
}

// livePages is the pages' use cases over PostgreSQL, their live documents the given service's.
func livePages(docs realtimeservice.Documents, work *postgres.UnitOfWork, t *testing.T) knowledge.Space {
	return knowledge.Space{
		Pages: postgres.NewPageRepository(), Containers: containerRepo(), Authorizer: everythingPermitted{},
		Audit: discardAudit{}, UnitOfWork: work, Clock: clockadapter.System{}, IDs: freshIDs{t}, Live: docs,
	}
}

// pageWithIntakeLine writes a page of tenant A whose body and first version open with the line of
// an address, and answers both.
func pageWithIntakeLine(ctx context.Context, t *testing.T) (shared.ID, string) {
	t.Helper()
	pool := adminPool(ctx, t)
	page := freshID(t)
	address := "live-" + page.String()[28:] + "@shop.test"
	var hub string
	if err := pool.QueryRow(ctx, `SELECT parent_id::text FROM container WHERE id = $1`,
		collectionFor(ctx, t, tenantA, authorA).String()).Scan(&hub); err != nil {
		t.Fatalf("reading the hub: %v", err)
	}
	body := "From: " + address + "\n\nFirst"
	for _, statement := range []string{
		`INSERT INTO page (id, tenant_id, hub_id, title, body, order_key, created_by, updated_by, created_at, updated_at)
			SELECT $1, $2, '` + hub + `', 'P', $3, 'a', $4, $4, now(), now()`,
		`INSERT INTO page_version (tenant_id, page_id, seq, title, body, author_id, created_at)
			SELECT $2, $1, 1, 'P', $3, $4, now()`,
	} {
		if _, err := pool.Exec(ctx, statement, page.String(), tenantA.String(), body, authorA.String()); err != nil {
			t.Fatalf("writing the page: %v", err)
		}
	}
	return page, address
}

func stripAddress(ctx context.Context, t *testing.T, work *postgres.UnitOfWork, docs realtimeservice.Documents, address string) {
	t.Helper()
	strip := privacyservice.StripIntakeLines{
		Lines: postgres.RequesterRepository{IDs: freshIDs{t}}, Entries: noEntryEdits{},
		Pages: postgres.IntakePageRepository{}, Documents: docs,
	}
	if err := work.Within(ctx, appshared.ActorContext{TenantID: tenantA}.PersistenceScope(), func(ctx context.Context) error {
		changed, err := strip.Strip(ctx, tenantA, []string{address}, appshared.ActorContext{})
		if err == nil && changed != 1 {
			t.Errorf("%d texts changed, want the one page", changed)
		}
		return err
	}); err != nil {
		t.Fatalf("stripping: %v", err)
	}
}

// namings counts the rows of a page that hold the address, its live document's among them.
func namings(ctx context.Context, t *testing.T, page shared.ID, address string) int {
	t.Helper()
	var n int
	if err := adminPool(ctx, t).QueryRow(ctx, `SELECT
		(SELECT count(*) FROM page WHERE id = $1 AND body LIKE '%' || $2 || '%')
		+ (SELECT count(*) FROM page_version WHERE page_id = $1 AND body LIKE '%' || $2 || '%')
		+ (SELECT count(*) FROM realtime_update WHERE document_id = $1 AND position(convert_to($2, 'UTF8') IN data) > 0)
		+ (SELECT count(*) FROM realtime_snapshot WHERE document_id = $1 AND position(convert_to($2, 'UTF8') IN state) > 0)`,
		page.String(), address).Scan(&n); err != nil {
		t.Fatalf("looking for the address: %v", err)
	}
	return n
}

// typedText is the update of one client that typed a short text.
func typedText(client byte, text string) []byte {
	data := []byte{1, 1, client, 0, 4, 1, 4, 't', 'e', 'x', 't', byte(len(text))}
	return append(append(data, text...), 0)
}
