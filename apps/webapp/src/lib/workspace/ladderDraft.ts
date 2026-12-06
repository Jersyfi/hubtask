// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A place's ladder as the Structure panel changes it (UC-WRK-47 checks 5, 6 and 13): the levels it
 * works with, in the workspace's rank order - the only order a ladder has (`levels.rank_order`) -,
 * what each says here, the one level in the columns. Pure; the server decides the rest.
 */

import type { LadderLevel, Level, StructureChange, StructureSettings } from '@hubtask/sync-engine';

/** A ladder holds one to eight levels (`levels.ladder_too_long`). */
export const LADDER_MAX = 8;

const rankOf = (rank: readonly Level[], key: string): number => rank.findIndex((level) => level.key === key);

/** A level of the workspace added in its place by rank, with the workspace's answers; a ninth is not. */
export function addRung(ladder: readonly LadderLevel[], level: Level, rank: readonly Level[]): LadderLevel[] {
  if (ladder.length >= LADDER_MAX || ladder.some((rung) => rung.key === level.key)) return [...ladder];
  const rung: LadderLevel = { key: level.key, shape: level.shape, standalone: level.standalone, nests: level.nests, board: false };
  const at = rankOf(rank, level.key);
  const index = ladder.findIndex((each) => rankOf(rank, each.key) > at);
  return index === -1 ? [...ladder, rung] : [...ladder.slice(0, index), rung, ...ladder.slice(index)];
}

/**
 * The ladder without a level: no rung names it as a child any more, and where it stood in the
 * columns, the first work level left does (exactly one board level, `structure.board_level_invalid`).
 */
export function removeRung(ladder: readonly LadderLevel[], key: string): LadderLevel[] {
  const wasBoard = ladder.find((rung) => rung.key === key)?.board === true;
  const left = ladder.filter((rung) => rung.key !== key).map((rung) => (rung.children?.includes(key) ? { ...rung, children: rung.children.filter((child) => child !== key) } : rung));
  if (!wasBoard) return left;
  const board = left.find((rung) => rung.shape === 'TASK')?.key;
  return board === undefined ? left : chooseBoard(left, board);
}

/** The level's name for this place, or its plural; an empty one is none, and the level's own applies. */
export function nameRung(ladder: readonly LadderLevel[], key: string, name: string, what: 'name' | 'plural_name' = 'name'): LadderLevel[] {
  const trimmed = name.trim();
  return ladder.map((rung) => (rung.key === key ? { ...rung, [what]: trimmed === '' ? null : trimmed } : rung));
}

/** *Stands alone* or *Under itself* switched; nesting on takes the workspace's depth, at least once. */
export function switchRung(ladder: readonly LadderLevel[], key: string, what: 'standalone' | 'nests', on: boolean, rank: readonly Level[]): LadderLevel[] {
  const depth = Math.max(1, rank.find((level) => level.key === key)?.nests ?? 0);
  return ladder.map((rung) => (rung.key !== key ? rung : what === 'standalone' ? { ...rung, standalone: on } : { ...rung, nests: on ? depth : 0 }));
}

/** The one level whose entries stand in the columns. */
export function chooseBoard(ladder: readonly LadderLevel[], key: string): LadderLevel[] {
  return ladder.map((rung) => ({ ...rung, board: rung.key === key }));
}

/**
 * The ladder a preset or template brings: its own, or, where it names only the system levels, those
 * levels keyed as the workspace keys them, the board on the first work level.
 */
export function ladderOfPreset(settings: StructureSettings): LadderLevel[] {
  if (settings.ladder && settings.ladder.length > 0) return settings.ladder.map((rung) => ({ ...rung }));
  const levels = settings.levels ?? [];
  const board = levels.find((level) => level.type === 'TASK')?.type;
  return levels.map((level) => ({ key: String(level.type).toLowerCase(), shape: level.type, name: level.name ?? null, board: level.type === board }));
}

/** The workspace's children of a level among this ladder's levels, ranked below it. */
const ownChildren = (rung: LadderLevel, ladder: readonly LadderLevel[], rank: readonly Level[]): string[] => {
  const keys = ladder.map((each) => each.key);
  return (rank.find((level) => level.key === rung.key)?.children ?? []).filter((child) => keys.includes(child));
};

/** The level allowed directly below a rung, the first of several: its children here, else the workspace's. */
export function belowOf(rung: LadderLevel, ladder: readonly LadderLevel[], rank: readonly Level[]): string | undefined {
  return (rung.children ?? ownChildren(rung, ladder, rank))[0];
}

const sameKeys = (a: readonly string[], b: readonly string[]): boolean => a.length === b.length && a.every((key) => b.includes(key));

/** Where a rung's answer comes from: the workspace's where it says what the level says there, else this place. */
export function sourceOf(rung: LadderLevel, column: 'below' | 'standalone' | 'nests' | 'board', ladder: readonly LadderLevel[], rank: readonly Level[]): 'workspace' | 'here' {
  const level = rank.find((each) => each.key === rung.key);
  if (!level) return 'here';
  switch (column) {
    case 'below':
      return rung.children === undefined || sameKeys(rung.children, ownChildren(rung, ladder, rank)) ? 'workspace' : 'here';
    case 'standalone':
      return (rung.standalone ?? level.standalone) === level.standalone ? 'workspace' : 'here';
    case 'nests':
      return (rung.nests ?? level.nests) > 0 === level.nests > 0 ? 'workspace' : 'here';
    case 'board':
      return (rung.board ?? false) === level.board ? 'workspace' : 'here';
  }
}

/** The levels of the ladder before that the new one leaves out. */
export function removedLevels(before: readonly LadderLevel[], after: readonly LadderLevel[]): string[] {
  const kept = new Set(after.map((rung) => rung.key));
  return before.map((rung) => rung.key).filter((key) => !kept.has(key));
}

/**
 * The levels a removed level's entries may move to: those of its shape the new ladder keeps
 * (`StructureChange.removed_levels`); whether they allow the entries' children the server says.
 */
export function moveTargets(removed: string, before: readonly LadderLevel[], after: readonly LadderLevel[], rank: readonly Level[] = [], hasChildren = false): string[] {
  const from = before.find((rung) => rung.key === removed);
  const kept = new Set(after.map((rung) => rung.key));
  // Entries with entries below move only where those entries may stand below them (UC-WRK-47 check 6).
  const below = hasChildren && from ? (from.children ?? ownChildren(from, before, rank)).filter((child) => kept.has(child)) : [];
  return after
    .filter((rung) => rung.shape === from?.shape && rung.key !== removed)
    .filter((rung) => below.every((child) => (rung.children ?? ownChildren(rung, after, rank)).includes(child)))
    .map((rung) => rung.key);
}

/** The levels a rung holds directly below it: its children here, else the workspace's. */
export function childrenOf(key: string, ladder: readonly LadderLevel[], rank: readonly Level[]): string[] {
  const rung = ladder.find((each) => each.key === key);
  return rung ? (rung.children ?? ownChildren(rung, ladder, rank)) : [];
}

/** The change with what happens to each removed level's entries: `HIDE`, or the level they move to. */
export function withRemoved(change: StructureChange, choices: Readonly<Record<string, string>>): StructureChange {
  return Object.keys(choices).length === 0 ? change : { ...change, removed_levels: { ...choices } };
}
