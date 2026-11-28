// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/query"
	"github.com/Jersyfi/hubtask/infrastructure/postgres/sqlc"
	"github.com/Jersyfi/hubtask/infrastructure/security"
)

// The query language's half of the item repository.
//
// It sits beside the generated queries rather than among them because it is the one read whose
// statement is not written in advance: the compiler next door produces it from a validated
// specification, and this file runs it on the transaction the unit of work opened. Which is the
// whole of what changes - the tenant still comes from `SET LOCAL app.tenant_id` and row level
// security applies to a compiled statement exactly as it does to a generated one (ADR-0010,
// ADR-0026).

// Query answers the query language: a filter over an anchored scope, sorted, paged, grouped.
func (r ItemRepository) Query(
	ctx context.Context, search repository.ItemSearch,
) (repository.ItemQueryResult, error) {
	tx, err := FromContext(ctx)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	result, err := r.answer(ctx, tx, search)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}
	if search.Spec.Count != view.CountExact {
		return result, nil
	}
	return r.counted(ctx, tx, search, result)
}

// answer reads the rows: one page, or one page per group.
func (r ItemRepository) answer(
	ctx context.Context, tx pgx.Tx, search repository.ItemSearch,
) (repository.ItemQueryResult, error) {
	if !search.Spec.GroupBy.IsZero() {
		return r.groups(ctx, tx, search)
	}
	return r.rows(ctx, tx, search)
}

func (r ItemRepository) rows(
	ctx context.Context, tx pgx.Tx, search repository.ItemSearch,
) (repository.ItemQueryResult, error) {
	boundary, err := r.boundary(search.Spec.Cursor)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	size := search.Spec.Size
	statement, err := query.Rows(search, boundary, int(pageProbe(size)))
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	items, err := readItems(ctx, tx, statement)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	derived, err := derivedKeys(ctx, tx, search.Spec.Sort, items)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}
	result := repository.ItemQueryResult{Groups: []repository.ItemGroup{}}
	result.Items, result.Info = pageOf(items, size, r.cursors, r.positionIn(search.Spec.Sort, derived))
	return result, nil
}

// groups reads the board projection and cuts the flat result into its columns.
//
// The rows arrive ordered by the grouping value and then by the sort, so a change of value is a
// change of group: one pass, no map, and the order the database produced is the order the client
// sees.
func (r ItemRepository) groups(
	ctx context.Context, tx pgx.Tx, search repository.ItemSearch,
) (repository.ItemQueryResult, error) {
	size := search.Spec.GroupBy.LimitPerGroup
	statement, err := r.groupsStatement(search, int(pageProbe(size)))
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	paged, keyed := search.Spec.GroupBy.Paged(), search.Spec.GroupBy.Keyed()
	items, positions, keys, err := readPositioned(ctx, tx, statement, keyed)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	derived, err := derivedKeys(ctx, tx, search.Spec.Sort, items)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}
	result := repository.ItemQueryResult{Items: []work.WorkItem{}, Groups: []repository.ItemGroup{}}
	boundary := r.positionIn(search.Spec.Sort, derived)

	for index, item := range items {
		key, present := groupKeyOf(search.Spec.GroupBy, item)
		absent := !present
		if keyed {
			// A keyed grouping's key is the statement's (group_key): an ancestor is not on the row,
			// and an entry holding several options stands in several groups.
			key, absent = keys[index], keys[index] == ""
			if absent && positions[index] == view.MaxGroups+2 && search.Spec.GroupBy.Unavailable() {
				key, absent = view.GroupUnavailable, false
			}
		}

		last := len(result.Groups) - 1
		if last < 0 || result.Groups[last].Key != key || result.Groups[last].Absent != absent {
			result.Groups = append(result.Groups, repository.ItemGroup{Key: key, Absent: absent})
			last++
		}
		result.Groups[last].Items = append(result.Groups[last].Items, item)
	}

	if paged {
		result.Groups, result.GroupsInfo = r.groupsPage(result.Groups)
	}
	for index, group := range result.Groups {
		result.Groups[index].Items, result.Groups[index].Info = pageOf(
			group.Items, size, r.cursors, boundary)
	}
	return result, nil
}

// groupsStatement compiles the grouping, continuing its groups after the cursor's head where they
// come in pages.
func (r ItemRepository) groupsStatement(search repository.ItemSearch, probe int) (query.Statement, error) {
	if search.Spec.GroupBy.Listed() {
		return query.OptionGroups(search, probe)
	}
	if !search.Spec.GroupBy.Paged() {
		return query.Groups(search, probe)
	}
	var after shared.ID
	if cursor := search.Spec.GroupBy.Cursor; cursor != "" {
		position, err := r.cursors.Decode(cursor)
		if err != nil {
			return query.Statement{}, errGroupsCursorInvalid
		}
		after = position.ID
	}
	return query.PagedGroups(search, after, probe)
}

// groupsPage keeps at most view.MaxGroups keyed groups; the statement read one more, whose rows are
// dropped here, so that the page knows another follows. The cursor names the last head answered.
func (r ItemRepository) groupsPage(groups []repository.ItemGroup) ([]repository.ItemGroup, repository.PageInfo) {
	keyed := 0
	for _, group := range groups {
		if !group.Absent && group.Key != view.GroupUnavailable {
			keyed++
		}
	}
	if keyed <= view.MaxGroups {
		return groups, repository.PageInfo{}
	}
	kept := groups[:view.MaxGroups]
	last, err := shared.ParseID(kept[len(kept)-1].Key)
	if err != nil {
		return kept, repository.PageInfo{}
	}
	return kept, repository.PageInfo{
		HasMore: true, NextCursor: r.cursors.Encode(security.Position{ID: last}),
	}
}

// errGroupsCursorInvalid refuses a groups' cursor this server did not sign, as a page's.
var errGroupsCursorInvalid = shared.ErrValidation.
	WithDetail("shared.cursor_invalid").
	WithFields(shared.FieldError{Path: "/group_by/groups_cursor", Code: "shared.cursor_invalid"})

// counted runs the second pass an exact count costs, and hands the numbers to whichever shape the
// answer took.
func (r ItemRepository) counted(
	ctx context.Context, tx pgx.Tx, search repository.ItemSearch, result repository.ItemQueryResult,
) (repository.ItemQueryResult, error) {
	statement, err := query.Count(search)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}

	bounded, err := r.boundedCount(ctx, tx)
	if err != nil {
		return repository.ItemQueryResult{}, err
	}
	defer func() { _ = bounded.Rollback(ctx) }()

	counted, err := r.count(ctx, bounded, statement, search, result)
	if err != nil && ctx.Err() == nil && outlastedItsBudget(err) {
		result.Uncounted = true
		return result, nil
	}
	return counted, err
}

// CountWithin counts what the query keeps and how many of those within keeps too, under the
// budget an exact count has, reading no row.
func (r ItemRepository) CountWithin(
	ctx context.Context, search repository.ItemSearch, within view.Node,
) (repository.ItemCount, error) {
	tx, err := FromContext(ctx)
	if err != nil {
		return repository.ItemCount{}, err
	}
	statement, err := query.CountWithin(search, within)
	if err != nil {
		return repository.ItemCount{}, err
	}

	bounded, err := r.boundedCount(ctx, tx)
	if err != nil {
		return repository.ItemCount{}, err
	}
	defer func() { _ = bounded.Rollback(ctx) }()

	var total, inside int64
	err = bounded.QueryRow(ctx, statement.SQL, statement.Args...).Scan(&total, &inside)
	if err != nil {
		if ctx.Err() == nil && outlastedItsBudget(err) {
			return repository.ItemCount{Uncounted: true}, nil
		}
		return repository.ItemCount{}, queryFailed("counting the query's rows", err)
	}
	return repository.ItemCount{Total: int(total), Within: int(inside)}, nil
}

// boundedCount opens the savepoint a count runs in, under the count's own statement timeout. The
// caller always rolls it back: the count only reads, and rolling back is what returns the
// transaction's timeout to what it was, whether the count finished or was cancelled. The budget
// never raises a shorter timeout already in force.
func (r ItemRepository) boundedCount(ctx context.Context, tx pgx.Tx) (pgx.Tx, error) {
	bounded, err := tx.Begin(ctx)
	if err != nil {
		return nil, queryFailed("bounding the count", err)
	}
	if _, err := bounded.Exec(ctx, `SELECT set_config('statement_timeout',
		CASE WHEN current_setting('statement_timeout')::interval = interval '0'
		       OR current_setting('statement_timeout')::interval > $1::bigint * interval '1 millisecond'
		     THEN $1::text ELSE current_setting('statement_timeout') END, true)`,
		strconv.FormatInt(r.countBudget.Milliseconds(), 10)); err != nil {
		_ = bounded.Rollback(ctx)
		return nil, queryFailed("bounding the count", err)
	}
	return bounded, nil
}

// outlastedItsBudget is a statement cancelled by its own timeout, as opposed to the caller leaving.
func outlastedItsBudget(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "57014"
}

func (r ItemRepository) count(
	ctx context.Context, tx pgx.Tx, statement query.Statement, search repository.ItemSearch,
	result repository.ItemQueryResult,
) (repository.ItemQueryResult, error) {
	rows, err := tx.Query(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return repository.ItemQueryResult{}, queryFailed("counting the query's rows", err)
	}
	defer rows.Close()

	grouped := search.Spec.GroupBy.CountsGroups()
	for rows.Next() {
		var count int64
		if !grouped {
			if err := rows.Scan(&count); err != nil {
				return repository.ItemQueryResult{}, queryFailed("reading the count", err)
			}
			result.Total = int(count)
			continue
		}

		key, err := scanGroupKey(rows, &count)
		if err != nil {
			return repository.ItemQueryResult{}, err
		}
		result.Total += int(count)
		for index := range result.Groups {
			if result.Groups[index].Key == key {
				result.Groups[index].Total = int(count)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return repository.ItemQueryResult{}, queryFailed("counting the query's rows", err)
	}
	return result, nil
}

// scanGroupKey reads one row of the grouped count: the value, rendered the way the rows themselves
// render it, and how many entries share it.
//
// The value is scanned as text whatever its column type, because the group key is text everywhere
// above this line - a uuid, an item type and a boolean all become the string a client compares
// against the key it was given.
func scanGroupKey(rows pgx.Rows, count *int64) (string, error) {
	var key *string
	if err := rows.Scan(&key, count); err != nil {
		return "", queryFailed("reading a group's count", err)
	}
	if key == nil {
		return "", nil
	}
	return *key, nil
}

// readItems runs a compiled statement and maps every row.
//
// The projection is fixed by the compiler and matches sqlc's FindWorkItemRow field for field, so
// the mapping is the same itemFrom every other read in this adapter uses. A column added to one
// and not the other fails on the first row rather than producing a wrong answer.
func readItems(ctx context.Context, tx pgx.Tx, statement query.Statement) ([]work.WorkItem, error) {
	items, _, _, err := readPositioned(ctx, tx, statement, false)
	return items, err
}

// readPositioned is readItems that, where positioned, also reads each row's group_position and
// group_key: the two columns a paged grouping answers beyond the entry's own.
func readPositioned(
	ctx context.Context, tx pgx.Tx, statement query.Statement, positioned bool,
) ([]work.WorkItem, []int64, []string, error) {
	rows, err := tx.Query(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return nil, nil, nil, queryFailed("running the item query", err)
	}
	defer rows.Close()

	items := make([]work.WorkItem, 0, 64)
	var (
		positions []int64
		keys      []string
	)
	for rows.Next() {
		var (
			row      sqlc.FindWorkItemRow
			position int64
			key      *string
		)
		destinations := []any{
			&row.ID, &row.TenantID, &row.CollectionID, &row.Type, &row.ParentID, &row.Path,
			&row.Depth, &row.Title, &row.Amount, &row.Notes, &row.IsCompleted, &row.CompletedAt, &row.CompletedBy,
			&row.CompletionCount,
			&row.BucketID, &row.OrderKey, &row.AssigneeID,
			&row.StartAt, &row.DueAt, &row.DueDateOnly, &row.DueTimeZone,
			&row.CoverKind, &row.CoverColorToken, &row.CoverMediaID, &row.CustomFields,
			&row.ContentLanguage, &row.CalendarUid,
			&row.RetentionPendingUntil, &row.RetentionRuleID, &row.RetentionAction,
			&row.RetentionBlockedBy,
			&row.ArchivedAt, &row.DeletedAt,
			&row.TrashBatchID, &row.CreatedBy, &row.CreatedAt, &row.UpdatedAt, &row.Version,
			&row.Number, &row.EntryType, &row.Status, &row.Level, &row.PartOfID,
		}
		if positioned {
			destinations = append(destinations, &position, &key)
		}
		if err := rows.Scan(destinations...); err != nil {
			return nil, nil, nil, queryFailed("reading a queried item", err)
		}
		item, err := itemFrom(row)
		if err != nil {
			return nil, nil, nil, err
		}
		items = append(items, item)
		positions = append(positions, position)
		if key != nil {
			keys = append(keys, *key)
		} else {
			keys = append(keys, "")
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, queryFailed("running the item query", err)
	}
	return items, positions, keys, nil
}

// boundary decodes the cursor the caller is continuing from.
func (r ItemRepository) boundary(cursor string) (query.Boundary, error) {
	if cursor == "" {
		return query.Boundary{}, nil
	}
	position, err := r.cursors.Decode(cursor)
	if err != nil {
		return query.Boundary{}, err
	}
	return query.Boundary{Keys: position.Keys, ID: position.ID}, nil
}

// positionIn renders a row as the boundary of the walk it ends: one key per sort term, in the sort's
// own order, and the identifier that breaks the tie. A derived term's key is read from derived.
func (r ItemRepository) positionIn(
	sort []view.SortTerm, derived map[shared.ID]*time.Time,
) func(work.WorkItem) security.Position {
	return func(last work.WorkItem) security.Position {
		keys := make([]string, 0, len(sort))
		for _, term := range sort {
			if query.Derived(term.Field) {
				keys = append(keys, query.DerivedKey(derived[last.ID]))
				continue
			}
			keys = append(keys, query.Key(term, last))
		}
		return security.Position{Keys: keys, ID: last.ID}
	}
}

// derivedKeys reads the value of a sort field that is no column of the row - an entry's next SLA
// due moment - for the page's entries, in the same transaction; nil when the sort has none.
func derivedKeys(
	ctx context.Context, tx pgx.Tx, sort []view.SortTerm, items []work.WorkItem,
) (map[shared.ID]*time.Time, error) {
	wanted := false
	for _, term := range sort {
		wanted = wanted || query.Derived(term.Field)
	}
	if !wanted || len(items) == 0 {
		return nil, nil
	}
	ids := make([]shared.ID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	keys, err := uuidsOf(ids)
	if err != nil {
		return nil, err
	}
	rows, err := sqlc.New(tx).SlaDueOf(ctx, keys)
	if err != nil {
		return nil, queryFailed("reading the entries' next SLA due moments", err)
	}
	due := make(map[shared.ID]*time.Time, len(rows))
	for _, row := range rows {
		id, err := idFrom(row.ItemID)
		if err != nil {
			return nil, err
		}
		due[id] = optionalTime(row.DueAt)
	}
	return due, nil
}

// groupKeyOf renders the grouping value of one entry, and says whether it has one at all.
//
// Text for every kind of field, because a group key travels to the client as text: the contract's
// group key is a nullable string, and a board column is looked up by the identifier it was drawn
// with (api-guidelines.md §3).
func groupKeyOf(grouping view.GroupBy, item work.WorkItem) (string, bool) {
	field := grouping.Field
	if field.Name == view.FieldDueBucket {
		var due *time.Time
		if item.Due != nil {
			due = &item.Due.At
		}
		return grouping.Due.Bucket(due), true
	}
	if _, custom := view.CustomField(field.Name); custom {
		return query.GroupKey(field, item)
	}
	switch field.Name {
	case view.FieldBucketID:
		return item.BucketID.String(), !item.BucketID.IsZero()
	case view.FieldParentID:
		return item.ParentID.String(), !item.ParentID.IsZero()
	case view.FieldParent:
		if item.ParentID.IsZero() {
			return item.PartOf.String(), !item.PartOf.IsZero()
		}
		return item.ParentID.String(), true
	case view.FieldCollection:
		return item.CollectionID.String(), true
	case view.FieldStatus:
		return item.Status, item.Status != ""
	case view.FieldCreatedBy:
		return item.CreatedBy.String(), true
	case view.FieldType:
		return string(item.Type), true
	case view.FieldEntryType:
		if item.EntryType == "" {
			return work.SystemEntryTypeKey(item.Type), true
		}
		return item.EntryType, true
	case view.FieldLevel:
		if item.Level == "" {
			return work.SystemLevelKey(item.Type), true
		}
		return item.Level, true
	case view.FieldAssigneeID:
		return item.AssigneeID.String(), !item.AssigneeID.IsZero()
	case view.FieldIsCompleted:
		if item.Completion.IsCompleted {
			return "true", true
		}
		return "false", true
	}
	return "", false
}

func queryFailed(what string, err error) error {
	return shared.ErrUnavailable.
		WithDetail("postgres.query_failed").
		WithCause(fmt.Errorf("%s: %w", what, err))
}

// Search answers the full text search: one page of entries in the order the database ranked
// them.
//
// It sits beside the query language's half rather than among the generated statements for the same
// reason that one does: the statement is compiled from a validated request, and it runs on the
// transaction the unit of work opened. What is different is the walk - a search is ordered by a
// rank the query computes rather than by a column, so the cursor carries that rank.
func (r ItemRepository) Search(
	ctx context.Context, search repository.TextSearch,
) (repository.ItemHitPage, error) {
	tx, err := FromContext(ctx)
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	size := search.Request.Size
	// A search with no words is a filtered read, ordered rather than ranked (ADR-0064): a different
	// statement, a different cursor, and the same narrowing afterwards. Everything below the split
	// is shared, because what a search *answers* did not change.
	if !search.Request.IsRanked() {
		return r.searchRows(ctx, tx, search, size)
	}

	boundary, err := r.searchBoundary(search.Request.Cursor)
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	// A query vector wider than the index is refused here for `Store`'s reason: the application
	// layer already fell back to a lexical search, and this is the second refusal a bypass meets.
	if len(search.Meaning) > repository.EmbeddingWidth {
		return repository.ItemHitPage{}, repository.EmbeddingTooWide("", len(search.Meaning))
	}
	// The vector is rendered here rather than in the compiler, so that package keeps writing only
	// constants and binding values (ADR-0026). Empty whenever the search is lexical - no provider,
	// no consent, no store, or a provider that did not answer in time - and the compiler then
	// writes the statement it wrote before semantic search existed.
	statement, err := query.Search(search, vectorLiteralOrEmpty(search.Meaning), boundary, int(pageProbe(size)))
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	hits, err := readHits(ctx, tx, statement)
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	var page repository.ItemHitPage
	page.Hits, page.Info = pageOf(hits, size, r.cursors, func(last repository.ItemHit) security.Position {
		return security.At(rankKey(last.Rank), last.Item.ID)
	})
	return page, nil
}

// searchRows answers the wordless half: the filter, in the caller's order, with the query's own
// cursor over the sort terms rather than the rank's.
func (r ItemRepository) searchRows(
	ctx context.Context, tx pgx.Tx, search repository.TextSearch, size int,
) (repository.ItemHitPage, error) {
	boundary, err := r.boundary(search.Request.Cursor)
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	statement, err := query.SearchRows(search, boundary, int(pageProbe(size)))
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	hits, err := readHits(ctx, tx, statement)
	if err != nil {
		return repository.ItemHitPage{}, err
	}

	items := make([]work.WorkItem, 0, len(hits))
	for _, hit := range hits {
		items = append(items, hit.Item)
	}
	derived, err := derivedKeys(ctx, tx, search.Request.Sort, items)
	if err != nil {
		return repository.ItemHitPage{}, err
	}
	position := r.positionIn(search.Request.Sort, derived)
	var page repository.ItemHitPage
	page.Hits, page.Info = pageOf(hits, size, r.cursors, func(last repository.ItemHit) security.Position {
		return position(last.Item)
	})
	return page, nil
}

// readHits runs the compiled statement and maps every row: the item as every other read maps it,
// the hub beside it, and the rank the ordering was built from.
func readHits(
	ctx context.Context, tx pgx.Tx, statement query.Statement,
) ([]repository.ItemHit, error) {
	rows, err := tx.Query(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return nil, queryFailed("running the search", err)
	}
	defer rows.Close()

	hits := make([]repository.ItemHit, 0, 64)
	for rows.Next() {
		var (
			row  sqlc.FindWorkItemRow
			hub  pgtype.UUID
			rank float32
			// Whether only the meaning found it; false for every search without a query vector.
			byMeaning bool
		)
		if err := rows.Scan(
			&row.ID, &row.TenantID, &row.CollectionID, &row.Type, &row.ParentID, &row.Path,
			&row.Depth, &row.Title, &row.Amount, &row.Notes, &row.IsCompleted, &row.CompletedAt, &row.CompletedBy,
			&row.CompletionCount,
			&row.BucketID, &row.OrderKey, &row.AssigneeID,
			&row.StartAt, &row.DueAt, &row.DueDateOnly, &row.DueTimeZone,
			&row.CoverKind, &row.CoverColorToken, &row.CoverMediaID, &row.CustomFields,
			&row.ContentLanguage, &row.CalendarUid,
			&row.RetentionPendingUntil, &row.RetentionRuleID, &row.RetentionAction,
			&row.RetentionBlockedBy,
			&row.ArchivedAt, &row.DeletedAt,
			&row.TrashBatchID, &row.CreatedBy, &row.CreatedAt, &row.UpdatedAt, &row.Version,
			&row.Number, &row.EntryType, &row.Status, &row.Level, &row.PartOfID,
			&hub, &rank, &byMeaning,
		); err != nil {
			return nil, queryFailed("reading a search hit", err)
		}

		item, err := itemFrom(row)
		if err != nil {
			return nil, err
		}
		hubID, err := optionalID(hub)
		if err != nil {
			return nil, err
		}
		hits = append(hits, repository.ItemHit{Item: item, HubID: hubID, Rank: rank, ByMeaning: byMeaning})
	}
	if err := rows.Err(); err != nil {
		return nil, queryFailed("running the search", err)
	}
	return hits, nil
}

// searchBoundary decodes the cursor a search is continuing from.
func (r ItemRepository) searchBoundary(cursor string) (query.SearchBoundary, error) {
	if cursor == "" {
		return query.SearchBoundary{}, nil
	}
	position, err := r.cursors.Decode(cursor)
	if err != nil {
		return query.SearchBoundary{}, err
	}

	rank, err := strconv.ParseFloat(position.SortKey(), 32)
	if err != nil {
		// The cursor is this server's own, signed, and it decoded - so a key that is not a number
		// is a defect here rather than something a client sent (security.CursorCodec).
		return query.SearchBoundary{}, shared.ErrValidation.
			WithDetail("page.cursor_invalid").
			WithCause(fmt.Errorf("the rank in the cursor is not a number: %w", err))
	}
	return query.SearchBoundary{Rank: float32(rank), ID: position.ID}, nil
}

// rankKey renders a rank for the cursor. Thirty-two bits, formatted with the precision that reads
// back as the same float: the boundary is compared against `real` in the statement, and a value
// that lost a digit on the way out would skip a row or repeat one.
func rankKey(rank float32) string {
	return strconv.FormatFloat(float64(rank), 'g', -1, 32)
}

var _ repository.ItemAggregates = ItemRepository{}

// UnavailableParents answers the parents out of the readable collections of the kept parts,
// each once, in id order, at most limit (choice 122).
func (r ItemRepository) UnavailableParents(
	ctx context.Context, search repository.ItemSearch, readable []shared.ID, limit int,
) ([]shared.ID, error) {
	tx, err := FromContext(ctx)
	if err != nil {
		return nil, err
	}
	statement, err := query.UnavailableParents(search, readable, limit)
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return nil, queryFailed("reading the unavailable parents", err)
	}
	defer rows.Close()
	parents := []shared.ID{}
	for rows.Next() {
		var value pgtype.UUID
		if err := rows.Scan(&value); err != nil {
			return nil, queryFailed("reading an unavailable parent", err)
		}
		id, err := idFrom(value)
		if err != nil {
			return nil, err
		}
		parents = append(parents, id)
	}
	if err := rows.Err(); err != nil {
		return nil, queryFailed("reading the unavailable parents", err)
	}
	return parents, nil
}

// Aggregate answers a summary of the entries the search keeps, one row per group and period.
func (r ItemRepository) Aggregate(
	ctx context.Context, search repository.ItemSearch, aggregation view.Aggregation, timeZone string,
) (repository.ItemAggregateResult, error) {
	tx, err := FromContext(ctx)
	if err != nil {
		return repository.ItemAggregateResult{}, err
	}
	statement, err := query.Aggregate(search, aggregation, timeZone, view.MaxAggregateRows+1)
	if err != nil {
		return repository.ItemAggregateResult{}, err
	}

	rows, err := tx.Query(ctx, statement.SQL, statement.Args...)
	if err != nil {
		return repository.ItemAggregateResult{}, queryFailed("aggregating the query's rows", err)
	}
	defer rows.Close()

	var result repository.ItemAggregateResult
	for rows.Next() {
		var group, period *string
		var value pgtype.Numeric
		var row repository.ItemAggregateRow
		if err := rows.Scan(&group, &period, &row.Count, &value); err != nil {
			return repository.ItemAggregateResult{}, queryFailed("reading an aggregate row", err)
		}
		if group != nil {
			row.Group = *group
		}
		if period != nil {
			row.Period = *period
		}
		if value.Valid {
			text, err := value.Value()
			if err != nil {
				return repository.ItemAggregateResult{}, queryFailed("reading an aggregate value", err)
			}
			if spelled, ok := text.(string); ok {
				row.Value = &spelled
			}
		}
		if len(result.Rows) == view.MaxAggregateRows {
			result.Truncated = true
			break
		}
		result.Rows = append(result.Rows, row)
	}
	if err := rows.Err(); err != nil {
		return repository.ItemAggregateResult{}, queryFailed("aggregating the query's rows", err)
	}
	return result, nil
}
