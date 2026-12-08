// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// D-15: what a drop on a group writes, one row per grouping (concept §7.4, contract §6.1).
func TestADropWritesTheGroupsField(t *testing.T) {
	office := weekdayCalendar(t, time.Friday) // Monday to Friday, 27 November 2026 off
	sixDays := weekdayCalendar(t, time.Saturday)
	wednesday := calendar.Date{Year: 2026, Month: time.November, Day: 25}
	friday := calendar.Date{Year: 2026, Month: time.November, Day: 27}
	week := WorkingWeek{Start: time.Monday}
	text := func(value string) *string { return &value }

	cases := []struct {
		name     string
		grouping DropGrouping
		from, to *string
		week     WorkingWeek
		today    calendar.Date
		want     DropChange
	}{
		{"done completes", DropGrouping{Field: FieldIsCompleted}, text("false"), text("true"), week, wednesday,
			DropChange{Kind: DropComplete}},
		{"open reopens", DropGrouping{Field: FieldIsCompleted}, text("true"), text("false"), week, wednesday,
			DropChange{Kind: DropReopen}},
		{"a person assigns", DropGrouping{Field: FieldAssigneeID}, nil, text("acc"), week, wednesday,
			DropChange{Kind: DropAssign, Target: "acc"}},
		{"no one unassigns", DropGrouping{Field: FieldAssigneeID}, text("acc"), nil, week, wednesday,
			DropChange{Kind: DropUnassign}},
		{"a label adds the target and removes the source", DropGrouping{Field: FieldLabels}, text("red"), text("blue"),
			week, wednesday, DropChange{Kind: DropLabels, Add: "blue", Remove: "red"}},
		{"a label from no label adds it", DropGrouping{Field: FieldLabels}, nil, text("blue"), week, wednesday,
			DropChange{Kind: DropLabels, Add: "blue"}},
		{"no label removes the source", DropGrouping{Field: FieldLabels}, text("red"), nil, week, wednesday,
			DropChange{Kind: DropLabels, Remove: "red"}},
		{"today sets today", DropGrouping{Field: FieldDueBucket}, text(DueNone), text(DueToday), week, wednesday,
			DropChange{Kind: DropDue, Due: wednesday}},
		{"this week sets the week's last working day", DropGrouping{Field: FieldDueBucket}, nil, text(DueThisWeek),
			week, wednesday, DropChange{Kind: DropDue, Due: friday}},
		{"this week ends before a holiday by the hub's own calendar", DropGrouping{Field: FieldDueBucket}, nil,
			text(DueThisWeek), WorkingWeek{Start: time.Monday, Calendars: []calendar.BusinessCalendar{office, sixDays}},
			wednesday, DropChange{Kind: DropDue, Due: calendar.Date{Year: 2026, Month: time.November, Day: 26}}},
		{"a hub without one counts on the workspace's", DropGrouping{Field: FieldDueBucket}, nil, text(DueThisWeek),
			WorkingWeek{Start: time.Monday, Calendars: []calendar.BusinessCalendar{{}, sixDays}}, wednesday,
			DropChange{Kind: DropDue, Due: calendar.Date{Year: 2026, Month: time.November, Day: 28}}},
		{"no date clears", DropGrouping{Field: FieldDueBucket}, text(DueToday), text(DueNone), week, wednesday,
			DropChange{Kind: DropClearDue}},
		{"no date as null clears", DropGrouping{Field: FieldDueBucket}, text(DueToday), nil, week, wednesday,
			DropChange{Kind: DropClearDue}},
		{"a choice sets the value", DropGrouping{Field: "custom_fields.phase", Kind: work.CustomFieldSelect},
			text("draft"), text("final"), week, wednesday, DropChange{Kind: DropField, Key: "phase", Value: "final"}},
		{"no choice clears the value", DropGrouping{Field: "custom_fields.phase", Kind: work.CustomFieldSelect},
			text("draft"), nil, week, wednesday, DropChange{Kind: DropField, Key: "phase"}},
		{"several choices add the target and remove the source",
			DropGrouping{Field: "custom_fields.areas", Kind: work.CustomFieldMultiSelect, Held: []string{"web", "api"}},
			text("web"), text("ops"), week, wednesday,
			DropChange{Kind: DropField, Key: "areas", Value: []string{"api", "ops"}}},
		{"several choices from none add the target",
			DropGrouping{Field: "custom_fields.areas", Kind: work.CustomFieldMultiSelect},
			nil, text("ops"), week, wednesday, DropChange{Kind: DropField, Key: "areas", Value: []string{"ops"}}},
		{"a parent in the collection moves the entry under it", DropGrouping{Field: FieldParent, Local: true},
			nil, text("epic"), week, wednesday, DropChange{Kind: DropMove, Target: "epic"}},
		{"a parent in another collection sets the parent in another place", DropGrouping{Field: FieldParent},
			nil, text("epic"), week, wednesday, DropChange{Kind: DropPartOf, Target: "epic"}},
		{"without a parent moves a tree child to the top", DropGrouping{Field: FieldParent, TreeParent: true},
			text("epic"), nil, week, wednesday, DropChange{Kind: DropMove}},
		{"without a parent clears the parent in another place", DropGrouping{Field: FieldParent},
			text("epic"), nil, week, wednesday, DropChange{Kind: DropClearPartOf}},
		{"a type sets the entry's type", DropGrouping{Field: FieldEntryType}, text("task"), text("bug"), week,
			wednesday, DropChange{Kind: DropEntryType, Target: "bug"}},
		{"its own group writes nothing", DropGrouping{Field: FieldLabels}, text("red"), text("red"), week, wednesday,
			DropChange{Kind: DropNothing}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := DropWrite(tc.grouping, tc.from, tc.to, tc.week, tc.today)
			if err != nil {
				t.Fatalf("DropWrite: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DropWrite = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// D-15: a group that takes no drop refuses board.drop_not_writable and names the field and the
// group.
func TestADropOnAGroupThatTakesNoneIsRefused(t *testing.T) {
	wednesday := calendar.Date{Year: 2026, Month: time.November, Day: 25}
	saturday := calendar.Date{Year: 2026, Month: time.November, Day: 28}
	week := WorkingWeek{Start: time.Monday}
	text := func(value string) *string { return &value }

	cases := []struct {
		name     string
		grouping DropGrouping
		to       *string
		today    calendar.Date
		group    string
	}{
		{"overdue", DropGrouping{Field: FieldDueBucket}, text(DueOverdue), wednesday, DueOverdue},
		{"later", DropGrouping{Field: FieldDueBucket}, text(DueLater), wednesday, DueLater},
		{"this week once its last working day is past", DropGrouping{Field: FieldDueBucket}, text(DueThisWeek),
			saturday, DueThisWeek},
		{"a bucket nobody knows", DropGrouping{Field: FieldDueBucket}, text("SOON"), wednesday, FieldDueBucket},
		{"a parent out of sight", DropGrouping{Field: FieldParent}, text(GroupUnavailable), wednesday, GroupUnavailable},
		{"an ancestor", DropGrouping{Field: "ancestor.epic"}, text("epic"), wednesday, "ancestor.epic"},
		{"a level", DropGrouping{Field: FieldLevel}, text("story"), wednesday, FieldLevel},
		{"a status", DropGrouping{Field: FieldStatus}, text("review"), wednesday, FieldStatus},
		{"a number field", DropGrouping{Field: "custom_fields.points", Kind: work.CustomFieldNumber}, text("3"),
			wednesday, "custom_fields.points"},
		{"a field nobody defines", DropGrouping{Field: "custom_fields.gone"}, text("x"), wednesday, "custom_fields.gone"},
		{"done as neither true nor false", DropGrouping{Field: FieldIsCompleted}, nil, wednesday, FieldIsCompleted},
		{"a type as none", DropGrouping{Field: FieldEntryType}, nil, wednesday, FieldEntryType},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DropWrite(tc.grouping, nil, tc.to, week, tc.today)
			var refused *shared.Error
			if !errors.As(err, &refused) || refused.DetailCode != "board.drop_not_writable" ||
				refused.Category != shared.CategoryValidation {
				t.Fatalf("DropWrite refused %v, want board.drop_not_writable", err)
			}
			if refused.Params["field"] != tc.grouping.Field || refused.Params["group"] != tc.group {
				t.Errorf("the refusal names %v, want field %s and group %s", refused.Params, tc.grouping.Field, tc.group)
			}
		})
	}
}

// weekdayCalendar works Monday to last, with 27 November 2026 off.
func weekdayCalendar(t *testing.T, last time.Weekday) calendar.BusinessCalendar {
	t.Helper()
	var week calendar.Week
	for day := time.Monday; day <= last; day++ {
		week[day] = []calendar.Span{{From: 8 * 60, To: 17 * 60}}
	}
	spec := calendar.Spec{Zone: "UTC", Week: week}
	if last == time.Friday {
		spec.Holidays = []calendar.Date{{Year: 2026, Month: time.November, Day: 27}}
	}
	built, err := calendar.New(spec)
	if err != nil {
		t.Fatal(err)
	}
	return built
}
