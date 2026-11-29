// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The workspace's levels in their rank order, as the level editor reads them: a level's name in
 * the reader's language, which shapes a new level may take at a position, which moves keep the
 * shape order, which levels may stand directly below, and a refusal's level keys as names (P-12;
 * contract F-1). Shapes only get smaller downwards - Work, Part, Step (rule L-2) -, so every
 * answer here is the order of `SHAPES`. Pure, so the editor and its tests share it.
 */

import type { Level } from '@hubtask/sync-engine';

type Translate = (code: string, params?: Record<string, string>) => string;

export const SHAPES = ['TASK', 'WORK_PACKAGE', 'ACTIVITY'] as const;

const rankOf = (shape: string): number => SHAPES.indexOf(shape as (typeof SHAPES)[number]);

/** The level's name for this reader: their language's, the name given, or the system word. */
export function levelLabel(level: Level, language: string, t: Translate): string {
  const translated = level.translations?.[language]?.name?.trim();
  if (translated) return translated;
  const named = level.name?.trim();
  if (named) return named;
  return t('app.item.type_name', { type: level.shape });
}

/** The shapes a level inserted at `position` of the rank order may take. */
export function shapesAt(levels: readonly Level[], position: number): string[] {
  const above = levels[position - 1];
  const below = levels[position];
  const lowest = above ? rankOf(above.shape) : 0;
  const highest = below ? rankOf(below.shape) : SHAPES.length - 1;
  return SHAPES.filter((shape) => rankOf(shape) >= lowest && rankOf(shape) <= highest);
}

/**
 * Whether the level may change places with its neighbour: only one of its own shape, since
 * passing a level of another shape breaks the shape order, and a system level moves only within
 * its shape anyway (`levels.system_rank`).
 */
export function canSwap(levels: readonly Level[], key: string, by: -1 | 1): boolean {
  const index = levels.findIndex((each) => each.key === key);
  const neighbour = levels[index + by];
  return index >= 0 && neighbour !== undefined && neighbour.shape === levels[index]?.shape;
}

/** The levels that may stand directly below: ranked lower and carrying no more; none below a step. */
export function childChoices(levels: readonly Level[], key: string): readonly Level[] {
  const index = levels.findIndex((each) => each.key === key);
  const level = levels[index];
  if (!level || level.shape === 'ACTIVITY') return [];
  return levels.slice(index + 1).filter((each) => rankOf(each.shape) >= rankOf(level.shape));
}

const LEVEL_PARAMS = ['level', 'child_level', 'parent_level'] as const;

/** A refusal's parameters with each level key it names replaced by that level's name. */
export function namedParams(
  params: Record<string, string>,
  levels: readonly Level[],
  language: string,
  t: Translate,
): Record<string, string> {
  const out = { ...params };
  for (const name of LEVEL_PARAMS) {
    const level = levels.find((each) => each.key === params[name]);
    if (level) out[name] = levelLabel(level, language, t);
  }
  return out;
}

/** Hubtask's own three in the colours the scenes give them, where no type on them says another. */
const SYSTEM_COLOURS: Readonly<Record<string, string>> = { TASK: 'blue', WORK_PACKAGE: 'teal', ACTIVITY: 'slate' };

/**
 * The label colour a level is drawn in. A level carries no colour of its own (choice 461): it
 * wears the colour of the first type on it, as Story wears its type's green; else Hubtask's own
 * level its shape's colour, and any other the colour its key picks from the palette, so it is the
 * same on every screen.
 */
export function levelColour(
  level: Pick<Level, 'key' | 'shape' | 'system'>,
  types: readonly { color_token: string; position: number }[],
  palette: readonly string[],
): string {
  const first = [...types].filter((each) => each.color_token.trim() !== '').sort((a, b) => a.position - b.position)[0];
  if (first) return first.color_token.replace(/^label\./, '');
  if (level.system) return SYSTEM_COLOURS[level.shape] ?? 'slate';
  let sum = 0;
  for (const char of level.key) sum = (sum * 31 + char.charCodeAt(0)) % 9973;
  return palette[sum % palette.length] ?? 'slate';
}
