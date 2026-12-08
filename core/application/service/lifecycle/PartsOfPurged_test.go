// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package lifecycle

import (
	"context"
	"testing"
	"time"

	changelog "github.com/Jersyfi/hubtask/core/application/repository/sync"
	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/activity"
	domain "github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	work "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

var partID = shared.MustParseID("0192f000-0000-7000-8000-000000000041")

type clearedParts struct{ asked []shared.ID }

func (c *clearedParts) ClearPartsOfPurged(_ context.Context, ids []shared.ID, _ time.Time) ([]workrepo.ClearedPart, error) {
	c.asked = ids
	return []workrepo.ClearedPart{{ID: partID, Was: taskID}}, nil
}

type partBatch struct{}

func (partBatch) FindMany(context.Context, []shared.ID) ([]work.WorkItem, error) {
	return []work.WorkItem{{ID: partID, TenantID: tenantID, CollectionID: collectionID, Type: work.ItemTask, Version: 3}}, nil
}

type partHistory struct{ entries []activity.Entry }

func (h *partHistory) Record(_ context.Context, entry activity.Entry) error {
	h.entries = append(h.entries, entry)
	return nil
}

type partChanges struct{ recorded []changelog.Change }

func (c *partChanges) Record(_ context.Context, change changelog.Change) error {
	c.recorded = append(c.recorded, change)
	return nil
}

type partClock struct{}

func (partClock) Next() shared.HLC { return shared.HLC{Physical: now} }

// UC-WRK-48 check 4 (server half): a parent removed for good first clears the parent in another
// place of each part naming it, with the history line item.parent_removed, an event and a change
// record that carries no id.
func TestAPurgeClearsThePartsOfWhatItRemoves(t *testing.T) {
	h := newHarness()
	h.trash.subtree = []shared.ID{taskID}
	parts, history, changes := &clearedParts{}, &partHistory{}, &partChanges{}
	h.purger.PartsCleared = PartsCleared{Parts: parts, Items: partBatch{}, History: history, Changes: changes, HLC: partClock{}}
	if _, err := h.purger.Subtree(t.Context(), actor(), trashedTask(), hubID, domain.DeletedByUser, now); err != nil {
		t.Fatalf("the purge was refused: %v", err)
	}
	if len(parts.asked) != 1 || parts.asked[0] != taskID {
		t.Errorf("cleared the parts of %v", parts.asked)
	}
	if len(history.entries) != 1 || history.entries[0].Verb != activity.ItemParentRemoved || history.entries[0].ItemID != partID {
		t.Errorf("history %+v", history.entries)
	}
	if len(changes.recorded) != 1 || changes.recorded[0].Payload[work.FieldPartOfID] != nil {
		t.Errorf("changes %+v", changes.recorded)
	}
	if len(h.events.appended) < 2 {
		t.Errorf("%d events, want the part's update beside the purge", len(h.events.appended))
	}
}

var _ clock.HLCSource = partClock{}
