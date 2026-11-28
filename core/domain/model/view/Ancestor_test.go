// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// Data §8.1: `ancestor.<key>` is recognised by its shape, and a malformed name is no field.
func TestAnAncestorFieldIsRecognisedByShape(t *testing.T) {
	for name, want := range map[string]bool{
		"ancestor.epic": true, "ancestor.e": true, "ancestor.big_epic2": true,
		"ancestor." + strings.Repeat("a", 50): true,
		"ancestor.":                           false, "ancestor.Epic": false, "ancestor.2x": false,
		"ancestor.ep-ic": false, "ancestor." + strings.Repeat("a", 51): false, "ancestors.epic": false,
	} {
		if _, got := AncestorField(name); got != want {
			t.Errorf("%q recognised %v, want %v", name, got, want)
		}
		_, err := field(name, "/filter/field")
		if want && err != nil {
			t.Errorf("%q refused: %v", name, err)
		}
		if !want && strings.HasPrefix(name, "ancestor") && !isFieldUnknown(err) {
			t.Errorf("%q answered %v, want query.field_unknown", name, err)
		}
	}
	got, _ := field("ancestor.epic", "/f")
	if !got.Groupable || got.Sortable || got.Kind != KindID {
		t.Errorf("the ancestor field is %+v", got)
	}
	if group, err := ParseGroupBy(map[string]any{"field": "ancestor.epic", "groups_cursor": "c"}, "/g"); err != nil ||
		!group.Paged() || group.Cursor != "c" {
		t.Errorf("the grouping by ancestor is %+v, %v", group, err)
	}
}

func isFieldUnknown(err error) bool {
	return err != nil && strings.Contains(err.Error(), "query.field_unknown")
}

// An ancestor leaf and a grouping by ancestor need the levels and the readable collections; the
// leaf and the grouping are answered with the key's level and the collections, and nothing else.
func TestAnAncestorIsAnsweredWithItsLevelAndTheReadableCollections(t *testing.T) {
	epic := LevelRef{Key: "epic", Shape: work.ItemTask, Stored: "epic"}
	readable := []shared.ID{shared.MustParseID("0192f000-0000-7000-8000-000000000401")}
	leaf, _ := field("ancestor.epic", "/f")
	tree := Node{Field: leaf, Op: OpIsNull}
	needs := NeedsOf(&tree)
	if !needs.Levels || !needs.Collections {
		t.Fatalf("the ancestor leaf needs %+v", needs)
	}
	spec := Spec{Filter: &tree, GroupBy: GroupBy{Field: leaf}}
	if !spec.NeedsLevels() || !spec.NeedsCollections() {
		t.Fatalf("the spec does not ask for levels and collections")
	}
	spec = spec.AnswerLevels([]LevelRef{epic}, nil).AnswerCollections(readable)
	asked := spec.Filter.Asked
	if asked == nil || len(asked.Levels) != 1 || len(asked.Collections) != 1 || asked.Readable != nil {
		t.Errorf("the leaf is answered %+v", asked)
	}
	if ref, ok := spec.GroupBy.Ancestor(); !ok || ref != epic || len(spec.GroupBy.Readable) != 1 {
		t.Errorf("the grouping is answered %+v", spec.GroupBy)
	}
	other := Spec{GroupBy: GroupBy{Field: leaf}}.AnswerLevels([]LevelRef{{Key: "story"}}, nil)
	if _, ok := other.GroupBy.Ancestor(); ok {
		t.Errorf("a key no level has answered a level")
	}
}
