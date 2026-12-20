// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { alignBoxes, distribute, equalGaps, tidyGrid, type Box, type Item } from '../src/index.ts';

const at = (left: number, top: number, w = 100, h = 80): Box => ({ left, top, right: left + w, bottom: top + h });
const items = (...boxes: Box[]): Item[] => boxes.map((box, i) => ({ id: `o${i}`, box }));
const plain = (moves: Map<string, { x: number; y: number }>) => Object.fromEntries([...moves].map(([id, p]) => [id, [p.x, p.y]]));

test('aligns several to each of the six edges and centres of their common box (§5.7)', () => {
  const three = items(at(0, 0), at(200, 40, 50), at(400, 100, 100, 20));
  assert.deepEqual(plain(alignBoxes(three, 'left')), { o1: [-200, 0], o2: [-400, 0] });
  assert.deepEqual(plain(alignBoxes(three, 'right')), { o0: [400, 0], o1: [250, 0] });
  assert.deepEqual(plain(alignBoxes(three, 'center')), { o0: [200, 0], o1: [25, 0], o2: [-200, 0] });
  assert.deepEqual(plain(alignBoxes(three, 'top')), { o1: [0, -40], o2: [0, -100] });
  assert.deepEqual(plain(alignBoxes(three, 'bottom')), { o0: [0, 40] });
  assert.deepEqual(plain(alignBoxes(three, 'middle')), { o0: [0, 20], o1: [0, -20], o2: [0, -50] });
  assert.equal(alignBoxes(items(at(0, 0)), 'left').size, 0, 'one object aligned to itself moved');
});

test('distributes across and down: the first and the last stay, the gaps are equal', () => {
  const across = items(at(0, 0), at(130, 10), at(150, 0, 40), at(600, 0));
  // Span 700, sizes 340: three gaps of 120.
  assert.deepEqual(plain(distribute(across, 'x')), { o1: [90, 0], o2: [290, 0] });
  assert.deepEqual(plain(distribute(items(at(0, 0), at(0, 50), at(0, 300)), 'y')), { o1: [0, 100] });
  assert.equal(distribute(items(at(0, 0), at(300, 0)), 'x').size, 0, 'two objects have nothing between them to share');
});

test('tidies in a grid of ceil(√n) columns, in the order given, from the common corner', () => {
  const five = items(at(500, 500), at(0, 0, 60, 40), at(40, 900), at(10, 10), at(700, 20));
  const moves = tidyGrid(five, 24);
  // Cells 124 × 104, three columns: the third lands at (248, 0), the fourth below the first.
  assert.deepEqual(plain(moves).o2, [248 - 40, -900]);
  assert.deepEqual(plain(moves).o3, [-10, 94]);
  assert.deepEqual(plain(moves).o0, [-500, -500]);
});

test('equal gaps: a box moved beside two snaps to the gap they stand at, and its two gaps either side snap equal', () => {
  const left = at(0, 0);
  const middle = at(124, 0);
  // Standing gap 24; the moving box at 251 has a gap of 27 to the middle one: it snaps 3 to the start.
  const beside = equalGaps(at(251, 10), [left, middle], 6);
  assert.equal(beside.dx, -3);
  assert.equal(beside.dy, 0);
  assert.deepEqual(beside.gaps.map((g) => [g.axis, g.from, g.to]), [['x', 100, 124], ['x', 224, 248]]);
  // Between two with 30 and 26 on either side: it moves 2 to the end, 28 each.
  const between = equalGaps(at(130, 0), [at(0, 0), at(256, 0)], 6);
  assert.equal(between.dx, -2);
  assert.deepEqual(between.gaps.map((g) => g.to - g.from), [28, 28]);
  // Out of the band or out of the tolerance, nothing snaps.
  assert.deepEqual(equalGaps(at(251, 200), [left, middle], 6), { dx: 0, dy: 0, gaps: [] });
  assert.equal(equalGaps(at(260, 0), [left, middle], 6).dx, 0);
});
