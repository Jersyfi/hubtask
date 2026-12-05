// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The products as their cards draw them (scenes #s10g, #s10h, #s10f): the base, Lists and Notes,
 * which no switch reaches, and each product's tile, words and options; what an option's switch
 * writes at the workspace and which options the standard set holds. The server decides every
 * value; this only names it and keeps a control from offering what it would refuse (P-05).
 */

import type { IconName, ProductId } from '@hubtask/design-system/components';
import type { ModuleOption, ModuleState } from '@hubtask/sync-engine';

import { PRODUCTS } from '../navigation.ts';
import { PRODUCT_TILES } from './tiles.ts';

/** A product's mark: its own tile where the design system has one, else a label colour. */
export interface ProductMark {
  readonly icon: IconName;
  readonly product?: ProductId;
  readonly colorToken?: string;
}

/** The base: in every hub, never switched, first on every products screen (UC-WRK-50 check 18). */
export const BASE = [
  { key: 'lists', mark: { icon: 'list', colorToken: 'slate' } },
  { key: 'notes', mark: { icon: 'file-text', colorToken: 'slate' } },
] as const satisfies readonly { key: string; mark: ProductMark }[];

/** Workflows has no sidebar row - workflows shape entries in every product - so its mark is its own. */
const WORKFLOWS_MARK: ProductMark = { icon: 'git-branch', colorToken: 'violet' };

/**
 * A product's mark is its sidebar row's: one glyph and one colour wherever it stands. Where the
 * design system has the product's tile, its alias token, which names the same label pair as the
 * row; else the row's label colour.
 */
export function markOf(module: ModuleState['module']): ProductMark {
  const row = PRODUCTS.find((each) => each.module === module);
  if (!row) return WORKFLOWS_MARK;
  const product = PRODUCT_TILES[module];
  return product ? { icon: row.icon, product } : { icon: row.icon, colorToken: row.color };
}

/** The products in the order *Administration → Products* draws them (#s10h): Workflows, Wiki, Posts, Planning, … */
const ORDER: readonly ModuleState['module'][] = ['WORKFLOWS', 'KNOWLEDGE', 'POSTS', 'PLANNING', 'WHITEBOARD', 'SERVICE_DESK', 'ASSETS', 'TIME', 'GOALS', 'INSIGHT', 'AGENTS'];
export const inProductOrder = <T extends { readonly module: ModuleState['module'] }>(states: readonly T[]): readonly T[] =>
  [...states].sort((a, b) => (ORDER.indexOf(a.module) >>> 0) - (ORDER.indexOf(b.module) >>> 0));

/** The message codes of a product's or a base card's name, line and core. */
export function productCodes(key: string): { readonly name: string; readonly about: string; readonly core: string; readonly need: string } {
  const at = `app.products.${key.toLowerCase()}`;
  return { name: `${at}.name`, about: `${at}.about`, core: `${at}.core`, need: `${at}.need` };
}

/** The message code of an option's name: the settings file view reads the same. */
export const optionNameCode = (option: Pick<ModuleOption, 'module' | 'option'>): string =>
  `app.products.${option.module.toLowerCase()}.${option.option}`;

/**
 * The options each hub decides alone and the workspace never stores (`setModuleOption`: the
 * Wiki's *Drafts*): the administration offers no switch for them.
 */
const HUB_ALONE: ReadonlySet<string> = new Set(['KNOWLEDGE.drafts']);

/** The options the administration lists: every option but those a hub decides alone. */
export function workspaceOptions(options: readonly ModuleOption[] | undefined): ModuleOption[] {
  return (options ?? []).filter((option) => !HUB_ALONE.has(`${option.module}.${option.option}`));
}

/** Whether the workspace allows the option: `ON` or `AVAILABLE`, or a flag that is true. */
export function isAllowed(option: Pick<ModuleOption, 'value'>): boolean {
  return option.value === true || option.value === 'ON' || option.value === 'AVAILABLE';
}

/**
 * What the option's *Allowed* switch writes at the workspace: a flag its own on or off; any other
 * option allowed outside the standard set, or not allowed. The standard set is the block's.
 */
export function allowedWrite(option: Pick<ModuleOption, 'kind'>, next: boolean): 'ON' | 'AVAILABLE' | 'OFF' {
  if (!next) return 'OFF';
  return option.kind === 'FLAG' ? 'ON' : 'AVAILABLE';
}

/** The options the standard set may hold: allowed, and not a flag (`module.option_value_invalid`). */
export function standardCandidates(options: readonly ModuleOption[]): ModuleOption[] {
  return options.filter((option) => option.kind === 'CHOICE' && isAllowed(option));
}

/** The options in the standard set now: those the workspace holds `ON`. */
export function standardSetOf(options: readonly ModuleOption[]): string[] {
  return standardCandidates(options).filter((option) => option.value === 'ON').map((option) => option.option);
}

/** What saving the block sends: every candidate, in the set or allowed outside it. */
export function standardSetBody(options: readonly ModuleOption[], chosen: readonly string[]): { options: Record<string, 'ON' | 'AVAILABLE'> } {
  return {
    options: Object.fromEntries(standardCandidates(options).map((option) => [option.option, chosen.includes(option.option) ? 'ON' : 'AVAILABLE'])),
  };
}

/**
 * The lock above the workspace, as the card's tag and reason (UC-WRK-50 check 9): the level that
 * decided it, never a guess. Nothing where nothing above locks it.
 */
export function lockOf(state: Pick<ModuleState, 'locked_by'>): { readonly tag: string; readonly reason: string } | undefined {
  if (state.locked_by === 'PLAN') return { tag: 'app.products.locked_plan', reason: 'app.products.locked_plan_reason' };
  if (state.locked_by === 'INSTANCE') return { tag: 'app.products.locked_installation', reason: 'app.products.locked_installation_reason' };
  return undefined;
}

/** An option's lock above the workspace, in the same words. */
export const optionLockOf = (option: Pick<ModuleOption, 'locked_by'>) => lockOf(option);

/** What an option needs, by the names a reader knows: another option or a product. */
export function needsOf(option: Pick<ModuleOption, 'needs'>, name: (code: string) => string): string[] {
  return option.needs.map((need) => {
    const [module, key] = need.split('.');
    return key ? name(`app.products.${module}.${key}`) : name(productCodes(module ?? need).need);
  });
}
