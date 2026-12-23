// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package backup

import (
	"context"

	"github.com/Jersyfi/hubtask/core/application/archive"
)

// A live document holds its page's or board's text and goes only with it, by a trigger on the
// owner's removal. One written without its owner would keep that text for ever, so a restore writes
// a live document's row only where its owner stands (backup-restore.md §7).

// ownerKeptOut answers whether the row belongs to the live document of a page or board this restore
// keeps out. Not a withholding of the document itself: its log names it by identity and by kind,
// each on its own, and a kind withheld would keep out every other page's log.
func (s *state) ownerKeptOut(entity archive.Entity, record archive.Record) bool {
	if !entity.IsLiveDocument() {
		return false
	}
	table, id := archive.LiveDocumentOwner(record.Data)
	return s.withheld[table][id]
}

// ownerLanded answers whether the page or board a live document's row belongs to is in the target.
// Its owner may be absent without being withheld: an attempt before this one withheld it, or the
// archive holds a document whose owner was gone when it was taken.
func (s *state) ownerLanded(ctx context.Context, entity archive.Entity, data map[string]any) (bool, error) {
	if !entity.IsLiveDocument() {
		return true, nil
	}
	table, id := archive.LiveDocumentOwner(data)
	if table == "" || id == "" {
		return false, nil
	}
	if landed, asked := s.landed[table][id]; asked {
		return landed, nil
	}
	held, err := s.applier.Import.Holds(ctx, table, map[string]any{"id": id})
	if err != nil {
		return false, err
	}
	s.land(table, id)
	s.landed[table][id] = held
	return held, nil
}
