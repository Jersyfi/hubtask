// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
)

// The buckets of due_bucket, in the order a grouping answers them (contract §5).
const (
	DueOverdue  = "OVERDUE"
	DueToday    = "TODAY"
	DueThisWeek = "THIS_WEEK"
	DueLater    = "LATER"
	DueNone     = "NONE"
)

// DueBuckets are the values of due_bucket, in their order.
func DueBuckets() []string {
	return []string{DueOverdue, DueToday, DueThisWeek, DueLater, DueNone}
}

// DueMoments are the reader's midnights the buckets are cut at (data.md §8.3): each bucket is a
// due_at range, and completion plays no part (build-state choice 130).
type DueMoments struct {
	Today    time.Time
	Tomorrow time.Time
	// WeekEnd is the midnight after the week's last working day, never before Tomorrow.
	WeekEnd time.Time
	// Week is the day WeekEnd was cut by and whose calendar decided it, for the answer to say.
	Week DueWeek
}

// DueWeek is the week's last working day and whether the hub's own calendar decided it rather
// than the workspace's; without Worked the week has no working day.
type DueWeek struct {
	Last   calendar.Date
	Worked bool
	ByHub  bool
}

// DueMomentsOf answers the moments of now in the reader's zone; weekEnd is the week's last working
// day (calendar.WeekEnd), and a week without one - or one already over - holds no THIS_WEEK.
func DueMomentsOf(now time.Time, location *time.Location, weekEnd calendar.Date, worked bool) DueMoments {
	local := now.In(location)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	moments := DueMoments{Today: today, Tomorrow: today.AddDate(0, 0, 1), Week: DueWeek{Last: weekEnd, Worked: worked}}
	moments.WeekEnd = moments.Tomorrow
	if worked {
		end := time.Date(weekEnd.Year, weekEnd.Month, weekEnd.Day, 0, 0, 0, 0, location).AddDate(0, 0, 1)
		if end.After(moments.Tomorrow) {
			moments.WeekEnd = end
		}
	}
	return moments
}

// IsZero reports whether nothing answered the moments.
func (m DueMoments) IsZero() bool { return m.Today.IsZero() }

// Bucket answers the bucket a due moment falls in; nil is NONE.
func (m DueMoments) Bucket(due *time.Time) string {
	switch {
	case due == nil:
		return DueNone
	case due.Before(m.Today):
		return DueOverdue
	case due.Before(m.Tomorrow):
		return DueToday
	case due.Before(m.WeekEnd):
		return DueThisWeek
	}
	return DueLater
}

// Range answers a bucket's due_at range: from (inclusive) and to (exclusive), each zero where the
// range is open on that side; none reports NONE, which is no date.
func (m DueMoments) Range(bucket string) (from, to time.Time, none bool) {
	switch bucket {
	case DueOverdue:
		return time.Time{}, m.Today, false
	case DueToday:
		return m.Today, m.Tomorrow, false
	case DueThisWeek:
		return m.Tomorrow, m.WeekEnd, false
	case DueLater:
		return m.WeekEnd, time.Time{}, false
	}
	return time.Time{}, time.Time{}, true
}

// NeedsDue reports whether the query names due_bucket, as a leaf or as its grouping.
func (s Spec) NeedsDue() bool {
	return s.GroupBy.Field.Name == FieldDueBucket || NeedsOf(s.Filter).Due
}

// AnswerDue fills every due_bucket leaf and a grouping by it with the moments, keeping what a
// leaf was answered before.
func (s Spec) AnswerDue(moments DueMoments) Spec {
	if NeedsOf(s.Filter).Due {
		answered := s.Filter.answerDue(moments)
		s.Filter = &answered
	}
	if s.GroupBy.Field.Name == FieldDueBucket {
		s.GroupBy.Due = moments
	}
	return s
}

func (n Node) answerDue(moments DueMoments) Node {
	if !n.IsLeaf() {
		answered := Node{Op: n.Op, Nodes: make([]Node, 0, len(n.Nodes))}
		for _, child := range n.Nodes {
			answered.Nodes = append(answered.Nodes, child.answerDue(moments))
		}
		return answered
	}
	if n.Field.Name == FieldDueBucket {
		answer := Asked{}
		if n.Asked != nil {
			answer = *n.Asked
		}
		answer.Due = moments
		n.Asked = &answer
	}
	return n
}
