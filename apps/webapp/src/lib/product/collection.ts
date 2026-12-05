// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A collection's *From this hub's products* (scene #s10j; UC-WRK-50 checks 6 and 7): the options
// marked *collection* its hub uses, each a switch the collection may leave out. An option the hub
// does not use is never listed (`module.option_not_in_hub`).

import type { ModuleOption, Workflow, WorkflowList, WorkflowPreview } from '@hubtask/sync-engine';

import { unmetNeeds } from './hub.ts';

/** One row: the option as the collection reads it, and whether this collection left it out. */
export interface CollectionRow {
  readonly option: ModuleOption;
  readonly isLeftOut: boolean;
}

/**
 * The rows, in the order the server answers: an option in use here, or one this collection left
 * out (`OFF` stored at the collection). Off by any level above means the hub does not use it.
 */
export function collectionRows(options: readonly ModuleOption[]): CollectionRow[] {
  return options
    .filter((option) => option.collection && (option.on || option.source === 'COLLECTION'))
    .map((option) => ({ option, isLeftOut: !option.on }));
}

/** Leaving out stores `OFF` here; taking it back hands the value to the hub (`INHERIT`). */
export function collectionWrite(on: boolean, collectionId: string): { value: 'OFF' | 'INHERIT'; collection_id: string } {
  return { value: on ? 'INHERIT' : 'OFF', collection_id: collectionId };
}

/** What taking the option back needs first: each option it names that this collection leaves out. */
export function unmetHere(option: Pick<ModuleOption, 'needs'>, options: readonly Pick<ModuleOption, 'module' | 'option' | 'on'>[]): string[] {
  return unmetNeeds({ needs: option.needs.filter((need) => need.includes('.')) }, options, []);
}

/** The row *Workflow*: the collection's own row for every type, its hub's, and what it may run. */
export interface WorkflowChoices {
  readonly own?: string;
  readonly hub?: Workflow;
  readonly usable: readonly Workflow[];
}

/**
 * A hub's own workflow runs only in that hub and its collections (`workflows.hub_bound`); removing
 * the collection's row hands it to the hub's, so only where the hub runs none does it leave.
 */
export function workflowChoices(list: WorkflowList | undefined, collectionId: string, hubId: string): WorkflowChoices {
  if (!list) return { usable: [] };
  const rowOf = (container: string) => list.scheme.find((row) => row.container_id === container && (row.entry_type ?? null) === null)?.workflow;
  const hubKey = rowOf(hubId);
  return {
    own: rowOf(collectionId),
    hub: hubKey === undefined ? undefined : list.data.find((workflow) => workflow.key === hubKey),
    usable: list.data.filter((workflow) => !workflow.hub_id || workflow.hub_id === hubId),
  };
}

/** The way back to columns a change shows first. */
export interface WayBack {
  readonly columns: readonly string[];
  readonly done?: string;
  readonly moved: number;
}

/**
 * This collection's board going to columns - its columns, the done one and how many entries change
 * column - or, without a board, a list going back to open and done when the workflow leaves.
 * Undefined where a workflow still runs here afterwards.
 */
export function wayBack(preview: WorkflowPreview, collectionId: string, isLeaving: boolean): WayBack | undefined {
  const board = (preview.boards ?? []).find((each) => each.collection_id === collectionId);
  if (!board) return isLeaving ? { columns: [], moved: 0 } : undefined;
  if (board.level_after === 'WORKFLOW') return undefined;
  const done = board.columns.find((column) => column.is_done_bucket)?.name;
  return { columns: board.columns.map((column) => column.name), ...(done === undefined ? {} : { done }), moved: board.moved };
}
