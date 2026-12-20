// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A board's background (UC-CNV-01 check 32): the pattern everyone sees behind the objects, kept
 * in the live document's map `board` while people draw and saved with the objects
 * (`specification-client.md` §17.2). The undo manager tracks the objects' map alone, so a change
 * of it is no undo step. No picture of the board draws it.
 */

import type * as Y from 'yjs';

export type Background = 'DOTS' | 'LINES' | 'NONE';

export const BACKGROUNDS: readonly Background[] = ['DOTS', 'LINES', 'NONE'];

export function isBackground(value: unknown): value is Background {
  return BACKGROUNDS.includes(value as Background);
}

const BOARD = 'board';
const KEY = 'background';

/** The board's own members in its live document, beside its objects. */
const boardMap = (doc: Y.Doc) => doc.getMap<unknown>(BOARD);

/** The background the live document holds, or none. */
export function backgroundIn(doc: Y.Doc): Background | undefined {
  const value = boardMap(doc).get(KEY);
  return isBackground(value) ? value : undefined;
}

export function setBackground(doc: Y.Doc, value: Background): void {
  boardMap(doc).set(KEY, value);
}

/** Calls `changed` at each change of the map `board`; answers the stop. */
export function observeBackground(doc: Y.Doc, changed: () => void): () => void {
  const map = boardMap(doc);
  map.observe(changed);
  return () => map.unobserve(changed);
}

/** What the board draws: the live document's value, else the read's, else dots (a read of an older server). */
export function drawnBackground(live: Background | undefined, read: unknown): Background {
  return live ?? (isBackground(read) ? read : 'DOTS');
}

/**
 * A board's colour (UC-CNV-01 check 36): one hue for everyone, each person seeing its light or dark
 * tone, kept beside the background under its own key and saved with it. No undo step either.
 */
export type BackgroundColor = 'DEFAULT' | 'AMBER' | 'BLUE' | 'GREEN' | 'VIOLET';

export const BACKGROUND_COLORS: readonly BackgroundColor[] = ['DEFAULT', 'AMBER', 'BLUE', 'GREEN', 'VIOLET'];

export function isBackgroundColor(value: unknown): value is BackgroundColor {
  return BACKGROUND_COLORS.includes(value as BackgroundColor);
}

const COLOR_KEY = 'background_color';

/** The colour the live document holds, or none. */
export function backgroundColorIn(doc: Y.Doc): BackgroundColor | undefined {
  const value = boardMap(doc).get(COLOR_KEY);
  return isBackgroundColor(value) ? value : undefined;
}

export function setBackgroundColor(doc: Y.Doc, value: BackgroundColor): void {
  boardMap(doc).set(COLOR_KEY, value);
}

/** What the board draws: the live document's colour, else the read's, else the default. */
export function drawnBackgroundColor(live: BackgroundColor | undefined, read: unknown): BackgroundColor {
  return live ?? (isBackgroundColor(read) ? read : 'DEFAULT');
}

/**
 * Under this many screen pixels a step is too dense to draw, and every fifth is drawn. A threshold
 * read against the zoom, not a drawn size, so no token.
 */
const LEAST_STEP_PX = 10;
const THINNED = 5;

/** The pattern's step at a zoom, in board units: every fifth step where one is under the least screen pixels. */
export function patternStep(zoom: number, step: number): number {
  return step * zoom >= LEAST_STEP_PX ? step : step * THINNED;
}
