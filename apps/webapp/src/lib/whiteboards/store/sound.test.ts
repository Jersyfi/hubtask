// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SOUND_KEY, isSoundOn, keepSound, soundStorage, toneTimes } from './sound.ts';

test('UC-CNV-05 check 9: three tones, each its length, a gap apart', () => {
  assert.deepEqual(toneTimes(3, 160, 90), [{ start: 0, end: 0.16 }, { start: 0.25, end: 0.41 }, { start: 0.5, end: 0.66 }]);
});

test('UC-CNV-05 check 9: the sound is on until this device turns it off, and the choice is kept here', () => {
  const kept = new Map<string, string>();
  const store = { getItem: (k: string) => kept.get(k) ?? null, setItem: (k: string, v: string) => void kept.set(k, v), removeItem: (k: string) => void kept.delete(k) };
  assert.equal(isSoundOn(store), true);
  keepSound(store, false);
  assert.equal(kept.get(SOUND_KEY), 'off');
  assert.equal(isSoundOn(store), false);
  keepSound(store, true);
  assert.equal(isSoundOn(store), true);
  assert.equal(isSoundOn({ getItem: () => { throw new Error('blocked'); } }), true, 'a store that cannot be read leaves the sound on');
});

test('storage that throws when reached leaves the sound on and stops nothing', () => {
  const before = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
  Object.defineProperty(globalThis, 'localStorage', { configurable: true, get() { throw new Error('SecurityError'); } });
  try {
    assert.equal(soundStorage(), undefined);
    assert.equal(isSoundOn(soundStorage()), true);
    keepSound(soundStorage(), false);
  } finally {
    if (before) Object.defineProperty(globalThis, 'localStorage', before);
    else delete (globalThis as { localStorage?: Storage }).localStorage;
  }
});
