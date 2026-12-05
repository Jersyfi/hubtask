// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a view shows (scene #s5, the panel's *Show*): one level of the place's ladder, or
 * everything as a tree. The level a view lists is the `level` leaf of its query (contract §5), so
 * the choice lives in the line as its one top-level `level:` piece and nowhere else. Pure.
 */

import { parseQuery, segments } from '@hubtask/query';
import type { IconName } from '@hubtask/design-system/icons';
import type { Container, EntryType, LadderLevel, Level } from '@hubtask/sync-engine';

import { TYPE_ICONS, rowMarkOf } from '../data/entrytypes.ts';
import { levelColour, typesOnLevel } from '../data/levelorder.ts';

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

/**
 * Whether the line says no more than that it shows the level `key`: on a collection of that one
 * level it narrows nothing, so the collection's own list stands (#s8's *Initiatives with progress*).
 */
export function namesOnlyLevel(line: string, key: string): boolean {
  if (line.trim() === '') return true;
  const pieces = segments(`${line} `).pieces.filter((piece) => piece.trim() !== '');
  return pieces.length === 1 && shownLevel(line) === key;
}

/**
 * #s8's level (UC-WRK-48 check 3): where the place's ladder holds one level that holds levels of
 * its own and the line names no more than it, the level whose entries keep their work as parts
 * in other places. A level holds levels by its children, or as the top of the rank with levels
 * below: the portfolio's initiatives name no children, their parts are the teams' epics elsewhere.
 * Never one of Hubtask's own levels.
 */
export function portfolioLevelOf(ladder: readonly LadderLevel[], levels: readonly Level[], line: string): string | undefined {
  const key = ladder[0]?.key ?? '';
  if (ladder.length !== 1 || !namesOnlyLevel(line, key)) return undefined;
  const rank = levels.findIndex((each) => each.key === key);
  // Hubtask's own levels are a list's tasks, whatever they hold: Kanban's one rung of cards is no portfolio.
  if (levels[rank]?.system) return undefined;
  const holds = (levels[rank]?.children?.length ?? 0) > 0 || (rank === 0 && levels.length > 1);
  return holds ? key : undefined;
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
    return { key: rung.key, label: pluralOf(rung, level, level?.translations?.[language]) ?? t('app.view.show_plural', { shape: rung.shape }) };
  });
}

const firstName = (...names: (string | null | undefined)[]) => names.map((each) => each?.trim() ?? '').find((each) => each !== '');

/**
 * A rung's plural for this reader: the place's own plural where it gave one (#s7's *Sub-tasks*),
 * else its own name where it renames the level, else the level's plural (#s6's *3 features* where
 * the place calls the level by its own name); a level without a plural by its name; `undefined`
 * where nothing names it.
 */
function pluralOf(rung: LadderLevel, level: Level | undefined, own: { readonly name?: string | null; readonly plural_name?: string | null } | undefined): string | undefined {
  const ownPlural = firstName(rung.plural_name);
  if (ownPlural !== undefined) return ownPlural;
  const levelName = firstName(own?.name, level?.name);
  const here = firstName(rung.name);
  if (here !== undefined && here !== levelName) return here;
  return firstName(own?.plural_name, level?.plural_name, here, levelName);
}

/** How a level of the place's ladder is drawn: its names for this reader, its symbol and colour. */
export interface LevelLook {
  readonly name: string;
  readonly plural: string;
  readonly icon: IconName;
  readonly colorToken: string;
}

const SHAPE_ICONS: Readonly<Record<string, IconName>> = { TASK: 'task', WORK_PACKAGE: 'work-package', ACTIVITY: 'activity' };

/** The symbol of a level's shape: for a level this place's ladder does not hold. */
export const shapeIcon = (shape: string | undefined): IconName => SHAPE_ICONS[shape ?? ''] ?? 'tag';

/** Each ladder level's look, by key: the place's own name first, as *Show* names it. */
export function levelLooks(
  ladder: readonly LadderLevel[],
  levels: readonly Level[],
  language: string,
  t: Translate,
  colour: (level: Level, rung: LadderLevel) => string,
): ReadonlyMap<string, LevelLook> {
  const looks = new Map<string, LevelLook>();
  for (const rung of ladder) {
    const level = levels.find((each) => each.key === rung.key);
    const own = level?.translations?.[language];
    const name = firstName(rung.name, own?.name, level?.name) ?? t('app.item.type_name', { type: rung.shape });
    const plural = pluralOf(rung, level, own) ?? t('app.view.show_plural', { shape: rung.shape });
    const icon = level && (TYPE_ICONS as readonly string[]).includes(level.icon) ? (level.icon as IconName) : (SHAPE_ICONS[rung.shape] ?? 'tag');
    looks.set(rung.key, { name, plural, icon, colorToken: level ? colour(level, rung) : 'slate' });
  }
  return looks;
}

/**
 * The types the ladders of these places offer on a level: what a level wears where no rung of its
 * own is at hand - a parent in another place, the workspace's list of levels.
 */
export function offeredOn(key: string, places: readonly Pick<Container, 'structure'>[]): readonly string[] {
  return [...new Set(places.flatMap((place) => (place.structure?.settings.ladder ?? []).filter((rung) => rung.key === key).flatMap((rung) => rung.entry_types ?? [])))];
}

/**
 * The colour `levelLooks` draws a level in, from the workspace's types and the rung's offer; without
 * a rung, from what the given places' ladders offer on it, so it is never a colour its key picks
 * while a type is offered on it somewhere.
 */
export function levelColourIn(types: readonly EntryType[], palette: readonly string[], places: readonly Pick<Container, 'structure'>[] = []): (level: Level, rung?: LadderLevel) => string {
  return (level, rung) => levelColour(level, typesOnLevel(level, types, rung?.entry_types ?? offeredOn(level.key, places)), palette);
}

/** An entry's or a level's symbol and colour, as a row, a card or a head draws it. */
export interface MarkLook {
  readonly icon: IconName;
  readonly colorToken?: string;
}

/**
 * An entry's mark in a place with levels - its row, its card, its head and its key: its type's own
 * icon and colour where the type has them (#s5, #s6: a story's bookmark, a bug's bug), else its
 * level's look. None where the place draws no levels.
 */
export function entryMark(
  types: readonly EntryType[],
  entry: { readonly type: string; readonly entry_type?: string | null },
  look: MarkLook | undefined,
): MarkLook | undefined {
  if (!look) return undefined;
  const own = rowMarkOf(types, entry.type, entry.entry_type ?? undefined);
  if (!own) return { icon: look.icon, colorToken: look.colorToken };
  return { icon: own.icon, colorToken: own.colorToken.replace(/^label\./, '') || look.colorToken };
}

/**
 * A part's mark on a timeline (#s8): `entryMark` by its level's look, else - its level has none
 * among the looks at hand - its own type's tile alone, so a part never loses the mark its type gives it.
 */
export function partMark(
  types: readonly EntryType[],
  entry: { readonly type: string; readonly entry_type?: string | null },
  look: MarkLook | undefined,
): MarkLook | undefined {
  const own = rowMarkOf(types, entry.type, entry.entry_type ?? undefined);
  return entryMark(types, entry, look) ?? (own ? { icon: own.icon, colorToken: own.colorToken.replace(/^label\./, '') || undefined } : undefined);
}

/**
 * The rungs an entry of this level may hold here, by the place's ladder (#s6: *Add sub-task* only
 * under a story); `undefined` where the ladder does not hold the level or names no children, so
 * the caller keeps the shapes' answer.
 */
export function childRungsOf(ladder: readonly LadderLevel[], level: string | null | undefined): readonly LadderLevel[] | undefined {
  const children = ladder.find((each) => each.key === level)?.children;
  return children ? children.flatMap((key) => ladder.filter((each) => each.key === key)) : undefined;
}

/**
 * What a group's estimates add up to (#s6: *34 points*): the points, or the hours, of the entries
 * that carry one, where all of them count in that one unit; sizes add up to nothing.
 */
export function estimateSum(entries: readonly { readonly estimate?: { readonly unit: string; readonly value: number } | null }[]): { readonly unit: 'POINTS' | 'HOURS'; readonly value: number } | undefined {
  const set = entries.flatMap((entry) => (entry.estimate ? [entry.estimate] : []));
  const unit = set[0]?.unit;
  if ((unit !== 'POINTS' && unit !== 'HOURS') || set.some((each) => each.unit !== unit)) return undefined;
  return { unit, value: set.reduce((total, each) => total + each.value, 0) };
}

/**
 * Whether an entry of this level may stand under one of another level here: some rung of the
 * ladder holds it. A card of a top level says nothing of a parent it does not have (#s10c), a
 * level that only nests in itself (Kanban's cards) included.
 */
export function hasLevelAbove(ladder: readonly LadderLevel[], level: string | null | undefined): boolean {
  if (!level || !ladder.some((rung) => rung.key === level)) return true;
  return ladder.some((rung) => (rung.children ?? []).includes(level));
}

/**
 * The levels the outline numbers (#s9): those of a rung that nests and every level below it on the
 * ladder. A level beside the chain - the classic project's RAID log - stands unnumbered.
 */
export function outlineLevelsOf(ladder: readonly LadderLevel[]): ReadonlySet<string> {
  const held = new Set<string>();
  const queue = ladder.filter((rung) => (rung.nests ?? 0) > 0).map((rung) => rung.key);
  while (queue.length > 0) {
    const key = queue.shift() as string;
    if (held.has(key)) continue;
    held.add(key);
    queue.push(...(ladder.find((rung) => rung.key === key)?.children ?? []));
  }
  return held;
}

/** The levels above the one shown, nearest first; none for the tree or a level not on the ladder. */
export function levelsAbove(ladder: readonly LadderLevel[], shown: string | undefined): readonly string[] {
  const at = shown === undefined ? -1 : ladder.findIndex((rung) => rung.key === shown);
  return at <= 0 ? [] : ladder.slice(0, at).map((rung) => rung.key).reverse();
}

/** The level whose entries head the groups: the shown level's parent's, or the one named. */
export function groupingLevel(grouping: string, above: readonly string[]): string | undefined {
  if (grouping === 'parent') return above[0];
  return grouping.startsWith('ancestor.') ? grouping.slice('ancestor.'.length) : undefined;
}

/**
 * What a board is grouped by where the place has no columns at all (#s10c 2, B-1): a list keeps
 * none, so its board groups by open and done until it is given columns. Any other grouping stays.
 */
export const columnsOf = (columnsBy: string, stateMode: string | undefined): string =>
  columnsBy === 'bucket_id' && stateMode === 'NONE' ? 'is_completed' : columnsBy;

/**
 * What a board's columns are (scene #s6e, L-6): the collection's columns carry the board's level
 * alone, so a board showing another level has none of its own and groups by status where that
 * level's types run a workflow (`runsWorkflow`, asked for its rung's types, undefined for every
 * type), else by done. A grouping the reader chose other than the columns stays.
 */
export function boardColumnsBy(
  ladder: readonly LadderLevel[],
  shown: string | undefined,
  columnsBy: string,
  runsWorkflow: (types: readonly string[] | undefined) => boolean,
): { readonly field: string; readonly ownsColumns: boolean } {
  const board = ladder.find((rung) => rung.board)?.key;
  const ownsColumns = shown === undefined || board === undefined || shown === board;
  if (ownsColumns || columnsBy !== 'bucket_id') return { field: columnsBy, ownsColumns };
  const types = ladder.find((rung) => rung.key === shown)?.entry_types ?? undefined;
  return { field: runsWorkflow(types) ? 'status' : 'is_completed', ownsColumns };
}

/**
 * The level a board reads where its *Show* names none: the ladder's board level, whose entries
 * alone stand in the columns (L-6), so the epics leave them (#s4, #s5). A ladder of one level
 * reads everything.
 */
export function boardReadLevel(ladder: readonly LadderLevel[], shown: string | undefined, layout: string): string | undefined {
  if (layout !== 'KANBAN' || shown !== undefined || ladder.length < 2) return undefined;
  return ladder.find((rung) => rung.board)?.key;
}
