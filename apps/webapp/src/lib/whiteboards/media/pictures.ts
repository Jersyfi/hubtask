// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Which of a board's pictures load now, and what follows when one does not.
 *
 * A few load at a time, those in the view before those beside it. A picture element tells only
 * that it failed, so a failure is asked once more by a read that says why, in the same place:
 * bytes that arrive are drawn from themselves; a refusal of too many at once rests that picture as
 * long as the answer says, or by a rest that doubles to a minute where it says nothing; a picture
 * that is gone, or bytes that are no picture, is the broken state; a server failing again and
 * again is the broken state too, still tried after each rest. A picture that leaves the stage
 * forgets all of it, so coming back tries at once.
 *
 * A refusal is about the budget every download shares, not about the picture: after one, no
 * picture loads before the answer's time (a second where it names none), and one loads at a time
 * until one is drawn. Without that, four places refilled by the next picture at once asked 358
 * times a second against a budget of one (measured on `make dev`).
 */

/** How many pictures of a board load at once: each is a request the browser makes. */
export const LOADS_AT_ONCE = 4;

/** The first rest after a refusal that names no time, doubled with each refusal after it. */
export const FIRST_REST_MS = 1000;

/** No rest is longer: a picture on the stage is tried again at least once a minute. */
export const LONGEST_REST_MS = 60_000;

/** How many failures of the server in a row before a picture says it cannot be shown. */
export const FAILURES_BEFORE_BROKEN = 3;

/** What the read after a failed picture found. */
export type Probe =
  | { readonly kind: 'bytes'; readonly url: string }
  | { readonly kind: 'refused'; readonly retryAfterMs?: number }
  | { readonly kind: 'gone' }
  | { readonly kind: 'failed' };

export interface PictureQueueDeps {
  now(): number;
  after(ms: number, run: () => void): void;
  /** Reads the bytes behind `url`; `bytes` carries an address made of them, which `forget` frees. */
  probe(id: string, url: string): Promise<Probe>;
  /** Something a picture is drawn from changed: every picture asks again. */
  changed(): void;
  forget(url: string): void;
}

/** The rest after the `count`th refusal or failure: the answer's time where it names one, capped. */
export function restAfter(count: number, retryAfterMs?: number): number {
  const asked = retryAfterMs ?? FIRST_REST_MS * 2 ** Math.max(0, count - 1);
  return Math.min(LONGEST_REST_MS, Math.max(FIRST_REST_MS, asked));
}

interface Picture {
  refusals: number;
  failures: number;
  restUntil: number;
  broken?: 'gone' | 'failing';
  bytes?: string;
}

export class PictureQueue {
  readonly #deps: PictureQueueDeps;
  readonly #most: number;
  /** Loading or being read after a failure, with the address it loads from. */
  readonly #loading = new Map<string, string>();
  readonly #drawn = new Set<string>();
  readonly #pictures = new Map<string, Picture>();
  /** In the view, asked and not let load for want of a place: these go first. */
  readonly #waitingInView = new Set<string>();
  /** After a refusal: no picture loads before this time, and one at a time until one is drawn. */
  #pausedUntil = 0;
  #isRefused = false;

  constructor(deps: PictureQueueDeps, most = LOADS_AT_ONCE) {
    this.#deps = deps;
    this.#most = most;
  }

  /** How many load or are read now. */
  get inFlight(): number {
    return this.#loading.size;
  }

  /** Where the picture loads from now, or undefined while it waits, rests or is broken. */
  ask(id: string, url: string, inView: boolean): string | undefined {
    const picture = this.#pictures.get(id);
    if (this.#drawn.has(id) || this.#loading.has(id)) return picture?.bytes ?? url;
    if (picture?.broken === 'gone' || (picture && this.#deps.now() < picture.restUntil)) {
      this.#waitingInView.delete(id);
      return undefined;
    }
    if (inView) this.#waitingInView.add(id);
    else this.#waitingInView.delete(id);
    const places = this.#isRefused ? 1 : this.#most;
    if (this.#deps.now() < this.#pausedUntil || this.#loading.size >= places || (!inView && this.#waitingInView.size > 0)) return undefined;
    this.#waitingInView.delete(id);
    this.#loading.set(id, url);
    return url;
  }

  /** The picture has nothing to load from now (its record is being read): it waits for nobody. */
  idle(id: string): void {
    this.#waitingInView.delete(id);
  }

  isBroken(id: string): boolean {
    return this.#pictures.get(id)?.broken !== undefined;
  }

  loaded(id: string): void {
    if (!this.#loading.delete(id)) return;
    this.#isRefused = false;
    this.#drawn.add(id);
    const picture = this.#pictures.get(id);
    if (picture) Object.assign(picture, { refusals: 0, failures: 0, restUntil: 0, broken: undefined });
    this.#deps.changed();
  }

  failed(id: string): void {
    const url = this.#loading.get(id);
    if (url === undefined) return;
    const picture = this.#entry(id);
    if (picture.bytes) {
      // The bytes arrived and still drew nothing: they are no picture this browser draws.
      this.#loading.delete(id);
      this.#deps.forget(picture.bytes);
      picture.bytes = undefined;
      picture.broken = 'gone';
      this.#deps.changed();
      return;
    }
    void this.#probe(id, url);
  }

  /** The picture left the stage: its place is free, and what it waited out is forgotten. */
  left(id: string): void {
    this.#waitingInView.delete(id);
    const picture = this.#pictures.get(id);
    if (picture?.bytes) this.#deps.forget(picture.bytes);
    this.#pictures.delete(id);
    if (this.#loading.delete(id)) this.#deps.changed();
  }

  /** The board was left: nothing waits for it any more. */
  clear(): void {
    for (const picture of this.#pictures.values()) if (picture.bytes) this.#deps.forget(picture.bytes);
    this.#pictures.clear();
    this.#waitingInView.clear();
    this.#loading.clear();
    this.#pausedUntil = 0;
    this.#isRefused = false;
  }

  #entry(id: string): Picture {
    let picture = this.#pictures.get(id);
    if (!picture) this.#pictures.set(id, (picture = { refusals: 0, failures: 0, restUntil: 0 }));
    return picture;
  }

  async #probe(id: string, url: string): Promise<void> {
    let answer: Probe;
    try {
      answer = await this.#deps.probe(id, url);
    } catch {
      answer = { kind: 'failed' };
    }
    if (this.#loading.get(id) !== url) {
      if (answer.kind === 'bytes') this.#deps.forget(answer.url);
      return;
    }
    const picture = this.#entry(id);
    if (answer.kind === 'bytes') {
      // It keeps its place and is drawn from the bytes read.
      this.#isRefused = false;
      picture.bytes = answer.url;
      this.#deps.changed();
      return;
    }
    this.#loading.delete(id);
    if (answer.kind === 'gone') picture.broken = 'gone';
    else {
      const refused = answer.kind === 'refused';
      const count = refused ? (picture.refusals += 1) : (picture.failures += 1);
      const rest = restAfter(count, answer.kind === 'refused' ? answer.retryAfterMs : undefined);
      if (!refused && picture.failures >= FAILURES_BEFORE_BROKEN) picture.broken = 'failing';
      if (answer.kind === 'refused') {
        const pause = Math.min(LONGEST_REST_MS, Math.max(FIRST_REST_MS, answer.retryAfterMs ?? FIRST_REST_MS));
        this.#isRefused = true;
        this.#pausedUntil = Math.max(this.#pausedUntil, this.#deps.now() + pause);
        this.#deps.after(pause, () => this.#deps.changed());
      }
      picture.restUntil = this.#deps.now() + rest;
      this.#deps.after(rest, () => this.#deps.changed());
    }
    this.#deps.changed();
  }
}
