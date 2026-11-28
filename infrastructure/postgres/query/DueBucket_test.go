// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

var dueMoments = view.DueMoments{
	Today:    time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC),
	Tomorrow: time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC),
	WeekEnd:  time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC),
}

func dueAnswered(search repository.ItemSearch) repository.ItemSearch {
	search.Spec = search.Spec.AnswerDue(dueMoments)
	return search
}

// data §8.3, choice 130: each bucket is a due_at range with its moments bound, never a COALESCE
// or a CASE in a condition, and completion plays no part.
func TestADueBucketLeafIsADueRange(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
		args  []any
	}{
		{"overdue", "OVERDUE", `AND (((wi.due_at < $2::timestamptz)))`, []any{dueMoments.Today}},
		{"today", "TODAY", `AND (((wi.due_at >= $2::timestamptz AND wi.due_at < $3::timestamptz)))`,
			[]any{dueMoments.Today, dueMoments.Tomorrow}},
		{"this week or none", []any{"THIS_WEEK", "NONE"},
			`AND (((wi.due_at >= $2::timestamptz AND wi.due_at < $3::timestamptz) OR (wi.due_at IS NULL)))`,
			[]any{dueMoments.Tomorrow, dueMoments.WeekEnd}},
		{"later", "LATER", `AND (((wi.due_at >= $2::timestamptz)))`, []any{dueMoments.WeekEnd}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			op := "EQ"
			if _, many := test.value.([]any); many {
				op = "IN"
			}
			filter := map[string]any{"field": "due_bucket", "op": op, "value": test.value}
			statement, err := Rows(dueAnswered(searchOf(t, filter, view.Spec{})), Boundary{}, 51)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(statement.SQL, test.want) {
				t.Errorf("want %s in\n%s", test.want, statement.SQL)
			}
			lower := strings.ToLower(statement.SQL[strings.Index(statement.SQL, ` WHERE wi.collection_id`):])
			if strings.Contains(lower, "coalesce") || strings.Contains(lower, "case when") || strings.Contains(lower, "is_completed") {
				t.Errorf("the bucket is no plain range:\n%s", statement.SQL)
			}
			if got := statement.Args[1 : 1+len(test.args)]; !slices.Equal(got, test.args) {
				t.Errorf("args %v", statement.Args)
			}
		})
	}

	_, err := Rows(searchOf(t, map[string]any{"field": "due_bucket", "op": "EQ", "value": "TODAY"}, view.Spec{}), Boundary{}, 51)
	if !errors.Is(err, shared.ErrValidation) || !strings.Contains(err.Error(), "query.key_not_here") {
		t.Fatalf("an unanswered leaf: got %v", err)
	}
}

// Grouped by due bucket, the five buckets are five ordered pages, each a due_at range, in the
// enum's order; the count is keyed by the bucket.
func TestAGroupingByDueBucketReadsEachBucketAsARange(t *testing.T) {
	grouping, err := view.ParseGroupBy(map[string]any{"field": "due_bucket"}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Groups(searchOf(t, nil, view.Spec{GroupBy: grouping}), 51); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("an unanswered grouping: got %v", err)
	}
	search := dueAnswered(searchOf(t, nil, view.Spec{GroupBy: grouping}))
	groups, err := Groups(search, 51)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(groups.SQL, ` UNION ALL `); n != 4 {
		t.Errorf("%d branches for five buckets:\n%s", n+1, groups.SQL)
	}
	for _, branch := range []string{
		`AND wi.due_at < $`, `AND wi.due_at >= $`, `AND wi.due_at IS NULL ORDER BY`,
	} {
		if !strings.Contains(groups.SQL, branch) {
			t.Errorf("want %s in\n%s", branch, groups.SQL)
		}
	}
	if strings.Contains(strings.ToLower(groups.SQL[strings.Index(groups.SQL, `ANY (ARRAY(`):]), "coalesce") || strings.Contains(groups.SQL, `row_number()`) {
		t.Errorf("the buckets are not ranges read per column:\n%s", groups.SQL)
	}
	if !strings.Contains(groups.SQL, `) g ORDER BY CASE WHEN due_at IS NULL THEN 4 WHEN due_at < $`) {
		t.Errorf("the groups are not in the buckets' order:\n%s", groups.SQL)
	}

	count, err := Count(search)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(count.SQL, `SELECT CASE WHEN wi.due_at IS NULL THEN 'NONE' WHEN wi.due_at < $`) ||
		!strings.HasSuffix(count.SQL, ` GROUP BY 1`) {
		t.Errorf("the count is not keyed by the bucket:\n%s", count.SQL)
	}
}
