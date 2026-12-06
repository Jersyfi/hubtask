// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"errors"
	"slices"
	"testing"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// level is a catalogue field of a string, compared by EQ, NEQ, IN and NOT_IN, groupable and not
// sortable (contract §5): a level's order is its rank, which is data.
func TestTheLevelIsAFieldOfTheCatalogue(t *testing.T) {
	field, ok := FieldByName(FieldLevel)
	if !ok {
		t.Fatal("level is not in the catalogue")
	}
	if field.Kind != KindString || field.Sortable || !field.Groupable || field.Nullable {
		t.Fatalf("got %+v", field)
	}
	if !slices.Equal(field.Operators, []Operator{OpEq, OpNeq, OpIn, OpNotIn}) {
		t.Fatalf("operators %v", field.Operators)
	}
	for _, op := range []string{"IS_NULL", "CONTAINS", "LT"} {
		_, err := ParseFilter(map[string]any{"field": "level", "op": op, "value": "story"}, "/filter")
		if !errors.Is(err, shared.ErrValidation) {
			t.Fatalf("%s: got %v", op, err)
		}
	}
	if _, err := ParseSort([]any{map[string]any{"field": "level"}}, "/sort"); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("a sort by level: got %v", err)
	}
	group, err := ParseGroupBy(map[string]any{"field": "level"}, "/group_by")
	if err != nil || group.Field.Name != FieldLevel {
		t.Fatalf("a grouping by level: got %+v, %v", group, err)
	}
}

// `level:` is the query key of the field, and its values are the keys as typed.
func TestTheLevelKeyReadsIntoALevelLeaf(t *testing.T) {
	cases := []struct {
		line string
		op   Operator
		keys []string
	}{
		{"level: story", OpEq, []string{"story"}},
		{"level: epic, story", OpIn, []string{"epic", "story"}},
		{"-level: task", OpNeq, []string{"task"}},
	}
	for _, c := range cases {
		t.Run(c.line, func(t *testing.T) {
			query, err := ParseQuery(c.line, "/q")
			if err != nil {
				t.Fatal(err)
			}
			raw, err := query.EntryFilter("/q")
			if err != nil {
				t.Fatal(err)
			}
			node := parsed(t, raw)
			if !node.IsLeaf() || node.Field.Name != FieldLevel || node.Op != c.op {
				t.Fatalf("got %+v", node)
			}
			var keys []string
			for _, value := range node.Values {
				keys = append(keys, value.Text)
			}
			if !slices.Equal(keys, c.keys) {
				t.Fatalf("keys %v", keys)
			}
		})
	}
	if !slices.ContainsFunc(QueryKeys(), func(k QueryKey) bool { return k.Key == "level" && k.Field == FieldLevel }) {
		t.Fatal("the catalogue of keys has no level:")
	}
}

// A level leaf needs the workspace's levels and takes them as its answer; a system level is
// referred to by its shape and no stored key, a workspace's own by its key.
func TestALevelLeafIsAnsweredWithTheLevels(t *testing.T) {
	story := work.LevelDefinition{Key: "story", Shape: work.ItemTask}
	task := work.SystemLevels()[0]
	refs := []LevelRef{LevelRefOf(task), LevelRefOf(story)}
	if refs[0] != (LevelRef{Key: "task", Shape: work.ItemTask}) || refs[1] != (LevelRef{Key: "story", Shape: work.ItemTask, Stored: "story"}) {
		t.Fatalf("refs %+v", refs)
	}

	tree := parsed(t, map[string]any{"op": "AND", "nodes": []any{
		map[string]any{"field": "level", "op": "IN", "value": []any{"story", "nothing"}},
		map[string]any{"field": "title", "op": "CONTAINS", "value": "x"},
	}})
	if needs := NeedsOf(&tree); !needs.Levels || needs.Time || needs.Critical || !needs.Any() {
		t.Fatalf("needs %+v", needs)
	}
	spec := Spec{Filter: &tree}.AnswerLevels(refs, refs[:1])
	leaf := spec.Filter.Nodes[0]
	if leaf.Asked == nil || len(leaf.Asked.Levels) != 2 {
		t.Fatalf("the level leaf is unanswered: %+v", leaf)
	}
	if ref, ok := leaf.Asked.Level("story"); !ok || ref.Stored != "story" {
		t.Fatalf("story: %+v %v", ref, ok)
	}
	if _, ok := leaf.Asked.Level("nothing"); ok {
		t.Fatal("a key no level has answers a level")
	}
	if spec.Filter.Nodes[1].Asked != nil {
		t.Fatal("a title leaf is answered")
	}
	if len(spec.GroupBy.Levels) != 0 {
		t.Fatal("an ungrouped query takes the grouping's levels")
	}

	field, _ := FieldByName(FieldLevel)
	grouped := Spec{GroupBy: GroupBy{Field: field}}
	if !grouped.NeedsLevels() {
		t.Fatal("a grouping by level needs no levels")
	}
	if got := grouped.AnswerLevels(refs, refs[:1]).GroupBy.Levels; !slices.Equal(got, refs[:1]) {
		t.Fatalf("the grouping's levels %+v", got)
	}
	if (Spec{}).NeedsLevels() {
		t.Fatal("an empty query needs the levels")
	}
}

// A collection's list reads a chosen level at every depth: only a level leaf that keeps named
// levels, alone or under AND, chooses one.
func TestAFilterChoosesALevelOnlyByKeepingIt(t *testing.T) {
	leaf := func(op string) map[string]any {
		return map[string]any{"field": "level", "op": op, "value": "story"}
	}
	in := map[string]any{"field": "level", "op": "IN", "value": []any{"epic", "story"}}
	title := map[string]any{"field": "title", "op": "CONTAINS", "value": "x"}
	cases := []struct {
		name   string
		raw    any
		chosen bool
	}{
		{"EQ", leaf("EQ"), true},
		{"IN", in, true},
		{"NEQ", leaf("NEQ"), false},
		{"under AND", map[string]any{"op": "AND", "nodes": []any{title, leaf("EQ")}}, true},
		{"under OR", map[string]any{"op": "OR", "nodes": []any{title, leaf("EQ")}}, false},
		{"under NOT", map[string]any{"op": "NOT", "nodes": []any{leaf("EQ")}}, false},
		{"no level", title, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			node := parsed(t, c.raw)
			if got := ChoosesLevel(&node); got != c.chosen {
				t.Fatalf("got %v", got)
			}
		})
	}
	if ChoosesLevel(nil) {
		t.Fatal("no filter chooses a level")
	}
}
