// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

func parentGrouping(t *testing.T) view.Spec {
	t.Helper()
	group, err := view.ParseGroupBy(map[string]any{"field": "parent_id"}, "/group_by")
	if err != nil {
		t.Fatalf("the grammar refused the grouping: %v", err)
	}
	return view.Spec{GroupBy: group}
}

// Grouped by parent, the groups are data without a bound, so they come in pages of MaxGroups in
// their head's position, and the entries without a parent once, on the last page (data.md §8.3).
func TestAGroupingByParentPagesItsGroupsInTheirHeadsPosition(t *testing.T) {
	statement, err := PagedGroups(searchOf(t, nil, parentGrouping(t)), shared.ID(""), 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	for _, want := range []string{
		`WITH k AS MATERIALIZED (SELECT h.id AS g, row_number() OVER (ORDER BY h.collection_id, h.order_key COLLATE "C", h.id) AS pos FROM work_item h WHERE h.tenant_id = current_tenant_id() AND h.id IN (SELECT wi.parent_id FROM work_item wi WHERE `,
		` AND wi.parent_id IS NOT NULL) ORDER BY h.collection_id, h.order_key COLLATE "C", h.id LIMIT $`,
		`FROM k CROSS JOIN LATERAL (SELECT wi.id FROM work_item wi WHERE `,
		` AND wi.parent_id = k.g ORDER BY wi.order_key COLLATE "C" ASC, wi.id LIMIT $`,
		` AND wi.parent_id IS NULL AND (SELECT count(*) FROM k) <= $`,
		`JOIN work_item wi ON wi.tenant_id = current_tenant_id() AND wi.id = c.id LEFT JOIN work_item_retention rt`,
		`) g ORDER BY group_position, order_key COLLATE "C" ASC, id`,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
		}
	}
	if strings.Contains(statement.SQL, "> (SELECT c.collection_id") {
		t.Errorf("the first page continues after a head:\n  %s", statement.SQL)
	}
	var bounds []int64
	for _, arg := range statement.Args {
		if n, ok := arg.(int64); ok {
			bounds = append(bounds, n)
		}
	}
	for _, want := range []int64{view.MaxGroups + 1, view.MaxGroups + 2, view.MaxGroups, 51} {
		found := false
		for _, n := range bounds {
			found = found || n == want
		}
		if !found {
			t.Errorf("no bound %d among %v", want, bounds)
		}
	}
}

func TestTheNextPageOfGroupsStartsAfterTheCursorsHead(t *testing.T) {
	head := shared.MustParseID("11111111-1111-4111-8111-111111111111")
	statement, err := PagedGroups(searchOf(t, nil, parentGrouping(t)), head, 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	want := ` AND (h.collection_id, h.order_key COLLATE "C", h.id) > (SELECT c.collection_id, c.order_key COLLATE "C", c.id FROM work_item c WHERE c.tenant_id = current_tenant_id() AND c.id = $`
	if !strings.Contains(statement.SQL, want) {
		t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
	}
	if strings.Contains(statement.SQL, head.String()) {
		t.Errorf("the head's id is in the text, not bound:\n  %s", statement.SQL)
	}
}

// The plain grouping has no cursor over its groups, so a paged field never reaches it.
func TestAPagedGroupingIsNoPlainGrouping(t *testing.T) {
	if _, err := Groups(searchOf(t, nil, parentGrouping(t)), 51); err == nil {
		t.Fatal("Groups compiled a grouping whose groups come in pages")
	}
	bucket, _ := view.ParseGroupBy(map[string]any{"field": "bucket_id"}, "/group_by")
	if _, err := PagedGroups(searchOf(t, nil, view.Spec{GroupBy: bucket}), shared.ID(""), 51); err == nil {
		t.Fatal("PagedGroups compiled a grouping without pages")
	}
}

// The parent across places is the tree parent, else the parent in another place, each column
// compared on its own so that its index serves it; a parent in another place matches only where the
// use case answered it readable, bound as one array (choice 122).
func TestTheParentAcrossPlacesComparesBothColumns(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	readable := shared.ID("22222222-2222-4222-8222-222222222222")
	tests := map[string]struct {
		filter map[string]any
		want   string
	}{
		"EQ": {map[string]any{"field": "parent", "op": "EQ", "value": id},
			`(wi.parent_id = $2::uuid OR (wi.parent_id IS NULL AND wi.part_of_id = ANY($3::uuid[])))`},
		"IN": {map[string]any{"field": "parent", "op": "IN", "value": []any{id}},
			`(wi.parent_id = ANY($2::uuid[]) OR (wi.parent_id IS NULL AND wi.part_of_id = ANY($3::uuid[])))`},
		"IS_NULL": {map[string]any{"field": "parent", "op": "IS_NULL"},
			`(wi.parent_id IS NULL AND wi.part_of_id IS NULL)`},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			search := searchOf(t, test.filter, view.Spec{})
			answered := search.Spec.Filter.AnswerReadable([]shared.ID{readable})
			search.Spec.Filter = &answered
			statement, err := Rows(search, Boundary{}, 51)
			if err != nil {
				t.Fatalf("compilation failed: %v", err)
			}
			if !strings.Contains(statement.SQL, test.want) {
				t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, test.want)
			}
			if strings.Contains(statement.SQL, id) || strings.Contains(statement.SQL, readable.String()) {
				t.Errorf("an id is in the text:\n  %s", statement.SQL)
			}
			if name != "IS_NULL" && !boundIDs(statement, readable) {
				t.Errorf("the readable parents are not bound: %v", statement.Args)
			}
		})
	}
}

// An unanswered parent leaf binds no parent, so a parent in another place matches nothing.
func TestAnUnansweredParentLeafReadsNoParentInAnotherPlace(t *testing.T) {
	statement, err := Rows(searchOf(t, map[string]any{
		"field": "parent", "op": "EQ", "value": "11111111-1111-4111-8111-111111111111",
	}, view.Spec{}), Boundary{}, 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	if !strings.Contains(statement.SQL, `wi.part_of_id = ANY($3::uuid[])`) {
		t.Fatalf("compiled to\n  %s", statement.SQL)
	}
	if bound, ok := statement.Args[2].([]string); !ok || len(bound) != 0 {
		t.Errorf("an unanswered leaf bound %#v", statement.Args[2])
	}
}

// boundIDs reports whether a statement binds exactly the ids as one array.
func boundIDs(statement Statement, ids ...shared.ID) bool {
	for _, arg := range statement.Args {
		bound, ok := arg.([]string)
		if !ok || len(bound) != len(ids) {
			continue
		}
		same := true
		for i, id := range ids {
			same = same && bound[i] == id.String()
		}
		if same {
			return true
		}
	}
	return false
}

// Grouped by the parent across places, the heads are the tree parents and the parents in another
// place in a collection the reader reads; a part whose parent is out of reach stands in one group
// after the keyed ones, and the entries with neither parent last (contract §5, data.md §8.3).
func TestAGroupingByTheParentAcrossPlacesKeepsAnUnreadableParentOut(t *testing.T) {
	group, err := view.ParseGroupBy(map[string]any{"field": "parent"}, "/group_by")
	if err != nil {
		t.Fatalf("the grammar refused the grouping: %v", err)
	}
	readable := shared.ID("22222222-2222-4222-8222-222222222222")
	group.Readable = []shared.ID{readable}
	statement, err := PagedGroups(searchOf(t, nil, view.Spec{GroupBy: group}), shared.ID(""), 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	for _, want := range []string{
		// One set of heads, no OR: an OR over two semi-joins was read as a scan of the whole
		// collection in its manual order.
		`AND h.id IN (SELECT wi.parent_id FROM work_item wi WHERE `,
		` AND wi.parent_id IS NOT NULL UNION ALL SELECT p.id FROM work_item p WHERE p.tenant_id = current_tenant_id() AND p.collection_id = ANY($`,
		`::uuid[]) AND p.id IN (SELECT wi.part_of_id FROM work_item wi WHERE `,
		` AND wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL))`,
		` AND (wi.parent_id = k.g OR (wi.parent_id IS NULL AND wi.part_of_id = k.g)) ORDER BY `,
		` AND (wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM work_item p WHERE p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id AND p.collection_id = ANY($`,
		` AND wi.parent_id IS NULL AND wi.part_of_id IS NULL AND (SELECT count(*) FROM k) <= $`,
		`, group_position, group_key FROM (SELECT `,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
		}
	}
	if strings.Contains(statement.SQL, readable.String()) || !boundIDs(statement, readable) {
		t.Errorf("the readable collections are not bound apart from the text: %v", statement.Args)
	}
	if strings.Contains(statement.SQL, "coalesce(wi.parent_id") {
		t.Errorf("a coalesce stands where an index condition should:\n  %s", statement.SQL)
	}
}

// Grouped by labels (data.md §8.3), the groups are the live labels the kept entries carry, in the
// labels' own order - their collection, then their name - and an entry stands in each of its
// groups; *No label* comes once, on the last page, and no group is unavailable.
func TestAGroupingByLabelsPagesItsLabelsInTheirOrder(t *testing.T) {
	group, err := view.ParseGroupBy(map[string]any{"field": "labels"}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	after := shared.MustParseID("11111111-1111-4111-8111-111111111111")
	statement, err := PagedGroups(searchOf(t, nil, view.Spec{GroupBy: group}), after, 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	position := `h.collection_id, h.name COLLATE hubtask_name, h.id`
	for _, want := range []string{
		`WITH k AS MATERIALIZED (SELECT h.id AS g, row_number() OVER (ORDER BY ` + position + `) AS pos FROM label h WHERE h.tenant_id = current_tenant_id() AND h.deleted_at IS NULL AND h.id IN (SELECT il.label_id FROM item_label il JOIN work_item wi ON wi.tenant_id = il.tenant_id AND wi.id = il.item_id WHERE il.tenant_id = current_tenant_id() AND `,
		` AND (` + position + `) > (SELECT c.collection_id, c.name COLLATE hubtask_name, c.id FROM label c WHERE c.tenant_id = current_tenant_id() AND c.id = $`,
		` ORDER BY ` + position + ` LIMIT $`,
		` AND wi.id IN (SELECT il.item_id FROM item_label il WHERE il.tenant_id = current_tenant_id() AND il.label_id = k.g) ORDER BY `,
		` AND NOT EXISTS (SELECT 1 FROM item_label il JOIN label l ON l.tenant_id = il.tenant_id AND l.id = il.label_id WHERE il.tenant_id = current_tenant_id() AND il.item_id = wi.id AND l.deleted_at IS NULL) AND (SELECT count(*) FROM k) <= $`,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
		}
	}
	if strings.Contains(statement.SQL, "u.id") || strings.Contains(statement.SQL, after.String()) {
		t.Errorf("an unavailable group, or the cursor's label in the text:\n  %s", statement.SQL)
	}
	if _, err := Groups(searchOf(t, nil, view.Spec{GroupBy: group}), 51); err == nil {
		t.Error("the plain grouping compiled a grouping by labels")
	}
}

// Grouped by a MULTI_SELECT field (data.md §8.3), the groups are its options, bound as one array in
// the definitions' order: an entry stands in the group of each option it holds, and the entries
// holding none of them come last. No page of groups, no head, no unavailable group; no option and
// no key reaches the text.
func TestAGroupingBySeveralChoicesReadsAGroupPerOption(t *testing.T) {
	group, err := view.ParseGroupBy(map[string]any{"field": "custom_fields.tags"}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	spec := shapedSearch(t, nil, view.Spec{GroupBy: group}, map[string]view.CustomShape{
		"tags": view.ShapeOf([]work.CustomFieldKind{work.CustomFieldMultiSelect}),
	})
	spec, err = spec.AnswerOptions([][]string{{"red'; --", "green"}})
	if err != nil {
		t.Fatal(err)
	}
	statement, err := OptionGroups(searchOf(t, nil, spec), 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	for _, want := range []string{
		`FROM unnest($`,
		`::text[]) WITH ORDINALITY AS k(g, pos) CROSS JOIN LATERAL (SELECT wi.id FROM work_item wi WHERE `,
		` AND EXISTS (SELECT 1 FROM ` + customDefinitionJoin + `$`,
		`::text AND efv.text = k.g) ORDER BY `,
		` AND NOT EXISTS (SELECT 1 FROM ` + customDefinitionJoin + `$`,
		`::text AND efv.text = ANY($`,
		`) g ORDER BY group_position, `,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
		}
	}
	if strings.Contains(statement.SQL, "red") || strings.Contains(statement.SQL, "'tags'") ||
		strings.Contains(statement.SQL, "u.id") {
		t.Errorf("an option or the key in the text, or an unavailable group:\n  %s", statement.SQL)
	}
	if _, err := Groups(searchOf(t, nil, spec), 51); err == nil {
		t.Error("the plain grouping compiled a grouping by several choices")
	}
}

// An exact count beside a grouping that keys no one value per entry - by labels, by the parent
// across places, by ancestor, by several choices - counts the entries once and no group.
func TestAnExactCountBesideAGroupingWithoutOneKeyCountsTheTotal(t *testing.T) {
	for _, name := range []string{"labels", "parent", "ancestor.epic"} {
		group, err := view.ParseGroupBy(map[string]any{"field": name}, "/group_by")
		if err != nil {
			t.Fatal(err)
		}
		statement, err := Count(searchOf(t, nil, view.Spec{GroupBy: group}))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !strings.HasPrefix(statement.SQL, `SELECT count(*)::bigint FROM work_item wi WHERE `) {
			t.Errorf("%s counted as\n  %s", name, statement.SQL)
		}
	}
	group, err := view.ParseGroupBy(map[string]any{"field": "custom_fields.tags"}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	options := shapedSearch(t, nil, view.Spec{GroupBy: group}, map[string]view.CustomShape{
		"tags": view.ShapeOf([]work.CustomFieldKind{work.CustomFieldMultiSelect}),
	})
	statement, err := Count(searchOf(t, nil, options))
	if err != nil || !strings.HasPrefix(statement.SQL, `SELECT count(*)::bigint FROM work_item wi WHERE `) {
		t.Errorf("several choices counted as %v\n  %s", err, statement.SQL)
	}
	statement, err = Count(searchOf(t, nil, parentGrouping(t)))
	if err != nil || !strings.HasPrefix(statement.SQL, `SELECT wi.parent_id::text, count(*)::bigint`) {
		t.Errorf("parent_id counted as %v\n  %s", err, statement.SQL)
	}
}

// Grouped by goals (UC-WRK-49 check 8, OKR's view by goal), the groups are the live
// goals in the places the reader reads goals in that a kept entry serves, linked or as a milestone's
// entry, in the goals' order; an entry stands in each of its goals' groups, and the entries that
// serve none of them come once, on the last page. The places are bound, never in the text.
func TestAGroupingByGoalsPagesTheGoalsTheReaderReads(t *testing.T) {
	group, err := view.ParseGroupBy(map[string]any{"field": "goals"}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	hub := shared.MustParseID("22222222-2222-4222-8222-222222222222")
	spec := view.Spec{GroupBy: group}.AnswerGoals(view.GoalPlaces{Hubs: []shared.ID{hub}, Workspace: true})
	after := shared.MustParseID("11111111-1111-4111-8111-111111111111")
	statement, err := PagedGroups(searchOf(t, nil, spec), after, 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	links := `(SELECT ge.goal_id, ge.entry_id FROM goal_entry ge JOIN goal g ON g.tenant_id = ge.tenant_id AND g.id = ge.goal_id WHERE ge.tenant_id = current_tenant_id() AND g.deleted_at IS NULL AND (g.hub_id = ANY($`
	for _, want := range []string{
		`WITH k AS MATERIALIZED (SELECT h.id AS g, row_number() OVER (ORDER BY h.created_at, h.id) AS pos FROM goal h WHERE h.tenant_id = current_tenant_id() AND h.id IN (SELECT gl.goal_id FROM ` + links,
		` UNION ALL SELECT g.id, (r.result->>'entry_id')::uuid FROM goal g CROSS JOIN LATERAL jsonb_array_elements(g.key_results) AS r(result) WHERE g.tenant_id = current_tenant_id() AND g.deleted_at IS NULL AND (g.hub_id = ANY($`,
		`AND r.result->>'kind' = 'MILESTONE' AND r.result->>'entry_id' <> '') gl WHERE gl.entry_id IN (SELECT wi.id FROM work_item wi WHERE `,
		` AND (h.created_at, h.id) > (SELECT c.created_at, c.id FROM goal c WHERE c.tenant_id = current_tenant_id() AND c.id = $`,
		` AND wi.id IN (SELECT gl.entry_id FROM ` + links,
		` gl WHERE gl.goal_id = k.g) ORDER BY `,
		` AND wi.id NOT IN (SELECT gl.entry_id FROM ` + links,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
		}
	}
	if strings.Contains(statement.SQL, hub.String()) || strings.Contains(statement.SQL, "u.id") {
		t.Errorf("a place in the text, or an unavailable group:\n  %s", statement.SQL)
	}
	var hubs, workspace bool
	for _, arg := range statement.Args {
		if list, ok := arg.([]string); ok && len(list) == 1 && list[0] == hub.String() {
			hubs = true
		}
		if flag, ok := arg.(bool); ok && flag {
			workspace = true
		}
	}
	if !hubs || !workspace {
		t.Errorf("the places are not bound: %v", statement.Args)
	}
	if group.CountsGroups() {
		t.Error("an exact count counts each goal's group, where an entry stands in several")
	}
}

// A goals leaf keeps the entries serving one of the goals named, among the goals the reader reads;
// it takes CONTAINS alone, the key a group's next page is asked by.
func TestAGoalsLeafAsksTheGoalsLinks(t *testing.T) {
	goal := "33333333-3333-4333-8333-333333333333"
	statement := compile(t, map[string]any{"field": "goals", "op": "CONTAINS", "value": goal}, view.Spec{}.AnswerGoals(view.GoalPlaces{}))
	if !strings.Contains(statement.SQL, `wi.id IN (SELECT gl.entry_id FROM (SELECT ge.goal_id, ge.entry_id FROM goal_entry ge`) ||
		!strings.Contains(statement.SQL, ` gl WHERE gl.goal_id = ANY($`) || strings.Contains(statement.SQL, goal) {
		t.Errorf("compiled to\n  %s", statement.SQL)
	}
	if _, err := view.ParseFilter(map[string]any{"field": "goals", "op": "CONTAINS_ALL", "value": []any{goal}}, "/filter"); err == nil {
		t.Error("a goals leaf took CONTAINS_ALL")
	}
}
