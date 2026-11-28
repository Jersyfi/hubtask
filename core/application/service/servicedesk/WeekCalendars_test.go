// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	domain "github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// Choice 130: the week ends by the hub's own calendar under the key the first enabled requester
// policy measuring the hub names, and the workspace's calendar of the first key beside it.
func TestTheWeekCountsOnTheHubsCalendarUnderItsPolicysKey(t *testing.T) {
	hub, other := shared.MustParseID("0192f000-0000-7000-8000-00000000c001"),
		shared.MustParseID("0192f000-0000-7000-8000-00000000c002")
	built := func(key string, hubID shared.ID, days ...time.Weekday) domain.Calendar {
		var week calendar.Week
		for _, day := range days {
			week[day] = []calendar.Span{{From: 9 * 60, To: 17 * 60}}
		}
		cal, err := calendar.New(calendar.Spec{Zone: "UTC", Week: week})
		if err != nil {
			t.Fatal(err)
		}
		return domain.Calendar{Key: key, HubID: hubID, Calendar: cal}
	}
	workspace := built("office", "", time.Monday)
	own := built("support", hub, time.Tuesday)
	policies := policyStore{rows: []domain.SLAPolicy{
		{Key: "off", CalendarKey: "office", Enabled: false},
		{Key: "ola", CalendarKey: "office", Enabled: true, AssigneeGroup: other},
		{Key: "elsewhere", CalendarKey: "office", Enabled: true, HubID: other},
		{Key: "desk", CalendarKey: "support", Enabled: true, HubID: hub},
	}}
	weeks := WeekCalendars{
		Policies: policies, Calendars: calendarStore{office: workspace},
		HubCalendars: &hubCalendarStore{rows: []domain.Calendar{own}},
	}

	gotOwn, gotWorkspace, err := weeks.Week(t.Context(), hub)
	if err != nil {
		t.Fatal(err)
	}
	if !gotOwn.WorksOn(2026, time.November, 24) || gotOwn.WorksOn(2026, time.November, 23) {
		t.Errorf("the hub's own calendar is not the one under the policy's key")
	}
	if !gotWorkspace.WorksOn(2026, time.November, 23) {
		t.Errorf("the workspace's calendar of the first key is missing")
	}

	// A hub keeping no calendar of its own, and no hub at all, count on the workspace's.
	for _, at := range []shared.ID{other, ""} {
		gotOwn, gotWorkspace, err = weeks.Week(t.Context(), at)
		if err != nil {
			t.Fatal(err)
		}
		if !gotOwn.IsZero() || gotWorkspace.IsZero() {
			t.Errorf("hub %q: own %v, workspace %v", at, gotOwn.IsZero(), gotWorkspace.IsZero())
		}
	}

	// A workspace without calendars answers none.
	bare := WeekCalendars{Policies: policyStore{}, Calendars: calendarStore{}, HubCalendars: &hubCalendarStore{}}
	if gotOwn, gotWorkspace, err = bare.Week(t.Context(), hub); err != nil || !gotOwn.IsZero() || !gotWorkspace.IsZero() {
		t.Errorf("a bare workspace: %v, %v, %v", gotOwn.IsZero(), gotWorkspace.IsZero(), err)
	}
}
