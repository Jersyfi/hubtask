// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"time"

	metarepo "github.com/Jersyfi/hubtask/core/application/repository/meta"
	"github.com/Jersyfi/hubtask/core/application/repository/outbox"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
)

const (
	MoveWorkItemName    = "MoveWorkItem"
	ReorderWorkItemName = "ReorderWorkItem"

	// ItemMovedAction is the audit code for both operations. One code, because domain-model.md §4 gives
	// movement one event and an auditor asking "who moved this" means both - a reorder is recognisable in the
	// entry by the parent being unchanged (audit.md §2).
	ItemMovedAction audit.Action = "item.moved"
)

// PlacementWriter is what moving and reordering share.
//
// One dependency set held by both use cases, on the reasoning that keeps them one event type: a reorder is a
// move that keeps its parent. What differs is how much has to be rewritten, and that is one branch rather than
// two implementations.
type PlacementWriter struct {
	Items      repository.Items
	Buckets    repository.Buckets
	Containers repository.Containers
	Profiles   metarepo.CapabilityProfiles
	// Levels reads the levels of the entries below a moved one; unwired, a move to another place
	// does not check them.
	Levels repository.ItemLevels
	// Gate is what the entry's collection offers it: the refusal before a write of what it
	// hides, and the mark on the answer (domain-model.md §2).
	Gate EntryGate
	// Flow refuses an entry moved into a column past the first without its required fields, where
	// the destination applies that (FlowGate).
	Flow FlowGate
	// Workflow and Statuses settle the statuses of what moved into another collection: the
	// workflow in force there decides (WorkflowGate.Settle). Unwired, statuses stay as they were.
	Workflow WorkflowGate
	Statuses StatusMover
	// Completion reads the destination's board and writes the completion its column decides
	// (domain-model.md §3.5a); unwired boards leave an entry as it came.
	Completion CompletionWriter
	Authorizer Authorizer
	Events     outbox.Events
	Changes    changelog.ChangeLog
	Audit      audit.Sink
	Activity   ActivityJournal
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	IDs        clock.IDGenerator
	HLC        clock.HLCSource
}

// MoveWorkItem moves an item, and its subtree with it, to a new parent or a new collection.
type MoveWorkItem struct {
	Placement PlacementWriter
}

// ReorderWorkItem changes an item's rank among the items it already sits with.
type ReorderWorkItem struct {
	Placement PlacementWriter
}

// MoveWorkItemCommand is the input, typed.
type MoveWorkItemCommand struct {
	ItemID shared.ID
	// TargetParentID is the item to move under. Meaningful only together with ParentGiven: the zero value is
	// both "the top level" and "not asked for", and those are different requests.
	TargetParentID shared.ID
	// ParentGiven says the caller named a parent, null included. Without it, a request that omitted the field
	// entirely would be read as "move to the top level" - which is how an item ends up somewhere nobody asked
	// for.
	ParentGiven bool
	// TargetCollectionID may be omitted when a parent is given: an item's collection is the one its parent is
	// in, and making a client repeat it is making it possible to contradict.
	TargetCollectionID shared.ID
	// BeforeItemID is the sibling to land in front of at the destination. Empty appends.
	BeforeItemID shared.ID
	// OrderKey is the rank a device computed itself, between the neighbours it holds, in place of
	// naming one (offline-sync.md §4.2: the position is a key between neighbours, not an integer).
	// Empty means the server computes the key from BeforeItemID. Both is a contradiction.
	OrderKey string
	// TargetBucketID is the column of the destination's board to land in, meaningful only together
	// with BucketGiven: the zero value is both "no column" and "not asked for".
	TargetBucketID shared.ID
	BucketGiven    bool
	// TargetLevel is the level of the destination's ladder the moved entry stands on; empty keeps
	// its own where the destination holds it there, and takes the ladder's default otherwise.
	TargetLevel     string
	ExpectedVersion int
}

// ReorderWorkItemCommand is the input, typed.
type ReorderWorkItemCommand struct {
	ItemID       shared.ID
	BeforeItemID shared.ID
	// OrderKey is the rank the caller computed, MoveWorkItemCommand's field.
	OrderKey        string
	ExpectedVersion int
}

// MoveResult is what a move answers with: the item, and the references a change of collection could not carry
// over (I-W6).
type MoveResult struct {
	Item domain.WorkItem
	// SubtreeSize is how many rows moved, the item included. The event reports it so that a client knows how
	// much of its own copy to rewrite.
	SubtreeSize int
	// DroppedReferences is what the destination collection could not resolve: the labels of the
	// vocabulary the subtree left, and the columns of the board it was on (I-W6). Empty rather than
	// nil, and empty for every move within one collection - nothing there has to be resolved again.
	//
	// The members and the custom fields join it with the use cases that own them.
	DroppedReferences []domain.DroppedReference
}

// Execute moves the item and returns it.
func (h MoveWorkItem) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd MoveWorkItemCommand,
) (MoveResult, error) {
	if cmd.OrderKey != "" && !cmd.BeforeItemID.IsZero() {
		return MoveResult{}, shared.ErrValidation.
			WithDetail("items.reorder_ambiguous").
			WithFields(shared.FieldError{Path: "/order_key", Code: "items.reorder_ambiguous"})
	}
	if cmd.OrderKey != "" {
		if err := service.ValidOrderKey(cmd.OrderKey); err != nil {
			return MoveResult{}, err
		}
	}
	if cmd.ItemID.IsZero() {
		return MoveResult{}, itemIDRequired()
	}

	plan, err := h.Placement.plan(ctx, actor, cmd)
	if err != nil {
		return MoveResult{}, err
	}
	return h.Placement.perform(ctx, actor, plan, activity.ItemMoved)
}

// Execute reorders the item and returns it.
//
// A reorder is a move that keeps its parent, and it is expressed as exactly that: the same plan, with the
// destination read off the item rather than from the request. What it does not do is rewrite the subtree -
// nothing moved, so no path changed, and a statement over the subtree would spend a version on every
// descendant for no reason.
func (h ReorderWorkItem) Execute(
	ctx context.Context, actor appshared.ActorContext, cmd ReorderWorkItemCommand,
) (domain.WorkItem, error) {
	if cmd.ItemID.IsZero() {
		return domain.WorkItem{}, itemIDRequired()
	}

	if cmd.OrderKey != "" && !cmd.BeforeItemID.IsZero() {
		return domain.WorkItem{}, shared.ErrValidation.
			WithDetail("items.reorder_ambiguous").
			WithFields(shared.FieldError{Path: "/order_key", Code: "items.reorder_ambiguous"})
	}
	if cmd.OrderKey != "" {
		if err := service.ValidOrderKey(cmd.OrderKey); err != nil {
			return domain.WorkItem{}, err
		}
	}

	plan, err := h.Placement.plan(ctx, actor, MoveWorkItemCommand{
		ItemID:          cmd.ItemID,
		BeforeItemID:    cmd.BeforeItemID,
		OrderKey:        cmd.OrderKey,
		ExpectedVersion: cmd.ExpectedVersion,
	})
	if err != nil {
		return domain.WorkItem{}, err
	}

	result, err := h.Placement.perform(ctx, actor, plan, activity.ItemReordered)
	if err != nil {
		return domain.WorkItem{}, err
	}
	return result.Item, nil
}

func itemIDRequired() error {
	return shared.ErrValidation.
		WithDetail("items.item_id_required").
		WithFields(shared.FieldError{Path: "/item_id", Code: "items.item_id_required"})
}

// placement is a decided move: what is being moved, to where, and whether anything actually changes.
type placement struct {
	item   domain.WorkItem
	parent *domain.WorkItem
	// source and destination are the collections either side. Equal for a move within one collection, which
	// is the ordinary case.
	source      domain.Container
	destination domain.Container
	command     MoveWorkItemCommand
	// level is the level the moved entry stands on where it arrives, decided in the transaction.
	level string
}

// reparents reports whether the tree changes shape, as opposed to only the order changing. It is what decides
// whether the subtree's paths have to be rewritten at all.
func (p placement) reparents() bool {
	return p.item.ParentID != p.command.TargetParentID || p.source.ID != p.destination.ID ||
		(p.level != "" && p.level != p.item.EffectiveLevel())
}

// landedLevel is the level the moved entry stands on where it arrives, its own until decided.
func (p placement) landedLevel() string {
	if p.level != "" {
		return p.level
	}
	return p.item.EffectiveLevel()
}

// plan reads everything the move depends on and asks the permission questions.
//
// Read-only and outside the write transaction, because the answers are needed before the permission check and
// the permission check has to happen before the transaction: a refusal writes an audit entry, and an entry
// written inside the caller's transaction would be rolled back with the refusal (audit.md §7). Nothing read
// here is trusted afterwards - the state that decides the write is read again inside the transaction.
func (w PlacementWriter) plan(
	ctx context.Context, actor appshared.ActorContext, cmd MoveWorkItemCommand,
) (placement, error) {
	var plan placement

	err := w.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		plan, err = w.read(ctx, cmd)
		return err
	})
	if err != nil {
		return placement{}, err
	}

	// The destination first, because that is where the item ends up and the commoner refusal.
	if err := w.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionWriteItems,
		Path:       containerPath(plan.destination),
		Action:     ItemMovedAction,
		TokenScope: itemsWrite,
		TargetType: itemTarget,
		TargetID:   cmd.ItemID,
		On:         changing(plan.item),
	}); err != nil {
		return placement{}, err
	}

	// And the source, when the two differ. Moving an item out of a collection is a change to that collection
	// as much as to the destination, and a member of only the destination must not be able to reach into a
	// collection they cannot write to and take something out of it.
	if plan.source.ID != plan.destination.ID {
		if err := w.Authorizer.Authorize(ctx, actor, access.Request{
			Permission: service.PermissionWriteItems,
			Path:       containerPath(plan.source),
			Action:     ItemMovedAction,
			TokenScope: itemsWrite,
			TargetType: itemTarget,
			TargetID:   cmd.ItemID,
			On:         changing(plan.item),
		}); err != nil {
			return placement{}, err
		}
	}
	if cmd.TargetLevel != plan.item.EffectiveLevel() {
		if err := w.Gate.levelReleased(ctx, cmd.TargetLevel); err != nil {
			return placement{}, err
		}
	}
	return plan, nil
}

// read resolves the item, the destination parent and both collections.
func (w PlacementWriter) read(ctx context.Context, cmd MoveWorkItemCommand) (placement, error) {
	item, err := w.findItem(ctx, cmd.ItemID)
	if err != nil {
		return placement{}, err
	}

	source, err := findCollection(ctx, w.Containers, item.CollectionID)
	if err != nil {
		return placement{}, err
	}

	// What the caller asked for, resolved into a parent and a collection. Absent means unchanged, which is
	// what makes a reorder the same plan as a move.
	targetParentID := item.ParentID
	if cmd.ParentGiven {
		targetParentID = cmd.TargetParentID
	}

	var parent *domain.WorkItem
	if !targetParentID.IsZero() {
		found, err := findParentItem(ctx, w.Items, targetParentID)
		if err != nil {
			return placement{}, err
		}
		parent = &found
	}

	destination := source
	switch {
	case parent != nil:
		// The parent decides the collection. A client may name it as well, and it has to agree.
		if !cmd.TargetCollectionID.IsZero() && cmd.TargetCollectionID != parent.CollectionID {
			return placement{}, shared.ErrValidation.
				WithDetail("items.collection_contradicts_parent").
				WithParams(map[string]string{
					"collection_id": cmd.TargetCollectionID.String(),
					"parent_id":     parent.ID.String(),
				}).
				WithFields(shared.FieldError{
					Path: "/target_collection_id", Code: "items.collection_contradicts_parent",
				})
		}
		if parent.CollectionID != source.ID {
			if destination, err = findCollection(ctx, w.Containers, parent.CollectionID); err != nil {
				return placement{}, err
			}
		}
	case !cmd.TargetCollectionID.IsZero():
		// The top level of a named collection.
		if destination, err = findTargetCollection(ctx, w.Containers, cmd.TargetCollectionID); err != nil {
			return placement{}, err
		}
	case cmd.ParentGiven:
		// The top level, and no collection named. There is nothing to place the item against: it is leaving
		// its parent and the request does not say where to.
		return placement{}, shared.ErrValidation.
			WithDetail("items.collection_or_parent_required").
			WithFields(shared.FieldError{
				Path: "/target_collection_id", Code: "items.collection_or_parent_required",
			})
	}

	cmd.TargetParentID = targetParentID
	return placement{
		item: item, parent: parent, source: source, destination: destination, command: cmd,
	}, nil
}

// perform writes the move inside one transaction.
//
// The verb comes from the use case rather than from what the plan turns out to change. A move that
// happens to keep its parent is still somebody asking to move something, and a history that decided
// the word for itself would tell a reader something different from what they did.
func (w PlacementWriter) perform(
	ctx context.Context, actor appshared.ActorContext, plan placement, verb activity.Verb,
) (MoveResult, error) {
	var result MoveResult

	err := w.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		// One reading of the clock for the whole write, so the item and its subtree agree about when they
		// moved.
		now := w.Clock.Now()

		// Read again inside the transaction: everything the placement was decided from can have changed since,
		// and the cycle check in particular has to be true at the moment the rows are written.
		fresh, err := w.read(ctx, plan.command)
		if err != nil {
			return err
		}
		if err := fresh.destination.EnsureAcceptsItems(); err != nil {
			return err
		}
		if fresh.source.ID != fresh.destination.ID {
			if err := fresh.source.EnsureAcceptsItems(); err != nil {
				return err
			}
		}
		if fresh.item.IsTrashed() || fresh.item.IsArchived() {
			// I-W4: a trashed or archived item is not editable except through Restore or Unarchive.
			return notEditable(fresh.item)
		}

		hierarchy, err := w.hierarchy(ctx, fresh.destination)
		if err != nil {
			return err
		}
		// The destination decides: the entry has to land on a level it offers - which is also what
		// refuses reordering an entry of a hidden level - while what it carries is kept, marked
		// where the destination hides it (domain-model.md §2). An entry hidden where it is may be
		// moved to a place that shows it: that is the way out without flattening. Asked before the
		// ladder, so a hidden shape is answered as hidden rather than as a level none takes.
		offer, err := w.Gate.placing(ctx, fresh.destination, fresh.parent)
		if err != nil {
			return err
		}
		if err := offer.requireLevel(fresh.item.Type, "/target_parent_id"); err != nil {
			return err
		}
		spot, err := w.moveOn(ctx, hierarchy, &fresh)
		if err != nil {
			return err
		}
		if fresh.item.ParentID != fresh.command.TargetParentID {
			if err := w.Gate.admitsUnder(ctx, fresh.parent, fresh.item); err != nil {
				return err
			}
		}
		if fresh.destination.ID != fresh.source.ID {
			if err := offer.requireEntryType(fresh.item); err != nil {
				return err
			}
			if err := keepsHubTypes(ctx, w.Gate.EntryTypes, fresh.item, hubOf(fresh.source), hubOf(fresh.destination)); err != nil {
				return err
			}
		}

		if err := w.ensureBucketAt(ctx, fresh, spot, offer); err != nil {
			return err
		}

		orderKey, err := w.rankAt(ctx, fresh, spot)
		if err != nil {
			return err
		}

		// Off the hierarchy that was already built rather than through a second read of the
		// profiles: it is the same two queries, and asking twice inside one transaction for an
		// answer that cannot have changed is a round trip on every move.
		profile, err := hierarchy.Profile(fresh.item.Type)
		if err != nil {
			return err
		}

		result, err = w.write(ctx, actor, fresh, spot, orderKey, verb, profile, now)
		return err
	})
	if err != nil {
		return MoveResult{}, err
	}
	return result, nil
}

// ensureBucketAt refuses a column the destination cannot give the item.
//
// Two questions, and they are different: whether this type has a board at all - the capability
// matrix, where only a task does, because a board belongs to the collection and only the entries
// directly in it have a place on it - and whether the column is on the destination's board (I-W6).
// A named column is checked against the collection the item is moving *into*, not the one it is
// leaving, which is what makes "move it to the other board's Doing column" one operation.
func (w PlacementWriter) ensureBucketAt(
	ctx context.Context, plan placement, spot service.Placement, offer entryOffer,
) error {
	if !plan.command.BucketGiven || plan.command.TargetBucketID.IsZero() {
		// No column asked for, or the entry taken off the board. Neither needs the capability: an
		// entry that is on no board is the state a type without one is always in.
		return nil
	}

	profile, err := w.profileFor(ctx, plan.item.Type)
	if err != nil {
		return err
	}
	if err := offer.narrow(profile, plan.landedLevel()).Require(domain.CapabilityBucket, "/target_bucket_id"); err != nil {
		return err
	}
	if spot.Depth != 1 {
		// A board is the collection's, so only the entries directly in it have a place on it. The
		// capability above says the same thing about the type; this says it about where the entry
		// is landing, which is what a move can change without changing the type.
		return shared.ErrValidation.
			WithDetail("items.bucket_not_at_top_level").
			WithParams(map[string]string{"item_id": plan.item.ID.String()}).
			WithFields(shared.FieldError{
				Path: "/target_bucket_id", Code: "items.bucket_not_at_top_level",
			})
	}
	if err := ensureBucketOnBoard(ctx, w.Buckets, plan.destination.ID, plan.command.TargetBucketID); err != nil {
		return err
	}
	if plan.command.TargetBucketID == plan.item.BucketID && plan.destination.ID == plan.item.CollectionID {
		// Within its own column: the entry enters nothing.
		return nil
	}
	return w.Flow.ensureMayEnter(ctx, w.Gate.Structure, plan.destination, plan.item, plan.command.TargetBucketID)
}

// profileFor reads the capability profile in force for one type, through the hierarchy the move
// already builds - so that what a move permits and what a create permits are one answer.
func (w PlacementWriter) profileFor(
	ctx context.Context, itemType domain.ItemType,
) (domain.CapabilityProfile, error) {
	return profileOf(ctx, w.Profiles, itemType)
}

// rankAt works out the rank the item takes at its destination.
//
// The bounds come from the database and the key from the ordering service, which is what makes an insertion
// between two neighbours renumber nothing: a fractional index needs only the two keys either side
// (offline-sync.md §4.2).
func (w PlacementWriter) rankAt(
	ctx context.Context, plan placement, spot service.Placement,
) (string, error) {
	if plan.command.OrderKey != "" {
		// The device computed the rank between the neighbours it holds; validated at the door,
		// taken as it is here. Two devices that computed the same key sort by identifier, which
		// is the tie the scheme leaves to whoever reads the list (offline-sync.md §4.2).
		return plan.command.OrderKey, nil
	}

	level := repository.Level{CollectionID: plan.destination.ID, ParentID: spot.ParentID}

	previous, next, err := w.Items.Neighbours(ctx, level, plan.command.BeforeItemID, plan.item.ID)
	if err != nil {
		return "", err
	}
	if !plan.command.BeforeItemID.IsZero() && next == "" {
		// The sibling named is not at this level. Its own answer rather than a silent append: a client that
		// asked for a position and got the end of the list has been ignored.
		return "", shared.ErrValidation.
			WithDetail("items.before_item_not_in_level").
			WithParams(map[string]string{"before_item_id": plan.command.BeforeItemID.String()}).
			WithFields(shared.FieldError{
				Path: "/before_item_id", Code: "items.before_item_not_in_level",
			})
	}
	return service.OrderKeyBetween(previous, next)
}

// write stores the move and records what it owes: the event outwards, the change log for offline clients, and
// the audit entry - all inside the caller's transaction (test AT-5).
func (w PlacementWriter) write(
	ctx context.Context, actor appshared.ActorContext, plan placement,
	spot service.Placement, orderKey string, verb activity.Verb,
	profile domain.CapabilityProfile, now time.Time,
) (MoveResult, error) {
	before := plan.item
	expected := plan.command.ExpectedVersion
	if expected == 0 {
		expected = before.Version
	}

	after := before
	after.ParentID = spot.ParentID
	after.CollectionID = plan.destination.ID
	after.Path = before.SubtreePathUnder(spot.ParentPath())
	after.Depth = spot.Depth
	after.OrderKey = orderKey
	after.UpdatedAt = now
	if plan.level != "" {
		after.Level = domain.StoredLevel(plan.level)
	}
	// The column the item lands in. A named one wins; otherwise it keeps the one it had inside its
	// own collection and loses it on the way out, because a reference to a column of the collection
	// it left is one nothing renders (I-W6). The repository reports the loss, so nothing here has
	// to guess whether there was one.
	switch {
	case plan.command.BucketGiven:
		after.BucketID = plan.command.TargetBucketID
	case after.CollectionID != before.CollectionID:
		after.BucketID = ""
	}

	size := 1
	dropped := []domain.DroppedReference{}
	if plan.reparents() {
		moved, lost, err := w.Items.MoveSubtree(ctx, repository.Move{
			Item:            before,
			TargetParentID:  spot.ParentID,
			CollectionID:    plan.destination.ID,
			OldPrefix:       before.Path,
			NewPrefix:       after.Path,
			DepthDelta:      after.Depth - before.Depth,
			OrderKey:        orderKey,
			BucketID:        after.BucketID,
			Level:           after.Level,
			UpdatedAt:       now,
			ExpectedVersion: expected,
		})
		if err != nil {
			return MoveResult{}, err
		}
		size = moved
		dropped = append(dropped, lost...)
	} else {
		// Nothing moved, so no path changed and the subtree is untouched. Writing one row rather than the
		// whole subtree is the difference between a reorder and a move.
		if err := w.Items.SetOrderKey(ctx, after, expected); err != nil {
			return MoveResult{}, err
		}
	}
	after.Version = expected + 1

	announcement, err := event.NewItemMoved(w.IDs.NewID(), after, event.Movement{
		FromParentID:     before.ParentID,
		FromPath:         before.Path,
		FromCollectionID: before.CollectionID,
		FromBucketID:     before.BucketID,
		FromLevel:        before.EffectiveLevel(),
	}, event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
	if err != nil {
		return MoveResult{}, err
	}
	if err := w.Events.Append(ctx, announcement); err != nil {
		return MoveResult{}, err
	}
	if err := w.recordChanges(ctx, before, after, actor); err != nil {
		return MoveResult{}, err
	}
	if err := w.recordAudit(ctx, before, after, actor, now); err != nil {
		return MoveResult{}, err
	}
	if err := w.recordActivity(ctx, before, after, actor, verb, profile, now); err != nil {
		return MoveResult{}, err
	}
	if after.CollectionID != before.CollectionID && w.Statuses.Workflows != nil {
		if after, err = w.settleStatuses(ctx, actor, plan.destination, after, now); err != nil {
			return MoveResult{}, err
		}
	}
	if after.CollectionID != before.CollectionID {
		if after, err = w.land(ctx, actor, plan.destination, after, now); err != nil {
			return MoveResult{}, err
		}
	}

	// Always present, and empty for a move that resolved everything: a client that iterates the
	// losses should not have to nil-check the field (I-W6).
	return MoveResult{Item: after, SubtreeSize: size, DroppedReferences: dropped}, nil
}

// land puts an entry that came onto the destination's board where it agrees with its state
// (Board.Arrived): the column it was put in decides its completion, a completed one goes into the
// done column, and under a workflow the column shows its status. Only a top-level task stands on a
// board.
func (w PlacementWriter) land(
	ctx context.Context, actor appshared.ActorContext, destination domain.Container, moved domain.WorkItem, now time.Time,
) (domain.WorkItem, error) {
	boards := w.Completion.Boards
	if !boards.Wired() || moved.Type != domain.ItemTask || !moved.ParentID.IsZero() {
		return moved, nil
	}
	board, err := boards.Of(ctx, destination.ID)
	if err != nil || len(board.Columns) == 0 {
		return moved, err
	}
	current, err := w.findItem(ctx, moved.ID)
	if err != nil {
		return domain.WorkItem{}, err
	}
	placed := board.Arrived(current, actor.AccountID, now)
	switch {
	case placed.Completion.IsCompleted != current.Completion.IsCompleted:
		return w.Completion.follow(ctx, actor, destination, current, placed.Completion.IsCompleted, now)
	case placed.BucketID != current.BucketID:
		if err := w.Items.SetAttributes(ctx, placed, current.Version); err != nil {
			return domain.WorkItem{}, err
		}
		placed.Version = current.Version + 1
		return placed, w.recordChanges(ctx, current, placed, actor)
	}
	return current, nil
}

// settleStatuses moves the statuses of the entries that came into the destination and answers the
// entry as it now stands. No step is taken: a move is not a transition, so it lands where entering
// the destination's workflow puts it, as a publish does (UC-FLW-05 check 6).
func (w PlacementWriter) settleStatuses(
	ctx context.Context, actor appshared.ActorContext, destination domain.Container, after domain.WorkItem, now time.Time,
) (domain.WorkItem, error) {
	moves, err := w.Workflow.Settle(ctx, destination)
	if err != nil || len(moves) == 0 {
		return after, err
	}
	if _, err := w.Statuses.Move(ctx, actor, moves, now); err != nil {
		return after, err
	}
	return w.findItem(ctx, after.ID)
}

// recordChanges writes what an offline client has to be told: one entry per field that moved
// (offline-sync.md §3.1, §4.2 and the paragraph on how "per field" is written down).
//
// `order_key` is a fractional index and merges by itself: two devices that inserted into the same
// list both keep their position, which is the whole reason the rank is a key rather than a number.
// `parent_id` is the hierarchy, which is last writer wins with cycle detection on the server - a
// merge that would make a cycle is rejected rather than merged. `path` and `depth` are derived
// from the parent and never merge on their own, so they travel *inside* the parent's entry, under
// its clock: a client rewrites its own copy of the subtree from that one entry. One entry each,
// each under its own reading, because a device that reordered an entry while another moved it
// keeps both - which is precisely what one entry covering the move would destroy.
func (w PlacementWriter) recordChanges(
	ctx context.Context, before, after domain.WorkItem, actor appshared.ActorContext,
) error {
	payloads := []struct {
		field    string
		from, to string
		payload  map[string]any
	}{
		{domain.FieldParentID, before.ParentID.String(), after.ParentID.String(), map[string]any{
			domain.FieldParentID: idOrNil(after.ParentID), "path": after.Path, "depth": after.Depth,
		}},
		{domain.FieldCollectionID, before.CollectionID.String(), after.CollectionID.String(), map[string]any{
			domain.FieldCollectionID: after.CollectionID.String(),
		}},
		{domain.FieldBucketID, before.BucketID.String(), after.BucketID.String(), map[string]any{
			domain.FieldBucketID: idOrNil(after.BucketID),
		}},
		{domain.FieldOrderKey, before.OrderKey, after.OrderKey, map[string]any{
			domain.FieldOrderKey: after.OrderKey,
		}},
	}
	for _, moved := range payloads {
		if moved.from == moved.to {
			continue
		}
		err := w.Changes.Record(ctx, changelog.Change{
			TenantID:    after.TenantID,
			Entity:      itemTarget,
			EntityID:    after.ID,
			Op:          changelog.Upsert,
			ContainerID: after.CollectionID,
			ActorID:     actor.AccountID,
			HLC:         w.HLC.Next(),
			Field:       moved.field,
			Payload:     moved.payload,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// recordAudit writes the evidence. All of it is structure - identifiers and a rank - so all of it is OPEN in
// the data catalogue's sense. No title: user content stays out of the trail (rule 10), and "who moved this
// where" needs none of it.
func (w PlacementWriter) recordAudit(
	ctx context.Context, before, after domain.WorkItem, actor appshared.ActorContext, now time.Time,
) error {
	return w.Audit.Append(ctx, audit.Entry{
		TenantID:   after.TenantID,
		OccurredAt: now,
		Action:     ItemMovedAction,
		Outcome:    audit.OutcomeSuccess,
		Severity:   audit.SeverityInfo,
		ActorKind:  actor.Kind,
		ActorID:    actor.AccountID,
		ActorLabel: actor.AccountName,
		TargetType: itemTarget,
		TargetID:   after.ID,
		Context:    audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(
			audit.Change{
				Field: "parent_id", Classification: audit.Open,
				From: idOrNil(before.ParentID), To: idOrNil(after.ParentID),
			},
			audit.Change{
				Field: "collection_id", Classification: audit.Open,
				From: before.CollectionID.String(), To: after.CollectionID.String(),
			},
			audit.Change{
				Field: "order_key", Classification: audit.Open,
				From: before.OrderKey, To: after.OrderKey,
			},
		),
	})
}

// recordActivity writes the step of the item's own history.
//
// Only what moved. A reorder that stayed put in every other respect records its rank and nothing
// else, and a move that changed collection records the collection - so that the history of an entry
// somebody drags around a board does not read as four identical steps.
//
// All of it is structure: identifiers and a rank, none of it the user's own text. The values
// therefore travel, and what suppresses them is the compact form of a type that has no diff worth
// showing (domain-model.md §2).
func (w PlacementWriter) recordActivity(
	ctx context.Context, before, after domain.WorkItem, actor appshared.ActorContext,
	verb activity.Verb, profile domain.CapabilityProfile, now time.Time,
) error {
	moved := []domain.FieldChange{}
	for _, field := range []struct {
		name     string
		from, to string
	}{
		{domain.FieldParentID, before.ParentID.String(), after.ParentID.String()},
		{domain.FieldCollectionID, before.CollectionID.String(), after.CollectionID.String()},
		{domain.FieldBucketID, before.BucketID.String(), after.BucketID.String()},
		{domain.FieldOrderKey, before.OrderKey, after.OrderKey},
	} {
		if field.from != field.to {
			moved = append(moved, domain.FieldChange{Field: field.name, From: field.from, To: field.to})
		}
	}

	changeSet := activity.ChangeSet(historyForm(profile), historyFields(moved)...)
	return w.Activity.record(ctx, actor, after, verb, changeSet, now)
}

// hierarchy builds the rules in force, the same way CreateWorkItem does and for the same reason: read off a
// narrowed set alone, the topology comes out wrong (NewHierarchy).
func (w PlacementWriter) hierarchy(ctx context.Context, destination domain.Container) (service.Hierarchy, error) {
	return Ladders{Profiles: w.Profiles, Structure: w.Gate.Structure}.For(ctx, destination)
}

// moveOn places the moved entry on the destination's ladder (MoveOn) and decides its level: the
// one asked for, else its own where the ladder holds it there, else the ladder's default. Every
// entry below keeps its level and moves with it, so the subtree is judged too (Carries): its depth,
// the children of a changed level, the runs of the level reaching down, and on another ladder
// every link below - a level it does not offer refused items.level_not_offered, never hidden. A
// changed level still ranks below the entry's parent in another place and above its parts
// (links.part_of_level, links.parts_rank_below).
func (w PlacementWriter) moveOn(ctx context.Context, hierarchy service.Hierarchy, plan *placement) (service.Placement, error) {
	item := plan.item
	level := plan.command.TargetLevel
	if level == "" {
		level = item.EffectiveLevel()
		if _, held := hierarchy.Rung(level); !held {
			chosen, err := defaultLevel(hierarchy, plan.parent, item.Type)
			if err != nil {
				return service.Placement{}, err
			}
			level = chosen
		}
	}
	run, err := sameLevelRun(ctx, w.Items, plan.parent, level)
	if err != nil {
		return service.Placement{}, err
	}
	spot, landed, err := hierarchy.MoveOn(item, plan.parent, level, run)
	if err != nil {
		return service.Placement{}, err
	}
	plan.level = landed
	if w.Levels == nil || carriesUnchanged(plan, spot, landed, run) {
		return spot, nil
	}
	below, err := w.Levels.SubtreeShape(ctx, item, landed)
	if err != nil {
		return service.Placement{}, err
	}
	if err := hierarchy.Carries(item, spot, landed, run, below, plan.source.ID != plan.destination.ID); err != nil {
		return service.Placement{}, err
	}
	if landed != item.EffectiveLevel() {
		partOf, parts, err := w.Levels.PartLevels(ctx, item.ID)
		if err != nil {
			return service.Placement{}, err
		}
		if err := hierarchy.RankHolds(landed, partOf, parts); err != nil {
			return service.Placement{}, err
		}
	}
	return spot, nil
}

// carriesUnchanged reports a move that changes nothing Carries judges: the same collection's ladder,
// the same level, no deeper, and either the same parent or one off the level, so no run of the
// level above reaches the subtree. What stood there before still stands; a reorder reads no subtree.
func carriesUnchanged(plan *placement, spot service.Placement, landed string, run int) bool {
	item := plan.item
	sameParent := (plan.parent == nil && item.ParentID.IsZero()) || (plan.parent != nil && plan.parent.ID == item.ParentID)
	return plan.source.ID == plan.destination.ID && landed == item.EffectiveLevel() &&
		spot.Depth <= item.Depth && (sameParent || run == 0)
}

func (w PlacementWriter) findItem(ctx context.Context, id shared.ID) (domain.WorkItem, error) {
	return findItem(ctx, w.Items, id)
}

func notEditable(item domain.WorkItem) error {
	detail := "items.archived"
	if item.IsTrashed() {
		detail = "items.trashed"
	}
	return shared.ErrConflict.
		WithDetail(detail).
		WithParams(map[string]string{"item_id": item.ID.String()})
}

// Descriptor is the catalogue entry. Registering it is what makes the use case reachable through REST, MCP and
// automation at once (arc42 §4) - and a move is the action a kanban rule performs, so the automation door is
// not a nicety here.
func (h MoveWorkItem) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionWriteItems,
		Name:       MoveWorkItemName,
		Summary: "Moves an item, and everything below it, under a different parent or into a different " +
			"collection. Which placements are permitted is configured per workspace rather than fixed, so a " +
			"refusal names the reason. An item can never be moved into its own subtree.",
		SideEffects: "Writes the item and rewrites its subtree's paths, announces " + string(event.ItemMoved) +
			", records a change for offline clients, and writes an audit entry.",
		TokenScope: itemsWrite,
		Input: []usecase.Field{
			{
				Name: "item_id", Kind: usecase.KindID, Required: true,
				Description: "The item to move. Its subtree moves with it.",
			},
			{
				Name: "target_parent_id", Kind: usecase.KindID,
				Description: "The item to move it under. Send it as null to move to the top level of a " +
					"collection, which then has to be named. Omit it to keep the parent it has.",
			},
			{
				Name: "target_collection_id", Kind: usecase.KindID,
				Description: "The destination collection. May be omitted when a parent is given: the " +
					"collection is then the parent's, and naming a different one is refused rather than " +
					"quietly preferred.",
			},
			{
				Name: "before_item_id", Kind: usecase.KindID,
				Description: "The sibling to land in front of at the destination. Omitted appends to the end.",
			},
			{
				Name: "order_key", Kind: usecase.KindString,
				Description: "The rank at the destination, computed by the caller between the " +
					"neighbours it holds - what an offline device sends instead of naming a " +
					"sibling. Contradicts before_item_id and is refused beside it.",
			},
			{
				Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true,
				Description: "The version last read. Omitted means the caller read none and accepts whatever " +
					"is there; a version that has moved on since is refused rather than overwritten.",
			},
			{
				Name: "target_bucket_id", Kind: usecase.KindID,
				Description: "The column of the destination collection's board to land in. Empty " +
					"takes the entry off any board; omitted keeps the column it was in when the " +
					"collection does not change, and drops it when it does - a column belongs to " +
					"the collection whose board it is on.",
			},
			{
				Name: "target_level", Kind: usecase.KindString,
				Description: "The level of the destination's ladder the entry stands on, of its shape. " +
					"Omitted keeps its own where the destination holds it there, else the ladder's " +
					"default. Each entry below keeps its level and must be one the destination offers.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemMovedAction, TargetType: itemTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{Verb: activity.ItemMoved},
		Handler:  usecase.HandlerFunc(h.invoke),
	}
}

func (h ReorderWorkItem) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Permission: service.PermissionWriteItems,
		Name:       ReorderWorkItemName,
		Summary: "Changes an item's position among the items it already sits with. The position is given as " +
			"the sibling to place it before; omitting it moves the item to the end. The rank is a fractional " +
			"index, so nothing else is renumbered and two offline devices can reorder the same list without " +
			"either one's order being lost.",
		SideEffects: "Writes the item's rank, announces " + string(event.ItemMoved) +
			" with the parent unchanged, records a change for offline clients, and writes an audit entry.",
		TokenScope: itemsWrite,
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The item to reorder."},
			{
				Name: "before_item_id", Kind: usecase.KindID,
				Description: "The sibling to place it before. Omitted moves it to the end of its level.",
			},
			{
				Name: "order_key", Kind: usecase.KindString,
				Description: "The rank itself, computed by the caller between the neighbours it " +
					"holds - what an offline device sends instead of naming a sibling. " +
					"Contradicts before_item_id and is refused beside it.",
			},
			{
				Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true,
				Description: "The version last read, as on a move.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemMovedAction, TargetType: itemTarget,
			Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{Verb: activity.ItemReordered},
		Handler:  usecase.HandlerFunc(h.invoke),
	}
}

// invoke is the adapter between the catalogue's untyped input and the typed command, for all three channels at
// once.
func (h MoveWorkItem) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	itemID, err := in.ID("item_id")
	if err != nil {
		return nil, err
	}
	parentID, err := in.ID("target_parent_id")
	if err != nil {
		return nil, err
	}
	collectionID, err := in.ID("target_collection_id")
	if err != nil {
		return nil, err
	}
	beforeID, err := in.ID("before_item_id")
	if err != nil {
		return nil, err
	}
	bucketID, err := in.ID("target_bucket_id")
	if err != nil {
		return nil, err
	}

	result, err := h.Execute(ctx, actor, MoveWorkItemCommand{
		ItemID:         itemID,
		TargetParentID: parentID,
		TargetBucketID: bucketID,
		// Present, not non-empty, for the reason the parent is: an empty `target_bucket_id` takes
		// the entry off the board and an absent one leaves the column where the collection allows.
		BucketGiven: in.Present("target_bucket_id"),
		// Present, not non-empty: a client that sends `"target_parent_id": null` is asking for the top level,
		// and one that omits the field is asking for nothing to change. Those are different requests and the
		// difference is invisible in the value.
		ParentGiven:        in.Present("target_parent_id"),
		TargetCollectionID: collectionID,
		BeforeItemID:       beforeID,
		OrderKey:           in.String("order_key"),
		TargetLevel:        in.String("target_level"),
		ExpectedVersion:    in.Int("expected_version"),
	})
	if err != nil {
		return nil, err
	}
	answer, err := h.Placement.Gate.Answer(ctx, h.Placement.UnitOfWork, actor, result.Item)
	if err != nil {
		return nil, err
	}
	return moveOutput(result, answer), nil
}

func (h ReorderWorkItem) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	itemID, err := in.ID("item_id")
	if err != nil {
		return nil, err
	}
	beforeID, err := in.ID("before_item_id")
	if err != nil {
		return nil, err
	}

	item, err := h.Execute(ctx, actor, ReorderWorkItemCommand{
		ItemID:          itemID,
		BeforeItemID:    beforeID,
		OrderKey:        in.String("order_key"),
		ExpectedVersion: in.Int("expected_version"),
	})
	if err != nil {
		return nil, err
	}
	return h.Placement.Gate.Answer(ctx, h.Placement.UnitOfWork, actor, item)
}

// moveOutput is the shape a move answers with: the contract's MoveResult, whose `dropped_references`
// is always present and empty when the destination resolved everything (I-W6).
func moveOutput(result MoveResult, item usecase.Output) usecase.Output {
	dropped := make([]usecase.Output, 0, len(result.DroppedReferences))
	for _, reference := range result.DroppedReferences {
		dropped = append(dropped, usecase.Output{
			"item_id": reference.ItemID.String(),
			"kind":    string(reference.Kind),
			"id":      reference.ID,
			"code":    reference.Code,
		})
	}
	return usecase.Output{
		"item":               item,
		"dropped_references": dropped,
		"subtree_size":       result.SubtreeSize,
	}
}
