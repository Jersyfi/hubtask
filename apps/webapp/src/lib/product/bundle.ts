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
  /** The ladder's levels, top first, each with the name the template gives it; empty where the bundle brings none. */
  readonly ladder: readonly { readonly key: string; readonly name?: string }[];
  /** The views it adds, by name. */
  readonly views: readonly string[];
  /** The pages it adds, by title. */
  readonly pages: readonly string[];
  readonly others: readonly Change[];
  readonly already: readonly Module[];
  readonly relevel: ConfigTemplatePlan['relevel'];
  readonly kept: number;
}

const isOn = (value: unknown): boolean => value === 'ON' || value === true;
const optionsOf = (block: Block): Readonly<Record<string, unknown>> =>
  (block?.['options'] && typeof block['options'] === 'object' ? block['options'] : {}) as Readonly<Record<string, unknown>>;

/** Blocks a row of the sheet already says: a ladder's settings with *Levels*, a type's workflow with *Types and forms*. */
const FOLDED: ReadonlySet<string> = new Set(['structure', 'scheme']);

export function bundleSheet(plan: Plan): BundleSheet {
  const products: { module: Module; options: string[] }[] = [];
  const views: string[] = [];
  const pages: string[] = [];
  const others: Change[] = [];
  let ladder: { key: string; name?: string }[] = [];
  for (const change of plan.changes) {
    if (change.section === 'modules') {
      const before = optionsOf(change.before);
      const switchedOn = isOn(change.after?.['switch']) && !isOn(change.before?.['switch']);
      // A product switched on brings every option on in it; one already on, only those it turns on.
      const options = Object.entries(optionsOf(change.after)).filter(([key, value]) => isOn(value) && (switchedOn || !isOn(before[key]))).map(([key]) => key);
      if (switchedOn || options.length > 0) products.push({ module: change.key.toUpperCase() as Module, options });
    } else if (change.section === 'structure' && change.key === 'ladder') {
      const rungs = Array.isArray(change.after?.['value']) ? (change.after['value'] as readonly { key?: unknown; name?: unknown }[]) : [];
      ladder = rungs.flatMap((rung) => (typeof rung.key === 'string'
        ? [typeof rung.name === 'string' && rung.name.trim() !== '' ? { key: rung.key, name: rung.name } : { key: rung.key }]
        : []));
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
  const workflows = products.find((each) => each.module === 'WORKFLOWS');
  if (workflows && !workflows.options.includes('types_forms') && plan.changes.some((change) => change.section === 'scheme' && change.op === 'ADD')) {
    workflows.options.unshift('types_forms');
  }
  const named = new Set(products.map((each) => each.module));
  const blocks = ((plan.document as Record<string, unknown> | undefined)?.['modules'] ?? {}) as Readonly<Record<string, Block>>;
  const already = Object.entries(blocks)
    .filter(([, block]) => isOn(block?.['switch']))
    .map(([key]) => key.toUpperCase() as Module)
    .filter((module) => !named.has(module));
  return {
    products, ladder, views, pages, others, already,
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
