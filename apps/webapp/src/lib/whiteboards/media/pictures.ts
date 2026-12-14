// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Which of a board's pictures load now, and what follows when one does not.
 *
 * A few load at a time, those in the view before those beside it. A place is given before the
 * picture's address is known: its record is read then, so an address is minted only for a picture
 * about to load and is used before it expires. A drawn picture keeps the address it was drawn from.
 *
 * A refusal of too many at once is about the budget every download of the address shares, not
 * about the picture. After one, no picture loads before the answer's time, and then one at a time
 * through the read that carries a status, one per that time: each such read spends what the budget
 * gained meanwhile, and no picture element is sent where it would only be refused. Every tenth
 * picture drawn so is followed by one tried at once; drawn too, the budget is back and four load
 * again. A picture element that fails while a refusal is that recent is taken for one more.
 *
 * Any other failure is read once more where the answer can be read: a picture that is gone, or
 * bytes that are no picture, is the broken state; a server failing again and again is the broken
 * state too, still tried after each rest. A picture that leaves the stage forgets all of it but the
 * bytes it read, which it keeps until the board is left.
 */

import { spreadAbove } from '@hubtask/sync-engine';

import { PICTURE_TYPES } from './place.ts';

/** How many pictures of a board load at once: each is a request the browser makes. */
export const LOADS_AT_ONCE = 4;

/** The first rest after a refusal or failure that names no time, doubled with each after it. */
export const FIRST_REST_MS = 1000;

/** No rest is longer: a picture on the stage is tried again at least once a minute. */
export const LONGEST_REST_MS = 60_000;

/** How many failures of the server in a row before a picture says it cannot be shown. */
export const FAILURES_BEFORE_BROKEN = 3;

/** After this many pictures drawn one per pause, the next is tried at once. */
export const PACED_BEFORE_TRIAL = 10;

/** What the read of a picture's bytes found. */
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
  /** The picture has a place and no address that still opens: its record is read, then `arrived`. */
  read(id: string): void;
  /** Something a picture is drawn from changed: every picture asks again. */
  changed(): void;
  forget(url: string): void;
}

/** Whether bytes read are of a type a board's picture is stored as, the only ones drawn from them. */
export function isPictureType(type: string): boolean {
  return PICTURE_TYPES.has((type.split(';')[0] ?? '').trim().toLowerCase());
}

/**
 * Who draws a board's pictures now: the stage of a board, or the boards a page embeds. Each holds
 * what they share while it is drawn; it is given up when the last of them is left, so that one
 * leaving never takes what another still draws.
 */
export function boardHolders(lastLeft: () => void): () => () => void {
  let held = 0;
  return () => {
    held += 1;
    let isHeld = true;
    return () => {
      if (!isHeld) return;
      isHeld = false;
      held -= 1;
      if (held === 0) lastLeft();
    };
  };
}

/** The rest after the `count`th refusal or failure: the answer's time where it names one, capped. */
export function restAfter(count: number, retryAfterMs?: number): number {
  const asked = retryAfterMs ?? FIRST_REST_MS * 2 ** Math.max(0, count - 1);
  return Math.min(LONGEST_REST_MS, Math.max(FIRST_REST_MS, asked));
}

interface Picture {
  failures: number;
  restUntil: number;
  broken?: 'gone' | 'failing';
  bytes?: string;
}

interface Place {
  /** Where it loads from; none while its record is read. */
  url?: string;
  /** It loads through the read that carries a status, not a picture element. */
  readonly isRead: boolean;
  /** It was given its place when a pause ended. */
  readonly afterPause: boolean;
}

export class PictureQueue {
  readonly #deps: PictureQueueDeps;
  readonly #most: number;
  readonly #places = new Map<string, Place>();
  /** Drawn, and what from: it keeps that address while it stays on the stage. */
  readonly #drawn = new Map<string, string>();
  readonly #pictures = new Map<string, Picture>();
  /** In the view, asked and not let load for want of a place: these go first. */
  readonly #waitingInView = new Set<string>();
  #pausedUntil = 0;
  /** Since a refusal: one at a time, through the read, one per pause. */
  #isCareful = false;
  #refusals = 0;
  /** How long a picture drawn through the read waits for the next: the answer's time, else a second. */
  #pace = FIRST_REST_MS;
  #lastRefusal = Number.NEGATIVE_INFINITY;
  /** The next place is given as a pause ends. */
  #isPaced = false;
  #pacedDrawn = 0;

  constructor(deps: PictureQueueDeps, most = LOADS_AT_ONCE) {
    this.#deps = deps;
    this.#most = most;
  }

  /** How many hold a place now: their record is read, or their bytes load. */
  get inFlight(): number {
    return this.#places.size;
  }

  /**
   * How many reads beside the pictures may go now: none while one holds a place or a pause runs.
   * Since a refusal one, which takes the pause's turn (`readBeside`): the last picture drawn through
   * the read may be the board's last, and nothing else would end the care.
   */
  get readsBeside(): number {
    if (this.#places.size > 0 || this.#deps.now() < this.#pausedUntil) return 0;
    return this.#isCareful ? 1 : this.#most;
  }

  /** A read beside the pictures left; since a refusal it spends the pause's one download. */
  readBeside(): void {
    if (this.#isCareful) this.#waitFor(this.#pace);
  }

  /** What a drawn picture was drawn from, or undefined. */
  drawnFrom(id: string): string | undefined {
    return this.#drawn.get(id);
  }

  /**
   * Where the picture loads from now, or undefined while it waits, rests, has its record read or
   * is broken. `url` is its address, or undefined where it has none that still opens.
   */
  ask(id: string, url: string | undefined, inView: boolean): string | undefined {
    const drawn = this.#drawn.get(id);
    if (drawn !== undefined) return drawn;
    const picture = this.#pictures.get(id);
    const place = this.#places.get(id);
    if (place) return picture?.bytes ?? (place.isRead ? undefined : place.url);
    if (picture?.bytes) {
      // Read before it left the stage: drawn from those bytes, which no download costs.
      this.#places.set(id, { url: picture.bytes, isRead: false, afterPause: false });
      return picture.bytes;
    }
    if (picture?.broken === 'gone' || (picture && this.#deps.now() < picture.restUntil)) {
      this.#waitingInView.delete(id);
      return undefined;
    }
    if (inView) this.#waitingInView.add(id);
    else this.#waitingInView.delete(id);
    const places = this.#isCareful ? 1 : this.#most;
    if (this.#deps.now() < this.#pausedUntil || this.#places.size >= places || (!inView && this.#waitingInView.size > 0)) return undefined;
    this.#waitingInView.delete(id);
    const granted: Place = { url, isRead: this.#isCareful, afterPause: this.#isPaced };
    this.#isPaced = false;
    this.#places.set(id, granted);
    if (url === undefined) this.#deps.read(id);
    else if (granted.isRead) void this.#probe(id, url);
    return granted.isRead ? undefined : url;
  }

  /** The record read for a picture with a place: its address, or none, which frees the place. */
  arrived(id: string, url: string | undefined): void {
    const place = this.#places.get(id);
    if (!place || place.url !== undefined) return;
    if (url === undefined) this.#places.delete(id);
    else {
      place.url = url;
      if (place.isRead) void this.#probe(id, url);
    }
    this.#deps.changed();
  }

  /** The picture has nothing to load from now: it waits for nobody. */
  idle(id: string): void {
    this.#waitingInView.delete(id);
  }

  isBroken(id: string): boolean {
    return this.#pictures.get(id)?.broken !== undefined;
  }

  loaded(id: string): void {
    const place = this.#places.get(id);
    if (!place?.url) return;
    this.#places.delete(id);
    const picture = this.#pictures.get(id);
    this.#drawn.set(id, picture?.bytes ?? place.url);
    if (picture) Object.assign(picture, { failures: 0, restUntil: 0, broken: undefined });
    this.#deps.changed();
  }

  failed(id: string): void {
    if (this.#drawn.delete(id)) {
      // Drawn once, its element made anew, and its address no longer opens: it asks again.
      this.#deps.changed();
      return;
    }
    const place = this.#places.get(id);
    if (!place?.url) return;
    const picture = this.#entry(id);
    if (picture.bytes) {
      // The bytes arrived and still drew nothing: they are no picture this browser draws.
      this.#places.delete(id);
      this.#deps.forget(picture.bytes);
      picture.bytes = undefined;
      picture.broken = 'gone';
      this.#deps.changed();
      return;
    }
    if (this.#deps.now() - this.#lastRefusal < LONGEST_REST_MS) {
      // Refused a moment ago: this is most likely one more, and asking why would be one more too.
      this.#places.delete(id);
      this.#isCareful = true;
      this.#pacedDrawn = 0;
      this.#waitFor(this.#pace);
      this.#deps.changed();
      return;
    }
    void this.#probe(id, place.url);
  }

  /**
   * The picture left the stage: its place is free, and what it waited out is forgotten. A drawn
   * picture keeps its address: drawn again from it, the browser may answer from the picture it
   * holds without a load event, and a place given for it would wait for that event for ever. Bytes
   * read are kept until the board is left: freed now, they would be read again, and another object
   * of the same file may still draw them.
   */
  left(id: string): void {
    this.#waitingInView.delete(id);
    if (!this.#pictures.get(id)?.bytes) this.#pictures.delete(id);
    if (this.#places.delete(id)) this.#deps.changed();
  }

  /** The board was left: nothing waits for it any more. */
  clear(): void {
    for (const picture of this.#pictures.values()) if (picture.bytes) this.#deps.forget(picture.bytes);
    this.#pictures.clear();
    this.#drawn.clear();
    this.#waitingInView.clear();
    this.#places.clear();
    this.#pausedUntil = 0;
    this.#isCareful = false;
    this.#refusals = 0;
    this.#isPaced = false;
    this.#pacedDrawn = 0;
  }

  #entry(id: string): Picture {
    let picture = this.#pictures.get(id);
    if (!picture) this.#pictures.set(id, (picture = { failures: 0, restUntil: 0 }));
    return picture;
  }

  /** No picture loads before the pause ends, and then one at a time through the read. */
  #refused(retryAfterMs?: number): void {
    this.#refusals += 1;
    this.#pace = restAfter(1, retryAfterMs);
    this.#lastRefusal = this.#deps.now();
    this.#isCareful = true;
    this.#pacedDrawn = 0;
    this.#waitFor(restAfter(this.#refusals, retryAfterMs));
  }

  #waitFor(ms: number): void {
    this.#pausedUntil = Math.max(this.#pausedUntil, this.#deps.now() + ms);
    this.#isPaced = true;
    this.#wakeAt(this.#pausedUntil);
  }

  /** Every picture asks again at `at`. A timer may run a moment early by the clock: it waits on. */
  #wakeAt(at: number): void {
    this.#deps.after(Math.max(0, at - this.#deps.now()), () => {
      if (this.#deps.now() < at) this.#wakeAt(at);
      else this.#deps.changed();
    });
  }

  /** A read through that drew bytes: the next waits a pause, or after a few is tried at once. */
  #drewThrough(place: Place): void {
    this.#refusals = 0;
    if (!place.afterPause) {
      // Tried at once and not refused: the budget is back.
      this.#isCareful = false;
      return;
    }
    this.#pacedDrawn += 1;
    if (this.#pacedDrawn >= PACED_BEFORE_TRIAL) this.#pacedDrawn = 0;
    else this.#waitFor(this.#pace);
  }

  async #probe(id: string, url: string): Promise<void> {
    // The place, not its address: one given anew for the same address has a read of its own.
    const started = this.#places.get(id);
    let answer: Probe;
    try {
      answer = await this.#deps.probe(id, url);
    } catch {
      answer = { kind: 'failed' };
    }
    const place = this.#places.get(id);
    if (!place || place !== started || place.url !== url) {
      if (answer.kind === 'bytes') this.#deps.forget(answer.url);
      return;
    }
    const picture = this.#entry(id);
    if (answer.kind === 'bytes') {
      // It keeps its place and is drawn from the bytes read.
      picture.bytes = answer.url;
      if (place.isRead) this.#drewThrough(place);
      this.#deps.changed();
      return;
    }
    this.#places.delete(id);
    if (answer.kind === 'refused') this.#refused(answer.retryAfterMs);
    else if (answer.kind === 'gone') picture.broken = 'gone';
    else {
      picture.failures += 1;
      if (picture.failures >= FAILURES_BEFORE_BROKEN) picture.broken = 'failing';
      picture.restUntil = this.#deps.now() + restAfter(picture.failures);
      this.#wakeAt(picture.restUntil);
    }
    this.#deps.changed();
  }
}

/**
 * How far apart record reads go once the reader's budget refused one: a third of the default
 * refill (600 a minute), so that a board's last record leaves room for the next page's own reads.
 * At half of it, a board opened again right after one of 480 pictures was refused its own read.
 */
export const READ_PACE_MS = 300;

/**
 * When the next record read may leave. Every record read costs the bearer's budget, which the
 * app's own reads share: before a refusal reads go at once; after one, none before the answer's
 * time, and then one per `READ_PACE_MS`, so the budget fills again while a board's pictures are
 * read and the app's next page finds it.
 */
export class ReadPace {
  #restUntil = 0;
  #next = 0;
  #isPaced = false;

  /** How long the read about to leave at `now` waits first; it takes its turn. */
  wait(now: number): number {
    if (!this.#isPaced) return Math.max(0, this.#restUntil - now);
    const at = Math.max(now, this.#restUntil, this.#next);
    this.#next = at + READ_PACE_MS;
    return at - now;
  }

  /** A read was refused 429 at `now`, the `tries`th time in a row for its record. */
  refused(now: number, tries: number, retryAfterMs?: number): void {
    this.#isPaced = true;
    this.#restUntil = Math.max(this.#restUntil, now + restAfter(tries, retryAfterMs));
  }

  /** A new board: its reads go at once again until one is refused. */
  reset(): void {
    this.#restUntil = 0;
    this.#next = 0;
    this.#isPaced = false;
  }
}

/** How often a board's list refused 429 is asked in a row, each after the answer's time. */
export const LIST_TRIES = 6;

/**
 * How long a board's list counts as fresh: a picture of it without an address that opens is read
 * by its own record within that time, and makes the list read again after it. Its addresses last
 * five minutes (`DownloadWindow`), so a list read again sooner would bring the same ones.
 */
export const LIST_FRESH_MS = 60_000;

/** What one read of a page of a board's files answered. */
export type ListAnswer<R> =
  | { readonly kind: 'page'; readonly records: readonly R[]; readonly next?: string | null }
  | { readonly kind: 'refused'; readonly retryAfterMs?: number }
  | { readonly kind: 'failed' };

export interface BoardListsDeps<R> {
  now(): number;
  wait(ms: number): Promise<void>;
  /** A number in [0, 1) that spreads the wait before a list is asked again. */
  random(): number;
  /** Reads one page of the board's files, after `cursor`. */
  readPage(boardId: string, cursor: string | undefined): Promise<ListAnswer<R>>;
  /** A file's record arrived with the list, its address with it. */
  keep(record: R): void;
  /** The lists were read: these waited for one and it did not bring them, so each reads its own record. */
  missed(ids: readonly string[]): void;
}

/**
 * A board's files read with their addresses in a few pages, so no picture of it reads its own
 * record (`GET /whiteboards/{id}/media`). While a list is read, a record asked for waits for it;
 * one the list does not bring is read by itself after it. A list refused 429 is asked again after
 * the answer's time, spread as the sync engine spreads its own (`spreadAbove`) so that tabs refused
 * together do not ask together, a few times: a page's own reads spend the bearer's budget as it
 * loads, and the list lands among them. An address of a listed file that no longer opens reads the list again,
 * not its record, unless the list was read a moment ago.
 */
export class BoardLists<R extends { readonly id: string }> {
  readonly #deps: BoardListsDeps<R>;
  /** Which board's list brought a file. */
  readonly #listedBy = new Map<string, string>();
  readonly #reading = new Map<string, Promise<void>>();
  readonly #readAt = new Map<string, number>();
  /** Asked for while a list was read. */
  readonly #waiting = new Set<string>();
  /** Bumped when the boards are left: a read started before goes on for nobody. */
  #generation = 0;

  constructor(deps: BoardListsDeps<R>) {
    this.#deps = deps;
  }

  /** Whether a list is being read. */
  get isReading(): boolean {
    return this.#reading.size > 0;
  }

  /** Reads the board's list, or joins the read under way; a list read a moment ago is not read again. */
  read(boardId: string): Promise<void> {
    const under = this.#reading.get(boardId);
    if (under) return under;
    if (this.#deps.now() - (this.#readAt.get(boardId) ?? Number.NEGATIVE_INFINITY) < LIST_FRESH_MS) return Promise.resolve();
    const reading = this.#run(boardId, this.#generation);
    this.#reading.set(boardId, reading);
    return reading;
  }

  /**
   * A file's record is wanted: true when a list brings it, and the caller waits for `keep` or
   * `missed`; false when the caller reads the record itself.
   */
  wants(id: string): boolean {
    if (this.isReading) {
      this.#waiting.add(id);
      return true;
    }
    const board = this.#listedBy.get(id);
    if (board === undefined || this.#deps.now() - (this.#readAt.get(board) ?? Number.NEGATIVE_INFINITY) < LIST_FRESH_MS) return false;
    this.#waiting.add(id);
    void this.read(board);
    return true;
  }

  /** The boards were left: nothing read for them is kept, and nothing waits. */
  clear(): void {
    this.#generation += 1;
    this.#listedBy.clear();
    this.#reading.clear();
    this.#readAt.clear();
    this.#waiting.clear();
  }

  async #run(boardId: string, generation: number): Promise<void> {
    let cursor: string | undefined;
    try {
      do {
        let answer = await this.#deps.readPage(boardId, cursor);
        for (let tries = 1; answer.kind === 'refused' && tries < LIST_TRIES; tries += 1) {
          await this.#deps.wait(spreadAbove(restAfter(tries, answer.retryAfterMs), this.#deps.random));
          if (generation !== this.#generation) return;
          answer = await this.#deps.readPage(boardId, cursor);
        }
        if (generation !== this.#generation || answer.kind !== 'page') return;
        for (const record of answer.records) {
          this.#listedBy.set(record.id, boardId);
          this.#waiting.delete(record.id);
          this.#deps.keep(record);
        }
        cursor = answer.next ?? undefined;
      } while (cursor);
    } finally {
      if (generation === this.#generation) {
        this.#reading.delete(boardId);
        this.#readAt.set(boardId, this.#deps.now());
        if (this.#reading.size === 0 && this.#waiting.size > 0) {
          const missed = [...this.#waiting];
          this.#waiting.clear();
          this.#deps.missed(missed);
        }
      }
    }
  }
}
