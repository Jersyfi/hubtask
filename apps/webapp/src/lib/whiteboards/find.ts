// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * Find on the board (`specification-client.md` §12.4): the objects whose words hold what is typed,
 * in reading order. The words are those `specification.md` §3.2 gathers for search - every
 * object's `text` with its marks removed (a caption, a connector's label and a frame's name are
 * such a text) and every table cell - never a comment, a card's title, a file's name or the
 * covered words of others (§10.2). Pure, so the rule is tested without a screen.
 */

import { gridOf, plainOf, type ChipName, type Element } from '@hubtask/whiteboard';

import { readingOrder } from './list.ts';

/** One hit: an object, or one cell of a table. */
export interface FindHit {
  id: string;
  cell?: { row: number; col: number };
}

/**
 * Words compared as `localeCompare` compares at base sensitivity: case and accents folded, so
 * "uber" finds "Über" and "STRASSE" finds "Straße".
 */
export function fold(words: string): string {
  return words.normalize('NFD').replace(/\p{M}+/gu, '').toLocaleLowerCase().replace(/ß/gu, 'ss');
}

/** The words typed, folded, each of which a hit holds; none where nothing but spaces is typed. */
export function termsOf(typed: string): string[] {
  return fold(typed).split(/\s+/u).filter(Boolean);
}

const holdsAll = (words: string, terms: readonly string[]) => {
  const folded = fold(words);
  return terms.every((term) => folded.includes(term));
};

/**
 * The hits for the words typed: each object whose words hold every word typed, in reading order,
 * a table by each of its cells that does, row by row. `covered` are the objects whose words this
 * person does not see.
 */
export function findOnBoard(elements: readonly Element[], typed: string, covered: ReadonlySet<string>, chipName?: ChipName): FindHit[] {
  const terms = termsOf(typed);
  if (terms.length === 0) return [];
  const hits: FindHit[] = [];
  const shown = elements.filter((e) => !covered.has(e.id) && ((typeof e.text === 'string' && e.text !== '') || e.kind === 'TABLE'));
  for (const e of readingOrder(shown)) {
    if (typeof e.text === 'string' && e.text !== '' && holdsAll(plainOf(e.text, chipName), terms)) hits.push({ id: e.id });
    if (e.kind !== 'TABLE') continue;
    gridOf(e).forEach((row, r) => row.forEach((value, c) => {
      if (value !== '' && holdsAll(plainOf(value, chipName, true), terms)) hits.push({ id: e.id, cell: { row: r, col: c } });
    }));
  }
  return hits;
}

/** The hit after (or before) the one at `at`, round the ends. */
export function nextHit(at: number, count: number, back = false): number {
  if (count === 0) return 0;
  return ((at + (back ? -1 : 1)) % count + count) % count;
}
