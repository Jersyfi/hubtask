// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { wordsLeft } from './editgone.ts';

const note: Element = { id: 'n1', kind: 'STICKY', x: 10, y: 20, width: 180, height: 150, text: 'Before', color_token: 'green' };

test('D-28: an object being written in that is gone offers its words back: the object as it was, with the field\'s words, under a fresh id', () => {
  const offered = wordsLeft({ kept: note, draft: 'Before and after', isThere: false, newId: () => 'n2' });
  assert.deepEqual(offered, { ...note, id: 'n2', text: 'Before and after' });
});

test('D-28: nothing is offered while the object is there, or where the field holds the words it stores', () => {
  assert.equal(wordsLeft({ kept: note, draft: 'Before and after', isThere: true, newId: () => 'n2' }), undefined);
  assert.equal(wordsLeft({ kept: note, draft: 'Before', isThere: false, newId: () => 'n2' }), undefined, 'unchanged words are offered back');
  assert.equal(wordsLeft({ kept: undefined, draft: 'Words', isThere: false, newId: () => 'n2' }), undefined);
});
