// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { GRID, PLACE_GAP, clearOf, landingPoint, placed } from './placing.ts';

const HOW = { shape: 'ELLIPSE' as const, isGridOn: false, frameName: 'Frame 1' };

test('a placed object stands centred at the press, at its kind\'s size, on the grid\'s step while the grid is on', () => {
  const note = placed('STICKY', { x: 100, y: 100 }, HOW, {}, 'n');
  assert.deepEqual(note, { id: 'n', kind: 'STICKY', x: 20, y: 20, width: 160, height: 160, color_token: 'amber', text: '' });
  const shape = placed('SHAPE', { x: 0, y: 0 }, HOW, { color_token: 'teal' }, 's');
  assert.equal(shape.shape, 'ELLIPSE');
  assert.equal(shape.color_token, 'teal');
  assert.equal(placed('FRAME', { x: 0, y: 0 }, HOW, {}, 'f').text, 'Frame 1');
  const snapped = placed('TEXT', { x: 13, y: 7 }, { ...HOW, isGridOn: true }, {}, 't');
  assert.ok(snapped.x % GRID === 0 && snapped.y % GRID === 0);
});

test('a thing put without a press lands at the last point in view, else at the view\'s centre (§8.1)', () => {
  const view = { x: 100, y: 50, zoom: 2, width: 800, height: 600 };
  assert.deepEqual(landingPoint(view, { x: 300, y: 200 }), { x: 300, y: 200 });
  assert.deepEqual(landingPoint(view, undefined), { x: 300, y: 200 });
  // 100 + 800 / 2 is the view's far edge: a point beyond it is out of view.
  assert.deepEqual(landingPoint(view, { x: 501, y: 60 }), { x: 300, y: 200 });
  assert.deepEqual(landingPoint(view, { x: 120, y: 40 }), { x: 300, y: 200 });
});

test('a placed box steps aside by its width and the gap until it stands on nothing (§5.6)', () => {
  const placing = { left: 0, top: 0, right: 100, bottom: 100 };
  assert.equal(clearOf(placing, []), 0);
  assert.equal(clearOf(placing, [{ left: 200, top: 0, right: 300, bottom: 100 }]), 0);
  const step = 100 + PLACE_GAP;
  assert.equal(clearOf(placing, [{ left: 50, top: 50, right: 110, bottom: 150 }]), step);
  // Two in a row: the second step clears both.
  assert.equal(clearOf(placing, [{ left: 0, top: 0, right: 100, bottom: 100 }, { left: step, top: 0, right: step + 100, bottom: 100 }]), 2 * step);
  // A wall it never clears: fifty steps, then it stays.
  assert.equal(clearOf(placing, [{ left: -10, top: 0, right: 1e9, bottom: 100 }]), 50 * step);
});
