// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What a product option unlocks in the web app (UC-WRK-50): one table every surface reads - a hub
 * tool's tab, a collection's view, a product home's tab, a place of the navigation, a saved view -
 * so a view whose option is out of use at its place is not drawn, rather than drawn and refused
 * (P-05). An option is named as `options_on` names it, `module.option`. A surface the table does
 * not name needs no option.
 */

/** The surfaces an option brings, by the id the surface is drawn under: `<kind>:<place>/<view>`. */
export const OPTION_GATES: Readonly<Record<string, string>> = {
  // A hub tool's tabs (`toolViews`).
  'tool:plan/releases': 'planning.releases',
  'tool:plan/sprints': 'planning.sprints',
  'tool:time/workload': 'time.capacity',
  'tool:time/budget': 'time.rates_budgets',
  // A collection's views (`collectionViews`).
  'collection:sprint': 'planning.sprints',
  'collection:backlog': 'planning.sprints',
  // A product home's tabs (`homeTabs`); the plans' roadmaps are the portfolios'.
  'home:PLANNING/sprints': 'planning.sprints',
  'home:PLANNING/releases': 'planning.releases',
  'home:PLANNING/roadmaps': 'goals.portfolios',
  'home:TIME/approvals': 'time.timesheets',
  'home:TIME/capacity': 'time.capacity',
  'home:GOALS/portfolios': 'goals.portfolios',
  // The navigation's places (`primary`, `administration`).
  'nav:approvals': 'workflows.approvals',
  'admin:levels': 'workflows.own_levels',
};

/**
 * The fields a saved view may filter, group or sort by that only an option's objects carry: a
 * template's *Sprint board* filters by `sprint_id` and is no view where sprints are out of use.
 */
export const FIELD_GATES: Readonly<Record<string, string>> = {
  sprint_id: 'planning.sprints',
  release_id: 'planning.releases',
  estimate: 'planning.estimates',
};

/**
 * A place an option brings that other modules send things to as well: drawn where any of them is
 * on, whatever the option. *Waiting for your yes* is also where an agent's held acts and a page's
 * reviews wait (ApprovalsView).
 */
export const ALSO_HELD: Readonly<Record<string, readonly string[]>> = {
  'nav:approvals': ['AGENTS', 'KNOWLEDGE'],
};

/** The option a surface needs, or nothing for one that needs none. */
export const optionOf = (surface: string): string | undefined => OPTION_GATES[surface];

/**
 * Whether a surface is drawn where `optionsOn` are in use, or where a module that also sends it
 * something is on (`ALSO_HELD`). Before the options are read (`undefined`) nothing an option
 * brings is drawn: the manifest's rule, nothing shown as available before it is.
 */
export function isUnlocked(surface: string, optionsOn: readonly string[] | undefined, modulesOn?: readonly string[]): boolean {
  const option = optionOf(surface);
  return option === undefined || (optionsOn ?? []).includes(option) || (ALSO_HELD[surface] ?? []).some((module) => modulesOn?.includes(module) === true);
}

/** A saved view as far as its options go: what it filters, groups and sorts by. */
export interface GatedView {
  readonly query?: Readonly<Record<string, unknown>> | null;
  readonly grouping?: Readonly<Record<string, unknown>> | null;
}

/**
 * The options a saved view needs: those of every field its filter, its sort and its grouping name.
 * The fields it only shows are left out - a column of an option out of use is not drawn, and the
 * view stands without it.
 */
export function viewNeeds(view: GatedView): readonly string[] {
  const fields = new Set<string>();
  const walk = (node: unknown): void => {
    if (Array.isArray(node)) {
      node.forEach(walk);
      return;
    }
    if (node === null || typeof node !== 'object') return;
    const record = node as Record<string, unknown>;
    if (typeof record['field'] === 'string') fields.add(record['field']);
    walk(record['nodes']);
  };
  walk(view.query?.['filter']);
  walk(view.query?.['sort']);
  if (typeof view.grouping?.['field'] === 'string') fields.add(view.grouping['field']);
  return [...new Set([...fields].flatMap((field) => (FIELD_GATES[field] ? [FIELD_GATES[field]] : [])))];
}

/** Whether a saved view is drawn where `optionsOn` are in use. */
export const isViewUnlocked = (view: GatedView, optionsOn: readonly string[] | undefined): boolean =>
  viewNeeds(view).every((option) => (optionsOn ?? []).includes(option));
