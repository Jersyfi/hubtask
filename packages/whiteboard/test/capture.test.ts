// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { captureEnd, captureMove, captureStart, straightTo } from '../src/index.ts';

test('a drawn point is the mean of the last three raw points, and the last raw point ends the line', () => {
  let line = captureStart({ x: 0, y: 0 });
  assert.deepEqual(line.points, [{ x: 0, y: 0 }]);
  line = captureMove(line, { x: 6, y: 0 });
  assert.deepEqual(line.points.at(-1), { x: 3, y: 0 }, 'two raw points: their mean');
  line = captureMove(line, { x: 9, y: 3 });
  assert.deepEqual(line.points.at(-1), { x: 5, y: 1 });
  line = captureMove(line, { x: 12, y: 6 });
  assert.deepEqual(line.points.at(-1), { x: 9, y: 3 }, 'the first raw point no longer counts');
  assert.deepEqual(captureEnd(line).at(-1), { x: 12, y: 6 }, 'the line does not end where the pointer did');
  assert.equal(captureEnd(line).length, 5);
  assert.deepEqual(captureEnd(captureStart({ x: 4, y: 4 })), [{ x: 4, y: 4 }], 'a press without a move ends where it began, once');
});

test('Shift draws from the stroke\'s first point at an angle rounded to 15°, keeping its length (UC-CNV-01/30)', () => {
  const start = { x: 10, y: 20 };
  const length = 100;
  const at = (degrees: number) => ({ x: start.x + length * Math.cos((degrees * Math.PI) / 180), y: start.y + length * Math.sin((degrees * Math.PI) / 180) });
  const angle = (p: { x: number; y: number }) => Math.round((Math.atan2(p.y - start.y, p.x - start.x) * 180) / Math.PI * 1000) / 1000;
  const thirty = straightTo(start, at(29));
  assert.equal(angle(thirty), 30, '29° is not rounded to 30°');
  assert.equal(Math.round(Math.hypot(thirty.x - start.x, thirty.y - start.y) * 1000) / 1000, length, 'the length is not kept');
  assert.equal(angle(straightTo(start, at(7))), 0, '7° is not rounded to 0°');
  assert.equal(angle(straightTo(start, at(-52))), -45);
  assert.deepEqual(straightTo(start, start), start);
});
