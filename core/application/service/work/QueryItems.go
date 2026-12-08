// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"errors"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/access"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	domain "github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/core/domain/service"
	"github.com/Jersyfi/hubtask/core/port/audit"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// QueryItemsName is the catalogue name (core/application/catalogue).
const QueryItemsName = "QueryItems"

// QueryItems answers the query language: one filter over one anchored scope, sorted, paged, and
// optionally grouped into the columns a board draws (api-guidelines.md §3).
//
// It lives in this package rather than in a `view` one of its own, although the catalogue groups it
// with the saved views. What it reads is work items, and it answers them through this package's
// projection, its authorisation path, its page size and its label expansion - four things a second
// package would have to import or copy. `view` is for SavedView, which stores a query rather than
// running one; the *grammar* is already in core/domain/model/view, where project-structure.md §1
// puts it.
type QueryItems struct {
	Items      repository.Items
	ItemLabels repository.ItemLabels
	// Tallies counts what each entry holds, for `expand=counts`. Absent where the use case is
	// composed into something that never asks (an export, a view's preview).
	Tallies    repository.ItemTallies
	Containers repository.Containers
	// Fields answers what a custom field the query ranges, sorts or groups over holds (F-2).
	Fields     repository.CustomFields
	Authorizer Authorizer
	UnitOfWork persistence.UnitOfWork
	Clock      clock.Clock
	// Gate marks what each entry's collection hides of it.
	Gate EntryGate
	// Counter answers CountWithin; nil where nothing asks it.
	Counter repository.ItemCounter
	// Groups reads the people of `my-groups` and `members("…")`; unwired, both are refused.
	Groups GroupPeople
	// Time decides whose time `time.logged` counts; unwired, the reader's own alone.
	Time TimeReach
	// Critical answers `plan.critical`; unwired, it is refused.
	Critical CriticalPath
	// Levels answers `level`, as a leaf and as a grouping; unwired, it is refused.
	Levels repository.Levels
	// Collections and Reader decide the collections whose parents in another place `parent`
	// answers (UC-WRK-48); unwired, it is refused.
	Collections repository.Collections
	Reader      Reader
	// Parts answers the head of each group of a grouping by parent, with its progress; unwired,
	// a group answers no head.
	Parts PartsReading
	// Weeks answers the calendar `due_bucket`'s week ends by; unwired, Monday to Friday.
	Weeks WeekCalendars
	// GoalPlaces answers where the goals a `goals` leaf or grouping reads stand; with Reader it
	// decides which the reader reads. Unwired, `goals` is refused.
	GoalPlaces GoalPlaces
	// GoalsInUse answers whether Goals is in use at a goal's place; a goal where it is off is read
	// by no grouping or filter. Unwired, it refuses the field as GoalPlaces does.
	GoalsInUse EstimateOptions
}

// Execute answers the query.
//
// Three steps, in this order. The placeholders are resolved first because it costs nothing and a
// query that cannot be resolved is one nobody should read a row for. The anchor is then read and
// the permission asked about it - once, for the whole result, exactly as ListWorkItems asks about
// the collection it was given: the client named the scope, so a refusal is a refusal rather than an
// empty page - and somebody who holds only individual shares inside it queries those. Only
// then does the compiled statement run.
func (h QueryItems) Execute(
	ctx context.Context, actor appshared.ActorContext, spec view.Spec,
) (repository.ItemQueryResult, error) {
	resolved, anchor, lens, err := h.admitted(ctx, actor, spec)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	var result repository.ItemQueryResult
	err = h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		search, err := h.search(ctx, actor, resolved, anchor)
		if err != nil {
			return err
		}
		result, err = h.Items.Query(ctx, search)
		return err
	})
	if err != nil {
		return repository.ItemQueryResult{}, err
	}
	if result.Ancestors, err = h.ancestorsOf(ctx, actor, resolved, anchor, result); err != nil {
		return repository.ItemQueryResult{}, err
	}
	if resolved.GroupBy.Field.Name == view.FieldDueBucket {
		week := resolved.GroupBy.Due.Week
		result.Week = &week
	}
	return h.narrowed(ctx, lens, result)
}

// CountWithin counts what the query keeps, asked exactly as Execute asks it, and how many of
// those within keeps too, without reading a row (UC-SVC-03 check 10). It needs Counter.
func (h QueryItems) CountWithin(
	ctx context.Context, actor appshared.ActorContext, spec view.Spec, within view.Node,
) (repository.ItemCount, error) {
	if h.Counter == nil {
		return repository.ItemCount{}, shared.ErrInternal.WithDetail("query.counter_unwired")
	}
	resolved, anchor, _, err := h.admitted(ctx, actor, spec)
	if err != nil {
		return repository.ItemCount{}, err
	}
	var count repository.ItemCount
	err = h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		search, err := h.search(ctx, actor, resolved, anchor)
		if err != nil {
			return err
		}
		count, err = h.Counter.CountWithin(ctx, search, within)
		return err
	})
	return count, err
}

// admitted resolves the placeholders, reads the anchor and asks READ about it, and starts the
// field lens - everything a query asks before a statement runs.
func (h QueryItems) admitted(
	ctx context.Context, actor appshared.ActorContext, spec view.Spec,
) (view.Spec, repository.Anchor, *FieldLens, error) {
	resolved, err := h.resolvePlaceholders(ctx, actor, spec)
	if err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}

	anchor, container, err := h.anchor(ctx, actor, resolved.Scope)
	if err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}

	if err := h.Authorizer.Authorize(ctx, actor, access.Request{
		Permission: service.PermissionRead,
		Path:       containerPath(container),
		Action:     ItemReadAction,
		TokenScope: itemsRead,
		TargetType: containerTarget,
		TargetID:   container.ID,
	}); err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}
	// Asked only once READ is granted: the time module and the scheduler are asked as the reader.
	if resolved.Filter, err = h.askedKeys(ctx, actor, resolved.Filter, anchor, container); err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}
	if resolved, err = answerLevels(ctx, actor, h.UnitOfWork, h.Levels, resolved, hubOfAnchor(container)); err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}
	if resolved, err = answerDue(ctx, actor, h.UnitOfWork, h.Clock, h.Weeks, resolved, hubOfAnchor(container)); err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}
	if resolved, err = h.answerReadable(ctx, actor, resolved); err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}
	lens, err := h.lens(ctx, actor, container, resolved)
	if err != nil {
		return view.Spec{}, repository.Anchor{}, nil, err
	}
	return resolved, anchor, lens, nil
}

// search is the statement's input, the custom fields shaped by their definitions; it runs inside
// the read transaction.
func (h QueryItems) search(
	ctx context.Context, actor appshared.ActorContext, resolved view.Spec, anchor repository.Anchor,
) (repository.ItemSearch, error) {
	scope := anchor.CollectionID
	if anchor.Kind == repository.AnchorHub {
		scope = anchor.HubID
	}
	shaped, err := shapeCustomFields(ctx, h.Fields, resolved, scope)
	if err != nil {
		return repository.ItemSearch{}, err
	}
	if err := h.rollupAsked(ctx, resolved.Rollup, scope); err != nil {
		return repository.ItemSearch{}, err
	}
	return repository.ItemSearch{
		Anchor: anchor, Spec: shaped,
		// The searcher's language, for MATCHES to read the words under. The entry's own is what
		// its document was built under, and the two are deliberately different questions
		// (ADR-0034, ItemSearch.Language).
		Language: actor.Locale,
	}, nil
}

// lens starts the narrowing of the answer, and refuses a query that ranges, sorts or groups over
// a field hidden from the reader (UC-ID-27 check 3).
func (h QueryItems) lens(
	ctx context.Context, actor appshared.ActorContext, anchor domain.Container, spec view.Spec,
) (*FieldLens, error) {
	if !h.Gate.Sight.Wired() {
		return nil, nil
	}
	lens, err := h.Gate.Sight.Lens(ctx, h.UnitOfWork, actor)
	if err != nil {
		return nil, err
	}
	hidden, err := lens.HiddenFrom(ctx, containerPath(anchor), spec.CustomKeys())
	if err != nil {
		return nil, err
	}
	return lens, refuseHidden(hidden)
}

// narrowed takes the hidden fields out of every entry of the answer, grouped or not.
func (h QueryItems) narrowed(
	ctx context.Context, lens *FieldLens, result repository.ItemQueryResult,
) (repository.ItemQueryResult, error) {
	if lens.Empty() {
		return result, nil
	}
	var err error
	if result.Items, err = lens.Items(ctx, h.UnitOfWork, result.Items); err != nil {
		return repository.ItemQueryResult{}, err
	}
	if result.Ancestors, err = lens.Items(ctx, h.UnitOfWork, result.Ancestors); err != nil {
		return repository.ItemQueryResult{}, err
	}
	groups := make([]repository.ItemGroup, len(result.Groups))
	for i, group := range result.Groups {
		if group.Items, err = lens.Items(ctx, h.UnitOfWork, group.Items); err != nil {
			return repository.ItemQueryResult{}, err
		}
		groups[i] = group
	}
	result.Groups = groups
	return result, nil
}

// resolvePlaceholders replaces `@me`, the date anchors and the group words in the query's filter.
func (h QueryItems) resolvePlaceholders(
	ctx context.Context, actor appshared.ActorContext, spec view.Spec,
) (view.Spec, error) {
	groups, err := askGroups(ctx, actor, h.Groups, spec.Filter)
	if err != nil {
		return view.Spec{}, err
	}
	resolved, err := resolveFilter(h.Clock, actor, spec.Filter, "/filter", groups)
	if err != nil {
		return view.Spec{}, err
	}
	spec.Filter = resolved
	return spec, nil
}

// resolveFilter replaces `@me` and the date anchors with the values only the server knows.
//
// **One grammar read twice has to mean one resolution too** (ADR-0064): the query and the search
// both call this. A reader that skipped it would let `assignee_id EQ @me` parse, validate, and
// reach the compiler unresolved - where it is `ErrInternal` with `query.placeholder_unresolved`,
// because a placeholder at the adapter is a defect in the use case, and a filter as ordinary as
// "mine" would answer a 500.
//
// The zone is the actor's, which is what api-guidelines.md §3 means by "resolved server-side in the
// actor's time zone": somebody in Auckland asking for what is due today is asking about their day.
// A zone the installation cannot resolve falls back to UTC rather than refusing - the preference
// was accepted when it was stored, and a query is not where to discover that the zone database has
// moved on.
//
// A nil filter is nothing to resolve, which is what a search with words and no narrowing is.
func resolveFilter(
	source clock.Clock, actor appshared.ActorContext, filter *view.Node, path string, groups map[string][]shared.ID,
) (*view.Node, error) {
	if filter == nil {
		return nil, nil
	}

	resolved, err := filter.Resolve(view.Resolution{
		Now:      source.Now(),
		Location: actorLocation(actor),
		ActorID:  actor.AccountID,
		Groups:   groups,
	}.WithWeekStart(actor.WeekStart), path)
	if err != nil {
		return nil, err
	}
	return &resolved, nil
}

// anchor reads what the scope names and reports both the resolved anchor and the container the
// permission is asked about.
//
// A hub, a collection and an entry are three different reads and one question. The container comes
// back as well as the anchor because it is what the path is built from: a membership held at the
// hub applies downwards, so the check needs the container's place in the tree rather than its
// identifier (domain-model.md §3.2).
func (h QueryItems) anchor(
	ctx context.Context, actor appshared.ActorContext, scope view.Scope,
) (repository.Anchor, domain.Container, error) {
	var (
		anchor    repository.Anchor
		container domain.Container
	)

	err := h.UnitOfWork.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		if !scope.ItemID.IsZero() {
			item, err := h.Items.Find(ctx, scope.ItemID)
			if err != nil {
				if errors.Is(err, shared.ErrNotFound) {
					return scopeNotFound("/scope/item_id", scope.ItemID)
				}
				return err
			}
			collection, err := findCollection(ctx, h.Containers, item.CollectionID)
			if err != nil {
				return err
			}

			container = collection
			anchor = repository.Anchor{
				Kind:               repository.AnchorItem,
				CollectionID:       item.CollectionID,
				ItemID:             item.ID,
				PathPrefix:         item.Path,
				IncludeDescendants: scope.IncludeDescendants,
			}
			return nil
		}

		found, err := h.Containers.Find(ctx, scope.ContainerID)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return scopeNotFound("/scope/container_id", scope.ContainerID)
			}
			return err
		}

		container = found
		if found.Type == domain.ContainerHub {
			// A hub holds no items of its own; what it scopes is the items of its collections. The
			// flag is therefore not passed on - "one level below a hub" would be a level of
			// collections, and this query answers entries.
			anchor = repository.Anchor{
				Kind: repository.AnchorHub, HubID: found.ID, IncludeDescendants: true,
			}
			return nil
		}
		anchor = repository.Anchor{
			Kind:               repository.AnchorCollection,
			CollectionID:       found.ID,
			IncludeDescendants: scope.IncludeDescendants,
		}
		return nil
	})
	if err != nil {
		return repository.Anchor{}, domain.Container{}, err
	}
	return anchor, container, nil
}

// scopeNotFound is the one answer for a scope that is not there and for one that belongs to another
// tenant. Row level security has already made the second look like the first, and telling them
// apart would confirm that an identifier exists somewhere (multi-tenancy.md §2).
func scopeNotFound(path string, id shared.ID) error {
	return shared.ErrNotFound.
		WithDetail("query.scope_not_found").
		WithParams(map[string]string{"scope": id.String()}).
		WithFields(shared.FieldError{Path: path, Code: "query.scope_not_found"})
}

// Descriptor is the catalogue entry.
//
// The filter, the ordering and the grouping are declared as documents rather than as fields of
// their own, because they are a grammar: what may go in them is answered by
// `GET /meta/capabilities` under `query_fields`, which is a list this installation computes and not
// one a schema could pin. An agent reads that manifest for the same reason a client does
// (ai-first.md §1.1).
func (h QueryItems) Descriptor() usecase.Descriptor {
	return usecase.Descriptor{
		Name:       QueryItemsName,
		Permission: service.PermissionRead,
		Summary: "Searches entries on any level inside one hub, collection or " +
			"entry: a filter of field, operator and value combined with AND, OR and NOT, an " +
			"ordering, cursor paging, and an optional grouping into the columns a board draws. " +
			"The fields and operators this installation serves are listed by /meta/capabilities " +
			"under query_fields; anything else is refused by name rather than ignored.",
		SideEffects: "None. Reads only.",
		TokenScope:  itemsRead,
		ReadOnly:    true,
		Input: []usecase.Field{
			{
				Name: "scope_container_id", Kind: usecase.KindID,
				Description: "The hub or collection to search in. Exactly one scope is required.",
			},
			{
				Name: "scope_item_id", Kind: usecase.KindID,
				Description: "The entry whose subtree is searched. Exactly one scope is required.",
			},
			{
				Name: "include_descendants", Kind: usecase.KindBool,
				Description: "Searches the whole subtree, which is the default. False narrows the " +
					"scope to one level: the entries directly in the collection, or the direct " +
					"children of the entry.",
			},
			{
				Name: "q", Kind: usecase.KindString,
				Description: "The filter and the order as one Hubtask query instead of filter and " +
					"sort, in either spelling: who: me, none is: open due: <today sort: -updated, " +
					"or status = open AND custom_fields.priority >= 3 ORDER BY due_at DESC. " +
					"GET /query/keys lists the keys of the first; free words find entries by " +
					"their words. In the second, comparisons are " +
					"=, !=, <, <=, >, >=, ~ (contains), IN (...), NOT IN (...), IS EMPTY, " +
					"IS NOT EMPTY, BETWEEN ... AND ..., CONTAINS, CONTAINS ANY (...), CONTAINS ALL (...), " +
					"STARTS WITH and MATCHES, joined by AND, OR, NOT and brackets; texts quoted. " +
					"Held to the same fields, operators and bounds as filter.",
			},
			{
				Name: "filter", Kind: usecase.KindObject,
				Description: "The filter tree: a leaf of field, op and value, or a combination of " +
					"op AND, OR or NOT with nodes. At most five levels and fifty nodes. A value " +
					"beginning with @ is resolved on the server: @me, @today, @end_of_month, each " +
					"optionally with an ISO 8601 offset such as @today+P3D.",
			},
			{
				Name: "sort", Kind: usecase.KindList,
				Description: "The ordering, most significant first: objects of field, dir (ASC or " +
					"DESC) and nulls (FIRST or LAST). Defaults to the manual order, and always " +
					"ends on the identifier so that a cursor is unambiguous.",
			},
			{
				Name: "group_by", Kind: usecase.KindObject,
				Description: "The board projection: field, limit_per_group and groups_cursor. Each " +
					"group carries its own rows and its own cursor. A grouped query takes no cursor of " +
					"its own - a column is paged by asking for that column. Grouped by parent, parent_id, " +
					"ancestor.<key> or labels, a response holds at most 200 groups and " +
					"groups_page.next_cursor, sent as groups_cursor, continues them.",
			},
			{
				Name: "include_archived", Kind: usecase.KindBool,
				Description: "Keeps archived entries in the result.",
			},
			{
				Name: "include_trashed", Kind: usecase.KindBool,
				Description: "Keeps entries that are in the trash in the result.",
			},
			{
				Name: "cursor", Kind: usecase.KindString,
				Description: "The next_cursor of the previous page. Opaque: it is produced by this " +
					"server and is not to be constructed or parsed.",
			},
			{
				Name: "size", Kind: usecase.KindInt,
				Description: "Rows per page, 1 to 200. Defaults to 50.",
			},
			{
				Name: "count", Kind: usecase.KindString,
				Enum: []string{string(view.CountNone), string(view.CountEstimated), string(view.CountExact)},
				Description: "`exact` answers the size of the whole result in a second query. " +
					"`estimated` is not served.",
			},
			{
				Name: "expand_labels", Kind: usecase.KindBool,
				Description: "Includes the labels each entry carries, read for the whole result in " +
					"one query. Omitted leaves the field out of the answer entirely.",
			},
			{
				Name: "expand_counts", Kind: usecase.KindBool,
				Description: "Includes what each entry holds - its parts and how many are done, its " +
					"comments, its attachments - counted for the whole result in one query. " +
					"Omitted leaves the field out of the answer entirely.",
			},
			expandProgressField, expandPartOfField, expandPartsInField, expandEstimateField,
			{
				Name: "with_ancestors", Kind: usecase.KindBool,
				Description: "The tree: also answers every ancestor of a kept entry within the " +
					"scope and the reader's sight, before it and marked matched false - a parent " +
					"in another place only where the reader may read it. At most 200 ancestors a " +
					"page; more is refused, and a smaller page answers.",
			},
			{
				Name: "rollup", Kind: usecase.KindList,
				Description: "Figures over the entries below each answered entry, at most four, " +
					"each an object of function and field: SUM, MIN or MAX of custom_fields.<key> " +
					"holding a number, an amount or a duration; MIN or MAX of start_at or due_at. " +
					"Counted as the reader may read them, over at most 10 000 below an entry.",
			},
		},
		Audit: usecase.AuditDeclaration{
			Action: ItemReadAction, TargetType: itemTarget,
			Severity: audit.SeverityInfo, Required: false,
		},
		Handler: usecase.HandlerFunc(h.invoke),
	}
}

func (h QueryItems) invoke(
	ctx context.Context, actor appshared.ActorContext, in usecase.Input,
) (usecase.Output, error) {
	spec, err := specOf(in)
	if err != nil {
		return nil, err
	}

	result, err := h.Execute(ctx, actor, spec)
	if err != nil {
		return nil, err
	}

	expand := in.Bool("expand_labels")
	carried, err := labelsOf(ctx, h.UnitOfWork, h.ItemLabels, actor, expand, everyItem(result))
	if err != nil {
		return nil, err
	}
	marks, err := h.Gate.marksOf(ctx, h.UnitOfWork, actor, everyItem(result))
	if err != nil {
		return nil, err
	}
	tallies, err := tallyOf(ctx, h.UnitOfWork, h.Tallies, actor, in.Bool("expand_counts"), everyItem(result))
	if err != nil {
		return nil, err
	}
	heads, err := h.headsOf(ctx, actor, spec, result)
	if err != nil {
		return nil, err
	}
	if spec.GroupBy.Field.Name == view.FieldParent {
		result = sharedParents(result, heads)
	}
	out := queryOutput(result, spec, carried, marks)
	if groups, grouped := out["groups"].([]usecase.Output); grouped && spec.GroupBy.Paged() {
		for _, group := range groups {
			group["head"] = nil
			if key, keyed := group["key"].(string); keyed {
				if head, seen := heads[shared.ID(key)]; seen {
					group["head"] = head
				}
			}
		}
	}
	if out, err = h.Parts.Page(ctx, actor, Expanded(in), everyItem(result), withCounts(out, tallies)); err != nil {
		return nil, err
	}
	return h.Parts.Rollups(ctx, actor, spec.Rollup, everyItem(result), out)
}

// rollupAsked refuses figures before a row is read: unwired, or over a custom field some
// definition in the scope holds as no number, amount or duration.
func (h QueryItems) rollupAsked(ctx context.Context, rollups []view.Rollup, scope shared.ID) error {
	if len(rollups) == 0 {
		return nil
	}
	if !h.Parts.AddsUp() {
		return shared.ErrValidation.WithDetail("query.key_not_here").
			WithParams(map[string]string{"field": "rollup"})
	}
	keys := view.RollupKeys(rollups)
	if len(keys) == 0 {
		return nil
	}
	if h.Fields == nil {
		return shared.ErrInternal.WithDetail("query.custom_fields_unwired")
	}
	kinds, err := h.Fields.KindsByKey(ctx, keys, scope)
	if err != nil {
		return err
	}
	return view.CheckRollupKinds(rollups, kinds, "/rollup")
}

// headsOf reads the heads of a grouping by parent, every group of the page at once, and the
// parents of the unavailable group's parts beside them, so that one Reader.Permitted batch asks
// them all.
func (h QueryItems) headsOf(
	ctx context.Context, actor appshared.ActorContext, spec view.Spec, result repository.ItemQueryResult,
) (map[shared.ID]usecase.Output, error) {
	if !spec.GroupBy.Headed() {
		return nil, nil
	}
	ids := make([]shared.ID, 0, len(result.Groups))
	for _, group := range result.Groups {
		if group.Key == view.GroupUnavailable && spec.GroupBy.Field.Name == view.FieldParent {
			for _, item := range group.Items {
				ids = append(ids, item.PartOf)
			}
			continue
		}
		if id, err := shared.ParseID(group.Key); err == nil && !group.Absent {
			ids = append(ids, id)
		}
	}
	return h.Parts.Heads(ctx, actor, ids)
}

// sharedParents moves the unavailable group's parts whose parent the reader may read after all -
// a share of the parent itself, in a collection they cannot read - into a group of that parent
// before it, as S1 shows the parent. Such a group holds the parts of this page; with
// more parts unavailable it says has_more and carries no cursor: `parent.any:` reads it whole.
func sharedParents(result repository.ItemQueryResult, heads map[shared.ID]usecase.Output) repository.ItemQueryResult {
	at := -1
	for index, group := range result.Groups {
		if group.Key == view.GroupUnavailable {
			at = index
		}
	}
	if at < 0 {
		return result
	}
	unavailable := result.Groups[at]
	var moved []repository.ItemGroup
	position := map[shared.ID]int{}
	kept := make([]domain.WorkItem, 0, len(unavailable.Items))
	for _, item := range unavailable.Items {
		if _, seen := heads[item.PartOf]; !seen {
			kept = append(kept, item)
			continue
		}
		index, known := position[item.PartOf]
		if !known {
			index = len(moved)
			position[item.PartOf] = index
			moved = append(moved, repository.ItemGroup{
				Key: item.PartOf.String(), Info: repository.PageInfo{HasMore: unavailable.Info.HasMore},
			})
		}
		moved[index].Items = append(moved[index].Items, item)
	}
	if len(moved) == 0 {
		return result
	}
	groups := append([]repository.ItemGroup{}, result.Groups[:at]...)
	groups = append(groups, moved...)
	if len(kept) > 0 || unavailable.Info.HasMore {
		unavailable.Items = kept
		groups = append(groups, unavailable)
	}
	result.Groups = append(groups, result.Groups[at+1:]...)
	return result
}

// tallyOf counts what a page of entries holds, or nothing when the caller did not ask - read after
// the permission check, as the labels are, so a refusal pays for no second query.
func tallyOf(
	ctx context.Context, uow persistence.UnitOfWork, tallies repository.ItemTallies,
	actor appshared.ActorContext, expand bool, items []domain.WorkItem,
) (map[shared.ID]repository.ItemTally, error) {
	if !expand || tallies == nil || len(items) == 0 {
		return nil, nil
	}
	ids := make([]shared.ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	var counted map[shared.ID]repository.ItemTally
	err := uow.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
		var err error
		counted, err = tallies.TallyFor(ctx, ids)
		return err
	})
	if err != nil {
		return nil, err
	}
	return counted, nil
}

// withCounts puts each row's counts into the answer - zeros where it holds nothing, because the
// caller asked and none is the answer - in `data` and in every group alike.
func withCounts(out usecase.Output, tallies map[shared.ID]repository.ItemTally) usecase.Output {
	if tallies == nil {
		return out
	}
	stamp := func(rows []usecase.Output) {
		for _, row := range rows {
			id, _ := row["id"].(string)
			tally := tallies[shared.ID(id)]
			row["counts"] = usecase.Output{
				"parts":       tally.Parts,
				"parts_done":  tally.PartsDone,
				"comments":    tally.Comments,
				"attachments": tally.Attachments,
			}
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
		}
	}
	return out
}

// specOf turns what a channel sent into the specification the domain validated.
//
// Every part goes through core/domain/model/view, and none of them is read twice: the grammar
// decides what a field is, what an operator may compare, and what a value has to look like, so this
// function contains no rule of its own beyond the page size the whole product shares.
func specOf(in usecase.Input) (view.Spec, error) {
	containerID, err := in.ID("scope_container_id")
	if err != nil {
		return view.Spec{}, err
	}
	itemID, err := in.ID("scope_item_id")
	if err != nil {
		return view.Spec{}, err
	}

	// Absent means the whole subtree, so the flag is read through Present rather than through Bool:
	// a missing boolean is false, and false is the other instruction.
	includeDescendants := true
	if in.Present("include_descendants") {
		includeDescendants = in.Bool("include_descendants")
	}

	scope, err := view.ParseScope(containerID, itemID, includeDescendants, "/scope")
	if err != nil {
		return view.Spec{}, err
	}
	filterOf, sortOf, filterPath, sortPath := in["filter"], in["sort"], "/filter", "/sort"
	line, err := queryLineOf(in, "q", true)
	if err != nil {
		return view.Spec{}, err
	}
	if line.present {
		filterOf, sortOf, filterPath, sortPath = line.filter, nil, "/q", "/q"
		if line.sort != nil {
			sortOf = line.sort
		}
	}
	filter, err := view.ParseFilter(filterOf, filterPath)
	if err != nil {
		return view.Spec{}, err
	}
	sort, err := view.ParseSort(sortOf, sortPath)
	if err != nil {
		return view.Spec{}, err
	}
	groupBy, err := view.ParseGroupBy(in["group_by"], "/group_by")
	if err != nil {
		return view.Spec{}, err
	}
	count, err := view.ParseCount(in.String("count"), "/count")
	if err != nil {
		return view.Spec{}, err
	}
	rollup, err := view.ParseRollups(in["rollup"], "/rollup")
	if err != nil {
		return view.Spec{}, err
	}

	spec := view.Spec{
		Scope:           scope,
		Filter:          filter,
		Sort:            sort,
		GroupBy:         groupBy,
		IncludeArchived: in.Bool("include_archived") || line.archived,
		IncludeTrashed:  in.Bool("include_trashed") || line.trashed,
		Cursor:          in.String("cursor"),
		Size:            PageSize(in.Int("size")),
		Count:           count,
		WithAncestors:   in.Bool("with_ancestors"),
		Rollup:          rollup,
	}
	if err := spec.Validate(""); err != nil {
		return view.Spec{}, err
	}
	return spec, nil
}

// queryLine is a Hubtask query sent as text in place of filter and sort (ADR-0102).
type queryLine struct {
	present           bool
	filter            any
	sort              []any
	words             string
	archived, trashed bool
}

// queryLineOf reads the text under name in either spelling. One spelling or the other: a line
// beside a tree would leave which one counts to a guess. entries says the free words join the
// tree as a MATCHES leaf; a search keeps them apart to rank by.
func queryLineOf(in usecase.Input, name string, entries bool) (queryLine, error) {
	if !in.Present(name) {
		return queryLine{}, nil
	}
	path := "/" + name
	if in.Present("filter") || in.Present("sort") {
		return queryLine{}, shared.ErrValidation.WithDetail("query.line_with_filter").
			WithFields(shared.FieldError{Path: path, Code: "query.line_with_filter"})
	}
	query, err := view.ParseQuery(in.String(name), path)
	if err != nil {
		return queryLine{}, err
	}
	line := queryLine{present: true, sort: query.Sort, archived: query.IncludeArchived, trashed: query.IncludeTrashed}
	if entries {
		line.filter, err = query.EntryFilter(path)
		return line, err
	}
	line.words = query.Words
	query.Words = ""
	line.filter, err = query.EntryFilter(path)
	return line, err
}

// SpecOfView reads a saved view's stored query as the query it asks - the reading :export gives
// it - for a use case of another package that runs a view.
func SpecOfView(saved view.SavedView) (view.Spec, error) {
	return specOf(usecase.Input(saved.Query))
}

// everyItem is the whole result as one slice: what the label expansion is asked about, whichever
// shape the answer took.
func everyItem(result repository.ItemQueryResult) []domain.WorkItem {
	items := append(append([]domain.WorkItem{}, result.Items...), result.Ancestors...)
	for _, group := range result.Groups {
		items = append(items, group.Items...)
	}
	return items
}

// queryOutput is the answer's shape: `{ data, groups, page, total }` (api-guidelines.md §3).
//
// `data` and `groups` are both always present and the one that does not apply is empty, so that a
// client reads either unconditionally - the same reasoning that puts `parent_id: null` in an item
// rather than leaving the field out.
func queryOutput(
	result repository.ItemQueryResult, spec view.Spec, carried map[shared.ID][]shared.ID,
	marks map[shared.ID]domain.EntryHidden,
) usecase.Output {
	answered := map[shared.ID]usecase.Output{}
	for _, row := range rowsOf(result.Ancestors, carried, marks) {
		row["matched"] = false
		answered[shared.ID(row.String("id"))] = row
	}
	tree := func(items []domain.WorkItem) []usecase.Output {
		return withAncestorRows(rowsOf(items, carried, marks), items, result.Ancestors, answered, spec.WithAncestors)
	}
	out := pageOutput(tree(result.Items), result.Info)
	out["groups"] = groupsOf(result, spec, tree)
	if spec.GroupBy.Paged() {
		out["groups_page"] = pageOutput(nil, result.GroupsInfo)["page"]
	}
	if result.Week != nil {
		out["week"] = weekOutput(*result.Week)
	}
	out["total"] = nil
	if spec.Count == view.CountExact && !result.Uncounted {
		out["total"] = result.Total
	}
	return out
}

// weekOutput is the week a grouping by due_bucket is cut by: its last working day and whose
// calendar decided it.
func weekOutput(week view.DueWeek) usecase.Output {
	by := "WORKSPACE"
	if week.ByHub {
		by = "HUB"
	}
	var ends any
	if week.Worked {
		ends = time.Date(week.Last.Year, week.Last.Month, week.Last.Day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)
	}
	return usecase.Output{"ends_on": ends, "by": by}
}

func groupsOf(
	result repository.ItemQueryResult, spec view.Spec, tree func([]domain.WorkItem) []usecase.Output,
) []usecase.Output {
	groups := make([]usecase.Output, 0, len(result.Groups))

	for _, group := range result.Groups {
		out := pageOutput(tree(group.Items), group.Info)
		out["key"] = nil
		if !group.Absent {
			out["key"] = group.Key
		}
		out["count"] = nil
		if spec.Count == view.CountExact && !result.Uncounted && spec.GroupBy.CountsGroups() {
			out["count"] = group.Total
		}
		groups = append(groups, out)
	}
	return groups
}

// rowsOf is a page of entries as a read answers them, each with its labels where they were asked for
// and its mark where one was answered.
func rowsOf(
	items []domain.WorkItem, carried map[shared.ID][]shared.ID, marks map[shared.ID]domain.EntryHidden,
) []usecase.Output {
	rows := make([]usecase.Output, 0, len(items))
	for _, item := range items {
		rows = append(rows, withHidden(withLabels(ItemOutput(item), item, carried), marks, item.ID))
	}
	return rows
}
