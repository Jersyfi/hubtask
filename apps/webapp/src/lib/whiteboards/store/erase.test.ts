// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { Board, Doc, type Element } from '@hubtask/whiteboard';

import { eraseAsStep } from './erase.ts';

const stroke = (id: string): Element => ({ id, kind: 'STROKE', pen: 'PEN', x: 0, y: 0, width: 40, height: 40, points: [0, 0, 40, 40] });

test('what one press erased is one undo step of its own, apart from the stroke just before and the stroke just after (UC-CNV-01/31)', () => {
  const board = new Board(new Doc());
  const history = board.history();
  board.add(stroke('before'));
  eraseAsStep(board, history, ['before']);
  board.add(stroke('after'));
  assert.equal(history.undo(), true);
  assert.equal(board.get('after'), undefined, 'the stroke drawn after the erase stays after one undo');
  assert.equal(board.get('before'), undefined, 'one undo took back the erase with the stroke drawn after it');
  assert.equal(history.undo(), true);
  assert.equal(board.get('before')?.id, 'before', 'the second undo does not bring back what the press erased');
  assert.equal(history.undo(), true);
  assert.equal(board.get('before'), undefined, 'the stroke drawn before the erase is no step of its own');
});
