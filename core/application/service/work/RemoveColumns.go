// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"strconv"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
)

const (
	RemoveColumnsName = "RemoveColumns"

	// ColumnsRemovedAction is the audit code of a list's columns taken off.
	ColumnsRemovedAction audit.Action = "board.columns_removed"
)

// RemoveColumns takes a list's columns off, the done column last (application.md §2.7): the
// entries stand in no column and keep their completion and status, and the views stay.
type RemoveColumns struct {
	Columns  BucketWriter
	Workflow WorkflowGate
}

// Execute takes the collection's columns off and answers the collection.
func (h RemoveColumns) Execute(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) (domain.Container, error) {
	return h.Columns.changeColumns(ctx, actor, collectionID, ColumnsRemovedAction, h.Workflow,
		func(ctx context.Context, collection domain.Container, board domain.Board, now time.Time) error {
			if len(board.Columns) == 0 {
				return shared.ErrConflict.WithDetail("board.no_columns")
			}
			removed, moved, err := h.remove(ctx, actor, collection, board, now)
			if err != nil {
				return err
			}
			return recordColumnsAudit(ctx, h.Columns, actor, ColumnsRemovedAction, collection.ID, now,
				audit.Change{Field: "columns_removed", Classification: audit.Open, To: strconv.Itoa(removed)},
				audit.Change{Field: "entries_unplaced", Classification: audit.Open, To: strconv.Itoa(moved)},
			)
		})
}

// remove deletes the board's columns, the done column last, and answers how many columns it
// removed and how many entries left them.
func (h RemoveColumns) remove(
	ctx context.Context, actor appshared.ActorContext, collection domain.Container, board domain.Board, now time.Time,
) (int, int, error) {
	w := h.Columns
	ordered := make([]domain.Bucket, 0, len(board.Columns))
	var done []domain.Bucket
	for _, column := range board.Columns {
		if column.IsDoneBucket {
			done = append(done, column)
			continue
		}
		ordered = append(ordered, column)
	}
	removed, unplaced := 0, 0
	for _, column := range append(ordered, done...) {
		deleted, changes, err := column.Deleted(now)
		if err != nil || len(changes) == 0 {
			return removed, unplaced, err
		}
		moved, err := w.Buckets.MoveItems(ctx, column.ID, "", now)
		if err != nil {
			return removed, unplaced, err
		}
		if err := w.Buckets.SetDeleted(ctx, deleted, column.Version); err != nil {
			return removed, unplaced, err
		}
		deleted.Version = column.Version + 1
		announcement, err := event.NewBucketDeleted(w.IDs.NewID(), deleted, "", moved,
			event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
		if err != nil {
			return removed, unplaced, err
		}
		if err := w.Events.Append(ctx, announcement); err != nil {
			return removed, unplaced, err
		}
		if err := (DeleteBucket{Writer: w}).recordChange(ctx, deleted, collection, actor); err != nil {
			return removed, unplaced, err
		}
		removed++
		unplaced += moved
	}
	return removed, unplaced, nil
}

// Descriptor is the catalogue entry.
func (h RemoveColumns) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       RemoveColumnsName,
		Permission: service.PermissionStructure,
		Summary: "Takes a list's columns off, the done column last; every entry stands in no column " +
			"and keeps its completion and its status. The collection's views and saved views stay as " +
			"they are. Refused while a workflow runs for tasks there (board.workflow_runs) and where " +
			"the collection has no columns (board.no_columns).",
		SideEffects: "Deletes the columns, takes the entries out of them, announces each column's " +
			"deletion, records them for offline clients and writes an audit entry with the counts.",
		TokenScope: bucketsWrite,
		Input: []usecase.Field{
			{Name: "collection_id", Kind: usecase.KindID, Required: true, Description: "The collection."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ColumnsRemovedAction, TargetType: containerTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{
			Exempt: "a collection's columns are its structure; an entry taken out of a column keeps its " +
				"completion and status, and the column's deletion is recorded for offline clients.",
		},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			collectionID, err := in.ID("collection_id")
			if err != nil {
				return nil, err
			}
			collection, err := h.Execute(ctx, actor, collectionID)
			if err != nil {
				return nil, err
			}
			return containerOutput(collection), nil
		}),
	}
}
