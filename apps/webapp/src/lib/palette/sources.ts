// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * What the palette may list, and nothing it may not (UC-WRK-27 check 2, P-05).
 *
 * **Nothing here decides a permission of its own.** The places and settings are the navigation's
 * lists (`navigation.ts`, design-system.md §11.3) with the frame's inputs; a collection's actions
 * ask the questions the collection's own screen asks, through the functions below, which that
 * screen calls too. Every answer "not known yet" is "not listed": before the manifest or the role
 * has arrived, nothing is shown as available (P-05).
 *
 * Pure, over `lib/data/capability.ts` and a translator handed in, so it is tested without mounting
 * anything; `Palette.svelte` hands it the live answers.
 */

import type { Capabilities, Container } from '@hubtask/sync-engine';

import { itemPermitted, rootTypes } from '../data/capability.ts';
import { archivalOf } from '../data/containers.ts';
import { layoutsOffered } from '../entries/layouts.ts';
import { levelWords } from '../data/levels.ts';
import { narrowedTo } from '../data/offer.ts';
import { modulesHere } from '../data/modules.ts';
import { collectionViews, isOwnPage, hubPlaces } from '../workspace/placeViews.ts';
import { DESTINATIONS, KEEPING, PRODUCTS, SETTINGS, account, administrationFor, instanceSection, primary, products, workspaceBand, type AccountAction, type SectionGroup } from '../navigation.ts';
import type { Area } from '../router.ts';
import type { Candidate } from './rows.ts';

/** Resolved text from a message code. The caller's `t`. */
export type Translate = (code: string, params?: Record<string, string>) => string;

/** What pressing a listed row does - the palette's own verbs, and nothing a screen does not offer. */
export type Target =
  | { readonly kind: 'route'; readonly path: string }
  | { readonly kind: 'account'; readonly action: AccountAction }
  | { readonly kind: 'search'; readonly line: string }
  | { readonly kind: 'open'; readonly containerId: string; readonly layout?: string; readonly add?: boolean }
  /** The one create dialog, for a hub or for a collection in `parentId`. */
  | { readonly kind: 'create'; readonly type: 'COLLECTION'; readonly parentId: string }
  | { readonly kind: 'capture' }
  /** A settings screen, opened at one of its rows: the element marked `data-setting` with `row`. */
  | { readonly kind: 'setting'; readonly path: string; readonly row: string }
  /** A product or one of its options added to a hub, with what it needs (`partoffers.ts`). */
  | { readonly kind: 'add-part'; readonly hubId: string; readonly module: string; readonly option?: string; readonly switchOn: boolean; readonly needs: readonly string[] };

/** A candidate row with what it leads to. */
export interface Offer extends Candidate {
  readonly target: Target;
  /** ADR-0032's area, where the row is one a build may treat differently. */
  readonly area?: Area;
}

// ---------------------------------------------------------------------------------------------
// A collection: whether one may create in it
// ---------------------------------------------------------------------------------------------

/**
 * Whether an entry may be created in this collection now: the reader's role there creates, the
 * collection is not put aside (itself or under its hub), and the installation offers a type that
 * may stand at its top level. `false` while the role or the manifest is unknown.
 *
 * The three conditions of the collection's own head - its primary action is present for the role
 * and carries a reason for the other two - so the palette and the screen cannot disagree.
 */
export function mayCreateIn(
  container: Container,
  role: string | null | undefined,
  manifest: Capabilities | undefined,
): boolean {
  if (container.type !== 'COLLECTION') return false;
  if (archivalOf(container) !== 'active') return false;
  if (rootTypes(narrowedTo(manifest, container.structure?.settings)).length === 0) return false;
  return itemPermitted(manifest, role, 'create', false) === true;
}

// ---------------------------------------------------------------------------------------------
// Hubs and collections
// ---------------------------------------------------------------------------------------------

/** A container the reader sees in the tree, with its hub where it is a collection. */
export interface Placed {
  readonly container: Container;
  readonly hub?: Container;
}

/** Folded for comparing names: two names that read alike are the ones a reader cannot tell apart. */
const sameName = (a: string, b: string) => a.trim().toLocaleLowerCase() === b.trim().toLocaleLowerCase();

/**
 * The hub a row is said to be in, where it needs saying: only for a collection whose name another
 * listed container shares. Elsewhere the name is the row.
 */
export function contextOf(placed: Placed, all: readonly Placed[]): string | undefined {
  if (!placed.hub) return undefined;
  const isShared = all.some((other) => other.container.id !== placed.container.id && sameName(other.container.name, placed.container.name));
  return isShared ? placed.hub.name : undefined;
}

/** Every hub and collection as a row that opens it. Put-aside ones are not in the tree's reads. */
export function containerOffers(all: readonly Placed[]): readonly Offer[] {
  return all
    .filter((placed) => archivalOf(placed.container) !== 'archived')
    .map((placed) => ({
      kind: 'container' as const,
      id: placed.container.id,
      label: placed.container.name,
      context: contextOf(placed, all),
      target: { kind: 'open' as const, containerId: placed.container.id },
    }));
}

/**
 * What one collection the reader matched by name offers: a search inside it, each layout it is
 * shown in, and a new entry in it where `mayCreateIn` says so.
 *
 * The search names the collection by its **id**, which the search screen resolves as readily as a
 * name and which two collections of one name in two hubs cannot share.
 */
export function collectionOffers(
  placed: Placed,
  all: readonly Placed[],
  input: {
    readonly role: string | null | undefined;
    readonly manifest: Capabilities | undefined;
    readonly drawable: readonly string[];
    readonly t: Translate;
  },
): readonly Offer[] {
  const { container } = placed;
  if (container.type !== 'COLLECTION') return [];
  const { t } = input;
  const name = container.name;
  const context = contextOf(placed, all);
  const offers: Offer[] = [
    {
      kind: 'action',
      id: `search-in:${container.id}`,
      label: t('app.palette.search_in', { name }),
      context,
      target: { kind: 'search', line: `in:${container.id}` },
    },
  ];
  for (const layout of layoutsOffered(container, input.manifest, input.drawable)) {
    offers.push({
      kind: 'action',
      id: `open-as:${container.id}:${layout}`,
      label: t('app.palette.open_as', { name, layout }),
      context,
      target: { kind: 'open', containerId: container.id, layout },
    });
  }
  if (mayCreateIn(container, input.role, input.manifest)) {
    const roots = rootTypes(narrowedTo(input.manifest, container.structure?.settings));
    offers.push({
      kind: 'action',
      id: `new-in:${container.id}`,
      label: levelWords(container.structure?.settings, roots.length === 1 ? (roots[0] ?? '') : '', t).newIn(name),
      context,
      target: { kind: 'open', containerId: container.id, add: true },
    });
  }
  return offers;
}

/**
 * A hub or a collection the reader matched by name offers its views as *Go to <place> › <tab>*
 * (user-experience.md §5.3), the tabs its strip draws. `hubOn` is the answer of the hub (a
 * collection's own hub); before it arrives nothing is listed, because the workspace's set may be
 * wider than the hub's (UC-INS-21 check 3, P-05). A desk's portal and a collection's sprints are
 * left out: whether a collection acts as a desk or runs sprints needs reads the palette does not
 * make; the collection's own screen offers both.
 */
export function placeTabOffers(
  placed: Placed,
  workspaceOn: readonly string[] | undefined,
  hubOn: readonly string[] | undefined,
  t: Translate,
): readonly Offer[] {
  const { container } = placed;
  if (hubOn === undefined || archivalOf(container) !== 'active') return [];
  const on = modulesHere(workspaceOn, hubOn);
  return (container.type === 'HUB' ? hubPlaces(container.id, on) : collectionViews({ id: container.id, modulesOn: on }).filter(isOwnPage))
    .map((tab) => ({
      kind: 'action' as const,
      id: `go-to:${container.id}:${tab.id}`,
      label: t('app.place_tabs.go_to', { place: container.name, tab: tab.code ? t(tab.code) : (('name' in tab ? tab.name : undefined) ?? '') }),
      target: { kind: 'route' as const, path: tab.href },
    }));
}

// ---------------------------------------------------------------------------------------------
// Places and settings
// ---------------------------------------------------------------------------------------------

/** What the frame knows about the reader that decides which places and settings they reach. */
export interface Reach {
  /** `READ` on the workspace: the jumble is theirs. `undefined` while unknown. */
  readonly hasJumble: boolean | undefined;
  readonly isAdministrationReachable: boolean;
  readonly isInstanceReachable: boolean;
  readonly isSingleWorkspace: boolean;
  readonly isPrivateHubsReadable: boolean;
  readonly hasAnyPrivateHub: boolean;
  readonly hasSeveralPeople: boolean;
  /** The modules switched on; a module's page is offered only where it is on. */
  readonly modulesOn?: readonly string[];
  /** The options in use at the workspace; a page an option brings is offered only where it is. */
  readonly optionsOn?: readonly string[];
  /** The options in use in any hub; a place an option brings is offered only where one is. */
  readonly optionsAnywhere?: readonly string[];
}

function sectionOffers(groups: readonly SectionGroup[], area: Area, section: string, t: Translate): Offer[] {
  return groups
    .filter((group) => group.id !== 'back')
    .flatMap((group) => group.rows)
    .map((row) => ({
      kind: 'place' as const,
      id: `${area}:${row.id}`,
      label: t(row.titleCode ?? row.code),
      ...(row.words ? { keywords: t(row.words) } : {}),
      context: section,
      area,
      target: { kind: 'route' as const, path: row.path },
    }));
}

/**
 * The places and settings pages this reader reaches, each once: the navigation's places, the
 * keeping band, the account group, Your settings, the administration where it is theirs and the
 * installation for an operator. A page reached two ways is listed under the first.
 */
/**
 * The go-tos *Schnell* lists before anything is typed (§6.11): Today, the inbox, what waits for
 * one's yes and each product switched on - the column's own places and routes, as acts, so they
 * stand with *Create …*. Typed, the places are found as places instead.
 */
export function goToOffers(reach: Reach, t: Translate): readonly Offer[] {
  const places = primary({ hasJumble: reach.hasJumble === true, modulesOn: reach.modulesOn, optionsOn: reach.optionsAnywhere }).flatMap((destination) =>
    destination.target.kind === 'route' && destination.id !== 'search' ? [{ id: destination.id, code: destination.code, path: destination.target.path }] : [],
  );
  const owned = products({ modulesOn: reach.modulesOn }).map((row) => ({ id: `product:${row.id}`, code: row.code, path: row.path }));
  return [...places, ...owned].map((each): Offer => ({ kind: 'action', id: `goto:${each.id}`, label: t('app.palette.go_to', { place: t(each.code) }), target: { kind: 'route', path: each.path } }));
}

/** A go-to's mark: its place's in the column. */
export function goToIcon(id: string): string {
  const place = id.replace(/^goto:/u, '');
  return place.startsWith('product:')
    ? (PRODUCTS.find((row) => `product:${row.id}` === place)?.icon ?? 'arrow-right')
    : (DESTINATIONS.find((destination) => destination.id === place)?.icon ?? 'arrow-right');
}

export function placeOffers(reach: Reach, t: Translate): readonly Offer[] {
  const offers: Offer[] = [
    ...primary({ hasJumble: reach.hasJumble === true, modulesOn: reach.modulesOn, optionsOn: reach.optionsAnywhere }).flatMap((destination): Offer[] =>
      destination.target.kind === 'route'
        ? [{ kind: 'place', id: destination.id, label: t(destination.code), ...(destination.words ? { keywords: t(destination.words) } : {}), area: destination.area, target: { kind: 'route', path: destination.target.path } }]
        : [],
    ),
    // One source per product switched on (user-experience.md §5.3), found by its name and its
    // synonyms - *SLA* finds the service desk, *wiki* the pages.
    ...products({ modulesOn: reach.modulesOn }).map(
      (row): Offer => ({ kind: 'place', id: `product:${row.id}`, label: t(row.code), keywords: t(row.words), context: t('app.nav.products'), target: { kind: 'route', path: row.path } }),
    ),
    ...workspaceBand({ isAdministrationReachable: reach.isAdministrationReachable }).map(
      (row): Offer => ({ kind: 'place', id: row.id, label: t(row.code), area: 'administration', target: { kind: 'route', path: row.path } }),
    ),
    ...KEEPING.map((row): Offer => ({ kind: 'place', id: row.id, label: t(row.code), target: { kind: 'route', path: row.path } })),
    ...account({
      isAdministrationReachable: reach.isAdministrationReachable,
      isInstanceReachable: reach.isInstanceReachable,
      isSingleWorkspace: reach.isSingleWorkspace,
    }).map(
      (destination): Offer => ({
        kind: 'place',
        id: destination.id,
        label: t(destination.code),
        area: destination.area,
        // The one place-row with a key of its own: `?` opens help.
        shortcut: destination.id === 'help' ? 'help' : undefined,
        target:
          destination.target.kind === 'action'
            ? { kind: 'account', action: destination.target.action }
            : { kind: 'route', path: destination.target.kind === 'route' ? destination.target.path : '/' },
      }),
    ),
    ...sectionOffers(SETTINGS, 'profile', t('app.nav.profile'), t),
    ...(reach.isAdministrationReachable
      ? sectionOffers(administrationFor(reach), 'administration', t('app.admin.nav'), t)
      : []),
    ...(reach.isInstanceReachable
      ? sectionOffers(instanceSection({ isSingleWorkspace: reach.isSingleWorkspace }), 'instance', t('app.instance.nav'), t)
      : []),
  ];
  const seen = new Set<string>();
  return offers.filter((offer) => {
    const where = offer.target.kind === 'route' ? offer.target.path : `${offer.target.kind}:${offer.id}`;
    if (seen.has(where)) return false;
    seen.add(where);
    return true;
  });
}
