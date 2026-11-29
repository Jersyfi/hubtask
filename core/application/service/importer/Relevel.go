// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package importer

import (
	"context"
	"slices"

	"github.com/Jersyfi/hubtask/core/application/archive"
	repository "github.com/Jersyfi/hubtask/core/application/repository/importer"
	domain "github.com/Jersyfi/hubtask/core/domain/model/importer"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// Hierarchies answers the hierarchy of one collection, its ladder in force and the workspace's
// rank: the one hierarchy factory (work.Ladders).
type Hierarchies interface {
	For(ctx context.Context, collection work.Container) (service.Hierarchy, error)
}

// relevelAll holds every entry the file brings to the ladder of the collection it lands in
// (application.md §5): the restore's applier writes rows and judges no placement. A collection
// the import creates has no layer of its own yet, so the hub's ladder is the one in force there.
func (r Runner) relevelAll(
	ctx context.Context, scope persistence.Scope, run domain.Run, collection work.Container, result *repository.Result,
) error {
	if r.Ladders == nil || len(result.Records["work_items"]) == 0 {
		return nil
	}
	var refused []domain.Refusal
	var dropped map[string]bool
	err := r.UnitOfWork.WithinReadOnly(ctx, scope, func(ctx context.Context) error {
		read := map[string]service.Hierarchy{}
		ladderFor := func(id string) (service.Hierarchy, error) {
			if h, ok := read[id]; ok {
				return h, nil
			}
			place := work.Container{ID: shared.ID(id), TenantID: run.TenantID, Type: work.ContainerCollection, ParentID: run.HubID}
			if collection.ID.String() == id {
				place = collection
			}
			h, err := r.Ladders.For(ctx, place)
			if err == nil {
				read[id] = h
			}
			return h, err
		}
		var err error
		refused, dropped, err = relevel(result.Records["work_items"], result.Rows, ladderFor)
		return err
	})
	if err != nil {
		return err
	}
	if len(dropped) > 0 {
		withoutDropped(result, dropped)
	}
	result.Refused = append(result.Refused, refused...)
	slices.SortStableFunc(result.Refused, func(a, b domain.Refusal) int { return a.Row - b.Row })
	return nil
}

// placedEntry is an entry where the pass put it: as the hierarchy reads it, the hierarchy of its
// place, and its depth as the converters store it.
type placedEntry struct {
	item   work.WorkItem
	ladder service.Hierarchy
	stored int
}

// relevel places each entry, parents first, on its place's ladder. One deeper than MaxDepth stands
// beside its parent under the parent's own parent; one on a level the place leaves out, or which
// the ladder does not allow under its parent, takes the default level there, else the first rung
// that takes it. Each such entry is named (CodeRowRelevelled); one no rung takes is refused with
// what hangs on it. A re-levelled entry keeps the rank both ways with its parent in another place
// and its parts (RankHolds): where that breaks, the part is refused.
func relevel(
	records []archive.Record, rows map[string]int, ladderFor func(collection string) (service.Hierarchy, error),
) ([]domain.Refusal, map[string]bool, error) {
	at := map[string]*placedEntry{}
	dropped := map[string]bool{}
	moved := map[string]bool{}
	var refused []domain.Refusal
	for _, record := range records {
		data, id := record.Data, record.ID
		text := func(key string) string { value, _ := data[key].(string); return value }
		if dropped[text("parent_id")] {
			dropped[id] = true
			continue
		}
		h, err := ladderFor(text("collection_id"))
		if err != nil {
			return nil, nil, err
		}
		shape := work.ItemType(text("type"))
		level := work.WorkItem{Type: shape, Level: text("level")}.EffectiveLevel()
		above := at[text("parent_id")]
		rehung := false
		for above != nil && above.item.Depth >= service.MaxDepth {
			above, rehung = at[above.item.ParentID.String()], true
		}
		spot, standsOn, err := placeEntry(h, at, above, level, shape)
		if err != nil || rehung {
			if spot, standsOn, shape, err = defaultPlace(h, at, above, shape); err != nil {
				dropped[id] = true
				refused = append(refused, domain.Refusal{Row: rows[id], Code: domain.CodeRowLevelRefused})
				continue
			}
		}
		entryID := shared.ID(id)
		placed := &placedEntry{
			item: work.WorkItem{
				ID: entryID, Type: shape, Level: work.StoredLevel(standsOn), ParentID: spot.ParentID,
				Path: spot.PathOf(entryID), Depth: spot.Depth, PartOf: shared.ID(text("part_of_id")),
			},
			ladder: h,
		}
		if above != nil {
			placed.stored = above.stored + 1
		}
		at[id] = placed
		if rehung || standsOn != level || shape != work.ItemType(text("type")) {
			moved[id] = true
			refused = append(refused, domain.Refusal{Row: rows[id], Code: domain.CodeRowRelevelled, Fields: []string{standsOn}})
		}
		if shape != work.ItemType(text("type")) {
			// A type stands on one shape; an entry that changed its shape takes its level's own.
			data["entry_type"] = nil
		}
		if moved[id] || placed.item.Path != text("path") {
			data["type"], data["level"] = string(shape), nil
			if stored := work.StoredLevel(standsOn); stored != "" {
				data["level"] = stored
			}
			data["parent_id"], data["path"], data["depth"] = nil, placed.item.Path, placed.stored
			if !spot.ParentID.IsZero() {
				data["parent_id"] = spot.ParentID.String()
			}
		}
	}
	refused = append(refused, rankBreaks(records, at, moved, dropped, rows)...)
	return refused, dropped, nil
}

// placeEntry asks the ladder to place an entry on level under above, its run of same-level
// ancestors counted first.
func placeEntry(
	h service.Hierarchy, at map[string]*placedEntry, above *placedEntry, level string, shape work.ItemType,
) (service.Placement, string, error) {
	var parent *work.WorkItem
	run := 0
	if above != nil {
		item := above.item
		parent = &item
		for up := above; up != nil && up.item.EffectiveLevel() == level; up = at[up.item.ParentID.String()] {
			run++
		}
	}
	return h.PlaceOn(parent, level, shape, run)
}

// defaultPlace answers the default level of the entry's shape under above, else the first rung of
// the ladder that takes an entry there.
func defaultPlace(
	h service.Hierarchy, at map[string]*placedEntry, above *placedEntry, shape work.ItemType,
) (service.Placement, string, work.ItemType, error) {
	var parent *work.WorkItem
	if above != nil {
		item := above.item
		parent = &item
	}
	if level, err := h.DefaultLevel(parent, shape); err == nil {
		if spot, standsOn, err := placeEntry(h, at, above, level, shape); err == nil {
			return spot, standsOn, shape, nil
		}
	}
	var last error
	for _, rung := range h.Ladder() {
		spot, standsOn, err := placeEntry(h, at, above, rung.Key, rung.Type)
		if err == nil {
			return spot, standsOn, rung.Type, nil
		}
		last = err
	}
	if last == nil {
		last = shared.ErrValidation.WithDetail("items.level_required")
	}
	return service.Placement{}, "", "", last
}

// rankBreaks refuses each part whose parent in another place, both in the file, no longer ranks
// above it after either was re-levelled.
func rankBreaks(
	records []archive.Record, at map[string]*placedEntry, moved, dropped map[string]bool, rows map[string]int,
) []domain.Refusal {
	var refused []domain.Refusal
	for _, record := range records {
		part, ok := at[record.ID]
		if !ok || dropped[record.ID] || part.item.PartOf.IsZero() {
			continue
		}
		parent, ok := at[part.item.PartOf.String()]
		if !ok || dropped[parent.item.ID.String()] || (!moved[record.ID] && !moved[parent.item.ID.String()]) {
			continue
		}
		if part.ladder.RankHolds(part.item.EffectiveLevel(), parent.item.EffectiveLevel(), nil) != nil {
			dropped[record.ID] = true
			refused = append(refused, domain.Refusal{Row: rows[record.ID], Code: domain.CodeRowLevelRefused, Fields: []string{"part_of_id"}})
		}
	}
	return refused
}
