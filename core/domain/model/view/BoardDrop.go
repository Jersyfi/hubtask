// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package view

import (
	"slices"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/calendar"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

// DropGrouping is what a drop on a group needs to know of the grouping and of the entry dropped
// (D-15): the grouped field and, where the field alone does not say what a drop writes, the facts
// the caller read.
type DropGrouping struct {
	// Field is the grouping's field, as GroupBy names it.
	Field string
	// Kind is the custom field's kind in the entry's collection; empty where nothing defines it.
	Kind work.CustomFieldKind
	// Held is what a MULTI_SELECT field holds on the entry, in its order.
	Held []string
	// Local says that the parent a card is dropped on lies in the entry's own collection.
	Local bool
	// TreeParent says that the entry stands under a tree parent rather than a parent in another
	// place, which is what *Without <level>* clears.
	TreeParent bool
}

// WorkingWeek is how the reader's week runs: its first day and the calendars that end it, the
// hub's own first (calendar.WeekEnd).
type WorkingWeek struct {
	Start     time.Weekday
	Calendars []calendar.BusinessCalendar
}

// DropKind names the entry's own operation a drop hands its write to.
type DropKind string

const (
	// DropNothing is a drop on the group the card came from: it only ranks.
	DropNothing     DropKind = "NOTHING"
	DropComplete    DropKind = "COMPLETE"
	DropReopen      DropKind = "REOPEN"
	DropAssign      DropKind = "ASSIGN"
	DropUnassign    DropKind = "UNASSIGN"
	DropLabels      DropKind = "LABELS"
	DropDue         DropKind = "DUE"
	DropClearDue    DropKind = "CLEAR_DUE"
	DropField       DropKind = "FIELD"
	DropMove        DropKind = "MOVE"
	DropPartOf      DropKind = "PART_OF"
	DropClearPartOf DropKind = "CLEAR_PART_OF"
	DropEntryType   DropKind = "ENTRY_TYPE"
)

// DropChange is the write a drop means. Target is the account, the parent (empty for the top of
// the collection) or the entry type; Add and Remove the labels; Due the all-day date; Key and
// Value the custom field and what it then holds (nil clears it).
type DropChange struct {
	Kind        DropKind
	Target      string
	Add, Remove string
	Due         calendar.Date
	Key         string
	Value       any
}

// DropWrite decides what a card dropped from one group onto another writes (concept §7.4,
// contract §6.1); a nil group is the one without a value. A group that takes no drop - OVERDUE,
// LATER, UNAVAILABLE, a field no drop can write - is refused board.drop_not_writable. today is the
// reader's date.
func DropWrite(grouping DropGrouping, from, to *string, week WorkingWeek, today calendar.Date) (DropChange, error) {
	target := ""
	if to != nil {
		target = *to
	}
	if target == GroupUnavailable {
		return DropChange{}, dropNotWritable(grouping.Field, GroupUnavailable)
	}
	if grouping.Field == FieldDueBucket && target == "" {
		target = DueNone
	}
	if sameGroup(from, target) && (to != nil || grouping.Field == FieldDueBucket) {
		return DropChange{Kind: DropNothing}, nil
	}
	switch grouping.Field {
	case FieldIsCompleted:
		switch target {
		case "true":
			return DropChange{Kind: DropComplete}, nil
		case "false":
			return DropChange{Kind: DropReopen}, nil
		}
	case FieldAssigneeID:
		if target == "" {
			return DropChange{Kind: DropUnassign}, nil
		}
		return DropChange{Kind: DropAssign, Target: target}, nil
	case FieldLabels:
		change := DropChange{Kind: DropLabels, Add: target}
		if from != nil {
			change.Remove = *from
		}
		return change, nil
	case FieldDueBucket:
		return dueDrop(target, week, today)
	case FieldParent:
		switch {
		case target == "" && grouping.TreeParent:
			return DropChange{Kind: DropMove}, nil
		case target == "":
			return DropChange{Kind: DropClearPartOf}, nil
		case grouping.Local:
			return DropChange{Kind: DropMove, Target: target}, nil
		}
		return DropChange{Kind: DropPartOf, Target: target}, nil
	case FieldEntryType:
		if target != "" {
			return DropChange{Kind: DropEntryType, Target: target}, nil
		}
	default:
		if key, custom := CustomField(grouping.Field); custom {
			if change, writes := fieldDrop(grouping, key, from, to); writes {
				return change, nil
			}
		}
	}
	return DropChange{}, dropNotWritable(grouping.Field, grouping.Field)
}

// sameGroup reports a drop back onto the group the card came from. A drop that does not say
// where it came from is never one.
func sameGroup(from *string, target string) bool { return from != nil && *from == target }

// dueDrop is a drop on a due bucket: TODAY is today, THIS_WEEK the week's last working day while
// it lies after today, NONE clears; a bucket that is a range of days takes no drop.
func dueDrop(bucket string, week WorkingWeek, today calendar.Date) (DropChange, error) {
	switch bucket {
	case DueToday:
		return DropChange{Kind: DropDue, Due: today}, nil
	case DueNone:
		return DropChange{Kind: DropClearDue}, nil
	case DueThisWeek:
		// Once the week's last working day is today or past, THIS_WEEK holds nothing (DueMomentsOf),
		// and a date written there would stand in another group.
		end, worked := calendar.WeekEnd(today, week.Start, week.Calendars...)
		if worked && dateAfter(end, today) {
			return DropChange{Kind: DropDue, Due: end}, nil
		}
		return DropChange{}, dropNotWritable(FieldDueBucket, DueThisWeek)
	case DueOverdue, DueLater:
		return DropChange{}, dropNotWritable(FieldDueBucket, bucket)
	}
	return DropChange{}, dropNotWritable(FieldDueBucket, FieldDueBucket)
}

// fieldDrop is a drop on a choice field's group: SELECT sets the value, MULTI_SELECT adds the
// target's option and removes the source's, as labels do.
func fieldDrop(grouping DropGrouping, key string, from, to *string) (DropChange, bool) {
	switch grouping.Kind {
	case work.CustomFieldSelect:
		change := DropChange{Kind: DropField, Key: key}
		if to != nil {
			change.Value = *to
		}
		return change, true
	case work.CustomFieldMultiSelect:
		held := make([]string, 0, len(grouping.Held)+1)
		for _, option := range grouping.Held {
			if from == nil || option != *from {
				held = append(held, option)
			}
		}
		if to != nil && !slices.Contains(held, *to) {
			held = append(held, *to)
		}
		return DropChange{Kind: DropField, Key: key, Value: held}, true
	}
	return DropChange{}, false
}

func dateAfter(day, other calendar.Date) bool {
	return time.Date(day.Year, day.Month, day.Day, 0, 0, 0, 0, time.UTC).
		After(time.Date(other.Year, other.Month, other.Day, 0, 0, 0, 0, time.UTC))
}

func dropNotWritable(field, group string) error {
	params := map[string]string{"field": field, "group": group}
	return shared.ErrValidation.WithDetail("board.drop_not_writable").WithParams(params).
		WithFields(shared.FieldError{Path: "/to", Code: "board.drop_not_writable", Params: params})
}
