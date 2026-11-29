// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a view shows (scene #s5, the panel's *Show*): one level of the place's ladder, or
 * everything as a tree. The level a view lists is the `level` leaf of its query (contract §5), so
 * the choice lives in the line as its one top-level `level:` piece and nowhere else. Pure.
 */

import { parseQuery, segments } from '@hubtask/query';
import type { LadderLevel, Level } from '@hubtask/sync-engine';

type Translate = (code: string, params?: Record<string, string>) => string;

export interface ShowChoice {
  readonly key: string;
  readonly label: string;
}

const LEVEL_PIECE = /^level:/u;

/** The level the line shows: the key of its one top-level `level:` piece with one value. */
export function shownLevel(line: string): string | undefined {
  const found = segments(`${line} `).pieces.filter((piece) => LEVEL_PIECE.test(piece));
  if (found.length !== 1) return undefined;
  const parsed = parseQuery(found[0] ?? '');
  const filter = parsed.ok ? (parsed.query.filter as Record<string, unknown> | undefined) : undefined;
  return filter?.['field'] === 'level' && filter['op'] === 'EQ' && typeof filter['value'] === 'string' ? filter['value'] : undefined;
}

/** Whether the line chooses levels at all, one or several. */
export function holdsLevel(line: string): boolean {
  return segments(`${line} `).pieces.some((piece) => LEVEL_PIECE.test(piece));
}

/** The line showing `key`, or with no level at all: every other piece stays as it was. */
export function showLine(line: string, key: string | undefined): string {
  const { pieces, rest } = segments(`${line} `);
  const kept = pieces.filter((piece) => !LEVEL_PIECE.test(piece));
  return [...(key ? [`level: ${key}`] : []), ...kept, ...(rest.trim() === '' ? [] : [rest.trim()])].join(' ');
}

/** The ladder's levels in its order, each by its plural name as this place and reader name it. */
export function showChoices(ladder: readonly LadderLevel[], levels: readonly Level[], language: string, t: Translate): readonly ShowChoice[] {
  return ladder.map((rung) => {
    const level = levels.find((each) => each.key === rung.key);
    const own = level?.translations?.[language];
    const label = [rung.name, own?.plural_name, level?.plural_name, own?.name, level?.name]
      .map((each) => each?.trim() ?? '')
      .find((each) => each !== '');
    return { key: rung.key, label: label ?? t('app.view.show_plural', { shape: rung.shape }) };
  });
}
