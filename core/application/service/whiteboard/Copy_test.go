// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// products answers Whiteboard off at the hubs it names.
type products struct{ off map[shared.ID]bool }

func (p products) RequireOption(_ context.Context, _ appshared.ActorContext, hubID, _ shared.ID, ref module.OptionRef) error {
	if ref != (module.OptionRef{Module: module.Whiteboard}) || p.off[hubID] {
		return module.OptionRefusal(ref, module.OffCode)
	}
	return nil
}

var drawnPicture = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c0a1")

// drawn makes a board in the hub with the objects a door sends and a picture it holds.
func drawn(t *testing.T, s Studio, boards *store, in shared.ID) domain.Board {
	t.Helper()
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna),
		usecase.Input{"hub_id": in.String(), "title": "Retro", "elements": sent()})
	if err != nil {
		t.Fatal(err)
	}
	board := boards.boards[shared.MustParseID(out.String("id"))]
	board.Scene.Elements = append(board.Scene.Elements, domain.Element{
		ID: "p1", Kind: domain.KindImage, Width: 100, Height: 100, Media: drawnPicture,
	})
	boards.boards[board.ID] = board
	if err := boards.AttachMedia(context.Background(), board.ID, drawnPicture); err != nil {
		t.Fatal(err)
	}
	return board
}

// Contract §8: a board's copy is a new board with its objects and the files they draw, in its hub
// or the one given, under the title given or the board's, without its versions or comments, and
// its audit entry names the source.
func TestABoardIsCopiedWithItsObjectsAndFiles(t *testing.T) {
	s, boards, sink := studio(gate{})
	s.Products = products{}
	source := drawn(t, s, boards, hub)
	copyOf := CopyWhiteboard{Studio: s}.Descriptor().Handler

	same, err := copyOf.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": source.ID.String()})
	if err != nil {
		t.Fatalf("copying: %v", err)
	}
	id := shared.MustParseID(same.String("id"))
	copied := boards.boards[id]
	if id == source.ID || copied.HubID != hub || copied.Title != "Retro" || copied.CreatedBy != anna ||
		len(copied.Scene.Elements) != len(source.Scene.Elements) {
		t.Fatalf("the copy is %+v, want a new board of the hub with the board's %d objects", copied, len(source.Scene.Elements))
	}
	if !slices.Equal(boards.media[id], []shared.ID{drawnPicture}) {
		t.Errorf("the copy holds %v, want the picture it draws", boards.media[id])
	}
	if len(boards.versions[id]) != 1 {
		t.Errorf("the copy has %d versions, want its own first one alone", len(boards.versions[id]))
	}
	if last := sink.entries[len(sink.entries)-1]; last.Action != BoardCopiedAction || last.TargetID != id {
		t.Errorf("the audit entry is %+v, want %s of the copy", last, BoardCopiedAction)
	}
	if named := copiedFrom(t, sink); named != source.ID.String() {
		t.Errorf("the audit entry names %s as the source, want %s", named, source.ID)
	}

	other, err := copyOf.Invoke(context.Background(), actor(anna), usecase.Input{
		"whiteboard_id": source.ID.String(), "target_hub_id": private.String(), "title": "Retro, again",
	})
	if err != nil {
		t.Fatalf("copying into another hub: %v", err)
	}
	if copied := boards.boards[shared.MustParseID(other.String("id"))]; copied.HubID != private || copied.Title != "Retro, again" {
		t.Errorf("the copy into another hub is %+v", copied)
	}
}

// copiedFrom reads the source the last audit entry names.
func copiedFrom(t *testing.T, sink *trail) string {
	t.Helper()
	change, ok := sink.entries[len(sink.entries)-1].Changes["source"].(map[string]any)
	if !ok {
		t.Fatalf("no source in %+v", sink.entries[len(sink.entries)-1].Changes)
	}
	return fmt.Sprint(change["to"])
}

// A copy is refused where the board or the new board would be: a board the caller does not read is
// not found, a hub the caller does not write refuses, Whiteboard off at the target answers
// module.off and a full hub takes no copy; none of them writes a board.
func TestACopyIsRefusedWhereTheBoardOrANewBoardWouldBe(t *testing.T) {
	s, boards, _ := studio(gate{reader: true})
	s.Products = products{off: map[shared.ID]bool{private: true}}
	source := drawn(t, s, boards, hub)
	secret := drawn(t, s, boards, private)
	copyOf := CopyWhiteboard{Studio: s}.Descriptor().Handler
	count := len(boards.boards)
	for _, c := range []struct {
		name string
		who  shared.ID
		in   usecase.Input
		want func(error) bool
	}{
		{"a board the caller does not read", bert, usecase.Input{"whiteboard_id": secret.ID.String()},
			func(err error) bool { return errors.Is(err, shared.ErrNotFound) }},
		{"a hub the caller does not write", bert, usecase.Input{"whiteboard_id": source.ID.String()},
			func(err error) bool { return err != nil }},
		{"Whiteboard off at the target", anna, usecase.Input{"whiteboard_id": source.ID.String(), "target_hub_id": private.String()},
			func(err error) bool { return detail(err) == module.OffCode }},
	} {
		if _, err := copyOf.Invoke(context.Background(), actor(c.who), c.in); !c.want(err) {
			t.Errorf("%s: %v", c.name, err)
		}
		if len(boards.boards) != count {
			t.Fatalf("%s wrote a board", c.name)
		}
	}
	for i := 1; i < domain.MaxBoardsPerHub; i++ {
		filler := shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-%012d", 900000+i))
		boards.boards[filler] = domain.Board{ID: filler, TenantID: tenant, HubID: hub, Title: "Filler"}
	}
	count = len(boards.boards)
	if _, err := copyOf.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": source.ID.String()}); detail(err) != "whiteboards.hub_full" {
		t.Errorf("a copy into a full hub: %v", err)
	}
	if len(boards.boards) != count {
		t.Errorf("a refused copy wrote a board: %d boards, want %d", len(boards.boards), count)
	}
}

// Specification §7.1 and known-traps.md: a copy hands a board's objects beyond its readers, so
// another person's object private mode covers is left out with the connector to it, and the
// copier's own stays with its words, uncovered.
func TestACopyLeavesOutWhatPrivateModeCoversForTheCopier(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Products = products{}
	source := drawn(t, s, boards, hub)
	source.Scene.Elements = append(source.Scene.Elements,
		domain.Element{ID: "mine", Kind: domain.KindSticky, X: 200, Y: 10, Width: 100, Height: 100, Text: "Anna's words", CoveredBy: anna},
		domain.Element{ID: "his", Kind: domain.KindSticky, X: 400, Y: 10, Width: 100, Height: 100, Text: "Bert's words", CoveredBy: bert},
		domain.Element{ID: "tie", Kind: domain.KindConnector, From: "mine", To: "his"},
	)
	boards.boards[source.ID] = source

	out, err := CopyWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": source.ID.String()})
	if err != nil {
		t.Fatalf("copying: %v", err)
	}
	copied := boards.boards[shared.MustParseID(out.String("id"))]
	var mine bool
	for _, element := range copied.Scene.Elements {
		if element.ID == "his" || element.ID == "tie" || !element.CoveredBy.IsZero() {
			t.Errorf("the copy carries %+v", element)
		}
		mine = mine || (element.ID == "mine" && element.Text == "Anna's words")
	}
	if !mine {
		t.Error("the copier's own covered note is not in the copy with its words")
	}
}

// Specification §7.1: a board's copy gets an office file of its own, so an edit of the copy's file
// reaches neither the board it was copied from nor any other; its picture is shared.
func TestACopyKeepsAnOfficeFileOfItsOwn(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Products = products{}
	copies := &copier{office: map[shared.ID]bool{annasOffer: true}}
	s.Copier = copies
	source := drawn(t, s, boards, hub)
	source.Scene.Elements = append(source.Scene.Elements, domain.Element{ID: "o1", Kind: domain.KindFile, Width: 240, Height: 80, Media: annasOffer, Text: "Offer"})
	boards.boards[source.ID] = source
	if err := boards.AttachMedia(context.Background(), source.ID, annasOffer); err != nil {
		t.Fatal(err)
	}

	out, err := CopyWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": source.ID.String()})
	if err != nil {
		t.Fatalf("copying: %v", err)
	}
	id := shared.MustParseID(out.String("id"))
	var own shared.ID
	for _, element := range boards.boards[id].Scene.Elements {
		if element.ID == "o1" {
			own = element.Media
		}
	}
	if own.IsZero() || own == annasOffer {
		t.Fatalf("the copy's file card draws %v, want a copy of its own", own)
	}
	if !slices.Contains(boards.media[id], own) || slices.Contains(boards.media[id], annasOffer) || !slices.Contains(boards.media[id], drawnPicture) {
		t.Errorf("the copy holds %v, want its own office file and the shared picture", boards.media[id])
	}
	if !slices.Contains(boards.media[source.ID], annasOffer) {
		t.Errorf("the source holds %v, want its office file still", boards.media[source.ID])
	}
}

// A copy is the same board: it keeps the background.
func TestCopyKeepsTheBackground(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Products = products{}
	source := drawn(t, s, boards, hub)
	source.Background = domain.BackgroundNone
	boards.boards[source.ID] = source
	out, err := CopyWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": source.ID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if out["background"] != "NONE" || boards.boards[shared.MustParseID(out.String("id"))].Background != domain.BackgroundNone {
		t.Fatalf("the copy's background %v", out["background"])
	}
}

// A copy is the same board: it keeps the colour.
func TestCopyKeepsTheBackgroundColor(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Products = products{}
	source := drawn(t, s, boards, hub)
	source.BackgroundColor = domain.BackgroundColorViolet
	boards.boards[source.ID] = source
	out, err := CopyWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": source.ID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if out["background_color"] != "VIOLET" || boards.boards[shared.MustParseID(out.String("id"))].BackgroundColor != domain.BackgroundColorViolet {
		t.Fatalf("the copy's colour %v", out["background_color"])
	}
}
