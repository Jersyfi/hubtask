// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A collection's *From this hub's products* (scene #s10j; UC-WRK-50 checks 6 and 7): the options
// marked *collection* its hub uses, each a switch the collection may leave out. An option the hub
// does not use is never listed (`module.option_not_in_hub`).

import type { ModuleOption } from '@hubtask/sync-engine';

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
