// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { fewAtATime } from './natural.ts';

test('sizes are read a few at a time, the answers in the files\' order', async () => {
  let open = 0;
  let most = 0;
  const answers = await fewAtATime([5, 1, 4, 2, 3, 0, 6], 3, async (n) => {
    open += 1;
    most = Math.max(most, open);
    await new Promise((done) => setTimeout(done, n));
    open -= 1;
    return n * 10;
  });
  assert.deepEqual(answers, [50, 10, 40, 20, 30, 0, 60]);
  assert.equal(most, 3);
  assert.deepEqual(await fewAtATime([], 3, async (n: number) => n), []);
});
