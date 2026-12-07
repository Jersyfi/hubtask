// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { namedWhileOnline } from './names.ts';

/** A device's reach the test switches, with the listeners it holds. */
function reach(isOffline: boolean) {
  const listeners = new Set<() => void>();
  return {
    listeners,
    goOffline: () => { for (const then of [...listeners]) then(); },
    reach: {
      isOffline: () => isOffline,
      whenOffline: (then: () => void) => {
        listeners.add(then);
        return () => listeners.delete(then);
      },
    },
  };
}

const never = () => new Promise<void>(() => {});
const settled = async (promise: Promise<void>) => Promise.race([promise.then(() => true), new Promise<boolean>((done) => setImmediate(() => done(false)))]);

test('online, a picture waits for its names until they are known', async () => {
  let answer = () => {};
  const device = reach(false);
  const waited = namedWhileOnline(() => new Promise<void>((done) => { answer = done; }), device.reach);
  assert.equal(await settled(waited), false, 'drawn before its names');
  answer();
  assert.equal(await settled(waited), true);
  assert.equal(device.listeners.size, 0, 'still listening once the names came');
});

test('offline, a picture is drawn at once with the names known, and none is asked for', async () => {
  let asked = 0;
  const device = reach(true);
  const waited = namedWhileOnline(() => { asked += 1; return never(); }, device.reach);
  assert.equal(await settled(waited), true, 'a picture offline waits for names that cannot come');
  assert.equal(asked, 0);
  assert.equal(device.listeners.size, 0);
});

test('a wait for the names ends when the device goes offline during it', async () => {
  const device = reach(false);
  const waited = namedWhileOnline(never, device.reach);
  assert.equal(await settled(waited), false);
  device.goOffline();
  assert.equal(await settled(waited), true, 'the wait outlasts the network');
  assert.equal(device.listeners.size, 0, 'still listening once the wait ended');
});
