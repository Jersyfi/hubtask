// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/service/access"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// moveRevoker notes what the move said may have been lost, and what it announced; who actually
// lost what is access.Revocations' decision, tested there.
type moveRevoker struct {
	moves     [][2]domain.Container
	announced []access.Loss
}

func (r *moveRevoker) AfterContainerMoved(_ context.Context, from, to domain.Container) (access.Loss, error) {
	r.moves = append(r.moves, [2]domain.Container{from, to})
	if from.ParentID == to.ParentID {
		return access.Loss{}, nil
	}
	return access.Loss{Accounts: []shared.ID{accountID}, Scope: identity.CollectionScope(to.ID)}, nil
}

func (r *moveRevoker) Announce(_ context.Context, _ shared.ID, losses ...access.Loss) error {
	for _, loss := range losses {
		if len(loss.Accounts) != 0 {
			r.announced = append(r.announced, loss)
		}
	}
	return nil
}

// move is the use case over the harness, with a revoker that notes what it was told.
func (h *containerHarness) move() MoveContainer {
	return MoveContainer{Writer: h.writer, Revocations: h.revoker}
}

// moving wires a harness with two hubs and a collection in the first, which is the shape every
// case below starts from.
func moving(t *testing.T) *containerHarness {
	t.Helper()

	h := newContainerHarness()
	h.revoker = &moveRevoker{}
	h.withHub(hubID, "Private")
	h.withHub(otherHubID, "Work")
	h.withCollection()
	return h
}

// sibling stores another collection at one level, so that a test about ranking has something to
// rank against.
func (h *containerHarness) sibling(id shared.ID, parentID shared.ID, name, orderKey string) domain.Container {
	container := domain.Container{
		ID: id, TenantID: tenantID, Type: domain.ContainerCollection, ParentID: parentID,
		Name: name, OrderKey: orderKey, CompletionPolicy: domain.CompletionManual,
		CreatedBy: accountID, CreatedAt: now, UpdatedAt: now, Version: 1,
	}
	h.containers.stored[id] = container
	return container
}

var (
	booksID  = shared.MustParseID("0192f000-0000-7000-8000-00000000002b")
	travelID = shared.MustParseID("0192f000-0000-7000-8000-00000000002c")
)

func TestMovingACollectionIntoAnotherHub(t *testing.T) {
	h := moving(t)

	moved, err := h.move().Execute(t.Context(), actor(), MoveContainerCommand{
		ContainerID: shoppingID, TargetParentID: otherHubID,
	})
	if err != nil {
		t.Fatalf("the move was refused: %v", err)
	}

	if moved.ParentID != otherHubID {
		t.Errorf("parent %s, want the other hub", moved.ParentID)
	}
	if len(h.containers.written) != 1 || h.containers.written[0].method != "placement" {
		t.Fatalf("unexpected writes: %+v", h.containers.written)
	}
	if len(h.events.appended) != 1 || h.events.appended[0].Type != event.ContainerMoved {
		t.Fatalf("unexpected events: %+v", h.events.appended)
	}
	// The hub it came from travels beside the snapshot, so a consumer that cares only about
	// reparenting compares it with parent_id.
	if h.events.appended[0].Payload["from_parent_id"] != hubID.String() {
		t.Errorf("the event does not say where it came from: %+v", h.events.appended[0].Payload)
	}
	if len(h.audit.entries) != 1 || h.audit.entries[0].Action != ContainerMovedAction {
		t.Fatalf("unexpected audit entries: %+v", h.audit.entries)
	}
	// Whoever read it through the hub it left is told: the move says where it came from
	// and where it went, after the placement is written.
	if len(h.revoker.moves) != 1 || h.revoker.moves[0][0].ParentID != hubID || h.revoker.moves[0][1].ParentID != otherHubID {
		t.Errorf("the revocation was told %+v, want the move from one hub to the other", h.revoker.moves)
	}
	if len(h.revoker.announced) != 1 {
		t.Errorf("announced %v, want the one loss", h.revoker.announced)
	}
}

// Both hubs are put to the authorisation service, because taking a collection out of a hub is a
// change to that hub as much as to the destination.
func TestMovingAsksThePermissionOfBothHubs(t *testing.T) {
	h := moving(t)

	if _, err := h.move().Execute(t.Context(), actor(), MoveContainerCommand{
		ContainerID: shoppingID, TargetParentID: otherHubID,
	}); err != nil {
		t.Fatalf("the move was refused: %v", err)
	}

	if len(h.authorizer.requests) != 2 {
		t.Fatalf("%d permission questions, want one per hub", len(h.authorizer.requests))
	}
}

// A reorder within one hub is the same operation, and it asks one question rather than two: there
// is no second hub for it to be about.
func TestReorderingWithinTheSameHubAsksOneQuestion(t *testing.T) {
	h := moving(t)
	h.sibling(booksID, hubID, "Books", "a1")
	h.sibling(travelID, hubID, "Travel", "a2")

	moved, err := h.move().Execute(t.Context(), actor(), MoveContainerCommand{
		ContainerID: shoppingID, TargetParentID: hubID, BeforeContainerID: travelID,
	})
	if err != nil {
		t.Fatalf("the reorder was refused: %v", err)
	}
	if len(h.authorizer.requests) != 1 {
		t.Errorf("%d permission questions, want one", len(h.authorizer.requests))
	}
	if moved.ParentID != hubID {
		t.Errorf("the reorder changed the hub: %s", moved.ParentID)
	}
	// The rank lands between the two neighbours, which is what makes an insertion renumber nothing.
	if moved.OrderKey <= "a1" || moved.OrderKey >= "a2" {
		t.Errorf("rank %q is not between Books and Travel", moved.OrderKey)
	}
	// Nobody lost anything: the collection is where it was, for everybody who could read it.
	if len(h.revoker.announced) != 0 {
		t.Errorf("a reorder announced a loss: %v", h.revoker.announced)
	}
}

// A client that asked for a position and got the end of the list has been ignored, so a sibling
// that is not at the destination is its own answer.
func TestASiblingThatIsNotAtTheDestinationIsRefused(t *testing.T) {
	h := moving(t)
	// Books is in the hub the collection is leaving, not in the one it is moving into.
	h.sibling(booksID, hubID, "Books", "a1")

	_, err := h.move().Execute(t.Context(), actor(), MoveContainerCommand{
		ContainerID: shoppingID, TargetParentID: otherHubID, BeforeContainerID: booksID,
	})
	assertValidation(t, err, "containers.before_container_not_in_level")
}

// The acceptance criterion: moving a collection under a name collision is refused. The unique index
// is what decides it, so this proves the adapter's answer reaches the caller unchanged rather than
// being turned into something else on the way.
func TestANameCollisionAtTheDestinationIsRefused(t *testing.T) {
	h := moving(t)
	h.containers.writeErr = shared.ErrConflict.
		WithDetail("containers.name_taken").
		WithParams(map[string]string{"name": "Shopping"})

	_, err := h.move().Execute(t.Context(), actor(), MoveContainerCommand{
		ContainerID: shoppingID, TargetParentID: otherHubID,
	})
	assertConflict(t, err, "containers.name_taken")
	if len(h.events.appended) != 0 {
		t.Error("a refused move announced itself anyway")
	}
}

func TestMovingRefusesWhatTheTreeDoesNotAllow(t *testing.T) {
	cases := []struct {
		name       string
		prepare    func(*containerHarness) MoveContainerCommand
		detailCode string
	}{
		{
			name: "a hub has no destination",
			prepare: func(*containerHarness) MoveContainerCommand {
				return MoveContainerCommand{ContainerID: hubID, TargetParentID: otherHubID}
			},
			detailCode: "containers.hub_not_movable",
		},
		{
			name: "into itself",
			prepare: func(*containerHarness) MoveContainerCommand {
				return MoveContainerCommand{ContainerID: shoppingID, TargetParentID: shoppingID}
			},
			detailCode: "containers.parent_is_self",
		},
		{
			name: "into a hub that is not there",
			prepare: func(*containerHarness) MoveContainerCommand {
				return MoveContainerCommand{
					ContainerID:    shoppingID,
					TargetParentID: shared.MustParseID("0192f000-0000-7000-8000-00000000003b"),
				}
			},
			detailCode: "containers.parent_not_found",
		},
		{
			name: "without a destination at all",
			prepare: func(*containerHarness) MoveContainerCommand {
				return MoveContainerCommand{ContainerID: shoppingID}
			},
			detailCode: "containers.target_parent_required",
		},
		{
			name: "into an archived hub",
			prepare: func(h *containerHarness) MoveContainerCommand {
				target := h.containers.stored[otherHubID]
				target.ArchivedAt = &archivedEarly
				h.containers.stored[otherHubID] = target
				return MoveContainerCommand{ContainerID: shoppingID, TargetParentID: otherHubID}
			},
			detailCode: "containers.parent_archived",
		},
		{
			name: "an archived collection stays where it is",
			prepare: func(h *containerHarness) MoveContainerCommand {
				collection := h.containers.stored[shoppingID]
				collection.ArchivedAt = &archivedEarly
				h.containers.stored[shoppingID] = collection
				return MoveContainerCommand{ContainerID: shoppingID, TargetParentID: otherHubID}
			},
			detailCode: "containers.archived",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := moving(t)
			cmd := c.prepare(h)

			_, err := h.move().Execute(t.Context(), actor(), cmd)
			assertCode(t, err, c.detailCode)
			if len(h.containers.written) != 0 {
				t.Errorf("a refused move wrote a row: %+v", h.containers.written)
			}
		})
	}
}

// A repeat is harmless, and it is the exclusion of the moving container from its own level that
// makes it so: the bounds are the same both times, so the rank the ordering service hands back is
// the rank the collection already has, and nothing is written the second time.
func TestRepeatingAMoveWritesNothingTheSecondTime(t *testing.T) {
	h := moving(t)
	h.sibling(booksID, otherHubID, "Books", "a1")
	handler := h.move()
	cmd := MoveContainerCommand{ContainerID: shoppingID, TargetParentID: otherHubID}

	if _, err := handler.Execute(t.Context(), actor(), cmd); err != nil {
		t.Fatalf("the move was refused: %v", err)
	}
	if len(h.containers.written) != 1 {
		t.Fatalf("the first move wrote %d rows", len(h.containers.written))
	}

	if _, err := handler.Execute(t.Context(), actor(), cmd); err != nil {
		t.Fatalf("the repeat was refused: %v", err)
	}
	if len(h.containers.written) != 1 || len(h.events.appended) != 1 {
		t.Errorf("the repeat wrote again: %d rows, %d events",
			len(h.containers.written), len(h.events.appended))
	}
}

// A collection that inherits takes its new hub's structure with it, and an offline client is told
// so: the move is the change of every inherited setting at once (offline-sync.md §4.2).
func TestACollectionMovedToAnotherHubRecordsTheStructureItNowHas(t *testing.T) {
	h := moving(t)
	store := newStructureStore(h.containers)
	bound := domain.NewStructureBound(seededProfiles(), seededProfiles())
	list, err := domain.FindPreset(domain.PresetList, bound)
	if err != nil {
		t.Fatalf("the preset: %v", err)
	}
	target := h.containers.stored[otherHubID]
	target.Structure = domain.StructureLayer{Preset: domain.PresetList, Values: list.Values}
	h.containers.stored[otherHubID] = target

	use := h.move()
	use.Structure = StructureResolver{
		Containers: h.containers, Structures: store, Profiles: &profiles{rows: seededProfiles()},
	}
	if _, err := use.Execute(t.Context(), actor(), MoveContainerCommand{
		ContainerID: shoppingID, TargetParentID: otherHubID,
	}); err != nil {
		t.Fatalf("the move was refused: %v", err)
	}

	var structure map[string]any
	for _, change := range h.changes.recorded {
		if change.Field == structureField && change.EntityID == shoppingID {
			structure, _ = change.Payload[structureField].(map[string]any)
		}
	}
	if structure == nil {
		t.Fatalf("no structure recorded for the moved collection: %+v", h.changes.recorded)
	}
	if sourceOf(structure, "levels") != "HUB" {
		t.Errorf("levels come from %q, want the new hub", sourceOf(structure, "levels"))
	}
	settings, _ := structure["settings"].(map[string]any)
	levels, _ := settings["levels"].([]any)
	if len(levels) != 1 {
		t.Errorf("levels %v, want List's one level", levels)
	}
	// The destination hub was held while the collection's structure was read from it, so a hub
	// writer fanning out sees the collection or waits for it.
	if !slices.Contains(store.held, otherHubID) {
		t.Errorf("held %v, want the destination hub", store.held)
	}
}

func TestReorderingInTheSameHubRecordsNoStructure(t *testing.T) {
	h := moving(t)
	use := h.move()
	use.Structure = StructureResolver{
		Containers: h.containers, Structures: newStructureStore(h.containers),
		Profiles: &profiles{rows: seededProfiles()},
	}
	h.sibling(booksID, hubID, "Books", "a5")
	if _, err := use.Execute(t.Context(), actor(), MoveContainerCommand{
		ContainerID: shoppingID, TargetParentID: hubID, BeforeContainerID: booksID,
	}); err != nil {
		t.Fatalf("the reorder was refused: %v", err)
	}
	for _, change := range h.changes.recorded {
		if change.Field == structureField {
			t.Errorf("a reorder recorded the structure: %+v", change)
		}
	}
}

// hubLevels answers whether the collection names a level of the hub it is asked about.
type hubLevels struct {
	bound map[shared.ID]bool
	asked []shared.ID
}

func (l *hubLevels) OfHubInCollection(_ context.Context, _ shared.ID, hub shared.ID) (bool, error) {
	l.asked = append(l.asked, hub)
	return l.bound[hub], nil
}

// UC-WRK-47 at the server (application §2.2): a collection whose entries or own ladder name a level
// of its hub's own is refused levels.hub_bound on a move to another hub, and writes nothing; a
// reorder in the same hub asks nothing, and a collection naming none moves.
func TestACollectionOnItsHubsOwnLevelsStaysInTheHub(t *testing.T) {
	for _, tc := range []struct {
		name   string
		target shared.ID
		bound  bool
		code   string
	}{
		{"its hub's own levels, to another hub", otherHubID, true, "levels.hub_bound"},
		{"no level of its hub, to another hub", otherHubID, false, ""},
		{"its hub's own levels, a reorder in the hub", hubID, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := moving(t)
			levels := &hubLevels{bound: map[shared.ID]bool{hubID: tc.bound}}
			move := h.move()
			move.Levels = levels
			_, err := move.Execute(t.Context(), actor(), MoveContainerCommand{
				ContainerID: shoppingID, TargetParentID: tc.target,
			})
			if got := detail(err); got != tc.code {
				t.Fatalf("answered %q (%v), want %q", got, err, tc.code)
			}
			if tc.code != "" && len(h.containers.written)+len(h.events.appended) != 0 {
				t.Errorf("the refused move wrote %+v", h.containers.written)
			}
			if tc.target == hubID && len(levels.asked) != 0 {
				t.Errorf("a reorder asked about the levels of %v", levels.asked)
			}
		})
	}
}
