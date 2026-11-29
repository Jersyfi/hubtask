// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The marks of a level (design-system.md §4, wave 3: LevelChip), checked without a browser.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { LADDER_MAX, canAddRung, cardProgressOf, isBoardShape, labelTokenOr, parentLink, progressOf, shapeMark } from '../src/levels.ts';

test('each of the three shapes has its own mark', () => {
  // The scenes' marks: a task's shape a filled square, a work package's half filled, an
  // activity's a ring - so a level's place in the ladder reads without its name.
  assert.equal(shapeMark('TASK'), 'whole');
  assert.equal(shapeMark('WORK_PACKAGE'), 'half');
  assert.equal(shapeMark('ACTIVITY'), 'ring');
});

test('a shape this client does not know is drawn as a whole one rather than not at all', () => {
  assert.equal(shapeMark('PHASE'), 'whole');
});

test('a colour outside the ten falls back to slate', () => {
  assert.equal(labelTokenOr('violet'), 'violet');
  assert.equal(labelTokenOr('crimson'), 'slate');
  assert.equal(labelTokenOr(undefined), 'slate');
});

test('a parent the reader may not read never becomes a link, whatever the caller hands in', () => {
  // UC-WRK-48: *Not available* carries neither a link nor an id.
  assert.equal(parentLink('parent', '/items/p-1'), '/items/p-1');
  assert.equal(parentLink('not-available', '/items/p-1'), undefined);
  assert.equal(parentLink('none', '/items/p-1'), undefined);
});

test('progress is a whole percentage of the children done', () => {
  assert.deepEqual(progressOf(5, 8), { percent: 63, isDone: false });
  assert.deepEqual(progressOf(2, 3), { percent: 67, isDone: false });
  assert.deepEqual(progressOf(3, 3), { percent: 100, isDone: true });
});

test('a parent without children is at nothing, and not done', () => {
  // 0 of 0 is an empty bar: nothing to finish is not the same as finished.
  assert.deepEqual(progressOf(0, 0), { percent: 0, isDone: false });
});

test('a card draws its children’s count only where it has children', () => {
  // Scene #s5: a card without children shows no "0 of 0" and no bar, where a group's head does.
  assert.equal(cardProgressOf(0, 0), undefined);
  assert.equal(cardProgressOf(undefined, 3), undefined);
  assert.deepEqual(cardProgressOf(0, 2), { percent: 0, isDone: false });
  assert.deepEqual(cardProgressOf(4, 4), { percent: 100, isDone: true });
});

test('a ladder takes a rung up to eight and refuses a ninth', () => {
  // A breakdown has one to eight levels (L-1; scene #s4's refusal).
  assert.equal(LADDER_MAX, 8);
  assert.equal(canAddRung(0), true);
  assert.equal(canAddRung(7), true);
  assert.equal(canAddRung(8), false);
  assert.equal(canAddRung(9), false);
});

test('only a level of the work shape may be the level in the columns', () => {
  // Scene #s4: a Part or a Step level says "Work levels only" where the board's choice stands.
  assert.equal(isBoardShape('TASK'), true);
  assert.equal(isBoardShape('WORK_PACKAGE'), false);
  assert.equal(isBoardShape('ACTIVITY'), false);
});
