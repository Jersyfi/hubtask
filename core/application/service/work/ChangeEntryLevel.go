// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"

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
	ChangeEntryLevelName = "ChangeEntryLevel"

	// ItemLevelChangedAction is the audit code of an entry moved to another level. Stable (audit.md §2).
	ItemLevelChangedAction audit.Action = "item.level_changed"
)

// ChangeEntryLevel moves an entry to another level of its shape on its collection's ladder (D-7,
// UC-WRK-47): its parent, children and type stay. The same level writes nothing. A base function:
// no module gate.
type ChangeEntryLevel struct {
	Items      repository.Items
	Levels     repository.ItemLevels
	Containers repository.Containers
	Profiles   metarepo.CapabilityProfiles
	// Gate carries the structure resolver the collection's ladder is read through.
	Gate EntryGate
	// Boards re-places the column of an entry moved onto or off the board level (§3.5a);
	// unwired, the column stays as it is.
	Boards     Boards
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

// ChangeEntryLevelCommand is the input, typed.
type ChangeEntryLevelCommand struct {
	ItemID          shared.ID
	Level           string
	ExpectedVersion int
}

// Execute changes the entry's level and returns the entry.
func (h ChangeEntryLevel) Execute(ctx context.Context, actor appshared.ActorContext, cmd ChangeEntryLevelCommand) (domain.WorkItem, error) {
	if cmd.ItemID.IsZero() {
		return domain.WorkItem{}, itemIDRequired()
	}
	var (
		item       domain.WorkItem
		collection domain.Container
	)
	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		found, err := findItem(ctx, h.Items, cmd.ItemID)
		if err != nil {
			return err
		}
		item = found
		collection, err = h.Containers.Find(ctx, found.CollectionID)
		return err
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	// Before the transaction, so a refusal's audit entry survives it (audit.md §7).
	if err := h.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionWriteItems, Path: containerPath(collection),
		Action: ItemLevelChangedAction, TokenScope: itemsWrite, TargetType: itemTarget,
		TargetID: cmd.ItemID, On: changing(item),
	}); err != nil {
		return domain.WorkItem{}, err
	}
	if cmd.Level != item.EffectiveLevel() {
		if err := h.Gate.levelReleased(ctx, cmd.Level); err != nil {
			return domain.WorkItem{}, err
		}
	}

	var changed domain.WorkItem
	err = h.UnitOfWork.Within(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		current, err := findItem(ctx, h.Items, cmd.ItemID)
		if err != nil {
			return err
		}
		if err := current.EnsureEditable(); err != nil {
			return err
		}
		if cmd.ExpectedVersion != 0 && cmd.ExpectedVersion != current.Version {
			return shared.ErrVersionConflict.WithDetail("items.version_conflict")
		}
		if cmd.Level == current.EffectiveLevel() {
			changed = current
			return nil
		}
		next, err := h.judge(ctx, collection, current, cmd.Level)
		if err != nil {
			return err
		}
		changed, err = h.write(ctx, actor, current, next)
		return err
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return changed, nil
}

// judge holds the change to the collection's ladder: the parent, the children, and the rank both
// ways against the parent in another place and the parts (D-7).
func (h ChangeEntryLevel) judge(
	ctx context.Context, collection domain.Container, current domain.WorkItem, level string,
) (domain.WorkItem, error) {
	hierarchy, err := Ladders{Profiles: h.Profiles, Structure: h.Gate.Structure}.For(ctx, collection)
	if err != nil {
		return domain.WorkItem{}, err
	}
	change := service.LevelChange{}
	if !current.ParentID.IsZero() {
		parent, err := findItem(ctx, h.Items, current.ParentID)
		if err != nil {
			return domain.WorkItem{}, err
		}
		change.Parent = &parent
		if change.Run, err = sameLevelRun(ctx, h.Items, &parent, level); err != nil {
			return domain.WorkItem{}, err
		}
	}
	if change.ChildLevels, err = h.Levels.ChildLevels(ctx, current.ID); err != nil {
		return domain.WorkItem{}, err
	}
	if change.PartOf, change.PartLevels, err = h.Levels.PartLevels(ctx, current.ID); err != nil {
		return domain.WorkItem{}, err
	}
	if err := hierarchy.ChangeLevel(current, level, change); err != nil {
		return domain.WorkItem{}, err
	}
	if err := h.typeSitsOn(ctx, current, level); err != nil {
		return domain.WorkItem{}, err
	}
	next := current
	next.Level = domain.StoredLevel(level)
	return h.Boards.relevel(ctx, current, next)
}

// typeSitsOn refuses a level the entry's type does not sit on: a type naming a level sits on that
// one alone, and the caller changes the type first (contract §3.3).
func (h ChangeEntryLevel) typeSitsOn(ctx context.Context, current domain.WorkItem, level string) error {
	if current.EntryType == "" || h.Gate.EntryTypes == nil {
		return nil
	}
	kind, err := h.Gate.EntryTypes.Find(ctx, current.EntryType)
	if errors.Is(err, shared.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if kind.LevelKey == "" || kind.LevelKey == level {
		return nil
	}
	return shared.ErrValidation.WithDetail("entry_types.not_offered").
		WithParams(map[string]string{"entry_type": current.EntryType}).
		WithFields(shared.FieldError{Path: "/level", Code: "entry_types.not_offered"})
}

// write stores the level and records what the change owes: the event outwards, the change log
// for offline clients, the entry's history and the audit entry, in the caller's transaction.
func (h ChangeEntryLevel) write(
	ctx context.Context, actor appshared.ActorContext, current, next domain.WorkItem,
) (domain.WorkItem, error) {
	now := h.Clock.Now()
	next.UpdatedAt = now
	if err := h.Levels.SetLevel(ctx, next, current.Version); err != nil {
		return domain.WorkItem{}, err
	}
	next.Version = current.Version + 1
	from, to := current.EffectiveLevel(), next.EffectiveLevel()
	changes := []domain.FieldChange{{Field: domain.FieldLevel, From: from, To: to}}
	payload := map[string]any{domain.FieldLevel: to}
	if next.BucketID != current.BucketID {
		changes = append(changes, domain.FieldChange{Field: domain.FieldBucketID, From: current.BucketID.String(), To: next.BucketID.String()})
		payload[domain.FieldBucketID] = idOrNil(next.BucketID)
	}
	announcement, err := event.NewItemUpdated(h.IDs.NewID(), next, changes,
		event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
	if err != nil {
		return domain.WorkItem{}, err
	}
	if err := h.Events.Append(ctx, announcement); err != nil {
		return domain.WorkItem{}, err
	}
	if err := h.Changes.Record(ctx, changelog.Change{
		TenantID: actor.TenantID, Entity: "item", EntityID: next.ID, Op: changelog.Upsert,
		ContainerID: next.CollectionID, ActorID: actor.AccountID, HLC: h.HLC.Next(),
		Field: domain.FieldLevel, Payload: payload,
	}); err != nil {
		return domain.WorkItem{}, err
	}
	// The history keeps what the event says: the level and, where it moved, the column, by key and id.
	if err := h.Activity.record(ctx, actor, next, activity.ItemLevelChanged, activity.ChangeSet(activity.Full, historyFields(changes)...), now); err != nil {
		return domain.WorkItem{}, err
	}
	return next, h.Audit.Append(ctx, audit.Entry{
		TenantID: actor.TenantID, OccurredAt: now, Action: ItemLevelChangedAction,
		Outcome: audit.OutcomeSuccess, Severity: audit.SeverityInfo,
		ActorKind: actor.Kind, ActorID: actor.AccountID, ActorLabel: actor.AccountName,
		TargetType: itemTarget, TargetID: next.ID,
		Context: audit.Context{RequestID: correlation.RequestIDFrom(ctx)},
		Changes: audit.Changes(audit.Change{Field: "level", Classification: audit.Open, From: from, To: to}),
	})
}

// Descriptor is the catalogue entry.
func (h ChangeEntryLevel) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       ChangeEntryLevelName,
		Permission: service.PermissionWriteItems,
		Summary: "Moves an entry to another level of its shape on its collection's ladder; its parent, " +
			"children and type stay. A level of another shape, one the ladder does not offer, one its " +
			"parent does not allow or one that does not allow a child's level is refused. The same " +
			"level answers the entry unchanged.",
		SideEffects: "Writes the entry's level and, onto or off the board level, its column, announces " +
			string(event.ItemUpdated) + " with the level's change, writes it into the entry's history, records a " +
			"change for offline clients, and writes an audit entry.",
		TokenScope: itemsWrite,
		Input: []usecase.Field{
			{Name: "item_id", Kind: usecase.KindID, Required: true, Description: "The entry."},
			{Name: "level", Kind: usecase.KindString, Required: true, Description: "The key of the level to move it to."},
			{Name: "expected_version", Kind: usecase.KindInt, CallerOnly: true, Description: "The version last read, for optimistic locking."},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemLevelChangedAction, TargetType: itemTarget, Severity: audit.SeverityInfo, Required: true,
		},
		Activity: usecase.ActivityDeclaration{Verb: activity.ItemLevelChanged},
		Handler: usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
			itemID, err := in.ID("item_id")
			if err != nil {
				return nil, err
			}
			item, err := h.Execute(ctx, actor, ChangeEntryLevelCommand{
				ItemID: itemID, Level: in.String("level"), ExpectedVersion: in.Int("expected_version"),
			})
			if err != nil {
				return nil, err
			}
			return ItemOutput(item), nil
		}),
	}
}
