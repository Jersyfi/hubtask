// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { GridIndex, type Box } from '../src/index.ts';

function seeded(seed: number): () => number {
  let s = seed;
  return () => {
    s = (s * 1103515245 + 12345) % 2147483648;
    return s / 2147483648;
  };
}

const meets = (b: Box, area: Box) => b.left <= area.right && b.right >= area.left && b.top <= area.bottom && b.bottom >= area.top;

/** 5,000 boxes across the performance walk's board, 22,000 × 11,000 units. */
function scattered(random: () => number): Map<string, Box> {
  const boxes = new Map<string, Box>();
  for (let i = 0; i < 5000; i++) {
    const left = random() * 22_000;
    const top = random() * 11_000;
    boxes.set(`e${i}`, { left, top, right: left + 40 + random() * 300, bottom: top + 40 + random() * 300 });
  }
  return boxes;
}

test('finds what a point and a box hit: the same as a linear scan over 5,000 boxes', () => {
  const random = seeded(11);
  const boxes = scattered(random);
  const grid = new GridIndex();
  for (const [id, b] of boxes) grid.put(id, b);
  for (let q = 0; q < 200; q++) {
    const left = random() * 22_000;
    const top = random() * 11_000;
    const area = { left, top, right: left + random() * 3000, bottom: top + random() * 2000 };
    const linear = [...boxes].filter(([, b]) => meets(b, area)).map(([id]) => id).sort();
    assert.deepEqual([...grid.within(area)].sort(), linear);
    const point = { x: left, y: top };
    const near = [...boxes].filter(([, b]) => meets(b, { left: point.x - 8, top: point.y - 8, right: point.x + 8, bottom: point.y + 8 })).map(([id]) => id).sort();
    assert.deepEqual([...grid.at(point, 8)].sort(), near);
  }
  // A view larger than every cell in use still answers the same.
  const whole = { left: -50_000, top: -50_000, right: 50_000, bottom: 50_000 };
  assert.equal(grid.within(whole).length, boxes.size);
});

test('a moved box is found at its new place only, a deleted one nowhere', () => {
  const grid = new GridIndex();
  grid.put('a', { left: 0, top: 0, right: 100, bottom: 100 });
  grid.put('a', { left: 5000, top: 5000, right: 5100, bottom: 5100 });
  assert.deepEqual(grid.at({ x: 50, y: 50 }, 1), []);
  assert.deepEqual(grid.at({ x: 5050, y: 5050 }, 1), ['a']);
  grid.delete('a');
  assert.deepEqual(grid.at({ x: 5050, y: 5050 }, 1), []);
});

test('a large frame stands in a list of its own that every query answers', () => {
  const grid = new GridIndex();
  grid.put('frame', { left: 0, top: 0, right: 20_000, bottom: 20_000 });
  grid.put('note', { left: 10, top: 10, right: 20, bottom: 20 });
  assert.deepEqual([...grid.at({ x: 15_000, y: 15_000 }, 1)], ['frame']);
  assert.deepEqual([...grid.at({ x: 15, y: 15 }, 1)].sort(), ['frame', 'note']);
  grid.delete('frame');
  assert.deepEqual([...grid.at({ x: 15_000, y: 15_000 }, 1)], []);
});

test('a press finds its candidates in under 4 ms on a board of 5,000 (best of three)', () => {
  const random = seeded(3);
  const grid = new GridIndex();
  for (const [id, b] of scattered(random)) grid.put(id, b);
  let best = Number.POSITIVE_INFINITY;
  for (let round = 0; round < 3; round++) {
    const start = performance.now();
    grid.at({ x: random() * 22_000, y: random() * 11_000 }, 22);
    best = Math.min(best, performance.now() - start);
  }
  assert.ok(best < 4, `a press took ${best} ms`);
});
