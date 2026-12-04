// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a hub may add (UC-WRK-50 checks 6 and 9): which products its *Settings → Products* and the
 * palette offer, and what adding one brings along. Lists and Notes are the base and never offered.
 * The server decides every switch; this keeps a screen from offering what it would refuse (P-05).
 */

import type { ModuleState } from '@hubtask/sync-engine';

import { unavailableBecause } from '../data/modules.ts';

type Module = ModuleState['module'];

/** What a product cannot work without; the server switches it on with it (`module.Key.Needs`). */
const NEEDS: Partial<Record<Module, readonly Module[]>> = { SERVICE_DESK: ['WORKFLOWS'] };

/**
 * Whether a hub is offered the product: not in use at the hub, and allowed by every level above -
 * neither locked nor off at the workspace. Before the workspace is read nothing is offered.
 */
export function isOffered(state: ModuleState, workspaceOn: readonly string[] | undefined): boolean {
  if (state.on || workspaceOn === undefined) return false;
  return unavailableBecause(state, 'HUB', workspaceOn) === undefined;
}

/** The products adding `module` switches on as well, because the hub does not use them yet. */
export function alsoAdds(module: Module, states: readonly Pick<ModuleState, 'module' | 'on'>[]): Module[] {
  return (NEEDS[module] ?? []).filter((need) => !states.some((state) => state.module === need && state.on));
}
