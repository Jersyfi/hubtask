// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A bundle on an existing hub as its sheet lists it (scene #s10i, UC-WRK-50 check 12): read from
 * the plan the server answers with `add_only`, never computed here. Each product it switches on
 * with the options it adds, the ladder, the views and every other block it adds; the products it
 * uses that the hub has already; what becomes of entries on a level the ladder leaves out; and how
 * many of the hub's own values it keeps.
 */

import type { ConfigTemplatePlan, ModuleState } from '@hubtask/sync-engine';

type Module = ModuleState['module'];

type Plan = Pick<ConfigTemplatePlan, 'changes' | 'document' | 'relevel' | 'upgrade'>;
type Change = ConfigTemplatePlan['changes'][number];
type Block = Readonly<Record<string, unknown>> | null | undefined;

export interface BundleSheet {
  readonly products: readonly { readonly module: Module; readonly options: readonly string[] }[];
  /** The ladder's levels by key, top first; empty where the bundle brings none. */
  readonly ladder: readonly string[];
  /** The views it adds, by name. */
  readonly views: readonly string[];
  readonly others: readonly Change[];
  readonly already: readonly Module[];
  readonly relevel: ConfigTemplatePlan['relevel'];
  readonly kept: number;
}

const isOn = (value: unknown): boolean => value === 'ON' || value === true;
const optionsOf = (block: Block): Readonly<Record<string, unknown>> =>
  (block?.['options'] && typeof block['options'] === 'object' ? block['options'] : {}) as Readonly<Record<string, unknown>>;

export function bundleSheet(plan: Plan): BundleSheet {
  const products: { module: Module; options: string[] }[] = [];
  const views: string[] = [];
  const others: Change[] = [];
  let ladder: string[] = [];
  for (const change of plan.changes) {
    if (change.section === 'modules') {
      const before = optionsOf(change.before);
      const options = Object.entries(optionsOf(change.after)).filter(([key, value]) => isOn(value) && !isOn(before[key])).map(([key]) => key);
      const switchedOn = isOn(change.after?.['switch']) && !isOn(change.before?.['switch']);
      if (switchedOn || options.length > 0) products.push({ module: change.key.toUpperCase() as Module, options });
    } else if (change.section === 'structure' && change.key === 'ladder') {
      const rungs = Array.isArray(change.after?.['value']) ? (change.after['value'] as readonly { key?: unknown }[]) : [];
      ladder = rungs.map((rung) => rung.key).filter((key): key is string => typeof key === 'string');
    } else if (change.section === 'views' && change.op === 'ADD') {
      const name = change.after?.['name'];
      views.push(typeof name === 'string' && name.trim() !== '' ? name : change.key);
    } else if (change.op === 'ADD') {
      others.push(change);
    }
  }
  const named = new Set(products.map((each) => each.module));
  const blocks = ((plan.document as Record<string, unknown> | undefined)?.['modules'] ?? {}) as Readonly<Record<string, Block>>;
  const already = Object.entries(blocks)
    .filter(([, block]) => isOn(block?.['switch']))
    .map(([key]) => key.toUpperCase() as Module)
    .filter((module) => !named.has(module));
  return {
    products, ladder, views, others, already,
    relevel: plan.relevel,
    kept: plan.upgrade.filter((row) => row.state === 'KEPT').length,
  };
}

/**
 * The template a product came from (`ModuleState.bundle`, `template@version`), by its name where
 * the hub's list holds it, else by its key; nothing where no bundle switched it on.
 */
export function bundleFrom<T extends { readonly key: string }>(bundle: string | null | undefined, templates: readonly T[], name: (template: T) => string): string | undefined {
  if (!bundle) return undefined;
  const key = bundle.split('@')[0] ?? bundle;
  const template = templates.find((each) => each.key === key);
  return template ? name(template) : key;
}
