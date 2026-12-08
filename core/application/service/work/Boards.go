// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Boards reads a collection's board and keeps an entry's column agreeing with where it stands
// (domain-model.md §3.5a): without a workflow column and completion move together, under one the
// column follows the status. Every door that sets a column, a completion or a status asks it.
type Boards struct {
	Buckets repository.Buckets
	// Statuses is the column-status mapping; nil reads every status as *Ohne Spalte*'s.
	Statuses repository.BucketStatuses
	// Containers and Ladders read the collection's ladder for its board level (D-9); unwired,
	// the board stands on the system task.
	Containers repository.Containers
	Ladders    Ladders
}

// Wired reports whether the build reads boards; one without couples nothing.
func (b Boards) Wired() bool { return b.Buckets != nil }

// Of answers a collection's live columns and their mapping.
func (b Boards) Of(ctx context.Context, collectionID shared.ID) (domain.Board, error) {
	columns, err := b.Buckets.List(ctx, collectionID)
	if err != nil {
		return domain.Board{}, err
	}
	board := domain.Board{Columns: columns}
	if len(columns) == 0 {
		return board, nil
	}
	if board.Level, err = b.Level(ctx, collectionID); err != nil {
		return domain.Board{}, err
	}
	if b.Statuses != nil {
		if board.Mapping, err = b.Statuses.List(ctx, collectionID); err != nil {
			return domain.Board{}, err
		}
	}
	return board, nil
}

// Level answers the collection's board level as it is stored: empty for the system task.
func (b Boards) Level(ctx context.Context, collectionID shared.ID) (string, error) {
	if b.Containers == nil || b.Ladders.Profiles == nil {
		return "", nil
	}
	collection, err := b.Containers.Find(ctx, collectionID)
	if err != nil {
		return "", err
	}
	hierarchy, err := b.Ladders.For(ctx, collection)
	if err != nil {
		return "", err
	}
	return domain.StoredLevel(hierarchy.BoardLevel()), nil
}

// couple answers after with its column agreeing: under a workflow - the entry carries a status -
// the column showing the status, none for *Ohne Spalte*; without one Board.Coupled. An entry off
// the board level stands in no column (§3.5a).
func (b Boards) couple(ctx context.Context, before, after domain.WorkItem, by shared.ID, at time.Time) (domain.WorkItem, error) {
	if !b.Wired() || after.Type != domain.ItemTask {
		return after, nil
	}
	board, err := b.Of(ctx, after.CollectionID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	if len(board.Columns) == 0 || !board.Carries(after) {
		return after, nil
	}
	if after.Status != "" {
		after.BucketID, _ = board.ColumnOfStatus(after.Status)
		return after, nil
	}
	return board.Coupled(before, after, by, at), nil
}

// relevel answers after, the entry with its level changed, in the column Board.Relevelled puts it.
func (b Boards) relevel(ctx context.Context, before, after domain.WorkItem) (domain.WorkItem, error) {
	if !b.Wired() || after.Type != domain.ItemTask {
		return after, nil
	}
	board, err := b.Of(ctx, after.CollectionID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	return board.Relevelled(before, after), nil
}

// refuseColumnUnderWorkflow refuses setting a column by hand where a workflow decides it: the
// column follows the status, and a drop takes the step (UC-WRK-05, UC-FLW-06).
func refuseColumnUnderWorkflow(item domain.WorkItem, wanted shared.ID) error {
	if item.Status == "" || wanted == item.BucketID {
		return nil
	}
	return shared.ErrConflict.WithDetail("board.step_required").
		WithFields(shared.FieldError{Path: "/bucket_id", Code: "board.step_required"})
}
