// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"strconv"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Spec is one query: where to look, what to keep, in which order, how grouped, and how much.
//
// It is the whole of what `POST /items:query` means, and what a saved view stores (domain-model.md
// §5). Everything in it has been through the grammar - a Spec that a use case handed to an adapter
// names only fields this installation serves, only operators those fields permit, and only values
// of the kind they hold.
type Spec struct {
	Scope  Scope
	Filter *Node
	// Sort is never empty by the time an adapter sees it: Sorting fills in the manual order when
	// the caller named none, and the adapter completes every sort with the identifier
	// (api-guidelines.md §3, "sorting always ends implicitly on id ASC").
	Sort    []SortTerm
	GroupBy GroupBy
	// IncludeArchived and IncludeTrashed widen what a query sees. Both default to false, which is
	// what makes the plain query mean "the work that is live".
	IncludeArchived bool
	IncludeTrashed  bool
	Cursor          string
	Size            int
	Count           CountMode
	// WithAncestors answers, beside the rows the filter keeps, their ancestors within the scope
	// and the reader's sight, marked not matched: the tree (contract §5).
	WithAncestors bool
	// Rollup asks, per entry answered, figures over the entries below it (contract §5).
	Rollup []Rollup
	// Goals are the places whose goals a goals leaf or grouping reads, answered by the use case
	// (AnswerGoals).
	Goals GoalPlaces
}

// MaxExportRows bounds one export of a view. Ten times the bulk bound of 500, and the largest
// answer this API composes in one piece: a spreadsheet of five thousand rows is a real export, and
// a person who needs more than that wants a job with a file at the end of it rather than a request
// that holds a connection open (api-guidelines.md §5, T-17).
//
// A bound rather than a silence: a result that reached it is answered whole up to here and says
// so, in the projection and in the response header alike. It lives here beside the query's own
// shape because it is a bound on what a query may answer, and because the capability manifest
// publishes it from the model rather than from a use case.
const MaxExportRows = 5000

// Scope is what a query is anchored to.
//
// Required, and exactly one of the two. An unanchored query is a scan of every item a tenant has,
// and worse than that it is a question authorisation cannot answer in one step: a membership is
// held on a hub or a collection (domain-model.md §3.2), so "everything I may see" would be a
// permission check per row. Naming the anchor makes the check one question with one answer, and a
// refusal a refusal rather than a short page.
type Scope struct {
	// ContainerID is a hub or a collection.
	ContainerID shared.ID
	// ItemID is an entry whose subtree is searched.
	ItemID shared.ID
	// IncludeDescendants searches the whole subtree rather than one level. True unless the caller
	// said otherwise, because the whole subtree is what a view usually means.
	IncludeDescendants bool
	// Workspace is the whole workspace, narrowed inside the statement to the collections the
	// actor reads. Only a summary takes it (ParseSummaryScope): a count across hubs is one bound
	// list of collections, where a page of rows across them would be a permission question per row.
	Workspace bool
}

// ParseSummaryScope reads an aggregation's anchor: ParseScope's, or the whole workspace named
// explicitly. Explicit rather than the absence of an anchor, so that a client that forgot its
// anchor is still refused rather than handed a workspace's numbers.
func ParseSummaryScope(
	containerID, itemID shared.ID, includeDescendants, workspace bool, path string,
) (Scope, error) {
	if !workspace {
		return ParseScope(containerID, itemID, includeDescendants, path)
	}
	if !containerID.IsZero() || !itemID.IsZero() {
		return Scope{}, fieldError(path, "query.scope_ambiguous", nil)
	}
	return Scope{Workspace: true, IncludeDescendants: true}, nil
}

// SortTerm is one ordering, most significant first.
type SortTerm struct {
	Field      Field
	Descending bool
	// NullsFirst places the entries that have no value. Only meaningful for a nullable field, and
	// harmless on any other - a column that is never null has nowhere to put them.
	NullsFirst bool
}

// GroupBy is the board projection: one group per distinct value of one field.
type GroupBy struct {
	Field Field
	// LimitPerGroup is how many entries a group carries. A board column shows a screenful and
	// pages for the rest, which is why this is per group rather than per query.
	LimitPerGroup int
	// Levels are the levels a grouping by level shows, in rank order, answered by the use case
	// (Spec.AnswerLevels); for a grouping by ancestor the one level of its key (Ancestor); empty
	// for every other field.
	Levels []LevelRef
	// Cursor continues the groups of a paged grouping after the last one answered (Paged);
	// opaque here, signed and read by the adapter.
	Cursor string
	// Readable are the collections the reader reads, answered by the use case for a grouping by
	// parent or by ancestor: a part follows its parent in another place only into one of them, and
	// otherwise stands in GroupUnavailable. Nil reads none.
	Readable []shared.ID
	// Options are the groups of a grouping by a MULTI_SELECT field (Listed), in the definitions'
	// order, answered by the use case (Spec.AnswerOptions).
	Options []string
	// Due are the reader's moments a grouping by due_bucket cuts its buckets at, answered by the
	// use case (Spec.AnswerDue).
	Due DueMoments
}

// GroupUnavailable is the key of the one group of entries whose parent is out of the reader's
// reach (contract §5): no head, after the keyed groups and before the entries without a parent.
const GroupUnavailable = "UNAVAILABLE"

// Paged reports whether the groups themselves come in pages of at most MaxGroups: a grouping
// whose groups are data without a bound, one per parent, per label or per goal (data.md §8.3). A grouping
// by level keeps its branch per level and no page.
func (g GroupBy) Paged() bool {
	return g.Headed() || g.Field.Name == FieldLabels || g.Field.Name == FieldGoals
}

// Headed reports whether each group is an entry, answered as its head: grouped by parent or by
// ancestor.
func (g GroupBy) Headed() bool {
	_, ancestor := AncestorField(g.Field.Name)
	return g.Field.Name == FieldParentID || g.Field.Name == FieldParent || ancestor
}

// Unavailable reports whether the grouping has a GroupUnavailable group: a part follows its
// parent in another place only where the reader reads it.
func (g GroupBy) Unavailable() bool {
	_, ancestor := AncestorField(g.Field.Name)
	return g.Field.Name == FieldParent || ancestor
}

// Listed reports whether the groups are a MULTI_SELECT field's options: an entry stands in the
// group of each option it holds, and the groups need no page (Spec.AnswerOptions).
func (g GroupBy) Listed() bool {
	_, custom := CustomField(g.Field.Name)
	shape := g.Field.Custom
	return custom && shape.Defined && !shape.Ambiguous && shape.Listed
}

// Keyed reports whether the statement names each row's group (group_key) rather than the row's own
// value: the paged groupings and the options of a MULTI_SELECT field.
func (g GroupBy) Keyed() bool { return g.Paged() || g.Listed() }

// CountsGroups reports whether an exact count counts each group: where each entry stands in one
// group by a value of its own row. Grouped by labels, by goals, by several choices, by the parent
// across places or by ancestor, the count answers the total alone.
func (g GroupBy) CountsGroups() bool {
	_, ancestor := AncestorField(g.Field.Name)
	return !g.IsZero() && !g.Listed() && !ancestor &&
		g.Field.Name != FieldLabels && g.Field.Name != FieldParent && g.Field.Name != FieldGoals
}

// Ancestor is the level a grouping by ancestor groups on, answered by the use case; a key no level
// has is none, and every entry then stands without an ancestor on it.
func (g GroupBy) Ancestor() (LevelRef, bool) {
	if _, ancestor := AncestorField(g.Field.Name); !ancestor || len(g.Levels) != 1 {
		return LevelRef{}, false
	}
	return g.Levels[0], true
}

// IsZero reports whether the query is ungrouped.
func (g GroupBy) IsZero() bool { return g.Field.Name == "" }

// CountMode says whether the caller wants to know how large the whole result is.
type CountMode string

const (
	// CountNone is the default: paging tells a client whether there is more, which is what a list
	// needs, and counting the rest costs a second pass over them.
	CountNone CountMode = "none"
	// CountExact counts, in a second query with the same filter.
	CountExact CountMode = "exact"
	// CountEstimated is in the contract and is not served. It is refused by name rather than
	// answered with a null total: this API says what it cannot do (api-guidelines.md §6).
	CountEstimated CountMode = "estimated"
)

// The bounds of the parts of a query that are not the filter.
const (
	// MaxSortTerms bounds an ordering. Four keys is more than any view has ever needed, and each
	// one is a comparison the keyset cursor has to carry.
	MaxSortTerms = 4
	// DefaultGroupSize and MaxGroupSize bound a board column, as the contract states them.
	DefaultGroupSize = 50
	MaxGroupSize     = 200
	// MaxGroups bounds the groups of one response where they are pages (GroupBy.Paged): a
	// collection of 400 000 entries holds up to 10^5 parents (data.md §8.3).
	MaxGroups = 200
	// MaxAncestors bounds the ancestors WithAncestors answers on one page; a smaller page answers
	// more (query.ancestors_too_many).
	MaxAncestors = 200
)

// ParseScope reads the anchor and refuses a query that names none or names two.
func ParseScope(containerID, itemID shared.ID, includeDescendants bool, path string) (Scope, error) {
	switch {
	case containerID.IsZero() && itemID.IsZero():
		return Scope{}, fieldError(path, "query.scope_required", nil)
	case !containerID.IsZero() && !itemID.IsZero():
		// Not resolved in the caller's favour. A query naming both a collection and an entry has
		// two ideas of what it is looking in, and answering one of them is how a client comes to
		// believe it searched the other.
		return Scope{}, fieldError(path, "query.scope_ambiguous", nil)
	}
	return Scope{
		ContainerID: containerID, ItemID: itemID, IncludeDescendants: includeDescendants,
	}, nil
}

// ParseSort reads the ordering, or answers the manual order when the caller named none.
//
// The default is `order_key ASC` - the order somebody dragged the entries into, which is what
// every board and every list is drawn in. A query with no sort at all would have the database's
// order, which is no order and would make the cursor meaningless.
func ParseSort(raw any, path string) ([]SortTerm, error) {
	if raw == nil {
		return defaultSort(), nil
	}
	return parseSortTerms(raw, path)
}

// ParseSortOrNone reads the same list and answers **none** where the caller sent none.
//
// The search needs that difference: a query with no sort is in the manual order, and a search with
// no sort is either ranked - where there is nothing to order by - or a work list whose default is
// its own (ADR-0064). One parser, two defaults, and neither of them invented at the call site.
func ParseSortOrNone(raw any, path string) ([]SortTerm, error) {
	if raw == nil {
		return nil, nil
	}
	return parseSortTerms(raw, path)
}

func parseSortTerms(raw any, path string) ([]SortTerm, error) {
	terms, ok := raw.([]any)
	if !ok {
		return nil, fieldError(path, "query.sort_malformed", nil)
	}
	if len(terms) == 0 {
		return defaultSort(), nil
	}
	if len(terms) > MaxSortTerms {
		return nil, fieldError(path, "query.sort_too_long", map[string]string{
			"maximum": strconv.Itoa(MaxSortTerms),
		})
	}

	sort := make([]SortTerm, 0, len(terms))
	seen := make(map[string]bool, len(terms))
	for index, raw := range terms {
		term, err := parseSortTerm(raw, path+"/"+strconv.Itoa(index))
		if err != nil {
			return nil, err
		}
		if seen[term.Field.Name] {
			// The second mention of a field can never change the order the first one established,
			// so it is a client that meant something else - most often a second field it forgot
			// to name.
			return nil, fieldError(path+"/"+strconv.Itoa(index), "query.sort_duplicated",
				map[string]string{"field": term.Field.Name})
		}
		seen[term.Field.Name] = true
		sort = append(sort, term)
	}
	return sort, nil
}

func defaultSort() []SortTerm {
	manual, _ := FieldByName(FieldOrderKey)
	return []SortTerm{{Field: manual}}
}

func parseSortTerm(raw any, path string) (SortTerm, error) {
	document, ok := raw.(map[string]any)
	if !ok {
		return SortTerm{}, fieldError(path, "query.sort_malformed", nil)
	}

	name, _ := document["field"].(string)
	target, err := field(name, path+"/field")
	if err != nil {
		return SortTerm{}, err
	}
	if !target.Sortable {
		return SortTerm{}, fieldError(path+"/field", "query.field_not_sortable", map[string]string{
			"field": target.Name,
		})
	}

	term := SortTerm{Field: target}
	switch direction := strings.TrimSpace(stringOf(document["dir"])); direction {
	case "", "ASC":
	case "DESC":
		term.Descending = true
	default:
		return SortTerm{}, fieldError(path+"/dir", "query.sort_direction_unknown", map[string]string{
			"value": direction,
		})
	}
	switch nulls := strings.TrimSpace(stringOf(document["nulls"])); nulls {
	case "", "LAST":
	case "FIRST":
		term.NullsFirst = true
	default:
		return SortTerm{}, fieldError(path+"/nulls", "query.sort_nulls_unknown", map[string]string{
			"value": nulls,
		})
	}
	return term, nil
}

// ParseGroupBy reads the board projection. An absent group_by is an ungrouped query.
func ParseGroupBy(raw any, path string) (GroupBy, error) {
	if raw == nil {
		return GroupBy{}, nil
	}
	document, ok := raw.(map[string]any)
	if !ok {
		return GroupBy{}, fieldError(path, "query.group_by_malformed", nil)
	}

	name, _ := document["field"].(string)
	target, err := field(name, path+"/field")
	if err != nil {
		return GroupBy{}, err
	}
	if !target.Groupable {
		// Grouping by a timestamp or a title is a question about buckets nobody has defined -
		// by day, by week, by first letter - and inventing one of them here would be a projection
		// the client never asked for.
		return GroupBy{}, fieldError(path+"/field", "query.field_not_groupable", map[string]string{
			"field": target.Name,
		})
	}

	limit := DefaultGroupSize
	if raw, present := document["limit_per_group"]; present && raw != nil {
		number, ok := integerOf(raw)
		if !ok {
			return GroupBy{}, fieldError(path+"/limit_per_group", "query.value_type_invalid", nil)
		}
		limit = GroupSize(int(number))
	}
	group := GroupBy{Field: target, LimitPerGroup: limit}
	if raw, present := document["groups_cursor"]; present && raw != nil {
		cursor, ok := raw.(string)
		if !ok {
			return GroupBy{}, fieldError(path+"/groups_cursor", "query.value_type_invalid", nil)
		}
		// A grouping without pages has nothing to continue, so the cursor is not kept.
		if group.Paged() {
			group.Cursor = cursor
		}
	}
	return group, nil
}

// GroupSize clamps a column's size into the contract's range, for the reason the page size is
// clamped rather than refused: a client asking for more than it can have wants as many as it can.
func GroupSize(requested int) int {
	switch {
	case requested < 1:
		return DefaultGroupSize
	case requested > MaxGroupSize:
		return MaxGroupSize
	default:
		return requested
	}
}

// ParseCount reads what the caller wants to know about the size of the whole result.
func ParseCount(raw string, path string) (CountMode, error) {
	switch mode := CountMode(strings.TrimSpace(raw)); mode {
	case "", CountNone:
		return CountNone, nil
	case CountExact:
		return CountExact, nil
	case CountEstimated:
		return "", fieldError(path, "query.count_not_supported", map[string]string{
			"value": string(CountEstimated),
		})
	default:
		return "", fieldError(path, "query.count_unknown", map[string]string{"value": string(mode)})
	}
}

// Validate is the last question, the one that needs the whole query rather than one part of it.
func (s Spec) Validate(path string) error {
	if s.Cursor != "" && !s.GroupBy.IsZero() {
		// A grouped query has no single walk to continue: each group carries its own cursor, and
		// one boundary applied to all of them would continue every column at the position of
		// whichever column produced it. A client pages a column by asking for that column - the
		// group's key as a filter, the group's cursor as the cursor.
		return fieldError(path+"/page/cursor", "query.cursor_not_grouped", nil)
	}
	if len(s.Sort) == 0 {
		return fieldError(path+"/sort", "query.sort_malformed", nil)
	}
	return nil
}

func stringOf(raw any) string {
	value, _ := raw.(string)
	return value
}
