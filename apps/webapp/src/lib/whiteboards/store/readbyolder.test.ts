// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { readByOlder } from './readbyolder.ts';

const board = { writable: true, elements: [{ id: 'a', kind: 'STICKY' }] };

test('a writer\'s board answered without a scene version came from an older server', () => {
  assert.equal(readByOlder(board), true);
});

test('an old board answered by this release\'s server is not taken for an older server', () => {
  assert.equal(readByOlder({ ...board, scene_version: 1 }), false);
  assert.equal(readByOlder({ ...board, scene_version: 2 }), false);
});

test('a reader\'s board neither seeds nor saves: it is drawn as answered', () => {
  assert.equal(readByOlder({ ...board, writable: false }), false);
});
