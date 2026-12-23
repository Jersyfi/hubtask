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

// ReviewPageRepository finds the hub list's pages due for review in one statement
// (db/queries/Page.sql, ListPagesToReviewByHub).
type ReviewPageRepository struct{}

func NewReviewPageRepository() ReviewPageRepository { return ReviewPageRepository{} }

var _ repository.ReviewPages = ReviewPageRepository{}

// PagesToReview answers, per hub named, the owner's pages whose verification ran out by now.
func (ReviewPageRepository) PagesToReview(
	ctx context.Context, owner shared.ID, hubIDs []shared.ID, now time.Time,
) (map[shared.ID][]shared.ID, error) {
	found := make(map[shared.ID][]shared.ID, len(hubIDs))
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
	rows, err := queries.ListPagesToReviewByHub(ctx, sqlc.ListPagesToReviewByHubParams{
		HubIds: hubs, OwnerID: ownerID, Now: timestampOf(now),
	})
	if err != nil {
		return nil, shared.ErrUnavailable.WithDetail("postgres.query_failed").
			WithCause(fmt.Errorf("reading the pages to review by hub: %w", err))
	}
	for _, row := range rows {
		hub, err := idFrom(row.HubID)
		if err != nil {
			return nil, err
		}
		page, err := idFrom(row.ID)
		if err != nil {
			return nil, err
		}
		found[hub] = append(found[hub], page)
	}
	return found, nil
}
