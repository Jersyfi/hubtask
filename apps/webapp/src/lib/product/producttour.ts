// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A product's tour (user-experience.md §3.4): three steps on its home - where to create, where to
 * find it again, where to configure it - and the first visit's mark, which is the first of them,
 * once per person. Pure, tested beside; `producttour.svelte.ts` walks it.
 *
 * Where to configure is the product's switch on *Modules*, which carries the link to the product's
 * own settings where it has them; a reader who does not reach the administration has no such step,
 * because the tour would take them to an address that shows them nothing. Any other step whose
 * element does not arrive is passed over.
 */

import { productOf } from '../navigation.ts';

export type ProductStepId = 'create' | 'find' | 'configure';

export interface ProductStep {
  readonly id: ProductStepId;
  readonly route: string;
  readonly selector: string;
  readonly side: 'block-end' | 'inline-end';
}

/**
 * The steps of `module`'s tour, or none for a module without a home: three, or the first two for a
 * reader who does not reach the administration (`reachesAdministration`).
 */
export function productTourSteps(module: string, reachesAdministration: boolean): readonly ProductStep[] {
  const row = productOf(module);
  if (!row) return [];
  const steps: ProductStep[] = [
    // The product's create act: the page head's one primary, or the empty home's where the head
    // leaves it to the empty state.
    { id: 'create', route: row.path, selector: 'header.head .primary button, [data-tour="product-create"]', side: 'block-end' },
    // Its row in the column, which only `expanded` pins; elsewhere the step is passed over.
    { id: 'find', route: row.path, selector: `[data-tour="hubs"] [data-node="${row.id}"]`, side: 'inline-end' },
  ];
  if (reachesAdministration) steps.push({ id: 'configure', route: '/administration/modules', selector: `li[data-module="${module}"]`, side: 'block-end' });
  return steps;
}

/**
 * The module whose home `routeName` is, where it is one. A tab the address names (`?tab=`) is not
 * the home's first: the tour's first step would take the reader away from it to the home.
 */
export function homeModuleOf(routeName: string | null | undefined, homes: readonly { readonly module: string; readonly routes: readonly string[] }[], query: Readonly<Record<string, string>> = {}): string | undefined {
  return routeName && query['tab'] === undefined ? homes.find((row) => row.routes[0] === routeName)?.module : undefined;
}

/**
 * Whether an address asks the home for an act (`?new=`, `?start=`): that visit is no first visit,
 * also once the home has taken the act out of its address, since the tour's navigation would drop it.
 */
export function asksAnAct(query: Readonly<Record<string, string>> = {}): boolean {
  return query['new'] !== undefined || query['start'] !== undefined;
}

/**
 * Whether the first visit's mark stands for `module` now: never seen by this person, the account
 * known, and nothing else leading them: not while the starter or the base tour is open (§3.1). A
 * base tour never taken does not hold the mark back.
 */
export function marksFirstVisit(
  module: string | undefined,
  account: { readonly products_seen?: readonly string[] } | undefined,
  busy: { readonly baseTourOpen: boolean; readonly baseTourMayStart: boolean },
): boolean {
  if (!module || !account) return false;
  if (busy.baseTourOpen || !busy.baseTourMayStart) return false;
  return !(account.products_seen ?? []).includes(module);
}

/** The list written back once `module`'s mark was seen: the account's, with it at the end, once. */
export function withSeen<M extends string>(seen: readonly M[] | undefined, module: M): M[] {
  const list = [...(seen ?? [])];
  return list.includes(module) ? list : [...list, module];
}
