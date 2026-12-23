// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"slices"
	"strconv"
	"testing"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

var (
	annasPicture = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c201")
	privatePic   = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c202")
	pending      = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c203")
	annasAvatar  = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c204")
	// templateLogo is Bert's picture that a template of the workspace holds.
	templateLogo = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c205")
	annasOffer   = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c206")
	// templatePlan is Bert's office file that a template of the workspace keeps.
	templatePlan = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c207")
)

// uploads holds Anna's picture, one on a board of the private hub, an upload not confirmed and
// Anna's own picture of herself, uploaded as her avatar.
type uploads struct{}

func (uploads) Find(_ context.Context, id shared.ID) (media.Object, error) {
	switch id {
	case annasPicture:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAttachment, CreatedBy: anna}, nil
	case privatePic:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAttachment, CreatedBy: anna}, nil
	case pending:
		return media.Object{ID: id, Status: media.StatusPending, Usage: media.UsageAttachment, CreatedBy: bert}, nil
	case annasAvatar:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAvatar, CreatedBy: anna}, nil
	case annasOffer:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAttachment, CreatedBy: anna, FileName: "offer.docx"}, nil
	case templateLogo:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAttachment, CreatedBy: bert}, nil
	case templatePlan:
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAttachment, CreatedBy: bert, FileName: "plan.docx"}, nil
	}
	return media.Object{}, shared.ErrNotFound.WithDetail("media.not_found")
}

func (u uploads) FindMany(ctx context.Context, ids []shared.ID) ([]media.Object, error) {
	var out []media.Object
	for _, id := range ids {
		if object, err := u.Find(ctx, id); err == nil {
			out = append(out, object)
		}
	}
	return out, nil
}

func (uploads) HeldByWhiteboardTemplate(_ context.Context, id shared.ID) (bool, error) {
	return id == templateLogo || id == templatePlan, nil
}

func (uploads) ReferencingBoards(_ context.Context, id shared.ID) ([]shared.ID, error) {
	switch id {
	case annasPicture:
		return []shared.ID{hub}, nil
	case privatePic:
		return []shared.ID{private}, nil
	}
	return nil, nil
}

// UC-CNV-08 check 1: a writer places their own upload on a board, and a picture object draws it.
// UC-CNV-08 check 2: a picture another board they may read holds is placed too (copied between
// boards); one only a board out of reach holds, an unconfirmed upload or none at all is not
// found, and a reader who may not write is refused.
func TestAPictureIsPlacedOnABoard(t *testing.T) {
	s, boards, sink := studio(gate{reader: true})
	s.Media, s.Reader = uploads{}, reader{gate: gate{reader: true}}
	board, _, err := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Moodboard"})
	if err != nil {
		t.Fatal(err)
	}
	place := AttachWhiteboardMedia{Studio: s}.Descriptor().Handler
	if _, err := place.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "media_id": annasPicture.String()}); err != nil {
		t.Fatal(err)
	}
	if got := boards.media[board.ID]; len(got) != 1 || got[0] != annasPicture {
		t.Fatalf("held %v", got)
	}
	if last := sink.entries[len(sink.entries)-1]; last.Action != BoardMediaPlacedAction {
		t.Fatalf("recorded %v", last.Action)
	}
	_, err = UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{
		"whiteboard_id": board.ID.String(),
		"elements":      []any{map[string]any{"id": "i1", "kind": "IMAGE", "width": 320.0, "height": 200.0, "media_id": annasPicture.String()}},
	})
	if err != nil {
		t.Fatal(err)
	}
	read, err := ReadWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": board.ID.String()})
	if err != nil || read["elements"].([]usecase.Output)[0]["media_id"] != annasPicture.String() {
		t.Fatalf("read %v, %v", read, err)
	}

	other, _, err := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Copy"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (AttachWhiteboardMedia{Studio: s}).Execute(context.Background(), actor(anna), other.ID, annasPicture); err != nil {
		t.Fatalf("the uploader copied: %v", err)
	}
	// An upload staged for another use is refused as an item's attachments refuse it.
	if _, err := (AttachWhiteboardMedia{Studio: s}).Execute(context.Background(), actor(anna), other.ID, annasAvatar); detail(err) != "media.usage_mismatch" {
		t.Errorf("the uploader's avatar was placed: %v", err)
	}
	if slices.Contains(boards.media[other.ID], annasAvatar) {
		t.Error("the avatar is held by the board")
	}
	for _, c := range []struct {
		name   string
		object shared.ID
		want   string
	}{
		{"a picture only a private board holds", privatePic, "whiteboards.media_not_found"},
		{"an upload not confirmed", pending, "whiteboards.media_not_found"},
		{"no upload at all", shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c299"), "whiteboards.media_not_found"},
	} {
		s2 := s
		s2.Authorizer = gate{}
		if _, err := (AttachWhiteboardMedia{Studio: s2}).Execute(context.Background(), actor(bert), other.ID, c.object); detail(err) != c.want {
			t.Errorf("%s: got %v", c.name, err)
		}
	}
	s3 := s
	s3.Authorizer = gate{}
	if _, err := (AttachWhiteboardMedia{Studio: s3}).Execute(context.Background(), actor(bert), other.ID, annasPicture); err != nil {
		t.Errorf("a picture a readable board holds: %v", err)
	}
	if _, err := (AttachWhiteboardMedia{Studio: s}).Execute(context.Background(), actor(bert), other.ID, annasPicture); detail(err) != "containers.not_found" {
		t.Errorf("a reader who may not write placed a file: %v", err)
	}
}

// Placing what a board already holds is a retry and answers as the first placing did, even on a
// board that holds as many files as it may, and writes nothing.
func TestPlacingWhatABoardHoldsAgainIsARetry(t *testing.T) {
	s, boards, sink := studio(gate{})
	s.Media = uploads{}
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: s}.Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Moodboard"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (AttachWhiteboardMedia{Studio: s}).Execute(ctx, actor(anna), board.ID, annasPicture); err != nil {
		t.Fatal(err)
	}
	ids := counter{n: 900}
	for range domain.MaxFiles - 1 {
		boards.media[board.ID] = append(boards.media[board.ID], ids.NewID())
	}
	recorded := len(sink.entries)
	if _, err := (AttachWhiteboardMedia{Studio: s}).Execute(ctx, actor(anna), board.ID, annasPicture); err != nil {
		t.Fatalf("the retry answered %v", err)
	}
	if len(sink.entries) != recorded {
		t.Fatal("a retry that changed nothing was recorded")
	}
	if _, err := (AttachWhiteboardMedia{Studio: s}).Execute(ctx, actor(anna), board.ID, privatePic); detail(err) != "whiteboards.media_full" {
		t.Fatalf("a new file on a full board answered %v", err)
	}
}

func pictures(ids ...shared.ID) []any {
	out := make([]any, len(ids))
	for i, id := range ids {
		out[i] = map[string]any{"id": "i" + strconv.Itoa(i), "kind": "IMAGE", "width": 320.0, "height": 200.0, "media_id": id.String()}
	}
	return out
}

// UC-CNV-08 check 8: a save places the saver's own confirmed uploads its objects name, with one
// whiteboard.media_placed entry for the save, and a make places them as well.
func TestASavePlacesTheSaversOwnFiles(t *testing.T) {
	s, boards, sink := studio(gate{})
	s.Media = uploads{}
	ctx := context.Background()
	made, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{
		"hub_id": hub.String(), "title": "Moodboard", "elements": pictures(annasPicture),
	})
	if err != nil {
		t.Fatal(err)
	}
	id := shared.ID(made["id"].(string))
	if !slices.Contains(boards.media[id], annasPicture) || made["file_count"] != 1 || made["unplaced_media"] != nil {
		t.Errorf("making placed %v, answered %v files and %v unplaced; want Anna's picture placed", boards.media[id], made["file_count"], made["unplaced_media"])
	}

	empty, _, err := CreateWhiteboard{Studio: s}.Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Later"})
	if err != nil {
		t.Fatal(err)
	}
	before := len(sink.entries)
	saved, err := UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{
		"whiteboard_id": empty.ID.String(), "elements": pictures(annasPicture),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(boards.media[empty.ID], annasPicture) || saved["file_count"] != 1 {
		t.Errorf("saving placed %v and answered %v files", boards.media[empty.ID], saved["file_count"])
	}
	placed := 0
	for _, entry := range sink.entries[before:] {
		if entry.Action == BoardMediaPlacedAction {
			placed++
		}
	}
	if placed != 1 {
		t.Errorf("%d placing entries for the save, want 1", placed)
	}

	// Saving again places nothing more and writes no placing entry.
	before = len(sink.entries)
	if _, err := (UpdateWhiteboard{Studio: s}).Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{
		"whiteboard_id": empty.ID.String(), "elements": pictures(annasPicture),
	}); err != nil {
		t.Fatal(err)
	}
	for _, entry := range sink.entries[before:] {
		if entry.Action == BoardMediaPlacedAction {
			t.Error("a save of what the board holds wrote a placing entry")
		}
	}
}

// UC-CNV-08 check 8: a file the saver did not upload, an unconfirmed one and one that does not
// exist are not placed and not refused: the save lands and names them in unplaced_media.
func TestASaveAnswersTheFilesItCouldNotPlace(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Media = uploads{}
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: s}.Execute(ctx, actor(bert), CreateWhiteboardCommand{HubID: hub, Title: "Shared"})
	if err != nil {
		t.Fatal(err)
	}
	unknown := shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c2ff")
	saved, err := UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{
		"whiteboard_id": board.ID.String(), "elements": pictures(annasPicture, pending, unknown),
	})
	if err != nil {
		t.Fatalf("a save naming files that are not the saver's was refused: %v", err)
	}
	want := []string{annasPicture.String(), pending.String(), unknown.String()}
	if got, _ := saved["unplaced_media"].([]string); !slices.Equal(got, want) {
		t.Errorf("unplaced %v, want %v", saved["unplaced_media"], want)
	}
	if len(boards.media[board.ID]) != 0 || saved["file_count"] != 0 || len(boards.boards[board.ID].Scene.Elements) != 3 {
		t.Errorf("placed %v, answered %v files, saved %d objects; want nothing placed and the three saved",
			boards.media[board.ID], saved["file_count"], len(boards.boards[board.ID].Scene.Elements))
	}
}

// UC-CNV-08 check 8: the saver's own upload staged for another use - here her avatar - is not
// placed and not refused; the save names it among the files it could not place.
func TestASaveDoesNotPlaceAnUploadStagedForAnotherUse(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Media = uploads{}
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: s}.Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Team"})
	if err != nil {
		t.Fatal(err)
	}
	saved, err := UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{
		"whiteboard_id": board.ID.String(), "elements": pictures(annasPicture, annasAvatar),
	})
	if err != nil {
		t.Fatalf("a save naming the saver's avatar was refused: %v", err)
	}
	if got, _ := saved["unplaced_media"].([]string); !slices.Equal(got, []string{annasAvatar.String()}) {
		t.Errorf("unplaced %v, want the avatar alone", saved["unplaced_media"])
	}
	if got := boards.media[board.ID]; !slices.Equal(got, []shared.ID{annasPicture}) {
		t.Errorf("placed %v, want the picture alone", got)
	}
}

// A save that would place more files than a board holds is refused whole, as attaching is: the
// scene is not stored and nothing is placed. Up to the limit it lands.
func TestASavePastTheFilesLimitIsRefused(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Media = uploads{}
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: s}.Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Moodboard"})
	if err != nil {
		t.Fatal(err)
	}
	if boards.media == nil {
		boards.media = map[shared.ID][]shared.ID{}
	}
	ids := counter{n: 900}
	for range domain.MaxFiles - 1 {
		boards.media[board.ID] = append(boards.media[board.ID], ids.NewID())
	}
	save := UpdateWhiteboard{Studio: s}.Descriptor().Handler
	_, err = save.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "elements": pictures(annasPicture, privatePic)})
	if detail(err) != "whiteboards.media_full" {
		t.Fatalf("a save past the limit answered %v", err)
	}
	if got := boards.media[board.ID]; len(got) != domain.MaxFiles-1 || len(boards.boards[board.ID].Scene.Elements) != 0 {
		t.Fatalf("the refused save placed %d files and stored %d objects", len(got), len(boards.boards[board.ID].Scene.Elements))
	}
	if _, err := save.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "elements": pictures(annasPicture)}); err != nil {
		t.Fatalf("a save up to the limit answered %v", err)
	}
	if got := boards.media[board.ID]; len(got) != domain.MaxFiles {
		t.Errorf("%d files held, want %d", len(got), domain.MaxFiles)
	}
}

func (uploads) Claim(context.Context, shared.ID) error { return nil }

// annasBoardPlan is Anna's office file that a board of the hub holds, which Bert reads.
var annasBoardPlan = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c208")

// heldPlan adds Anna's office file on a board of the hub to the uploads.
type heldPlan struct{ uploads }

func (h heldPlan) Find(ctx context.Context, id shared.ID) (media.Object, error) {
	if id == annasBoardPlan {
		return media.Object{ID: id, Status: media.StatusReady, Usage: media.UsageAttachment, CreatedBy: anna, FileName: "plan.docx"}, nil
	}
	return h.uploads.Find(ctx, id)
}

func (h heldPlan) ReferencingBoards(ctx context.Context, id shared.ID) ([]shared.ID, error) {
	if id == annasBoardPlan {
		return []shared.ID{hub}, nil
	}
	return h.uploads.ReferencingBoards(ctx, id)
}

// holderWriters answers whether the placer may change a place that holds the file, and records
// what it was asked.
type holderWriters struct {
	writes bool
	asked  []shared.ID
}

func (w *holderWriters) WritesAHolder(_ context.Context, _ appshared.ActorContext, id shared.ID) (bool, error) {
	w.asked = append(w.asked, id)
	return w.writes, nil
}

// UC-CNV-08 check 2: an office file somebody else uploaded, placed by a person who may change none
// of the places that hold it, becomes the board's own copy, so their edit reaches no other board
// or page; one they may change a holder of, a picture, and their own upload are placed themselves.
func TestAReadersOfficeFileIsPlacedAsTheBoardsOwnCopy(t *testing.T) {
	for _, writes := range []bool{false, true} {
		s, boards, _ := studio(gate{})
		s.Media, s.Reader = heldPlan{}, reader{gate: gate{reader: true}}
		copies := &copier{office: map[shared.ID]bool{annasBoardPlan: true, annasOffer: true}}
		writers := &holderWriters{writes: writes}
		s.Copier, s.Writers = copies, writers
		ctx := context.Background()
		board, _, err := CreateWhiteboard{Studio: s}.Execute(ctx, actor(bert), CreateWhiteboardCommand{HubID: hub, Title: "Bert's"})
		if err != nil {
			t.Fatal(err)
		}
		place := AttachWhiteboardMedia{Studio: s}.Descriptor().Handler
		out, err := place.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": board.ID.String(), "media_id": annasBoardPlan.String()})
		if err != nil {
			t.Fatalf("writes a holder %v: %v", writes, err)
		}
		held := shared.MustParseID(out["placed_media_id"].(string))
		if (held == annasBoardPlan) != writes || !slices.Equal(boards.media[board.ID], []shared.ID{held}) {
			t.Errorf("writes a holder %v: placed %v, the board holds %v", writes, held, boards.media[board.ID])
		}
		if !slices.Equal(writers.asked, []shared.ID{annasBoardPlan}) {
			t.Errorf("asked about %v", writers.asked)
		}
		for _, same := range []shared.ID{annasPicture} {
			if out, err := place.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": board.ID.String(), "media_id": same.String()}); err != nil || out["placed_media_id"] != same.String() {
				t.Errorf("a picture was placed as %v, %v", out["placed_media_id"], err)
			}
		}
		if out, err := place.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "media_id": annasOffer.String()}); err != nil || out["placed_media_id"] != annasOffer.String() {
			t.Errorf("the uploader's own office file was placed as %v, %v", out["placed_media_id"], err)
		}
		if len(writers.asked) != 1 {
			t.Errorf("asked again about %v", writers.asked)
		}
	}
}

// A copy that is wanted and not made refuses the placing: the file itself on the board would give
// its writers the edit of a file they only read (UC-CNV-08 check 2).
func TestABoardWhoseCopyIsNotMadeHoldsNothing(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Media, s.Reader = heldPlan{}, reader{gate: gate{reader: true}}
	s.Copier, s.Writers = &copier{office: map[shared.ID]bool{}}, &holderWriters{}
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: s}.Execute(ctx, actor(bert), CreateWhiteboardCommand{HubID: hub, Title: "Bert's"})
	if err != nil {
		t.Fatal(err)
	}

	_, err = AttachWhiteboardMedia{Studio: s}.Execute(ctx, actor(bert), board.ID, annasBoardPlan)
	if err == nil || shared.AsError(err).DetailCode != "media.not_ready" || len(boards.media[board.ID]) != 0 {
		t.Fatalf("placed %v, %v; want media.not_ready", boards.media[board.ID], err)
	}
}
