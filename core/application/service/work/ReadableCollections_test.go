// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"fmt"
	"strconv"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// pagedCollections answers the ordered read page by page, as the adapter does, and counts the
// statements it was asked for.
type pagedCollections struct {
	rows  []repository.CollectionInHub
	calls int
}

func (c *pagedCollections) InOrder(_ context.Context, query repository.CollectionQuery) (repository.CollectionPage, error) {
	c.calls++
	from := 0
	if query.Page.Cursor != "" {
		from, _ = strconv.Atoi(query.Page.Cursor)
	}
	to := min(from+query.Page.Size, len(c.rows))
	page := repository.CollectionPage{Collections: c.rows[from:to]}
	if to < len(c.rows) {
		page.Info = repository.PageInfo{HasMore: true, NextCursor: strconv.Itoa(to)}
	}
	return page, nil
}

func wideHub(count int) *pagedCollections {
	store := &pagedCollections{}
	for i := range count {
		id := shared.MustParseID(fmt.Sprintf("0192f000-0000-7000-8000-%012d", 100000+i))
		store.rows = append(store.rows, repository.CollectionInHub{Collection: collectionFixture(id, hubID, "C")})
	}
	return store
}

// The readable collections of a hub at the bound are read in the adapter's largest pages: two
// statements for MaxSummaryCollections, not ten.
func TestTheReadableCollectionsAreReadInTheFewestPages(t *testing.T) {
	h := newLevelHarness()
	store := wideHub(MaxSummaryCollections)
	queries := QueryItems{Collections: store, Reader: placeSight{}, UnitOfWork: h.uow}

	readable, err := queries.readableCollections(t.Context(), actor(), "parent")
	if err != nil {
		t.Fatal(err)
	}
	if len(readable) != MaxSummaryCollections || store.calls != 2 {
		t.Errorf("%d collections in %d statements, want %d in 2", len(readable), store.calls, MaxSummaryCollections)
	}
}
