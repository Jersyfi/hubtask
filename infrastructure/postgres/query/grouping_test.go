// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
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
// compared on its own so that its index serves it.
func TestTheParentAcrossPlacesComparesBothColumns(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	tests := map[string]struct {
		filter map[string]any
		want   string
	}{
		"EQ": {map[string]any{"field": "parent", "op": "EQ", "value": id},
			`(wi.parent_id = $2::uuid OR (wi.parent_id IS NULL AND wi.part_of_id = $3::uuid))`},
		"IN": {map[string]any{"field": "parent", "op": "IN", "value": []any{id}},
			`(wi.parent_id = ANY($2::uuid[]) OR (wi.parent_id IS NULL AND wi.part_of_id = ANY($3::uuid[])))`},
		"IS_NULL": {map[string]any{"field": "parent", "op": "IS_NULL"},
			`(wi.parent_id IS NULL AND wi.part_of_id IS NULL)`},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			statement, err := Rows(searchOf(t, test.filter, view.Spec{}), Boundary{}, 51)
			if err != nil {
				t.Fatalf("compilation failed: %v", err)
			}
			if !strings.Contains(statement.SQL, test.want) {
				t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, test.want)
			}
			if strings.Contains(statement.SQL, id) {
				t.Errorf("the id is in the text:\n  %s", statement.SQL)
			}
		})
	}
}
