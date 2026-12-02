// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The running of an upload act, apart from the screen (`specification-client.md` §8.4): a PDF's
 * pages drawn one after the other while at most two upload, and the uploads placed on the board one
 * after the other. Drawing, uploading and placing are handed in, so each cancel and each failure is
 * tested at every point without a browser.
 */

/** How an act ended: what it made, the first failure, or a cancel. */
export type Outcome<T> = { readonly done: T } | { readonly failed: unknown } | { readonly cancelled: true };

/** A page drawn, ready to upload. */
export interface Drawn {
  readonly width: number;
  readonly height: number;
}

/** A page up: its upload and its picture's size. */
export interface PageUp {
  readonly mediaId: string;
  readonly width: number;
  readonly height: number;
}

/** Pages are uploaded at most two at a time while the next is drawn (§8.4). */
export const PAGE_UPLOADS = 2;

/**
 * Draws pages 1 to `count` one after the other and uploads each while the next is drawn, `most` at
 * once. The first failure, of a draw or an upload, aborts the uploads still running; a cancel
 * (`signal`) stops before the next draw and the next upload. Every exit waits for the uploads it
 * started to settle, so nothing runs on after the answer.
 */
export async function uploadPages<D extends Drawn>(
  count: number,
  draw: (n: number) => Promise<D>,
  upload: (drawn: D, n: number, signal: AbortSignal) => Promise<string>,
  signal: AbortSignal,
  onUp: () => void = () => {},
  most = PAGE_UPLOADS,
): Promise<Outcome<PageUp[]>> {
  if (signal.aborted) return { cancelled: true };
  const inner = new AbortController();
  const stop = () => inner.abort();
  signal.addEventListener('abort', stop, { once: true });
  const pages: PageUp[] = [];
  const running = new Set<Promise<void>>();
  let failure: { readonly error: unknown } | undefined;
  const fail = (error: unknown) => {
    if (!failure && !signal.aborted) failure = { error };
    inner.abort();
  };
  try {
    for (let n = 1; n <= count && !inner.signal.aborted; n += 1) {
      let drawn: D;
      try {
        drawn = await draw(n);
      } catch (error) {
        fail(error);
        break;
      }
      while (running.size >= most && !inner.signal.aborted) await Promise.race(running);
      if (inner.signal.aborted) break;
      const at = n - 1;
      const up: Promise<void> = upload(drawn, n, inner.signal)
        .then((mediaId) => {
          if (inner.signal.aborted) return;
          pages[at] = { mediaId, width: drawn.width, height: drawn.height };
          onUp();
        }, fail)
        .finally(() => running.delete(up));
      running.add(up);
    }
    // Every upload's promise has its handler, so this never rejects.
    await Promise.all(running);
  } finally {
    signal.removeEventListener('abort', stop);
  }
  if (signal.aborted) return { cancelled: true };
  if (failure) return { failed: failure.error };
  return { done: pages };
}

/**
 * Places uploads on the board one after the other, the signal read before each: a cancel places
 * nothing further. Answers how many were placed with the outcome, since each placement is kept by the
 * server.
 */
export async function placeAll(
  ids: readonly string[], place: (id: string) => Promise<unknown>, signal: AbortSignal,
): Promise<Outcome<number> & { readonly placed: number }> {
  let placed = 0;
  for (const id of ids) {
    if (signal.aborted) return { cancelled: true, placed };
    try {
      await place(id);
    } catch (error) {
      return { failed: error, placed };
    }
    placed += 1;
  }
  if (signal.aborted) return { cancelled: true, placed };
  return { done: placed, placed };
}

/**
 * An act's uploads to place, holding how many are placed (§8.4): run again after a failure, it
 * starts at the first one not placed. The server counts a placing for as long as the board lives,
 * so what it took is never sent again, and nothing that is up is uploaded again.
 */
export class Placing {
  readonly #ids: readonly string[];
  #placed = 0;

  constructor(ids: readonly string[]) {
    this.#ids = ids;
  }

  /** How many of the act's uploads the board holds. */
  get placed(): number {
    return this.#placed;
  }

  async run(place: (id: string) => Promise<unknown>, signal: AbortSignal): Promise<Outcome<number> & { readonly placed: number }> {
    const outcome = await placeAll(this.#ids.slice(this.#placed), place, signal);
    this.#placed += outcome.placed;
    return outcome;
  }
}
