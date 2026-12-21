// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"fmt"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
)

// ReviewCountRepository counts the hub list's pages due for review in one grouped statement
// (db/queries/Page.sql, CountPagesToReviewByHub).
type ReviewCountRepository struct{}

func NewReviewCountRepository() ReviewCountRepository { return ReviewCountRepository{} }

var _ repository.ReviewCounts = ReviewCountRepository{}

// PagesToReview answers, per hub named, the owner's pages whose verification ran out by now.
func (ReviewCountRepository) PagesToReview(
	ctx context.Context, owner shared.ID, hubIDs []shared.ID, now time.Time,
) (map[shared.ID]int, error) {
	found := make(map[shared.ID]int, len(hubIDs))
	if len(hubIDs) == 0 || owner.IsZero() {
		return found, nil
	}
	queries, err := queriesFrom(ctx)
	if err != nil {
		return nil, err
	}
	hubs, err := uuidsOf(hubIDs)
	if err != nil {
		return nil, err
	}
	ownerID, err := uuidOf(owner)
	if err != nil {
		return nil, err
	}
	rows, err := queries.CountPagesToReviewByHub(ctx, sqlc.CountPagesToReviewByHubParams{
		HubIds: hubs, OwnerID: ownerID, Now: timestampOf(now),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("counting the pages to review by hub: %w", err))
	}
	for _, row := range rows {
		id, err := idFrom(row.HubID)
		if err != nil {
			return nil, err
		}
		found[id] = int(row.Pages)
	}
	return found, nil
}
