// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { box, type Element } from '@hubtask/whiteboard';

import { childPlace, clearAlong, siblingPlace, treeSide } from './growing.ts';

const note = (id: string, x: number, y: number): Element => ({ id, kind: 'STICKY', x, y, width: 100, height: 60 });
const size = { x: 0, y: 0, width: 100, height: 60 };

test('a first child stands 80 beyond its parent on the right, centred on it (§5.6)', () => {
  const parent = note('p', 0, 0);
  assert.equal(treeSide(parent, []), 'RIGHT');
  assert.deepEqual(childPlace(parent, [], 'RIGHT', size, [box(parent)]), { x: 180, y: 0 });
  assert.deepEqual(childPlace(parent, [], 'BOTTOM', size, [box(parent)]), { x: 0, y: 140 });
  assert.deepEqual(childPlace(parent, [], 'LEFT', size, [box(parent)]), { x: -180, y: 0 });
});

test('the next child stands under the last one, 24 apart, on the side most children stand', () => {
  const parent = note('p', 0, 0);
  const kids = [note('a', 0, 200), note('b', 0, 300)];
  assert.equal(treeSide(parent, kids), 'BOTTOM');
  const first = note('c', 180, 0);
  assert.deepEqual(childPlace(parent, [first], 'RIGHT', size, [box(parent), box(first)]), { x: 180, y: 84 });
});

test('a sibling stands after the current object across the tree', () => {
  assert.deepEqual(siblingPlace(note('c', 180, 0), 'RIGHT', size, []), { x: 180, y: 84 });
  assert.deepEqual(siblingPlace(note('c', 0, 140), 'BOTTOM', size, []), { x: 124, y: 140 });
});

test('the collision rule moves on by the box and the gap until it stands on nothing, at most 50 steps', () => {
  const blocker = { left: 150, top: -10, right: 300, bottom: 70 };
  assert.deepEqual(clearAlong({ x: 180, y: 0, width: 100, height: 60 }, 'RIGHT', [blocker]), { x: 304, y: 0 });
  const wall = { left: -1e9, top: -1e9, right: 1e9, bottom: 1e9 };
  assert.deepEqual(clearAlong({ x: 0, y: 0, width: 100, height: 60 }, 'BOTTOM', [wall]), { x: 0, y: 50 * 84 });
});
