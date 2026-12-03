// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"fmt"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// reaching is the people holding a role that may reach a hub, by hub.
type reaching map[shared.ID][]shared.ID

func (r reaching) PeopleReaching(_ context.Context, hubID shared.ID, _ int) ([]shared.ID, error) {
	return r[hubID], nil
}

func findingCodes(findings []MoveFinding) []string {
	out := make([]string, 0, len(findings))
	for _, f := range findings {
		out = append(out, f.Code)
	}
	return out
}

func findingOf(findings []MoveFinding, code string) (MoveFinding, bool) {
	for _, f := range findings {
		if f.Code == code {
			return f, true
		}
	}
	return MoveFinding{}, false
}

var third = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c009")

// Contract §8: the preview names what refuses a board's move to another hub - the hub it already
// is in, a target without WRITE_ITEMS, Whiteboard off at the target and a full target - and writes
// nothing.
func TestTheBoardMovePreviewNamesWhatStopsTheMove(t *testing.T) {
	for _, tc := range []struct {
		name   string
		who    shared.ID
		target shared.ID
		setup  func(s *Studio, boards *store)
		want   string
	}{
		{"the hub it is in", anna, hub, nil, "whiteboards.move_same_hub"},
		{"a target without WRITE_ITEMS", bert, private, nil, "access.not_permitted"},
		{"Whiteboard off at the target", anna, private, func(s *Studio, _ *store) {
			s.Products = products{off: map[shared.ID]bool{private: true}}
		}, module.OffCode},
		{"a full target", anna, private, func(_ *Studio, boards *store) {
			for i := range domain.MaxBoardsPerHub {
				filler := shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-%012d", 800000+i))
				boards.boards[filler] = domain.Board{ID: filler, TenantID: tenant, HubID: private, Title: "Filler"}
			}
		}, "whiteboards.hub_full"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, boards, sink := studio(gate{})
			s.Products = products{}
			if tc.setup != nil {
				tc.setup(&s, boards)
			}
			board := drawn(t, s, boards, hub)
			before := len(sink.entries)
			preview, err := (PreviewWhiteboardMoveToHub{Studio: s}).Execute(context.Background(), actor(tc.who), MoveWhiteboardToHubCommand{
				WhiteboardID: board.ID, TargetHubID: tc.target,
			})
			if err != nil {
				t.Fatal(err)
			}
			if _, found := findingOf(preview.Obstacles, tc.want); !found {
				t.Errorf("the obstacles %v, want %s", findingCodes(preview.Obstacles), tc.want)
			}
			if boards.boards[board.ID].HubID != hub || len(sink.entries) != before {
				t.Error("the preview wrote something")
			}
		})
	}
}

// A writer of the source alone learns nothing of a target hub it may not write: the preview stops
// at access.not_permitted, without the target's room, products or readers (T-36).
func TestTheBoardMovePreviewTellsNothingOfAHubTheCallerMayNotWrite(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Products = products{off: map[shared.ID]bool{private: true}}
	for i := range domain.MaxBoardsPerHub {
		filler := shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-%012d", 800000+i))
		boards.boards[filler] = domain.Board{ID: filler, TenantID: tenant, HubID: private, Title: "Filler"}
	}
	board := drawn(t, s, boards, hub)
	preview, err := (PreviewWhiteboardMoveToHub{Studio: s}).Execute(context.Background(), actor(bert), MoveWhiteboardToHubCommand{
		WhiteboardID: board.ID, TargetHubID: private,
	})
	if err != nil {
		t.Fatal(err)
	}
	if codes := findingCodes(preview.Obstacles); len(codes) != 1 || codes[0] != "access.not_permitted" {
		t.Errorf("the obstacles %v, want access.not_permitted alone", codes)
	}
	if len(preview.Consequences) != 0 {
		t.Errorf("the consequences %v, want none", findingCodes(preview.Consequences))
	}
}

// Contract §8: the preview of a board under a page names that it stands at the top of the target,
// and the person who reads it here and would not read it there.
func TestTheBoardMovePreviewNamesWhatChanges(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Products = products{}
	s.Reaching = reaching{hub: {anna, bert, third}}
	board := drawn(t, s, boards, hub)
	placed := boards.boards[board.ID]
	placed.ParentPageID = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c0b1")
	boards.boards[board.ID] = placed

	preview, err := (PreviewWhiteboardMoveToHub{Studio: s}).Execute(context.Background(), actor(anna), MoveWhiteboardToHubCommand{
		WhiteboardID: board.ID, TargetHubID: private,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Obstacles) != 0 {
		t.Fatalf("obstacles %v", findingCodes(preview.Obstacles))
	}
	if _, found := findingOf(preview.Consequences, "whiteboards.move_leaves_page"); !found {
		t.Errorf("no whiteboards.move_leaves_page among %v", findingCodes(preview.Consequences))
	}
	lost, found := findingOf(preview.Consequences, "whiteboards.move_loses_access")
	if !found || lost.Params["count"] != "2" || lost.Params["account_ids"] != bert.String()+","+third.String() {
		t.Errorf("whiteboards.move_loses_access %+v, want Bert and the third person", lost)
	}
}

// Contract §8: a board moves to the end of the top of another hub, keeping its id, objects,
// versions and files, and leaves the page it stood under; the move is refused with the preview's
// obstacle, and its audit entry names both hubs.
func TestABoardMovesToAnotherHub(t *testing.T) {
	s, boards, sink := studio(gate{})
	s.Products = products{}
	board := drawn(t, s, boards, hub)
	placed := boards.boards[board.ID]
	placed.ParentPageID = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c0b2")
	boards.boards[board.ID] = placed
	versions := len(boards.versions[board.ID])
	move := MoveWhiteboardToHub{Studio: s}.Descriptor().Handler

	if _, err := move.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "target_hub_id": hub.String()}); detail(err) != "whiteboards.move_same_hub" {
		t.Errorf("a move to its own hub answered %v", err)
	}
	if _, err := move.Invoke(context.Background(), actor(bert), usecase.Input{"whiteboard_id": board.ID.String(), "target_hub_id": private.String()}); err == nil {
		t.Error("Bert moved a board into Anna's private hub")
	}
	if boards.boards[board.ID].HubID != hub {
		t.Fatal("a refused move moved the board")
	}

	out, err := move.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "target_hub_id": private.String()})
	if err != nil {
		t.Fatalf("moving: %v", err)
	}
	moved := boards.boards[board.ID]
	if out.String("id") != board.ID.String() || moved.HubID != private || !moved.ParentPageID.IsZero() ||
		len(moved.Scene.Elements) != len(board.Scene.Elements) || len(boards.versions[board.ID]) != versions {
		t.Fatalf("moved %+v with %d versions", moved, len(boards.versions[board.ID]))
	}
	last := sink.entries[len(sink.entries)-1]
	if last.Action != BoardMovedToHubAction || last.TargetID != board.ID {
		t.Errorf("the last audit entry %s on %s", last.Action, last.TargetID)
	}
	// Its live document is judged at the hub it moved to from the next catch-up on.
	if place, err := (Locator{Studio: s}).Locate(context.Background(), actor(anna), board.ID); err != nil || place.HubID != private {
		t.Errorf("the live document stands at %+v (%v), want the hub it moved to", place, err)
	}
}
