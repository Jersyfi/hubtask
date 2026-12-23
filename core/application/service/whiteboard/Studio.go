// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package whiteboard is the whiteboard module's use cases (M4): making, drawing, trashing,
// exporting a hub's boards, and the boards an entry is drawn on.
//
// A board is judged at its hub, as a page is: reading needs READ there, writing WRITE_ITEMS, so a
// board inherits the hub's memberships and a private hub's boards are its owner's alone
// (ADR-0073). The token scopes are the entries' own, as the live document's are (realtime).
package whiteboard

import (
	"context"
	"math"
	"strconv"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/realtime"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/port/text"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

// The token scopes, the entries' own.
const (
	boardsRead  = "items:read"
	boardsWrite = "items:write"
)

const boardTarget = "whiteboard"

// The stable audit codes (audit.md §2). A board's words are content and go to the trail only as
// fingerprints (rule 10).
const (
	BoardReadAction     audit.Action = "whiteboard.read"
	BoardCreatedAction  audit.Action = "whiteboard.created"
	BoardChangedAction  audit.Action = "whiteboard.changed"
	BoardTrashedAction  audit.Action = "whiteboard.trashed"
	BoardRestoredAction audit.Action = "whiteboard.restored"
	BoardExportedAction audit.Action = "whiteboard.exported"
)

// boardsExempt is why no board use case writes an entry's history.
const boardsExempt = "a whiteboard is not an entry; its history is the audit trail and its live document."

// Authorizer records a refusal and answers it; Permits answers without a record, for a question
// that is nobody trying anything (whether to offer drawing).
type Authorizer interface {
	Authorize(ctx context.Context, actor appshared.ActorContext, request access.Request) error
	Permits(ctx context.Context, actor appshared.ActorContext, request access.Request) (bool, error)
}

// Studio is what every board use case shares.
type Studio struct {
	Boards repository.Boards
	// Contents answers a board's place among its hub's pages and boards (UC-CNV-10); nil places
	// every board at the top, first.
	Contents   repository.Contents
	Containers workrepo.Containers
	Authorizer Authorizer
	Audit      audit.Sink
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	Text       text.Normalizer
	// Texts, Entries and Reader answer a board's backlinks (UC-CNV-07); nil Texts lists only the
	// boards pointing at it.
	Texts   Texts
	Entries Entries
	Reader  Reader
	// Media reads the uploads placed on a board (UC-CNV-08); nil places none.
	Media MediaObjects
	// People and Mentions tell the people a comment names who read the board (UC-CNV-09); either
	// nil tells nobody.
	People   People
	Mentions MentionRecorder
	// Changes and HLC tell offline devices of a board made, drawn, renamed, trashed or restored, so
	// that it can be read without the server (UC-CNV-01 check 9). A nil Changes records nothing.
	Changes changelog.ChangeLog
	HLC     clock.HLCSource
	// Sizer measures a scene as it is stored, for its limit and for how full a board is (W-14); a
	// nil Sizer measures nothing and holds no limit of size.
	Sizer SceneSizer
	// Templates reads the workspace's templates a board is made from (UC-CNV-12); nil finds none.
	Templates repository.Templates
	// Copier gives a template, and a board made from one, office files of their own
	// (specification §7.1); nil copies none and shares every file.
	Copier FileCopier
	// Writers answers whether a person may change a place that holds a file (UC-CNV-08 check 2);
	// nil answers no, so an office file somebody else uploaded is placed as the board's own copy.
	Writers HolderWriters
	// Products answers whether Whiteboard is in use at a hub the input does not locate: a copy's
	// target. Nil refuses every such hub.
	Products ProductsInUse
	// Reaching answers the people who may reach a hub, whom a move's preview asks whether they
	// read the board at the target; nil names nobody.
	Reaching Reaching
	// Live are the boards' live documents a save of the objects is held to; nil is a studio whose
	// boards have none.
	Live LiveDocuments
}

// LiveDocuments answers the head of a board's live document, in the save's unit of work.
type LiveDocuments interface {
	Generation(ctx context.Context, ref realtime.Ref) (realtime.Head, error)
}

// FileCopier copies the ready office files among some uploads as the actor's own and answers each
// copied file's copy; a picture or another file is not copied and not named.
type FileCopier interface {
	CopyOfficeFiles(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) (map[shared.ID]shared.ID, error)
}

// HolderWriters is the media module's one answer to whether a person may change a place that holds
// a file - an entry, a board, a page or an inventory object (media.WopiHost.WritesAHolder).
type HolderWriters interface {
	WritesAHolder(ctx context.Context, actor appshared.ActorContext, mediaID shared.ID) (bool, error)
}

// copyOffice answers the scene and the files with each office file among files replaced by a copy
// of its own: an edit rewrites an office file in place, so a template keeps its files as they were
// kept and a board's edit reaches no other board (UC-MED-06, specification §7.1). Copied outside
// any transaction, as storage is (observability-reliability.md §8).
func (s Studio) copyOffice(ctx context.Context, actor appshared.ActorContext, scene domain.Scene, files []shared.ID) (domain.Scene, []shared.ID, error) {
	if s.Copier == nil || len(files) == 0 {
		return scene, files, nil
	}
	copies, err := s.Copier.CopyOfficeFiles(ctx, actor, files)
	if err != nil || len(copies) == 0 {
		return scene, files, err
	}
	out := make([]shared.ID, len(files))
	for i, id := range files {
		out[i] = id
		if copied, ok := copies[id]; ok {
			out[i] = copied
		}
	}
	return scene.WithMedia(copies), out, nil
}

// SceneSizer measures a scene in bytes exactly as the store writes it, so the limit is held on
// what is stored and not on what a request happened to carry.
type SceneSizer interface {
	Bytes(scene domain.Scene) (int, error)
}

// Fullness is how full a board stands against its limits: its objects' stored size and the files
// placed on it. A client says "nearly full" from it; the words are the client's (rule 8).
type Fullness struct {
	SceneBytes int
	Files      int
}

// Saved is what a make or a save answers beside the board: how full it is, and the files its
// objects name that are not placed on it and were not the saver's to place.
type Saved struct {
	Fullness
	Unplaced []shared.ID
}

// sceneBytes measures a scene as stored; zero without a Sizer.
func (s Studio) sceneBytes(scene domain.Scene) (int, error) {
	if s.Sizer == nil {
		return 0, nil
	}
	return s.Sizer.Bytes(scene)
}

// checkSize measures a scene a door sent and refuses one over the limit, before any transaction
// opens.
func (s Studio) checkSize(scene *domain.Scene) (int, error) {
	if scene == nil {
		return 0, nil
	}
	size, err := s.sceneBytes(*scene)
	if err != nil {
		return 0, err
	}
	return size, domain.CheckSceneSize(size)
}

// savedOutput adds how full the board is and what it could not place to a make's or a save's
// answer.
func savedOutput(out usecase.Output, saved Saved) usecase.Output {
	return unplacedOutput(withFullness(out, saved.Fullness), saved.Unplaced)
}

// withFullness adds how full the board is to an answer that carries its scene.
func withFullness(out usecase.Output, full Fullness) usecase.Output {
	out["scene_bytes"], out["file_count"] = full.SceneBytes, full.Files
	return out
}

// ProductsInUse is the module gate's question for a place the gate cannot read from the input.
type ProductsInUse interface {
	RequireOption(ctx context.Context, actor appshared.ActorContext, hubID, collectionID shared.ID, ref module.OptionRef) error
}

// announce records the board as it now stands, its scene included, filed under its hub; a trashed
// board's record says so, as a page's does.
func (s Studio) announce(ctx context.Context, actor appshared.ActorContext, board domain.Board) error {
	return s.announceField(ctx, actor, "", board)
}

// announceField is announce naming the one field the write is about, so that the change log
// stamps its clock (offline-sync.md §4.2). Only a move names one: a field's clock is what an
// offline write of that field is merged against.
func (s Studio) announceField(ctx context.Context, actor appshared.ActorContext, field string, board domain.Board) error {
	if s.Changes == nil {
		return nil
	}
	return s.Changes.Record(ctx, changelog.Change{
		TenantID: actor.TenantID, Entity: domain.DocumentKind, EntityID: board.ID, Op: changelog.Upsert,
		ContainerID: board.HubID, ActorID: actor.AccountID, HLC: s.HLC.Next(), Field: field,
		Payload: BoardOutput(board, len(board.Scene.Elements), true),
	})
}

func hubPath(hubID shared.ID) []identity.Scope {
	return []identity.Scope{identity.TenantScope(), identity.HubScope(hubID)}
}

func (s Studio) request(hubID shared.ID, permission service.Permission, action audit.Action, scope string, id shared.ID) access.Request {
	return access.Request{
		Permission: permission, Path: hubPath(hubID), Action: action, TokenScope: scope,
		TargetType: boardTarget, TargetID: id,
	}
}

func (s Studio) authorizeRead(ctx context.Context, actor appshared.ActorContext, hubID, id shared.ID, action audit.Action) error {
	return s.Authorizer.Authorize(ctx, actor, s.request(hubID, service.PermissionRead, action, boardsRead, id))
}

func (s Studio) authorizeWrite(ctx context.Context, actor appshared.ActorContext, hubID, id shared.ID, action audit.Action) error {
	return s.Authorizer.Authorize(ctx, actor, s.request(hubID, service.PermissionWriteItems, action, boardsWrite, id))
}

// mayWrite answers whether the reader may draw in a hub, without a record.
func (s Studio) mayWrite(ctx context.Context, actor appshared.ActorContext, hubID shared.ID) (bool, error) {
	if actor.RequireScope(boardsWrite) != nil {
		return false, nil
	}
	return s.Authorizer.Permits(ctx, actor, s.request(hubID, service.PermissionWriteItems, BoardChangedAction, boardsWrite, hubID))
}

// hub reads the hub a board sits in, refusing anything that is not a hub or is in the trash.
func (s Studio) hub(ctx context.Context, hubID shared.ID) error {
	container, err := s.Containers.Find(ctx, hubID)
	if err != nil {
		return err
	}
	if container.Type != work.ContainerHub || container.DeletedAt != nil {
		return shared.ErrNotFound.WithDetail("whiteboards.hub_not_found")
	}
	return nil
}

// find reads a board inside the caller's transaction; trashed answers whether a trashed one is
// wanted (a restore) or not found (everything else).
func (s Studio) find(ctx context.Context, id shared.ID, lock, trashed bool) (domain.Board, error) {
	var board domain.Board
	var err error
	if lock {
		board, err = s.Boards.FindForUpdate(ctx, id)
	} else {
		board, err = s.Boards.Find(ctx, id)
	}
	if err != nil {
		return domain.Board{}, err
	}
	if board.IsTrashed() != trashed {
		return domain.Board{}, shared.ErrNotFound.WithDetail("whiteboards.not_found")
	}
	return board, nil
}

// placeOf reads the board's hub before a write: the permission is asked there, outside the
// write's transaction, the way a reader asks before it reads.
func (s Studio) placeOf(ctx context.Context, actor appshared.ActorContext, id shared.ID, trashed bool) (domain.Board, error) {
	var board domain.Board
	err := s.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		board, err = s.find(ctx, id, false, trashed)
		return err
	})
	return board, err
}

// readable reads a board and asks READ at its hub.
func (s Studio) readable(ctx context.Context, actor appshared.ActorContext, id shared.ID, action audit.Action) (domain.Board, error) {
	if err := actor.RequireScope(boardsRead); err != nil {
		return domain.Board{}, err
	}
	board, err := s.placeOf(ctx, actor, id, false)
	if err != nil {
		return domain.Board{}, err
	}
	return board, s.authorizeRead(ctx, actor, board.HubID, board.ID, action)
}

// record writes the evidence: what changed by name, a board's words as fingerprints (rule 10).
func (s Studio) record(ctx context.Context, actor appshared.ActorContext, action audit.Action, board domain.Board, fields []string) error {
	return s.recordWith(ctx, actor, action, board, fields)
}

// recordWith is record with changes of the act's own beside the board's fields.
func (s Studio) recordWith(
	ctx context.Context, actor appshared.ActorContext, action audit.Action, board domain.Board, fields []string,
	extra ...audit.Change,
) error {
	changes := make([]audit.Change, 0, len(fields)+len(extra))
	for _, field := range fields {
		switch field {
		case domain.FieldTitle:
			changes = append(changes, audit.Change{Field: field, Classification: audit.Sensitive, To: board.Title})
		case domain.FieldScene:
			changes = append(changes, audit.Change{Field: field, Classification: audit.Open, To: len(board.Scene.Elements)})
		default:
			changes = append(changes, audit.Change{Field: field, Classification: audit.Open})
		}
	}
	changes = append(changes, extra...)
	return s.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: s.Clock.Now(), Action: action,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: boardTarget, TargetID: board.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(changes...),
	})
}

// BoardOutput is the shape every door returns (api/openapi.yaml, schema Whiteboard). A list's rows
// leave the scene out and count its objects.
func BoardOutput(board domain.Board, elements int, withScene bool) usecase.Output {
	out := usecase.Output{
		"id": board.ID.String(), "hub_id": board.HubID.String(), "title": board.Title, "background": string(board.Background),
		"background_color": string(board.BackgroundColor),
		"element_count":    elements, "trashed_at": nil,
		"created_by": board.CreatedBy.String(), "created_at": board.CreatedAt,
		"updated_by": board.UpdatedBy.String(), "updated_at": board.UpdatedAt, "version": board.Version,
		"parent_page_id": nil, "order_key": nilIfEmpty(board.OrderKey),
	}
	if !board.ParentPageID.IsZero() {
		out["parent_page_id"] = board.ParentPageID.String()
	}
	if board.DeletedAt != nil {
		out["trashed_at"] = *board.DeletedAt
	}
	if withScene {
		out["elements"] = ElementsOutput(board.Scene)
		out["scene_version"] = board.Scene.Version()
	}
	return out
}

// ElementsOutput is a scene as the contract carries it (schema WhiteboardElement): every member
// of the object's kind, an absent one with the value it stands for, so that a client which writes
// back what it read keeps everything. A connector's sides, a frame's slide, a cover and a table's column
// widths stand for something no value names - automatic, reading order, shared evenly - and are
// written only when set.
func ElementsOutput(scene domain.Scene) []usecase.Output {
	out := make([]usecase.Output, len(scene.Elements))
	for i, e := range scene.Elements {
		element := usecase.Output{
			"id": e.ID, "kind": string(e.Kind), "x": e.X, "y": e.Y, "width": e.Width, "height": e.Height,
			"text": e.Text, "color_token": nilIfEmpty(string(e.Colour)), "locked": e.Locked,
		}
		if e.Group != "" {
			element["group"] = e.Group
		}
		if !e.CoveredBy.IsZero() {
			element["covered_by"] = e.CoveredBy.String()
		}
		switch e.Kind {
		case domain.KindSticky, domain.KindText:
			element["rotation"], element["text_size"], element["text_align"] = e.Rotation, e.TextSizeOf(), string(e.TextAlignOf())
		case domain.KindShape:
			element["shape"], element["stroke_token"], element["fill"] = string(e.Shape), nilIfEmpty(string(e.StrokeColour)), string(fillOf(e))
			element["rotation"], element["text_size"], element["text_align"] = e.Rotation, e.TextSizeOf(), string(e.TextAlignOf())
			lineOutput(element, e)
		case domain.KindConnector:
			element["from"], element["to"] = nilIfEmpty(e.From), nilIfEmpty(e.To)
			element["route"], element["start"], element["end"] = string(e.Route), string(e.Start), string(e.End)
			element["text_size"] = e.TextSizeOf()
			if e.FromSide != "" {
				element["from_side"] = string(e.FromSide)
			}
			if e.ToSide != "" {
				element["to_side"] = string(e.ToSide)
			}
			lineOutput(element, e)
		case domain.KindFrame:
			element["text_size"] = e.TextSizeOf()
			if e.Slide != 0 {
				element["slide"] = e.Slide
			}
			lineOutput(element, e)
		case domain.KindCard:
			target := usecase.Output{"kind": string(e.Target.Kind), "id": e.Target.ID.String()}
			if e.Target.Anchor != "" {
				target["anchor"] = e.Target.Anchor
			}
			element["target"] = target
		case domain.KindStroke:
			element["pen"], element["points"] = string(e.Pen), FlatPoints(e.Points)
			lineOutput(element, e)
		case domain.KindLink:
			element["url"] = e.URL
		case domain.KindImage:
			element["media_id"], element["rotation"] = e.Media.String(), e.Rotation
		case domain.KindFile:
			element["media_id"] = e.Media.String()
		case domain.KindTable:
			element["text_size"], element["text_align"] = e.TextSizeOf(), string(e.TextAlignOf())
			element["rows"], element["cols"], element["cells"], element["head"] = e.Rows, e.Cols, e.Cells, !e.NoHead
			if e.ColWidths != nil {
				element["col_widths"] = e.ColWidths
			}
		}
		out[i] = element
	}
	return out
}

// lineOutput writes the line of a shape, a connector, a stroke and a frame.
func lineOutput(element usecase.Output, e domain.Element) {
	style := e.StrokeStyle
	if style == "" {
		style = domain.StrokeSolid
	}
	element["stroke_width"], element["stroke_style"] = string(e.StrokeWidthOf()), string(style)
}

func fillOf(e domain.Element) domain.Fill {
	if e.Fill == "" {
		return domain.FillSolid
	}
	return e.Fill
}

// FlatPoints are a stroke's points as the contract carries them: x and y after each other.
func FlatPoints(points []domain.Point) []float64 {
	out := make([]float64, 0, 2*len(points))
	for _, point := range points {
		out = append(out, point.X, point.Y)
	}
	return out
}

func nilIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// sceneOf reads the `elements` field of an input: absent is nil, anything else is judged whole
// (domain.CheckScene).
func (s Studio) sceneOf(in usecase.Input) (*domain.Scene, error) {
	raw, present := in["elements"]
	if !present || raw == nil {
		return nil, nil
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, malformed("/elements")
	}
	scene := domain.Scene{Elements: make([]domain.Element, 0, len(list))}
	if len(list) > domain.MaxElements {
		return nil, shared.ErrValidation.WithDetail("whiteboards.too_many_elements").
			WithParams(map[string]string{"maximum": strconv.Itoa(domain.MaxElements)}).
			WithFields(shared.FieldError{Path: "/elements", Code: "whiteboards.too_many_elements"})
	}
	for i, item := range list {
		element, err := elementOf(item, "/elements/"+strconv.Itoa(i))
		if err != nil {
			return nil, err
		}
		scene.Elements = append(scene.Elements, element)
	}
	checked, err := domain.CheckScene(scene, s.Text)
	if err != nil {
		return nil, err
	}
	return &checked, nil
}

func elementOf(raw any, path string) (domain.Element, error) {
	fields, ok := raw.(map[string]any)
	if !ok {
		return domain.Element{}, malformed(path)
	}
	text := func(name string) string { value, _ := fields[name].(string); return value }
	number := func(name string) (float64, error) {
		switch value := fields[name].(type) {
		case nil:
			return 0, nil
		case float64:
			return value, nil
		case int:
			return float64(value), nil
		case int64:
			return float64(value), nil
		}
		return 0, malformed(path + "/" + name)
	}
	element := domain.Element{
		ID: text("id"), Kind: domain.Kind(text("kind")), Text: text("text"),
		Colour: shared.LabelToken(text("color_token")), Shape: domain.Shape(text("shape")),
		From: text("from"), To: text("to"), Route: domain.Route(text("route")),
		Start: domain.Head(text("start")), End: domain.Head(text("end")),
		Pen: domain.Pen(text("pen")), URL: text("url"), Group: text("group"),
		StrokeColour: shared.LabelToken(text("stroke_token")), StrokeWidth: domain.StrokeWidth(text("stroke_width")),
		StrokeStyle: domain.StrokeStyle(text("stroke_style")), Fill: domain.Fill(text("fill")),
		TextAlign: domain.Align(text("text_align")), FromSide: domain.Side(text("from_side")), ToSide: domain.Side(text("to_side")),
	}
	element.Locked, _ = fields["locked"].(bool)
	// A table has a head row unless it says it has none.
	if head, ok := fields["head"].(bool); ok && !head {
		element.NoHead = true
	}
	if err := secondMembersOf(fields, path, &element); err != nil {
		return domain.Element{}, err
	}
	if raw := text("media_id"); raw != "" {
		id, err := shared.ParseID(raw)
		if err != nil {
			return domain.Element{}, malformed(path + "/media_id")
		}
		element.Media = id
	}
	if raw := text("covered_by"); raw != "" {
		id, err := shared.ParseID(raw)
		if err != nil {
			return domain.Element{}, malformed(path + "/covered_by")
		}
		element.CoveredBy = id
	}
	if raw, present := fields["points"]; present && raw != nil {
		list, ok := raw.([]any)
		if !ok || len(list)%2 != 0 || len(list) > 2*domain.MaxStrokePoints {
			return domain.Element{}, malformed(path + "/points")
		}
		element.Points = make([]domain.Point, 0, len(list)/2)
		for i := 0; i < len(list); i += 2 {
			x, okX := asNumber(list[i])
			y, okY := asNumber(list[i+1])
			if !okX || !okY {
				return domain.Element{}, malformed(path + "/points")
			}
			element.Points = append(element.Points, domain.Point{X: x, Y: y})
		}
	}
	var err error
	for _, member := range []struct {
		name string
		into *float64
	}{{"x", &element.X}, {"y", &element.Y}, {"width", &element.Width}, {"height", &element.Height}, {"rotation", &element.Rotation}} {
		if *member.into, err = number(member.name); err != nil {
			return domain.Element{}, err
		}
	}
	if target, ok := fields["target"].(map[string]any); ok {
		kind, _ := target["kind"].(string)
		raw, _ := target["id"].(string)
		id, err := shared.ParseID(raw)
		if err != nil {
			return domain.Element{}, shared.ErrValidation.WithDetail("whiteboards.card_target_malformed").
				WithFields(shared.FieldError{Path: path + "/target", Code: "whiteboards.card_target_malformed"})
		}
		anchor, _ := target["anchor"].(string)
		element.Target = reference.Reference{Kind: reference.Kind(kind), ID: id, Anchor: anchor}
	}
	return element, nil
}

// secondMembersOf reads the whole numbers and the grid of version 2. On a kind that carries the
// member, a number that is not whole, or a zero where zero is not absent, is refused as the domain
// refuses it, at the member's path; on any other kind it is not read, so it is cleared (§2.3).
func secondMembersOf(fields map[string]any, path string, element *domain.Element) error {
	for _, member := range []struct {
		name    string
		into    *int
		refuse  func(string) *shared.Error
		carried bool
	}{
		{"text_size", &element.TextSize, domain.TextSizeInvalid, element.Kind.CarriesTextSize()},
		{"slide", &element.Slide, domain.SlideInvalid, element.Kind == domain.KindFrame},
		{"rows", &element.Rows, domain.TableShapeInvalid, element.Kind == domain.KindTable},
		{"cols", &element.Cols, domain.TableShapeInvalid, element.Kind == domain.KindTable},
	} {
		raw, present := fields[member.name]
		if !member.carried || !present || raw == nil {
			continue
		}
		value, ok := asNumber(raw)
		if !ok || value != math.Trunc(value) || value < 1 || value > math.MaxInt32 {
			return member.refuse(path + "/" + member.name)
		}
		*member.into = int(value)
	}
	if raw, present := fields["cells"]; present && raw != nil {
		rows, ok := raw.([]any)
		if !ok {
			return malformed(path + "/cells")
		}
		element.Cells = make([][]string, len(rows))
		for r, row := range rows {
			cells, ok := row.([]any)
			if !ok {
				return malformed(path + "/cells")
			}
			element.Cells[r] = make([]string, len(cells))
			for c, cell := range cells {
				if element.Cells[r][c], ok = cell.(string); !ok {
					return malformed(path + "/cells")
				}
			}
		}
	}
	if raw, present := fields["col_widths"]; present && raw != nil {
		widths, ok := raw.([]any)
		if !ok {
			return malformed(path + "/col_widths")
		}
		element.ColWidths = make([]float64, len(widths))
		for i, width := range widths {
			if element.ColWidths[i], ok = asNumber(width); !ok {
				return malformed(path + "/col_widths")
			}
		}
	}
	return nil
}

func asNumber(raw any) (float64, bool) {
	switch value := raw.(type) {
	case float64:
		return value, true
	case int:
		return float64(value), true
	case int64:
		return float64(value), true
	}
	return 0, false
}

func malformed(path string) error {
	return shared.ErrValidation.WithDetail("whiteboards.elements_malformed").
		WithFields(shared.FieldError{Path: path, Code: "whiteboards.elements_malformed"})
}

// elementsField declares the scene on every door that writes one.
var elementsField = usecase.Field{
	Name: "elements", Kind: usecase.KindList,
	Description: "The board's objects in drawing order, the last on top: sticky notes, shapes, text, " +
		"connectors, frames, cards of entries, pages and boards, freehand strokes, web links, pictures, files and " +
		"tables (schema WhiteboardElement). Sent whole; at most 5000, and at most 4 MiB as stored.",
}

// sceneVersionField declares the version of the scene a door writes.
var sceneVersionField = usecase.Field{
	Name: "scene_version", Kind: usecase.KindInt,
	Description: "The version of the scene the client writes, 1 or 2; 1 when not sent. Version 2 adds tables, " +
		"outlines, heads, lines, rotation, text sizes and cards of pages and boards.",
}

// sceneVersionOf reads the version a door names: 1 when absent, and only 1 or 2.
func sceneVersionOf(in usecase.Input) (int, error) {
	switch version := in.Int("scene_version"); version {
	case 0, 1:
		return 1, nil
	case 2:
		return 2, nil
	}
	return 0, shared.ErrValidation.WithDetail("usecase.field_not_in_enum").WithFields(shared.FieldError{
		Path: "/scene_version", Code: "usecase.field_not_in_enum", Params: map[string]string{"allowed": "1, 2"},
	})
}

// exportDescriptor is descriptor for the export: exporting is the base's, so no product refuses
// it (P-03); it keeps its permissions.
func exportDescriptor(d usecase.Descriptor) usecase.Descriptor {
	d = descriptor(d)
	d.Module = ""
	return d
}

// descriptor fills what every board use case declares the same way.
func descriptor(d usecase.Descriptor) usecase.Descriptor {
	d.Module = module.Whiteboard
	if d.Activity.Exempt == "" && d.Activity.Verb == "" {
		d.Activity = usecase.ActivityDeclaration{Exempt: boardsExempt}
	}
	return d
}
