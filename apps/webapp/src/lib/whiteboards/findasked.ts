// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A search's hit for a board's words opens the board on them (`specification-client.md` §12.4):
 * the search answers the board and a passage, not the object, so the board opens find on the board
 * with the word the passage marks, which shows and rings the first hit. The word is handed over in
 * memory, never in the address: a search's words are content (`security.md` §9).
 */

import { plainOf } from '@hubtask/whiteboard';

let asked: { board: string; words: string } | undefined;

/** The first word a board's passage marks, its Markdown's marks left out; none where it marks none. */
export function markedWord(snippet: string | null | undefined): string | undefined {
  const word = /«([^»]*)»/u.exec(plainOf(snippet ?? ''))?.[1]?.trim();
  return word ? word : undefined;
}

/** Asks the board a hit opens to find the word its passage marks. A hit without a passage asks nothing. */
export function askFind(hit: { kind: string; id: string; snippet?: string | null }): void {
  const words = hit.kind === 'WHITEBOARD' ? markedWord(hit.snippet) : undefined;
  asked = words ? { board: hit.id, words } : undefined;
}

/** The words asked for this board, once: a board opened another way asks nothing. */
export function takeFind(board: string): string | undefined {
  const words = asked?.board === board ? asked.words : undefined;
  asked = undefined;
  return words;
}
