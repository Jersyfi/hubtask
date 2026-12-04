// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * An import's report as the pane keeps it until it is closed (`specification-client.md` §9.1).
 * A board made of a file opens in a new screen, so its report is handed to that board's store
 * through here, in the tab's session storage.
 */

import type { Report, Target } from './flow.ts';

export interface Imported {
  /** The file's name, as the pane's heading names it. */
  name: string;
  /** When it came in, as an ISO moment. */
  at: string;
  target: Target;
  report: Report;
  /** The objects put, by their identifiers on the board: what *Take back* removes. */
  ids: readonly string[];
  /** Pictures and files the board could not hold as its own; they draw as their place. */
  unplaced: number;
}

/** Where a report waits for its board: a newer release turns the next navigation into a page load. */
const keyOf = (boardId: string) => `hubtask.whiteboard.import.${boardId}`;
const store = (): Storage | undefined => (typeof sessionStorage === 'undefined' ? undefined : sessionStorage);

/** Kept for the board a file was made into, until its report's pane is closed. */
export function handTo(boardId: string, imported: Imported): void {
  try {
    store()?.setItem(keyOf(boardId), JSON.stringify(imported));
  } catch {
    // A full or refused storage loses the report's pane, never the board.
  }
}

/**
 * The report handed to a board, kept until its pane is closed: the board's screen may be made more
 * than once as it opens, and the navigation to it may be a page load (`frame/release.ts`).
 */
export function handedTo(boardId: string): Imported | undefined {
  try {
    const kept = store()?.getItem(keyOf(boardId));
    return kept ? (JSON.parse(kept) as Imported) : undefined;
  } catch {
    return undefined;
  }
}

/** The report's pane was closed: the board opens without it again. */
export function forgetHanded(boardId: string): void {
  try {
    store()?.removeItem(keyOf(boardId));
  } catch {
    // Nothing kept, nothing to forget.
  }
}
