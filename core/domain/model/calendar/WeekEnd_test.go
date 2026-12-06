// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package calendar

import (
	"testing"
	"time"
)

// D-15: the week ends on its last working day, by the first calendar built - the hub's own, else
// the workspace's - else Monday to Friday.
func TestTheWeekEndsOnItsLastWorkingDay(t *testing.T) {
	office := officeHours(t) // Monday to Friday, 25 December off
	var sixDays Week
	for day := time.Monday; day <= time.Saturday; day++ {
		sixDays[day] = []Span{{From: 8 * 60, To: 12 * 60}}
	}
	workspace, err := New(Spec{Zone: "UTC", Week: sixDays})
	if err != nil {
		t.Fatal(err)
	}
	var holidays []Date
	for day := 21; day <= 25; day++ {
		holidays = append(holidays, Date{2026, time.December, day})
	}
	closed, err := New(Spec{Zone: "UTC", Week: office.Spec().Week, Holidays: holidays})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name      string
		today     Date
		weekStart time.Weekday
		calendars []BusinessCalendar
		want      Date
		ok        bool
	}{
		{"a holiday on the Friday ends it on the Thursday", Date{2026, time.December, 21}, time.Monday,
			[]BusinessCalendar{office, workspace}, Date{2026, time.December, 24}, true},
		{"a hub with a calendar of its own counts on it", Date{2026, time.November, 25}, time.Monday,
			[]BusinessCalendar{office, workspace}, Date{2026, time.November, 27}, true},
		{"a hub without one counts on the workspace's", Date{2026, time.November, 25}, time.Monday,
			[]BusinessCalendar{{}, workspace}, Date{2026, time.November, 28}, true},
		{"no calendar is Monday to Friday", Date{2026, time.November, 25}, time.Monday,
			nil, Date{2026, time.November, 27}, true},
		{"on the weekend the week ended on the Friday", Date{2026, time.November, 28}, time.Monday,
			nil, Date{2026, time.November, 27}, true},
		{"a week from Sunday holds the next Friday", Date{2026, time.November, 29}, time.Sunday,
			nil, Date{2026, time.December, 4}, true},
		{"a week without a working day has no end", Date{2026, time.December, 23}, time.Monday,
			[]BusinessCalendar{closed}, Date{}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := WeekEnd(tc.today, tc.weekStart, tc.calendars...)
			if got != tc.want || ok != tc.ok {
				t.Errorf("WeekEnd = %v, %v; want %v, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}
