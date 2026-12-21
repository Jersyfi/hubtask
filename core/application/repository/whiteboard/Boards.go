// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package whiteboard is the storage port of the whiteboard module's boards (M4). Every method runs
// inside the caller's transaction, under the tenant it names (rule 3); another workspace's board is
// not found.
package whiteboard

import (
	"context"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
)

// BoardFile is a file placed on a board as the native file names it: its name, its type and its
// size, never its bytes.
type BoardFile struct {
	MediaID     shared.ID
	Name        string
	ContentType string
	ByteSize    int64
}

// Summary is a board without its scene, as a list or a reference shows it.
type Summary struct {
	Board    whiteboard.Board
	Elements int
}

// Pointing is a board that points at an object, with how it draws it.
type Pointing struct {
	ID       shared.ID
	HubID    shared.ID
	Title    string
	Strength string
}

// VersionRow is a version as a history lists it: without its scene.
type VersionRow struct {
	Seq             int
	Title           string
	AuthorID        shared.ID
	Name            string
	BeforeRestoreOf int
	CreatedAt       time.Time
	Elements        int
}

// VersionMark is what naming a version changes: its name where Name is set (empty takes it away),
// and the version brought back right after it was kept where BeforeRestoreOf is above zero.
type VersionMark struct {
	Name            *string
	BeforeRestoreOf int
}

// Sibling is a page or a board standing directly under one parent of a hub's content tree.
type Sibling struct {
	ID       shared.ID
	OrderKey string
	IsBoard  bool
}

// Contents answers what a board's place is judged against: the pages and boards of a hub's
// content tree (UC-CNV-10). Outside the trash throughout.
type Contents interface {
	// ParentHub answers the hub of a page; shared.ErrNotFound when there is none outside the trash.
	ParentHub(ctx context.Context, pageID shared.ID) (shared.ID, error)
	// Siblings answers the pages and keyed boards directly under parent (zero: the top), in order.
	Siblings(ctx context.Context, hubID, parent shared.ID) ([]Sibling, error)
	// Under answers the boards directly under any of these pages, in tree order.
	Under(ctx context.Context, pageIDs []shared.ID) ([]shared.ID, error)
}

// Boards stores boards.
type Boards interface {
	Insert(ctx context.Context, board whiteboard.Board) error
	// Find answers a board, trashed ones included.
	Find(ctx context.Context, id shared.ID) (whiteboard.Board, error)
	FindForUpdate(ctx context.Context, id shared.ID) (whiteboard.Board, error)
	// Update writes a board at the version expected; another version is a conflict.
	Update(ctx context.Context, board whiteboard.Board, expected int) error
	// MoveToHub writes the board's hub and place, optimistically as Update does.
	MoveToHub(ctx context.Context, board whiteboard.Board, expected int) error
	// List answers a hub's boards without their scenes, the trashed ones or the others, the last
	// changed first, after the board after names when it is not zero.
	List(ctx context.Context, hubID shared.ID, trashed bool, after shared.ID, limit int) ([]Summary, error)
	// Tree answers a hub's boards outside the trash in the content tree's order (UC-CNV-10): by
	// parent page, the top first, then by order key; at most limit.
	Tree(ctx context.Context, hubID shared.ID, limit int) ([]Summary, error)
	// Count answers how many boards a hub holds outside the trash; it holds the hub's ceiling to
	// the end of the transaction, so two creates count in turn.
	Count(ctx context.Context, hubID shared.ID) (int, error)
	// Referencing answers the boards that point at an object, at most limit.
	Referencing(ctx context.Context, targetKind string, targetID shared.ID, limit int) ([]Pointing, error)
	// Summaries answers the boards of these identifiers that are not trashed.
	Summaries(ctx context.Context, ids []shared.ID) ([]Summary, error)
	// LastVersion answers a board's newest version; found false when it has none.
	LastVersion(ctx context.Context, boardID shared.ID) (whiteboard.Version, bool, error)
	InsertVersion(ctx context.Context, version whiteboard.Version) error
	// FoldVersion rewrites a version's state in place: a save of the same drawing session.
	FoldVersion(ctx context.Context, version whiteboard.Version) error
	// NameVersion changes a version's name and its mark as kept before a restore, each only where
	// given, and answers the name it holds then.
	NameVersion(ctx context.Context, boardID shared.ID, seq int, mark VersionMark) (string, error)
	// Versions answers a board's history newest first, before a place (0 for the newest).
	Versions(ctx context.Context, boardID shared.ID, before, limit int) ([]VersionRow, error)
	Version(ctx context.Context, boardID shared.ID, seq int) (whiteboard.Version, error)
	// AttachMedia places a media object on a board (UC-CNV-08); placing it twice is once.
	AttachMedia(ctx context.Context, boardID, mediaID shared.ID) error
	// HoldsMedia answers whether a board holds a media object already: placing it again is a retry.
	HoldsMedia(ctx context.Context, boardID, mediaID shared.ID) (bool, error)
	CountMedia(ctx context.Context, boardID shared.ID) (int, error)
	// PlacedMedia answers the media a board holds, for a save that places what its objects name.
	PlacedMedia(ctx context.Context, boardID shared.ID) ([]shared.ID, error)
	// Files answers the files placed on a board, by identifier, with what the native file names of
	// each; a deleted file is left out.
	Files(ctx context.Context, boardID shared.ID) ([]BoardFile, error)
	// InsertComment, FindComment, Comments and UpdateComment keep a board's comments (UC-CNV-09);
	// Comments answers them oldest first, UpdateComment writes at the version expected.
	InsertComment(ctx context.Context, comment whiteboard.Comment) error
	FindComment(ctx context.Context, id shared.ID) (whiteboard.Comment, error)
	Comments(ctx context.Context, boardID shared.ID, limit int) ([]whiteboard.Comment, error)
	UpdateComment(ctx context.Context, comment whiteboard.Comment, expected int) error
}
