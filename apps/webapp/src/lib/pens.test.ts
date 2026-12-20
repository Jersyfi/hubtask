// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The pens' memory on the device (UC-CNV-01/28): read back as kept, and a member the device cannot
// read falls back to its default alone.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { PEN_DEFAULTS, pensOf, snapOf } from './pens.ts';

test('the pens are read back as this device kept them (UC-CNV-01/28)', () => {
  const kept = { PEN: { color: 'blue', width: 'THICK', style: 'DASHED' }, HIGHLIGHTER: { color: 'green', width: 'THIN' } };
  assert.deepEqual(pensOf(JSON.stringify(kept)), kept);
});

test('nothing kept, or what is not a value, gives the defaults: the pen ink, medium, solid; the marker amber, medium', () => {
  assert.deepEqual(pensOf(null), { PEN: { color: 'ink', width: 'MEDIUM', style: 'SOLID' }, HIGHLIGHTER: { color: 'amber', width: 'MEDIUM' } });
  assert.deepEqual(pensOf('{'), PEN_DEFAULTS);
  assert.deepEqual(pensOf('[1]'), PEN_DEFAULTS);
});

test('a member the device cannot read falls back alone, and the marker keeps no style', () => {
  const kept = { PEN: { color: 'purple', width: 'THICK', style: 7 }, HIGHLIGHTER: { color: 'teal', width: 'HUGE', style: 'DOTTED' } };
  assert.deepEqual(pensOf(JSON.stringify(kept)), { PEN: { color: 'ink', width: 'THICK', style: 'SOLID' }, HIGHLIGHTER: { color: 'teal', width: 'MEDIUM' } });
  assert.deepEqual(pensOf(JSON.stringify({ PEN: 'blue' })), PEN_DEFAULTS);
});

test('UC-CNV-01 check 33: snap to the grid is read back as this device kept it, and off by default', () => {
  assert.equal(snapOf('true'), true);
  assert.equal(snapOf('false'), false);
  assert.equal(snapOf(null), false);
  assert.equal(snapOf('yes'), false);
});
