// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The nightly's reporter decides off GitHub what it files and closes (ci-cd.md §9): a job that
// failed or that GitHub stopped is filed, a passed one closes its thread, a skipped one does
// nothing, and only a run on main files or closes at all.

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { decide } from './nightly-report.mjs';

const main = 'refs/heads/main';

test('every combination of outcomes on main', () => {
  const cases = [
    [{ deep: 'cancelled', fuzz: 'success', pitr: 'success' }, { deep: 'file-cancelled', fuzz: 'close', pitr: 'close' }],
    [{ deep: 'cancelled', fuzz: 'cancelled' }, { deep: 'file-cancelled', fuzz: 'file-cancelled' }],
    [{ deep: 'failure', fuzz: 'skipped', pitr: 'success' }, { deep: 'file-failed', fuzz: 'none', pitr: 'close' }],
    [{ deep: 'success' }, { deep: 'close' }],
  ];
  for (const [needs, expected] of cases) {
    assert.deepEqual(decide(needs, main), expected, JSON.stringify(needs));
  }
});

test('a run on a branch files and closes nothing', () => {
  assert.deepEqual(decide({ deep: 'cancelled', fuzz: 'failure', pitr: 'success' }, 'refs/heads/concept/x'),
    { deep: 'none', fuzz: 'none', pitr: 'none' });
});

test('an outcome it cannot read, or no job at all, stops the reporter', () => {
  assert.throws(() => decide({ deep: 'neutral' }, main), /cannot read an outcome for 'deep'/u);
  assert.throws(() => decide({}, main), /no jobs at all/u);
});
