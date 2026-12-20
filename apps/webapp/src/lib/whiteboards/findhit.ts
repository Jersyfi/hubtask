// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A search's hit for a board's words hands the word its passage marks to the board it opens
// (`findasked.ts`).

import { plainOf } from '@hubtask/whiteboard';

import { handFind } from './findasked.ts';

/** The first word a board's passage marks, its Markdown's marks left out; none where it marks none. */
export function markedWord(snippet: string | null | undefined): string | undefined {
  const word = /«([^»]*)»/u.exec(plainOf(snippet ?? ''))?.[1]?.trim();
  return word ? word : undefined;
}

/** Asks the board a hit opens to find the word its passage marks. A hit without a passage asks nothing. */
export function askFind(hit: { kind: string; id: string; snippet?: string | null }): void {
  const words = hit.kind === 'WHITEBOARD' ? markedWord(hit.snippet) : undefined;
  handFind(words ? { board: hit.id, words } : undefined);
}
