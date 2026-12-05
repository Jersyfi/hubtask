// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a board's columns mean at a collection's level (build-plan §5, domain-model.md §3.5a): which
 * column a carried card may enter, and which statuses fall in *Ohne Spalte*. The server decides every
 * drop (`:drop`); this only reads ahead of it so a column that would refuse is dimmed, with the
 * server's own reason code, while the card is carried.
 */

import type { BoardPreview, EntrySteps, StateMode } from '@hubtask/sync-engine';

/**
 * A level switch a person asks for: L0 → L1, L1 → L0, L1 → L2. `remove` is L1 → L0 asked from the
 * settings of a collection that offers no board (UC-WRK-05 check 13): the same switch, named for
 * what it does there.
 */
export type LevelSwitch = 'board' | 'list' | 'workflow' | 'remove';

/** The key a board uses for the column of entries no column shows. */
export const NO_COLUMN = 'none';

export interface ColumnShape {
  readonly id: string;
  /** Under a workflow, the statuses the column shows; empty without one. */
  readonly statuses?: readonly string[];
}

/** The statuses of a workflow no column shows: *Ohne Spalte* (folded, never hidden). */
export function unmappedStatuses(columns: readonly ColumnShape[], all: readonly string[]): string[] {
  const shown = new Set(columns.flatMap((column) => column.statuses ?? []));
  return all.filter((status) => !shown.has(status));
}

/**
 * The refusal code per column key a carried card would meet, where it would meet one.
 *
 * At L1 the entries stand in a column, so *no column* refuses (`board.column_required`). At L2 a
 * column showing no status refuses (`board.column_without_status`); otherwise a column is open when
 * one of its statuses is the card's own or a step the reader may take reaches it, refused as
 * `board.step_blocked` when only a blocked step does, and `board.no_step` when none. Until the
 * card's steps are read, nothing is dimmed - the server still answers the drop.
 */
export function columnRefusals(
  level: StateMode | undefined,
  columns: readonly ColumnShape[],
  unmapped: readonly string[],
  steps: Pick<EntrySteps, 'status' | 'steps' | 'blocked'> | undefined,
  from: string,
): Map<string, string> {
  const refusals = new Map<string, string>();
  if (level === 'COLUMNS') {
    if (from !== NO_COLUMN) refusals.set(NO_COLUMN, 'board.column_required');
    return refusals;
  }
  if (level !== 'WORKFLOW') return refusals;
  const reach = new Set((steps?.steps ?? []).filter((step) => step.allowed).map((step) => step.to));
  if (steps?.status) reach.add(steps.status);
  const blocked = new Set([
    ...(steps?.blocked ?? []).map((step) => step.to),
    ...(steps?.steps ?? []).filter((step) => !step.allowed).map((step) => step.to),
  ]);
  const judge = (key: string, statuses: readonly string[]) => {
    if (key === from) return;
    if (statuses.length === 0) {
      refusals.set(key, key === NO_COLUMN ? 'board.no_step' : 'board.column_without_status');
      return;
    }
    if (!steps) return;
    if (statuses.some((status) => reach.has(status))) return;
    refusals.set(key, statuses.some((status) => blocked.has(status)) ? 'board.step_blocked' : 'board.no_step');
  };
  for (const column of columns) judge(column.id, column.statuses ?? []);
  judge(NO_COLUMN, unmapped);
  return refusals;
}

/** A status standing in no column, in a scheme preview's mapping. */
export const UNMAPPED = '';

/** Where each status stands on a previewed board: its column, or `UNMAPPED`. */
export function statusPlaces(board: Pick<BoardPreview, 'columns' | 'unmapped'>): Record<string, string> {
  const places: Record<string, string> = {};
  for (const column of board.columns) for (const status of column.statuses) places[status] = column.bucket_id;
  for (const each of board.unmapped) places[each.status] = UNMAPPED;
  return places;
}

/** The `columns` a scheme change sends for one board: each column with the statuses placed in it. */
export function mappedColumns(board: Pick<BoardPreview, 'columns'>, places: Readonly<Record<string, string>>): { bucket_id: string; statuses: string[] }[] {
  return board.columns.map((column) => ({
    bucket_id: column.bucket_id,
    statuses: Object.entries(places).filter(([, at]) => at === column.bucket_id).map(([status]) => status),
  }));
}

/** A stage the person names in *Give this list columns?* (#s10d): its name and whether it means done. */
export interface Stage {
  readonly name: string;
  readonly isDone: boolean;
}

/** A column the server made, as `GET /buckets` answers it. */
export interface MadeColumn {
  readonly id: string;
  readonly name: string;
  readonly is_done_bucket: boolean;
  readonly version: number;
}

/** The writes that turn the server's two columns into the stages: renames, the columns to make, and each stage's column. */
export interface ColumnPlan {
  readonly renames: readonly { id: string; name: string; version: number }[];
  readonly creates: readonly { index: number; name: string }[];
  /** Per stage, the column it already is; undefined for a column still to make. */
  readonly taken: readonly (string | undefined)[];
}

/**
 * `columns:add` makes an open and a done column and places the entries in them; the stages are
 * written over those two, so no entry moves: the stage that means done takes the done column, the
 * first other stage the open one, and the rest are made.
 */
export function columnPlan(stages: readonly Stage[], made: readonly MadeColumn[]): ColumnPlan {
  const done = made.find((column) => column.is_done_bucket);
  const open = made.find((column) => !column.is_done_bucket);
  const renames: { id: string; name: string; version: number }[] = [];
  const creates: { index: number; name: string }[] = [];
  let isOpenTaken = false;
  const taken = stages.map((stage, index) => {
    const name = stage.name.trim();
    const column = stage.isDone ? done : isOpenTaken ? undefined : open;
    if (!stage.isDone && column) isOpenTaken = true;
    if (!column) {
      creates.push({ index, name });
      return undefined;
    }
    if (column.name !== name) renames.push({ id: column.id, name, version: column.version });
    return column.id;
  });
  return { renames, creates, taken };
}

/**
 * The moves (`:reorder`, before a column or to the end) that put the columns in the stages' order,
 * placed from the last stage back, so a column already in place is not written.
 */
export function columnReorders(current: readonly string[], desired: readonly string[]): { id: string; before: string | null }[] {
  const order = [...current];
  const moves: { id: string; before: string | null }[] = [];
  for (let index = desired.length - 1; index >= 0; index -= 1) {
    const id = desired[index] as string;
    const before = desired[index + 1] ?? null;
    const at = order.indexOf(id);
    const next = order[at + 1] ?? null;
    if (at >= 0 && next === before && (before !== null || at === order.length - 1)) continue;
    if (at >= 0) order.splice(at, 1);
    order.splice(before === null ? order.length : order.indexOf(before), 0, id);
    moves.push({ id, before });
  }
  return moves;
}

/** Why the stages cannot be written yet, as a message code; undefined when they can. */
export function stagesProblem(stages: readonly Stage[]): string | undefined {
  return stages.some((stage) => stage.name.trim() === '') ? 'app.view.columns_name_needed' : undefined;
}

/** A lane's group as the board reads it: its rows on this page, and how many it holds. */
export interface LaneGroup {
  readonly count?: number | null;
  readonly data: readonly { readonly id: string }[];
  readonly page?: { readonly has_more?: boolean } | null;
}

/**
 * Whether a lane may hold entries not read yet: unless its group names every row it holds - its
 * whole page - and each of them is read. Rows are compared by id, not counted, so a card added
 * here and not yet a row of the group does not stand for one that is unread. A lane with no group
 * - by a field - or whose group pages on may hold more.
 */
export function laneMayHoldMore(group: LaneGroup | undefined, read: ReadonlySet<string>): boolean {
  if (!group) return true;
  const isWhole = group.page?.has_more === false || (group.count != null && group.count === group.data.length);
  return !isWhole || group.data.some((row) => !read.has(row.id));
}
