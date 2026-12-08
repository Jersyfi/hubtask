// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { partDays, spanOfParts } from './partbars.ts';

const dayOf = (instant: string) => instant.slice(0, 10);

// Scene #s8: the parts' bars under their initiative, and the span of one without dates.
test('a part is a span from its start to its due, a point with a due alone, nothing without dates', () => {
  assert.deepEqual(partDays({ start_at: '2027-01-04T08:00:00Z', due_at: '2027-02-26T17:00:00Z' }, dayOf), { start: '2027-01-04', due: '2027-02-26' });
  assert.deepEqual(partDays({ due_at: '2027-03-01T00:00:00Z', due_date_only: true }, dayOf), { due: '2027-03-01' });
  assert.deepEqual(partDays({ start_at: '2027-01-04T08:00:00Z' }, dayOf), {}, 'a start alone draws no bar');
  assert.deepEqual(partDays({}, dayOf), {});
});

test('an entry without dates spans its parts from the earliest day to the latest; parts without dates span nothing', () => {
  const parts = [
    { start_at: '2027-02-01T08:00:00Z', due_at: '2027-04-30T17:00:00Z' },
    { due_at: '2027-06-15T00:00:00Z' },
    { start_at: '2027-01-10T08:00:00Z', due_at: '2027-03-01T17:00:00Z' },
    {},
  ];
  assert.deepEqual(spanOfParts(parts, dayOf), { start: '2027-01-10', due: '2027-06-15' });
  assert.equal(spanOfParts([{}, { start_at: '2027-01-10T08:00:00Z' }], dayOf), undefined);
  assert.equal(spanOfParts([], dayOf), undefined);
});
