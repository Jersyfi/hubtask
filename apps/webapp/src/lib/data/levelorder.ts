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

const shipped = (key: string, shape: Level['shape'], icon: string): Level => ({
  key, shape, icon, system: true, name: null, plural_name: null, translations: {}, children: [], standalone: false,
  nests: 0, board: false, hub_id: null, archived: false, version: 0,
});

/** The three levels Hubtask ships, by key, shape and icon: what a list not yet read stands on. */
export const SHIPPED_LEVELS: readonly [Level, Level, Level] = [shipped('task', 'TASK', 'task'), shipped('work_package', 'WORK_PACKAGE', 'work-package'), shipped('activity', 'ACTIVITY', 'activity')];

/**
 * The levels a type of the whole workspace may sit on, in rank order: the workspace's levels in
 * use, a hub's own left out; the shipped three until the list is read.
 */
export function typeLevels(levels: readonly Level[]): readonly Level[] {
  const workspace = levels.filter((level) => level.hub_id === null && !level.archived);
  return workspace.length > 0 ? workspace : SHIPPED_LEVELS;
}

/**
 * What creating a type on the level sends: the level's shape, and its key where the level is the
 * workspace's own. A system level has no row until it is changed, so its key would be refused;
 * a type naming no level is the one its shape's system level lists (the level editor's rule).
 */
export function typeLevel(level: Pick<Level, 'key' | 'shape' | 'system'>): { level: Level['shape']; level_key?: string } {
  return level.system ? { level: level.shape } : { level: level.shape, level_key: level.key };
}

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

/**
 * The types a level is drawn by: those that stand on it, else those the place's rung offers on it.
 * A shipped type made before its level existed stands on its shape's level - its `level_key` is
 * fixed - and the ladder offers it on the level, as the portfolio's Initiative is.
 */
export function typesOnLevel<T extends { key: string; level: string; level_key?: string | null; archived: boolean }>(
  level: Pick<Level, 'key' | 'shape' | 'system'>,
  types: readonly T[],
  offered: readonly string[] = [],
): readonly T[] {
  const standing = types.filter((type) => !type.archived && (type.level_key ?? type.level) === (level.system ? level.shape : level.key));
  if (standing.length > 0 || level.system) return standing;
  return types.filter((type) => !type.archived && offered.includes(type.key));
}

/** Hubtask's own three in the colours the scenes give them (#s3: Task blue, whatever types it holds). */
const SYSTEM_COLOURS: Readonly<Record<string, string>> = { TASK: 'blue', WORK_PACKAGE: 'teal', ACTIVITY: 'slate' };

/**
 * The label colour a level is drawn in. Hubtask's own level wears its shape's colour. Any other
 * carries no colour of its own: it wears the colour of the first type on it, as Story wears its
 * type's green, else the colour its key picks from the palette, so it is the same on every screen.
 */
export function levelColour(
  level: Pick<Level, 'key' | 'shape' | 'system'>,
  types: readonly { color_token: string; position: number }[],
  palette: readonly string[],
): string {
  if (level.system) return SYSTEM_COLOURS[level.shape] ?? 'slate';
  const first = [...types].filter((each) => each.color_token.trim() !== '').sort((a, b) => a.position - b.position)[0];
  if (first) return first.color_token.replace(/^label\./, '');
  let sum = 0;
  for (const char of level.key) sum = (sum * 31 + char.charCodeAt(0)) % 9973;
  return palette[sum % palette.length] ?? 'slate';
}
