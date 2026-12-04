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

export class TimerSound {
  #context: AudioContext | undefined;

  /** Makes or resumes the sound at a press: the browsers' rule on sound without a gesture. */
  prime(): void {
    if (typeof AudioContext === 'undefined') return;
    this.#context ??= new AudioContext();
    if (this.#context.state === 'suspended') void this.#context.resume();
  }

  /** Plays the three tones; nothing where the board was never pressed on this page. */
  play(): void {
    const context = this.#context;
    if (!context) return;
    const style = getComputedStyle(document.documentElement);
    const tone = millisecondsOf(style.getPropertyValue('--sound-tone-duration')) ?? 0;
    const gap = millisecondsOf(style.getPropertyValue('--sound-tone-gap')) ?? 0;
    if (tone <= 0) return;
    const at = context.currentTime;
    for (const { start, end } of toneTimes(TONES, tone, gap)) {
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
    }
  }

  close(): void {
    void this.#context?.close();
    this.#context = undefined;
  }
}
