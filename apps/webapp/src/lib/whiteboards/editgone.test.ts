// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { isOwed, putBackOf, wordsLeft } from './editgone.ts';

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

test('D-28: words that differ only as stored, not as read, are not offered back', () => {
  // `a\*` is stored escaped and reads as `a*`, as the object stores it.
  assert.equal(wordsLeft({ kept: { ...note, text: 'a*' }, draft: 'a\\*', isThere: false, newId: () => 'n2' }), undefined);
});

test('D-28: Put back adds the object under a fresh id while it is gone; once it is back, it writes the words into it, and nothing where it reads them already', () => {
  const offer = { kept: note, text: 'Before and after' };
  assert.deepEqual(putBackOf(offer, undefined, () => 'n2'), { add: { ...note, id: 'n2', text: 'Before and after' } });
  assert.deepEqual(putBackOf(offer, { ...note, text: 'Before' }, () => 'n2'), { write: { id: 'n1', text: 'Before and after' } });
  assert.equal(putBackOf(offer, { ...note, text: 'Before and after' }, () => 'n2'), undefined);
  assert.equal(putBackOf({ kept: note, text: 'a\\*' }, { ...note, text: 'a*' }, () => 'n2'), undefined, 'words read alike are written again');
});

test('D-28: the offer stands while the object is gone or back with other words, and goes once it is back with the words typed', () => {
  const offer = { kept: note, text: 'Before and after' };
  assert.equal(isOwed(offer, undefined), true);
  assert.equal(isOwed(offer, { ...note, text: 'Before' }), true);
  assert.equal(isOwed(offer, { ...note, text: 'Before and after' }), false);
});
