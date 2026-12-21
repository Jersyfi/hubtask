// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"

	"github.com/jackc/pgx/v5/pgtype"

	repository "github.com/Jersyfi/hubtask/core/application/repository/whiteboard"
	"github.com/Jersyfi/hubtask/core/domain/model/reference"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// WhiteboardRepository stores the whiteboard module's boards and their history (migrations 0240,
// 0241), through the unit of work's transaction (rule 3).
type WhiteboardRepository struct{}

// NewWhiteboardRepository answers the store.
func NewWhiteboardRepository() WhiteboardRepository { return WhiteboardRepository{} }

var _ repository.Boards = WhiteboardRepository{}

func boardFailed(what string, err error) error {
	return shared.ErrUnavailable.WithDetail("postgres.query_failed").WithCause(fmt.Errorf("%s: %w", what, err))
}

// sceneElement is an object as the `scene` column stores it: the contract's shape (schema
// WhiteboardElement), which the triggers of migrations 0240 and 0469 read for `kind`, `text`,
// `cells` and `target`. A member of version 2 is left out where it holds its absent value, so a
// scene of version 1 is stored byte for byte as before.
type sceneElement struct {
	ID         string       `json:"id"`
	Kind       string       `json:"kind"`
	X          float64      `json:"x"`
	Y          float64      `json:"y"`
	Width      float64      `json:"width"`
	Height     float64      `json:"height"`
	Text       string       `json:"text,omitempty"`
	ColorToken string       `json:"color_token,omitempty"`
	Shape      string       `json:"shape,omitempty"`
	From       string       `json:"from,omitempty"`
	To         string       `json:"to,omitempty"`
	Route      string       `json:"route,omitempty"`
	Start      string       `json:"start,omitempty"`
	End        string       `json:"end,omitempty"`
	Target     *sceneTarget `json:"target,omitempty"`
	Locked     bool         `json:"locked,omitempty"`
	Points     []float64    `json:"points,omitempty"`
	Pen        string       `json:"pen,omitempty"`
	URL        string       `json:"url,omitempty"`
	Group      string       `json:"group,omitempty"`
	MediaID    string       `json:"media_id,omitempty"`

	StrokeToken string     `json:"stroke_token,omitempty"`
	StrokeWidth string     `json:"stroke_width,omitempty"`
	StrokeStyle string     `json:"stroke_style,omitempty"`
	Fill        string     `json:"fill,omitempty"`
	Rotation    float64    `json:"rotation,omitempty"`
	TextSize    int        `json:"text_size,omitempty"`
	TextAlign   string     `json:"text_align,omitempty"`
	FromSide    string     `json:"from_side,omitempty"`
	ToSide      string     `json:"to_side,omitempty"`
	Rows        int        `json:"rows,omitempty"`
	Cols        int        `json:"cols,omitempty"`
	Cells       [][]string `json:"cells,omitempty"`
	ColWidths   []float64  `json:"col_widths,omitempty"`
	Head        *bool      `json:"head,omitempty"`
	Slide       int        `json:"slide,omitempty"`
	CoveredBy   string     `json:"covered_by,omitempty"`
}

type sceneTarget struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Anchor string `json:"anchor,omitempty"`
}

// noHead is how a table without a head row is stored; a table with one leaves `head` out.
var noHead = false

// EncodeScene is the scene as the column and the archive store it.
func EncodeScene(scene whiteboard.Scene) ([]byte, error) {
	out := make([]sceneElement, len(scene.Elements))
	for i, e := range scene.Elements {
		out[i] = sceneElement{
			ID: e.ID, Kind: string(e.Kind), X: e.X, Y: e.Y, Width: e.Width, Height: e.Height, Text: e.Text,
			ColorToken: string(e.Colour), Shape: string(e.Shape), From: e.From, To: e.To, Route: string(e.Route),
			Start: string(e.Start), End: string(e.End), Locked: e.Locked, Pen: string(e.Pen), URL: e.URL, Group: e.Group,
			MediaID: e.Media.String(), StrokeToken: string(e.StrokeColour), StrokeWidth: string(e.StrokeWidth),
			StrokeStyle: string(e.StrokeStyle), Fill: string(e.Fill), Rotation: e.Rotation, TextSize: e.TextSize,
			TextAlign: string(e.TextAlign), FromSide: string(e.FromSide), ToSide: string(e.ToSide), Rows: e.Rows, Cols: e.Cols,
			Cells: e.Cells, ColWidths: e.ColWidths, Slide: e.Slide, CoveredBy: e.CoveredBy.String(),
		}
		for _, point := range e.Points {
			out[i].Points = append(out[i].Points, point.X, point.Y)
		}
		if e.Kind == whiteboard.KindCard {
			out[i].Target = &sceneTarget{Kind: string(e.Target.Kind), ID: e.Target.ID.String(), Anchor: e.Target.Anchor}
		}
		if e.NoHead {
			out[i].Head = &noHead
		}
	}
	return json.Marshal(out)
}

// WhiteboardSceneSizer measures a scene as the column stores it, so the limit of a board's size
// is held on exactly what is written.
type WhiteboardSceneSizer struct{}

// Bytes answers the stored form's length.
func (WhiteboardSceneSizer) Bytes(scene whiteboard.Scene) (int, error) {
	raw, err := EncodeScene(scene)
	return len(raw), err
}

// DecodeScene reads a stored scene.
func DecodeScene(raw []byte) (whiteboard.Scene, error) {
	var stored []sceneElement
	if err := json.Unmarshal(raw, &stored); err != nil {
		return whiteboard.Scene{}, shared.ErrInternal.WithDetail("postgres.scene_unreadable").WithCause(err)
	}
	scene := whiteboard.Scene{Elements: make([]whiteboard.Element, len(stored))}
	for i, e := range stored {
		scene.Elements[i] = whiteboard.Element{
			ID: e.ID, Kind: whiteboard.Kind(e.Kind), X: e.X, Y: e.Y, Width: e.Width, Height: e.Height, Text: e.Text,
			Colour: shared.LabelToken(e.ColorToken), Shape: whiteboard.Shape(e.Shape), From: e.From, To: e.To,
			Route: whiteboard.Route(e.Route), Start: whiteboard.Head(e.Start), End: whiteboard.Head(e.End), Locked: e.Locked,
			Pen: whiteboard.Pen(e.Pen), URL: e.URL, Group: e.Group, Media: shared.ID(e.MediaID),
			StrokeColour: shared.LabelToken(e.StrokeToken), StrokeWidth: whiteboard.StrokeWidth(e.StrokeWidth),
			StrokeStyle: whiteboard.StrokeStyle(e.StrokeStyle), Fill: whiteboard.Fill(e.Fill), Rotation: e.Rotation,
			TextSize: e.TextSize, TextAlign: whiteboard.Align(e.TextAlign), FromSide: whiteboard.Side(e.FromSide),
			ToSide: whiteboard.Side(e.ToSide), Rows: e.Rows, Cols: e.Cols, Cells: e.Cells, ColWidths: e.ColWidths,
			NoHead: e.Head != nil && !*e.Head, Slide: e.Slide, CoveredBy: shared.ID(e.CoveredBy),
		}
		for j := 0; j+1 < len(e.Points); j += 2 {
			scene.Elements[i].Points = append(scene.Elements[i].Points, whiteboard.Point{X: e.Points[j], Y: e.Points[j+1]})
		}
		if e.Target != nil {
			id, err := shared.ParseID(e.Target.ID)
			if err != nil {
				return whiteboard.Scene{}, shared.ErrInternal.WithDetail("postgres.scene_unreadable").WithCause(err)
			}
			scene.Elements[i].Target = reference.Reference{Kind: reference.Kind(e.Target.Kind), ID: id, Anchor: e.Target.Anchor}
		}
	}
	return scene, nil
}

// Insert writes a new board.
func (WhiteboardRepository) Insert(ctx context.Context, board whiteboard.Board) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	ids, err := pageUUIDs(board.ID, board.HubID, board.CreatedBy)
	if err != nil {
		return err
	}
	scene, err := EncodeScene(board.Scene)
	if err != nil {
		return boardFailed("encoding the scene", err)
	}
	parent, err := optionalUUID(board.ParentPageID)
	if err != nil {
		return err
	}
	if err := queries.InsertWhiteboard(ctx, sqlc.InsertWhiteboardParams{
		ID: ids[0], HubID: ids[1], Title: board.Title, Scene: scene, CreatedBy: ids[2], At: timestampOf(board.CreatedAt),
		ParentPageID: parent, OrderKey: optionalText(board.OrderKey), Background: string(board.Background),
		BackgroundColor: string(board.BackgroundColor),
	}); err != nil {
		return boardFailed("writing the board", err)
	}
	return nil
}

// Find answers a board, trashed ones included.
func (WhiteboardRepository) Find(ctx context.Context, id shared.ID) (whiteboard.Board, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return whiteboard.Board{}, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return whiteboard.Board{}, shared.ErrNotFound.WithDetail("whiteboards.not_found")
	}
	row, err := queries.FindWhiteboard(ctx, key)
	if err != nil {
		return whiteboard.Board{}, boardReadError(err)
	}
	return boardFrom(row)
}

// FindForUpdate answers a board and locks it.
func (WhiteboardRepository) FindForUpdate(ctx context.Context, id shared.ID) (whiteboard.Board, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return whiteboard.Board{}, err
	}
	key, err := uuidOf(id)
	if err != nil {
		return whiteboard.Board{}, shared.ErrNotFound.WithDetail("whiteboards.not_found")
	}
	row, err := queries.FindWhiteboardForUpdate(ctx, key)
	if err != nil {
		return whiteboard.Board{}, boardReadError(err)
	}
	return boardFrom(sqlc.FindWhiteboardRow(row))
}

// Update writes a board at the version expected.
func (WhiteboardRepository) Update(ctx context.Context, board whiteboard.Board, expected int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	ids, err := pageUUIDs(board.ID, board.UpdatedBy)
	if err != nil {
		return err
	}
	scene, err := EncodeScene(board.Scene)
	if err != nil {
		return boardFailed("encoding the scene", err)
	}
	parent, err := optionalUUID(board.ParentPageID)
	if err != nil {
		return err
	}
	rows, err := queries.UpdateWhiteboard(ctx, sqlc.UpdateWhiteboardParams{
		ParentPageID: parent, OrderKey: optionalText(board.OrderKey),
		Title: board.Title, Scene: scene, Background: string(board.Background), BackgroundColor: string(board.BackgroundColor), DeletedAt: optionalTimestamp(board.DeletedAt), UpdatedBy: ids[1],
		UpdatedAt: timestampOf(board.UpdatedAt), ID: ids[0], DeletedByType: optionalText(string(board.DeletedByKind)),
		ExpectedVersion: int32(expected), //nolint:gosec // a row's version
	})
	if err != nil {
		return boardFailed("writing the board", err)
	}
	if rows == 0 {
		return shared.ErrVersionConflict.WithDetail("whiteboards.version_conflict")
	}
	return nil
}

// MoveToHub writes the board's hub and place at the version expected.
func (WhiteboardRepository) MoveToHub(ctx context.Context, board whiteboard.Board, expected int) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	ids, err := pageUUIDs(board.ID, board.HubID, board.UpdatedBy)
	if err != nil {
		return err
	}
	parent, err := optionalUUID(board.ParentPageID)
	if err != nil {
		return err
	}
	rows, err := queries.MoveWhiteboardToHub(ctx, sqlc.MoveWhiteboardToHubParams{
		ID: ids[0], HubID: ids[1], UpdatedBy: ids[2], ParentPageID: parent, OrderKey: optionalText(board.OrderKey),
		UpdatedAt: timestampOf(board.UpdatedAt), ExpectedVersion: int32(expected), //nolint:gosec // a row's version
	})
	if err != nil {
		return boardFailed("moving the board to another hub", err)
	}
	if rows == 0 {
		return shared.ErrVersionConflict.WithDetail("whiteboards.version_conflict")
	}
	return nil
}

// List answers a hub's boards without their scenes.
func (WhiteboardRepository) List(ctx context.Context, hubID shared.ID, trashed bool, after shared.ID, limit int) ([]repository.Summary, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	hub, err := uuidOf(hubID)
	if err != nil {
		return nil, err
	}
	cursor, err := optionalUUID(after)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListHubWhiteboards(ctx, sqlc.ListHubWhiteboardsParams{
		HubID: hub, Trashed: trashed, After: cursor, Batch: int32(limit), //nolint:gosec // bounded by whiteboard.MaxBoardsPerHub
	})
	if err != nil {
		return nil, boardFailed("listing the boards", err)
	}
	return mapRows(rows, func(row sqlc.ListHubWhiteboardsRow) (repository.Summary, error) {
		board, err := boardFrom(sqlc.FindWhiteboardRow{
			ID: row.ID, HubID: row.HubID, Title: row.Title, Scene: []byte("[]"), DeletedAt: row.DeletedAt,
			CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedBy: row.UpdatedBy, UpdatedAt: row.UpdatedAt,
			Version: row.Version, ParentPageID: row.ParentPageID, OrderKey: row.OrderKey, Background: row.Background,
			BackgroundColor: row.BackgroundColor,
		})
		return repository.Summary{Board: board, Elements: int(row.Elements)}, err
	})
}

// Tree answers a hub's boards outside the trash in the content tree's order, at most limit.
func (WhiteboardRepository) Tree(ctx context.Context, hubID shared.ID, limit int) ([]repository.Summary, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	hub, err := uuidOf(hubID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListHubWhiteboardsTree(ctx, sqlc.ListHubWhiteboardsTreeParams{
		HubID: hub, Batch: int32(limit), //nolint:gosec // bounded by whiteboard.MaxBoardsPerHub
	})
	if err != nil {
		return nil, boardFailed("listing the boards in tree order", err)
	}
	return mapRows(rows, func(row sqlc.ListHubWhiteboardsTreeRow) (repository.Summary, error) {
		board, err := boardFrom(sqlc.FindWhiteboardRow{
			ID: row.ID, HubID: row.HubID, Title: row.Title, Scene: []byte("[]"), DeletedAt: row.DeletedAt,
			CreatedBy: row.CreatedBy, CreatedAt: row.CreatedAt, UpdatedBy: row.UpdatedBy, UpdatedAt: row.UpdatedAt,
			Version: row.Version, ParentPageID: row.ParentPageID, OrderKey: row.OrderKey, Background: row.Background,
			BackgroundColor: row.BackgroundColor,
		})
		return repository.Summary{Board: board, Elements: int(row.Elements)}, err
	})
}

// Count answers how many boards a hub holds outside the trash, under the hub's ceiling lock held
// to the end of the transaction.
func (WhiteboardRepository) Count(ctx context.Context, hubID shared.ID) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	hub, err := uuidOf(hubID)
	if err != nil {
		return 0, err
	}
	if err := queries.LockHubWhiteboards(ctx, hub); err != nil {
		return 0, boardFailed("locking the hub's boards", err)
	}
	count, err := queries.CountHubWhiteboards(ctx, hub)
	if err != nil {
		return 0, boardFailed("counting the boards", err)
	}
	return int(count), nil
}

// Referencing answers the boards that point at an object.
func (WhiteboardRepository) Referencing(ctx context.Context, targetKind string, targetID shared.ID, limit int) ([]repository.Pointing, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	target, err := uuidOf(targetID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.WhiteboardsReferencing(ctx, sqlc.WhiteboardsReferencingParams{
		TargetKind: targetKind, TargetID: target, Batch: int32(limit), //nolint:gosec // bounded by the caller
	})
	if err != nil {
		return nil, boardFailed("reading the boards pointing at an object", err)
	}
	return mapRows(rows, func(row sqlc.WhiteboardsReferencingRow) (repository.Pointing, error) {
		ids, err := pageIDs(row.ID, row.HubID)
		if err != nil {
			return repository.Pointing{}, err
		}
		return repository.Pointing{ID: ids[0], HubID: ids[1], Title: row.Title, Strength: row.Strength}, nil
	})
}

// Summaries answers the boards of these identifiers that are not trashed.
func (WhiteboardRepository) Summaries(ctx context.Context, ids []shared.ID) ([]repository.Summary, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := pageUUIDs(ids...)
	if err != nil {
		return nil, err
	}
	rows, err := queries.WhiteboardsByID(ctx, keys)
	if err != nil {
		return nil, boardFailed("reading the boards", err)
	}
	return mapRows(rows, func(row sqlc.WhiteboardsByIDRow) (repository.Summary, error) {
		ids, err := pageIDs(row.ID, row.HubID)
		if err != nil {
			return repository.Summary{}, err
		}
		return repository.Summary{Board: whiteboard.Board{ID: ids[0], HubID: ids[1], Title: row.Title}, Elements: int(row.Elements)}, nil
	})
}

func boardReadError(err error) error {
	if IsNoRows(err) {
		return shared.ErrNotFound.WithDetail("whiteboards.not_found")
	}
	return boardFailed("reading the board", err)
}

func boardFrom(row sqlc.FindWhiteboardRow) (whiteboard.Board, error) {
	ids, err := pageIDs(row.ID, row.HubID, row.CreatedBy, row.UpdatedBy)
	if err != nil {
		return whiteboard.Board{}, err
	}
	scene, err := DecodeScene(row.Scene)
	if err != nil {
		return whiteboard.Board{}, err
	}
	var parent shared.ID
	if row.ParentPageID.Valid {
		if parent, err = idFrom(row.ParentPageID); err != nil {
			return whiteboard.Board{}, err
		}
	}
	return whiteboard.Board{
		ParentPageID: parent, OrderKey: stringFrom(row.OrderKey),
		ID: ids[0], HubID: ids[1], Title: row.Title, Scene: scene, DeletedAt: optionalTime(row.DeletedAt),
		CreatedBy: ids[2], CreatedAt: timeFrom(row.CreatedAt), UpdatedBy: ids[3], UpdatedAt: timeFrom(row.UpdatedAt),
		Version: int(row.Version), Background: whiteboard.Background(row.Background),
		BackgroundColor: whiteboard.BackgroundColor(row.BackgroundColor),
	}, nil
}

// LastVersion answers a board's newest version.
func (WhiteboardRepository) LastVersion(ctx context.Context, boardID shared.ID) (whiteboard.Version, bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return whiteboard.Version{}, false, err
	}
	key, err := uuidOf(boardID)
	if err != nil {
		return whiteboard.Version{}, false, err
	}
	row, err := queries.LastWhiteboardVersion(ctx, key)
	if IsNoRows(err) {
		return whiteboard.Version{}, false, nil
	}
	if err != nil {
		return whiteboard.Version{}, false, boardFailed("reading the last version", err)
	}
	version, err := boardVersionFrom(boardID, sqlc.FindWhiteboardVersionRow(row))
	return version, err == nil, err
}

// InsertVersion writes a new version.
func (WhiteboardRepository) InsertVersion(ctx context.Context, version whiteboard.Version) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	board, author, scene, err := versionParts(version)
	if err != nil {
		return err
	}
	if err := queries.InsertWhiteboardVersion(ctx, sqlc.InsertWhiteboardVersionParams{
		WhiteboardID: board, Seq: int32(version.Seq), Title: version.Title, Scene: scene, //nolint:gosec // a version's place
		AuthorID: author, At: timestampOf(version.CreatedAt),
	}); err != nil {
		return boardFailed("writing the version", err)
	}
	return nil
}

// FoldVersion rewrites a version's state in place.
func (WhiteboardRepository) FoldVersion(ctx context.Context, version whiteboard.Version) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	board, author, scene, err := versionParts(version)
	if err != nil {
		return err
	}
	if err := queries.FoldWhiteboardVersion(ctx, sqlc.FoldWhiteboardVersionParams{
		Title: version.Title, Scene: scene, AuthorID: author, At: timestampOf(version.CreatedAt),
		WhiteboardID: board, Seq: int32(version.Seq), //nolint:gosec // a version's place
	}); err != nil {
		return boardFailed("folding the version", err)
	}
	return nil
}

// NameVersion changes a version's name and its mark as kept before a restore, each only where given.
func (WhiteboardRepository) NameVersion(ctx context.Context, boardID shared.ID, seq int, mark repository.VersionMark) (string, error) {
	place, err := boardVersionSeq(seq)
	if err != nil {
		return "", err
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return "", err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return "", err
	}
	params := sqlc.NameWhiteboardVersionParams{WhiteboardID: board, Seq: place, Name: mark.Name}
	if mark.BeforeRestoreOf > 0 {
		marker, err := boardVersionSeq(mark.BeforeRestoreOf)
		if err != nil {
			return "", err
		}
		params.BeforeRestoreOf = &marker
	}
	name, err := queries.NameWhiteboardVersion(ctx, params)
	if IsNoRows(err) {
		return "", shared.ErrNotFound.WithDetail("whiteboards.version_not_found")
	}
	if err != nil {
		return "", boardFailed("naming the version", err)
	}
	return name, nil
}

// Versions answers a board's history newest first, before a place (0 for the newest).
func (WhiteboardRepository) Versions(ctx context.Context, boardID shared.ID, before, limit int) ([]repository.VersionRow, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return nil, err
	}
	// A place past the column is past every version: the newest on.
	cursor, err := boardVersionSeq(before)
	if err != nil {
		cursor = 0
	}
	rows, err := queries.ListWhiteboardVersions(ctx, sqlc.ListWhiteboardVersionsParams{
		WhiteboardID: board, Before: cursor, Batch: int32(limit), //nolint:gosec // bounded by the use case
	})
	if err != nil {
		return nil, boardFailed("listing the versions", err)
	}
	return mapRows(rows, func(row sqlc.ListWhiteboardVersionsRow) (repository.VersionRow, error) {
		author, err := optionalID(row.AuthorID)
		return repository.VersionRow{
			Seq: int(row.Seq), Title: row.Title, AuthorID: author, Name: row.Name, BeforeRestoreOf: int(row.BeforeRestoreOf),
			CreatedAt: timeFrom(row.CreatedAt), Elements: int(row.Elements),
		}, err
	})
}

// boardVersionSeq is a version's place as its column holds it. A place outside it is no version:
// converted, 2^32 + 1 would wrap onto version 1.
func boardVersionSeq(seq int) (int32, error) {
	if seq < 1 || seq > math.MaxInt32 {
		return 0, shared.ErrNotFound.WithDetail("whiteboards.version_not_found")
	}
	return int32(seq), nil
}

// Version answers one version with its scene.
func (WhiteboardRepository) Version(ctx context.Context, boardID shared.ID, seq int) (whiteboard.Version, error) {
	place, err := boardVersionSeq(seq)
	if err != nil {
		return whiteboard.Version{}, err
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return whiteboard.Version{}, err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return whiteboard.Version{}, shared.ErrNotFound.WithDetail("whiteboards.version_not_found")
	}
	row, err := queries.FindWhiteboardVersion(ctx, sqlc.FindWhiteboardVersionParams{WhiteboardID: board, Seq: place})
	if IsNoRows(err) {
		return whiteboard.Version{}, shared.ErrNotFound.WithDetail("whiteboards.version_not_found")
	}
	if err != nil {
		return whiteboard.Version{}, boardFailed("reading the version", err)
	}
	return boardVersionFrom(boardID, row)
}

func versionParts(version whiteboard.Version) (board, author pgtype.UUID, scene []byte, err error) {
	if board, err = uuidOf(version.BoardID); err != nil {
		return board, author, nil, err
	}
	if author, err = optionalUUID(version.AuthorID); err != nil {
		return board, author, nil, err
	}
	if scene, err = EncodeScene(version.Scene); err != nil {
		return board, author, nil, boardFailed("encoding the scene", err)
	}
	return board, author, scene, nil
}

func boardVersionFrom(boardID shared.ID, row sqlc.FindWhiteboardVersionRow) (whiteboard.Version, error) {
	author, err := optionalID(row.AuthorID)
	if err != nil {
		return whiteboard.Version{}, err
	}
	scene, err := DecodeScene(row.Scene)
	if err != nil {
		return whiteboard.Version{}, err
	}
	return whiteboard.Version{
		BoardID: boardID, Seq: int(row.Seq), Title: row.Title, Scene: scene, AuthorID: author, Name: row.Name,
		BeforeRestoreOf: int(row.BeforeRestoreOf), CreatedAt: timeFrom(row.CreatedAt),
	}, nil
}

// AttachMedia places a media object on a board; placing it twice is once.
func (WhiteboardRepository) AttachMedia(ctx context.Context, boardID, mediaID shared.ID) error {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return err
	}
	object, err := uuidOf(mediaID)
	if err != nil {
		return err
	}
	if err := queries.AttachWhiteboardMedia(ctx, sqlc.AttachWhiteboardMediaParams{WhiteboardID: board, MediaID: object}); err != nil {
		return boardFailed("placing a file", err)
	}
	return nil
}

// HoldsMedia answers whether a board holds a media object already.
func (WhiteboardRepository) HoldsMedia(ctx context.Context, boardID, mediaID shared.ID) (bool, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return false, err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return false, err
	}
	object, err := uuidOf(mediaID)
	if err != nil {
		return false, err
	}
	held, err := queries.WhiteboardHoldsMedia(ctx, sqlc.WhiteboardHoldsMediaParams{WhiteboardID: board, MediaID: object})
	if err != nil {
		return false, boardFailed("reading the files", err)
	}
	return held, nil
}

// PlacedMedia answers the media a board holds.
func (WhiteboardRepository) PlacedMedia(ctx context.Context, boardID shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.PlacedBoardMedia(ctx, board)
	if err != nil {
		return nil, boardFailed("reading the placed files", err)
	}
	out := make([]shared.ID, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row)
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

// Files answers the files placed on a board with their names, types and sizes.
func (WhiteboardRepository) Files(ctx context.Context, boardID shared.ID) ([]repository.BoardFile, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return nil, err
	}
	rows, err := queries.ListBoardFiles(ctx, board)
	if err != nil {
		return nil, boardFailed("reading the board's files", err)
	}
	out := make([]repository.BoardFile, 0, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		file := repository.BoardFile{MediaID: id, ContentType: row.MimeType, ByteSize: row.ByteSize}
		if row.FileName != nil {
			file.Name = *row.FileName
		}
		out = append(out, file)
	}
	return out, nil
}

// CountMedia answers how many media objects a board holds.
func (WhiteboardRepository) CountMedia(ctx context.Context, boardID shared.ID) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	board, err := uuidOf(boardID)
	if err != nil {
		return 0, err
	}
	count, err := queries.CountWhiteboardMedia(ctx, board)
	if err != nil {
		return 0, boardFailed("counting the files", err)
	}
	return int(count), nil
}

var _ repository.Contents = WhiteboardRepository{}

// ParentHub answers the hub of a page outside the trash.
func (WhiteboardRepository) ParentHub(ctx context.Context, pageID shared.ID) (shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return "", err
	}
	key, err := uuidOf(pageID)
	if err != nil {
		return "", shared.ErrNotFound.WithDetail("pages.not_found")
	}
	hub, err := queries.WhiteboardParentPage(ctx, key)
	if err != nil {
		if IsNoRows(err) {
			return "", shared.ErrNotFound.WithDetail("pages.not_found")
		}
		return "", boardFailed("reading the parent page", err)
	}
	return idFrom(hub)
}

// Siblings answers the pages and keyed boards directly under parent, merged in key order.
func (WhiteboardRepository) Siblings(ctx context.Context, hubID, parent shared.ID) ([]repository.Sibling, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	hub, err := uuidOf(hubID)
	if err != nil {
		return nil, err
	}
	under, err := optionalUUID(parent)
	if err != nil {
		return nil, err
	}
	pages, err := queries.ContentSiblingPages(ctx, sqlc.ContentSiblingPagesParams{HubID: hub, ParentID: under})
	if err != nil {
		return nil, boardFailed("reading the sibling pages", err)
	}
	boards, err := queries.ContentSiblingWhiteboards(ctx, sqlc.ContentSiblingWhiteboardsParams{HubID: hub, ParentID: under})
	if err != nil {
		return nil, boardFailed("reading the sibling boards", err)
	}
	siblings := make([]repository.Sibling, 0, len(pages)+len(boards))
	for _, row := range pages {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		siblings = append(siblings, repository.Sibling{ID: id, OrderKey: row.OrderKey})
	}
	for _, row := range boards {
		id, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		siblings = append(siblings, repository.Sibling{ID: id, OrderKey: row.OrderKey, IsBoard: true})
	}
	sort.SliceStable(siblings, func(i, j int) bool {
		if siblings[i].OrderKey != siblings[j].OrderKey {
			return siblings[i].OrderKey < siblings[j].OrderKey
		}
		return siblings[i].ID < siblings[j].ID
	})
	return siblings, nil
}

// Under answers the boards directly under any of these pages, in tree order.
func (WhiteboardRepository) Under(ctx context.Context, pageIDs []shared.ID) ([]shared.ID, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	keys := make([]pgtype.UUID, 0, len(pageIDs))
	for _, id := range pageIDs {
		key, err := uuidOf(id)
		if err != nil {
			return nil, err
		}
		keys = append(keys, key)
	}
	rows, err := queries.WhiteboardsUnderPages(ctx, keys)
	if err != nil {
		return nil, boardFailed("reading the boards under pages", err)
	}
	return mapRows(rows, idFrom)
}
