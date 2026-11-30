// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The hub's ＋ Add sheet (scene #s10e; UC-WRK-50 checks 6, 9 and 18): which products it offers, in
 * which order, and what adding one brings along. Lists and Notes are the base and never offered.
 * The server decides every switch; this keeps the sheet from offering what it would refuse (P-05).
 */

import type { ModuleState } from '@hubtask/sync-engine';

import { unavailableBecause } from '../data/modules.ts';

type Module = ModuleState['module'];

/** *Most used*: Hubtask's fixed order, written here and never measured (clients.md §1 row 17). */
const MOST_USED: readonly Module[] = ['POSTS', 'WHITEBOARD', 'PLANNING'];

/** *More products*, in the scene's order; a product the contract adds later stands at the end. */
const MORE: readonly Module[] = ['WORKFLOWS', 'KNOWLEDGE', 'SERVICE_DESK', 'ASSETS', 'TIME', 'GOALS', 'INSIGHT', 'AGENTS'];

/** What a product cannot work without; the server switches it on with it (`module.Key.Needs`). */
const NEEDS: Partial<Record<Module, readonly Module[]>> = { SERVICE_DESK: ['WORKFLOWS'] };

/**
 * Whether the sheet offers the product: not in use at the hub, and allowed by every level above -
 * neither locked nor off at the workspace. Before the workspace is read nothing is offered.
 */
export function isOffered(state: ModuleState, workspaceOn: readonly string[] | undefined): boolean {
  if (state.on || workspaceOn === undefined) return false;
  return unavailableBecause(state, 'HUB', workspaceOn) === undefined;
}

/** The offered products in the sheet's two groups, narrowed by the search. */
export function sheetGroups(offered: readonly Module[], matches: (module: Module) => boolean): { mostUsed: Module[]; more: Module[] } {
  const shown = offered.filter(matches);
  const rank = (module: Module) => {
    const at = MORE.indexOf(module);
    return at === -1 ? MORE.length : at;
  };
  return {
    mostUsed: MOST_USED.filter((module) => shown.includes(module)),
    more: shown.filter((module) => !MOST_USED.includes(module)).sort((a, b) => rank(a) - rank(b)),
  };
}

/** The products adding `module` switches on as well, because the hub does not use them yet. */
export function alsoAdds(module: Module, states: readonly Pick<ModuleState, 'module' | 'on'>[]): Module[] {
  return (NEEDS[module] ?? []).filter((need) => !states.some((state) => state.module === need && state.on));
}
