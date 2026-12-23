// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import { test } from 'node:test';

import type { ChangeRecord } from '@hubtask/sync-engine';

import { REVIEW_COUNT_MS, ReviewCount } from './reviewcount.ts';

const record = (entity: string): ChangeRecord => ({ op: 'UPSERT', entity, entity_id: 'x-1', container_id: 'h-1' });

test('a page saved over and over reads the hub list once per interval, the last save included', (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  let reads = 0;
  const count = new ReviewCount(() => (reads += 1));

  // Three intervals of a save every second and a half, the editor's own pace.
  const saves = (3 * REVIEW_COUNT_MS) / 1500;
  for (let i = 0; i < saves; i += 1) {
    count.note(record('page'));
    t.mock.timers.tick(1500);
  }
  t.mock.timers.tick(REVIEW_COUNT_MS);
  assert.ok(reads >= 1 && reads <= 4, `${saves} saves over three intervals read the hub list ${reads} times`);

  // Nothing more without a record, and a later one is read within the interval.
  const settled = reads;
  t.mock.timers.tick(10 * REVIEW_COUNT_MS);
  assert.equal(reads, settled);
  count.note(record('page'));
  t.mock.timers.tick(REVIEW_COUNT_MS);
  assert.equal(reads, settled + 1);
});

test('no other record starts a read, and a stopped count reads nothing', (t) => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  let reads = 0;
  const count = new ReviewCount(() => (reads += 1));
  for (const entity of ['whiteboard', 'item', 'comment', 'container', 'membership', 'setting']) count.note(record(entity));
  t.mock.timers.tick(REVIEW_COUNT_MS);
  assert.equal(reads, 0);

  count.note(record('page'));
  count.stop();
  t.mock.timers.tick(REVIEW_COUNT_MS);
  assert.equal(reads, 0);
});
