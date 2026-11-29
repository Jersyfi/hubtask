// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { isSaver } from '../src/index.ts';

const writer = { name: 'A writer', writes: 2 };
const reader = { name: 'A reader' };

test('one saver: the writer with the lowest identifier among those that announce writing', () => {
  const states = new Map<number, unknown>([[30, writer], [10, writer], [20, writer]]);
  assert.equal(isSaver(states, 10), true);
  assert.equal(isSaver(states, 20), false);
  assert.equal(isSaver(states, 30), false);
});

test('a reader never saves, and a reader with a lower identifier does not keep a writer from saving', () => {
  const states = new Map<number, unknown>([[1, reader], [5, writer]]);
  assert.equal(isSaver(states, 1), false);
  assert.equal(isSaver(states, 5), true);
});

test('one writer is its own saver', () => {
  assert.equal(isSaver(new Map([[42, writer]]), 42), true);
});

test('when the saver leaves, the next lowest writer saves', () => {
  const states = new Map<number, unknown>([[10, writer], [20, writer]]);
  assert.equal(isSaver(states, 20), false);
  states.delete(10);
  assert.equal(isSaver(states, 20), true);
});

test('a saver that stopped announcing - after its saves failed twice - hands the save to the next writer', () => {
  const states = new Map<number, unknown>([[10, { name: 'Failing' }], [20, writer]]);
  assert.equal(isSaver(states, 10), false);
  assert.equal(isSaver(states, 20), true);
  // Silenced, it does not take the save back from the writer that announces ...
  assert.equal(isSaver(states, 10, true), false);
  // ... and saves again where it is the only writer left.
  assert.equal(isSaver(new Map([[10, { name: 'Failing' }], [5, reader]]), 10, true), true);
});

test('a client whose own state is gone - destroyed, or never set - is not a saver', () => {
  assert.equal(isSaver(new Map([[20, writer]]), 10), false);
});
