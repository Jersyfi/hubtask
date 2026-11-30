// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/clock"
)

// weekCalendars answers the calendars a week ends by, and records the hub it was asked for.
type weekCalendars struct {
	own, workspace calendar.BusinessCalendar
	asked          []shared.ID
}

func (w *weekCalendars) Week(_ context.Context, hub shared.ID) (calendar.BusinessCalendar, calendar.BusinessCalendar, error) {
	w.asked = append(w.asked, hub)
	return w.own, w.workspace, nil
}

// due_bucket's moments come from the Clock in the reader's zone, and the week ends on the last
// working day of the hub's own calendar - here Thursday, Friday 27 November being a holiday;
// unwired, Monday to Friday (choice 130).
func TestADueBucketIsAnsweredWithTheReadersMoments(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	var week calendar.Week
	for day := time.Monday; day <= time.Friday; day++ {
		week[day] = []calendar.Span{{From: 9 * 60, To: 17 * 60}}
	}
	own, err := calendar.New(calendar.Spec{Zone: "Europe/Berlin", Week: week,
		Holidays: []calendar.Date{{Year: 2026, Month: time.November, Day: 27}}})
	if err != nil {
		t.Fatal(err)
	}
	input := usecase.Input{
		"scope_container_id": readCollectionID.String(),
		"filter":             map[string]any{"field": "due_bucket", "op": "IN", "value": []any{"TODAY", "THIS_WEEK"}},
		"group_by":           map[string]any{"field": "due_bucket"},
	}
	actor := actorFixture()
	actor.TimeZone = "Europe/Berlin"
	// Tuesday 24 November, 00:30 in Berlin and still Monday in UTC.
	at := time.Date(2026, 11, 23, 23, 30, 0, 0, time.UTC)
	today := time.Date(2026, 11, 24, 0, 0, 0, 0, berlin)

	for _, c := range []struct {
		name    string
		weeks   *weekCalendars
		weekEnd time.Time
	}{
		{"the hub's calendar", &weekCalendars{own: own}, time.Date(2026, 11, 27, 0, 0, 0, 0, berlin)},
		{"unwired", nil, time.Date(2026, 11, 28, 0, 0, 0, 0, berlin)},
	} {
		t.Run(c.name, func(t *testing.T) {
			store, containerStore, uow := queryFixture()
			handler := queryHandler(store, containerStore, uow, &authorizer{})
			handler.Clock = clock.Fixed(at)
			if c.weeks != nil {
				handler.Weeks = c.weeks
			}
			if _, err := handler.invoke(t.Context(), actor, input); err != nil {
				t.Fatal(err)
			}
			spec := store.searched[len(store.searched)-1].Spec
			due := spec.GroupBy.Due
			if !due.Today.Equal(today) || !due.Tomorrow.Equal(today.AddDate(0, 0, 1)) || !due.WeekEnd.Equal(c.weekEnd) {
				t.Errorf("the grouping's moments %+v", due)
			}
			if spec.Filter.Asked == nil || spec.Filter.Asked.Due != due {
				t.Errorf("the leaf's moments %+v", spec.Filter.Asked)
			}
			if c.weeks != nil && len(c.weeks.asked) != 1 {
				t.Errorf("the calendars were asked %v", c.weeks.asked)
			}
		})
	}
}

// A query grouped by due_bucket answers the day This week ends on and whose calendar decided it:
// the hub's own where it keeps one, else the workspace's - its calendar or, without one, Monday to
// Friday (UC-WRK-50 check 3, scene #s10c 4).
func TestAGroupingByDueSaysWhichCalendarEndsTheWeek(t *testing.T) {
	var week calendar.Week
	for day := time.Monday; day <= time.Friday; day++ {
		week[day] = []calendar.Span{{From: 9 * 60, To: 17 * 60}}
	}
	own, err := calendar.New(calendar.Spec{Zone: "UTC", Week: week,
		Holidays: []calendar.Date{{Year: 2026, Month: time.November, Day: 27}}})
	if err != nil {
		t.Fatal(err)
	}
	actor := actorFixture()
	actor.TimeZone = "UTC"
	// Tuesday 24 November 2026.
	at := time.Date(2026, 11, 24, 10, 0, 0, 0, time.UTC)
	grouped := usecase.Input{"scope_container_id": readCollectionID.String(), "group_by": map[string]any{"field": "due_bucket"}}

	for _, c := range []struct {
		name  string
		weeks *weekCalendars
		input usecase.Input
		want  any
	}{
		{"the hub's own calendar", &weekCalendars{own: own}, grouped, usecase.Output{"ends_on": "2026-11-26", "by": "HUB"}},
		{"the workspace's calendar", &weekCalendars{workspace: own}, grouped, usecase.Output{"ends_on": "2026-11-26", "by": "WORKSPACE"}},
		{"no calendar at all", &weekCalendars{}, grouped, usecase.Output{"ends_on": "2026-11-27", "by": "WORKSPACE"}},
		{"not grouped by due", &weekCalendars{own: own}, usecase.Input{"scope_container_id": readCollectionID.String()}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			store, containerStore, uow := queryFixture()
			handler := queryHandler(store, containerStore, uow, &authorizer{})
			handler.Clock = clock.Fixed(at)
			handler.Weeks = c.weeks
			out, err := handler.invoke(t.Context(), actor, c.input)
			if err != nil {
				t.Fatal(err)
			}
			got, present := out["week"]
			if c.want == nil {
				if present {
					t.Errorf("an answer not grouped by due says a week: %v", got)
				}
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("the week %#v, want %#v", got, c.want)
			}
		})
	}
}
