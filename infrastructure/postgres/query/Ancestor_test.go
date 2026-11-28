// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

var epicLevel = view.LevelRef{Key: "epic", Shape: "TASK", Stored: "epic"}

// The level's predicate as wi_by_level_idx keys it, and never a coalesce in a condition
// (known-traps.md).
const ancestorOnLevel = `CASE WHEN a.level IS NULL THEN '' ELSE a.level END = $`

// Data §8.3: an ancestor leaf compares the nearest ancestor on the key's level - on the entry's own
// path, or for a part on its parent's, only in a readable collection; *Without <level>* is no
// ancestor on that level at all, and never a part whose parent is out of reach.
func TestAnAncestorLeafComparesTheNearestAncestorOnTheLevel(t *testing.T) {
	id := "11111111-1111-4111-8111-111111111111"
	readable := shared.ID("22222222-2222-4222-8222-222222222222")
	for name, test := range map[string]struct {
		filter map[string]any
		want   []string
	}{
		"EQ": {map[string]any{"field": "ancestor.epic", "op": "EQ", "value": id}, []string{
			`(CASE WHEN wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL THEN (SELECT a.id FROM work_item p CROSS JOIN LATERAL unnest(work_item_path_ids(p.path)) AS pa(id) JOIN work_item a ON a.tenant_id = current_tenant_id() AND a.id = pa.id AND a.type = $`,
			`p.id = wi.part_of_id AND p.collection_id = ANY($`,
			`ORDER BY a.depth DESC LIMIT 1) ELSE (SELECT a.id FROM unnest(work_item_path_ids(wi.path)) AS pa(id) JOIN work_item a ON a.tenant_id = current_tenant_id() AND a.id = pa.id WHERE a.id <> wi.id AND a.type = $`,
			`ORDER BY a.depth DESC LIMIT 1) END) = $`, ancestorOnLevel,
		}},
		"IN": {map[string]any{"field": "ancestor.epic", "op": "IN", "value": []any{id}}, []string{
			`LIMIT 1) END) = ANY($`,
		}},
		"IS_NULL": {map[string]any{"field": "ancestor.epic", "op": "IS_NULL"}, []string{
			`(NOT EXISTS (SELECT 1 FROM unnest(work_item_path_ids(wi.path)) AS pa(id) JOIN work_item a ON a.tenant_id = current_tenant_id() AND a.id = pa.id WHERE a.id <> wi.id AND a.type = $`,
			`AND (NOT (wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL) OR (EXISTS (SELECT 1 FROM work_item p WHERE p.tenant_id = current_tenant_id() AND p.id = wi.part_of_id AND p.collection_id = ANY($`,
			`AND NOT EXISTS (SELECT 1 FROM work_item p CROSS JOIN LATERAL unnest(work_item_path_ids(p.path)) AS pa(id) JOIN work_item a ON`, ancestorOnLevel,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			search := searchOf(t, test.filter, view.Spec{})
			search.Spec = search.Spec.AnswerLevels([]view.LevelRef{epicLevel}, nil).AnswerCollections([]shared.ID{readable})
			statement, err := Rows(search, Boundary{}, 51)
			if err != nil {
				t.Fatalf("compilation failed: %v", err)
			}
			for _, want := range test.want {
				if !strings.Contains(statement.SQL, want) {
					t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
				}
			}
			if strings.Contains(statement.SQL, "epic") || strings.Contains(statement.SQL, id) ||
				strings.Contains(statement.SQL, readable.String()) || strings.Contains(statement.SQL, "coalesce(a.level") {
				t.Errorf("a value or a coalesce is in the text:\n  %s", statement.SQL)
			}
			if !boundIDs(statement, readable) {
				t.Errorf("the readable collections are not bound: %v", statement.Args)
			}
		})
	}
}

// A key no level has compares no ancestor: EQ matches nothing, IS_NULL every entry not unavailable.
func TestAnAncestorOfAnUnknownLevelComparesNothing(t *testing.T) {
	for op, want := range map[string]string{
		"EQ":      `(NULL::uuid) = $`,
		"IS_NULL": `NOT (wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM work_item p WHERE`,
	} {
		filter := map[string]any{"field": "ancestor.saga", "op": op}
		if op == "EQ" {
			filter["value"] = "11111111-1111-4111-8111-111111111111"
		}
		search := searchOf(t, filter, view.Spec{})
		search.Spec = search.Spec.AnswerLevels([]view.LevelRef{epicLevel}, nil)
		statement, err := Rows(search, Boundary{}, 51)
		if err != nil {
			t.Fatalf("%s: compilation failed: %v", op, err)
		}
		if !strings.Contains(statement.SQL, want) || strings.Contains(statement.SQL, "saga") {
			t.Errorf("%s compiled to\n  %s", op, statement.SQL)
		}
	}
}

// Data §8.3: grouped by ancestor, in two phases - the heads are the entries on the level that are
// the nearest ancestor of a row, each group's rows those of its subtree whose nearest ancestor it is
// and the parts below it, the parts out of reach in UNAVAILABLE and the entries without an
// ancestor on the level last; every row carries its group's key.
func TestAGroupingByAncestorPagesItsHeads(t *testing.T) {
	group, err := view.ParseGroupBy(map[string]any{"field": "ancestor.epic"}, "/group_by")
	if err != nil {
		t.Fatalf("the grammar refused the grouping: %v", err)
	}
	readable := shared.ID("22222222-2222-4222-8222-222222222222")
	spec := view.Spec{GroupBy: group}.AnswerLevels([]view.LevelRef{epicLevel}, nil).AnswerCollections([]shared.ID{readable})
	statement, err := PagedGroups(searchOf(t, nil, spec), shared.ID(""), 51)
	if err != nil {
		t.Fatalf("compilation failed: %v", err)
	}
	for _, want := range []string{
		// Phase 1: the heads are the entries on the level in the scope's collection, and the
		// nearest ancestors of its parts, each kept where its group holds a row.
		`(SELECT h.id AS g, h.path AS p, concat(rtrim(h.path, chr(47)), '0') AS e, h.collection_id, h.order_key FROM work_item h WHERE h.tenant_id = current_tenant_id() AND h.collection_id = $`,
		` AND h.type = $`,
		` UNION SELECT h.id, h.path, concat(rtrim(h.path, chr(47)), '0'), h.collection_id, h.order_key FROM work_item h WHERE h.tenant_id = current_tenant_id() AND h.id IN (SELECT CASE WHEN wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL THEN (SELECT a.id FROM work_item p CROSS JOIN LATERAL unnest(`,
		`) h WHERE EXISTS (SELECT wi.id FROM (SELECT s.* FROM work_item s WHERE `,
		// Phase 2: a group's rows are the head's subtree by its path range, nearest to it, and the
		// parts whose parent lies in that subtree. Each read is fenced (OFFSET 0), so that the
		// filter's collection is no second index ANDed to the range; the entries between head and
		// row are asked only where the subtree holds another entry on the level.
		// The rows come whole from their own statement and are ordered there, not read again by
		// their key (choice 170).
		`CROSS JOIN LATERAL (SELECT wi.id FROM (SELECT wi.* FROM (SELECT s.* FROM work_item s WHERE s.tenant_id = current_tenant_id() AND s.path ~>=~ k.p AND s.path ~<~ k.e AND s.id <> k.g OFFSET 0) wi WHERE `,
		` AND (NOT EXISTS (SELECT 1 FROM work_item n WHERE n.tenant_id = current_tenant_id() AND n.path ~>=~ k.p AND n.path ~<~ k.e AND n.id <> k.g AND n.type = $`,
		` OR NOT EXISTS (SELECT 1 FROM unnest(work_item_path_ids(substr(wi.path, length(k.p)))) AS pa(id) JOIN work_item a ON `,
		` UNION ALL SELECT wi.* FROM (SELECT d.id FROM work_item d WHERE d.tenant_id = current_tenant_id() AND d.path ~>=~ k.p AND d.path ~<~ k.e AND d.collection_id = ANY($`,
		`::uuid[]) OFFSET 0) d CROSS JOIN LATERAL (SELECT s.* FROM work_item s WHERE s.tenant_id = current_tenant_id() AND s.part_of_id = d.id AND s.parent_id IS NULL OFFSET 0) wi WHERE `,
		`LIMIT 1) END) = k.g) wi WHERE true ORDER BY `,
		`::bigint, NULL::uuid FROM (SELECT wi.id FROM work_item wi WHERE `,
		` AND (wi.parent_id IS NULL AND wi.part_of_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM work_item p WHERE`,
		` AND (NOT EXISTS (SELECT 1 FROM unnest(work_item_path_ids(wi.path)) AS pa(id) JOIN work_item a ON`,
		`, group_position, group_key FROM (SELECT `,
		`c.g::text AS group_key`,
	} {
		if !strings.Contains(statement.SQL, want) {
			t.Errorf("compiled to\n  %s\nand should contain\n  %s", statement.SQL, want)
		}
	}
	if strings.Contains(statement.SQL, "wi.id IN (SELECT wi.id FROM (SELECT s.*") {
		t.Errorf("a group's rows are matched back to work_item by id:\n  %s", statement.SQL)
	}
	if strings.Contains(statement.SQL, "epic") || !boundIDs(statement, readable) {
		t.Errorf("the key or the collections are not bound apart from the text: %v", statement.Args)
	}
}
