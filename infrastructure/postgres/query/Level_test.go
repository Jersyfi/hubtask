// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// The levels a use case answers: a system level and one of the workspace's own on the same shape.
var levelRefs = []view.LevelRef{
	{Key: "task", Shape: work.ItemTask},
	{Key: "story", Shape: work.ItemTask, Stored: "story"},
	{Key: "work_package", Shape: work.ItemWorkPackage},
}

// optionalBranch is a parameter tested for absence: a branch the statement's text keeps for every
// value, which a generic plan cannot narrow by.
var optionalBranch = regexp.MustCompile(`\$[0-9]+(::[a-z_\[\]]+)? IS NULL`)

const storedLevel = `CASE WHEN wi.level IS NULL THEN '' ELSE wi.level END`

func answered(search repository.ItemSearch) repository.ItemSearch {
	search.Spec = search.Spec.AnswerLevels(levelRefs, levelRefs[:2])
	return search
}

// data §8.1: each key is its shape and its stored key, both bound, in the CASE wi_by_level_idx is
// built on - never a COALESCE, which row-level security keeps from the index (known-traps.md). A
// key no level has is false; NEQ and NOT_IN negate the whole.
func TestALevelLeafComparesTheShapeAndTheStoredKey(t *testing.T) {
	story := `(wi.type = $2::item_type AND ` + storedLevel + ` = $3::text)`
	tests := []struct {
		name   string
		filter map[string]any
		want   string
		args   []any
	}{
		{"equal", map[string]any{"field": "level", "op": "EQ", "value": "story"},
			`AND ((` + story + `))`, []any{"TASK", "story"}},
		{"a system level", map[string]any{"field": "level", "op": "EQ", "value": "work_package"},
			`AND (((wi.type = $2::item_type AND ` + storedLevel + ` = $3::text)))`, []any{"WORK_PACKAGE", ""}},
		{"not equal", map[string]any{"field": "level", "op": "NEQ", "value": "story"},
			`AND (NOT (` + story + `))`, []any{"TASK", "story"}},
		{"one of, one unknown", map[string]any{"field": "level", "op": "IN", "value": []any{"story", "nothing"}},
			`AND ((` + story + ` OR false))`, []any{"TASK", "story"}},
		{"none of", map[string]any{"field": "level", "op": "NOT_IN", "value": []any{"nothing", "story"}},
			`AND (NOT (false OR ` + story + `))`, []any{"TASK", "story"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			statement, err := Rows(answered(searchOf(t, test.filter, view.Spec{})), Boundary{}, 51)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(statement.SQL, test.want) {
				t.Errorf("want %s in\n%s", test.want, statement.SQL)
			}
			if strings.Contains(strings.ToLower(statement.SQL), "coalesce(wi.level") {
				t.Errorf("a COALESCE keys the level:\n%s", statement.SQL)
			}
			if got := statement.Args[1 : 1+len(test.args)]; !slices.Equal(got, test.args) {
				t.Errorf("args %v", statement.Args)
			}
		})
	}
}

// A level leaf the use case did not answer is no statement.
func TestAnUnansweredLevelIsRefused(t *testing.T) {
	_, err := Rows(searchOf(t, map[string]any{"field": "level", "op": "EQ", "value": "story"}, view.Spec{}), Boundary{}, 51)
	if !errors.Is(err, shared.ErrValidation) || !strings.Contains(err.Error(), "query.key_not_here") {
		t.Fatalf("got %v", err)
	}
	grouping, _ := view.ParseGroupBy(map[string]any{"field": "level"}, "/group_by")
	if _, err := Groups(searchOf(t, nil, view.Spec{GroupBy: grouping}), 51); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("an unanswered grouping: got %v", err)
	}
}

// A collection's list lists its top entries, and a chosen level at every depth instead: two
// statement texts, not one branch a parameter switches.
func TestACollectionsListOnAChosenLevelReadsEveryDepth(t *testing.T) {
	roots := func(filter any) repository.ItemSearch {
		search := answered(searchOf(t, filter, view.Spec{}))
		search.Anchor.IncludeDescendants = false
		return search
	}
	tests := []struct {
		name   string
		filter any
		roots  bool
	}{
		{"no filter", nil, true},
		{"a chosen level", map[string]any{"field": "level", "op": "EQ", "value": "story"}, false},
		{"a level left out", map[string]any{"field": "level", "op": "NEQ", "value": "story"}, true},
		{"a level beside a title", map[string]any{"op": "AND", "nodes": []any{
			map[string]any{"field": "title", "op": "CONTAINS", "value": "x"},
			map[string]any{"field": "level", "op": "IN", "value": []any{"story", "task"}},
		}}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			statement, err := Rows(roots(test.filter), Boundary{}, 51)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Contains(statement.SQL, `wi.parent_id IS NULL`); got != test.roots {
				t.Errorf("roots %v, want %v:\n%s", got, test.roots, statement.SQL)
			}
			if optionalBranch.MatchString(statement.SQL) {
				t.Errorf("an optional branch:\n%s", statement.SQL)
			}
		})
	}

	// A board's skip reads the top entries; a chosen level numbers its rows instead.
	grouping, _ := view.ParseGroupBy(map[string]any{"field": "status"}, "/group_by")
	search := roots(map[string]any{"field": "level", "op": "EQ", "value": "story"})
	search.Spec.GroupBy = grouping
	if skipsThrough(search) {
		t.Error("a chosen level skips through the top entries' index")
	}
}

// A grouping by level reads each answered level as a column of its own and orders the groups by
// the levels' rank, bound as the list of keys; the count keys each entry by its level.
func TestAGroupingByLevelReadsEachLevelInRankOrder(t *testing.T) {
	grouping, err := view.ParseGroupBy(map[string]any{"field": "level"}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	search := answered(searchOf(t, nil, view.Spec{GroupBy: grouping}))
	groups, err := Groups(search, 51)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(groups.SQL, ` UNION ALL `); n != 1 {
		t.Errorf("%d branches for two levels:\n%s", n+1, groups.SQL)
	}
	if strings.Contains(groups.SQL, `row_number()`) {
		t.Errorf("the levels are numbered, not read per column:\n%s", groups.SQL)
	}
	outer := `(CASE WHEN level IS NULL THEN lower(type::text) ELSE level END)`
	if !strings.Contains(groups.SQL, `ORDER BY array_position(`) || !strings.Contains(groups.SQL, `::text[], `+outer+`) ASC NULLS LAST`) {
		t.Errorf("the groups are not in rank order:\n%s", groups.SQL)
	}
	if !slices.ContainsFunc(groups.Args, func(arg any) bool {
		keys, ok := arg.([]string)
		return ok && slices.Equal(keys, []string{"task", "story"})
	}) {
		t.Errorf("the rank is not bound: %v", groups.Args)
	}

	count, err := Count(search)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(count.SQL, `SELECT (CASE WHEN wi.level IS NULL THEN lower(wi.type::text) ELSE wi.level END)::text, count(*)`) {
		t.Errorf("the count is not keyed by the level:\n%s", count.SQL)
	}
}
