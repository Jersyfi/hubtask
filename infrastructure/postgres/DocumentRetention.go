// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	lifecycle "github.com/Jersyfi/hubtask/core/application/repository/lifecycle"
	"github.com/Jersyfi/hubtask/core/domain/model/knowledge"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/whiteboard"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// DocumentTrash is the trash of what goes on its own - pages, boards, goals, dashboards, sprints,
// releases and time records - that the retention pass removes (TRASH); the statements are
// db/queries/DocumentRetention.sql, bounded to the transaction's tenant.
type DocumentTrash struct{}

// The change log's entities of the kinds whose trash already told the devices.
const (
	goalEntity       = "goal"
	dashboardEntity  = "dashboard"
	sprintEntity     = "sprint"
	releaseEntity    = "release"
	timeRecordEntity = "time_record"
)

// PageVersionThinning removes the page versions PAGE_VERSION lets go.
type PageVersionThinning struct{}

// WhiteboardHistoryAging removes the board history a workspace's WHITEBOARD_HISTORY rule lets go.
type WhiteboardHistoryAging struct{}

func documentRetentionFailed(what string, err error) error {
	return shared.ErrUnavailable.WithDetail("postgres.query_failed").WithCause(fmt.Errorf("%s: %w", what, err))
}

// Expired answers the pages first, then the boards, then the other kinds, up to batch together.
func (DocumentTrash) Expired(
	ctx context.Context, cutoff time.Time, passed []shared.ID, batch int,
) ([]lifecycle.TrashedDocument, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	skip, err := uuidsOf(passed)
	if err != nil {
		return nil, err
	}
	pages, err := queries.ExpiredTrashedPages(ctx, sqlc.ExpiredTrashedPagesParams{
		Cutoff: timestampOf(cutoff), Passed: skip, Batch: boundedInt32(batch),
	})
	if err != nil {
		return nil, documentRetentionFailed("reading expired trashed pages", err)
	}
	documents := make([]lifecycle.TrashedDocument, 0, len(pages))
	for _, row := range pages {
		document, err := trashedDocument(knowledge.DocumentKind, row.ID, row.HubID, row.Contributors)
		if err != nil {
			return nil, err
		}
		documents = append(documents, document)
	}
	if batch > 0 && len(documents) >= batch {
		return documents, nil
	}
	boards, err := queries.ExpiredTrashedWhiteboards(ctx, sqlc.ExpiredTrashedWhiteboardsParams{
		Cutoff: timestampOf(cutoff), Passed: skip, Batch: boundedInt32(batch - len(documents)),
	})
	if err != nil {
		return nil, documentRetentionFailed("reading expired trashed boards", err)
	}
	for _, row := range boards {
		document, err := trashedDocument(whiteboard.DocumentKind, row.ID, row.HubID, row.Contributors)
		if err != nil {
			return nil, err
		}
		documents = append(documents, document)
	}
	return expiredOthers(ctx, queries, documents, cutoff, skip, batch)
}

// expiredOthers adds the goals, dashboards, sprints, releases and time records due, while the
// batch has room.
func expiredOthers(
	ctx context.Context, queries *sqlc.Queries, documents []lifecycle.TrashedDocument, cutoff time.Time,
	skip []pgtype.UUID, batch int,
) ([]lifecycle.TrashedDocument, error) {
	// person is a time record's, whose own words go with it; owner a dashboard's not shared with its
	// place. Only either empties the row from the trash.
	type row struct{ id, hub, collection, person, owner pgtype.UUID }
	kinds := []struct {
		entity string
		read   func(limit int32) ([]row, error)
	}{
		{goalEntity, func(limit int32) ([]row, error) {
			rows, err := queries.ExpiredTrashedGoals(ctx, sqlc.ExpiredTrashedGoalsParams{Cutoff: timestampOf(cutoff), Passed: skip, Batch: limit})
			out := make([]row, 0, len(rows))
			for _, r := range rows {
				out = append(out, row{id: r.ID, hub: r.HubID})
			}
			return out, err
		}},
		{dashboardEntity, func(limit int32) ([]row, error) {
			rows, err := queries.ExpiredTrashedDashboards(ctx, sqlc.ExpiredTrashedDashboardsParams{Cutoff: timestampOf(cutoff), Passed: skip, Batch: limit})
			out := make([]row, 0, len(rows))
			for _, r := range rows {
				out = append(out, row{id: r.ID, hub: r.HubID, owner: r.OwnerID})
			}
			return out, err
		}},
		{sprintEntity, func(limit int32) ([]row, error) {
			rows, err := queries.ExpiredTrashedSprints(ctx, sqlc.ExpiredTrashedSprintsParams{Cutoff: timestampOf(cutoff), Passed: skip, Batch: limit})
			out := make([]row, 0, len(rows))
			for _, r := range rows {
				out = append(out, row{id: r.ID, hub: r.HubID, collection: r.CollectionID})
			}
			return out, err
		}},
		{releaseEntity, func(limit int32) ([]row, error) {
			rows, err := queries.ExpiredTrashedReleases(ctx, sqlc.ExpiredTrashedReleasesParams{Cutoff: timestampOf(cutoff), Passed: skip, Batch: limit})
			out := make([]row, 0, len(rows))
			for _, r := range rows {
				out = append(out, row{id: r.ID, hub: r.HubID})
			}
			return out, err
		}},
		{timeRecordEntity, func(limit int32) ([]row, error) {
			rows, err := queries.ExpiredTrashedTimeRecords(ctx, sqlc.ExpiredTrashedTimeRecordsParams{Cutoff: timestampOf(cutoff), Passed: skip, Batch: limit})
			out := make([]row, 0, len(rows))
			for _, r := range rows {
				out = append(out, row{id: r.ID, hub: r.HubID, collection: r.CollectionID, person: r.AccountID})
			}
			return out, err
		}},
	}
	for _, kind := range kinds {
		if batch > 0 && len(documents) >= batch {
			break
		}
		rows, err := kind.read(boundedInt32(batch - len(documents)))
		if err != nil {
			return nil, documentRetentionFailed("reading expired trashed "+kind.entity+" rows", err)
		}
		for _, r := range rows {
			id, err := idFrom(r.id)
			if err != nil {
				return nil, err
			}
			hub, err := optionalID(r.hub)
			if err != nil {
				return nil, err
			}
			collection, err := optionalID(r.collection)
			if err != nil {
				return nil, err
			}
			document := lifecycle.TrashedDocument{Entity: kind.entity, ID: id, HubID: hub, CollectionID: collection, Told: true}
			if r.person.Valid {
				person, err := idFrom(r.person)
				if err != nil {
					return nil, err
				}
				document.Contributors, document.PersonID = []shared.ID{person}, person
			}
			if r.owner.Valid {
				owner, err := idFrom(r.owner)
				if err != nil {
					return nil, err
				}
				document.PersonID = owner
			}
			documents = append(documents, document)
		}
	}
	return documents, nil
}

func trashedDocument(entity string, id, hub pgtype.UUID, contributors []pgtype.UUID) (lifecycle.TrashedDocument, error) {
	documentID, err := idFrom(id)
	if err != nil {
		return lifecycle.TrashedDocument{}, err
	}
	hubID, err := idFrom(hub)
	if err != nil {
		return lifecycle.TrashedDocument{}, err
	}
	who, err := idsFrom(contributors)
	if err != nil {
		return lifecycle.TrashedDocument{}, err
	}
	return lifecycle.TrashedDocument{Entity: entity, ID: documentID, HubID: hubID, Contributors: who}, nil
}

// Remove deletes what the pass judged, each kind by its own statement.
func (DocumentTrash) Remove(
	ctx context.Context, documents []lifecycle.TrashedDocument, cutoff time.Time,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	byEntity := map[string][]shared.ID{}
	for _, document := range documents {
		byEntity[document.Entity] = append(byEntity[document.Entity], document.ID)
	}
	at := timestampOf(cutoff)
	statements := []struct {
		entity string
		delete func(ids []pgtype.UUID) (int64, error)
	}{
		// A page's and a board's place clocks go with it: a move stamps them with the device's
		// reading (data-catalog.md, field_clock), as the trash's purge takes an entry's.
		{knowledge.DocumentKind, func(ids []pgtype.UUID) (int64, error) {
			n, err := queries.DeleteTrashedPages(ctx, sqlc.DeleteTrashedPagesParams{Ids: ids, Cutoff: at})
			if err != nil {
				return 0, err
			}
			return n, queries.PurgeClocksOfDeletedPages(ctx, ids)
		}},
		{whiteboard.DocumentKind, func(ids []pgtype.UUID) (int64, error) {
			n, err := queries.DeleteTrashedWhiteboards(ctx, sqlc.DeleteTrashedWhiteboardsParams{Ids: ids, Cutoff: at})
			if err != nil {
				return 0, err
			}
			return n, queries.PurgeClocksOfDeletedWhiteboards(ctx, ids)
		}},
		{goalEntity, func(ids []pgtype.UUID) (int64, error) {
			return queries.DeleteTrashedGoals(ctx, sqlc.DeleteTrashedGoalsParams{Ids: ids, Cutoff: at})
		}},
		{dashboardEntity, func(ids []pgtype.UUID) (int64, error) {
			return queries.DeleteTrashedDashboards(ctx, sqlc.DeleteTrashedDashboardsParams{Ids: ids, Cutoff: at})
		}},
		{sprintEntity, func(ids []pgtype.UUID) (int64, error) {
			return queries.DeleteTrashedSprints(ctx, sqlc.DeleteTrashedSprintsParams{Ids: ids, Cutoff: at})
		}},
		{releaseEntity, func(ids []pgtype.UUID) (int64, error) {
			return queries.DeleteTrashedReleases(ctx, sqlc.DeleteTrashedReleasesParams{Ids: ids, Cutoff: at})
		}},
		{timeRecordEntity, func(ids []pgtype.UUID) (int64, error) {
			return queries.DeleteTrashedTimeRecords(ctx, sqlc.DeleteTrashedTimeRecordsParams{Ids: ids, Cutoff: at})
		}},
	}
	removed := 0
	for _, statement := range statements {
		going := byEntity[statement.entity]
		if len(going) == 0 {
			continue
		}
		ids, err := uuidsOf(going)
		if err != nil {
			return 0, err
		}
		n, err := statement.delete(ids)
		if err != nil {
			return 0, documentRetentionFailed("removing trashed "+statement.entity+" rows", err)
		}
		removed += int(n)
	}
	return removed, nil
}

// DeleteThinned removes a batch of thinned versions.
func (PageVersionThinning) DeleteThinned(
	ctx context.Context, cutoff time.Time, heldHubs, heldAccounts []shared.ID, batch int,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	hubs, accounts, err := heldArrays(heldHubs, heldAccounts)
	if err != nil {
		return 0, err
	}
	n, err := queries.DeleteThinnedPageVersions(ctx, sqlc.DeleteThinnedPageVersionsParams{
		Cutoff: timestampOf(cutoff), HeldHubs: hubs, HeldAccounts: accounts, Batch: boundedInt32(batch),
	})
	if err != nil {
		return 0, documentRetentionFailed("thinning page versions", err)
	}
	return int(n), nil
}

// CountThinned counts the versions due, up to ceiling.
func (PageVersionThinning) CountThinned(
	ctx context.Context, cutoff time.Time, heldHubs, heldAccounts []shared.ID, ceiling int,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	hubs, accounts, err := heldArrays(heldHubs, heldAccounts)
	if err != nil {
		return 0, err
	}
	n, err := queries.CountThinnedPageVersions(ctx, sqlc.CountThinnedPageVersionsParams{
		Cutoff: timestampOf(cutoff), HeldHubs: hubs, HeldAccounts: accounts, Ceiling: boundedInt32(ceiling),
	})
	if err != nil {
		return 0, documentRetentionFailed("counting thinned page versions", err)
	}
	return int(n), nil
}

// DeleteAged removes a batch of thinned versions, then - with threads - of resolved threads in
// what room is left.
func (WhiteboardHistoryAging) DeleteAged(
	ctx context.Context, cutoff time.Time, heldHubs, heldAccounts []shared.ID, threads bool, batch int,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	hubs, accounts, err := heldArrays(heldHubs, heldAccounts)
	if err != nil {
		return 0, err
	}
	versions, err := queries.DeleteAgedWhiteboardVersions(ctx, sqlc.DeleteAgedWhiteboardVersionsParams{
		Cutoff: timestampOf(cutoff), HeldHubs: hubs, HeldAccounts: accounts, Batch: boundedInt32(batch),
	})
	if err != nil {
		return 0, documentRetentionFailed("ageing out board versions", err)
	}
	room := batch - int(versions)
	if room <= 0 || !threads {
		return int(versions), nil
	}
	resolved, err := queries.DeleteAgedWhiteboardThreads(ctx, sqlc.DeleteAgedWhiteboardThreadsParams{
		Cutoff: timestampOf(cutoff), HeldHubs: hubs, HeldAccounts: accounts, Batch: boundedInt32(room),
	})
	if err != nil {
		return 0, documentRetentionFailed("ageing out resolved board threads", err)
	}
	return int(versions + resolved), nil
}

// CountAged counts the versions and - with threads - the threads due, up to ceiling.
func (WhiteboardHistoryAging) CountAged(
	ctx context.Context, cutoff time.Time, heldHubs, heldAccounts []shared.ID, threads bool, ceiling int,
) (int, error) {
	queries, err := queriesFrom(ctx)
	if err != nil {
		return 0, err
	}
	hubs, accounts, err := heldArrays(heldHubs, heldAccounts)
	if err != nil {
		return 0, err
	}
	versions, err := queries.CountAgedWhiteboardVersions(ctx, sqlc.CountAgedWhiteboardVersionsParams{
		Cutoff: timestampOf(cutoff), HeldHubs: hubs, HeldAccounts: accounts, Ceiling: boundedInt32(ceiling),
	})
	if err != nil {
		return 0, documentRetentionFailed("counting aged board versions", err)
	}
	if !threads {
		return min(int(versions), ceiling), nil
	}
	resolved, err := queries.CountAgedWhiteboardThreads(ctx, sqlc.CountAgedWhiteboardThreadsParams{
		Cutoff: timestampOf(cutoff), HeldHubs: hubs, HeldAccounts: accounts, Ceiling: boundedInt32(ceiling),
	})
	if err != nil {
		return 0, documentRetentionFailed("counting aged board threads", err)
	}
	return min(int(versions+resolved), ceiling), nil
}

func heldArrays(hubs, accounts []shared.ID) (heldHubs, heldAccounts []pgtype.UUID, err error) {
	if heldHubs, err = uuidsOf(hubs); err != nil {
		return nil, nil, err
	}
	heldAccounts, err = uuidsOf(accounts)
	return heldHubs, heldAccounts, err
}
