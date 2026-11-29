// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { GRID, placed } from './placing.ts';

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
