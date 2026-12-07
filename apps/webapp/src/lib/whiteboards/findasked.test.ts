// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { askFind, findDone, markedWord, takeFind } from './findasked.ts';

// The tab's storage, as a browser keeps it: a page loaded anew still reads it.
const kept = new Map<string, string>();
Object.defineProperty(globalThis, 'sessionStorage', {
  configurable: true,
  value: { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) },
});

test('the word a board\'s passage marks, without its Markdown marks', () => {
  assert.equal(markedWord('Dark Mode · **«Review»**-Demo lief ohne Hänger'), 'Review');
  assert.equal(markedWord('«Retrospective» and «planning»'), 'Retrospective');
  assert.equal(markedWord('no mark'), undefined);
  assert.equal(markedWord(null), undefined);
});

test('a board\'s hit hands its word to that board until it opened on it; another hit or board takes nothing (UC-CNV-01/25)', () => {
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
  assert.equal(takeFind('b2'), undefined, 'another board took the words');
  assert.equal(takeFind('b1'), 'review');
  assert.equal(takeFind('b1'), 'review', 'a screen made twice while it opens lost the words');
  assert.equal([...kept.values()].some((v) => v.includes('review')), true, 'the words are not in the tab\'s storage, which a load anew keeps');
  findDone();
  assert.equal(takeFind('b1'), undefined, 'the words outlived the opening');
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: null });
  assert.equal(takeFind('b1'), undefined, 'a hit by its title alone asks nothing');
  askFind({ kind: 'PAGE', id: 'b1', snippet: 'the «review»' });
  assert.equal(takeFind('b1'), undefined, 'a page\'s hit asks a board nothing');
});
