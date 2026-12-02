// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/identity"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// PartsReading answers, per reader, an entry's parent in another place and its progress (UC-WRK-48
// checks 2 and 3, security-performance.md §3): a parent out of reach shows without its id, and a
// child or part the reader may not read is not counted. Computed at the read, never stored.
type PartsReading struct {
	Items repository.Items
	Parts repository.ItemParts
	// Batch reads a page's group heads in one statement; unwired, a group answers no head.
	Batch      repository.ItemBatch
	Containers repository.Containers
	// Anchored answers how far the reader reaches into an entry's collection: a reader of shared
	// entries alone counts only the children their list shows.
	Anchored Anchored
	// Reader asks a batch of places at once, without writing a refusal.
	Reader Reader
	// Figures adds up what lies below a page's entries for `rollup`; unwired, it is refused.
	Figures repository.ItemFigures
	// Gate answers whether a parent's own collection hides its level (UC-WRK-48 check 4); unwired,
	// no parent reads hidden.
	Gate       EntryGate
	UnitOfWork persistence.UnitOfWork
	// Estimates answers `expand=estimate`; unwired, no entry carries one.
	Estimates EstimateReading
}

// Wired reports whether the reading has what it needs; unwired, an answer carries neither member.
func (r PartsReading) Wired() bool {
	return r.Parts != nil && r.Anchored != nil && r.Reader != nil
}

// decorate gives one entry's answer its parent in another place and its progress.
func (r PartsReading) decorate(ctx context.Context, actor appshared.ActorContext, out usecase.Output, item domain.WorkItem) (usecase.Output, error) {
	if !r.Wired() {
		return out, nil
	}
	refs, err := r.parentsOf(ctx, actor, []domain.WorkItem{item})
	if err != nil {
		return nil, err
	}
	if ref, ok := refs[item.ID]; ok {
		out["part_of"] = ref
	}
	progress, err := r.progressOf(ctx, actor, []domain.WorkItem{item})
	if err != nil {
		return nil, err
	}
	out["progress"] = progressOutput(progress[item.ID])
	return out, nil
}

// parentsOf answers, for each entry among items with a parent in another place, that parent as the
// reader may see it.
func (r PartsReading) parentsOf(ctx context.Context, actor appshared.ActorContext, items []domain.WorkItem) (map[shared.ID]usecase.Output, error) {
	refs := map[shared.ID]usecase.Output{}
	type held struct {
		parent     domain.WorkItem
		collection domain.Container
	}
	parents := map[shared.ID]held{}
	if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for _, item := range items {
			if item.PartOf.IsZero() {
				continue
			}
			if _, read := parents[item.PartOf]; read {
				continue
			}
			parent, err := r.Items.Find(ctx, item.PartOf)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			collection, err := r.Containers.Find(ctx, parent.CollectionID)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			parents[parent.ID] = held{parent: parent, collection: collection}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	ids := make([]shared.ID, 0, len(parents))
	paths := make([][]identity.Scope, 0, len(parents))
	for id, h := range parents {
		ids = append(ids, id)
		paths = append(paths, append(containerPath(h.collection), identity.ItemScope(id)))
	}
	allowed := []bool{}
	if len(paths) > 0 {
		var err error
		if allowed, err = r.Reader.Permitted(ctx, actor, access.Request{
			Permission: service.PermissionRead, Action: ItemReadAction, TokenScope: itemsRead,
			TargetType: itemTarget, On: access.ItemSubject{Does: service.ItemRead},
		}, paths); err != nil {
			return nil, err
		}
	}
	readable := make([]domain.WorkItem, 0, len(ids))
	for i, id := range ids {
		if i < len(allowed) && allowed[i] {
			readable = append(readable, parents[id].parent)
		}
	}
	hidden, err := r.hiddenOf(ctx, actor, readable)
	if err != nil {
		return nil, err
	}
	seen := map[shared.ID]usecase.Output{}
	for _, parent := range readable {
		seen[parent.ID] = parentRef(parent, parents[parent.ID].collection.ParentID, hidden[parent.ID])
	}
	for _, item := range items {
		if item.PartOf.IsZero() {
			continue
		}
		if ref, ok := seen[item.PartOf]; ok {
			refs[item.ID] = ref
			continue
		}
		// Missing, trashed beyond reach and forbidden read alike: no id (T-36).
		refs[item.ID] = usecase.Output{"available": false}
	}
	return refs, nil
}

// progressOf counts, for each entry among items, its children and its parts one level down,
// neither archived nor trashed, that the reader may read.
func (r PartsReading) progressOf(ctx context.Context, actor appshared.ActorContext, items []domain.WorkItem) (map[shared.ID]domain.Progress, error) {
	return r.progressIn(ctx, actor, items, nil)
}

// progressIn is progressOf with the collections the caller has read already, which are not read
// again.
func (r PartsReading) progressIn(
	ctx context.Context, actor appshared.ActorContext, items []domain.WorkItem, known map[shared.ID]domain.Container,
) (map[shared.ID]domain.Progress, error) {
	progress := map[shared.ID]domain.Progress{}
	if !r.Wired() || len(items) == 0 {
		return progress, nil
	}
	byCollection := map[shared.ID][]shared.ID{}
	all := make([]shared.ID, 0, len(items))
	for _, item := range items {
		byCollection[item.CollectionID] = append(byCollection[item.CollectionID], item.ID)
		all = append(all, item.ID)
	}
	for collectionID, ids := range byCollection {
		readable, err := r.readableChildrenIn(ctx, actor, collectionID, known)
		if err != nil {
			return nil, err
		}
		var tree map[shared.ID]domain.Progress
		if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			tree, err = r.Parts.ChildProgress(ctx, ids, readable)
			return err
		}); err != nil {
			return nil, err
		}
		for id, p := range tree {
			progress[id] = domain.Combine(progress[id], p)
		}
	}
	var counts []repository.PartCount
	if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		counts, err = r.Parts.PartProgress(ctx, all)
		return err
	}); err != nil {
		return nil, err
	}
	collections := make([]shared.ID, 0, len(counts))
	for _, c := range counts {
		collections = append(collections, c.CollectionID)
	}
	readable, err := r.readableCollectionsIn(ctx, actor, collections, known)
	if err != nil {
		return nil, err
	}
	for _, c := range counts {
		if readable[c.CollectionID] {
			progress[c.PartOf] = domain.Combine(progress[c.PartOf], c.Progress)
		}
	}
	return progress, nil
}

// readableChildren bounds the children counted in one collection: nil where the reader reaches the
// whole of it, else the entries shared with them - what their list of children shows.
func (r PartsReading) readableChildren(ctx context.Context, actor appshared.ActorContext, collectionID shared.ID) ([]shared.ID, error) {
	return r.readableChildrenIn(ctx, actor, collectionID, nil)
}

func (r PartsReading) readableChildrenIn(
	ctx context.Context, actor appshared.ActorContext, collectionID shared.ID, known map[shared.ID]domain.Container,
) ([]shared.ID, error) {
	collection, read := known[collectionID]
	if !read {
		if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			collection, err = r.Containers.Find(ctx, collectionID)
			return err
		}); err != nil {
			return nil, err
		}
	}
	reach, err := r.Anchored.ReachInto(ctx, actor, access.Request{
		Permission: service.PermissionRead, Path: containerPath(collection),
		Action: ItemReadAction, TokenScope: itemsRead, TargetType: containerTarget, TargetID: collection.ID,
	}, collection.ID)
	if err != nil {
		return nil, err
	}
	if reach.All {
		return nil, nil
	}
	return append([]shared.ID{}, reach.Shared...), nil
}

// readableCollections answers which of the collections the reader may read, asked as one batch.
func (r PartsReading) readableCollections(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) (map[shared.ID]bool, error) {
	return r.readableCollectionsIn(ctx, actor, ids, nil)
}

func (r PartsReading) readableCollectionsIn(
	ctx context.Context, actor appshared.ActorContext, ids []shared.ID, known map[shared.ID]domain.Container,
) (map[shared.ID]bool, error) {
	readable := map[shared.ID]bool{}
	distinct := []shared.ID{}
	seen := map[shared.ID]bool{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			distinct = append(distinct, id)
		}
	}
	if len(distinct) == 0 {
		return readable, nil
	}
	found := make([]domain.Container, 0, len(distinct))
	var unread []shared.ID
	for _, id := range distinct {
		if collection, read := known[id]; read {
			found = append(found, collection)
		} else {
			unread = append(unread, id)
		}
	}
	if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for _, id := range unread {
			collection, err := r.Containers.Find(ctx, id)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			found = append(found, collection)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	paths := make([][]identity.Scope, 0, len(found))
	for _, c := range found {
		paths = append(paths, containerPath(c))
	}
	if len(paths) == 0 {
		return readable, nil
	}
	allowed, err := r.Reader.Permitted(ctx, actor, access.Request{
		Permission: service.PermissionRead, Action: ItemReadAction, TokenScope: itemsRead, TargetType: containerTarget,
	}, paths)
	if err != nil {
		return nil, err
	}
	for i, c := range found {
		readable[c.ID] = i < len(allowed) && allowed[i]
	}
	return readable, nil
}

// parentRef is a parent in another place as a reader who may read it sees it (EntryParentRef);
// hidden is whether its own collection hides its level.
func parentRef(parent domain.WorkItem, hubID shared.ID, hidden bool) usecase.Output {
	out := usecase.Output{
		"available": true, "id": parent.ID.String(), "title": parent.Title,
		"collection_id": parent.CollectionID.String(), "type": string(parent.Type),
		"level": parent.EffectiveLevel(), "status": stringOrNil(parent.Status),
		"is_completed": parent.Completion.IsCompleted, "trashed": parent.DeletedAt != nil, "hidden": hidden,
	}
	if !hubID.IsZero() {
		out["hub_id"] = hubID.String()
	}
	return out
}

// hiddenOf answers, for each of parents the reader may read, whether its own collection hides its
// level - the mark an entry's own read carries as `hidden.level`.
func (r PartsReading) hiddenOf(ctx context.Context, actor appshared.ActorContext, parents []domain.WorkItem) (map[shared.ID]bool, error) {
	hidden := make(map[shared.ID]bool, len(parents))
	marks, err := r.Gate.marksOf(ctx, r.UnitOfWork, actor, parents)
	if err != nil {
		return nil, err
	}
	for id, mark := range marks {
		hidden[id] = mark.Level
	}
	return hidden, nil
}

// progressOutput is the progress as the contract spells it (EntryProgress).
func progressOutput(p domain.Progress) map[string]any {
	return map[string]any{"done": p.Done, "total": p.Total}
}

// Heads answers the heads of a page's groups as the reader may see them, each with its progress
// (contract §5, data.md §8.4): one batched read of the heads, one Reader.Permitted batch, and the
// progress of the permitted ones together. A head out of reach, or not found, is absent.
func (r PartsReading) Heads(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) (map[shared.ID]usecase.Output, error) {
	heads := map[shared.ID]usecase.Output{}
	seen, collections, err := r.permitted(ctx, actor, ids)
	if err != nil || len(seen) == 0 {
		return heads, err
	}
	progress, err := r.progressIn(ctx, actor, seen, collections)
	if err != nil {
		return nil, err
	}
	hidden, err := r.hiddenOf(ctx, actor, seen)
	if err != nil {
		return nil, err
	}
	for _, head := range seen {
		ref := parentRef(head, collections[head.CollectionID].ParentID, hidden[head.ID])
		ref["progress"] = progressOutput(progress[head.ID])
		heads[head.ID] = ref
	}
	return heads, nil
}

// Permitted answers which of ids the reader may read as S1 asks it, per entry, so that a share of
// the entry alone counts: one batched read and one Reader.Permitted batch.
func (r PartsReading) Permitted(ctx context.Context, actor appshared.ActorContext, ids []shared.ID) ([]shared.ID, error) {
	seen, _, err := r.permitted(ctx, actor, ids)
	if err != nil {
		return nil, err
	}
	permitted := make([]shared.ID, 0, len(seen))
	for _, item := range seen {
		permitted = append(permitted, item.ID)
	}
	return permitted, nil
}

// Expansion is what a page asked of PartsReading.Page (contract §5): each member is answered only
// where it was asked.
type Expansion struct{ Parts, Progress, PartsIn, Estimate bool }

// Expanded reads which of the four a read's input asked for.
func Expanded(in usecase.Input) Expansion {
	return Expansion{
		Parts: in.Bool("expand_part_of"), Progress: in.Bool("expand_progress"), PartsIn: in.Bool("expand_parts_in"),
		Estimate: in.Bool("expand_estimate"),
	}
}

// Page gives the rows of a page their parent in another place and their progress, as decorate
// gives one entry its own: one batched read of the parents, one Reader.Permitted batch
// for them, and the progress of the whole page together (data.md §8.4). Unwired, the rows stay as
// they are.
func (r PartsReading) Page(
	ctx context.Context, actor appshared.ActorContext, asked Expansion, items []domain.WorkItem, out usecase.Output,
) (usecase.Output, error) {
	if asked.Estimate {
		estimates, err := r.Estimates.of(ctx, actor, items)
		if err != nil {
			return nil, err
		}
		stampRows(out, func(row usecase.Output) {
			id, _ := row["id"].(string)
			if estimate, held := estimates[shared.ID(id)]; held {
				row["estimate"] = estimate
			}
		})
	}
	if (!asked.Parts && !asked.Progress && !asked.PartsIn) || !r.Reads() || len(items) == 0 {
		return out, nil
	}
	var partsIn map[shared.ID]usecase.Output
	if asked.PartsIn {
		var err error
		if partsIn, err = r.partsIn(ctx, actor, items); err != nil {
			return nil, err
		}
	}
	var refs map[shared.ID]usecase.Output
	if asked.Parts {
		ids := make([]shared.ID, 0, len(items))
		for _, item := range items {
			if !item.PartOf.IsZero() {
				ids = append(ids, item.PartOf)
			}
		}
		seen, collections, err := r.permitted(ctx, actor, ids)
		if err != nil {
			return nil, err
		}
		hidden, err := r.hiddenOf(ctx, actor, seen)
		if err != nil {
			return nil, err
		}
		parents := make(map[shared.ID]usecase.Output, len(seen))
		for _, parent := range seen {
			parents[parent.ID] = parentRef(parent, collections[parent.CollectionID].ParentID, hidden[parent.ID])
		}
		refs = make(map[shared.ID]usecase.Output, len(items))
		for _, item := range items {
			if item.PartOf.IsZero() {
				continue
			}
			if ref, ok := parents[item.PartOf]; ok {
				refs[item.ID] = ref
				continue
			}
			// Missing, trashed beyond reach and forbidden read alike: no id (T-36).
			refs[item.ID] = usecase.Output{"available": false}
		}
	}
	var progress map[shared.ID]domain.Progress
	if asked.Progress {
		var err error
		if progress, err = r.progressOf(ctx, actor, items); err != nil {
			return nil, err
		}
	}
	stamp := func(rows []usecase.Output) {
		for _, row := range rows {
			id, _ := row["id"].(string)
			if ref, held := refs[shared.ID(id)]; held {
				row["part_of"] = ref
			}
			if asked.Progress {
				row["progress"] = progressOutput(progress[shared.ID(id)])
			}
			if in, held := partsIn[shared.ID(id)]; held {
				row["parts_in"] = in
			}
		}
	}
	stampRows(out, func(row usecase.Output) { stamp([]usecase.Output{row}) })
	return out, nil
}

// stampRows calls each with every row of a page, those of its groups included.
func stampRows(out usecase.Output, each func(usecase.Output)) {
	if rows, ok := out["data"].([]usecase.Output); ok {
		for _, row := range rows {
			each(row)
		}
	}
	if groups, ok := out["groups"].([]usecase.Output); ok {
		for _, group := range groups {
			if rows, ok := group["data"].([]usecase.Output); ok {
				for _, row := range rows {
					each(row)
				}
			}
		}
	}
}

// partsIn answers, for each of items with parts in other places, the hubs those parts stand in
// (EntryPartsIn): a hub is named where the reader may read a collection there holding a part - the
// parts its progress counts - and every other hub is counted without its name (UC-WRK-48 check 2).
func (r PartsReading) partsIn(ctx context.Context, actor appshared.ActorContext, items []domain.WorkItem) (map[shared.ID]usecase.Output, error) {
	ids := make([]shared.ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	var counts []repository.PartCount
	collections := map[shared.ID]domain.Container{}
	hubs := map[shared.ID]domain.Container{}
	if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if counts, err = r.Parts.PartProgress(ctx, ids); err != nil {
			return err
		}
		for _, c := range counts {
			if _, read := collections[c.CollectionID]; read {
				continue
			}
			collection, err := r.Containers.Find(ctx, c.CollectionID)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			collections[collection.ID] = collection
		}
		return nil
	}); err != nil {
		return nil, err
	}
	readableIDs := make([]shared.ID, 0, len(collections))
	for id := range collections {
		readableIDs = append(readableIDs, id)
	}
	readable, err := r.readableCollectionsIn(ctx, actor, readableIDs, collections)
	if err != nil {
		return nil, err
	}
	named := map[shared.ID]map[shared.ID]bool{}
	unnamed := map[shared.ID]map[shared.ID]bool{}
	for _, c := range counts {
		collection, held := collections[c.CollectionID]
		if !held {
			continue
		}
		hub := collection.ParentID
		if hub.IsZero() {
			hub = collection.ID
		}
		into := unnamed
		if readable[collection.ID] {
			into = named
		}
		if into[c.PartOf] == nil {
			into[c.PartOf] = map[shared.ID]bool{}
		}
		into[c.PartOf][hub] = true
	}
	if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for _, of := range named {
			for id := range of {
				if _, read := hubs[id]; read {
					continue
				}
				hub, err := r.Containers.Find(ctx, id)
				if err != nil {
					return err
				}
				hubs[id] = hub
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	answers := map[shared.ID]usecase.Output{}
	for _, id := range ids {
		if len(named[id]) == 0 && len(unnamed[id]) == 0 {
			continue
		}
		shown := make([]domain.Container, 0, len(named[id]))
		for hub := range named[id] {
			shown = append(shown, hubs[hub])
		}
		slices.SortFunc(shown, func(a, b domain.Container) int {
			if a.Name != b.Name {
				return strings.Compare(a.Name, b.Name)
			}
			return strings.Compare(a.ID.String(), b.ID.String())
		})
		out := make([]map[string]any, 0, len(shown))
		for _, hub := range shown {
			out = append(out, map[string]any{
				"id": hub.ID.String(), "name": hub.Name, "icon": stringOrNil(hub.Icon), "color_token": stringOrNil(hub.ColorToken),
			})
		}
		others := 0
		for hub := range unnamed[id] {
			if !named[id][hub] {
				others++
			}
		}
		answers[id] = usecase.Output{"hubs": out, "others": others}
	}
	return answers, nil
}

// Reads reports whether Permitted and Heads answer; unwired, they answer none.
func (r PartsReading) Reads() bool { return r.Wired() && r.Batch != nil }

func (r PartsReading) permitted(
	ctx context.Context, actor appshared.ActorContext, ids []shared.ID,
) ([]domain.WorkItem, map[shared.ID]domain.Container, error) {
	collections := map[shared.ID]domain.Container{}
	if !r.Reads() || len(ids) == 0 {
		return nil, collections, nil
	}
	var found []domain.WorkItem
	if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		if found, err = r.Batch.FindMany(ctx, ids); err != nil {
			return err
		}
		for _, head := range found {
			if _, read := collections[head.CollectionID]; read {
				continue
			}
			collection, err := r.Containers.Find(ctx, head.CollectionID)
			if errors.Is(err, shared.ErrNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			collections[collection.ID] = collection
		}
		return nil
	}); err != nil {
		return nil, nil, err
	}
	held := make([]domain.WorkItem, 0, len(found))
	paths := make([][]identity.Scope, 0, len(found))
	for _, head := range found {
		if collection, ok := collections[head.CollectionID]; ok {
			held = append(held, head)
			paths = append(paths, append(containerPath(collection), identity.ItemScope(head.ID)))
		}
	}
	if len(paths) == 0 {
		return nil, collections, nil
	}
	allowed, err := r.Reader.Permitted(ctx, actor, access.Request{
		Permission: service.PermissionRead, Action: ItemReadAction, TokenScope: itemsRead,
		TargetType: itemTarget, On: access.ItemSubject{Does: service.ItemRead},
	}, paths)
	if err != nil {
		return nil, nil, err
	}
	seen := make([]domain.WorkItem, 0, len(held))
	for i, head := range held {
		if i < len(allowed) && allowed[i] {
			seen = append(seen, head)
		}
	}
	return seen, collections, nil
}

// AddsUp reports whether `rollup` can be answered.
func (r PartsReading) AddsUp() bool { return r.Wired() && r.Figures != nil }

// Rollups gives the rows of a page and its groups' heads the figures asked over what lies below
// each (contract §5, data.md §8.2): the reader's bound per collection as progress counts it
// (readableChildren), and one statement per custom key asked - one for the dates alone.
func (r PartsReading) Rollups(
	ctx context.Context, actor appshared.ActorContext, rollups []view.Rollup, items []domain.WorkItem, out usecase.Output,
) (usecase.Output, error) {
	heads := headsAnswered(out)
	if len(rollups) == 0 || len(items)+len(heads) == 0 {
		return out, nil
	}
	var whole, readable []shared.ID
	ids := make([]shared.ID, 0, len(items)+len(heads))
	bounded := map[shared.ID]bool{}
	anchors := make([]domain.WorkItem, 0, len(items)+len(heads))
	anchors = append(append(anchors, items...), heads...)
	for _, item := range anchors {
		ids = append(ids, item.ID)
		if bounded[item.CollectionID] {
			continue
		}
		bounded[item.CollectionID] = true
		bound, err := r.readableChildren(ctx, actor, item.CollectionID)
		if err != nil {
			return nil, err
		}
		if bound == nil {
			whole = append(whole, item.CollectionID)
			continue
		}
		readable = append(readable, bound...)
	}
	keys := view.RollupKeys(rollups)
	if len(keys) == 0 {
		keys = []string{""}
	}
	figures := make(map[string]map[shared.ID]repository.DescendantFigure, len(keys))
	if err := r.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		for _, key := range keys {
			read, err := r.Figures.DescendantFigures(ctx, ids, whole, readable, key)
			if err != nil {
				return err
			}
			figures[key] = read
		}
		return nil
	}); err != nil {
		return nil, err
	}
	dates := figures[keys[0]]
	stamp := func(rows []usecase.Output) {
		for _, row := range rows {
			id, _ := row["id"].(string)
			answered := make(map[string]any, len(rollups))
			for _, rollup := range rollups {
				key, custom := view.CustomField(rollup.Field)
				if custom {
					answered[rollup.Name()] = customFigure(figures[key][shared.ID(id)], rollup.Function)
					continue
				}
				answered[rollup.Name()] = dateFigure(dates[shared.ID(id)], rollup)
			}
			row["rollup"] = answered
			row["rollup_truncated"] = dates[shared.ID(id)].Truncated
		}
	}
	if rows, ok := out["data"].([]usecase.Output); ok {
		stamp(rows)
	}
	if groups, ok := out["groups"].([]usecase.Output); ok {
		for _, group := range groups {
			if rows, ok := group["data"].([]usecase.Output); ok {
				stamp(rows)
			}
			if head, ok := group["head"].(usecase.Output); ok && head["available"] == true {
				stamp([]usecase.Output{head})
			}
		}
	}
	return out, nil
}

// headsAnswered are the available heads of a page's groups, each as far as its figures need it:
// its id and its collection.
func headsAnswered(out usecase.Output) []domain.WorkItem {
	groups, _ := out["groups"].([]usecase.Output)
	heads := make([]domain.WorkItem, 0, len(groups))
	for _, group := range groups {
		head, ok := group["head"].(usecase.Output)
		if !ok || head["available"] != true {
			continue
		}
		id, err := shared.ParseID(head.String("id"))
		if err != nil {
			continue
		}
		collection, err := shared.ParseID(head.String("collection_id"))
		if err != nil {
			continue
		}
		heads = append(heads, domain.WorkItem{ID: id, CollectionID: collection})
	}
	return heads
}

func customFigure(figure repository.DescendantFigure, function view.RollupFunction) any {
	value := figure.Sum
	switch function {
	case view.RollupMin:
		value = figure.Min
	case view.RollupMax:
		value = figure.Max
	}
	if value == nil {
		return nil
	}
	return *value
}

func dateFigure(figure repository.DescendantFigure, rollup view.Rollup) any {
	var at *time.Time
	switch {
	case rollup.Field == view.FieldStartAt && rollup.Function == view.RollupMin:
		at = figure.StartMin
	case rollup.Field == view.FieldStartAt:
		at = figure.StartMax
	case rollup.Function == view.RollupMin:
		at = figure.DueMin
	default:
		at = figure.DueMax
	}
	return timeOrNil(at)
}
