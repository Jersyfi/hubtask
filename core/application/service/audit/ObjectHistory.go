// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package audit

import (
	"context"
	"reflect"

	repository "github.com/Jersyfi/hubtask/core/application/repository/audit"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	port "github.com/Jersyfi/hubtask/core/port/audit"
)

// The page sizes of an object's history, api-guidelines.md §4's for a list a person reads.
const (
	historyPageSize    = 50
	maxHistoryPageSize = 200
)

// ObjectHistory reads the history of an object that keeps none of its own - a goal, a dashboard, a
// sprint, a release, a time record, a post's settings - from the trail: the successful acts on it,
// newest first (concept §7.3). It decides nothing: the use case of the object's kind has asked
// the object's own read permission before it reads, which is why the whole-trail right of
// ListAuditEntries is not asked here.
type ObjectHistory struct {
	Trail repository.Trail
}

// HistoryQuery names the object and the page.
type HistoryQuery struct {
	TargetType string
	TargetID   shared.ID
	// Actions narrows the history to these whole codes; empty is every act on the object.
	Actions []port.Action
	Cursor  string
	Size    int
}

// Read answers one page; it runs in the caller's transaction. A nil Trail answers an empty page.
func (h ObjectHistory) Read(ctx context.Context, query HistoryQuery) (Page, error) {
	if h.Trail == nil {
		return Page{}, nil
	}
	size := query.Size
	if size <= 0 {
		size = historyPageSize
	}
	filter := repository.Filter{
		TargetType: query.TargetType, TargetID: query.TargetID, Outcome: port.OutcomeSuccess,
		Page: repository.Page{Cursor: query.Cursor, Size: min(size, maxHistoryPageSize)},
	}
	if len(query.Actions) > 0 {
		// The trail's filter is a prefix or whole codes; the first code as the prefix matches only
		// itself among the codes a caller names here.
		filter.ActionPrefix = string(query.Actions[0])
		for _, action := range query.Actions[1:] {
			filter.ActionAlso = append(filter.ActionAlso, string(action))
		}
	}
	page, err := h.Trail.Query(ctx, filter)
	return Page{Records: page.Records, Info: page.Info}, err
}

// HistoryOutput is a page as every door returns it (schema ObjectHistoryPage). Of an entry it
// carries the action, the actor's kind and identifier, the moment and the changed fields; the
// request's context, the labels - so no erased name either -, the outcome and the hashes stay with
// the trail, which only an owner, an administrator or an auditor reads whole.
func HistoryOutput(page Page) usecase.Output {
	data := make([]usecase.Output, 0, len(page.Records))
	for _, record := range page.Records {
		entry := record.Entry
		var actorID any
		if !entry.ActorID.IsZero() {
			actorID = entry.ActorID.String()
		}
		changes := make([]map[string]any, 0, len(entry.Changes))
		for _, change := range changesOutput(entry.Changes) {
			field, _ := change["field"].(string)
			if unchanged(change, entry.Changes[field]) {
				continue
			}
			delete(change, "from_hash")
			delete(change, "to_hash")
			changes = append(changes, change)
		}
		data = append(data, usecase.Output{
			"id": record.ID.String(), "action": string(entry.Action),
			"actor":       usecase.Output{"type": string(entry.ActorKind), "id": actorID},
			"occurred_at": entry.OccurredAt.UTC(), "changes": changes,
		})
	}
	return pageOutput(data, page.Info)
}

// unchanged reports a field an act recorded as it stood, since an update records every field of
// its object: the same open value on both sides, or a sensitive one whose two fingerprints agree -
// both absent where it was empty before and after. An unclassified field is never one: its values
// are not kept at all.
func unchanged(change map[string]any, stored any) bool {
	if raw, ok := stored.(map[string]any); ok && raw["unclassified"] == true {
		return false
	}
	if change["changed"] == true {
		return reflect.DeepEqual(change["from_hash"], change["to_hash"])
	}
	from, hasFrom := change["from"]
	to, hasTo := change["to"]
	return hasFrom && hasTo && reflect.DeepEqual(from, to)
}

// HistoryFields are the inputs every history read takes besides its object.
func HistoryFields(object usecase.Field) []usecase.Field {
	return []usecase.Field{
		object,
		{Name: "cursor", Kind: usecase.KindString, Description: "The opaque cursor of the previous page."},
		{Name: "size", Kind: usecase.KindInt, Description: "How many steps to return, at most 200."},
	}
}

// HistoryHandler is the handler of a history read: the object's identifier from field, the page
// from the cursor and the size.
func HistoryHandler(
	field string, read func(context.Context, appshared.ActorContext, shared.ID, string, int) (Page, error),
) usecase.Handler {
	return usecase.HandlerFunc(func(ctx context.Context, actor appshared.ActorContext, in usecase.Input) (usecase.Output, error) {
		id, err := in.ID(field)
		if err != nil {
			return nil, err
		}
		page, err := read(ctx, actor, id, in.String("cursor"), in.Int("size"))
		if err != nil {
			return nil, err
		}
		return HistoryOutput(page), nil
	})
}
