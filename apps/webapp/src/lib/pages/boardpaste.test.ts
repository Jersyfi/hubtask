// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { boardOfPaste } from './boardpaste.ts';

const ID = '0198A2B3-0000-7000-8000-000000000001';
const HERE = 'https://hub.example.org';

test('a board\'s address, as hubtask: or this installation\'s link, with or without its frame, is the board', () => {
  assert.deepEqual(boardOfPaste(`hubtask:whiteboard/${ID}#f1`, HERE), { kind: 'whiteboard', id: ID.toLowerCase(), anchor: 'f1' });
  assert.deepEqual(boardOfPaste(` ${HERE}/whiteboards/${ID}\n`, HERE), { kind: 'whiteboard', id: ID.toLowerCase(), anchor: null });
  assert.deepEqual(boardOfPaste(`${HERE}/whiteboards/${ID}#frame_2`, HERE), { kind: 'whiteboard', id: ID.toLowerCase(), anchor: 'frame_2' });
});

test('another installation\'s link, another kind, words around it or a path below the board are no board', () => {
  assert.equal(boardOfPaste(`https://elsewhere.example.org/whiteboards/${ID}`, HERE), undefined);
  assert.equal(boardOfPaste(`hubtask:page/${ID}`, HERE), undefined);
  assert.equal(boardOfPaste(`see ${HERE}/whiteboards/${ID}`, HERE), undefined);
  assert.equal(boardOfPaste(`${HERE}/whiteboards/${ID}/versions`, HERE), undefined);
  assert.equal(boardOfPaste('', HERE), undefined);
});
