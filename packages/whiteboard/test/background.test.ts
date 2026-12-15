// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';
import * as Y from 'yjs';

import { BACKGROUND_COLORS, Board, backgroundColorIn, backgroundIn, drawnBackground, drawnBackgroundColor, isBackgroundColor, observeBackground, patternStep, setBackground, setBackgroundColor } from '../src/index.ts';

test('UC-CNV-01 check 32: the background is kept in the live document\'s map board, reaches another copy of it and is told', () => {
  const doc = new Y.Doc();
  const other = new Y.Doc();
  doc.on('update', (update: Uint8Array) => Y.applyUpdate(other, update));
  const told: number[] = [];
  const stop = observeBackground(other, () => told.push(1));
  assert.equal(backgroundIn(doc), undefined);
  setBackground(doc, 'LINES');
  assert.equal(backgroundIn(doc), 'LINES');
  assert.equal(backgroundIn(other), 'LINES');
  assert.equal(told.length, 1);
  stop();
  setBackground(doc, 'NONE');
  assert.equal(told.length, 1, 'told after the stop');
  other.getMap('board').set('background', 'GRID');
  assert.equal(backgroundIn(other), undefined, 'a value no client writes is read as none');
});

test('UC-CNV-01 check 32: a change of background is no undo step', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const history = board.history();
  board.seed([{ id: 's1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100 }]);
  setBackground(doc, 'LINES');
  assert.equal(history.canUndo, false, 'the background made an undo step');
  assert.equal(backgroundIn(doc), 'LINES');
});

test('UC-CNV-01 check 32: the board draws the live document\'s background, else the read\'s, else dots', () => {
  assert.equal(drawnBackground('NONE', 'LINES'), 'NONE');
  assert.equal(drawnBackground(undefined, 'LINES'), 'LINES');
  assert.equal(drawnBackground(undefined, undefined), 'DOTS', 'a read of an older server names none');
  assert.equal(drawnBackground(undefined, 'GRID'), 'DOTS');
});

test('the pattern thins out far out: every fifth step where one is under 10 screen pixels', () => {
  assert.equal(patternStep(1, 20), 20);
  assert.equal(patternStep(0.5, 20), 20);
  assert.equal(patternStep(0.25, 20), 100);
  assert.equal(patternStep(2, 20), 20);
});

test('UC-CNV-01 check 36: the colour is kept in the map board beside the background, reaches another copy and is told', () => {
  const doc = new Y.Doc();
  const other = new Y.Doc();
  doc.on('update', (update: Uint8Array) => Y.applyUpdate(other, update));
  const told: number[] = [];
  const stop = observeBackground(other, () => told.push(1));
  assert.equal(backgroundColorIn(doc), undefined);
  setBackgroundColor(doc, 'AMBER');
  assert.equal(backgroundColorIn(other), 'AMBER');
  assert.equal(other.getMap('board').get('background_color'), 'AMBER', 'the key is background_color');
  assert.equal(backgroundIn(other), undefined, 'the colour leaves the background alone');
  assert.equal(told.length, 1);
  stop();
  other.getMap('board').set('background_color', 'PAPER');
  assert.equal(backgroundColorIn(other), undefined, 'a value no client writes is read as none');
});

test('UC-CNV-01 check 36: a change of colour is no undo step', () => {
  const doc = new Y.Doc();
  const board = new Board(doc);
  const history = board.history();
  board.seed([{ id: 's1', kind: 'STICKY', x: 0, y: 0, width: 100, height: 100 }]);
  setBackgroundColor(doc, 'VIOLET');
  assert.equal(history.canUndo, false, 'the colour made an undo step');
});

test('UC-CNV-01 check 36: the board draws the live document\'s colour, else the read\'s, else DEFAULT', () => {
  assert.deepEqual(BACKGROUND_COLORS, ['DEFAULT', 'AMBER', 'BLUE', 'GREEN', 'VIOLET']);
  assert.equal(isBackgroundColor('BLUE'), true);
  assert.equal(drawnBackgroundColor('GREEN', 'AMBER'), 'GREEN');
  assert.equal(drawnBackgroundColor(undefined, 'AMBER'), 'AMBER');
  assert.equal(drawnBackgroundColor(undefined, undefined), 'DEFAULT', 'a read of an older server names none');
  assert.equal(drawnBackgroundColor(undefined, 'RED'), 'DEFAULT');
});
