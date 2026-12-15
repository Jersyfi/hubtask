// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package whiteboard

import (
	"context"
	"strings"

	searchrepo "github.com/Jersyfi/hubtask/core/application/repository/search"
	"github.com/Jersyfi/hubtask/core/application/service/search"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Finder finds the boards whose titles or words hold the words, in the hubs the reader may read -
// the question ReadWhiteboard asks of one (UC-WRK-18 check 9, UC-CNV-01 check 25).
type Finder struct {
	Studio Studio
	Names  searchrepo.Names
}

// Find narrows the candidates to the readable hubs: the boards found by their titles first, then
// those found by their words alone. A board found by its words carries the passage round them,
// made for the hits shown alone (specification.md §10.4: a passage reads all of a board's words).
func (f Finder) Find(ctx context.Context, actor appshared.ActorContext, q search.Question) (search.Found, error) {
	if actor.RequireScope(boardsRead) != nil {
		return search.Found{}, nil
	}
	var named, worded []searchrepo.Row
	rows, err := search.Within(ctx, f.Studio.UnitOfWork, actor, func(ctx context.Context, ask searchrepo.Ask) ([]searchrepo.Row, error) {
		var err error
		if named, err = f.Names.Whiteboards(ctx, ask); err != nil || len(ask.Terms) == 0 {
			return named, err
		}
		if worded, err = f.Names.WhiteboardWords(ctx, ask); err != nil {
			return nil, err
		}
		return joined(named, worded), nil
	}, q.Ask())
	if err != nil || len(rows) == 0 {
		return search.Found{}, err
	}
	hubs := make([]shared.ID, len(rows))
	for i, row := range rows {
		hubs[i] = row.HubID
	}
	readable, err := f.Studio.searchable(ctx, actor, q, hubs)
	if err != nil {
		return search.Found{}, err
	}
	allowed := make([]bool, len(rows))
	for i, row := range rows {
		allowed[i] = readable[row.HubID]
	}
	found := search.Narrowed(rows, allowed, q.Size, func(row searchrepo.Row) search.Hit {
		return search.Hit{ID: row.ID, HubID: row.HubID, Title: row.Title, UpdatedAt: row.UpdatedAt}
	})
	// Both reads are bounded apart: there may be more only where one of them filled its batch.
	found.More = len(named) >= search.Scan || len(worded) >= search.Scan
	return found, f.passages(ctx, actor, q.Terms, named, worded, found.Hits)
}

// searchable answers, of the hubs given, those the reader reads and whose whiteboards are on: a hub
// with the module off finds none of its boards, as every other door refuses them (UC-INS-21 check 5).
func (s Studio) searchable(ctx context.Context, actor appshared.ActorContext, q search.Question, hubs []shared.ID) (map[shared.ID]bool, error) {
	readable, err := s.readableHubs(ctx, actor, hubs)
	if err != nil {
		return nil, err
	}
	for hub, may := range readable {
		if !may {
			continue
		}
		if readable[hub], err = q.On(ctx, actor, hub, module.Whiteboard); err != nil {
			return nil, err
		}
	}
	return readable, nil
}

// passages gives each hit shown that was found by its words the passage round them. The words'
// index holds the title too, so a board its title found may get a passage that marks nothing; it
// gets none, as a passage of other words would show and hand no word to the board.
func (f Finder) passages(ctx context.Context, actor appshared.ActorContext, terms []string, named, worded []searchrepo.Row, hits []search.Hit) error {
	byWords := make(map[shared.ID]bool, len(worded))
	for _, row := range worded {
		byWords[row.ID] = true
	}
	var boards []shared.ID
	for _, hit := range hits {
		if byWords[hit.ID] {
			boards = append(boards, hit.ID)
		}
	}
	if len(boards) == 0 {
		return nil
	}
	var passage map[shared.ID]string
	if err := f.Studio.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		passage, err = f.Names.WhiteboardPassages(ctx, boards, terms)
		return err
	}); err != nil {
		return err
	}
	for _, row := range named {
		if !strings.Contains(passage[row.ID], "«") {
			delete(passage, row.ID)
		}
	}
	for i := range hits {
		hits[i].Snippet = passage[hits[i].ID]
	}
	return nil
}

// joined is the boards found by their titles, then those found by their words alone.
func joined(named, worded []searchrepo.Row) []searchrepo.Row {
	rows := make([]searchrepo.Row, 0, len(named)+len(worded))
	seen := make(map[shared.ID]bool, len(named))
	for _, row := range named {
		seen[row.ID] = true
		rows = append(rows, row)
	}
	for _, row := range worded {
		if !seen[row.ID] {
			rows = append(rows, row)
		}
	}
	return rows
}
