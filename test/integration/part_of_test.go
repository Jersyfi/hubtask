// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/service/lifecycle"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	domain "github.com/Jersyfi/hubtask/core/domain/model/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	portclock "github.com/Jersyfi/hubtask/core/port/clock"
	clockadapter "github.com/Jersyfi/hubtask/infrastructure/clock"
	"github.com/Jersyfi/hubtask/infrastructure/postgres"
)

// noHolds answers no legal hold: tenant B is shared with the hold tests, whose tenant-wide hold
// would refuse this purge; the holds have their own tests.
type noHolds struct{}

func (noHolds) Active(context.Context) (domain.Holds, error) { return domain.Holds{}, nil }

func (noHolds) Contributors(context.Context, []shared.ID) (map[shared.ID][]shared.ID, error) {
	return nil, nil
}

// UC-WRK-48 check 4 against the database (data.md §4.3): a parent in another place removed for
// good clears the parent of its part in the purge's own transaction, and the part's history says
// so in a line that names no entry, beside its item.updated and its change for offline clients.
func TestAPurgedParentLeavesItsPartAHistoryLine(t *testing.T) {
	ctx := context.Background()
	home := collectionFor(ctx, t, tenantB, authorB)
	away := collectionFor(ctx, t, tenantB, authorB)
	repo := itemRepo()
	epic := taskIn(tenantB, authorB, home, freshID(t), "Epic", "a0")
	part := taskIn(tenantB, authorB, away, freshID(t), "Part", "a0")
	now := time.Now().UTC()
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		for _, item := range []work.WorkItem{epic, part} {
			if _, err := repo.Insert(ctx, item); err != nil {
				return err
			}
		}
		next := part
		next.PartOf, next.UpdatedAt = epic.ID, now
		return repo.SetPartOf(ctx, next, part.Version)
	}); err != nil {
		t.Fatalf("seeding the parent and its part: %v", err)
	}

	clock := portclock.Fixed(now)
	ids := clockadapter.NewUUIDv7(clock)
	hybrid, err := clockadapter.NewHybridClock(clock, "server-integration")
	if err != nil {
		t.Fatalf("building the clock: %v", err)
	}
	purger := lifecycle.Purger{
		Trash: trashRepo(), Expired: lifecycleRepo(), Holds: noHolds{}, Restrictions: privacyRepo(),
		Removals: lifecycleRepo(), Events: postgres.NewOutbox(jobQueue(t)), Audit: postgres.NewAuditSink(ids),
		Clock: clock, IDs: ids, BatchSize: 100,
		PartsCleared: lifecycle.PartsCleared{
			Parts: trashRepo(), Items: repo, History: historyRepo(), Changes: postgres.NewChangeLog(), HLC: hybrid,
		},
	}
	actor := appshared.ActorContext{Kind: appshared.ActorUser, TenantID: tenantB, AccountID: authorB}
	if err := write(ctx, t, tenantB, func(ctx context.Context) error {
		_, err := purger.Subtree(ctx, actor, epic, "", domain.DeletedByUser, now)
		return err
	}); err != nil {
		t.Fatalf("the purge: %v", err)
	}

	if got := readEntry(ctx, t, tenantB, part.ID); !got.PartOf.IsZero() {
		t.Errorf("the part still names %s", got.PartOf)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM activity_entry WHERE tenant_id = $1 AND item_id = $2
		AND verb = 'item.parent_removed' AND change_set = '{}'::jsonb`, tenantB.String(), part.ID.String()); n != 1 {
		t.Errorf("the part has %d history lines of its parent removed, want one naming nothing", n)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM outbox_event WHERE subject = $1
		AND event_type = 'de.hubtask.work.item.updated.v1'
		AND payload #>> '{change_set,part_of_id,from}' = $2`, "item/"+part.ID.String(), epic.ID.String()); n != 1 {
		t.Errorf("the part announced %d item.updated clearing its parent, want 1", n)
	}
	if n := countIn(ctx, t, `SELECT count(*) FROM change_log WHERE entity_id = $1 AND payload ? 'part_of_id'`,
		part.ID.String()); n != 1 {
		t.Errorf("the part recorded %d changes of its parent, want 1", n)
	}
}
