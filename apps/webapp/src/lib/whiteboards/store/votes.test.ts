// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { RESULTS_SHOWN, topResults } from './votes.ts';

const note = (id: string): Element => ({ id, kind: 'STICKY', x: 0, y: 0, width: 10, height: 10 });

test('the pane lists the first ten counts with their objects, and leaves out what is gone', () => {
  const counts = new Map(Array.from({ length: 12 }, (_, i) => [`n${i}`, 12 - i] as const));
  const byId = new Map([...counts.keys()].filter((id) => id !== 'n1').map((id) => [id, note(id)]));
  const rows = topResults(counts, byId);
  assert.equal(RESULTS_SHOWN, 10);
  assert.deepEqual(rows.map((row) => [row.id, row.count]), [['n0', 12], ...Array.from({ length: 8 }, (_, i) => [`n${i + 2}`, 10 - i])]);
  assert.equal(rows[0]?.element.id, 'n0');
});
