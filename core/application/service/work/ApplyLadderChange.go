// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/queue"
)

// RemovedLevelHide is the choice of `removed_levels` that keeps a level's entries where they are.
const RemovedLevelHide = "HIDE"

// levelMoveBatch is how many entries one batch moves, in one statement.
const levelMoveBatch = 500

// ApplyLadderChange is what a structure write does with the entries of a level its ladder leaves
// out (L-8, application.md §2.2), inside that write and under its STRUCTURE check: Hide keeps them
// where they are, marked, and they reappear when the level is put back; Move to gives them the
// named level, judged first (service.Hierarchy.MoveLevel), so a refusal writes nothing. The moves
// run in batches inline up to InlineUpTo entries, above by a job of queue.KindLevelMove, which
// then places the boards the moves reach by their columns' rules. Unwired,
// every removed level is hidden and a Move to is refused as unwired.
type ApplyLadderChange struct {
	Ladders  Ladders
	Levels   repository.LevelEntries
	Items    repository.ItemBatch
	Events   outbox.Events
	Changes  changelog.ChangeLog
	HLC      clock.HLCSource
	IDs      clock.IDGenerator
	Activity ActivityJournal
	Jobs     queue.Queue
	// Placement places the boards a move by the job reaches, as the write places them after an
	// inline move.
	Placement BoardPlacement
	// InlineUpTo is how many entries the write moves itself; zero is domain.MaxRelevelSync.
	InlineUpTo int
	// Batch is how many entries one batch moves; zero is levelMoveBatch.
	Batch int
}

// Wired reports whether the build counts and moves a removed level's entries.
func (a ApplyLadderChange) Wired() bool {
	return a.Levels != nil && a.Ladders.Profiles != nil
}

func (a ApplyLadderChange) movesWired() bool {
	return a.Wired() && a.Items != nil && a.Events != nil && a.Changes != nil && a.HLC != nil &&
		a.IDs != nil && a.Activity.Entries != nil && a.Jobs != nil
}

// ladderStep is one collection a structure write reaches, with its ladder before and after.
type ladderStep struct {
	collection    shared.ID
	before, after []domain.Level
	// uncounted is a collection a preview's caller does not read: judged, but kept out of the
	// counts the preview answers (T-36).
	uncounted bool
}

// Relevel is one removed level's line of the preview: its live entries over the collections
// reached, how many have entries below, and the level they move to (empty for Hide).
type Relevel struct {
	From, To          string
	Entries, Children int
}

// levelMove is one collection's entries of one level taking another.
type levelMove struct {
	Collection shared.ID
	Shape      domain.ItemType
	From, To   string
	entries    int
	// board is a move into or out of the collection's board level, whose columns follow it.
	board bool
}

// ladderPlan is what a structure write owes the removed levels' entries.
type ladderPlan struct {
	relevel []Relevel
	moves   []levelMove
	hidden  int
	queued  bool
}

// plan reads the levels each step's ladder leaves out where entries stand, takes the choice
// removed names for each (Hide where none) and judges every Move to; it refuses as the write would.
func (a ApplyLadderChange) plan(
	ctx context.Context, rank domain.RankOrder, steps []ladderStep, removed map[string]string,
) (ladderPlan, error) {
	var plan ladderPlan
	if !a.Wired() {
		for from, to := range removed {
			if to != RemovedLevelHide {
				return plan, shared.ErrInternal.WithDetail("containers.structure_unwired").
					WithFields(shared.FieldError{Path: "/removed_levels/" + from, Code: "containers.structure_unwired"})
			}
		}
		return plan, nil
	}
	base, err := a.Ladders.For(ctx, domain.Container{})
	if err != nil {
		return plan, err
	}
	slices.SortFunc(steps, func(x, y ladderStep) int { return strings.Compare(x.collection.String(), y.collection.String()) })
	named := map[string]bool{}
	lines := map[string]*Relevel{}
	for _, step := range steps {
		before, after := base.WithLadder(step.before, rank), base.WithLadder(step.after, rank)
		var left []domain.Level
		for _, rung := range before.Ladder() {
			if _, kept := after.Rung(rung.Key); !kept {
				left = append(left, rung)
			}
		}
		if len(left) == 0 {
			continue
		}
		moves := map[string]string{}
		for _, rung := range left {
			if to, held := removed[rung.Key]; held {
				named[rung.Key] = true
				if to != RemovedLevelHide {
					moves[rung.Key] = to
				}
			}
		}
		counts, err := a.Levels.CountLevelInCollection(ctx, step.collection)
		if err != nil {
			return plan, err
		}
		for _, rung := range left {
			i := slices.IndexFunc(counts, func(c repository.LevelCount) bool { return c.Level == rung.Key && c.Shape == rung.Type })
			if i < 0 || counts[i].Entries == 0 {
				continue
			}
			if !step.uncounted {
				line, held := lines[rung.Key]
				if !held {
					line = &Relevel{From: rung.Key, To: moves[rung.Key]}
					lines[rung.Key] = line
				}
				line.Entries += counts[i].Entries
				line.Children += counts[i].WithChildren
			}
			to, moving := moves[rung.Key]
			if !moving {
				plan.hidden += counts[i].Entries
				continue
			}
			if !a.movesWired() {
				return plan, shared.ErrInternal.WithDetail("containers.structure_unwired")
			}
			links, err := a.Levels.LevelLinksInCollection(ctx, step.collection, rung.Type, rung.Key)
			if err != nil {
				return plan, err
			}
			landing, landed := []string{to}, []string{}
			for level, target := range moves {
				if target == to {
					landing, landed = append(landing, level), append(landed, level)
				}
			}
			if links.Run, err = a.Levels.LevelRunInCollection(ctx, step.collection, rung.Type, landing, landed); err != nil {
				return plan, err
			}
			if err := after.MoveLevel(rung.Key, to, rung.Type, links, moves); err != nil {
				return plan, err
			}
			plan.moves = append(plan.moves, levelMove{
				Collection: step.collection, Shape: rung.Type, From: rung.Key, To: to, entries: counts[i].Entries,
				board: before.BoardLevel() == rung.Key || after.BoardLevel() == to,
			})
		}
	}
	for from := range removed {
		if !named[from] {
			return plan, levelsUnknown("/removed_levels/"+from, from)
		}
	}
	for _, line := range lines {
		plan.relevel = append(plan.relevel, *line)
	}
	slices.SortFunc(plan.relevel, func(x, y Relevel) int { return strings.Compare(x.From, y.From) })
	inline := a.InlineUpTo
	if inline <= 0 {
		inline = domain.MaxRelevelSync
	}
	moving := 0
	for _, move := range plan.moves {
		moving += move.entries
	}
	plan.queued = moving > inline
	return plan, nil
}

// placesBoards reports whether the plan's job moves entries into or out of a board's level, so the
// boards stand without their columns until it ends: the write marks its ladder board_placing.
func (plan ladderPlan) placesBoards() bool {
	return plan.queued && slices.ContainsFunc(plan.moves, func(move levelMove) bool { return move.board })
}

// placeInline adds the boards an inline move reaches to what the write places itself; a queued
// move's job places them.
func (plan ladderPlan) placeInline(move boardMove, placement BoardPlacement) boardMove {
	if plan.queued || !placement.Wired() {
		return move
	}
	for _, step := range plan.moves {
		if step.board && !slices.Contains(move.collections, step.Collection) {
			move.collections = append(move.collections, step.Collection)
		}
	}
	return move
}

func levelsUnknown(path, key string) error {
	return shared.ErrValidation.WithDetail("levels.unknown").WithParams(map[string]string{"key": key}).
		WithFields(shared.FieldError{Path: path, Code: "levels.unknown", Params: map[string]string{"key": key}})
}

// settle does what a structure write owes the removed levels and the boards it moved, and answers
// the one job queued: where both are above the bound, the level move's job places the boards
// once its moves are done, so the answer's job reference names all the work left.
func (a ApplyLadderChange) settle(
	ctx context.Context, actor appshared.ActorContext, layer shared.ID, plan ladderPlan,
	move boardMove, placement BoardPlacement, now time.Time,
) (shared.ID, error) {
	if plan.queued && move.queued {
		return a.apply(ctx, actor, layer, plan, move.collections, now)
	}
	levelJob, err := a.apply(ctx, actor, layer, plan, nil, now)
	if err != nil {
		return "", err
	}
	boardJob, err := placement.settle(ctx, actor, layer, move, now)
	if err != nil || !boardJob.IsZero() {
		return boardJob, err
	}
	return levelJob, nil
}

// apply moves the plan's entries inline, or queues the job that does, with the boards it places
// afterwards; it answers the job queued.
func (a ApplyLadderChange) apply(
	ctx context.Context, actor appshared.ActorContext, layer shared.ID, plan ladderPlan, boards []shared.ID, now time.Time,
) (shared.ID, error) {
	if len(plan.moves) == 0 {
		return "", nil
	}
	if !plan.queued {
		_, err := a.move(ctx, actor, plan.moves, math.MaxInt, now)
		return "", err
	}
	moves := make([]queue.LevelMoveStep, 0, len(plan.moves))
	for _, move := range plan.moves {
		moves = append(moves, queue.LevelMoveStep{
			Collection: move.Collection, Shape: string(move.Shape), From: move.From, To: move.To, Board: move.board,
		})
	}
	return a.Jobs.Enqueue(ctx, queue.LevelMove(actor.TenantID, layer, moves, boards))
}

// LevelMoveCommand is one run of the job: the moves it goes on with, and the boards the write
// moved to another level, placed after them, with the layer whose board_placing the last run clears.
type LevelMoveCommand struct {
	Moves  []queue.LevelMoveStep
	Layer  shared.ID
	Boards []shared.ID
}

// Run moves one batch and answers whether every move is done; once they are, the runs place the
// boards the moves reach and those the write moved, as BoardPlacement places a write's, the last
// clearing the layer's board_placing. Inside the job runner's transaction:
// what a run moved or placed no longer matches, so the next one goes on where it ended.
func (a ApplyLadderChange) Run(ctx context.Context, actor appshared.ActorContext, cmd LevelMoveCommand, now time.Time) (bool, error) {
	moves := make([]levelMove, 0, len(cmd.Moves))
	boards := slices.Clone(cmd.Boards)
	ladders := map[shared.ID]service.Hierarchy{}
	for _, step := range cmd.Moves {
		asked, err := a.stillAsked(ctx, ladders, step)
		if err != nil {
			return false, err
		}
		if !asked {
			continue
		}
		moves = append(moves, levelMove{Collection: step.Collection, Shape: domain.ItemType(step.Shape), From: step.From, To: step.To})
		if step.Board && !slices.Contains(boards, step.Collection) {
			boards = append(boards, step.Collection)
		}
	}
	size := a.batch()
	used, err := a.move(ctx, actor, moves, size, now)
	if err != nil || used >= size {
		return false, err
	}
	if len(boards) == 0 || !a.Placement.Wired() {
		return true, nil
	}
	placed, err := a.Placement.place(ctx, actor, boards, size-used, now)
	if err != nil || placed >= size-used {
		return false, err
	}
	return true, a.Placement.unmark(ctx, actor, cmd.Layer, boards, now)
}

// stillAsked reads the collection's ladder as it stands now, once per run: a level put back since
// the write keeps its entries, and a target the ladder no longer offers takes none - a later
// change asks again with its own job. A collection gone since moves nothing.
func (a ApplyLadderChange) stillAsked(ctx context.Context, ladders map[shared.ID]service.Hierarchy, step queue.LevelMoveStep) (bool, error) {
	hierarchy, read := ladders[step.Collection]
	if !read {
		if !a.Ladders.Structure.Wired() {
			return true, nil
		}
		collection, err := a.Ladders.Structure.Containers.Find(ctx, step.Collection)
		if errors.Is(err, shared.ErrNotFound) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if hierarchy, err = a.Ladders.For(ctx, collection); err != nil {
			return false, err
		}
		ladders[step.Collection] = hierarchy
	}
	_, putBack := hierarchy.Rung(step.From)
	to, offered := hierarchy.Rung(step.To)
	return !putBack && offered && string(to.Type) == step.Shape, nil
}

func (a ApplyLadderChange) batch() int {
	if a.Batch <= 0 {
		return levelMoveBatch
	}
	return a.Batch
}

// move moves at most budget entries, batch by batch, and answers how many it moved.
func (a ApplyLadderChange) move(ctx context.Context, actor appshared.ActorContext, moves []levelMove, budget int, now time.Time) (int, error) {
	size := a.batch()
	used := 0
	for _, move := range moves {
		for used < budget {
			limit := min(size, budget-used)
			moved, err := a.Levels.MoveLevelEntries(ctx, move.Collection, move.Shape, move.From, move.To, limit, now)
			if err != nil {
				return used, err
			}
			if err := a.announce(ctx, actor, move, moved, now); err != nil {
				return used, err
			}
			used += len(moved)
			if len(moved) < limit {
				break
			}
		}
		if used >= budget {
			break
		}
	}
	return used, nil
}

// announce tells of each moved entry what ChangeEntryLevel tells of one: `item.updated` with
// `change_set.level`, the change for offline clients and the step in its history.
func (a ApplyLadderChange) announce(
	ctx context.Context, actor appshared.ActorContext, move levelMove, moved []shared.ID, now time.Time,
) error {
	if len(moved) == 0 {
		return nil
	}
	items, err := a.Items.FindMany(ctx, moved)
	if err != nil {
		return err
	}
	for _, item := range items {
		announcement, err := event.NewItemUpdated(a.IDs.NewID(), item,
			[]domain.FieldChange{{Field: domain.FieldLevel, From: move.From, To: move.To}},
			event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
		if err != nil {
			return err
		}
		if err := a.Events.Append(ctx, announcement); err != nil {
			return err
		}
		if err := a.Changes.Record(ctx, changelog.Change{
			TenantID: actor.TenantID, Entity: itemTarget, EntityID: item.ID, Op: changelog.Upsert,
			ContainerID: item.CollectionID, ActorID: actor.AccountID, HLC: a.HLC.Next(),
			Field:   domain.FieldLevel,
			Payload: map[string]any{domain.FieldLevel: move.To, "version": item.Version},
		}); err != nil {
			return err
		}
		if err := a.Activity.record(ctx, actor, item, activity.ItemLevelChanged, activity.ChangeSet(activity.Full,
			activity.Field{Name: "level", Detail: activity.WithValues, From: move.From, To: move.To},
		), now); err != nil {
			return err
		}
	}
	return nil
}

// ladderAudit is what the structure's audit entry says of the removed levels (the spec's
// structure.ladder_applied): how many entries moved and how many were hidden, and whether a job
// moves them. Counts only (rule 10).
func ladderAudit(plan ladderPlan) []audit.Change {
	if len(plan.relevel) == 0 {
		return nil
	}
	moved := 0
	for _, move := range plan.moves {
		moved += move.entries
	}
	placing := "INLINE"
	if plan.queued {
		placing = "QUEUED"
	}
	return []audit.Change{
		{Field: "ladder_applied.moved", Classification: audit.Open, From: 0, To: moved},
		{Field: "ladder_applied.hidden", Classification: audit.Open, From: 0, To: plan.hidden},
		{Field: "ladder_applied.placing", Classification: audit.Open, To: placing},
	}
}
