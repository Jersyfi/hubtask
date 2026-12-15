// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { chosenFrame, coveredAway, coveredSentence, keepsOnlyCovered, keepsSentence, keptOf } from './savetemplate.ts';

const frame = { id: 'f1', kind: 'FRAME', x: 0, y: 0, width: 400, height: 300, text: 'Retro' } as Element;
const inside = { id: 'n1', kind: 'STICKY', x: 20, y: 20, width: 100, height: 100, text: 'Liked' } as Element;
const outside = { id: 'n2', kind: 'STICKY', x: 600, y: 20, width: 100, height: 100, text: 'Other' } as Element;
const board = [frame, inside, outside];

test('a frame is offered only where it alone is chosen', () => {
  assert.equal(chosenFrame(board, ['f1'])?.id, 'f1');
  assert.equal(chosenFrame(board, ['n1']), undefined, 'a note is no frame');
  assert.equal(chosenFrame(board, ['f1', 'n1']), undefined, 'a frame among others is not chosen alone');
  assert.equal(chosenFrame(board, []), undefined);
});

test('the template keeps the whole board, or the frame and what lies in it', () => {
  assert.deepEqual(keptOf(board, undefined).map((e) => e.id), ['f1', 'n1', 'n2']);
  assert.deepEqual(keptOf(board, frame).map((e) => e.id), ['f1', 'n1']);
});

test('what private mode covers for the person saving is left out, with its connector, and counted', () => {
  const mine = { id: 'n3', kind: 'STICKY', x: 140, y: 20, width: 100, height: 100, text: 'Mine', covered_by: 'me' } as Element;
  const theirs = { id: 'n4', kind: 'STICKY', x: 260, y: 20, width: 100, height: 100, text: 'Theirs', covered_by: 'bert' } as Element;
  const tie = { id: 'c1', kind: 'CONNECTOR', from: 'n1', to: 'n4', x: 0, y: 0, width: 0, height: 0 } as Element;
  const covered = new Set(['n4']);
  const all = [frame, inside, mine, theirs, tie, outside];
  const kept = keptOf(all, undefined, covered);
  assert.deepEqual(kept.map((e) => e.id), ['f1', 'n1', 'n3', 'n2']);
  assert.ok(kept.every((e) => e.covered_by === undefined), 'no cover is kept');
  assert.equal(coveredAway(all, undefined, covered), 1);
  assert.equal(coveredAway(all, frame, covered), 1, 'the frame holds the covered note');
  assert.equal(coveredAway([frame, inside, outside, theirs], frame, new Set(['n2'])), 0, 'a covered note outside the frame is not counted');
});

test('the dialog claims everything only where nothing is left out, and nothing where nothing is kept', () => {
  assert.equal(keepsSentence(false, 3, 0), 'app.whiteboards.save_template_keeps_board');
  assert.equal(keepsSentence(true, 3, 0), 'app.whiteboards.save_template_keeps_frame');
  assert.equal(keepsSentence(false, 3, 1), 'app.whiteboards.save_template_keeps_board_rest');
  assert.equal(keepsSentence(true, 3, 2), 'app.whiteboards.save_template_keeps_frame_rest');
  assert.equal(keepsSentence(false, 0, 1), undefined);
});

test('a frame whose only content is covered for the person keeps nothing but itself: nothing is claimed, and it is not saved', () => {
  const theirs = { id: 'n4', kind: 'STICKY', x: 20, y: 20, width: 100, height: 100, text: 'Theirs', covered_by: 'bert' } as Element;
  const covered = new Set(['n4']);
  const all = [frame, theirs, outside];
  const kept = keptOf(all, frame, covered);
  assert.deepEqual(kept.map((e) => e.id), ['f1']);
  const away = coveredAway(all, frame, covered);
  assert.equal(keepsOnlyCovered(true, kept.length, away), true);
  assert.equal(keepsSentence(true, kept.length, away), undefined, 'the dialog claims the rest of an empty frame comes along');
  // The whole board still keeps the note outside the frame; an empty frame of the person's own is kept.
  assert.equal(keepsOnlyCovered(false, keptOf(all, undefined, covered).length, coveredAway(all, undefined, covered)), false);
  assert.equal(keepsOnlyCovered(true, 1, 0), false, 'an empty frame with nothing covered is the person\'s to keep');
  assert.equal(keepsOnlyCovered(false, 0, 1), true);
});

test('where only covered content would be kept, the dialog says so in place of what is left out; elsewhere it counts what is left out', () => {
  assert.equal(coveredSentence(true, 1, 1), 'app.whiteboards.save_template_only_covered', 'a frame holding only a covered note says it is left out');
  assert.equal(coveredSentence(false, 0, 2), 'app.whiteboards.save_template_only_covered');
  assert.equal(coveredSentence(true, 3, 1), 'app.whiteboards.save_template_covered_left_out');
  assert.equal(coveredSentence(false, 1, 1), 'app.whiteboards.save_template_covered_left_out');
  assert.equal(coveredSentence(true, 1, 0), undefined, 'an empty frame with nothing covered says something is covered');
  assert.equal(coveredSentence(false, 3, 0), undefined);
});
