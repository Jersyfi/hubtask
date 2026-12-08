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
  /**
   * The ladder's levels, top first, each with the name the template gives it and the types it
   * offers on it (what colours the level); empty where the bundle brings none.
   */
  readonly ladder: readonly { readonly key: string; readonly name?: string; readonly entryTypes?: readonly string[] }[];
  /** The types whose workflow it sets, by key. */
  readonly workflows: readonly string[];
  /** The views it adds, by name. */
  readonly views: readonly string[];
  /** The pages it adds, by title. */
  readonly pages: readonly string[];
  readonly others: readonly Change[];
  readonly already: readonly Module[];
  readonly relevel: ConfigTemplatePlan['relevel'];
  readonly kept: number;
  /** The options the hub had switched off itself and the bundle turns on: a change, never "overwrites nothing". */
  readonly overrides: readonly { readonly module: Module; readonly option: string }[];
}

const isOn = (value: unknown): boolean => value === 'ON' || value === true;
const isOff = (value: unknown): boolean => value === 'OFF' || value === false;
const optionsOf = (block: Block): Readonly<Record<string, unknown>> =>
  (block?.['options'] && typeof block['options'] === 'object' ? block['options'] : {}) as Readonly<Record<string, unknown>>;

/** Blocks a row of the sheet already says: a ladder's settings with *Levels*, a type's workflow with *Types and forms*. */
const FOLDED: ReadonlySet<string> = new Set(['structure', 'scheme']);

export function bundleSheet(plan: Plan): BundleSheet {
  const products: { module: Module; options: string[] }[] = [];
  const views: string[] = [];
  const pages: string[] = [];
  const others: Change[] = [];
  const workflows: string[] = [];
  const overrides: { module: Module; option: string }[] = [];
  let ladder: { key: string; name?: string; entryTypes?: readonly string[] }[] = [];
  for (const change of plan.changes) {
    if (change.section === 'modules') {
      const before = optionsOf(change.before);
      const switchedOn = isOn(change.after?.['switch']) && !isOn(change.before?.['switch']);
      // A product switched on brings every option on in it; one already on, only those it turns on.
      const options = Object.entries(optionsOf(change.after)).filter(([key, value]) => isOn(value) && (switchedOn || !isOn(before[key]))).map(([key]) => key);
      if (switchedOn || options.length > 0) products.push({ module: change.key.toUpperCase() as Module, options });
      for (const option of options) if (isOff(before[option])) overrides.push({ module: change.key.toUpperCase() as Module, option });
    } else if (change.section === 'structure' && change.key === 'ladder') {
      const rungs = Array.isArray(change.after?.['value']) ? (change.after['value'] as readonly { key?: unknown; name?: unknown; entry_types?: unknown }[]) : [];
      ladder = rungs.flatMap((rung) => {
        if (typeof rung.key !== 'string') return [];
        const types = Array.isArray(rung.entry_types) ? rung.entry_types.filter((each): each is string => typeof each === 'string') : [];
        return [{
          key: rung.key,
          ...(typeof rung.name === 'string' && rung.name.trim() !== '' ? { name: rung.name } : {}),
          ...(types.length > 0 ? { entryTypes: types } : {}),
        }];
      });
    } else if (change.section === 'scheme' && change.op === 'ADD') {
      workflows.push(change.key);
    } else if (change.section === 'views' && change.op === 'ADD') {
      const name = change.after?.['name'];
      views.push(typeof name === 'string' && name.trim() !== '' ? name : change.key);
    } else if (change.section === 'template_pages' && change.op === 'ADD') {
      const title = change.after?.['title'];
      if (typeof title === 'string' && title.trim() !== '') pages.push(title);
    } else if (change.op === 'ADD' && !FOLDED.has(change.section)) {
      others.push(change);
    }
  }
  // The workflows a bundle gives its types are what *Types and forms* is.
  const workflowsProduct = products.find((each) => each.module === 'WORKFLOWS');
  if (workflowsProduct && !workflowsProduct.options.includes('types_forms') && plan.changes.some((change) => change.section === 'scheme' && change.op === 'ADD')) {
    workflowsProduct.options.unshift('types_forms');
  }
  const named = new Set(products.map((each) => each.module));
  const blocks = ((plan.document as Record<string, unknown> | undefined)?.['modules'] ?? {}) as Readonly<Record<string, Block>>;
  const already = Object.entries(blocks)
    .filter(([, block]) => isOn(block?.['switch']))
    .map(([key]) => key.toUpperCase() as Module)
    .filter((module) => !named.has(module));
  return {
    products, ladder, workflows, views, pages, others, already,
    relevel: plan.relevel,
    kept: plan.upgrade.filter((row) => row.state === 'KEPT').length,
    overrides,
  };
}

/** A block a bundle adds, by the name it carries, else its key: a rule's name, a field's label. */
export const addedName = (change: Change): string => {
  const name = change.after?.['name'] ?? change.after?.['title'] ?? change.after?.['label'];
  return typeof name === 'string' && name.trim() !== '' ? name : change.key;
};

/** The other blocks a bundle adds, by section in their first order: *Rules (7)*. */
export function othersBySection(others: readonly Change[]): readonly { readonly section: string; readonly names: readonly string[] }[] {
  const out = new Map<string, string[]>();
  for (const change of others) out.set(change.section, [...(out.get(change.section) ?? []), addedName(change)]);
  return [...out].map(([section, names]) => ({ section, names }));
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
