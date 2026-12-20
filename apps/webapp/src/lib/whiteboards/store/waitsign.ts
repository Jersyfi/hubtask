// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// When a writer's board that waits for its live document says so (D-30, `specification-client.md`
// §3.3): at the first act it refuses, or 2 seconds after the wait began, whichever comes first; the
// usual wait of a few milliseconds says nothing.

/** How long a writer waits for the live document before the board says it waits. */
export const WAIT_SAID_MS = 2000;

interface Timers {
  set(run: () => void, ms: number): unknown;
  clear(id: unknown): void;
}

const browserTimers: Timers = {
  set: (run, ms) => setTimeout(run, ms),
  clear: (id) => clearTimeout(id as ReturnType<typeof setTimeout>),
};

export class WaitSign {
  #timer: unknown;
  #waiting = false;
  #said = false;
  readonly #say: (said: boolean) => void;
  readonly #timers: Timers;

  /** `say` is told `true` when the note is to show and `false` when it goes. */
  constructor(say: (said: boolean) => void, timers: Timers = browserTimers) {
    this.#say = say;
    this.#timers = timers;
  }

  /** The wait for the live document began. */
  start(): void {
    this.#waiting = true;
    this.#timer = this.#timers.set(() => this.refused(), WAIT_SAID_MS);
  }

  /** An act was refused while waiting, or the wait passed its time. */
  refused(): void {
    if (!this.#waiting || this.#said) return;
    this.#said = true;
    this.stop();
    this.#say(true);
  }

  /** The live document has arrived. */
  arrived(): void {
    this.#waiting = false;
    this.stop();
    if (!this.#said) return;
    this.#said = false;
    this.#say(false);
  }

  /** The board is left: no timer stays. */
  stop(): void {
    this.#timers.clear(this.#timer);
    this.#timer = undefined;
  }
}
