// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A search's hit for a board's words opens the board on them (`specification-client.md` §12.4):
 * the search answers the board and a passage, not the object, so the board opens find on the board
 * with the word the passage marks, which shows and rings the first hit. The word is handed over in
 * the tab's `sessionStorage`, where the search's own words live (`searchhandle.ts`), and never in
 * the address: a search's words are content (`security.md` §9). Not in memory alone: a navigation
 * may load the page anew when a newer release is due (`release.ts`). The hit's side is
 * `findhit.ts`: this module stays out of the whiteboard package, since the app's frame reads it.
 */

import { keyFor } from '../data/searchhandle.ts';

/** Under the search's own prefix, so sign-out clears it with the search's words. Not a handle. */
const KEY = keyFor('find-asked');

function read(): { board: string; words: string } | undefined {
  try {
    const kept: unknown = JSON.parse(sessionStorage.getItem(KEY) ?? 'null');
    const it = kept as { board?: unknown; words?: unknown } | null;
    return it && typeof it.board === 'string' && typeof it.words === 'string' ? { board: it.board, words: it.words } : undefined;
  } catch {
    return undefined;
  }
}

function write(asked: { board: string; words: string } | undefined): void {
  try {
    if (asked) sessionStorage.setItem(KEY, JSON.stringify(asked));
    else sessionStorage.removeItem(KEY);
  } catch {
    // Storage refused: the board opens without find, as any other way opens it.
  }
}

/** Hands the words to the board a hit opens; none clears what an earlier hit handed over. */
export function handFind(asked: { board: string; words: string } | undefined): void {
  write(asked);
}

/**
 * The words asked for this board; a board opened another way asks nothing. They stay until
 * `findDone`: a board's screen may be made twice while it opens. Another board opened first lets
 * them go: the hit was not followed.
 */
export function takeFind(board: string): string | undefined {
  const asked = read();
  if (asked && asked.board !== board) write(undefined);
  return asked?.board === board ? asked.words : undefined;
}

/**
 * A route that does not open the board asked for lets the words go: the hit was not followed, and
 * a later opening of that board is not the hit's. The page loaded anew on the board keeps them.
 */
export function routeChanged(route: { readonly name: string | null; readonly params: Readonly<Record<string, string>> }): void {
  const asked = read();
  if (asked && !(route.name === 'whiteboard' && route.params['id'] === asked.board)) write(undefined);
}

/** The board opened on the words asked: a later opening asks nothing. */
export function findDone(): void {
  write(undefined);
}
