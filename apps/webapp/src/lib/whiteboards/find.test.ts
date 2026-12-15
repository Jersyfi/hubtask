// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Element } from '@hubtask/whiteboard';

import { findOnBoard, fold, nextHit } from './find.ts';

const at = (id: string, kind: Element['kind'], x: number, y: number, more: Partial<Element> = {}): Element => ({ id, kind, x, y, width: 100, height: 100, ...more });
const NONE: ReadonlySet<string> = new Set();

test('finds notes, a frame\'s name, a connector\'s label, a caption and table cells, in reading order (UC-CNV-01/23)', () => {
  const elements = [
    at('table', 'TABLE', 0, 600, { rows: 3, cols: 2, cells: [['Was', 'Wer'], ['UI-Tests', 'Sven'], ['Review eine Stunde früher', 'Jana']] }),
    at('late', 'STICKY', 300, 0, { text: 'Review-Termin' }),
    at('early', 'STICKY', 0, 0, { text: '**Review**-Demo lief' }),
    at('frame', 'FRAME', 0, 300, { text: 'Review' }),
    at('arrow', 'CONNECTOR', 600, 300, { text: 'review later' }),
    at('photo', 'IMAGE', 0, 900, { text: 'Review board, photographed' }),
    at('other', 'STICKY', 0, 1200, { text: 'Pairing' }),
  ];
  assert.deepEqual(findOnBoard(elements, 'review', NONE), [
    { id: 'early' }, { id: 'late' }, { id: 'frame' }, { id: 'arrow' },
    { id: 'table', cell: { row: 2, col: 0 } }, { id: 'photo' },
  ]);
});

test('every word typed is held by the one object, in any order; nothing typed finds nothing', () => {
  const elements = [at('a', 'STICKY', 0, 0, { text: 'Review eine Stunde früher' }), at('b', 'STICKY', 200, 0, { text: 'Review' })];
  assert.deepEqual(findOnBoard(elements, 'früher review', NONE), [{ id: 'a' }]);
  assert.deepEqual(findOnBoard(elements, '   ', NONE), []);
});

test('case and accents are folded, as localeCompare at base sensitivity compares', () => {
  assert.equal(fold('Über STRASSE'), fold('uber Straße'));
  const elements = [at('a', 'STICKY', 0, 0, { text: 'Übergabe an Café' })];
  assert.deepEqual(findOnBoard(elements, 'cafe UBER', NONE), [{ id: 'a' }]);
});

test('the marks of the words are not searched, the words are: "**" finds nothing, the bold word is found', () => {
  const elements = [at('a', 'STICKY', 0, 0, { text: 'a **bold** word' })];
  assert.deepEqual(findOnBoard(elements, '**', NONE), []);
  assert.deepEqual(findOnBoard(elements, 'bold word', NONE), [{ id: 'a' }]);
});

test('the covered words of others are not found; a card\'s and a file\'s have no text and are not found by their names', () => {
  const elements = [
    at('covered', 'STICKY', 0, 0, { text: 'Secret review' }),
    at('card', 'CARD', 200, 0, { target: { kind: 'PAGE', id: 'p1' } } as Partial<Element>),
    at('mine', 'STICKY', 400, 0, { text: 'My review' }),
  ];
  assert.deepEqual(findOnBoard(elements, 'review', new Set(['covered'])), [{ id: 'mine' }]);
});

test('a chip reads as its name', () => {
  const elements = [at('a', 'STICKY', 0, 0, { text: 'See [Plan](hubtask:page/11111111-1111-4111-8111-111111111111)' })];
  assert.deepEqual(findOnBoard(elements, 'roadmap', NONE, () => 'Roadmap 2027'), [{ id: 'a' }]);
});

test('stepping runs round the ends both ways', () => {
  assert.equal(nextHit(2, 3), 0);
  assert.equal(nextHit(0, 3, true), 2);
  assert.equal(nextHit(1, 3), 2);
  assert.equal(nextHit(0, 0), 0);
});
