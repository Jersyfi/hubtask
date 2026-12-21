// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/application/service/knowledge"
	syncservice "github.com/Jersyfi/hubtask/core/application/service/sync"
	whiteboardservice "github.com/Jersyfi/hubtask/core/application/service/whiteboard"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	syncdomain "github.com/Jersyfi/hubtask/core/domain/model/sync"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
	textadapter "github.com/Jersyfi/hubtask/infrastructure/text"
)

// A page, a board and a hub moved offline against a real database (UC-WRK-38 check 8,
// offline-sync.md §4.2): the push calls the online move, which stamps the place's clock; a move
// older than that clock is MERGED with the place as it stands, the online move's refusal REJECTED
// with the place, another workspace's subject or destination REJECTED without its state, and no
// title or name reaches a log (rule 10).

func placesCatalogue(ctx context.Context, t *testing.T) *usecase.Registry {
	t.Helper()
	unitOfWork := postgres.NewUnitOfWork(appPool(ctx, t))
	fixed := portclock.Fixed(created)
	ids := clockadapter.NewUUIDv7(clockadapter.System{})
	hybrid, err := clockadapter.NewHybridClock(fixed, "server-integration")
	if err != nil {
		t.Fatalf("building the clock: %v", err)
	}
	sink := postgres.NewAuditSink(ids)
	outbox := postgres.NewOutbox(jobQueue(t))
	changes := postgres.NewChangeLog()
	containers := containerRepo()
	authorizer := access.Service{
		Memberships: postgres.NewMembershipRepository(), UnitOfWork: unitOfWork, Audit: sink, Clock: fixed,
	}
	space := knowledge.Space{
		Pages: postgres.NewPageRepository(), Containers: containers, Authorizer: authorizer, Reader: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, Text: textadapter.Forms{},
		Changes: changes, HLC: hybrid,
	}
	boards := postgres.NewWhiteboardRepository()
	studio := whiteboardservice.Studio{
		Boards: boards, Contents: boards, Containers: containers, Authorizer: authorizer, Reader: authorizer,
		Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, Text: textadapter.Forms{},
		Texts: space.Pages, Changes: changes, HLC: hybrid, Sizer: postgres.WhiteboardSceneSizer{},
	}
	writer := work.ContainerWriter{
		Containers: containers, Authorizer: authorizer, Events: outbox, Changes: changes, Audit: sink,
		UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid, Text: textadapter.Forms{},
	}
	registry, err := usecase.NewRegistry(nil,
		work.CreateContainer{
			Containers: containers, Authorizer: authorizer, OwnHubs: authorizer,
			Grants:      postgres.NewMembershipGrantRepository(pageCursors()),
			PrivateHubs: privateHubsRule(unitOfWork), Events: outbox, Changes: changes,
			Audit: sink, UnitOfWork: unitOfWork, Clock: fixed, IDs: ids, HLC: hybrid,
			Text: textadapter.Forms{},
		}.Descriptor(),
		work.GetContainer{Containers: containers, Authorizer: authorizer, UnitOfWork: unitOfWork}.Descriptor(),
		work.ReorderContainer{Writer: writer}.Descriptor(),
		knowledge.CreatePage{Space: space}.Descriptor(),
		knowledge.ReadPage{Space: space}.Descriptor(),
		knowledge.MovePage{Space: space}.Descriptor(),
		whiteboardservice.CreateWhiteboard{Studio: studio}.Descriptor(),
		whiteboardservice.ReadWhiteboard{Studio: studio}.Descriptor(),
		whiteboardservice.MoveWhiteboard{Studio: studio}.Descriptor(),
	)
	if err != nil {
		t.Fatalf("building the catalogue: %v", err)
	}
	return registry
}

func placesActor(tenant, account shared.ID) appshared.ActorContext {
	actor := itemWriter(tenant, account)
	actor.Scopes = []string{"items:read", "items:write", "containers:read", "containers:write"}
	return actor
}

func TestAPlaceMovedOfflineLandsOnThePlacesClock(t *testing.T) {
	ctx := context.Background()
	seedMemberships(ctx, t)
	registry := placesCatalogue(ctx, t)
	actor := placesActor(tenantB, authorB)
	stranger := placesActor(tenantA, authorA)
	push := pushFor(ctx, t, 365*24*time.Hour)
	push.Catalogue = registry
	push.Clocks = postgres.NewChangeLog()

	var captured bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&captured, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })

	marker := "Kept secret " + freshName(t)
	hubOf := func(name string) shared.ID {
		out, err := registry.Invoke(ctx, "CreateContainer", actor, usecase.Input{"type": "HUB", "name": name})
		if err != nil {
			t.Fatalf("creating a hub: %v", err)
		}
		return shared.ID(out.String("id"))
	}
	hub, second := hubOf(marker+" hub"), hubOf(freshName(t))
	pageOf := func(title string) shared.ID {
		out, err := registry.Invoke(ctx, "CreatePage", actor, usecase.Input{"hub_id": hub.String(), "title": title})
		if err != nil {
			t.Fatalf("creating a page: %v", err)
		}
		return shared.ID(out.String("id"))
	}
	parent, moved, online := pageOf(marker+" parent"), pageOf(marker+" moved"), pageOf(marker+" online")

	pushOne := func(as appshared.ActorContext, m syncservice.Mutation) syncservice.Result {
		t.Helper()
		m.OpID = freshID(t)
		response, err := push.Push(ctx, as, syncservice.PushRequest{DeviceID: freshID(t), Platform: "hubctl", Mutations: []syncservice.Mutation{m}})
		if err != nil {
			t.Fatalf("pushing %s: %v", m.Kind, err)
		}
		return response.Results[0]
	}
	parentOf := func(page shared.ID) int {
		return countIn(ctx, t, `SELECT count(*) FROM page WHERE id = $1 AND parent_id = $2`, page.String(), parent.String())
	}

	// Applied, under the device's reading of the place.
	result := pushOne(actor, syncservice.Mutation{Kind: syncdomain.PageMove, EntityID: moved, HLC: readingAt(t, 1),
		Payload: map[string]any{"parent_id": parent.String()}})
	if result.Result != syncdomain.Applied || result.ServerState["parent_id"] != parent.String() || parentOf(moved) != 1 {
		t.Fatalf("a page moved offline answered %+v", result)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM field_clock WHERE entity = 'page' AND entity_id = $1 AND field = 'parent_id' AND hlc = $2`,
		moved.String(), readingAt(t, 1)); rows != 1 {
		t.Errorf("the page's place was stamped %d times under the device's reading, want once", rows)
	}

	// An online move stamps the clock too: an offline move older than it changes nothing.
	if _, err := registry.Invoke(ctx, "MovePage", actor, usecase.Input{"page_id": online.String(), "parent_id": parent.String()}); err != nil {
		t.Fatalf("moving online: %v", err)
	}
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.PageMove, EntityID: online, HLC: readingAt(t, -5),
		Payload: map[string]any{"parent_id": nil}})
	if result.Result != syncdomain.Merged || result.ServerState["parent_id"] != parent.String() || parentOf(online) != 1 {
		t.Errorf("a move older than the online one answered %+v", result)
	}
	// The record the online move wrote is still the whole page an older client applies.
	if rows := countIn(ctx, t, `SELECT count(*) FROM change_log WHERE entity = 'page' AND entity_id = $1 AND op = 'UPSERT'
		AND payload->>'title' = $2 AND payload->>'parent_id' = $3`, online.String(), marker+" online", parent.String()); rows != 1 {
		t.Errorf("the online move wrote %d whole records, want one", rows)
	}

	// The online move's refusal, with the page as it stands: a page under its own child.
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.PageMove, EntityID: parent, HLC: readingAt(t, 2),
		Payload: map[string]any{"parent_id": moved.String()}})
	if result.Result != syncdomain.Rejected || result.Error == nil || result.Error.MessageCode != "pages.parent_cycle" ||
		result.ServerState["id"] != parent.String() {
		t.Errorf("a move under its own child answered %+v", result)
	}

	// Another workspace's page: refused, nothing told, nothing moved.
	result = pushOne(stranger, syncservice.Mutation{Kind: syncdomain.PageMove, EntityID: moved, HLC: readingAt(t, 3),
		Payload: map[string]any{"parent_id": nil}})
	if result.Result != syncdomain.Rejected || result.ServerState != nil || parentOf(moved) != 1 {
		t.Errorf("another workspace's page move answered %+v", result)
	}

	// A hub ranked offline, a stale rank merged, another workspace's refused.
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.ContainerReorder, EntityID: second, HLC: readingAt(t, 4),
		Payload: map[string]any{"before_container_id": hub.String()}})
	if result.Result != syncdomain.Applied || result.ServerState["id"] != second.String() {
		t.Fatalf("a hub ranked offline answered %+v", result)
	}
	before := func() int {
		return countIn(ctx, t, `SELECT count(*) FROM container a, container b WHERE a.id = $1 AND b.id = $2 AND a.order_key COLLATE "C" < b.order_key COLLATE "C"`,
			second.String(), hub.String())
	}
	if before() != 1 {
		t.Errorf("the hub was not ranked before the other")
	}
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.ContainerReorder, EntityID: second, HLC: readingAt(t, -5),
		Payload: map[string]any{}})
	if result.Result != syncdomain.Merged || before() != 1 {
		t.Errorf("an older rank answered %+v", result)
	}
	result = pushOne(stranger, syncservice.Mutation{Kind: syncdomain.ContainerReorder, EntityID: second, HLC: readingAt(t, 5),
		Payload: map[string]any{}})
	if result.Result != syncdomain.Rejected || result.ServerState != nil || before() != 1 {
		t.Errorf("another workspace's hub rank answered %+v", result)
	}

	// A board moved offline, a stale move merged, another workspace's refused.
	out, err := registry.Invoke(ctx, "CreateWhiteboard", actor, usecase.Input{"hub_id": hub.String(), "title": marker + " board"})
	if err != nil {
		t.Fatalf("creating a board: %v", err)
	}
	board := shared.ID(out.String("id"))
	boardUnder := func(page shared.ID) int {
		return countIn(ctx, t, `SELECT count(*) FROM whiteboard WHERE id = $1 AND parent_page_id = $2`, board.String(), page.String())
	}
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.WhiteboardMove, EntityID: board, HLC: readingAt(t, 6),
		Payload: map[string]any{"parent_page_id": parent.String()}})
	if result.Result != syncdomain.Applied || result.ServerState["parent_page_id"] != parent.String() || boardUnder(parent) != 1 {
		t.Fatalf("a board moved offline answered %+v", result)
	}
	if rows := countIn(ctx, t, `SELECT count(*) FROM field_clock WHERE entity = 'whiteboard' AND entity_id = $1 AND field = 'parent_page_id' AND hlc = $2`,
		board.String(), readingAt(t, 6)); rows != 1 {
		t.Errorf("the board's place was stamped %d times under the device's reading, want once", rows)
	}
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.WhiteboardMove, EntityID: board, HLC: readingAt(t, -5),
		Payload: map[string]any{"parent_page_id": nil}})
	if result.Result != syncdomain.Merged || result.ServerState["parent_page_id"] != parent.String() || boardUnder(parent) != 1 {
		t.Errorf("a board's move older than its place answered %+v", result)
	}
	result = pushOne(stranger, syncservice.Mutation{Kind: syncdomain.WhiteboardMove, EntityID: board, HLC: readingAt(t, 7),
		Payload: map[string]any{"parent_page_id": nil}})
	if result.Result != syncdomain.Rejected || result.ServerState != nil || boardUnder(parent) != 1 {
		t.Errorf("another workspace's board move answered %+v", result)
	}

	// A destination in another workspace: refused, nothing moved, nothing of it told.
	out, err = registry.Invoke(ctx, "CreateContainer", stranger, usecase.Input{"type": "HUB", "name": marker + " theirs"})
	if err != nil {
		t.Fatalf("creating the other workspace's hub: %v", err)
	}
	theirHub := shared.ID(out.String("id"))
	out, err = registry.Invoke(ctx, "CreatePage", stranger, usecase.Input{"hub_id": theirHub.String(), "title": marker + " their page"})
	if err != nil {
		t.Fatalf("creating the other workspace's page: %v", err)
	}
	theirPage := shared.ID(out.String("id"))
	tells := func(result syncservice.Result) bool {
		for _, value := range result.ServerState {
			if text, ok := value.(string); ok && (text == theirPage.String() || text == theirHub.String() || strings.Contains(text, "theirs") || strings.Contains(text, "their page")) {
				return true
			}
		}
		return false
	}
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.PageMove, EntityID: moved, HLC: readingAt(t, 8),
		Payload: map[string]any{"parent_id": theirPage.String()}})
	if result.Result != syncdomain.Rejected || tells(result) || parentOf(moved) != 1 {
		t.Errorf("a page moved under another workspace's page answered %+v", result)
	}
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.WhiteboardMove, EntityID: board, HLC: readingAt(t, 9),
		Payload: map[string]any{"parent_page_id": theirPage.String()}})
	if result.Result != syncdomain.Rejected || tells(result) || boardUnder(parent) != 1 {
		t.Errorf("a board moved under another workspace's page answered %+v", result)
	}
	result = pushOne(actor, syncservice.Mutation{Kind: syncdomain.ContainerReorder, EntityID: hub, HLC: readingAt(t, 10),
		Payload: map[string]any{"before_container_id": theirHub.String()}})
	if result.Result != syncdomain.Rejected || tells(result) || before() != 1 {
		t.Errorf("a hub ranked before another workspace's hub answered %+v", result)
	}

	if strings.Contains(captured.String(), "Kept secret") {
		t.Errorf("a title or a name reached the log: %s", captured.String())
	}
}
