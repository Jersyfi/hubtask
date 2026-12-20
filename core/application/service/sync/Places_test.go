// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package sync

import (
	"context"
	"testing"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/sync"
)

var (
	placeSubject = shared.ID("01936f2a-7c1e-7000-8000-000000000a01")
	placeTarget  = shared.ID("01936f2a-7c1e-7000-8000-000000000a02")
	placeSibling = shared.ID("01936f2a-7c1e-7000-8000-000000000a03")
)

// entityClocks is the server's clock per field, kept per entity and identifier.
type entityClocks map[string]map[string]shared.HLC

func (s entityClocks) Of(_ context.Context, entity string, id shared.ID) (map[string]shared.HLC, error) {
	return s[entity+"/"+id.String()], nil
}

// placeCatalogue is the stub catalogue noting the reading each call carried for a place's field,
// and refusing every read after the first `reads` with `refuseRead`.
type placeCatalogue struct {
	*stubCatalogue
	readings   map[string]shared.HLC
	reads      int
	refuseRead error
}

func (c *placeCatalogue) Invoke(
	ctx context.Context, name string, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	for _, field := range []string{"parent_id", "parent_page_id", "order_key"} {
		if reading, found := appshared.ReadingFrom(ctx, field); found {
			c.readings[name+"."+field] = reading
		}
	}
	if c.refuseRead != nil && (name == "ReadPage" || name == "ReadWhiteboard" || name == "GetContainer") {
		if c.reads == 0 {
			c.stubCatalogue.calls = append(c.stubCatalogue.calls, invocation{name: name, actor: actor, in: in})
			return nil, c.refuseRead
		}
		c.reads--
	}
	return c.stubCatalogue.Invoke(ctx, name, actor, in)
}

// placeKind is one of the three kinds as the tests drive it.
type placeKind struct {
	kind                domain.MutationKind
	read, move, subject string
	entity, field       string
	payload             map[string]any
	moved               usecase.Input
}

func placeKinds() []placeKind {
	return []placeKind{
		{
			kind: domain.PageMove, read: "ReadPage", move: "MovePage", subject: "page_id",
			entity: "page", field: "parent_id",
			payload: map[string]any{"parent_id": placeTarget.String(), "after_id": placeSibling.String()},
			moved:   usecase.Input{"page_id": placeSubject.String(), "parent_id": placeTarget.String(), "after_id": placeSibling.String()},
		},
		{
			kind: domain.WhiteboardMove, read: "ReadWhiteboard", move: "MoveWhiteboard", subject: "whiteboard_id",
			entity: "whiteboard", field: "parent_page_id",
			payload: map[string]any{"parent_page_id": nil, "after_id": placeSibling.String()},
			moved:   usecase.Input{"whiteboard_id": placeSubject.String(), "parent_page_id": "", "after_id": placeSibling.String()},
		},
		{
			kind: domain.ContainerReorder, read: "GetContainer", move: "ReorderContainer", subject: "container_id",
			entity: "container", field: "order_key",
			payload: map[string]any{"before_container_id": placeSibling.String()},
			moved:   usecase.Input{"container_id": placeSubject.String(), "before_container_id": placeSibling.String()},
		},
	}
}

func placing(t *testing.T, k placeKind, clocks entityClocks) (pushFixture, *placeCatalogue) {
	t.Helper()
	f := pushing(t)
	catalogue := &placeCatalogue{stubCatalogue: f.catalogue, readings: map[string]shared.HLC{}}
	catalogue.outputs[k.read] = usecase.Output{"id": placeSubject.String(), "version": 3, k.field: placeTarget.String()}
	catalogue.outputs[k.move] = usecase.Output{"id": placeSubject.String(), "version": 4}
	f.push.Catalogue = catalogue
	f.push.Clocks = clocks
	return f, catalogue
}

func placeMove(k placeKind, at shared.HLC) PushRequest {
	return PushRequest{DeviceID: device, Mutations: []Mutation{{
		OpID: opA, Kind: k.kind, EntityID: placeSubject, HLC: at.String(), Payload: k.payload,
	}}}
}

func placeCalls(c *placeCatalogue) []string {
	names := make([]string, 0, len(c.calls))
	for _, call := range c.calls {
		names = append(names, call.name)
	}
	return names
}

// UC-WRK-38 check 8: a place moved offline is the online move, called as the pushing person under
// the device's reading of the place's field, and answers the subject as it now stands.
func TestAPlaceMovedOfflineIsTheOnlineMoveUnderTheDevicesReading(t *testing.T) {
	for _, k := range placeKinds() {
		t.Run(string(k.kind), func(t *testing.T) {
			f, catalogue := placing(t, k, entityClocks{})
			mine := reading(0, "dev-a")
			response, err := f.push.Push(t.Context(), pusher(), placeMove(k, mine))
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			result := response.Results[0]
			if result.Result != domain.Applied || result.EntityID != placeSubject || result.ServerState["version"] != 3 {
				t.Errorf("answered %+v, want APPLIED with the subject as read", result)
			}
			if names := placeCalls(catalogue); len(names) != 3 || names[0] != k.read || names[1] != k.move || names[2] != k.read {
				t.Fatalf("called %v, want the read, the move, the read", names)
			}
			moved := catalogue.calls[1]
			for name, want := range k.moved {
				if moved.in[name] != want {
					t.Errorf("the move's %s is %v, want %v", name, moved.in[name], want)
				}
			}
			if len(moved.in) != len(k.moved) {
				t.Errorf("the move took %v, want %v", moved.in, k.moved)
			}
			if moved.actor.AccountID != pusher().AccountID {
				t.Errorf("the move ran as %s, want the pushing person", moved.actor.AccountID)
			}
			if catalogue.readings[k.move+"."+k.field] != mine {
				t.Errorf("the move's %s was recorded under %v, want the device's reading", k.field, catalogue.readings)
			}
			if f.catalogue.calls[0].in[k.subject] != placeSubject.String() {
				t.Errorf("the read named %v", f.catalogue.calls[0].in)
			}
		})
	}
}

// Point 50: the latest move wins on the place's own clock. A server reading at or after the
// device's applies nothing and answers MERGED with the subject as the person reads it.
func TestAMoveOlderThanThePlacesClockIsMergedWithTheSubjectAsItStands(t *testing.T) {
	for _, k := range placeKinds() {
		t.Run(string(k.kind), func(t *testing.T) {
			later := entityClocks{k.entity + "/" + placeSubject.String(): {k.field: reading(time.Minute, "server")}}
			f, catalogue := placing(t, k, later)
			response, err := f.push.Push(t.Context(), pusher(), placeMove(k, reading(0, "dev-a")))
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			result := response.Results[0]
			if result.Result != domain.Merged || result.ServerState[k.field] != placeTarget.String() {
				t.Errorf("answered %+v, want MERGED with the subject as read", result)
			}
			if names := placeCalls(catalogue); len(names) != 1 || names[0] != k.read {
				t.Errorf("called %v, want the read alone", names)
			}

			// A clock of another field, or of another entity's same identifier, decides nothing.
			other := entityClocks{"item/" + placeSubject.String(): {k.field: reading(time.Minute, "server")}}
			f, _ = placing(t, k, other)
			response, err = f.push.Push(t.Context(), pusher(), placeMove(k, reading(0, "dev-a")))
			if err != nil || response.Results[0].Result != domain.Applied {
				t.Errorf("another entity's clock answered %+v, %v; want APPLIED", response, err)
			}
		})
	}
}

// Point 52: a person who lost read access gets REJECTED with no state; a move the online use case
// refuses is REJECTED with its code and the subject as the person still reads it, or with none
// where that read is refused too.
func TestARefusedMoveAnswersThePlaceOnlyWhereThePersonStillReadsIt(t *testing.T) {
	forbidden := shared.ErrForbidden.WithDetail("access.forbidden")
	for _, k := range placeKinds() {
		t.Run(string(k.kind), func(t *testing.T) {
			f, catalogue := placing(t, k, entityClocks{})
			catalogue.refuseRead = forbidden
			response, err := f.push.Push(t.Context(), pusher(), placeMove(k, reading(0, "dev-a")))
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			result := response.Results[0]
			if result.Result != domain.Rejected || result.Error == nil || result.Error.MessageCode != "access.forbidden" || result.ServerState != nil {
				t.Errorf("a lost read answered %+v, want REJECTED without a state", result)
			}
			for _, name := range placeCalls(catalogue) {
				if name == k.move {
					t.Errorf("the move ran without the read")
				}
			}

			f, catalogue = placing(t, k, entityClocks{})
			catalogue.errs[k.move] = shared.ErrConflict.WithDetail("pages.parent_cycle")
			response, err = f.push.Push(t.Context(), pusher(), placeMove(k, reading(0, "dev-a")))
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			result = response.Results[0]
			if result.Result != domain.Rejected || result.Error.MessageCode != "pages.parent_cycle" || result.ServerState[k.field] != placeTarget.String() {
				t.Errorf("a refused move answered %+v, want REJECTED with the subject as read", result)
			}

			f, catalogue = placing(t, k, entityClocks{})
			catalogue.errs[k.move] = forbidden
			catalogue.refuseRead, catalogue.reads = forbidden, 1
			response, err = f.push.Push(t.Context(), pusher(), placeMove(k, reading(0, "dev-a")))
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			result = response.Results[0]
			if result.Result != domain.Rejected || result.Error.MessageCode != "access.forbidden" || result.ServerState != nil {
				t.Errorf("a refusal the person can no longer read answered %+v, want REJECTED without a state", result)
			}
		})
	}
}

// A payload field outside the online move's body is refused as the entry's MOVE refuses one, and
// a move that names no subject is refused before anything is read.
func TestAMoveNamesItsSubjectAndOnlyTheOnlineBody(t *testing.T) {
	for _, k := range placeKinds() {
		t.Run(string(k.kind), func(t *testing.T) {
			f, catalogue := placing(t, k, entityClocks{})
			request := placeMove(k, reading(0, "dev-a"))
			request.Mutations[0].Payload = map[string]any{"order_key": "a0", "title": "x"}
			if k.kind == domain.ContainerReorder {
				request.Mutations[0].Payload = map[string]any{"parent_id": placeTarget.String()}
			}
			response, err := f.push.Push(t.Context(), pusher(), request)
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			if result := response.Results[0]; result.Result != domain.Rejected || result.Error.MessageCode != "sync.field_unknown" {
				t.Errorf("an unknown field answered %+v", result)
			}
			for _, name := range placeCalls(catalogue) {
				if name == k.move {
					t.Errorf("the move ran with an unknown field")
				}
			}

			f, catalogue = placing(t, k, entityClocks{})
			request = placeMove(k, reading(0, "dev-a"))
			request.Mutations[0].EntityID = ""
			response, err = f.push.Push(t.Context(), pusher(), request)
			if err != nil {
				t.Fatalf("pushing: %v", err)
			}
			if result := response.Results[0]; result.Result != domain.Rejected || result.Error.MessageCode != "sync.entity_required" {
				t.Errorf("a move without its subject answered %+v", result)
			}
			if len(catalogue.calls) != 0 {
				t.Errorf("a move without its subject read %v", placeCalls(catalogue))
			}
		})
	}
}

// A page's state is the page, as its change record carries it: the reader's own drafts that the
// page's read answers beside it are no part of the place the device returns to.
func TestAMovedPagesStateCarriesNoDraft(t *testing.T) {
	k := placeKinds()[0]
	f, catalogue := placing(t, k, entityClocks{})
	catalogue.outputs["ReadPage"]["drafts"] = []any{map[string]any{"id": "d"}}
	catalogue.outputs["ReadPage"]["draft"] = map[string]any{"body": "mine"}
	response, err := f.push.Push(t.Context(), pusher(), placeMove(k, reading(0, "dev-a")))
	if err != nil {
		t.Fatalf("pushing: %v", err)
	}
	state := response.Results[0].ServerState
	if _, held := state["drafts"]; held {
		t.Errorf("the state carries the drafts: %v", state)
	}
	if _, held := state["draft"]; held {
		t.Errorf("the state carries a draft: %v", state)
	}
}
