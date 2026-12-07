// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import type { Element } from '@hubtask/whiteboard';

import { chosenFrame, keptOf } from './savetemplate.ts';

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
