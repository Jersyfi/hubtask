// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { askDrawn, drawnAt, forgetTemplatesDrawn, whenDrawnChanges } from './templatesdrawn.ts';

const OBJECTS = [{ id: 'e1' }] as unknown as readonly Element[];

test('a template is read once, and sign-out forgets what was read and asked', async () => {
  let reads = 0;
  let changes = 0;
  const stop = whenDrawnChanges(() => (changes += 1));
  const read = () => {
    reads += 1;
    return Promise.resolve(OBJECTS);
  };
  askDrawn('t1@1', read);
  askDrawn('t1@1', read);
  await Promise.resolve();
  assert.equal(reads, 1, 'two screens asking read once');
  assert.deepEqual(drawnAt('t1@1'), OBJECTS);
  forgetTemplatesDrawn();
  assert.deepEqual(drawnAt('t1@1'), [], 'the objects read go with the session');
  assert.equal(changes, 2, 'the screens hear of the read and of the forgetting');
  askDrawn('t1@1', read);
  assert.equal(reads, 2, 'the next session reads the template anew');
  stop();
  forgetTemplatesDrawn();
});

test('a read that fails is asked again', async () => {
  let reads = 0;
  askDrawn('t2@1', () => {
    reads += 1;
    return Promise.reject(new Error('offline'));
  });
  await new Promise((settled) => setImmediate(settled));
  askDrawn('t2@1', () => {
    reads += 1;
    return Promise.resolve(OBJECTS);
  });
  assert.equal(reads, 2);
  forgetTemplatesDrawn();
});
