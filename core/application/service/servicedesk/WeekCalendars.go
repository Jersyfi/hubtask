// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"context"
	"errors"

	deskrepo "github.com/Jersyfi/hubtask/core/application/repository/servicedesk"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// WeekCalendars answers the calendars `due_bucket`'s week ends by (D-15, build-state choice 130):
// the hub's own calendar under the key of the first enabled requester policy that measures the
// hub, and the workspace's calendar of the first key. Nothing names a hub's working week or the
// workspace's working hours, so the SLA's calendar stands for both.
type WeekCalendars struct {
	Policies     deskrepo.Policies
	Calendars    deskrepo.Calendars
	HubCalendars deskrepo.HubCalendars
}

// Week answers both, each zero where there is none.
func (w WeekCalendars) Week(ctx context.Context, hub shared.ID) (own, workspace calendar.BusinessCalendar, err error) {
	if !hub.IsZero() {
		policies, err := w.Policies.List(ctx)
		if err != nil {
			return own, workspace, err
		}
		for _, policy := range policies {
			if !policy.Enabled || !policy.AssigneeGroup.IsZero() || policy.CalendarKey == "" ||
				(!policy.HubID.IsZero() && policy.HubID != hub) {
				continue
			}
			found, err := w.HubCalendars.Find(ctx, hub, policy.CalendarKey)
			if err == nil {
				own = found.Calendar
			} else if !errors.Is(err, shared.ErrNotFound) {
				return own, workspace, err
			}
			break
		}
	}
	calendars, err := w.Calendars.List(ctx)
	if err != nil {
		return own, workspace, err
	}
	if len(calendars) > 0 {
		workspace = calendars[0].Calendar
	}
	return own, workspace, nil
}
