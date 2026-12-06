// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { trailDrawing } from './trail.ts';

const WIDE = 6;
const NARROW = 2;

test('UC-CNV-05 check 7: the trail runs solid from the oldest position to the newest, thin where old and wide where new, and ends in a point', () => {
  const drawn = trailDrawing([0, 0, 10, 0, 20, 0, 30, 0], 2, WIDE, NARROW, false);
  assert.equal(drawn.count, 4);
  assert.deepEqual(drawn.segments.map((s) => [s.x1, s.x2]), [[0, 10], [10, 20], [20, 30]]);
  assert.deepEqual(drawn.segments.map((s) => s.width), [1, 2, 3], 'the widths do not run from 2 to 6 screen px at zoom 2');
  assert.ok(drawn.segments.every((s) => !('opacity' in s)), 'a segment fades with age');
  assert.deepEqual(drawn.point, { x: 30, y: 0, r: 3 });
});

test('UC-CNV-05 check 7: two positions draw one segment at the newest width; one draws the point alone; none draws nothing', () => {
  assert.deepEqual(trailDrawing([0, 0, 5, 5], 1, WIDE, NARROW, false).segments.map((s) => s.width), [WIDE]);
  const one = trailDrawing([7, 8], 1, WIDE, NARROW, false);
  assert.deepEqual([one.segments, one.point], [[], { x: 7, y: 8, r: WIDE }]);
  assert.deepEqual(trailDrawing([], 1, WIDE, NARROW, false), { count: 0, segments: [] });
});

test('UC-CNV-05 check 7: under reduced motion the trail is the newest point alone', () => {
  const still = trailDrawing([0, 0, 10, 0, 20, 0], 1, WIDE, NARROW, true);
  assert.deepEqual(still, { count: 3, segments: [], point: { x: 20, y: 0, r: WIDE } });
});
