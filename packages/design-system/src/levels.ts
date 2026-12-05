// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The marks of a level, out where they can be tested (design-system.md §4, wave 3: LevelChip).

import { labelTokens, type LabelToken } from '../dist/tokens.ts';

/** How a shape is drawn: a filled square, a half-filled one, a ring. */
export type ShapeMark = 'whole' | 'half' | 'ring';

const MARKS: Readonly<Record<string, ShapeMark>> = { TASK: 'whole', WORK_PACKAGE: 'half', ACTIVITY: 'ring' };

/**
 * The mark of one of the three shapes a level stands on (domain-model.md §3.4). A shape this
 * client has not heard of is still a level, so it gets the top shape's mark rather than none.
 */
export function shapeMark(shape: string): ShapeMark {
  return MARKS[shape] ?? 'whole';
}

/** One of the ten label tokens, or slate: a colour this build does not know still paints a pair. */
export function labelTokenOr(token: string | undefined): LabelToken {
  return token !== undefined && (labelTokens as readonly string[]).includes(token) ? (token as LabelToken) : 'slate';
}

/** What a parent chip shows: a parent, one the reader may not read, or none at all. */
export type ParentVariant = 'parent' | 'not-available' | 'none';

/**
 * Where a parent chip leads. Only a parent the reader may read is a link: *Not available* says
 * nothing more than that one exists (UC-WRK-48), so neither a link nor an id reaches the page.
 */
export function parentLink(variant: ParentVariant, href: string | undefined): string | undefined {
  return variant === 'parent' ? href : undefined;
}

/** A bar's fill and whether it is drawn as done. */
export interface Progress {
  readonly percent: number;
  readonly isDone: boolean;
}

/**
 * How far a parent is, from the counts the server answered for this reader (UC-WRK-48 check 3).
 * A parent with no children is at nothing and not done: nothing to finish is not finished.
 */
export function progressOf(done: number, total: number): Progress {
  if (total <= 0) return { percent: 0, isDone: false };
  return { percent: Math.round((done / total) * 100), isDone: done === total };
}

/** A card's progress: none at all for an entry without children, where a head says *0 of 0*. */
export function cardProgressOf(done: number | undefined, total: number | undefined): Progress | undefined {
  return done === undefined || total === undefined || total <= 0 ? undefined : progressOf(done, total);
}

/** The most rungs a ladder holds: a breakdown has one to eight levels (L-1). */
export const LADDER_MAX = 8;

/** Whether a ladder of `count` rungs takes one more. */
export function canAddRung(count: number): boolean {
  return count < LADDER_MAX;
}

/** Whether a level of this shape may be the level in the columns: the work shape only. */
export function isBoardShape(shape: string): boolean {
  return shape === 'TASK';
}
