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
