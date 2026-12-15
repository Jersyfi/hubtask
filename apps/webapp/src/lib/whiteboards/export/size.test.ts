// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { CANVAS_AREA, CANVAS_SIDE, isDrawable, smallerScale } from './size.ts';

test('a picture is drawable up to the canvas Chromium holds: its side and its area, as measured', () => {
  assert.equal(CANVAS_SIDE, 65_535);
  assert.equal(CANVAS_AREA, 16_384 * 16_384);
  assert.ok(isDrawable([{ width: 16_384, height: 16_384 }], 1));
  assert.ok(!isDrawable([{ width: 16_385, height: 16_384 }], 1), 'one row more is past the area');
  assert.ok(isDrawable([{ width: 65_535, height: 100 }], 1));
  assert.ok(!isDrawable([{ width: 65_536, height: 100 }], 1), 'one pixel more is past the side');
  assert.ok(!isDrawable([{ width: 9_064, height: 9_064 }], 4), 'a board of about 9,000 units at 4×');
  assert.ok(isDrawable([{ width: 4_000.2, height: 4_096 }], 4), 'a part is measured at its size rounded up, as the picture is');
  assert.ok(!isDrawable([{ width: 100, height: 100 }, { width: 9_064, height: 9_064 }], 2), 'a PDF of pages fits only where every page fits');
});

test('the scale to name instead is the largest smaller one at which it fits; none where only a part would', () => {
  assert.equal(smallerScale([{ width: 9_064, height: 9_064 }], 4), 1);
  assert.equal(smallerScale([{ width: 6_000, height: 6_000 }], 4), 2);
  assert.equal(smallerScale([{ width: 30_000, height: 30_000 }], 4), undefined);
  assert.equal(smallerScale([{ width: 30_000, height: 30_000 }], 1), undefined);
});
