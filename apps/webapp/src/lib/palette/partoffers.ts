// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The search answering a product or one of its parts with the offer to add it to the hub one stands
 * in (concept §7.8: "sprints" finds *Add Planning with Sprints to …*). Only to a person who may
 * shape that hub, only for what the hub does not use and the levels above allow, and only for the
 * part whose name was typed: the act is found where the need shows, never listed unasked (P-05).
 *
 * What it also adds is said beside the row before it acts (rule B-3). Pure, over a translator.
 */

import type { Container, ModuleOption, ModuleState } from '@hubtask/sync-engine';

import { archivalOf } from '../data/containers.ts';
import { alsoAdds, isOffered } from '../product/addsheet.ts';
import { optionNameCode, productCodes } from '../product/catalogue.ts';
import { notAllowedHere, unmetNeeds } from '../product/hub.ts';
import { score } from './rank.ts';
import type { Offer, Translate } from './sources.ts';

type Module = ModuleState['module'];

/** What the reader may add where they stand, as the hub's ＋ Add and *Settings → Products* ask it. */
export interface PartReach {
  /** The hub the reader stands in. */
  readonly hub: Container | undefined;
  /** `STRUCTURE` on that hub; `false` while unknown. */
  readonly mayShapeHub: boolean;
  /** The hub's products and options (`GET /tenant/modules?hub_id=`); undefined until read. */
  readonly states: readonly ModuleState[] | undefined;
  /** The products on at the workspace; undefined until read. */
  readonly workspaceOn: readonly string[] | undefined;
  /** A flag option opens something to people without an account and asks MANAGE_MEMBERS too. */
  readonly mayOpenToOutsiders: boolean;
}

/** The writes an offer makes, in order: the product where it is off, each need, the option. */
export interface PartAdd {
  readonly hubId: string;
  readonly module: Module;
  readonly option?: string;
  /** Whether the product is switched on first: it is not in use at the hub yet. */
  readonly switchOn: boolean;
  /** What adding it brings along, as `module` or `module.option` keys. */
  readonly needs: readonly string[];
}

const needName = (need: string, t: Translate): string => {
  const [module, key] = need.split('.');
  return key ? t(`app.products.${module}.${key}`) : t(productCodes(module ?? need).name);
};

/**
 * The offers for what was typed: a product's name finds *Add <product> to <hub>*, an option's name
 * *Add <product> with <option> to <hub>*, or *Add <option> to <hub>* where the product is in use.
 */
export function partOffers(reach: PartReach, words: string, t: Translate, locale?: string): readonly (Offer & { readonly add: PartAdd })[] {
  const { hub, states } = reach;
  if (!hub || !reach.mayShapeHub || !states || reach.workspaceOn === undefined || words.trim() === '') return [];
  if (archivalOf(hub) !== 'active') return [];
  const productsOn = states.filter((state) => state.on).map((state) => state.module);
  const allOptions = states.flatMap((state) => state.options ?? []);
  const typed = (name: string) => score(name, words, locale) > 0;
  const offers: (Offer & { readonly add: PartAdd })[] = [];
  const offer = (id: string, what: string, add: PartAdd) => {
    const also = add.needs.map((need) => needName(need, t));
    offers.push({
      kind: 'action',
      id: `add-part:${id}`,
      label: t('app.palette.add_to', { what, hub: hub.name }),
      ...(also.length > 0 ? { context: t('app.products.add.also_adds', { products: also.join(', ') }) } : {}),
      target: { kind: 'add-part', ...add },
      add,
    });
  };
  for (const state of states) {
    if (!state.on && !isOffered(state, reach.workspaceOn)) continue;
    const product = t(productCodes(state.module).name);
    const productNeeds = state.on ? [] : alsoAdds(state.module, states);
    if (!state.on && typed(product)) offer(state.module, product, { hubId: hub.id, module: state.module, switchOn: true, needs: productNeeds });
    for (const option of state.options ?? []) {
      if (!mayAdd(option, reach)) continue;
      const part = t(optionNameCode(option));
      if (!typed(part)) continue;
      offer(`${state.module}.${option.option}`, state.on ? part : t('app.palette.product_with', { product, part }), {
        hubId: hub.id,
        module: state.module,
        option: option.option,
        switchOn: !state.on,
        needs: [...productNeeds, ...unmetNeeds(option, allOptions, productsOn)],
      });
    }
  }
  return offers;
}

function mayAdd(option: ModuleOption, reach: PartReach): boolean {
  if (option.on || notAllowedHere(option)) return false;
  return option.kind !== 'FLAG' || reach.mayOpenToOutsiders;
}
