// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The reader's pages to review, kept true when somebody else changes a page, at a bounded cost.
 *
 * The count stands on the hub list, and a page's record does not say whether it moved: it carries
 * the page as it stands after the write, or nothing where the page is restricted. A body somebody
 * is typing records one every few seconds, to every open client of the workspace, so the records
 * are gathered and the hub list is read once per interval, at its end.
 * The reader's own writes name the hub list themselves and wait for nothing.
 */

import type { ChangeRecord } from '@hubtask/sync-engine';

/**
 * How long another person's page changes are gathered before the hub list is read again: at most
 * two reads a minute for each open client, out of the 3,000 requests a minute a workspace has. A
 * review runs out by the day, so half a minute is soon enough for its count.
 */
export const REVIEW_COUNT_MS = 30_000;

export class ReviewCount {
  readonly #read: () => void;
  #timer: ReturnType<typeof setTimeout> | undefined;

  constructor(read: () => void) {
    this.#read = read;
  }

  /** Told of every change record; the first page record starts the interval, its end reads. */
  note(record: ChangeRecord): void {
    if (record.entity !== 'page') return;
    this.#timer ??= setTimeout(() => {
      this.#timer = undefined;
      this.#read();
    }, REVIEW_COUNT_MS);
  }

  stop(): void {
    clearTimeout(this.#timer);
    this.#timer = undefined;
  }
}
