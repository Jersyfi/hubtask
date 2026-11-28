// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package calendar

import "time"

// WeekEnd answers the last working day of the week that holds today, the week starting on
// weekStart: by the first of the calendars that was built - the hub's own, then the workspace's -
// else Monday to Friday (D-15, build-state choice 130). The day may lie before today, on a
// weekend; a week without a working day has none.
func WeekEnd(today Date, weekStart time.Weekday, calendars ...BusinessCalendar) (Date, bool) {
	works := func(day time.Time) bool { return day.Weekday() != time.Saturday && day.Weekday() != time.Sunday }
	for _, cal := range calendars {
		if !cal.IsZero() {
			works = func(day time.Time) bool { return cal.WorksOn(day.Year(), day.Month(), day.Day()) }
			break
		}
	}
	day := time.Date(today.Year, today.Month, today.Day, 12, 0, 0, 0, time.UTC)
	first := day.AddDate(0, 0, -((int(day.Weekday()) - int(weekStart) + 7) % 7))
	for offset := 6; offset >= 0; offset-- {
		if candidate := first.AddDate(0, 0, offset); works(candidate) {
			return Date{Year: candidate.Year(), Month: candidate.Month(), Day: candidate.Day()}, true
		}
	}
	return Date{}, false
}
