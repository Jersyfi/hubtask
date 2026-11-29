// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { DOCK, afterUse, neighbourOf, phoneDock, toolOfKey } from './dock.ts';

test('is grouped move · create · draw · conversation with the concept shortcuts', () => {
  assert.deepEqual(DOCK.map((g) => g.group), ['move', 'create', 'draw', 'conversation']);
  assert.equal(DOCK.flatMap((g) => g.tools.map((each) => each.key)).join(''), 'VHNRTLFPMEC');
});

test('chooses a tool by its key, never with a modifier', () => {
  assert.equal(toolOfKey('n', false), 'STICKY');
  assert.equal(toolOfKey('H', false), 'HAND');
  assert.equal(toolOfKey('c', true), undefined);
  assert.equal(toolOfKey('x', false), undefined);
  assert.equal(toolOfKey('Enter', false), undefined);
});

test('springs back to select after one use unless held', () => {
  assert.equal(afterUse('STICKY', false), 'select');
  assert.equal(afterUse('STICKY', true), 'STICKY');
  assert.equal(afterUse('COMMENT', false), 'select');
  assert.equal(afterUse('STROKE', false), 'STROKE');
  assert.equal(afterUse('HAND', false), 'HAND');
});

test('puts the neighbour beside the note, its centre a gap away', () => {
  assert.deepEqual(neighbourOf({ x: 0, y: 0, width: 160, height: 120 }), { x: 260, y: 60 });
  assert.deepEqual(neighbourOf({ x: 0, y: 0, width: 160, height: 120 }, 'below'), { x: 80, y: 200 });
  assert.deepEqual(neighbourOf({ x: 0, y: 0, width: 160, height: 120 }, 'left'), { x: -100, y: 60 });
  assert.deepEqual(neighbourOf({ x: 0, y: 0, width: 160, height: 120 }, 'above'), { x: 80, y: -80 });
});

test('a phone\'s dock holds select, note, text and comment for a writer, select and the hand for a reader (§11.5, §11.6)', () => {
  assert.deepEqual(phoneDock(true), ['select', 'STICKY', 'TEXT', 'COMMENT']);
  assert.deepEqual(phoneDock(false), ['select', 'HAND']);
});
