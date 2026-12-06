// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"strconv"
	"strings"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// builder accumulates a statement and the values it binds.
//
// The two halves are written together and can therefore not disagree: nothing appends text without
// going through write, which takes constants, and nothing binds a value without going through
// param, which writes its own placeholder. statement() then checks that the two ended up the same
// length, so a fragment that forgot its argument fails here rather than shifting every later
// parameter by one and asking the database a different question (ADR-0026).
type builder struct {
	sql  strings.Builder
	args []any
	err  error
	// language is the tag the searcher's words are parsed under, empty for a caller whose language
	// nothing said. Only MATCHES reads it, and it is on the builder rather than passed down because
	// the walk that reaches a leaf carries nothing else of the request either.
	language string
	// model is the embedding model a search's query vector came from, for the two places the
	// statement reaches into item_embedding. On the builder for language's reason.
	model string
	// goals are the places a goals leaf reads goals in (view.Spec.Goals), for language's reason.
	goalPlaces view.GoalPlaces
}

// newBuilder starts a statement for one query.
func newBuilder(search repository.ItemSearch) *builder {
	return &builder{language: search.Language, goalPlaces: search.Spec.Goals}
}

// write appends constant text. Every argument is a literal of this package or a value returned by
// one of the switches below - which is the whole rule, and the reason `fmt` is not importable here.
func (b *builder) write(fragments ...string) {
	for _, fragment := range fragments {
		b.sql.WriteString(fragment)
	}
}

// param binds a value and writes the placeholder that refers to it. The number is the builder's own
// count, not anything that came from the request.
func (b *builder) param(value any) {
	b.args = append(b.args, value)
	b.sql.WriteByte('$')
	b.sql.WriteString(strconv.Itoa(len(b.args)))
}

// fail records the first thing that went wrong and lets the rest of the walk finish. Half a
// statement is never executed - statement() reports the failure instead - and stopping at the first
// error would mean threading a return value through every writer above.
func (b *builder) fail(err error) {
	if b.err == nil {
		b.err = err
	}
}

func (b *builder) statement() (Statement, error) {
	if b.err != nil {
		return Statement{}, b.err
	}

	sql := b.sql.String()
	// The count is exact because no fragment in this package contains a dollar sign for any other
	// purpose: every one of them is a placeholder param wrote.
	if strings.Count(sql, "$") != len(b.args) {
		return Statement{}, shared.ErrInternal.WithDetail("query.parameters_inconsistent")
	}
	return Statement{SQL: sql, Args: b.args}, nil
}

// uuid binds an identifier. Cast rather than converted, so that the parameter travels as text and
// this package needs no driver type - which is what keeps it free of the driver altogether.
func (b *builder) uuid(id shared.ID) {
	b.param(id.String())
	b.write(`::uuid`)
}

// text binds a text value, normalised the way the column it is compared against was written.
//
// The title is stored NFC normalised, in the database (db/queries/Work.sql). A comparison value
// that skipped the normalisation would fail to match a title that differs from it only in how a
// combining accent is encoded - two spellings of the same word, and a search that silently misses.
func (b *builder) text(value view.Value) {
	b.write(`normalize(`)
	b.param(value.Text)
	b.write(`::text, NFC)`)
}

// words binds the text of a search, normalised the way the documents it is compared against were
// written. The same reasoning as text(), one layer up: the caller's words are a value and never a
// fragment of the statement.
func (b *builder) words(value string) {
	b.write(`normalize(`)
	b.param(value)
	b.write(`::text, NFC)`)
}

// likePattern binds the same words as a substring pattern, for the trigram branch of a search.
//
// LIKE's own wildcards are escaped in the *value* rather than removed from it: somebody searching
// for "50%" means the two characters, and an unescaped pattern would quietly search for everything
// beginning with 50. The escape happens here rather than in SQL because it is a property of the
// value, and the value is bound - no byte of it reaches the text either way (rule 9, T-06).
//
// The `%` on both sides are constants of this package, which is what keeps this a substring search
// rather than a pattern the caller writes.
func (b *builder) likePattern(words string) {
	b.write(`('%' || normalize(`)
	b.param(likeWildcards.Replace(words))
	b.write(`::text, NFC) || '%')`)
}

// likeWildcards escapes what LIKE reads as a wildcard. The backslash goes first: escaping it after
// the others would escape the escapes.
var likeWildcards = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// value writes one comparison value with the type its column expects.
func (b *builder) value(field view.Field, value view.Value) {
	if value.IsPlaceholder() {
		// A placeholder that reached the adapter was never resolved, and `@me` is not a value any
		// column can be compared against. A defect in the use case rather than in the request.
		b.fail(shared.ErrInternal.WithDetail("query.placeholder_unresolved"))
		return
	}

	switch field.Kind {
	case view.KindID, view.KindIDSet:
		b.uuid(value.ID)
	case view.KindEnum:
		b.param(value.Text)
		b.write(enumCast(field))
	case view.KindBool:
		b.param(value.Bool)
		b.write(`::boolean`)
	case view.KindInt:
		b.param(value.Int)
		b.write(`::bigint`)
	case view.KindTimestamp:
		b.param(value.Time)
		b.write(`::timestamptz`)
	default:
		b.text(value)
	}
}

// array binds a list operator's values as one parameter.
//
// One array rather than a placeholder per element: the number of elements comes from the request,
// and a statement whose shape follows the request is one the database has to plan afresh every
// time. With an array the text is the same for one label and for a hundred.
func (b *builder) array(field view.Field, values []view.Value) {
	switch field.Kind {
	case view.KindID, view.KindIDSet:
		b.param(textsOf(values, func(v view.Value) string { return v.ID.String() }))
		b.write(`::uuid[]`)
	case view.KindEnum:
		b.param(textsOf(values, func(v view.Value) string { return v.Text }))
		b.write(enumCast(field), `[]`)
	case view.KindInt:
		numbers := make([]int64, 0, len(values))
		for _, value := range values {
			numbers = append(numbers, value.Int)
		}
		b.param(numbers)
		b.write(`::bigint[]`)
	default:
		b.param(textsOf(values, func(v view.Value) string { return v.Text }))
		b.write(`::text[]`)
	}
}

func textsOf(values []view.Value, of func(view.Value) string) []string {
	texts := make([]string, 0, len(values))
	for _, value := range values {
		texts = append(texts, of(value))
	}
	return texts
}

// column maps a field of the catalogue onto the column that holds it.
//
// The second half of ADR-0026's "two places, and neither takes text from a request": the grammar
// decides that a name is a field, and this decides which column that field is. A name that reaches
// here and is not in this switch is a field somebody added to the catalogue and not to the schema,
// which is a defect and is reported as one.
func column(field view.Field, prefix string) (string, bool) {
	switch field.Name {
	case view.FieldType:
		return prefix + `type`, true
	case view.FieldEntryType:
		// The stored key, or the level's system key when there is none (work.SystemEntryTypeKey).
		return `coalesce(` + prefix + `entry_type, lower(` + prefix + `type::text))`, true
	case view.FieldLevel:
		// The stored key, or the shape's system key when there is none (work.SystemLevelKey). A
		// CASE, not a COALESCE, as every level expression in this package (levelStored).
		return `(CASE WHEN ` + prefix + `level IS NULL THEN lower(` + prefix + `type::text) ELSE ` +
			prefix + `level END)`, true
	case view.FieldParentID:
		return prefix + `parent_id`, true
	case view.FieldCollection:
		return prefix + `collection_id`, true
	case view.FieldBucketID:
		return prefix + `bucket_id`, true
	case view.FieldStatus:
		return prefix + `status`, true
	case view.FieldIsCompleted:
		return prefix + `is_completed`, true
	case view.FieldTitle:
		return prefix + `title`, true
	case view.FieldNotes:
		return prefix + `notes`, true
	case view.FieldDepth:
		return prefix + `depth`, true
	case view.FieldOrderKey:
		return prefix + `order_key`, true
	case view.FieldCreatedBy:
		return prefix + `created_by`, true
	case view.FieldCreatedAt:
		return prefix + `created_at`, true
	case view.FieldUpdatedAt:
		return prefix + `updated_at`, true
	case view.FieldCompletedAt:
		return prefix + `completed_at`, true
	case view.FieldStartAt:
		return prefix + `start_at`, true
	case view.FieldDueAt:
		return prefix + `due_at`, true
	case view.FieldArchivedAt:
		return prefix + `archived_at`, true
	case view.FieldAssigneeID:
		return prefix + `assignee_id`, true
	case view.FieldSLADue:
		// Questions about the entry's SLA records, so only inside the query where wi is in scope;
		// a grouped query's outer select orders by the alias its inner one carries (sortAlias).
		if prefix == itemPrefix {
			return slaDue, true
		}
	case view.FieldSLAStanding:
		if prefix == itemPrefix {
			return slaStanding, true
		}
	case view.FieldSatisfaction:
		if prefix == itemPrefix {
			return satisfactionScore, true
		}
	case view.FieldHub:
		if prefix == itemPrefix {
			return entryHub, true
		}
	case view.FieldSprint:
		if prefix == itemPrefix {
			return entrySprint, true
		}
	case view.FieldRelease:
		if prefix == itemPrefix {
			return entryRelease, true
		}
	case view.FieldSlip:
		if prefix == itemPrefix {
			return entrySlip, true
		}
	}
	return "", false
}

// slaDue is the earliest due moment of the entry's goals that still run (entry_sla_due_idx).
const slaDue = `(SELECT min(es.due_at) FROM entry_sla es WHERE es.tenant_id = wi.tenant_id ` +
	`AND es.item_id = wi.id AND es.standing = 'RUNNING')`

// slaStanding is the worst standing of the entry's goals, in view.SlaStandings' order; null when
// it has none, because max over no rows is null and so is the array's element at null.
const slaStanding = `(SELECT (ARRAY['MET', 'PAUSED', 'RUNNING', 'AT_RISK', 'BREACHED'])` +
	`[max(CASE WHEN es.standing = 'BREACHED' THEN 5 ` +
	`WHEN es.standing = 'RUNNING' AND es.at_risk_at IS NOT NULL THEN 4 ` +
	`WHEN es.standing = 'RUNNING' THEN 3 WHEN es.standing = 'PAUSED' THEN 2 ELSE 1 END)] ` +
	`FROM entry_sla es WHERE es.tenant_id = wi.tenant_id AND es.item_id = wi.id)`

// satisfactionScore is the requester's score of the entry, one row at most
// (satisfaction_rating_item_uq).
const satisfactionScore = `(SELECT sr.score::bigint FROM satisfaction_rating sr WHERE sr.tenant_id = wi.tenant_id ` +
	`AND sr.item_id = wi.id)`

// entryHub is the hub the entry's collection stands in.
const entryHub = `(SELECT hc.parent_id FROM container hc WHERE hc.tenant_id = wi.tenant_id AND hc.id = wi.collection_id)`

// entrySprint is the sprint the entry is in and not yet out of, one at most
// (sprint_entry_one_open_idx).
const entrySprint = `(SELECT se.sprint_id FROM sprint_entry se WHERE se.tenant_id = wi.tenant_id ` +
	`AND se.entry_id = wi.id AND se.removed_at IS NULL AND se.outcome IS NULL)`

// entryRelease is the release the entry ships with, one at most (release_entry_one_idx).
const entryRelease = `(SELECT re.release_id FROM release_entry re WHERE re.tenant_id = wi.tenant_id ` +
	`AND re.entry_id = wi.id)`

// entrySlip is the days between the due date the entry's latest baseline kept and its own.
const entrySlip = `(SELECT (wi.due_at::date - pbe.due_at::date)::bigint FROM plan_baseline_entry pbe ` +
	`JOIN plan_baseline pb ON pb.tenant_id = pbe.tenant_id AND pb.id = pbe.baseline_id ` +
	`WHERE pbe.tenant_id = wi.tenant_id AND pbe.entry_id = wi.id AND pbe.due_at IS NOT NULL ` +
	`ORDER BY pb.taken_at DESC LIMIT 1)`

// Derived reports a sort field whose value is not a column of the row, so the adapter reads the
// cursor's key of it beside the page (DerivedKey).
func Derived(field view.Field) bool { return field.Name == view.FieldSLADue }

// DerivedKey renders a derived sort field's value the way Key renders a column's.
func DerivedKey(moment *time.Time) string { return optionalTimeKey(moment) }

// enumCast is the database type behind an enum field. One field has one today, and the switch is
// what keeps the next one from silently borrowing this one's type.
func enumCast(field view.Field) string {
	if field.Name == view.FieldType {
		return `::item_type`
	}
	return `::text`
}

// collationOf is where a comparison has to leave the database's collation behind.
//
// A rank key is a fractional index whose scheme rests on byte order: `A`..`Z` head the negative
// integers and `a`..`z` the non-negative ones (core/domain/service/Ordering.go). Under a glibc
// `en_US.UTF-8` the two spaces interleave, and the order this query returns would then disagree
// with the order the domain assigns - so the collation is stated, here and in the index that serves
// it (migration 0010), rather than inherited from whatever the database was created with.
//
// A title is the other case: read by people, and "Ä" belongs beside "A" for them on every
// installation, which is `hubtask_name` - the ICU root collation where PostgreSQL has it, the
// database's own where it does not (migration 0080, i18n-l10n.md §5). Both sides of every
// comparison say it, or the page boundary and the page disagree about where a name sorts.
func collationOf(field view.Field) string {
	switch field.Name {
	case view.FieldOrderKey:
		return ` COLLATE "C"`
	case view.FieldTitle:
		return ` COLLATE hubtask_name`
	}
	return ""
}

// The two spellings a cursor key can have. A single leading byte, because a boundary of "no value
// at all" is a real boundary - a sort by `completed_at` with the nulls last ends in them - and an
// empty string would be indistinguishable from an empty title.
const (
	keyNull  = "n"
	keyValue = "v"
)

// Key renders one sort field of one row as the text a cursor carries.
//
// Here rather than in the adapter, next to the parsing that reads it back: the two have to agree
// byte for byte, and a boundary that encodes as one thing and decodes as another is a page that
// skips rows rather than an error anybody sees.
func Key(term view.SortTerm, item work.WorkItem) string {
	if _, custom := view.CustomField(term.Field.Name); custom {
		if key, present := customKeyOf(term.Field, item, true); present {
			return keyValue + key
		}
		return keyNull
	}
	switch term.Field.Name {
	case view.FieldOrderKey:
		return keyValue + item.OrderKey
	case view.FieldTitle:
		return keyValue + item.Title
	case view.FieldType:
		return keyValue + string(item.Type)
	case view.FieldIsCompleted:
		return keyValue + strconv.FormatBool(item.Completion.IsCompleted)
	case view.FieldDepth:
		return keyValue + strconv.Itoa(item.Depth)
	case view.FieldCreatedAt:
		return timeKey(item.CreatedAt)
	case view.FieldUpdatedAt:
		return timeKey(item.UpdatedAt)
	case view.FieldCompletedAt:
		return optionalTimeKey(item.Completion.CompletedAt)
	case view.FieldStartAt:
		return optionalTimeKey(item.StartAt)
	case view.FieldDueAt:
		return optionalTimeKey(dueAtOf(item))
	case view.FieldArchivedAt:
		return optionalTimeKey(item.ArchivedAt)
	}
	return keyNull
}

// dueAtOf reads the instant off the trio, which is the one member the query language serves: the
// flag and the zone qualify how a client renders it, not when it is.
func dueAtOf(item work.WorkItem) *time.Time {
	if item.Due == nil {
		return nil
	}
	instant := item.Due.At
	return &instant
}

// optionalTimeKey is the same for a stamp that may not be there at all - which is what makes the
// null spelling of a key necessary rather than decorative.
func optionalTimeKey(moment *time.Time) string {
	if moment == nil {
		return keyNull
	}
	return timeKey(*moment)
}

func timeKey(moment time.Time) string {
	if moment.IsZero() {
		return keyNull
	}
	// Nanoseconds, so that a boundary is exact at the resolution the column keeps. Two rows written
	// in the same microsecond are separated by the identifier that follows the key.
	return keyValue + moment.UTC().Format(time.RFC3339Nano)
}

// boundaryValue writes the far side of the keyset comparison: the cursor's key for this term, typed
// as its column is.
func (b *builder) boundaryValue(term view.SortTerm, key string) {
	_, custom := view.CustomField(term.Field.Name)
	if key == keyNull {
		if custom {
			b.write(`NULL`, customCast(term.Field.Custom))
			return
		}
		b.write(`NULL`, nullCast(term.Field))
		return
	}
	raw, ok := strings.CutPrefix(key, keyValue)
	if !ok {
		b.fail(errCursorInvalid)
		return
	}
	if custom {
		b.customBoundary(term.Field, raw)
		return
	}

	switch term.Field.Kind {
	case view.KindBool:
		value, err := strconv.ParseBool(raw)
		if err != nil {
			b.fail(errCursorInvalid)
			return
		}
		b.param(value)
		b.write(`::boolean`)

	case view.KindInt:
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			b.fail(errCursorInvalid)
			return
		}
		b.param(value)
		b.write(`::bigint`)

	case view.KindTimestamp:
		value, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			b.fail(errCursorInvalid)
			return
		}
		b.param(value.UTC())
		b.write(`::timestamptz`)

	case view.KindEnum:
		b.param(raw)
		b.write(enumCast(term.Field))

	default:
		b.param(raw)
		b.write(`::text`)
	}
}

// nullCast types a NULL boundary, because an untyped one in a comparison is something the database
// refuses to plan.
func nullCast(field view.Field) string {
	switch field.Kind {
	case view.KindTimestamp:
		return `::timestamptz`
	case view.KindID, view.KindIDSet:
		return `::uuid`
	case view.KindBool:
		return `::boolean`
	case view.KindInt:
		return `::bigint`
	case view.KindEnum:
		return enumCast(field)
	default:
		return `::text`
	}
}

// errCursorInvalid is the client's answer to a boundary this server cannot read: start the walk
// again. It is the same answer the cursor codec gives for a tampered one, and deliberately so -
// telling the two apart would tell whoever is probing how far their forgery got (security.md §8).
var errCursorInvalid = shared.ErrValidation.
	WithDetail("shared.cursor_invalid").
	WithFields(shared.FieldError{Path: "/page/cursor", Code: "shared.cursor_invalid"})

// The two defects the grammar should have made unreachable. They are internal errors rather than
// refusals: a field in the catalogue with no column, or an operator a field permits and this
// package cannot write, is something a release broke rather than something a client sent.
func errFieldNotCompilable(field view.Field) error {
	return shared.ErrInternal.
		WithDetail("query.field_not_compilable").
		WithParams(map[string]string{"field": field.Name})
}

// errNotAnswered refuses a key only the use case can answer - whose time, which plan - where the
// use case did not: a door that does not ask it says so rather than guessing.
func errNotAnswered(field view.Field) error {
	return shared.ErrValidation.
		WithDetail("query.key_not_here").
		WithParams(map[string]string{"field": field.Name})
}

func errOperatorNotCompilable(op view.Operator) error {
	return shared.ErrInternal.
		WithDetail("query.operator_not_compilable").
		WithParams(map[string]string{"operator": string(op)})
}
