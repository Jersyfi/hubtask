// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package view holds the query language every view is drawn from: the filter grammar of
// api-guidelines.md §3, what may be asked of which field, and the bounds a query has to stay
// inside.
//
// It is a domain package and not a query builder. Nothing here knows a column, a table or a
// dialect - it decides what a query *means* and refuses what it does not. Turning a validated
// query into SQL is an adapter's job, and the split is what ADR-0026 rests on: the adapter's text
// is chosen by the types below, so no byte of a request can reach it.
package view

import (
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Kind is what a value for a field looks like.
//
// Its own vocabulary rather than the use case catalogue's Kind: that one describes the arguments
// of a call, this one the comparable shape of a stored field - `text` is what a full-text operator
// reads and `id_set` a relation an entry has several of, and neither is a thing an argument can be.
type Kind string

const (
	KindString    Kind = "string"
	KindText      Kind = "text"
	KindID        Kind = "id"
	KindBool      Kind = "boolean"
	KindInt       Kind = "integer"
	KindTimestamp Kind = "timestamp"
	KindEnum      Kind = "enum"
	KindIDSet     Kind = "id_set"
	// KindCustom is a value whose shape a definition decides rather than this catalogue.
	//
	// The custom fields are the one family this package cannot enumerate: their keys are data a
	// tenant wrote, and what a key holds is the definition's answer. So the grammar accepts the
	// family by shape - `custom_fields.<key>`, with the key matching the same rule the definition
	// enforces - and compares as text, which is what every kind has a spelling in.
	KindCustom Kind = "custom"
	// KindNumber is the shape a *value* takes when it is a JSON number and no column pins its
	// type: a custom field's. Never a field's kind - `depth` is a KindInt column - so it appears
	// only on Value, where it says which JSON scalar the comparison is against.
	KindNumber Kind = "number"
)

// Field is one thing a query may ask about.
//
// The catalogue below is the whole of what this installation accepts, and `/meta/capabilities`
// answers it verbatim: a client builds its filter editor from that list, so a field that is here
// and unusable, or usable and not here, is a client rendering something the server refuses
// (api-guidelines.md §3).
type Field struct {
	Name string
	Kind Kind
	// Operators are the comparisons this field permits, and the list is exhaustive: an operator
	// that is not in it is refused for this field even when the operator itself exists. A field
	// with none is one that may only be sorted or grouped by.
	Operators []Operator
	// Values are the permitted values of an enum field, empty for every other kind.
	Values []string
	// Nullable says whether the field can be absent - which is what makes IS_NULL mean something,
	// and what decides whether a sort has to place the nulls.
	Nullable  bool
	Sortable  bool
	Groupable bool
	// Custom is what the definitions say about a `custom_fields.<key>` field, put there by the
	// use case (Spec.Shaped); zero for every other field.
	Custom CustomShape
}

// Permits reports whether the field accepts the operator.
func (f Field) Permits(op Operator) bool { return slices.Contains(f.Operators, op) }

// The fields this version serves.
//
// Deliberately not every column `work_item` has: a field is served here once a use case writes it,
// because a filter on a column nothing fills would match nothing, and a client could not tell that
// from a collection in which nothing is due.
const (
	FieldType = "type"
	// FieldEntryType is the key of the entry's type (UC-FLW-01): a workspace's own, or its level's
	// system type when it has none, so the field is never absent.
	FieldEntryType = "entry_type"
	// FieldLevel is the key of the level the entry stands on (UC-WRK-47): a workspace's or a
	// hub's own, or its shape's system level where it stands on none. The use case resolves each
	// key into the shape and the stored key (Asked.Levels), so the statement binds both.
	FieldLevel    = "level"
	FieldParentID = "parent_id"
	// FieldParent is the entry's parent: the tree parent, else the parent in another place
	// (UC-WRK-48) - `parent.any:`.
	FieldParent     = "parent"
	FieldCollection = "collection_id"
	FieldBucketID   = "bucket_id"
	// FieldStatus is the key of the entry's status in its workflow (UC-FLW-03); absent where no
	// workflow runs, which is what IS_NULL asks.
	FieldStatus      = "status"
	FieldIsCompleted = "is_completed"
	FieldTitle       = "title"
	FieldNotes       = "notes"
	FieldDepth       = "depth"
	FieldOrderKey    = "order_key"
	FieldCreatedBy   = "created_by"
	FieldCreatedAt   = "created_at"
	FieldUpdatedAt   = "updated_at"
	FieldCompletedAt = "completed_at"
	FieldStartAt     = "start_at"
	FieldDueAt       = "due_at"
	// FieldDueBucket is where the entry's due date falls from the reader's today (DueMoments).
	FieldDueBucket  = "due_bucket"
	FieldArchivedAt = "archived_at"
	FieldLabels     = "labels"
	// FieldGoals are the goals an entry serves (GoalPlaces): a grouping, and CONTAINS for a
	// group's next page.
	FieldGoals      = "goals"
	FieldAssigneeID = "assignee_id"
	FieldMembers    = "members"
	// FieldText is the one field with no column of its own: the full-text index over an entry's
	// title and notes, which is what MATCHES reads. A virtual name rather than `title` or `notes`,
	// because the vector covers both and a client that searched `title` and matched a word in the
	// notes would be reading a lie about which field it asked for.
	FieldText = "text"
	// FieldBlocked is the first field answered by traversing links (F-9): whether an open entry
	// holds this one up over a link whose type waits (work.LinkWaits).
	// Virtual, like text: it is a question about other rows, not a column of this one.
	FieldBlocked = "blocked"
	// FieldBlocking is blocked's other direction: whether this entry holds up an open one over a
	// link whose type waits - the question "what should I finish first".
	FieldBlocking = "blocking"
	// FieldLinkedTo is whether a link of any type joins the entry to one of the given entries, in
	// either direction - the entries related to the one on screen.
	FieldLinkedTo = "linked_to"
	// FieldSLADue is the moment the entry's next running SLA goal runs out (UC-SVC-02): the
	// earliest due moment of its goals that still run, absent when none does. A queue sorts by it
	// ascending, so the entry about to breach comes first.
	FieldSLADue = "sla_due"
	// FieldSLAStanding is the worst standing of the entry's SLA goals, from MET up to BREACHED;
	// AT_RISK is a goal still running past its warning. Absent when no policy holds the entry.
	FieldSLAStanding = "sla_standing"
	// FieldSatisfaction is the requester's score of the resolved entry, 1 to 5, absent while none
	// was given (UC-SVC-07). A queue keeps the unhappy ones with LTE 2.
	FieldSatisfaction = "satisfaction"
	// FieldGroupQueueOf is a group's queue (user-experience.md §3.3): whether the entry's
	// collection has an auto-assign policy naming a group the given account belongs to. Only the
	// asker's own queue may be asked - a value other than the actor is refused at Resolve, because
	// the answer would say which groups somebody else is in.
	FieldGroupQueueOf = "group_queue_of"
	// FieldHub is the hub the entry's collection stands in - `hub:`.
	FieldHub = "hub_id"
	// FieldUnder is whether the entry stands below one of the given entries, at any depth -
	// `under: TAMA-1`. Virtual: a question about the entry's path, not a column.
	FieldUnder = "under"
	// FieldBlocks is whether the entry holds one of the given entries up over a link whose type
	// waits (work.LinkWaits) - `blocks:`, blocking's question about particular entries.
	FieldBlocks = "blocks"
	// FieldAffects is whether the entry names one of the given configuration items as affected
	// (UC-AST) - `affects:`.
	FieldAffects = "affects"
	// FieldSprint is the sprint the entry is planned into and not yet out of, absent in the
	// backlog - `plan.sprint`.
	FieldSprint = "sprint_id"
	// FieldRelease is the release the entry ships with, absent when none - `plan.release`.
	FieldRelease = "release_id"
	// FieldSlip is how many days the entry's due date lies after the one its latest baseline
	// kept, negative when earlier, absent without a baseline or a due date - `plan.slip`.
	FieldSlip = "slip_days"
	// FieldTimeLogged is the minutes of time recorded on the entry that the asker may see: their
	// own, and other people's only where the time module shows them (UC-TIM-04) - `time.logged`.
	// The use case decides whose time that is (Node.Asked); the statement only binds it.
	FieldTimeLogged = "time_logged"
	// FieldCritical is whether the entry lies on the critical path of the plan the query reaches,
	// as the scheduler computes it for the asker (PLN-03) - `plan.critical`. Computed by the use
	// case, never stored.
	FieldCritical = "critical"

	// CustomFieldPrefix names the family (api-guidelines.md §3). The one field name in the
	// grammar that carries a value: everything after the dot is a key, which is why it is a
	// parameter in the compiled statement and never part of the text (ADR-0026, T-06).
	CustomFieldPrefix = "custom_fields."
	// MaxCustomFieldKeyLength mirrors the definition's bound (work.MaxCustomFieldKeyLength).
	// Repeated rather than imported, because a longer key here would be a name the grammar accepts
	// and no definition can ever have.
	MaxCustomFieldKeyLength = 50
)

// customFieldOperators are what may be asked of a custom field.
//
// The kind is not known when the filter is parsed - it is the definition's, which is data - so the
// ordering comparisons are accepted here by shape and held to the kind once the use case has read
// the definitions (Spec.Shaped): they compare the typed value of the side table (F-2), a NUMBER as
// a number and a DATE as a day, never the jsonb document's text. The set and prefix operators
// (S-11) are held the same way: CONTAINS_ANY and CONTAINS_ALL to a field holding several values,
// STARTS_WITH to one holding text.
var customFieldOperators = []Operator{
	OpEq, OpNeq, OpIn, OpNotIn, OpIsNull, OpContains, OpLt, OpLte, OpGt, OpGte, OpBetween,
	OpContainsAny, OpContainsAll, OpStartsWith,
}

// CustomField reports whether the name belongs to the family, and answers with the key.
//
// The key is validated here rather than trusted, and against the same rule a definition enforces:
// a name the grammar accepted and no definition could carry would be a filter that can only ever
// match nothing, and the compiler would be binding a parameter nobody wrote.
func CustomField(name string) (string, bool) {
	key, found := strings.CutPrefix(name, CustomFieldPrefix)
	if !found || key == "" || len(key) > MaxCustomFieldKeyLength {
		return "", false
	}
	for i, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
		case i > 0 && (r >= '0' && r <= '9' || r == '_'):
		default:
			return "", false
		}
	}
	return key, true
}

// AncestorPrefix names the family of fields that compare an entry's nearest ancestor on one level
// (data.md §8.1): `ancestor.<key>`, the key a level's.
const AncestorPrefix = "ancestor."

// AncestorField reports whether the name belongs to the family, and answers with the level key:
// `[a-z][a-z0-9_]{0,49}`, recognised by shape and bound, never spliced.
func AncestorField(name string) (string, bool) {
	key, found := strings.CutPrefix(name, AncestorPrefix)
	if !found || key == "" || len(key) > MaxCustomFieldKeyLength {
		return "", false
	}
	for i, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
		case i > 0 && (r >= '0' && r <= '9' || r == '_'):
		default:
			return "", false
		}
	}
	return key, true
}

// ancestorFieldEntry is the synthetic field one `ancestor.<key>` name resolves to: the nearest
// ancestor's id, absent where the entry has no ancestor on that level.
func ancestorFieldEntry(name string) Field {
	return Field{
		Name: name, Kind: KindID, Operators: []Operator{OpEq, OpIn, OpIsNull}, Nullable: true,
		Groupable: true,
	}
}

// customFieldEntry is the synthetic field one `custom_fields.<key>` name resolves to.
func customFieldEntry(name string) Field {
	return Field{
		Name: name, Kind: KindCustom, Operators: customFieldOperators, Nullable: true,
		// By shape, like the operators; Spec.Shaped refuses a kind that has no single order.
		Sortable: true, Groupable: true,
	}
}

// catalogue is the field list, in the order `/meta/capabilities` reports it: the structural fields
// first, then the content, then the timestamps, then the relations.
var catalogue = []Field{
	{
		Name: FieldType, Kind: KindEnum,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn},
		Values: []string{
			string(work.ItemTask), string(work.ItemWorkPackage), string(work.ItemActivity),
		},
		Sortable: true, Groupable: true,
	},
	{
		// A string rather than an enum: the keys are the workspace's, so the catalogue cannot list
		// them. `/entry-types` does, and a key nothing names matches nothing.
		Name: FieldEntryType, Kind: KindString,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn},
		Groupable: true,
	},
	{
		// A string for the reason entry_type is one; a key no level has matches nothing. Not
		// sortable: a level's order is its rank, which is data, and a group comes in it.
		Name: FieldLevel, Kind: KindString,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn},
		Groupable: true,
	},
	{
		// Groupable: one group per parent, at most MaxGroups a response.
		Name: FieldParentID, Kind: KindID,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn, OpIsNull},
		Nullable:  true, Groupable: true,
	},
	{
		Name: FieldParent, Kind: KindID,
		Operators: []Operator{OpEq, OpIn, OpIsNull},
		Nullable:  true, Groupable: true,
	},
	{
		Name: FieldCollection, Kind: KindID,
		Operators: []Operator{OpEq, OpIn},
		Groupable: true,
	},
	{
		Name: FieldBucketID, Kind: KindID,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn, OpIsNull},
		Nullable:  true, Groupable: true,
	},
	{
		// A string for the reason entry_type is one: the keys are the workflow's, not the catalogue's.
		Name: FieldStatus, Kind: KindString,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn, OpIsNull},
		Nullable:  true, Groupable: true,
	},
	{
		Name: FieldIsCompleted, Kind: KindBool,
		Operators: []Operator{OpEq, OpNeq},
		Sortable:  true, Groupable: true,
	},
	{
		Name: FieldTitle, Kind: KindString,
		Operators: []Operator{OpEq, OpNeq, OpContains, OpStartsWith},
		Sortable:  true,
	},
	{
		Name: FieldNotes, Kind: KindText,
		Operators: []Operator{OpContains, OpIsNull},
		Nullable:  true,
	},
	{
		Name: FieldDepth, Kind: KindInt,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpLt, OpLte, OpGt, OpGte, OpBetween},
		Sortable:  true,
	},
	{
		// Sort only. A rank key is a fractional index whose value means nothing outside its own
		// level (core/domain/service/Ordering.go), so comparing one against a value a client wrote
		// down is a question with no answer - but ordering by it is the manual order every board
		// and list is drawn in, and the default sort of this whole endpoint.
		Name: FieldOrderKey, Kind: KindString,
		Sortable: true,
	},
	{
		Name: FieldCreatedBy, Kind: KindID,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn},
		Groupable: true,
	},
	{
		Name: FieldCreatedAt, Kind: KindTimestamp,
		Operators: []Operator{OpEq, OpNeq, OpLt, OpLte, OpGt, OpGte, OpBetween},
		Sortable:  true,
	},
	{
		Name: FieldUpdatedAt, Kind: KindTimestamp,
		Operators: []Operator{OpEq, OpNeq, OpLt, OpLte, OpGt, OpGte, OpBetween},
		Sortable:  true,
	},
	{
		Name: FieldCompletedAt, Kind: KindTimestamp,
		Operators: []Operator{OpLt, OpLte, OpGt, OpGte, OpBetween, OpIsNull},
		Nullable:  true, Sortable: true,
	},
	{
		// The timeline's pair (api-guidelines.md §3): the timeline view sorts by the start and
		// windows with BETWEEN over both. What a query compares is the instant alone - the all-day
		// flag and the zone say how a client renders a due date, not when it is.
		Name: FieldStartAt, Kind: KindTimestamp,
		Operators: []Operator{OpLt, OpLte, OpGt, OpGte, OpBetween, OpIsNull},
		Nullable:  true, Sortable: true,
	},
	{
		Name: FieldDueAt, Kind: KindTimestamp,
		Operators: []Operator{OpLt, OpLte, OpGt, OpGte, OpBetween, OpIsNull},
		Nullable:  true, Sortable: true,
	},
	{
		// Never absent: an entry without a due date stands in NONE. Not sortable: the buckets are
		// due_at ranges, and a sort by due_at already orders them.
		Name: FieldDueBucket, Kind: KindEnum,
		Operators: []Operator{OpEq, OpIn},
		Values:    DueBuckets(),
		Groupable: true,
	},
	{
		Name: FieldArchivedAt, Kind: KindTimestamp,
		Operators: []Operator{OpLt, OpLte, OpGt, OpGte, OpBetween, OpIsNull},
		Nullable:  true, Sortable: true,
	},
	{
		// A set, so the set operators and not equality: an entry carries several labels, and
		// `labels EQ x` would have to mean either "carries x" or "carries exactly x" - two
		// different questions behind one spelling.
		Name: FieldLabels, Kind: KindIDSet,
		Operators: []Operator{OpContains, OpContainsAny, OpContainsAll},
		// An entry stands in the group of each of its labels (GroupBy.Paged).
		Groupable: true,
	},
	{
		// CONTAINS alone: the key of a group, sent back to continue it.
		Name: FieldGoals, Kind: KindIDSet,
		Operators: []Operator{OpContains},
		Groupable: true,
	},
	{
		// A scalar, so equality rather than the set operators: an entry has one assignee, and
		// `assignee_id EQ x` has exactly one meaning. IS_NULL is what "nobody is on this" is asked
		// as, and grouping by it is the board every "by person" view is drawn from.
		Name: FieldAssigneeID, Kind: KindID,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn, OpIsNull},
		Nullable:  true, Groupable: true,
	},
	{
		// A set, like the labels and for the same reason: an entry carries several members, and
		// `members EQ x` would have to mean either "carries x" or "carries exactly x" - two
		// different questions behind one spelling.
		Name: FieldMembers, Kind: KindIDSet,
		Operators: []Operator{OpContains, OpContainsAny, OpContainsAll},
	},
	{
		Name: FieldText, Kind: KindText,
		Operators: []Operator{OpMatches},
	},
	{
		Name: FieldBlocked, Kind: KindBool,
		Operators: []Operator{OpEq, OpNeq},
	},
	{
		Name: FieldBlocking, Kind: KindBool,
		Operators: []Operator{OpEq, OpNeq},
	},
	{
		Name: FieldLinkedTo, Kind: KindID,
		Operators: []Operator{OpEq, OpIn},
	},
	{
		Name: FieldSLADue, Kind: KindTimestamp,
		Operators: []Operator{OpLt, OpLte, OpGt, OpGte, OpBetween, OpIsNull},
		Nullable:  true, Sortable: true,
	},
	{
		Name: FieldSLAStanding, Kind: KindEnum,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn, OpIsNull},
		Values:    SLAStandings(),
		Nullable:  true,
	},
	{
		Name: FieldGroupQueueOf, Kind: KindID,
		Operators: []Operator{OpEq},
	},
	{
		Name: FieldSatisfaction, Kind: KindInt,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpLt, OpLte, OpGt, OpGte, OpBetween, OpIsNull},
		Nullable:  true,
	},
	{
		Name: FieldHub, Kind: KindID,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn},
	},
	{
		Name: FieldUnder, Kind: KindID,
		Operators: []Operator{OpEq, OpIn},
	},
	{
		Name: FieldBlocks, Kind: KindID,
		Operators: []Operator{OpEq, OpIn},
	},
	{
		Name: FieldAffects, Kind: KindID,
		Operators: []Operator{OpEq, OpIn},
	},
	{
		Name: FieldSprint, Kind: KindID,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn, OpIsNull},
		Nullable:  true,
	},
	{
		Name: FieldRelease, Kind: KindID,
		Operators: []Operator{OpEq, OpNeq, OpIn, OpNotIn, OpIsNull},
		Nullable:  true,
	},
	{
		Name: FieldSlip, Kind: KindInt,
		Operators: []Operator{OpEq, OpNeq, OpLt, OpLte, OpGt, OpGte, OpBetween, OpIsNull},
		Nullable:  true,
	},
	{
		Name: FieldTimeLogged, Kind: KindInt,
		Operators: []Operator{OpEq, OpNeq, OpLt, OpLte, OpGt, OpGte, OpBetween},
	},
	{
		Name: FieldCritical, Kind: KindBool,
		Operators: []Operator{OpEq, OpNeq},
	},
}

// SLAStandings are the values of sla_standing, from the best to the worst: the servicedesk
// standings with AT_RISK between running and breached. Spelled here because the view package
// imports no product's model.
func SLAStandings() []string {
	return []string{"MET", "PAUSED", "RUNNING", "AT_RISK", "BREACHED"}
}

// The custom fields are deliberately not in the catalogue.
//
// `/meta/capabilities` publishes it verbatim, and everything in it has to be a name a filter may
// use - a client builds its editor from the list, so an entry that is published and refused is a
// client rendering something the server rejects (api-guidelines.md §3). A family cannot satisfy
// that: `custom_fields.*` is a shape rather than a field, and the keys are data. Where a client
// learns which keys exist is `/custom-fields`, which answers the definitions themselves - with
// their kinds and their options, which is more than the manifest could have said anyway.

// Fields returns the catalogue, in its own order. A copy, because the manifest hands it out.
func Fields() []Field { return slices.Clone(catalogue) }

// FieldByName looks a field up. The comparison is exact: a name is an identifier of the contract,
// and accepting `Title` for `title` would make the manifest a suggestion.
func FieldByName(name string) (Field, bool) {
	for _, field := range catalogue {
		if field.Name == name {
			return field, true
		}
	}
	return Field{}, false
}

// field resolves a name or explains why it is not one, pointing at the place in the request that
// named it.
func field(name, path string) (Field, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Field{}, fieldError(path, "query.field_required", nil)
	}
	if key, isCustom := CustomField(name); isCustom {
		// A key rather than a column, and the whole reason this branch exists: the family cannot
		// be enumerated, so it is recognised by shape. What the key may hold is the definition's
		// answer at write time, not this grammar's - a filter on a key nothing defines is a filter
		// that matches nothing, which is the honest result rather than a refusal.
		_ = key
		return customFieldEntry(name), nil
	}
	if _, isAncestor := AncestorField(name); isAncestor {
		return ancestorFieldEntry(name), nil
	}
	found, known := FieldByName(name)
	if !known {
		// The name is echoed back. It came from the request and is a field name rather than
		// content, so it carries nothing of anybody's data - and a client that mistyped one has to
		// see which (ai-first.md §1.2).
		return Field{}, fieldError(path, "query.field_unknown", map[string]string{"field": name})
	}
	return found, nil
}

// fieldError is the one shape every refusal in this package takes: a validation error carrying the
// JSON pointer of the part of the query that is wrong, so a client can mark the input rather than
// the request.
func fieldError(path, code string, params map[string]string) error {
	err := shared.ErrValidation.
		WithDetail(code).
		WithFields(shared.FieldError{Path: path, Code: code, Params: params})
	if params != nil {
		err = err.WithParams(params)
	}
	return err
}
