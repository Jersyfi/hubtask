// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package lifecycle

import (
	"context"
	"time"

	activityrepo "github.com/Jersyfi/hubtask/core/application/repository/activity"
	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/event"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	work "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// PartsCleared is what a removal owes the parts of an entry it removes for good: their parent in
// another place is cleared first, each with a history line, a change record and an event
// (data.md §4.3, UC-WRK-48 check 4). Unwired, the reference's ON DELETE SET NULL clears them alone.
type PartsCleared struct {
	Parts   workrepo.PartsOfPurged
	Items   workrepo.ItemBatch
	History activityrepo.Journal
	Changes changelog.ChangeLog
	HLC     clock.HLCSource
}

// clearParts clears the parent in another place of every part naming one of ids, inside the
// removal's transaction and before it.
func (p Purger) clearParts(ctx context.Context, actor appshared.ActorContext, ids []shared.ID, now time.Time) error {
	c := p.PartsCleared
	if c.Parts == nil || len(ids) == 0 {
		return nil
	}
	cleared, err := c.Parts.ClearPartsOfPurged(ctx, ids, now)
	if err != nil || len(cleared) == 0 {
		return err
	}
	was := make(map[shared.ID]shared.ID, len(cleared))
	partIDs := make([]shared.ID, 0, len(cleared))
	for _, part := range cleared {
		was[part.ID] = part.Was
		partIDs = append(partIDs, part.ID)
	}
	parts, err := c.Items.FindMany(ctx, partIDs)
	if err != nil {
		return err
	}
	for _, part := range parts {
		announcement, err := event.NewItemUpdated(p.IDs.NewID(), part,
			[]work.FieldChange{{Field: work.FieldPartOfID, From: was[part.ID].String(), To: ""}},
			event.Actor{Kind: actor.Kind, ID: actor.AccountID}, now, event.Cause{})
		if err != nil {
			return err
		}
		if err := p.Events.Append(ctx, announcement); err != nil {
			return err
		}
		if err := c.Changes.Record(ctx, changelog.Change{
			TenantID: part.TenantID, Entity: itemTarget, EntityID: part.ID, Op: changelog.Upsert,
			ContainerID: part.CollectionID, ActorID: actor.AccountID, HLC: c.HLC.Next(),
			Field: work.FieldPartOfID, Payload: map[string]any{work.FieldPartOfID: nil},
		}); err != nil {
			return err
		}
		// The line names no entry: the parent is gone, and was perhaps out of the reader's reach.
		if err := c.History.Record(ctx, activity.Entry{
			ID: p.IDs.NewID(), TenantID: part.TenantID, ItemID: part.ID, CollectionID: part.CollectionID,
			Actor: activity.Actor{Kind: actor.Kind, ID: actor.AccountID}, Verb: activity.ItemParentRemoved,
			ChangeSet: map[string]any{}, OccurredAt: now,
		}); err != nil {
			return err
		}
	}
	return nil
}
