// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { coverWords, coveredOut } from './cover.ts';

test('UC-CNV-05 check 6: a covered object\'s words leave as blocks, the others as they are', () => {
  assert.equal(coverWords('Flaky **tests**\nnow'), '█████ █████████\n███');
  const out = coveredOut([{ id: 'a', text: 'mine' }, { id: 'b', text: 'yours' }, { id: 'c' }], new Set(['b', 'c']));
  assert.deepEqual(out, [{ id: 'a', text: 'mine' }, { id: 'b', text: '█████' }, { id: 'c' }]);
});
