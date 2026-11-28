// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// The groupable fields of the levels concept (contract §5, data.md §8.3).
func TestTheParentGroupsAndPagesItsGroups(t *testing.T) {
	tests := []struct {
		name   string
		raw    map[string]any
		field  string
		paged  bool
		cursor string
		code   string
	}{
		{name: "parent_id groups, in pages", raw: map[string]any{"field": "parent_id"},
			field: FieldParentID, paged: true},
		{name: "the groups' cursor is kept where the groups are pages",
			raw:   map[string]any{"field": "parent_id", "groups_cursor": "c1"},
			field: FieldParentID, paged: true, cursor: "c1"},
		{name: "a null cursor is the first page",
			raw:   map[string]any{"field": "parent_id", "groups_cursor": nil},
			field: FieldParentID, paged: true},
		{name: "a grouping without pages keeps no cursor",
			raw:   map[string]any{"field": "bucket_id", "groups_cursor": "c1"},
			field: FieldBucketID},
		{name: "a level groups by its branches, without pages",
			raw: map[string]any{"field": "level"}, field: FieldLevel},
		{name: "a cursor that is no text is refused",
			raw:  map[string]any{"field": "parent_id", "groups_cursor": 7.0},
			code: "query.value_type_invalid"},
		{name: "the parent across places groups, in pages",
			raw: map[string]any{"field": "parent"}, field: FieldParent, paged: true},
		{name: "the labels group, in pages",
			raw: map[string]any{"field": "labels", "groups_cursor": "c2"}, field: FieldLabels, paged: true, cursor: "c2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			group, err := ParseGroupBy(tt.raw, "/group_by")
			if tt.code != "" {
				if code := detailOf(t, err); code != tt.code {
					t.Fatalf("detail code = %q, want %q", code, tt.code)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected refusal: %v", err)
			}
			if group.Field.Name != tt.field || group.Paged() != tt.paged || group.Cursor != tt.cursor {
				t.Errorf("read as %+v (paged %v)", group, group.Paged())
			}
		})
	}
	if MaxGroups != 200 {
		t.Errorf("MaxGroups is %d, the contract says 200", MaxGroups)
	}
}

func TestTheParentAcrossPlacesIsAField(t *testing.T) {
	parent, known := FieldByName(FieldParent)
	if !known {
		t.Fatal("parent is not in the catalogue")
	}
	for _, op := range []Operator{OpEq, OpIn, OpIsNull} {
		if !parent.Permits(op) {
			t.Errorf("parent refuses %s", op)
		}
	}
	if parent.Permits(OpNeq) || parent.Sortable {
		t.Errorf("parent permits more than the contract: %+v", parent)
	}
	query, err := ParseQuery("parent.any: none", "/q")
	if err != nil {
		t.Fatalf("parent.any: refused: %v", err)
	}
	raw, err := query.EntryFilter("/q")
	if err != nil {
		t.Fatal(err)
	}
	if node := parsed(t, raw); !node.IsLeaf() || node.Field.Name != FieldParent || node.Op != OpIsNull {
		t.Errorf("parent.any: read as %+v", node)
	}
}

// A parent in another place reaches a reader only where they may read its collection (UC-WRK-48,
// choices 55 and 66), so a parent leaf asks the use case for the collections the reader reads.
func TestTheParentAcrossPlacesAsksForTheReadableCollections(t *testing.T) {
	leaf := parsed(t, map[string]any{"field": "parent", "op": "EQ", "value": "11111111-1111-4111-8111-111111111111"})
	other := parsed(t, map[string]any{"field": "parent_id", "op": "IS_NULL"})
	tree := Node{Op: OpAnd, Nodes: []Node{leaf, other}}
	if !NeedsOf(&tree).Readable || NeedsOf(&other).Readable {
		t.Fatalf("needs: %+v, %+v", NeedsOf(&tree), NeedsOf(&other))
	}
	readable := []shared.ID{"22222222-2222-4222-8222-222222222222"}
	answered := tree.AnswerReadable(readable)
	if got := answered.Nodes[0].Asked; got == nil || len(got.Readable) != 1 || got.Readable[0] != readable[0] {
		t.Errorf("the parent leaf is answered %+v", got)
	}
	if answered.Nodes[1].Asked != nil {
		t.Errorf("another leaf is answered %+v", answered.Nodes[1].Asked)
	}
	none := leaf.AnswerReadable(nil)
	if none.Asked == nil || none.Asked.Readable == nil {
		t.Errorf("no readable collection is no answer: %+v", none.Asked)
	}
}

// Grouped by labels, an entry stands in each of its groups and no group has a head or an
// unavailable group: a label is no entry a reader may lose sight of (data.md §8.3).
func TestAGroupingByLabelsHasNoHeadAndNoUnavailableGroup(t *testing.T) {
	for name, want := range map[string][2]bool{
		FieldLabels: {false, false}, FieldParentID: {true, false}, FieldParent: {true, true},
		"ancestor.epic": {true, true},
	} {
		group, err := ParseGroupBy(map[string]any{"field": name}, "/group_by")
		if err != nil {
			t.Fatalf("%s refused: %v", name, err)
		}
		if group.Headed() != want[0] || group.Unavailable() != want[1] {
			t.Errorf("%s: headed %v, unavailable %v", name, group.Headed(), group.Unavailable())
		}
	}
}
