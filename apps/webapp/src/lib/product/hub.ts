// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A product's options as one hub uses them (scene #s10f; UC-WRK-50 checks 6, 8 and 9): whether the
 * levels above let the hub use an option, what the hub changed from the standard set, what an
 * option needs that is not in use yet, and which template the hub started from. The server
 * decides every value; this names it and keeps a switch from offering what would be refused.
 */

import type { ConfigTemplate, ModuleOption, ModuleState } from '@hubtask/sync-engine';

import { lockOf } from './catalogue.ts';

/** Where an option's value was stored by the hub or one of its collections. */
const BELOW_WORKSPACE: ReadonlySet<string> = new Set(['HUB', 'COLLECTION']);

/**
 * Why the hub may not use the option, as a tag and a reason; nothing where it may. A lock above
 * names its level; an option held off at the workspace, or a flag nobody above switched on, is not
 * allowed by the administrator (`module.option_off`).
 */
export function notAllowedHere(option: Pick<ModuleOption, 'value' | 'source' | 'locked_by' | 'hub_alone'>): { readonly tag: string; readonly reason: string } | undefined {
  const isOff = option.value === 'OFF' || option.value === false;
  // A flag each hub decides alone is off until the hub switches it on; nobody above decided it.
  if (!isOff || BELOW_WORKSPACE.has(option.source) || option.hub_alone) return undefined;
  return lockOf(option) ?? { tag: 'app.products.hub_not_allowed', reason: 'app.products.hub_not_allowed_reason' };
}

type Held = Pick<ModuleOption, 'module' | 'option' | 'source' | 'on' | 'standard'>;
type Given = Pick<ModuleOption, 'module' | 'option' | 'kind' | 'value' | 'on'>;

/**
 * Whether the hub holds the option other than the standard set gives it (scene #s10f). Switching a
 * product on at a hub stores every option there (`source: HUB`), so a stored value alone is no change;
 * the set is the workspace's - an option `ON` there, a flag allowed -, or Hubtask's own until the
 * workspace's options are read.
 */
export function isChangedHere(option: Held, standard?: readonly Given[]): boolean {
  if (option.source !== 'HUB') return false;
  const above = standard?.find((each) => each.module === option.module && each.option === option.option);
  if (!above) return option.on !== option.standard;
  return option.on !== (above.kind === 'FLAG' ? above.on : above.value === 'ON');
}

/** How many of a product's options the hub holds other than the standard set. */
export const changesOf = (options: readonly Held[] | undefined, standard?: readonly Given[]): number =>
  (options ?? []).filter((option) => isChangedHere(option, standard)).length;

/**
 * What switching the option on needs first: each option of the same hub not in use and each product
 * not on, in the order the option names them (`module.needed`). The workspace's own lock is the
 * server's; a need that is itself not allowed stays in the list and the write says why.
 */
export function unmetNeeds(
  option: Pick<ModuleOption, 'needs'>,
  options: readonly Pick<ModuleOption, 'module' | 'option' | 'on'>[],
  productsOn: readonly ModuleState['module'][],
): string[] {
  return option.needs.filter((need) => {
    const [module, key] = need.split('.');
    if (!key) return !productsOn.includes(need as ModuleState['module']);
    return !options.some((each) => each.module.toLowerCase() === module && each.option === key && each.on);
  });
}

/**
 * The template the hub started from: one whose hub part it took (`taken_version`), the one a
 * product names as its bundle first where several were taken. Undefined where it took none.
 */
export function startedFrom(templates: readonly ConfigTemplate[], states: readonly Pick<ModuleState, 'bundle'>[]): ConfigTemplate | undefined {
  const taken = templates.filter((template) => template.taken_version !== null && template.taken_version !== undefined);
  const named = states.map((state) => state.bundle?.split('@')[0]).filter(Boolean);
  return taken.find((template) => named.includes(template.key)) ?? taken[0];
}

/** The words of what an option holds at the place, kind by kind, for *Hide <option>?* (check 8). */
export function heldWords(held: readonly { kind: string; count: number }[] | undefined, t: (code: string, params: { count: number }) => string): string | undefined {
  const shown = (held ?? []).filter((each) => each.count > 0);
  if (shown.length === 0) return undefined;
  return shown.map((each) => t(`app.products.held.${each.kind}`, { count: each.count })).join(', ');
}
