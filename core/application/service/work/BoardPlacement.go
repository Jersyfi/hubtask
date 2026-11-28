// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"math"
	"slices"
	"time"

	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

// boardPlacementBatch is how many entries one run of the job places, in one transaction.
const boardPlacementBatch = 500

// BoardPlacement places the entries of a board's new level once a structure write changed it
// (application.md §2.2): the former level's entries leave the columns, the new level's stand in
// the column of their status or of their completion. Up to InlineUpTo entries it runs in the
// write's own transaction; above, the write marks the ladder `board_placing` and a job of
// queue.KindBoardPlacement places a batch per run, the last clearing the mark. Unwired, a change
// of the board level places nothing, as before.
type BoardPlacement struct {
	Boards    Boards
	Structure StructureResolver
	Items     repository.ItemBatch
	Events    outbox.Events
	Changes   changelog.ChangeLog
	HLC       clock.HLCSource
	IDs       clock.IDGenerator
	Jobs      queue.Queue
	// InlineUpTo is how many entries the write places itself; zero is domain.MaxRelevelSync.
	InlineUpTo int
	// Batch is how many entries a run of the job places; zero is boardPlacementBatch.
	Batch int
}

// Wired reports whether the build places a board's new level.
func (p BoardPlacement) Wired() bool {
	return p.Boards.Wired() && p.Boards.Statuses != nil && p.Structure.Wired() && p.Jobs != nil
}

// boardsBefore answers the boards a structure write at the layer reaches - the collection itself,
// a hub's or the workspace's collections with a column - each with its board level before the
// write, as stored. Nil where the write leaves the ladders alone.
func (p BoardPlacement) boardsBefore(
	ctx context.Context, reading *layerReading, layer domain.Container, moved []domain.StructureSetting,
) (map[shared.ID]string, []domain.Container, error) {
	if !p.Wired() || !slices.Contains(moved, domain.SettingLevels) {
		return nil, nil, nil
	}
	var boards []domain.Container
	if layer.Type == domain.ContainerCollection {
		columns, err := p.Boards.Buckets.List(ctx, layer.ID)
		if err != nil || len(columns) == 0 {
			return nil, nil, err
		}
		boards = []domain.Container{layer}
	} else {
		var err error
		if boards, err = p.Structure.Structures.Boards(ctx, layer.ID); err != nil {
			return nil, nil, err
		}
	}
	levels, err := p.levelsOf(ctx, reading, boards, layer)
	return levels, boards, err
}

// levelsOf answers each board's level, as stored, under the layers the reading holds; the board
// that is the layer itself is read as given.
func (p BoardPlacement) levelsOf(
	ctx context.Context, reading *layerReading, boards []domain.Container, layer domain.Container,
) (map[shared.ID]string, error) {
	base, err := p.Boards.Ladders.For(ctx, domain.Container{})
	if err != nil {
		return nil, err
	}
	bound, err := reading.Bound(ctx)
	if err != nil {
		return nil, err
	}
	levels := make(map[shared.ID]string, len(boards))
	for _, board := range boards {
		if board.ID == layer.ID {
			board = layer
		}
		effective, err := reading.Of(ctx, board)
		if err != nil {
			return nil, err
		}
		levels[board.ID] = domain.StoredLevel(base.WithLadder(effective.Values.Levels, bound.Rank()).BoardLevel())
	}
	return levels, nil
}

// boardMove is what a structure write owes the boards whose level it changed.
type boardMove struct {
	collections []shared.ID
	// queued is true where the entries are more than the write places itself.
	queued bool
}

// changed answers the boards whose level the write moves, read after the layer, and whether a
// job places them.
func (p BoardPlacement) changed(
	ctx context.Context, reading *layerReading, boards []domain.Container, before map[shared.ID]string,
	layer domain.Container,
) (boardMove, error) {
	if len(boards) == 0 {
		return boardMove{}, nil
	}
	after, err := p.levelsOf(ctx, reading, boards, layer)
	if err != nil {
		return boardMove{}, err
	}
	var move boardMove
	reached := 0
	for _, board := range boards {
		from, to := before[board.ID], after[board.ID]
		if from == to {
			continue
		}
		move.collections = append(move.collections, board.ID)
		for level, placed := range map[string]bool{from: true, to: false} {
			cells, err := p.Boards.Statuses.Cells(ctx, board.ID, level)
			if err != nil {
				return boardMove{}, err
			}
			for _, cell := range cells {
				if !placed || !cell.BucketID.IsZero() {
					reached += cell.Count
				}
			}
		}
	}
	move.queued = reached > p.inlineUpTo()
	return move, nil
}

// inlineUpTo is how many entries a write places itself.
func (p BoardPlacement) inlineUpTo() int {
	if p.InlineUpTo <= 0 {
		return domain.MaxRelevelSync
	}
	return p.InlineUpTo
}

// settle places the boards inline, or queues the job that does; it answers the job queued.
func (p BoardPlacement) settle(
	ctx context.Context, actor appshared.ActorContext, layer shared.ID, move boardMove, now time.Time,
) (shared.ID, error) {
	if len(move.collections) == 0 {
		return "", nil
	}
	if !move.queued {
		_, err := p.place(ctx, actor, move.collections, math.MaxInt, now)
		return "", err
	}
	return p.Jobs.Enqueue(ctx, queue.BoardPlacement(actor.TenantID, layer, move.collections))
}

// BoardPlacementCommand is one run of the job: the layer whose ladder carries the mark - zero for
// the workspace - and the boards it places.
type BoardPlacementCommand struct {
	Layer       shared.ID
	Collections []shared.ID
}

// Run places one batch and answers whether the boards are all placed; the last run clears the
// mark. Inside the caller's transaction: the job runner's, so a run that fails leaves nothing and
// the next attempt starts where the last committed run ended.
func (p BoardPlacement) Run(ctx context.Context, actor appshared.ActorContext, cmd BoardPlacementCommand, now time.Time) (bool, error) {
	size := p.Batch
	if size <= 0 {
		size = boardPlacementBatch
	}
	used, err := p.place(ctx, actor, cmd.Collections, size, now)
	if err != nil || used >= size {
		return false, err
	}
	return true, p.unmark(ctx, actor, cmd.Layer, cmd.Collections, now)
}

// place moves at most budget entries of the boards toward their level and answers how many it
// moved: first out of the columns of every other level, then into the column of the status, then
// of the completion. What moved no longer matches its statement, so the next call goes on.
func (p BoardPlacement) place(ctx context.Context, actor appshared.ActorContext, collections []shared.ID, budget int, now time.Time) (int, error) {
	size := p.Batch
	if size <= 0 {
		size = boardPlacementBatch
	}
	used := 0
	for _, collection := range collections {
		board, err := p.Boards.Of(ctx, collection)
		if err != nil {
			return used, err
		}
		if len(board.Columns) == 0 {
			continue
		}
		steps := []func(limit int) ([]repository.MovedEntry, shared.ID, error){
			func(limit int) ([]repository.MovedEntry, shared.ID, error) {
				moved, err := p.Boards.Statuses.ClearBoardColumns(ctx, collection, board.Level, limit, now)
				return moved, "", err
			},
		}
		for _, row := range board.Mapping {
			steps = append(steps, func(limit int) ([]repository.MovedEntry, shared.ID, error) {
				moved, err := p.Boards.Statuses.PlaceByStatusBatch(ctx, collection, board.Level, row.Status, row.BucketID, limit, now)
				return moved, row.BucketID, err
			})
		}
		done, _ := board.DoneColumn()
		first, _ := board.FirstColumn()
		for _, put := range []struct {
			completed bool
			column    shared.ID
		}{{true, done.ID}, {false, first.ID}} {
			if put.column.IsZero() {
				continue
			}
			steps = append(steps, func(limit int) ([]repository.MovedEntry, shared.ID, error) {
				moved, err := p.Boards.Statuses.PlaceUnplacedBatch(ctx, collection, board.Level, put.completed, put.column, limit, now)
				return moved, put.column, err
			})
		}
		for _, step := range steps {
			for used < budget {
				limit := min(size, budget-used)
				moved, column, err := step(limit)
				if err != nil {
					return used, err
				}
				if err := p.announce(ctx, actor, collection, moved, column, now); err != nil {
					return used, err
				}
				used += len(moved)
				if len(moved) < limit {
					break
				}
			}
			if used >= budget {
				return used, nil
			}
		}
	}
	return used, nil
}

// announce tells what each moved entry's column became: `item.updated` with
// `change_set.bucket_id`, and the change for offline clients.
func (p BoardPlacement) announce(
	ctx context.Context, actor appshared.ActorContext, collection shared.ID, moved []repository.MovedEntry,
	column shared.ID, now time.Time,
) error {
	if len(moved) == 0 {
		return nil
	}
	ids := make([]shared.ID, 0, len(moved))
	left := make(map[shared.ID]shared.ID, len(moved))
	for _, entry := range moved {
		ids = append(ids, entry.ID)
		left[entry.ID] = entry.From
	}
	items, err := p.Items.FindMany(ctx, ids)
	if err != nil {
		return err
	}
	for _, item := range items {
		announcement, err := event.NewItemUpdated(p.IDs.NewID(), item, []domain.FieldChange{{
			Field: domain.FieldBucketID, From: left[item.ID].String(), To: column.String(),
		}}, event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
		if err != nil {
			return err
		}
		if err := p.Events.Append(ctx, announcement); err != nil {
			return err
		}
		if err := p.Changes.Record(ctx, changelog.Change{
			TenantID: actor.TenantID, Entity: itemTarget, EntityID: item.ID, Op: changelog.Upsert,
			ContainerID: collection, ActorID: actor.AccountID, HLC: p.HLC.Next(),
			Field:   domain.FieldBucketID,
			Payload: map[string]any{domain.FieldBucketID: idOrNil(column), "version": item.Version},
		}); err != nil {
			return err
		}
	}
	return nil
}

// unmark clears the layer's `board_placing` and tells offline clients the structure of the layer
// and of each board it placed. A layer gone since, or one a later write already cleared, is left.
func (p BoardPlacement) unmark(
	ctx context.Context, actor appshared.ActorContext, layer shared.ID, collections []shared.ID, now time.Time,
) error {
	structures := p.Structure.Structures
	reached := slices.Clone(collections)
	if layer.IsZero() {
		workspace, version, err := structures.Workspace(ctx, repository.LayerExclusive)
		if err != nil || !workspace.Layer.Values.BoardPlacing {
			return err
		}
		workspace.Layer.Values.BoardPlacing = false
		if err := structures.SetWorkspace(ctx, workspace, version, now); err != nil {
			return err
		}
	} else {
		container, err := p.Structure.Containers.Find(ctx, layer)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return nil
			}
			return err
		}
		if !container.Structure.Values.BoardPlacing {
			return nil
		}
		updated := container
		updated.Structure.Values.BoardPlacing = false
		updated.UpdatedAt = now
		if err := structures.SetContainerStructure(ctx, updated, container.Version); err != nil {
			return err
		}
		if !slices.Contains(reached, layer) {
			reached = append(reached, layer)
		}
	}
	reading := p.Structure.within(repository.LayerRead)
	for _, id := range reached {
		container, err := p.Structure.Containers.Find(ctx, id)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			return err
		}
		effective, err := reading.Of(ctx, container)
		if err != nil {
			return err
		}
		if err := recordStructure(ctx, p.Changes, p.HLC, container, actor, effective); err != nil {
			return err
		}
	}
	return nil
}

// boardMoveAudit is what the structure's audit entry says of the boards it moved: how many, and
// whether a job places them. Counts only (rule 10).
func boardMoveAudit(move boardMove) []audit.Change {
	if len(move.collections) == 0 {
		return nil
	}
	placing := "INLINE"
	if move.queued {
		placing = "QUEUED"
	}
	return []audit.Change{
		{Field: "boards_moved", Classification: audit.Open, From: 0, To: len(move.collections)},
		{Field: "board_placement", Classification: audit.Open, To: placing},
	}
}

// boardJobOutput adds the job placing the boards to a structure write's answer: the REST door
// answers 202 with it (board_placement_queued).
func boardJobOutput(out map[string]any, job shared.ID) {
	if job.IsZero() {
		return
	}
	out["board_placement_queued"] = true
	out["job_id"] = job.String()
}
