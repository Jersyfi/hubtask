// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * An import's report as the pane keeps it until it is closed (`specification-client.md` §9.1).
 * A board made of a file opens in a new screen, so its report is handed to that board's store
 * through here, in the tab's session storage; a file brought onto an open board hands its report
 * the same way, so a page load shows the latest.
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
  /** A new board's put, not yet said by a toast on that board. */
  isUnsaid?: boolean;
}

/**
 * Where a report waits for its board: a newer release turns the next navigation into a page load.
 * Keyed by the account that brought the file in - account ids are unique across workspaces - so
 * another person signing in on this tab never sees it; sign-out removes every one.
 */
const PREFIX = 'hubtask.whiteboard.import.';
const keyOf = (accountId: string, boardId: string) => `${PREFIX}${accountId}.${boardId}`;
const store = (): Storage | undefined => (typeof sessionStorage === 'undefined' ? undefined : sessionStorage);

/** Kept for the board a file was made into, for the account that made it, until its report's pane is closed. */
export function handTo(accountId: string | undefined, boardId: string, imported: Imported): void {
  if (!accountId) return;
  try {
    store()?.setItem(keyOf(accountId, boardId), JSON.stringify(imported));
  } catch {
    // A full or refused storage loses the report's pane, never the board.
  }
}

/**
 * The report handed to a board for this account, kept until its pane is closed: the board's screen
 * may be made more than once as it opens, and the navigation to it may be a page load
 * (`frame/release.ts`).
 */
export function handedTo(accountId: string | undefined, boardId: string): Imported | undefined {
  if (!accountId) return undefined;
  try {
    const kept = store()?.getItem(keyOf(accountId, boardId));
    return kept ? (JSON.parse(kept) as Imported) : undefined;
  } catch {
    return undefined;
  }
}

/** The report's pane was closed: the board opens without it again. */
export function forgetHanded(accountId: string | undefined, boardId: string): void {
  if (!accountId) return;
  try {
    store()?.removeItem(keyOf(accountId, boardId));
  } catch {
    // Nothing kept, nothing to forget.
  }
}

/** At sign-out: every report waiting in this tab, whoever brought it in. */
export function forgetAllHanded(): void {
  try {
    const kept = store();
    if (!kept) return;
    const keys = Array.from({ length: kept.length }, (_, i) => kept.key(i)).filter((key): key is string => key?.startsWith(PREFIX) ?? false);
    for (const key of keys) kept.removeItem(key);
  } catch {
    // Nothing kept, nothing to forget.
  }
}
