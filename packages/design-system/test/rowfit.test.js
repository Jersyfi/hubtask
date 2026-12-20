// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A floating toolbar's overflow: which of its items stand in the room and which fold under ⋯.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { fitting } from '../src/rowfit.ts';

test('every item stands where the row fits, the trigger then not needed', () => {
  assert.equal(fitting([40, 40, 40], 128, 4, 32), 3);
  assert.equal(fitting([], 10, 4, 32), 0);
});

test('where the row does not fit, items stand in order until the next would pass the trigger', () => {
  // 32 for ⋯, then 4 + 40 each: two fit in 120, the third would need 164.
  assert.equal(fitting([40, 40, 40], 120, 4, 32), 2);
  // A wide first item folds everything after it too: the order is kept.
  assert.equal(fitting([200, 10, 10], 120, 4, 32), 0);
});
