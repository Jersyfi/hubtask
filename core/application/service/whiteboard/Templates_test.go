// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	lifecyclerepo "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// shaper is the gate with the workspace's shape: Anna may change it, Bert may not.
type shaper struct{ gate }

func (s shaper) Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error {
	if request.Permission == service.PermissionStructure && actor.AccountID != anna {
		return shared.ErrForbidden.WithDetail("access.not_permitted")
	}
	return s.gate.Authorize(ctx, actor, request)
}

type templateStore struct {
	templates map[shared.ID]domain.Template
	media     map[shared.ID][]shared.ID
}

func (s *templateStore) Count(context.Context) (int, error) {
	n := 0
	for _, t := range s.templates {
		if t.DeletedAt == nil {
			n++
		}
	}
	return n, nil
}

func (s *templateStore) Insert(_ context.Context, template domain.Template) error {
	for _, t := range s.templates {
		if t.DeletedAt == nil && strings.EqualFold(t.Name, template.Name) {
			return shared.ErrConflict.WithDetail("whiteboards.template_name_taken")
		}
	}
	s.templates[template.ID] = template
	return nil
}

func (s *templateStore) Find(_ context.Context, id shared.ID) (domain.Template, error) {
	t, ok := s.templates[id]
	if !ok || t.DeletedAt != nil {
		return domain.Template{}, shared.ErrNotFound.WithDetail("whiteboards.template_not_found")
	}
	return t, nil
}

func (s *templateStore) FindForUpdate(ctx context.Context, id shared.ID) (domain.Template, error) {
	return s.Find(ctx, id)
}

func (s *templateStore) List(_ context.Context, _ workrepo.Page) (repository.TemplatePage, error) {
	var out []repository.TemplateSummary
	for _, t := range s.templates {
		if t.DeletedAt == nil {
			out = append(out, repository.TemplateSummary{Template: t, Elements: len(t.Scene.Elements)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Template.Name < out[j].Template.Name })
	total := len(out)
	return repository.TemplatePage{Templates: out, Info: workrepo.PageInfo{Total: &total}}, nil
}

func (s *templateStore) Update(_ context.Context, template domain.Template, expected int) error {
	if s.templates[template.ID].Version != expected {
		return shared.ErrVersionConflict.WithDetail("whiteboards.template_version_conflict")
	}
	template.Version = expected + 1
	s.templates[template.ID] = template
	return nil
}

func (s *templateStore) SetDeleted(_ context.Context, id shared.ID, at time.Time, _ int) error {
	t := s.templates[id]
	t.DeletedAt = &at
	s.templates[id] = t
	return nil
}

func (s *templateStore) Remove(_ context.Context, id shared.ID, _ int) error {
	delete(s.templates, id)
	delete(s.media, id)
	return nil
}

func (s *templateStore) AttachMedia(_ context.Context, templateID, mediaID shared.ID) error {
	if !slices.Contains(s.media[templateID], mediaID) {
		s.media[templateID] = append(s.media[templateID], mediaID)
	}
	return nil
}

func (s *templateStore) Media(_ context.Context, templateID shared.ID) ([]shared.ID, error) {
	return slices.Clone(s.media[templateID]), nil
}

type holdsFake struct {
	lifecyclerepo.LegalHolds
	holds lifecycle.Holds
}

func (h holdsFake) Active(context.Context) (lifecycle.Holds, error) { return h.holds, nil }

type removalsFake struct{ removed []lifecycle.Removal }

func (r *removalsFake) Record(_ context.Context, removals []lifecycle.Removal, _, _ time.Time) error {
	r.removed = append(r.removed, removals...)
	return nil
}

func templates(t *testing.T) (Templates, *store, *templateStore, *trail) {
	t.Helper()
	s, boards, sink := studio(gate{reader: true})
	s.Authorizer, s.Media, s.Reader = shaper{gate{reader: true}}, uploads{}, reader{gate: gate{reader: true}}
	kept := &templateStore{templates: map[shared.ID]domain.Template{}, media: map[shared.ID][]shared.ID{}}
	s.Templates = kept
	return Templates{Studio: s, Removals: &removalsFake{}}, boards, kept, sink
}

func shapingActor(id shared.ID) appshared.ActorContext {
	a := actor(id)
	a.Scopes = append(a.Scopes, templatesWrite)
	return a
}

// UC-CNV-12 checks 1 and 2: a board kept as a template keeps its objects and the files placed on
// it; a frame keeps the frame's objects only; every member makes a board from it, which holds its
// objects and its files, the picture Bert uploaded included.
func TestABoardKeptAsATemplateMakesBoardsWithItsObjectsAndFiles(t *testing.T) {
	tpl, boards, kept, sink := templates(t)
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), CreateWhiteboardCommand{
		HubID: hub, Title: "Planning", Scene: &domain.Scene{Elements: []domain.Element{
			{ID: "f1", Kind: domain.KindFrame, X: 0, Y: 0, Width: 400, Height: 400, Text: "Goals"},
			{ID: "n1", Kind: domain.KindSticky, X: 10, Y: 10, Width: 100, Height: 100, Text: "Ship"},
			{ID: "i1", Kind: domain.KindImage, X: 20, Y: 200, Width: 100, Height: 100, Media: annasPicture},
			{ID: "n2", Kind: domain.KindSticky, X: 900, Y: 900, Width: 100, Height: 100, Text: "Outside"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(boards.media[board.ID], annasPicture) {
		t.Fatalf("the picture was not placed on the board: %v", boards.media[board.ID])
	}
	create := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler
	out, err := create.Invoke(ctx, shapingActor(anna), usecase.Input{"name": " Sprint planning ", "description": "For Mondays", "whiteboard_id": board.ID.String()})
	if err != nil {
		t.Fatal(err)
	}
	if out["name"] != "Sprint planning" || out["element_count"] != 4 || out["version"] != 1 {
		t.Errorf("kept %v", out)
	}
	whole := shared.MustParseID(out["id"].(string))
	if got := kept.media[whole]; !slices.Equal(got, []shared.ID{annasPicture}) {
		t.Errorf("the template's files %v", got)
	}
	if last := sink.entries[len(sink.entries)-1]; last.Action != TemplateCreatedAction || last.TargetType != templateTarget {
		t.Errorf("recorded %v", last.Action)
	}
	frame, err := create.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Goals only", "whiteboard_id": board.ID.String(), "frame": "f1"})
	if err != nil || frame["element_count"] != 3 {
		t.Errorf("a frame kept %v, %v", frame, err)
	}
	if _, err := create.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Nothing", "whiteboard_id": board.ID.String(), "frame": "f9"}); detail(err) != "whiteboards.frame_not_found" {
		t.Errorf("a frame not on the board: %v", err)
	}

	// Bert, a member who may draw in the hub, makes a board from it.
	made, err := CreateWhiteboard{Studio: tpl.Studio}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{
		"hub_id": private.String(), "title": "Sprint 24", "template_id": whole.String(),
	})
	if err == nil {
		t.Fatalf("Bert made a board in a hub he may not write: %v", made)
	}
	tpl.Studio.Authorizer = shaper{gate{}}
	made, err = CreateWhiteboard{Studio: tpl.Studio}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{
		"hub_id": hub.String(), "title": "Sprint 24", "template_id": whole.String(),
	})
	if err != nil {
		t.Fatal(err)
	}
	madeID := shared.MustParseID(made["id"].(string))
	if made["element_count"] != 4 || made["title"] != "Sprint 24" || !slices.Contains(boards.media[madeID], annasPicture) {
		t.Errorf("made %v with files %v", made, boards.media[madeID])
	}
	if _, err := (CreateWhiteboard{Studio: tpl.Studio}).Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{
		"hub_id": hub.String(), "title": "Gone", "template_id": tpl.Studio.IDs.NewID().String(),
	}); detail(err) != "whiteboards.template_not_found" {
		t.Errorf("a template not there: %v", err)
	}
}

// UC-CNV-12 check 3: whoever may not change the workspace's shape keeps, renames and removes no
// template; every member lists and reads them.
func TestOnlyWhoShapesTheWorkspaceWritesItsTemplates(t *testing.T) {
	tpl, _, _, _ := templates(t)
	ctx := context.Background()
	elements := []any{map[string]any{"id": "n1", "kind": "STICKY", "width": 100.0, "height": 100.0, "text": "Hi"}}
	if _, err := (CreateWhiteboardTemplate{Templates: tpl}).Descriptor().Handler.Invoke(ctx, shapingActor(bert), usecase.Input{"name": "Mine", "elements": elements}); detail(err) != "access.not_permitted" {
		t.Errorf("Bert kept a template: %v", err)
	}
	out, err := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Hello", "elements": elements})
	if err != nil {
		t.Fatal(err)
	}
	id := out["id"].(string)
	if _, err := (ChangeWhiteboardTemplate{Templates: tpl}).Descriptor().Handler.Invoke(ctx, shapingActor(bert), usecase.Input{"whiteboard_template_id": id, "name": "Taken"}); detail(err) != "access.not_permitted" {
		t.Errorf("Bert renamed it: %v", err)
	}
	if _, err := (RemoveWhiteboardTemplate{Templates: tpl}).Descriptor().Handler.Invoke(ctx, shapingActor(bert), usecase.Input{"whiteboard_template_id": id}); detail(err) != "access.not_permitted" {
		t.Errorf("Bert removed it: %v", err)
	}
	list, err := ListWhiteboardTemplates{Templates: tpl}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{})
	if err != nil || len(list["data"].([]usecase.Output)) != 1 || list["page"].(map[string]any)["total"] != 1 {
		t.Errorf("Bert listed %v, %v", list, err)
	}
	read, err := ReadWhiteboardTemplate{Templates: tpl}.Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_template_id": id})
	if err != nil || len(read["elements"].([]usecase.Output)) != 1 || read["scene_version"] != 1 {
		t.Errorf("Bert read %v, %v", read, err)
	}
}

// UC-CNV-12 check 5 and specification.md §4.4: the source is one of a board and objects; the
// 201st template is refused; a name is used once; given objects place only files the caller may.
func TestATemplatesSourceCountAndName(t *testing.T) {
	tpl, _, kept, _ := templates(t)
	ctx := context.Background()
	create := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler
	note := []any{map[string]any{"id": "n1", "kind": "STICKY", "width": 100.0, "height": 100.0}}
	picture := func(id shared.ID) []any {
		return []any{map[string]any{"id": "i1", "kind": "IMAGE", "width": 100.0, "height": 100.0, "media_id": id.String()}}
	}
	for _, c := range []struct {
		name string
		in   usecase.Input
		want string
	}{
		{"neither source", usecase.Input{"name": "A"}, "whiteboards.template_source_missing"},
		{"both sources", usecase.Input{"name": "A", "elements": note, "whiteboard_id": hub.String()}, "whiteboards.template_source_missing"},
		{"a frame without a board", usecase.Input{"name": "A", "elements": note, "frame": "f1"}, "whiteboards.template_source_missing"},
		{"a name of two lines", usecase.Input{"name": "A\nB", "elements": note}, "whiteboards.template_name_malformed"},
		{"an upload staged as an avatar", usecase.Input{"name": "A", "elements": picture(annasAvatar)}, "whiteboards.media_not_found"},
		{"a file nobody holds", usecase.Input{"name": "A", "elements": picture(entry)}, "whiteboards.media_not_found"},
		{"a file not confirmed", usecase.Input{"name": "A", "elements": picture(pending)}, "whiteboards.media_not_found"},
		{"a file a template holds", usecase.Input{"name": "Logo", "elements": picture(templateLogo)}, ""},
		{"the same name, case folded", usecase.Input{"name": "LOGO", "elements": note}, "whiteboards.template_name_taken"},
	} {
		if _, err := create.Invoke(ctx, shapingActor(anna), c.in); detail(err) != c.want {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
	at := start
	for i := len(kept.templates); i < domain.MaxTemplates; i++ {
		id := tpl.Studio.IDs.NewID()
		kept.templates[id] = domain.Template{ID: id, Name: id.String(), CreatedAt: at}
	}
	if _, err := create.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "One more", "elements": note}); detail(err) != "whiteboards.templates_full" {
		t.Errorf("the 201st: %v", err)
	}
}

// UC-CNV-12 check 4 and 8: a rename holds the version read; a removal leaves a journal entry, a
// board made from the template before keeps everything, and under a hold on the workspace the
// template is only marked deleted and no longer offered.
func TestATemplateRenamedAndRemoved(t *testing.T) {
	tpl, _, kept, sink := templates(t)
	ctx := context.Background()
	note := []any{map[string]any{"id": "n1", "kind": "STICKY", "width": 100.0, "height": 100.0}}
	made := func(name string) string {
		out, err := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler.Invoke(ctx, shapingActor(anna), usecase.Input{"name": name, "elements": note})
		if err != nil {
			t.Fatal(err)
		}
		return out["id"].(string)
	}
	id := made("Retro")
	change := ChangeWhiteboardTemplate{Templates: tpl}.Descriptor().Handler
	if _, err := change.Invoke(ctx, shapingActor(anna), usecase.Input{"whiteboard_template_id": id, "name": "Retro 2", "expected_version": 4}); detail(err) != "whiteboards.template_version_conflict" {
		t.Errorf("a rename at a version not read: %v", err)
	}
	out, err := change.Invoke(ctx, shapingActor(anna), usecase.Input{"whiteboard_template_id": id, "name": "Retro 2", "description": "Biweekly", "expected_version": 1})
	if err != nil || out["name"] != "Retro 2" || out["description"] != "Biweekly" || out["version"] != 2 {
		t.Errorf("renamed %v, %v", out, err)
	}
	if last := sink.entries[len(sink.entries)-1]; last.Action != TemplateChangedAction {
		t.Errorf("recorded %v", last.Action)
	}
	from, err := CreateWhiteboard{Studio: tpl.Studio}.Descriptor().Handler.Invoke(ctx, actor(anna), usecase.Input{
		"hub_id": hub.String(), "title": "Made from it", "template_id": id,
	})
	if err != nil {
		t.Fatal(err)
	}
	remove := RemoveWhiteboardTemplate{Templates: tpl}.Descriptor().Handler
	if _, err := remove.Invoke(ctx, shapingActor(anna), usecase.Input{"whiteboard_template_id": id}); err != nil {
		t.Fatal(err)
	}
	board, _, _, err := ReadWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), shared.MustParseID(from["id"].(string)))
	if err != nil || len(board.Scene.Elements) != 1 || board.Scene.Elements[0].ID != "n1" {
		t.Errorf("the board made from the removed template reads %v, %v; want its note", board.Scene.Elements, err)
	}
	if _, found := kept.templates[shared.MustParseID(id)]; found {
		t.Error("the template is still stored")
	}
	if removed := tpl.Removals.(*removalsFake).removed; len(removed) != 1 || removed[0].Entity != "whiteboard_template" {
		t.Errorf("journalled %v", removed)
	}

	held := made("Held")
	tpl.Holds = holdsFake{holds: lifecycle.Holds{{Scope: lifecycle.HoldTenant}}}
	if _, err := (RemoveWhiteboardTemplate{Templates: tpl}).Descriptor().Handler.Invoke(ctx, shapingActor(anna), usecase.Input{"whiteboard_template_id": held}); err != nil {
		t.Fatal(err)
	}
	if stored := kept.templates[shared.MustParseID(held)]; stored.DeletedAt == nil {
		t.Error("the held template was not kept as deleted")
	}
	if _, err := (ReadWhiteboardTemplate{Templates: tpl}).Descriptor().Handler.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_template_id": held}); detail(err) != "whiteboards.template_not_found" {
		t.Errorf("a template kept under a hold is offered: %v", err)
	}
	if len(tpl.Removals.(*removalsFake).removed) != 1 {
		t.Error("a template kept under a hold was journalled as removed")
	}
}

// UC-CNV-12 check 1: a template of a board in private mode leaves out what is covered for the person
// who saves it - another person's note and the connector tied to it - and keeps the saver's own
// covered note with its words, without its cover, from the whole board, a frame and given objects
// alike; a member reads no word of the other person's and no cover, and a board made from it holds
// no cover.
func TestATemplateLeavesOutWhatPrivateModeCoversForItsSaver(t *testing.T) {
	tpl, _, _, _ := templates(t)
	ctx := context.Background()
	elements := []domain.Element{
		{ID: "f1", Kind: domain.KindFrame, Width: 600, Height: 600, Text: "Retro"},
		{ID: "open", Kind: domain.KindSticky, X: 10, Y: 10, Width: 100, Height: 100, Text: "Open words"},
		{ID: "mine", Kind: domain.KindSticky, X: 200, Y: 10, Width: 100, Height: 100, Text: "Anna's words", CoveredBy: anna},
		{ID: "his", Kind: domain.KindSticky, X: 400, Y: 10, Width: 100, Height: 100, Text: "Bert's words", CoveredBy: bert},
		{ID: "tie", Kind: domain.KindConnector, From: "open", To: "his"},
	}
	board, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), CreateWhiteboardCommand{
		HubID: hub, Title: "Retro", Scene: &domain.Scene{Elements: elements},
	})
	if err != nil {
		t.Fatal(err)
	}
	given := []any{}
	for _, element := range ElementsOutput(domain.Scene{Elements: elements}) {
		given = append(given, map[string]any(element))
	}
	create := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler
	read := ReadWhiteboardTemplate{Templates: tpl}.Descriptor().Handler
	for _, c := range []struct {
		name string
		in   usecase.Input
	}{
		{"the whole board", usecase.Input{"name": "Whole", "whiteboard_id": board.ID.String()}},
		{"a frame", usecase.Input{"name": "Frame", "whiteboard_id": board.ID.String(), "frame": "f1"}},
		{"objects given", usecase.Input{"name": "Given", "elements": given}},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := create.Invoke(ctx, shapingActor(anna), c.in)
			if err != nil {
				t.Fatal(err)
			}
			if out["element_count"] != 3 {
				t.Errorf("kept %v objects, want the frame, the open note and Anna's", out["element_count"])
			}
			got, err := read.Invoke(ctx, actor(bert), usecase.Input{"whiteboard_template_id": out["id"]})
			if err != nil {
				t.Fatal(err)
			}
			var words []string
			for _, element := range got["elements"].([]usecase.Output) {
				if _, covered := element["covered_by"]; covered {
					t.Errorf("%v kept its cover", element["id"])
				}
				if text, ok := element["text"].(string); ok && text != "" {
					words = append(words, text)
				}
			}
			if joined := strings.Join(words, "|"); joined != "Retro|Open words|Anna's words" {
				t.Errorf("a member reads %q", joined)
			}
			tpl.Studio.Authorizer = shaper{gate{}}
			defer func() { tpl.Studio.Authorizer = shaper{gate{reader: true}} }()
			made, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(bert), CreateWhiteboardCommand{
				HubID: hub, Title: "Made", TemplateID: shared.MustParseID(out["id"].(string)),
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, element := range made.Scene.Elements {
				if !element.CoveredBy.IsZero() || element.ID == "his" || element.ID == "tie" {
					t.Errorf("the board made from it holds %+v", element)
				}
			}
		})
	}
	only := []any{map[string]any{"id": "his", "kind": "STICKY", "width": 100.0, "height": 100.0, "text": "Bert's words", "covered_by": bert.String()}}
	if _, err := create.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Only his", "elements": only}); detail(err) != "whiteboards.template_empty" {
		t.Errorf("objects all covered for the saver: %v, want template_empty", err)
	}
}

// copier copies the office files it is told of, each to an identifier of its own that is an office
// file too, and records what it was asked.
type copier struct {
	office map[shared.ID]bool
	asked  [][]shared.ID
	next   int
}

func (c *copier) CopyOfficeFiles(_ context.Context, _ appshared.ActorContext, ids []shared.ID) (map[shared.ID]shared.ID, error) {
	c.asked = append(c.asked, ids)
	out := map[shared.ID]shared.ID{}
	for _, id := range ids {
		if c.office[id] {
			c.next++
			out[id] = shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-0000000c%04d", c.next))
			c.office[out[id]] = true
		}
	}
	return out, nil
}

// specification §7.1 and UC-CNV-12 check 1: a template keeps its own copy of a board's office file
// and shares its picture; the board keeps its file; every board made from the template gets an
// office file of its own, so nobody's edit reaches the template or another board.
func TestATemplateAndEachBoardMadeFromItKeepTheirOwnOfficeFile(t *testing.T) {
	tpl, boards, kept, _ := templates(t)
	copies := &copier{office: map[shared.ID]bool{annasOffer: true}}
	tpl.Studio.Copier = copies
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), CreateWhiteboardCommand{
		HubID: hub, Title: "Offer", Scene: &domain.Scene{Elements: []domain.Element{
			{ID: "i1", Kind: domain.KindImage, Width: 100, Height: 100, Media: annasPicture},
			{ID: "o1", Kind: domain.KindFile, X: 200, Width: 240, Height: 80, Media: annasOffer, Text: "Offer"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Offer", "whiteboard_id": board.ID.String()})
	if err != nil {
		t.Fatal(err)
	}
	id := shared.MustParseID(out["id"].(string))
	template := kept.templates[id]
	kept0 := template.Scene.Elements[1].Media
	if kept0 == annasOffer || kept0.IsZero() || template.Scene.Elements[0].Media != annasPicture {
		t.Fatalf("the template names %v and %v", template.Scene.Elements[0].Media, kept0)
	}
	if got := kept.media[id]; !slices.Equal(got, []shared.ID{annasPicture, kept0}) {
		t.Errorf("the template holds %v, want the picture and its own copy", got)
	}
	if !slices.Contains(boards.media[board.ID], annasOffer) || slices.Contains(boards.media[board.ID], kept0) {
		t.Errorf("the board holds %v", boards.media[board.ID])
	}

	tpl.Studio.Authorizer = shaper{gate{}}
	var made []shared.ID
	for _, title := range []string{"Offer A", "Offer B"} {
		b, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(bert), CreateWhiteboardCommand{HubID: hub, Title: title, TemplateID: id})
		if err != nil {
			t.Fatal(err)
		}
		own := b.Scene.Elements[1].Media
		if own == kept0 || own == annasOffer || b.Scene.Elements[0].Media != annasPicture {
			t.Errorf("%s names %v and %v", title, b.Scene.Elements[0].Media, own)
		}
		if got := boards.media[b.ID]; !slices.Contains(got, own) || !slices.Contains(got, annasPicture) || slices.Contains(got, kept0) {
			t.Errorf("%s holds %v", title, got)
		}
		made = append(made, own)
	}
	if made[0] == made[1] {
		t.Errorf("two boards share the office file %v", made[0])
	}
	if template.Scene.Elements[1].Media != kept0 {
		t.Error("making boards changed the template")
	}
}

// specification §7.1: an office file a template keeps, put on a board, is placed as the board's own
// copy and the answer names it, so an edit on that board reaches neither the template nor another
// board; a template's picture, an office file no template keeps and a picture are placed themselves.
func TestAnOfficeFileATemplateKeepsIsPlacedAsTheBoardsOwnCopy(t *testing.T) {
	tpl, boards, _, _ := templates(t)
	copies := &copier{office: map[shared.ID]bool{templatePlan: true, annasOffer: true}}
	tpl.Studio.Copier = copies
	ctx := context.Background()
	place := AttachWhiteboardMedia{Studio: tpl.Studio}.Descriptor().Handler
	var placed []shared.ID
	for _, title := range []string{"One", "Two"} {
		board, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: hub, Title: title})
		if err != nil {
			t.Fatal(err)
		}
		out, err := place.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "media_id": templatePlan.String()})
		if err != nil {
			t.Fatalf("the template's office file: %v", err)
		}
		own := shared.MustParseID(out["placed_media_id"].(string))
		if out["media_id"] != templatePlan.String() || own == templatePlan {
			t.Fatalf("answered %v", out)
		}
		if got := boards.media[board.ID]; !slices.Equal(got, []shared.ID{own}) {
			t.Errorf("%s holds %v, want its own copy alone", title, got)
		}
		placed = append(placed, own)
		for _, same := range []shared.ID{templateLogo, annasOffer, annasPicture} {
			out, err := place.Invoke(ctx, actor(anna), usecase.Input{"whiteboard_id": board.ID.String(), "media_id": same.String()})
			if err != nil {
				t.Fatalf("placing %v: %v", same, err)
			}
			if out["placed_media_id"] != same.String() || !slices.Contains(boards.media[board.ID], same) {
				t.Errorf("%v was placed as %v", same, out["placed_media_id"])
			}
		}
	}
	if placed[0] == placed[1] {
		t.Errorf("two boards share the copy %v", placed[0])
	}
	for _, asked := range copies.asked {
		if !slices.Equal(asked, []shared.ID{templatePlan}) {
			t.Errorf("copying was asked for %v", asked)
		}
	}
}

// specification §7.1: what can still refuse a template or a board made from one is asked before
// its office files are copied, so a refusal stores no copy.
func TestARefusalBeforeCopyingStoresNoCopy(t *testing.T) {
	tpl, _, kept, _ := templates(t)
	copies := &copier{office: map[shared.ID]bool{annasOffer: true}}
	tpl.Studio.Copier = copies
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), CreateWhiteboardCommand{
		HubID: hub, Title: "Offer", Scene: &domain.Scene{Elements: []domain.Element{
			{ID: "o1", Kind: domain.KindFile, Width: 240, Height: 80, Media: annasOffer, Text: "Offer"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	out, err := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Offer", "whiteboard_id": board.ID.String()})
	if err != nil {
		t.Fatal(err)
	}
	id := shared.MustParseID(out["id"].(string))
	asked := len(copies.asked)

	if _, _, err := (CreateWhiteboard{Studio: tpl.Studio}).Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: entry, Title: "Elsewhere", TemplateID: id}); detail(err) != "containers.not_found" {
		t.Fatalf("a board in a hub that is none: %v", err)
	}
	for i := range domain.MaxTemplates {
		name := fmt.Sprintf("Kept %d", i)
		kept.templates[shared.MustParseID(fmt.Sprintf("01936f2a-7c1e-7000-8000-0000000d%04d", i))] = domain.Template{Name: name}
	}
	if _, err := (CreateWhiteboardTemplate{Templates: tpl}).Descriptor().Handler.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Offer again", "whiteboard_id": board.ID.String()}); detail(err) != "whiteboards.templates_full" {
		t.Fatalf("a template past the limit: %v", err)
	}
	if len(copies.asked) != asked {
		t.Errorf("copied %v before a refusal", copies.asked[asked:])
	}
}

// UC-CNV-12 check 2: a picture a template holds is placed on a board by any writer, though another
// person uploaded it.
func TestATemplatesPictureIsPlacedByAnyWriter(t *testing.T) {
	tpl, boards, _, _ := templates(t)
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), CreateWhiteboardCommand{HubID: hub, Title: "Board"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (AttachWhiteboardMedia{Studio: tpl.Studio}).Execute(ctx, actor(anna), board.ID, templateLogo); err != nil {
		t.Fatalf("the template's picture: %v", err)
	}
	if !slices.Contains(boards.media[board.ID], templateLogo) {
		t.Error("not placed")
	}
}

// everyoneShapes lets everybody change the workspace's shape; reading a hub stays the gate's.
type everyoneShapes struct{ gate }

func (s everyoneShapes) Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error {
	if request.Permission == service.PermissionStructure {
		return nil
	}
	return s.gate.Authorize(ctx, actor, request)
}

// specification.md §4.4: keeping a board or a frame as a template asks READ at the board's hub as
// well; whoever shapes the workspace but may not read the hub does not find the board.
func TestKeepingABoardAsATemplateAsksToReadItsHub(t *testing.T) {
	tpl, _, kept, _ := templates(t)
	ctx := context.Background()
	board, _, err := CreateWhiteboard{Studio: tpl.Studio}.Execute(ctx, actor(anna), CreateWhiteboardCommand{
		HubID: private, Title: "Secret", Scene: &domain.Scene{Elements: []domain.Element{
			{ID: "f1", Kind: domain.KindFrame, Width: 400, Height: 400, Text: "Goals"},
			{ID: "n1", Kind: domain.KindSticky, X: 10, Y: 10, Width: 100, Height: 100, Text: "Ship"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tpl.Studio.Authorizer = everyoneShapes{gate{reader: true}}
	create := CreateWhiteboardTemplate{Templates: tpl}.Descriptor().Handler
	for _, c := range []struct {
		name string
		in   usecase.Input
	}{
		{"the whole board", usecase.Input{"name": "Whole", "whiteboard_id": board.ID.String()}},
		{"a frame", usecase.Input{"name": "Frame", "whiteboard_id": board.ID.String(), "frame": "f1"}},
	} {
		if _, err := create.Invoke(ctx, shapingActor(bert), c.in); !errors.Is(err, shared.ErrNotFound) {
			t.Errorf("%s: %v, want not found", c.name, err)
		}
	}
	if len(kept.templates) != 0 {
		t.Errorf("kept %d templates", len(kept.templates))
	}
	if _, err := create.Invoke(ctx, shapingActor(anna), usecase.Input{"name": "Whole", "whiteboard_id": board.ID.String()}); err != nil {
		t.Errorf("Anna, who reads the hub: %v", err)
	}
}
