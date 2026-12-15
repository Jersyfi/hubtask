// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { keysIn } from '../data/searchhandle.ts';
import { findDone, routeChanged, takeFind } from './findasked.ts';
import { askFind, markedWord } from './findhit.ts';

// The tab's storage, as a browser keeps it: a page loaded anew still reads it.
const kept = new Map<string, string>();
Object.defineProperty(globalThis, 'sessionStorage', {
  configurable: true,
  value: {
    getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k),
    get length() { return kept.size; }, key: (i: number) => [...kept.keys()][i] ?? null,
  },
});

test('the word a board\'s passage marks, without its Markdown marks', () => {
  assert.equal(markedWord('Dark Mode · **«Review»**-Demo lief ohne Hänger'), 'Review');
  assert.equal(markedWord('«Retrospective» and «planning»'), 'Retrospective');
  assert.equal(markedWord('no mark'), undefined);
  assert.equal(markedWord(null), undefined);
});

test('a board\'s hit hands its word to that board until it opened on it; another hit or board takes nothing (UC-CNV-01/25)', () => {
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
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

test('another board opened first lets the words go; the board of the hit then opens without find', () => {
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
  assert.equal(takeFind('b2'), undefined, 'another board took the words');
  assert.equal(takeFind('b1'), undefined, 'the words outlived a visit to another board');
});

test('a route that does not open the board of the hit lets the words go; a later opening of that board takes nothing', () => {
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
  routeChanged({ name: 'whiteboard', params: { id: 'b1' } });
  assert.equal(takeFind('b1'), 'review', 'the route to the board of the hit lost the words');
  routeChanged({ name: 'hub', params: { id: 'h1' } });
  assert.equal(takeFind('b1'), undefined, 'the words outlived a visit elsewhere');
});

test('the words survive the page loaded anew on the board of the hit', () => {
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
  // A newer release loads the page anew: the router's first route is the board's.
  routeChanged({ name: 'whiteboard', params: { id: 'b1' } });
  assert.equal(takeFind('b1'), 'review');
  findDone();
});

test('sign-out finds the words among the search\'s keys, which it clears', () => {
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
  const keys = keysIn(sessionStorage);
  assert.equal(keys.length, 1);
  for (const key of keys) sessionStorage.removeItem(key);
  assert.equal(takeFind('b1'), undefined, 'the words outlived sign-out');
});
