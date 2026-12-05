// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// due_bucket is an enum of five buckets, EQ and IN, groupable and not sortable (contract §5).
func TestTheDueBucketIsAFieldOfTheCatalogue(t *testing.T) {
	field, ok := FieldByName(FieldDueBucket)
	if !ok {
		t.Fatal("due_bucket is not in the catalogue")
	}
	if field.Kind != KindEnum || field.Sortable || !field.Groupable || field.Nullable {
		t.Fatalf("got %+v", field)
	}
	if !slices.Equal(field.Values, []string{"OVERDUE", "TODAY", "THIS_WEEK", "LATER", "NONE"}) {
		t.Fatalf("values %v", field.Values)
	}
	if !slices.Equal(field.Operators, []Operator{OpEq, OpIn}) {
		t.Fatalf("operators %v", field.Operators)
	}
	if _, err := ParseFilter(map[string]any{"field": "due_bucket", "op": "EQ", "value": "SOON"}, "/filter"); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("an unknown bucket: got %v", err)
	}
	if _, err := ParseSort([]any{map[string]any{"field": "due_bucket"}}, "/sort"); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("a sort by due_bucket: got %v", err)
	}
}

// The moments are the reader's midnights: today, tomorrow and the day after the week's last
// working day, never before tomorrow; each bucket is a due_at range, completion plays no part.
func TestTheDueMomentsCutTheBuckets(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 25, 23, 30, 0, 0, time.UTC) // Thursday 00:30 in Berlin
	moments := DueMomentsOf(now, berlin, calendar.Date{Year: 2026, Month: time.November, Day: 27}, true)
	want := DueMoments{
		Today:    time.Date(2026, 11, 26, 0, 0, 0, 0, berlin),
		Tomorrow: time.Date(2026, 11, 27, 0, 0, 0, 0, berlin),
		WeekEnd:  time.Date(2026, 11, 28, 0, 0, 0, 0, berlin),
	}
	if !moments.Today.Equal(want.Today) || !moments.Tomorrow.Equal(want.Tomorrow) || !moments.WeekEnd.Equal(want.WeekEnd) {
		t.Fatalf("got %+v, want %+v", moments, want)
	}
	at := func(day, hour int) *time.Time {
		moment := time.Date(2026, 11, day, hour, 0, 0, 0, berlin)
		return &moment
	}
	for _, c := range []struct {
		due  *time.Time
		want string
	}{
		{nil, DueNone}, {at(25, 23), DueOverdue}, {at(26, 0), DueToday}, {at(26, 23), DueToday},
		{at(27, 9), DueThisWeek}, {at(28, 0), DueLater},
	} {
		if got := moments.Bucket(c.due); got != c.want {
			t.Errorf("%v: got %s, want %s", c.due, got, c.want)
		}
	}

	// On the week's last working day and after it, this week holds nothing.
	ended := DueMomentsOf(now, berlin, calendar.Date{Year: 2026, Month: time.November, Day: 20}, true)
	if !ended.WeekEnd.Equal(ended.Tomorrow) {
		t.Errorf("an ended week: got %+v", ended)
	}
	if none := DueMomentsOf(now, berlin, calendar.Date{}, false); !none.WeekEnd.Equal(none.Tomorrow) {
		t.Errorf("a week without a working day: got %+v", none)
	}
}

// A due_bucket leaf and a grouping by it ask for the moments, and are answered with them.
func TestTheDueBucketAsksForTheMoments(t *testing.T) {
	filter, err := ParseFilter(map[string]any{"field": "due_bucket", "op": "IN", "value": []any{"TODAY", "NONE"}}, "/filter")
	if err != nil {
		t.Fatal(err)
	}
	group, err := ParseGroupBy(map[string]any{"field": "due_bucket"}, "/group_by")
	if err != nil {
		t.Fatal(err)
	}
	if (Spec{}).NeedsDue() || !(Spec{Filter: filter}).NeedsDue() || !(Spec{GroupBy: group}).NeedsDue() {
		t.Fatal("NeedsDue misreads the query")
	}
	moments := DueMoments{Today: time.Unix(10, 0), Tomorrow: time.Unix(20, 0), WeekEnd: time.Unix(30, 0)}
	answered := Spec{Filter: filter, GroupBy: group}.AnswerDue(moments)
	if answered.Filter.Asked == nil || answered.Filter.Asked.Due != moments || answered.GroupBy.Due != moments {
		t.Fatalf("got %+v and %+v", answered.Filter.Asked, answered.GroupBy.Due)
	}
	if answered.GroupBy.Paged() || answered.GroupBy.Keyed() || !answered.GroupBy.CountsGroups() {
		t.Fatalf("a grouping by due bucket is one bucket per entry: %+v", answered.GroupBy)
	}
}
