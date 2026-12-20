// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import assert from 'node:assert/strict';
import test from 'node:test';

import { WAIT_SAID_MS, WaitSign } from './waitsign.ts';

/** A timer run by hand: `pass(ms)` fires what is due. */
function clock() {
  let now = 0;
  let next = 1;
  const due = new Map<number, { at: number; run: () => void }>();
  return {
    set: (run: () => void, ms: number) => { const id = next++; due.set(id, { at: now + ms, run }); return id; },
    clear: (id: number | undefined) => { if (id !== undefined) due.delete(id); },
    pass(ms: number) {
      now += ms;
      for (const [id, timer] of [...due]) if (timer.at <= now) { due.delete(id); timer.run(); }
    },
    get pending() { return due.size; },
  };
}

test('the waiting note is said 2 s after the wait began, not before (D-30)', () => {
  const timers = clock();
  const said: boolean[] = [];
  const sign = new WaitSign((value) => said.push(value), timers);
  sign.start();
  timers.pass(WAIT_SAID_MS - 1);
  assert.deepEqual(said, []);
  timers.pass(1);
  assert.deepEqual(said, [true]);
  assert.equal(WAIT_SAID_MS, 2000);
});

test('a refused act says it at once, once', () => {
  const timers = clock();
  const said: boolean[] = [];
  const sign = new WaitSign((value) => said.push(value), timers);
  sign.start();
  sign.refused();
  sign.refused();
  timers.pass(WAIT_SAID_MS);
  assert.deepEqual(said, [true]);
});

test('once the live document has arrived nothing is said, and a note said goes', () => {
  const timers = clock();
  const said: boolean[] = [];
  const quick = new WaitSign((value) => said.push(value), timers);
  quick.start();
  timers.pass(15);
  quick.arrived();
  quick.refused();
  timers.pass(WAIT_SAID_MS);
  assert.equal(said.length, 0, 'the usual wait of a few milliseconds shows something');
  assert.equal(timers.pending, 0);

  const slow = new WaitSign((value) => said.push(value), timers);
  slow.start();
  timers.pass(WAIT_SAID_MS);
  slow.arrived();
  assert.deepEqual(said, [true, false]);
});

test('a board left while waiting leaves no timer', () => {
  const timers = clock();
  const sign = new WaitSign(() => assert.fail('said after leaving'), timers);
  sign.start();
  sign.stop();
  timers.pass(WAIT_SAID_MS);
  assert.equal(timers.pending, 0);
});
