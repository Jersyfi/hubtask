// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"testing"
	"time"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

var (
	tenant  = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c001")
	anna    = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c002")
	bert    = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c003")
	hub     = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c004")
	private = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c005")
	entry   = shared.MustParseID("01936f2a-7c1e-7000-8000-00000000c006")
	start   = time.Date(2026, 10, 29, 9, 0, 0, 0, time.UTC)
)

type passthrough struct{}

func (passthrough) Within(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

func (passthrough) WithinReadOnly(ctx context.Context, _ persistence.Scope, fn func(context.Context) error) error {
	return fn(ctx)
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return start }

type counter struct{ n int }

func (c *counter) NewID() shared.ID {
	c.n++
	return shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-%012x", c.n))
}

type trail struct{ entries []audit.Entry }

func (t *trail) Append(_ context.Context, entry audit.Entry) error {
	t.entries = append(t.entries, entry)
	return nil
}

// gate lets everybody read and draw at the shared hub; at the private hub only Anna, and Bert
// reads the shared hub only when reader is set.
type gate struct{ reader bool }

func (g gate) allows(actor appshared.ActorContext, request access.Request) bool {
	for _, scope := range request.Path {
		if scope.ID == private && actor.AccountID != anna {
			return false
		}
	}
	return !g.reader || actor.AccountID != bert || request.Permission != service.PermissionWriteItems
}

func (g gate) Authorize(_ context.Context, actor appshared.ActorContext, request access.Request) error {
	if !g.allows(actor, request) {
		return shared.ErrNotFound.WithDetail("containers.not_found")
	}
	return nil
}

func (g gate) Permits(_ context.Context, actor appshared.ActorContext, request access.Request) (bool, error) {
	return g.allows(actor, request), nil
}

type hubs struct{ workrepo.Containers }

func (hubs) Find(_ context.Context, id shared.ID) (work.Container, error) {
	if id != hub && id != private {
		return work.Container{}, shared.ErrNotFound.WithDetail("containers.not_found")
	}
	return work.Container{ID: id, Type: work.ContainerHub}, nil
}

type store struct {
	boards   map[shared.ID]domain.Board
	versions map[shared.ID][]domain.Version
	pointing []repository.Pointing
	media    map[shared.ID][]shared.ID
	comments []domain.Comment
}

func (s *store) Insert(_ context.Context, board domain.Board) error {
	s.boards[board.ID] = board
	return nil
}

func (s *store) Find(_ context.Context, id shared.ID) (domain.Board, error) {
	board, ok := s.boards[id]
	if !ok {
		return domain.Board{}, shared.ErrNotFound.WithDetail("whiteboards.not_found")
	}
	return board, nil
}

func (s *store) FindForUpdate(ctx context.Context, id shared.ID) (domain.Board, error) {
	return s.Find(ctx, id)
}

func (s *store) Update(_ context.Context, board domain.Board, expected int) error {
	if s.boards[board.ID].Version != expected {
		return shared.ErrVersionConflict
	}
	board.Version = expected + 1
	s.boards[board.ID] = board
	return nil
}

func (s *store) MoveToHub(ctx context.Context, board domain.Board, expected int) error {
	return s.Update(ctx, board, expected)
}

func (s *store) List(_ context.Context, hubID shared.ID, trashed bool, _ shared.ID, _ int) ([]repository.Summary, error) {
	var out []repository.Summary
	for _, board := range s.boards {
		if board.HubID == hubID && board.IsTrashed() == trashed {
			out = append(out, repository.Summary{Board: board, Elements: len(board.Scene.Elements)})
		}
	}
	return out, nil
}

func (s *store) Tree(_ context.Context, hubID shared.ID, _ int) ([]repository.Summary, error) {
	var out []repository.Summary
	for _, board := range s.boards {
		if board.HubID == hubID && !board.IsTrashed() {
			out = append(out, repository.Summary{Board: board, Elements: len(board.Scene.Elements)})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].Board, out[j].Board
		if a.ParentPageID != b.ParentPageID {
			return a.ParentPageID < b.ParentPageID
		}
		return a.OrderKey < b.OrderKey
	})
	return out, nil
}

func (s *store) Count(ctx context.Context, hubID shared.ID) (int, error) {
	list, err := s.List(ctx, hubID, false, "", 0)
	return len(list), err
}

func (s *store) Referencing(context.Context, string, shared.ID, int) ([]repository.Pointing, error) {
	return s.pointing, nil
}

func (s *store) Summaries(context.Context, []shared.ID) ([]repository.Summary, error) {
	return nil, nil
}

func (s *store) LastVersion(_ context.Context, id shared.ID) (domain.Version, bool, error) {
	list := s.versions[id]
	if len(list) == 0 {
		return domain.Version{}, false, nil
	}
	return list[len(list)-1], true, nil
}

func (s *store) InsertVersion(_ context.Context, version domain.Version) error {
	s.versions[version.BoardID] = append(s.versions[version.BoardID], version)
	return nil
}

func (s *store) FoldVersion(_ context.Context, version domain.Version) error {
	list := s.versions[version.BoardID]
	list[len(list)-1] = version
	return nil
}

func (s *store) NameVersion(_ context.Context, id shared.ID, seq int, mark repository.VersionMark) (string, error) {
	for i := range s.versions[id] {
		if s.versions[id][i].Seq == seq {
			if mark.Name != nil {
				s.versions[id][i].Name = *mark.Name
			}
			if mark.BeforeRestoreOf > 0 {
				s.versions[id][i].BeforeRestoreOf = mark.BeforeRestoreOf
			}
			return s.versions[id][i].Name, nil
		}
	}
	return "", shared.ErrNotFound.WithDetail("whiteboards.version_not_found")
}

func (s *store) Versions(_ context.Context, id shared.ID, _, _ int) ([]repository.VersionRow, error) {
	var out []repository.VersionRow
	list := s.versions[id]
	for i := len(list) - 1; i >= 0; i-- {
		v := list[i]
		out = append(out, repository.VersionRow{Seq: v.Seq, Title: v.Title, AuthorID: v.AuthorID, Name: v.Name, BeforeRestoreOf: v.BeforeRestoreOf, CreatedAt: v.CreatedAt, Elements: len(v.Scene.Elements)})
	}
	return out, nil
}

func (s *store) Version(_ context.Context, id shared.ID, seq int) (domain.Version, error) {
	for _, v := range s.versions[id] {
		if v.Seq == seq {
			return v, nil
		}
	}
	return domain.Version{}, shared.ErrNotFound.WithDetail("whiteboards.version_not_found")
}

func studio(g gate) (Studio, *store, *trail) {
	boards, sink := &store{boards: map[shared.ID]domain.Board{}, versions: map[shared.ID][]domain.Version{}}, &trail{}
	return Studio{
		Boards: boards, Containers: hubs{}, Authorizer: g, Audit: sink, UnitOfWork: passthrough{},
		Clock: fixedClock{}, IDs: &counter{},
	}, boards, sink
}

func actor(id shared.ID) appshared.ActorContext {
	return appshared.ActorContext{TenantID: tenant, AccountID: id, Kind: appshared.ActorUser, Scopes: []string{boardsRead, boardsWrite}}
}

func detail(err error) string {
	var e *shared.Error
	if errors.As(err, &e) {
		return e.DetailCode
	}
	return ""
}

// The scene as a door sends it: decoded JSON, numbers as float64.
func sent() []any {
	return []any{
		map[string]any{"id": "s1", "kind": "STICKY", "x": 10.0, "y": 20.0, "width": 160.0, "height": 160.0,
			"text": "Book the train", "color_token": "amber"},
		map[string]any{"id": "b1", "kind": "SHAPE", "shape": "DIAMOND", "x": 300.0, "width": 120.0, "height": 120.0},
		map[string]any{"id": "l1", "kind": "CONNECTOR", "from": "s1", "to": "b1", "route": "ELBOW"},
		map[string]any{"id": "f1", "kind": "FRAME", "x": 0.0, "y": 0.0, "width": 1000.0, "height": 600.0, "text": "Ideas"},
		map[string]any{"id": "c1", "kind": "CARD", "x": 2000.0, "width": 240.0, "height": 120.0,
			"target": map[string]any{"kind": "ENTRY", "id": entry.String()}},
	}
}

// UC-CNV-01 check 1: a member makes a board in a hub and draws sticky notes, shapes, a connector
// attached to both ends and a frame on it; reading it back answers them as drawn, in order.
func TestABoardIsDrawnAndReadBack(t *testing.T) {
	s, _, sink := studio(gate{})
	create := CreateWhiteboard{Studio: s}.Descriptor().Handler
	out, err := create.Invoke(context.Background(), actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor().Handler
	if _, err := update.Invoke(context.Background(), actor(bert), usecase.Input{"whiteboard_id": id, "elements": sent()}); err != nil {
		t.Fatal(err)
	}
	read, err := ReadWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id})
	if err != nil {
		t.Fatal(err)
	}
	elements := read["elements"].([]usecase.Output)
	if len(elements) != 5 || elements[0]["color_token"] != "amber" || elements[1]["shape"] != "DIAMOND" ||
		elements[2]["from"] != "s1" || elements[2]["route"] != "ELBOW" || elements[2]["end"] != "ARROW" ||
		elements[4]["target"].(usecase.Output)["id"] != entry.String() {
		t.Fatalf("read back %+v", elements)
	}
	if read["writable"] != true || read["version"] != 2 {
		t.Fatalf("writable %v, version %v", read["writable"], read["version"])
	}
	if len(sink.entries) != 2 || sink.entries[1].Action != BoardChangedAction {
		t.Fatalf("trail %+v", sink.entries)
	}
	if title, ok := sink.entries[0].Changes[domain.FieldTitle].(map[string]any); !ok || title["to"] != nil {
		t.Fatalf("the title reached the trail as open text (rule 10): %+v", sink.entries[0].Changes)
	}
}

// UC-CNV-01 check 3: a reader of the hub who may not write it sees the board and may not draw on
// it; a member of another hub does not find a private hub's board.
func TestABoardKeepsItsHubsMemberships(t *testing.T) {
	s, _, _ := studio(gate{reader: true})
	board, _, err := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	_, writable, _, err := ReadWhiteboard{Studio: s}.Execute(context.Background(), actor(bert), board.ID)
	if err != nil || writable {
		t.Fatalf("a reader: writable %v, err %v", writable, err)
	}
	title := "Mine"
	if _, _, err := (UpdateWhiteboard{Studio: s}).Execute(context.Background(), actor(bert), UpdateWhiteboardCommand{ID: board.ID, Change: domain.Change{Title: &title}}); err == nil {
		t.Fatal("a reader drew on the board")
	}
	secret, _, err := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: private, Title: "Secret"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := (ReadWhiteboard{Studio: s}).Execute(context.Background(), actor(bert), secret.ID); err == nil {
		t.Fatal("a private hub's board was read by another person")
	}
	place, err := (Locator{Studio: s}).Locate(context.Background(), actor(anna), secret.ID)
	if err != nil {
		t.Fatalf("the live document is not located: %v", err)
	}
	// Application §6: the realtime door asks Whiteboards at the board's hub.
	if place.Product != module.Whiteboard || place.HubID != private {
		t.Fatalf("the live document sits at %q of %v, want Whiteboards at the board's hub", place.Product, place.HubID)
	}
}

// A scene that is not well-formed is refused whole, by its code, and nothing is written.
func TestAMalformedSceneIsRefused(t *testing.T) {
	s, boards, _ := studio(gate{})
	board, _, _ := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Plan"})
	for _, tc := range []struct {
		name     string
		elements any
		want     string
	}{
		{"not a list", "x", "whiteboards.elements_malformed"},
		{"a position that is no number", []any{map[string]any{"id": "a", "kind": "TEXT", "x": "left"}}, "whiteboards.elements_malformed"},
		{"a colour value", []any{map[string]any{"id": "a", "kind": "STICKY", "color_token": "#ffcc00"}}, "whiteboards.element_colour_unknown"},
		{"a card of nothing", []any{map[string]any{"id": "a", "kind": "CARD", "target": map[string]any{"kind": "ENTRY", "id": "x"}}}, "whiteboards.card_target_malformed"},
	} {
		_, err := UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna),
			usecase.Input{"whiteboard_id": board.ID.String(), "elements": tc.elements})
		if detail(err) != tc.want {
			t.Errorf("%s: %v, want %s", tc.name, err, tc.want)
		}
	}
	if boards.boards[board.ID].Version != 1 {
		t.Fatal("a refused scene was written")
	}
}

// UC-CNV-03 checks 1 and 2: a board, or one frame of it, is exported as the native document and
// read back into a new board with the same objects.
func TestABoardIsExportedAndReadBack(t *testing.T) {
	s, _, sink := studio(gate{})
	scene, err := s.sceneOf(usecase.Input{"elements": sent()})
	if err != nil {
		t.Fatal(err)
	}
	board, _, err := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Retro", Scene: scene})
	if err != nil {
		t.Fatal(err)
	}
	export := ExportWhiteboard{Studio: s}.Descriptor().Handler
	whole, err := export.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": board.ID.String()})
	if err != nil || whole["format"] != ExportFormat || whole["version"] != ExportVersion {
		t.Fatalf("export %+v, %v", whole, err)
	}
	// UC-CNV-03 check 3: every export is in the trail, the whole board's and a frame's.
	if sink.entries[len(sink.entries)-1].Action != BoardExportedAction {
		t.Fatal("the export is not in the trail")
	}
	before := len(sink.entries)
	framed, err := export.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "frame": "f1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(sink.entries) != before+1 || sink.entries[len(sink.entries)-1].Action != BoardExportedAction {
		t.Fatal("the frame's export is not in the trail")
	}
	if n := len(framed["elements"].([]usecase.Output)); n != 4 {
		t.Fatalf("the frame exported %d objects, want the frame, the sticky note, the shape and their connector", n)
	}
	if _, err := export.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "frame": "s1"}); detail(err) != "whiteboards.frame_not_found" {
		t.Fatalf("a sticky note exported as a frame: %v", err)
	}
	// Read back: the exported elements, as JSON carries them, make a new board of the same objects.
	elements := []any{}
	for _, element := range whole["elements"].([]usecase.Output) {
		copied := map[string]any{}
		for key, value := range element {
			if target, ok := value.(usecase.Output); ok {
				value = map[string]any(target)
			}
			copied[key] = value
		}
		elements = append(elements, copied)
	}
	again, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna),
		usecase.Input{"hub_id": hub.String(), "title": whole["title"], "elements": elements})
	if err != nil {
		t.Fatal(err)
	}
	copyBoard, _ := s.Boards.Find(context.Background(), shared.ID(again["id"].(string)))
	if !copyBoard.Scene.Equal(board.Scene) {
		t.Fatalf("read back %+v, want %+v", copyBoard.Scene, board.Scene)
	}
	if refs := copyBoard.References(); len(refs) != 1 || refs[0].Reference.Kind != reference.KindEntry {
		t.Fatalf("the copy's card points at %+v", refs)
	}
}

// A trashed board is not found and not listed; restored, it is back with its objects.
// UC-CNV-01 check 6.
func TestABoardGoesToTheTrashAndComesBack(t *testing.T) {
	s, _, _ := studio(gate{})
	scene, _ := s.sceneOf(usecase.Input{"elements": sent()})
	board, _, _ := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Retro", Scene: scene})
	if _, err := (TrashWhiteboard{Studio: s}).Execute(context.Background(), actor(anna), board.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := (ReadWhiteboard{Studio: s}).Execute(context.Background(), actor(anna), board.ID); detail(err) != "whiteboards.not_found" {
		t.Fatalf("a trashed board was read: %v", err)
	}
	if list, _, _ := (ListWhiteboards{Studio: s}).Execute(context.Background(), actor(anna), hub, false, "", 0, false); len(list) != 0 {
		t.Fatal("a trashed board is listed")
	}
	if trashed, _, _ := (ListWhiteboards{Studio: s}).Execute(context.Background(), actor(anna), hub, true, "", 0, false); len(trashed) != 1 || trashed[0]["element_count"] != 5 {
		t.Fatalf("the trash: %+v", trashed)
	}
	restored, err := RestoreWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), board.ID)
	if err != nil || restored.IsTrashed() || len(restored.Scene.Elements) != 5 {
		t.Fatalf("restored %+v, %v", restored, err)
	}
}

// A board comes back from the trash only into a hub with room for it: otherwise the hub would hold
// more boards than its list shows, and one of them would be out of sight.
func TestABoardComesBackOnlyIntoAHubWithRoom(t *testing.T) {
	s, boards, _ := studio(gate{})
	ctx := context.Background()
	board, _, _ := CreateWhiteboard{Studio: s}.Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Retro"})
	if _, err := (TrashWhiteboard{Studio: s}).Execute(ctx, actor(anna), board.ID); err != nil {
		t.Fatal(err)
	}
	ids := counter{n: 5000}
	for range domain.MaxBoardsPerHub {
		id := ids.NewID()
		boards.boards[id] = domain.Board{ID: id, HubID: hub, Title: "Full", Version: 1}
	}
	if _, err := (RestoreWhiteboard{Studio: s}).Execute(ctx, actor(anna), board.ID); detail(err) != "whiteboards.hub_full" {
		t.Fatalf("a board came back into a full hub: %v", err)
	}
	if !boards.boards[board.ID].IsTrashed() {
		t.Fatal("the refused board left the trash")
	}
}

// UC-CNV-01 check 8: a freehand stroke, a web link and a group are read back as drawn.
func TestAStrokeALinkAndAGroupAreReadBack(t *testing.T) {
	s, _, _ := studio(gate{})
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{
		"hub_id": hub.String(), "title": "Sketch", "elements": []any{
			map[string]any{"id": "p1", "kind": "STROKE", "pen": "HIGHLIGHTER", "width": 40.0, "height": 20.0,
				"points": []any{0.0, 0.0, 20.0, 10.0, 40.0, 20.0}, "group": "g1"},
			map[string]any{"id": "w1", "kind": "LINK", "url": "https://example.org/plan", "width": 240.0, "height": 80.0, "group": "g1"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	read, err := ReadWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": out["id"]})
	if err != nil {
		t.Fatal(err)
	}
	elements := read["elements"].([]usecase.Output)
	points, _ := elements[0]["points"].([]float64)
	if elements[0]["pen"] != "HIGHLIGHTER" || len(points) != 6 || points[5] != 20 || elements[0]["group"] != "g1" ||
		elements[1]["url"] != "https://example.org/plan" || elements[1]["group"] != "g1" {
		t.Fatalf("read back %+v", elements)
	}
	_, err = UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{
		"whiteboard_id": out["id"], "elements": []any{map[string]any{"id": "p1", "kind": "STROKE", "points": []any{1.0}}},
	})
	if detail(err) != "whiteboards.elements_malformed" {
		t.Fatalf("an odd list of numbers: %v", err)
	}
}

type movingClock struct{ at *time.Time }

func (c movingClock) Now() time.Time { return *c.at }

// UC-CNV-06 checks 1 and 2: the saves of one drawing session are one version, a rest starts the
// next; a version is read back with its objects and named, and a reader may not name one.
func TestABoardKeepsItsHistory(t *testing.T) {
	s, boards, _ := studio(gate{})
	at := start
	s.Clock = movingClock{at: &at}
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor().Handler
	save := func(who shared.ID, elements []any) {
		t.Helper()
		if _, err := update.Invoke(context.Background(), actor(who), usecase.Input{"whiteboard_id": id, "elements": elements}); err != nil {
			t.Fatal(err)
		}
	}
	save(anna, sent()[:1])
	at = at.Add(2 * time.Minute)
	save(bert, sent()[:2])
	at = at.Add(domain.SessionGap)
	save(anna, sent())
	list, err := ListWhiteboardVersions{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id})
	if err != nil {
		t.Fatal(err)
	}
	rows := list["data"].([]usecase.Output)
	if len(rows) != 2 || rows[0]["seq"] != 2 || rows[0]["element_count"] != 5 || rows[1]["element_count"] != 2 || rows[1]["author_id"] != bert.String() {
		t.Fatalf("history %+v", rows)
	}
	read, err := ReadWhiteboardVersion{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id, "seq": 1})
	if err != nil || len(read["elements"].([]usecase.Output)) != 2 {
		t.Fatalf("version 1: %+v, %v", read, err)
	}
	named, err := NameWhiteboardVersion{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id, "seq": 2, "name": " Before the workshop "})
	if err != nil || named["name"] != "Before the workshop" {
		t.Fatalf("named %+v, %v", named, err)
	}
	at = at.Add(time.Minute)
	save(anna, sent()[:3])
	if got := len(boards.versions[shared.MustParseID(id)]); got != 3 {
		t.Fatalf("a save after a named version folded into it: %d versions", got)
	}
	// An empty name takes the name away, as the contract says; the input's check lets it through.
	naming := NameWhiteboardVersion{Studio: s}.Descriptor()
	cleared := usecase.Input{"whiteboard_id": id, "seq": 2, "name": ""}
	if err := naming.ValidateInput(cleared); err != nil {
		t.Fatalf("an empty name was refused: %v", err)
	}
	unnamed, err := naming.Handler.Invoke(context.Background(), actor(anna), cleared)
	if err != nil || unnamed["name"] != nil || boards.versions[shared.MustParseID(id)][1].Name != "" {
		t.Fatalf("unnamed %+v, %v, %+v", unnamed, err, boards.versions[shared.MustParseID(id)])
	}
	readOnly := s
	readOnly.Authorizer = gate{reader: true}
	if _, err := (NameWhiteboardVersion{Studio: readOnly}).Descriptor().Handler.Invoke(context.Background(), actor(bert), usecase.Input{"whiteboard_id": id, "seq": 1, "name": "x"}); err == nil {
		t.Fatal("a reader named a version")
	}
}

// UC-CNV-06 check 3: the version kept before a restore is marked with the version brought back;
// the mark leaves its name alone, is read in the history, and must name a version of the board.
func TestTheVersionKeptBeforeARestoreIsMarked(t *testing.T) {
	s, boards, _ := studio(gate{})
	at := start
	s.Clock = movingClock{at: &at}
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor().Handler
	for _, elements := range [][]any{sent()[:1], sent()[:2]} {
		if _, err := update.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id, "elements": elements}); err != nil {
			t.Fatal(err)
		}
		at = at.Add(domain.SessionGap)
	}
	naming := NameWhiteboardVersion{Studio: s}.Descriptor()
	if _, err := naming.Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id, "seq": 1, "name": "Kickoff"}); err != nil {
		t.Fatal(err)
	}
	marking := usecase.Input{"whiteboard_id": id, "seq": 1, "before_restore_of": 2}
	if err := naming.ValidateInput(marking); err != nil {
		t.Fatalf("the mark was refused as input: %v", err)
	}
	marked, err := naming.Handler.Invoke(context.Background(), actor(anna), marking)
	kept := boards.versions[shared.MustParseID(id)][0]
	if err != nil || kept.BeforeRestoreOf != 2 || kept.Name != "Kickoff" || marked["name"] != "Kickoff" {
		t.Fatalf("marked %+v, %v; version %+v", marked, err, kept)
	}
	list, err := ListWhiteboardVersions{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id})
	rows, _ := list["data"].([]usecase.Output)
	if err != nil || len(rows) != 2 || rows[1]["before_restore_of"] != 2 || rows[0]["before_restore_of"] != nil {
		t.Fatalf("history %+v, %v", rows, err)
	}
	_, err = naming.Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id, "seq": 1, "before_restore_of": 9})
	if detail(err) != "whiteboards.version_not_found" {
		t.Fatalf("a mark naming no version of the board: %v", err)
	}
}

// A body that names neither the name nor the mark takes the name away, as it did before the mark
// existed (a released client sends `{}` for that), and a null name takes it away as merge-patch
// says, with or without the mark.
func TestABodyWithoutANameStillTakesTheNameAway(t *testing.T) {
	s, boards, _ := studio(gate{})
	at := start
	s.Clock = movingClock{at: &at}
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(context.Background(), actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor().Handler
	for _, elements := range [][]any{sent()[:1], sent()[:2]} {
		if _, err := update.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id, "elements": elements}); err != nil {
			t.Fatal(err)
		}
		at = at.Add(domain.SessionGap)
	}
	naming := NameWhiteboardVersion{Studio: s}.Descriptor()
	for _, tc := range []struct {
		body     usecase.Input
		wantMark int
	}{
		{usecase.Input{}, 0},
		{usecase.Input{"name": nil}, 0},
		{usecase.Input{"name": nil, "before_restore_of": 2}, 2},
	} {
		if _, err := naming.Handler.Invoke(context.Background(), actor(anna), usecase.Input{"whiteboard_id": id, "seq": 1, "name": "Kickoff"}); err != nil {
			t.Fatal(err)
		}
		in := usecase.Input{"whiteboard_id": id, "seq": 1}
		for key, value := range tc.body {
			in[key] = value
		}
		if err := naming.ValidateInput(in); err != nil {
			t.Fatalf("%v was refused as input: %v", tc.body, err)
		}
		answered, err := naming.Handler.Invoke(context.Background(), actor(anna), in)
		kept := boards.versions[shared.MustParseID(id)][0]
		if err != nil || kept.Name != "" || answered["name"] != nil || kept.BeforeRestoreOf != tc.wantMark {
			t.Fatalf("%v: answered %+v, %v; version %+v", tc.body, answered, err, kept)
		}
	}
}

func (s *store) AttachMedia(_ context.Context, boardID, mediaID shared.ID) error {
	if s.media == nil {
		s.media = map[shared.ID][]shared.ID{}
	}
	if !slices.Contains(s.media[boardID], mediaID) {
		s.media[boardID] = append(s.media[boardID], mediaID)
	}
	return nil
}

func (s *store) HoldsMedia(_ context.Context, boardID, mediaID shared.ID) (bool, error) {
	return slices.Contains(s.media[boardID], mediaID), nil
}

func (s *store) PlacedMedia(_ context.Context, boardID shared.ID) ([]shared.ID, error) {
	return slices.Clone(s.media[boardID]), nil
}

func (s *store) CountMedia(_ context.Context, boardID shared.ID) (int, error) {
	return len(s.media[boardID]), nil
}

func (s *store) Files(_ context.Context, boardID shared.ID) ([]repository.BoardFile, error) {
	out := make([]repository.BoardFile, 0, len(s.media[boardID]))
	for _, id := range s.media[boardID] {
		out = append(out, repository.BoardFile{MediaID: id, Name: "file-" + id.String(), ContentType: "image/png", ByteSize: 10})
	}
	return out, nil
}

// A trash holding more than a page answers the next page's cursor, and none on the last.
func TestATrashBeyondAPageNamesTheNextPage(t *testing.T) {
	s, boards, _ := studio(gate{})
	for i := 0; i < 3; i++ {
		at := time.Date(2026, 11, 5, 9, i, 0, 0, time.UTC)
		id := shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-%012x", 0xb00+i))
		boards.boards[id] = domain.Board{ID: id, HubID: hub, Title: "Old", DeletedAt: &at, Version: 1}
	}
	listed, next, err := (ListWhiteboards{Studio: s}).Execute(context.Background(), actor(anna), hub, true, "", 2, false)
	if err != nil || len(listed) != 2 || next.IsZero() || next.String() != listed[1].String("id") {
		t.Fatalf("a page of two: %d boards, next %v, %v", len(listed), next, err)
	}
	if _, next, err := (ListWhiteboards{Studio: s}).Execute(context.Background(), actor(anna), hub, true, "", 5, false); err != nil || !next.IsZero() {
		t.Fatalf("the last page names a next one: %v, %v", next, err)
	}
}

// sizer measures every object as so many bytes, and the array's brackets.
type sizer struct{ each int }

func (s sizer) Bytes(scene domain.Scene) (int, error) { return 2 + s.each*len(scene.Elements), nil }

// UC-CNV-01 check 24: a save whose objects are over 4 MiB as stored is refused with
// whiteboards.scene_too_large, both sizes named, and nothing is written; a make is refused alike.
func TestASceneOverFourMebibytesIsRefused(t *testing.T) {
	s, boards, sink := studio(gate{})
	each := domain.MaxSceneBytes/len(sent()) + 1
	s.Sizer = sizer{each: each}
	registry, err := usecase.NewRegistry(nil, CreateWhiteboard{Studio: s}.Descriptor(), UpdateWhiteboard{Studio: s}.Descriptor())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	_, err = registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Big", "elements": sent()})
	if detail(err) != "whiteboards.scene_too_large" {
		t.Fatalf("making a board over the limit answered %v", err)
	}
	out, err := registry.Invoke(ctx, CreateWhiteboardName, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Big"})
	if err != nil {
		t.Fatal(err)
	}
	entries := len(sink.entries)
	_, err = registry.Invoke(ctx, UpdateWhiteboardName, actor(anna), usecase.Input{"whiteboard_id": out["id"], "elements": sent()})
	coded := shared.AsError(err)
	if detail(err) != "whiteboards.scene_too_large" || coded.Params["maximum"] != "4194304" ||
		coded.Params["size"] != fmt.Sprint(2+each*len(sent())) {
		t.Fatalf("a save over the limit answered %v", err)
	}
	if board := boards.boards[shared.ID(out["id"].(string))]; len(board.Scene.Elements) != 0 || board.Version != 1 || len(sink.entries) != entries {
		t.Errorf("a refused save wrote: %d objects, version %d, %d audit entries more", len(board.Scene.Elements), board.Version, len(sink.entries)-entries)
	}
}

// UC-CNV-01 check 24: making, reading and saving a board answer how full it is - its objects'
// stored size and the files placed on it - and a rename measures the scene that stands.
func TestEveryAnswerWithTheSceneSaysHowFullTheBoardIs(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Sizer = sizer{each: 100}
	ctx := context.Background()
	made, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Plan", "elements": sent()})
	if err != nil {
		t.Fatal(err)
	}
	if made["scene_bytes"] != 502 || made["file_count"] != 0 {
		t.Errorf("making answered %v bytes and %v files, want 502 and 0", made["scene_bytes"], made["file_count"])
	}
	id := shared.ID(made["id"].(string))
	if err := boards.AttachMedia(ctx, id, annasPicture); err != nil {
		t.Fatal(err)
	}
	read, err := ReadWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id.String()})
	if err != nil || read["scene_bytes"] != 502 || read["file_count"] != 1 {
		t.Errorf("reading answered %v bytes and %v files, %v; want 502 and 1", read["scene_bytes"], read["file_count"], err)
	}
	saved, err := UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id.String(), "elements": sent()[:2]})
	if err != nil || saved["scene_bytes"] != 202 || saved["file_count"] != 1 {
		t.Errorf("saving answered %v bytes and %v files, %v; want 202 and 1", saved["scene_bytes"], saved["file_count"], err)
	}
	renamed, err := UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id.String(), "title": "Plan B"})
	if err != nil || renamed["scene_bytes"] != 202 {
		t.Errorf("renaming answered %v bytes, %v; want the standing scene's 202", renamed["scene_bytes"], err)
	}
}

// UC-WRK-50 check 18: a board is exported within the reader's rights - one who may not read its hub
// gets it as not found, and nothing is recorded as an export.
func TestABoardIsNotExportedToAReaderWithoutRead(t *testing.T) {
	s, _, sink := studio(gate{})
	board, _, err := CreateWhiteboard{Studio: s}.Execute(context.Background(), actor(anna), CreateWhiteboardCommand{HubID: private, Title: "Mine"})
	if err != nil {
		t.Fatal(err)
	}
	before := len(sink.entries)
	export := ExportWhiteboard{Studio: s}.Descriptor().Handler
	if _, err := export.Invoke(context.Background(), actor(bert), usecase.Input{"whiteboard_id": board.ID.String()}); !errors.Is(err, shared.ErrNotFound) {
		t.Errorf("a reader without READ exported the board: %v", err)
	}
	for _, entry := range sink.entries[before:] {
		if entry.Action == BoardExportedAction {
			t.Error("a refused export was recorded as an export")
		}
	}
}

// UC-CNV-01 check 32: whoever may write the board sets its background through the descriptor's
// input, every door's, and reads it back; the change log carries it; a reader of the hub is refused
// as a reader's rename is, and the board stays as it was.
func TestUpdateWhiteboardSetsTheBackground(t *testing.T) {
	s, boards, _ := studio(gate{reader: true})
	log := &changeLog{}
	s.Changes, s.HLC = log, &hlcs{}
	ctx := context.Background()
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	if out["background"] != "DOTS" {
		t.Fatalf("a new board's background %v, want DOTS", out["background"])
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor()
	set, err := update.Handler.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id, "background": "LINES"})
	if err != nil {
		t.Fatal(err)
	}
	read, err := ReadWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id})
	if err != nil {
		t.Fatal(err)
	}
	if set["background"] != "LINES" || read["background"] != "LINES" {
		t.Fatalf("answered %v, read back %v, want LINES", set["background"], read["background"])
	}
	last := log.changes[len(log.changes)-1]
	if last.Op != changelog.Upsert || last.Payload["background"] != "LINES" {
		t.Fatalf("the change log recorded %+v", last)
	}
	if _, err := update.Handler.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id, "background": "GRID"}); detail(err) != "whiteboards.background_invalid" {
		t.Fatalf("GRID: %v", err)
	}
	if _, err := update.Handler.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id, "background": "NONE"}); !errors.Is(err, shared.ErrNotFound) || detail(err) != "containers.not_found" {
		// The gate's refusal, as the fake gate answers every refused write.
		t.Fatalf("a reader's background: %v, want the gate's refusal", err)
	}
	if got := boards.boards[shared.MustParseID(id)].Background; got != domain.BackgroundLines {
		t.Fatalf("after a reader's refusal the board's background is %q", got)
	}
}

// A change of the background alone adds no version and folds none: a version holds the title and
// the objects. A change of the title and the background makes one as today.
func TestABackgroundChangeMakesNoVersion(t *testing.T) {
	s, boards, _ := studio(gate{})
	at := start
	s.Clock = movingClock{at: &at}
	ctx := context.Background()
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor().Handler
	if _, err := update.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id, "elements": sent()[:1]}); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(boards.versions[shared.MustParseID(id)])
	// Past a session's gap a change that makes a version adds one; within it, it folds.
	at = at.Add(domain.SessionGap)
	if _, err := update.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id, "background": "NONE"}); err != nil {
		t.Fatal(err)
	}
	after := boards.versions[shared.MustParseID(id)]
	if len(after) != len(before) || after[len(after)-1].AuthorID != before[len(before)-1].AuthorID {
		t.Fatalf("a background change touched the history: %d versions by %v, before %d by %v",
			len(after), after[len(after)-1].AuthorID, len(before), before[len(before)-1].AuthorID)
	}
	if _, err := update.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id, "title": "Retro 2", "background": "LINES"}); err != nil {
		t.Fatal(err)
	}
	if got := len(boards.versions[shared.MustParseID(id)]); got != len(before)+1 {
		t.Fatalf("a rename with a background made %d versions, want %d", got, len(before)+1)
	}
}

// UC-CNV-01 check 36: whoever may write the board sets its colour through the descriptor's input,
// every door's, and reads it back; the change log carries it; a reader of the hub is refused by the
// write gate, and the board stays as it was.
func TestUpdateWhiteboardSetsTheBackgroundColor(t *testing.T) {
	s, boards, _ := studio(gate{reader: true})
	log := &changeLog{}
	s.Changes, s.HLC = log, &hlcs{}
	ctx := context.Background()
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	if out["background_color"] != "DEFAULT" {
		t.Fatalf("a new board's colour %v, want DEFAULT", out["background_color"])
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor()
	set, err := update.Handler.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id, "background_color": "AMBER"})
	if err != nil {
		t.Fatal(err)
	}
	read, err := ReadWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id})
	if err != nil {
		t.Fatal(err)
	}
	if set["background_color"] != "AMBER" || read["background_color"] != "AMBER" {
		t.Fatalf("answered %v, read back %v, want AMBER", set["background_color"], read["background_color"])
	}
	last := log.changes[len(log.changes)-1]
	if last.Op != changelog.Upsert || last.Payload["background_color"] != "AMBER" {
		t.Fatalf("the change log recorded %+v", last)
	}
	if _, err := update.Handler.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id, "background_color": "PAPER"}); detail(err) != "whiteboards.background_color_invalid" {
		t.Fatalf("PAPER: %v", err)
	}
	if _, err := update.Handler.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id, "background_color": "VIOLET"}); !errors.Is(err, shared.ErrNotFound) || detail(err) != "containers.not_found" {
		t.Fatalf("a reader's colour: %v, want the gate's refusal", err)
	}
	if got := boards.boards[shared.MustParseID(id)].BackgroundColor; got != domain.BackgroundColorAmber {
		t.Fatalf("after a reader's refusal the board's colour is %q", got)
	}
}

// A change of the colour alone, or of the colour and the background, adds no version and folds
// none; a change of the title and the colour makes one as today.
func TestABackgroundColorChangeMakesNoVersion(t *testing.T) {
	s, boards, _ := studio(gate{})
	at := start
	s.Clock = movingClock{at: &at}
	ctx := context.Background()
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	update := UpdateWhiteboard{Studio: s}.Descriptor().Handler
	if _, err := update.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": id, "elements": sent()[:1]}); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(boards.versions[shared.MustParseID(id)])
	at = at.Add(domain.SessionGap)
	for _, in := range []usecase.Input{
		{"whiteboard_id": id, "background_color": "BLUE"},
		{"whiteboard_id": id, "background_color": "GREEN", "background": "LINES"},
	} {
		if _, err := update.Invoke(ctx, actor(bert), in); err != nil {
			t.Fatal(err)
		}
		after := boards.versions[shared.MustParseID(id)]
		if len(after) != len(before) || after[len(after)-1].AuthorID != before[len(before)-1].AuthorID {
			t.Fatalf("%v touched the history: %d versions by %v, before %d by %v",
				in, len(after), after[len(after)-1].AuthorID, len(before), before[len(before)-1].AuthorID)
		}
	}
	if _, err := update.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_id": id, "title": "Retro 2", "background_color": "VIOLET"}); err != nil {
		t.Fatal(err)
	}
	if got := len(boards.versions[shared.MustParseID(id)]); got != len(before)+1 {
		t.Fatalf("a rename with a colour made %d versions, want %d", got, len(before)+1)
	}
}

// liveBoard is a board's live document as it stands.
type liveBoard struct{ head realtime.Head }

func (l *liveBoard) Generation(context.Context, realtime.Ref) (realtime.Head, error) {
	return l.head, nil
}

// The objects are saved under the generation the drawing holds: a save of one that has ended, or of
// none from a client that would name one, writes nothing. A script's objects, a title and a
// background are held to nothing.
func TestASceneSaveIsHeldToItsGeneration(t *testing.T) {
	s, boards, _ := studio(gate{})
	s.Live = &liveBoard{head: realtime.Head{Exists: true, Generation: 7, Seq: 9, BaseSeq: 8, Cause: realtime.CauseImport}}
	ctx := context.Background()
	out, err := CreateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{"hub_id": hub.String(), "title": "Retro"})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	for _, step := range []struct {
		name    string
		in      usecase.Input
		refused bool
		objects int
	}{
		{"the generation before", usecase.Input{"elements": sent(), "live_generation": 6, "client_build": "b1"}, true, 0},
		{"no generation from a first-party client", usecase.Input{"elements": sent(), "client_build": "b1"}, true, 0},
		{"a title from a first-party client", usecase.Input{"title": "Review", "client_build": "b1"}, false, 0},
		{"a background from a first-party client", usecase.Input{"background": "LINES", "client_build": "b1"}, false, 0},
		{"its own generation", usecase.Input{"elements": sent(), "live_generation": 7, "client_build": "b1"}, false, len(sent())},
		{"a script", usecase.Input{"elements": sent()[:2], "client_build": ""}, false, 2},
	} {
		step.in["whiteboard_id"] = id
		_, err := UpdateWhiteboard{Studio: s}.Descriptor().Handler.Invoke(ctx, actor(anna), step.in)
		if step.refused != (detail(err) == "realtime.generation_moved") || (!step.refused && err != nil) {
			t.Errorf("%s: %v", step.name, err)
		}
		if step.refused {
			var refusal *shared.Error
			if !errors.As(err, &refusal) || refusal.Params["cause"] != "import" {
				t.Errorf("%s: the refusal says %+v, want its cause", step.name, refusal)
			}
		}
		if got := len(boards.boards[shared.MustParseID(id)].Scene.Elements); got != step.objects {
			t.Errorf("%s: the board holds %d objects, want %d", step.name, got, step.objects)
		}
	}
}
