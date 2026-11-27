// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import "testing"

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
		{name: "the parent across places is no grouping",
			raw: map[string]any{"field": "parent"}, code: "query.field_not_groupable"},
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
