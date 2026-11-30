// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package work

import (
	"context"
	"time"

	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
	"github.com/Jersyfi/hubtask/core/port/clock"
	"github.com/Jersyfi/hubtask/core/port/persistence"
)

// WeekCalendars answers the calendars a week ends by (D-15, build-state choice 130): the hub's own
// calendar under the key its SLA policy names, and the workspace's calendar of the first key; each
// zero where there is none. It runs inside a read transaction.
type WeekCalendars interface {
	Week(ctx context.Context, hub shared.ID) (own, workspace calendar.BusinessCalendar, err error)
}

// answerDue binds the reader's moments to every due_bucket leaf and a grouping by it: today and
// tomorrow from the Clock in the reader's zone, and the midnight after the week's last working
// day. Unwired, the week is Monday to Friday.
func answerDue(
	ctx context.Context, actor appshared.ActorContext, uow persistence.UnitOfWork, source clock.Clock,
	weeks WeekCalendars, spec view.Spec, hub shared.ID,
) (view.Spec, error) {
	if !spec.NeedsDue() {
		return spec, nil
	}
	var calendars []calendar.BusinessCalendar
	if weeks != nil {
		err := uow.WithinReadOnly(ctx, actor.PersistenceScope(), func(ctx context.Context) error {
			own, workspace, err := weeks.Week(ctx, hub)
			calendars = []calendar.BusinessCalendar{own, workspace}
			return err
		})
		if err != nil {
			return view.Spec{}, err
		}
	}
	location := actorLocation(actor)
	now := source.Now()
	local := now.In(location)
	end, worked := calendar.WeekEnd(calendar.Date{Year: local.Year(), Month: local.Month(), Day: local.Day()},
		view.WeekStartOf(actor.WeekStart), calendars...)
	moments := view.DueMomentsOf(now, location, end, worked)
	moments.Week.ByHub = len(calendars) > 0 && !calendars[0].IsZero()
	return spec.AnswerDue(moments), nil
}

// actorLocation is the reader's zone; one the installation cannot resolve is UTC (resolveFilter).
func actorLocation(actor appshared.ActorContext) *time.Location {
	if actor.TimeZone != "" {
		if loaded, err := time.LoadLocation(actor.TimeZone); err == nil {
			return loaded
		}
	}
	return time.UTC
}
