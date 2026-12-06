// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The timer's sound (`specification-client.md` §10.6): three short tones made in the browser, no
 * file. A browser plays no sound before the person has pressed something on the page, so the one
 * `AudioContext` is made or resumed at a press on the board (`prime`). The tones' length and the
 * gap between them are the `sound.tone` tokens; whether this device plays them is its own choice,
 * kept under `hubtask.board.timer-sound`.
 */

import { millisecondsOf } from '../../frame/toasts.ts';

/** Where this device keeps whether it plays the timer's sound. */
export const SOUND_KEY = 'hubtask.board.timer-sound';
/** How many tones the end of the time plays. */
export const TONES = 3;
/** The tones' pitch in hertz: one fixed pitch, high enough to carry over a room's talk. */
const PITCH = 880;
/** The tones' loudness, a fraction of full. */
const LOUDNESS = 0.2;
/** The ramp at each tone's start and end, a fraction of its length, so it does not click. */
const RAMP = 0.1;

/** When each tone starts and ends, in seconds from the first: `count` tones of `tone` ms, `gap` ms apart. */
export function toneTimes(count: number, tone: number, gap: number): { start: number; end: number }[] {
  return Array.from({ length: count }, (_, i) => ({ start: (i * (tone + gap)) / 1000, end: (i * (tone + gap) + tone) / 1000 }));
}

/** `localStorage` where it can be reached; nothing where reaching it throws (storage blocked). */
export function soundStorage(): Storage | undefined {
  try {
    return globalThis.localStorage;
  } catch {
    return undefined;
  }
}

/** Whether this device plays the sound: on unless it was turned off here. */
export function isSoundOn(store: Pick<Storage, 'getItem'> | undefined): boolean {
  try { return store?.getItem(SOUND_KEY) !== 'off'; } catch { return true; }
}

export function keepSound(store: Pick<Storage, 'setItem' | 'removeItem'> | undefined, isOn: boolean): void {
  try {
    if (isOn) store?.removeItem(SOUND_KEY);
    else store?.setItem(SOUND_KEY, 'off');
  } catch { /* a private window keeps the choice for this visit only */ }
}

/** What the tones need of an `AudioContext`: its clock, its state and its nodes. */
export type ToneContext = Pick<AudioContext, 'currentTime' | 'state' | 'destination' | 'createOscillator' | 'createGain' | 'resume' | 'close'>;

/** The tones' length and the gap between them in milliseconds, from the `sound.tone` tokens. */
function toneLengths(): { tone: number; gap: number } {
  const style = getComputedStyle(document.documentElement);
  return { tone: millisecondsOf(style.getPropertyValue('--sound-tone-duration')) ?? 0, gap: millisecondsOf(style.getPropertyValue('--sound-tone-gap')) ?? 0 };
}

/**
 * The tones, put ahead on the sound system's own clock when the timer starts or changes
 * (`schedule`): a browser slows a hidden tab's timers, to once a minute after five minutes, but not
 * its sound (D-23). Where that clock could not take them - no press yet, a phone's interrupted
 * sound - the end plays them when the page next sees it (`playUnlessScheduled`).
 */
export class TimerSound {
  #context: ToneContext | undefined;
  /** The tones put ahead: for which end, when they start on the context's clock, and their nodes. */
  #scheduled: { endsAt: number; start: number; nodes: { oscillator: OscillatorNode; gain: GainNode }[] } | undefined;
  readonly #make: () => ToneContext | undefined;
  readonly #lengths: () => { tone: number; gap: number };

  constructor({ make, lengths }: { make?: () => ToneContext | undefined; lengths?: () => { tone: number; gap: number } } = {}) {
    this.#make = make ?? (() => (typeof AudioContext === 'undefined' ? undefined : new AudioContext()));
    this.#lengths = lengths ?? toneLengths;
  }

  /**
   * Makes or resumes the sound at a press: the browsers' rule on sound without a gesture. A running
   * timer's end (`endsAt`) is put ahead once the context runs, where it was not yet.
   */
  prime(endsAt?: number): void {
    this.#context ??= this.#make();
    const context = this.#context;
    if (!context) return;
    const ahead = () => { if (endsAt !== undefined && this.#scheduled?.endsAt !== endsAt) this.schedule(endsAt, Date.now()); };
    if (context.state === 'suspended') void context.resume().then(ahead, () => undefined);
    else ahead();
  }

  /**
   * Puts the three tones at `endsAt` (epoch ms, seen at `now`) on the context's clock, the ones put
   * before taken back; with no end, or an end past, or a context that does not run, it only takes
   * them back: a pause, a minute more, a stop and muting all come here. Tones of the same end that
   * have begun are kept.
   */
  schedule(endsAt: number | undefined, now: number): void {
    // The minute's resync can land just after the end: tones of this end that began play out.
    const put = this.#scheduled;
    if (put && put.endsAt === endsAt && this.#context?.state === 'running' && this.#context.currentTime >= put.start) return;
    for (const { oscillator, gain } of this.#scheduled?.nodes ?? []) { oscillator.stop(); oscillator.disconnect(); gain.disconnect(); }
    this.#scheduled = undefined;
    const context = this.#context;
    if (endsAt === undefined || endsAt <= now || context?.state !== 'running') return;
    const start = context.currentTime + (endsAt - now) / 1000;
    this.#scheduled = { endsAt, start, nodes: this.#tones(context, start) };
  }

  /**
   * At the end the page sees: plays the tones now, unless those put ahead for this end were due
   * while the context ran, and so have played. Ones still waiting are taken back first.
   */
  playUnlessScheduled(endsAt: number): void {
    const context = this.#context;
    if (!context) return;
    const put = this.#scheduled;
    if (put?.endsAt === endsAt && context.state === 'running' && context.currentTime >= put.start) return;
    this.schedule(undefined, 0);
    // A context that does not run plays them as soon as it runs again, as a press resumes it.
    this.#tones(context, context.currentTime);
  }

  /** The three tones from `at` on the context's clock; nothing where the token gives them no length. */
  #tones(context: ToneContext, at: number): { oscillator: OscillatorNode; gain: GainNode }[] {
    const { tone, gap } = this.#lengths();
    if (tone <= 0) return [];
    return toneTimes(TONES, tone, gap).map(({ start, end }) => {
      const oscillator = context.createOscillator();
      const gain = context.createGain();
      oscillator.frequency.value = PITCH;
      const ramp = (end - start) * RAMP;
      gain.gain.setValueAtTime(0, at + start);
      gain.gain.linearRampToValueAtTime(LOUDNESS, at + start + ramp);
      gain.gain.setValueAtTime(LOUDNESS, at + end - ramp);
      gain.gain.linearRampToValueAtTime(0, at + end);
      oscillator.connect(gain).connect(context.destination);
      oscillator.start(at + start);
      oscillator.stop(at + end);
      return { oscillator, gain };
    });
  }

  close(): void {
    this.#scheduled = undefined;
    void this.#context?.close();
    this.#context = undefined;
  }
}
