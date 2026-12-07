// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { askFind, markedWord, takeFind } from './findasked.ts';

test('the word a board\'s passage marks, without its Markdown marks', () => {
  assert.equal(markedWord('Dark Mode · **«Review»**-Demo lief ohne Hänger'), 'Review');
  assert.equal(markedWord('«Retrospective» and «planning»'), 'Retrospective');
  assert.equal(markedWord('no mark'), undefined);
  assert.equal(markedWord(null), undefined);
});

test('a board\'s hit hands its word to that board once; another hit or board takes nothing (UC-CNV-01/25)', () => {
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
  assert.equal(takeFind('b2'), undefined, 'another board took the words');
  assert.equal(takeFind('b1'), undefined, 'a take by another board leaves nothing behind');
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: 'the «review» ran long' });
  assert.equal(takeFind('b1'), 'review');
  assert.equal(takeFind('b1'), undefined, 'taken twice');
  askFind({ kind: 'WHITEBOARD', id: 'b1', snippet: null });
  assert.equal(takeFind('b1'), undefined, 'a hit by its title alone asks nothing');
  askFind({ kind: 'PAGE', id: 'b1', snippet: 'the «review»' });
  assert.equal(takeFind('b1'), undefined, 'a page\'s hit asks a board nothing');
});
