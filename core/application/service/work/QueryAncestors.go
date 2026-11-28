// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"strconv"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// ancestorsOf reads the ancestors `with_ancestors` answers beside a page (contract §5): the tree
// ancestors of every kept row inside the scope, and a root's parent in another place where it
// lies in the scope and the reader may read it, as S1 asks it per entry. Two batched reads a
// page; more than view.MaxAncestors candidates are refused before either runs.
func (h QueryItems) ancestorsOf(
	ctx context.Context, actor appshared.ActorContext, spec view.Spec, anchor repository.Anchor,
	result repository.ItemQueryResult,
) ([]domain.WorkItem, error) {
	if !spec.WithAncestors {
		return nil, nil
	}
	if !h.Parts.Reads() {
		return nil, shared.ErrValidation.WithDetail("query.key_not_here").
			WithParams(map[string]string{"field": "with_ancestors"})
	}
	rows := everyItem(result)
	held := make(map[shared.ID]bool, len(rows))
	for _, item := range rows {
		held[item.ID] = true
	}
	var tree []shared.ID
	for _, item := range rows {
		for _, id := range ancestorIDs(item, anchor) {
			if !held[id] {
				held[id] = true
				tree = append(tree, id)
			}
		}
	}
	if err := refuseTooMany(len(tree)); err != nil {
		return nil, err
	}
	var found []domain.WorkItem
	if len(tree) > 0 {
		if err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			var err error
			found, err = h.Parts.Batch.FindMany(ctx, tree)
			return err
		}); err != nil {
			return nil, err
		}
	}
	found = liveFor(spec, found)
	if anchor.Kind == repository.AnchorItem {
		return h.Gate.narrow(ctx, h.UnitOfWork, actor, found)
	}
	// A parent in another place hangs only from a root (the CHECK of part_of_id), so it is asked of
	// the kept rows and the ancestors just read.
	var across []shared.ID
	for _, item := range append(append([]domain.WorkItem{}, rows...), found...) {
		if !item.PartOf.IsZero() && !held[item.PartOf] {
			held[item.PartOf] = true
			across = append(across, item.PartOf)
		}
	}
	if err := refuseTooMany(len(tree) + len(across)); err != nil {
		return nil, err
	}
	parents, collections, err := h.Parts.permitted(ctx, actor, across)
	if err != nil {
		return nil, err
	}
	for _, parent := range liveFor(spec, parents) {
		inScope := parent.CollectionID == anchor.CollectionID
		if anchor.Kind == repository.AnchorHub {
			inScope = collections[parent.CollectionID].ParentID == anchor.HubID
		}
		if inScope {
			found = append(found, parent)
		}
	}
	return h.Gate.narrow(ctx, h.UnitOfWork, actor, found)
}

// ancestorIDs is an entry's tree ancestors inside the scope, the root first: below the scope's
// entry for an entry scope, every one otherwise.
func ancestorIDs(item domain.WorkItem, anchor repository.Anchor) []shared.ID {
	ids := domain.PathIDs(item.Path)
	if len(ids) == 0 {
		return nil
	}
	ids = ids[:len(ids)-1]
	if anchor.Kind == repository.AnchorItem {
		for i, id := range ids {
			if id == anchor.ItemID {
				return ids[i+1:]
			}
		}
		return nil
	}
	return ids
}

// liveFor keeps what the query itself would keep of archived and trashed entries.
func liveFor(spec view.Spec, items []domain.WorkItem) []domain.WorkItem {
	kept := items[:0:0]
	for _, item := range items {
		if (item.DeletedAt != nil && !spec.IncludeTrashed) || (item.ArchivedAt != nil && !spec.IncludeArchived) {
			continue
		}
		kept = append(kept, item)
	}
	return kept
}

func refuseTooMany(count int) error {
	if count <= view.MaxAncestors {
		return nil
	}
	return shared.ErrValidation.WithDetail("query.ancestors_too_many").
		WithParams(map[string]string{"limit": strconv.Itoa(view.MaxAncestors)}).
		WithFields(shared.FieldError{Path: "/with_ancestors", Code: "query.ancestors_too_many"})
}

// withAncestorRows puts each ancestor before the first row below it, a root's parent in another
// place before the root, and marks every row matched or not; unasked, the rows stay as they are.
func withAncestorRows(
	rows []usecase.Output, items []domain.WorkItem, ancestors []domain.WorkItem, answered map[shared.ID]usecase.Output, asked bool,
) []usecase.Output {
	if !asked {
		return rows
	}
	byID := make(map[shared.ID]domain.WorkItem, len(ancestors))
	for _, ancestor := range ancestors {
		byID[ancestor.ID] = ancestor
	}
	placed := map[shared.ID]bool{}
	out := make([]usecase.Output, 0, len(rows))
	place := func(id shared.ID) {
		if row, ok := answered[id]; ok && !placed[id] {
			placed[id] = true
			out = append(out, row)
		}
	}
	for i, item := range items {
		chain := domain.PathIDs(item.Path)
		if len(chain) > 0 {
			chain = chain[:len(chain)-1]
		}
		top := item
		if len(chain) > 0 {
			if root, ok := byID[chain[0]]; ok {
				top = root
			}
		}
		if !top.PartOf.IsZero() {
			place(top.PartOf)
		}
		for _, id := range chain {
			place(id)
		}
		rows[i]["matched"] = true
		out = append(out, rows[i])
	}
	return out
}
