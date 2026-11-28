// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package query

import (
	"time"

	repository "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/view"
)

// dueBucket writes whether the entry's due date falls in one of the leaf's buckets: each a due_at
// range over the moments the use case answered (data.md §8.3), so wi_due_idx serves it.
func (b *builder) dueBucket(node view.Node) {
	if node.Asked == nil || node.Asked.Due.IsZero() {
		b.fail(errNotAnswered(node.Field))
		return
	}
	b.write(`(`)
	for index, value := range node.Values {
		if index > 0 {
			b.write(` OR `)
		}
		b.dueRange(node.Asked.Due, value.Text)
	}
	b.write(`)`)
}

// dueRange writes one bucket's range.
func (b *builder) dueRange(moments view.DueMoments, bucket string) {
	from, to, none := moments.Range(bucket)
	if none {
		b.write(`(wi.due_at IS NULL)`)
		return
	}
	b.write(`(`)
	if !from.IsZero() {
		b.write(`wi.due_at >= `)
		b.moment(from)
	}
	if !from.IsZero() && !to.IsZero() {
		b.write(` AND `)
	}
	if !to.IsZero() {
		b.write(`wi.due_at < `)
		b.moment(to)
	}
	b.write(`)`)
}

func (b *builder) moment(at time.Time) {
	b.param(at.UTC())
	b.write(`::timestamptz`)
}

// dueColumns chooses each bucket's first rows one bucket at a time, as columns does for a field
// whose type names its values: each an ordered page over its due_at range.
func (b *builder) dueColumns(search repository.ItemSearch, probe int) {
	moments := search.Spec.GroupBy.Due
	if moments.IsZero() {
		b.fail(errNotAnswered(search.Spec.GroupBy.Field))
		return
	}
	for index, bucket := range view.DueBuckets() {
		if index > 0 {
			b.write(` UNION ALL `)
		}
		b.write(`(SELECT wi.id FROM work_item wi WHERE `)
		b.predicates(search)
		b.write(` AND `)
		from, to, none := moments.Range(bucket)
		switch {
		case none:
			b.write(`wi.due_at IS NULL`)
		case from.IsZero():
			b.write(`wi.due_at < `)
			b.moment(to)
		case to.IsZero():
			b.write(`wi.due_at >= `)
			b.moment(from)
		default:
			b.write(`wi.due_at >= `)
			b.moment(from)
			b.write(` AND wi.due_at < `)
			b.moment(to)
		}
		b.write(` ORDER BY `)
		b.ordering(search.Spec.Sort, itemPrefix)
		b.write(`, wi.id LIMIT `)
		b.param(int64(probe))
		b.write(`)`)
	}
}

// dueOrder writes the bucket's position in view.DueBuckets for the outer select, which orders the
// groups by it - an ORDER BY, not a condition, so the CASE costs no index.
func (b *builder) dueOrder(moments view.DueMoments) {
	b.write(`CASE WHEN due_at IS NULL THEN 4 WHEN due_at < `)
	b.moment(moments.Today)
	b.write(` THEN 0 WHEN due_at < `)
	b.moment(moments.Tomorrow)
	b.write(` THEN 1 WHEN due_at < `)
	b.moment(moments.WeekEnd)
	b.write(` THEN 2 ELSE 3 END`)
}

// dueKey writes the bucket as its key, for the count grouped by it.
func (b *builder) dueKey(moments view.DueMoments) {
	b.write(`CASE WHEN wi.due_at IS NULL THEN 'NONE' WHEN wi.due_at < `)
	b.moment(moments.Today)
	b.write(` THEN 'OVERDUE' WHEN wi.due_at < `)
	b.moment(moments.Tomorrow)
	b.write(` THEN 'TODAY' WHEN wi.due_at < `)
	b.moment(moments.WeekEnd)
	b.write(` THEN 'THIS_WEEK' ELSE 'LATER' END`)
}
