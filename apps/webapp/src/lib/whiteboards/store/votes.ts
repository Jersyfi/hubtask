// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/** What the session's pane lists of a vote, pure so a test reads it without a screen. */

import type { Element } from '@hubtask/whiteboard';

/** How many results the session's pane lists. */
export const RESULTS_SHOWN = 10;

/**
 * The objects with the most votes, most first as the counts come, at most `RESULTS_SHOWN`; a
 * count for an object no longer on the board is left out, after the cut.
 */
export function topResults(
  counts: ReadonlyMap<string, number>, byId: ReadonlyMap<string, Element>,
): { id: string; count: number; element: Element }[] {
  return [...counts].slice(0, RESULTS_SHOWN).flatMap(([id, count]) => {
    const element = byId.get(id);
    return element ? [{ id, count, element }] : [];
  });
}

/**
 * How many may vote, said as "5 of 7 voted": the writers here, this person among them where they
 * write; never fewer than have voted, since one who voted may have left.
 */
export function eligibleVoters(voters: number, writersHere: number): number {
  return Math.max(voters, writersHere);
}

/** The objects ringed at the end of a vote: those with the most votes, none where nobody voted. */
export function mostVoted(counts: ReadonlyMap<string, number>): Set<string> {
  const most = Math.max(0, ...counts.values());
  return new Set(most > 0 ? [...counts].filter(([, count]) => count === most).map(([id]) => id) : []);
}

/**
 * An object's words cut to a few, for a line that names it: at most `WORDS_SHOWN` characters, cut
 * after a whole word where one ends within them, and an ellipsis.
 */
export const WORDS_SHOWN = 24;
export function shortWords(words: string): string {
  const one = words.replace(/\s+/gu, ' ').trim();
  if (one.length <= WORDS_SHOWN) return one;
  const space = one.lastIndexOf(' ', WORDS_SHOWN);
  return `${(space > 0 ? one.slice(0, space) : one.slice(0, WORDS_SHOWN)).trimEnd()} …`;
}

/**
 * How many objects still on the board share the most votes: one names its words, more are a tie
 * the line names as such. A removed object is left out, as the line's words leave it out.
 */
export function sharingTheMost(counts: ReadonlyMap<string, number>, byId: ReadonlyMap<string, Element>): number {
  return mostVoted(new Map([...counts].filter(([id]) => byId.has(id)))).size;
}
