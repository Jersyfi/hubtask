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
