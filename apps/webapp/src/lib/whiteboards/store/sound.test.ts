// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

import { test } from 'node:test';
import assert from 'node:assert/strict';

import { SOUND_KEY, TimerSound, isSoundOn, keepSound, soundStorage, toneTimes, type ToneContext } from './sound.ts';

test('UC-CNV-05 check 10: three tones, each its length, a gap apart', () => {
  assert.deepEqual(toneTimes(3, 160, 90), [{ start: 0, end: 0.16 }, { start: 0.25, end: 0.41 }, { start: 0.5, end: 0.66 }]);
});

test('UC-CNV-05 check 10: the sound is on until this device turns it off, and the choice is kept here', () => {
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

/**
 * An AudioContext that records when each tone starts, whether it was stopped early, and which of
 * its nodes are connected.
 */
function fakeContext(state: AudioContextState = 'running') {
  const tones: { start: number; stopped: boolean; disconnected: boolean }[] = [];
  const connected = new Set<object>();
  const param = { value: 0, setValueAtTime: () => param, linearRampToValueAtTime: () => param };
  const context = {
    currentTime: 10, state, destination: {},
    createGain: () => {
      const gain = { gain: param, connect: (to: unknown) => { connected.add(gain); return to; }, disconnect: () => { connected.delete(gain); } };
      return gain;
    },
    createOscillator: () => {
      const tone = { start: Number.NaN, stopped: false, disconnected: false };
      let ends = 0;
      tones.push(tone);
      const oscillator = {
        frequency: { value: 0 },
        connect: (to: unknown) => { connected.add(oscillator); return to; },
        start: (when: number) => { tone.start = when; },
        // The tone's own end is its first stop; a later one takes it back.
        stop: () => { ends += 1; if (ends > 1) tone.stopped = true; },
        disconnect: () => { tone.disconnected = true; connected.delete(oscillator); },
      };
      return oscillator;
    },
    resume: () => Promise.resolve(),
    close: () => Promise.resolve(),
  };
  return { context: context as unknown as ToneContext & { currentTime: number; state: AudioContextState }, tones, connected };
}
const LENGTHS = () => ({ tone: 200, gap: 100 });

test('D-23: a timer of 300 s seen at the sound clock\'s 10 puts the three tones at 310, a tone and a gap apart', () => {
  const { context, tones } = fakeContext();
  const sound = new TimerSound({ make: () => context, lengths: LENGTHS });
  sound.prime();
  sound.schedule(1_300_000, 1_000_000);
  assert.deepEqual(tones.map((tone) => tone.start), [310, 310.3, 310.6]);
});

test('D-23: a pause, a minute more, a stop and muting take the tones put ahead back, and a change puts new ones', () => {
  const { context, tones, connected } = fakeContext();
  const sound = new TimerSound({ make: () => context, lengths: LENGTHS });
  sound.prime();
  sound.schedule(1_300_000, 1_000_000);
  sound.schedule(1_360_000, 1_000_000);
  assert.deepEqual(tones.slice(0, 3).map((tone) => [tone.stopped, tone.disconnected]), [[true, true], [true, true], [true, true]], 'a minute more left the first tones standing');
  assert.deepEqual(tones.slice(3).map((tone) => tone.start), [370, 370.3, 370.6]);
  sound.schedule(undefined, 1_000_000);
  assert.ok(tones.every((tone) => tone.stopped), 'a pause or muting left tones standing');
  assert.equal(connected.size, 0, 'a tone taken back left a node connected');
  assert.equal(tones.length, 6, 'a pause put tones');
});

test('D-23: at the end the page sees, tones that played on a running clock are not played again; where the clock was interrupted they play now', () => {
  const running = fakeContext();
  const sound = new TimerSound({ make: () => running.context, lengths: LENGTHS });
  sound.prime();
  sound.schedule(1_300_000, 1_000_000);
  running.context.currentTime = 310.8;
  sound.playUnlessScheduled(1_300_000);
  assert.equal(running.tones.length, 3, 'the tones played twice');

  const interrupted = fakeContext();
  const late = new TimerSound({ make: () => interrupted.context, lengths: LENGTHS });
  late.prime();
  late.schedule(1_300_000, 1_000_000);
  interrupted.context.state = 'interrupted';
  interrupted.context.currentTime = 50;
  late.playUnlessScheduled(1_300_000);
  assert.deepEqual(interrupted.tones.slice(3).map((tone) => tone.start), [50, 50.3, 50.6], 'an interrupted clock did not play the tones now');
  assert.ok(interrupted.tones.slice(0, 3).every((tone) => tone.stopped), 'the tones put ahead stayed to play late too');
});

test('D-23: the minute\'s resync at the end keeps the tones that began, so they are neither cut nor played again', () => {
  const { context, tones } = fakeContext();
  const sound = new TimerSound({ make: () => context, lengths: LENGTHS });
  sound.prime();
  sound.schedule(1_060_000, 1_000_000);
  // The page's minute tick lands 3 ms after the end, when the sound's clock has begun the first tone.
  context.currentTime = 70.003;
  sound.schedule(1_060_000, 1_060_003);
  assert.ok(tones.every((tone) => !tone.stopped), 'the resync cut the tones that began');
  sound.playUnlessScheduled(1_060_000);
  assert.equal(tones.length, 3, 'the tones were played again');
});

test('D-23: a press that makes the sound after the timer started puts the tones ahead at once; before any press nothing is put or played', () => {
  const { context, tones } = fakeContext();
  const sound = new TimerSound({ make: () => context, lengths: LENGTHS });
  const endsAt = Date.now() + 60_000;
  sound.schedule(endsAt, Date.now());
  sound.playUnlessScheduled(0);
  assert.equal(tones.length, 0, 'tones without a press');
  sound.prime(endsAt);
  assert.equal(tones.length, 3, 'the press did not put the running timer\'s tones ahead');
  sound.prime(endsAt);
  assert.equal(tones.length, 3, 'every press puts the tones again');
});
