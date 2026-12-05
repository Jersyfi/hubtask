// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { LONGEST_WAIT_MS, isSaver, owesSave, pauseFor, seedLeft, waitFor } from '../src/index.ts';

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

test('a saver that says it saves no more - after its saves failed twice - hands the save to the next writer, and still writes', () => {
  const failing = { name: 'Failing', writes: 2, saves: false };
  const states = new Map<number, unknown>([[10, failing], [20, writer]]);
  assert.equal(isSaver(states, 10), false);
  assert.equal(isSaver(states, 20), true);
  // Silenced, it does not take the save back from the writer that saves ...
  assert.equal(isSaver(states, 10, true), false);
  // ... and saves again where it is the only writer left.
  assert.equal(isSaver(new Map([[10, failing], [5, reader]]), 10, true), true);
});

test('a writer that says nothing of saving saves as it writes, as a client from before the field does', () => {
  const states = new Map<number, unknown>([[10, writer], [20, { ...writer, saves: true }]]);
  assert.equal(isSaver(states, 10), true);
  assert.equal(isSaver(states, 20), false);
});

test('a client whose own state is gone - destroyed, or never set - is not a saver', () => {
  assert.equal(isSaver(new Map([[20, writer]]), 10), false);
});

test('a writer that becomes the saver, or comes back online as the saver, saves what the saver before it left unsaved', () => {
  let asked = 0;
  const scene = (key: string) => () => {
    asked += 1;
    return key;
  };
  // The saver before it left: this one now saves the change it made meanwhile, without a change of its own.
  assert.equal(owesSave({ was: false, now: true, reconnected: false }, scene('changed'), 'saved'), true);
  // Back online as the saver, with a change made while it was down.
  assert.equal(owesSave({ was: true, now: true, reconnected: true }, scene('changed'), 'saved'), true);
  // Nothing unsaved: no save.
  assert.equal(owesSave({ was: false, now: true, reconnected: false }, scene('saved'), 'saved'), false);
  asked = 0;
  // Still the saver, or not the saver: its own changes schedule its saves, and the scene is not read.
  assert.equal(owesSave({ was: true, now: true, reconnected: false }, scene('changed'), 'saved'), false);
  assert.equal(owesSave({ was: true, now: false, reconnected: false }, scene('changed'), 'saved'), false);
  assert.equal(owesSave({ was: false, now: false, reconnected: true }, scene('changed'), 'saved'), false);
  // A board still seeding is not whole: nothing is owed, and the scene is not read.
  assert.equal(owesSave({ was: false, now: true, reconnected: true, seeding: true }, scene('changed'), 'saved'), false);
  assert.equal(asked, 0, 'the scene was read where no save could follow');
});

test('a seed is left unfinished when its seeder is not present, once this device has heard from everyone present (§3.5)', () => {
  const states = new Map<number, unknown>([[3, { writes: 2 }], [7, {}]]);
  assert.equal(seedLeft(undefined, states, true), false, 'no marker: no seed under way');
  assert.equal(seedLeft(3, states, true), false, 'the seeder is present and still sending its parts');
  assert.equal(seedLeft(5, states, false), false, 'too soon to know who is present');
  assert.equal(seedLeft(5, states, true), true);
});

test('the pause grows with the size: 1,200 ms up to 1 MiB, 10 s at 4 MiB, evenly between', () => {
  const MIB = 1024 * 1024;
  assert.equal(pauseFor(0), 1200);
  assert.equal(pauseFor(MIB), 1200);
  assert.equal(pauseFor(2.5 * MIB), 5600, 'halfway between 1 and 4 MiB is halfway between the pauses');
  assert.equal(pauseFor(4 * MIB), 10_000);
  assert.equal(pauseFor(6 * MIB), 10_000, 'a board stored before the limit waits no longer');
  for (let bytes = MIB; bytes < 4 * MIB; bytes += MIB / 8) assert.ok(pauseFor(bytes + MIB / 8) > pauseFor(bytes), `${bytes}`);
});

test('the longest wait is 10 s after the first unsaved change, at every size', () => {
  for (const bytes of [0, 2 * 1024 * 1024, 4 * 1024 * 1024]) {
    assert.equal(waitFor(bytes, 0), pauseFor(bytes));
    assert.equal(waitFor(bytes, 9_500), Math.min(pauseFor(bytes), 500));
    assert.equal(waitFor(bytes, LONGEST_WAIT_MS + 3_000), 0, 'a drawing that never rests is saved at once');
  }
});
