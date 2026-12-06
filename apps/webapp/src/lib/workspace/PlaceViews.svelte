<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One view bar per object (the navigation concept §3): a hub tool's own tabs, or a collection's
  // views, under the place's head - never the hub's products, which are rows of the sidebar's hub
  // level, and never a second strip. Nothing is drawn until the place's modules have answered, and
  // nothing where only one view would stand: a bar of one link is no choice.
  import { untrack, type Snippet } from 'svelte';
  import { ViewBar } from '@hubtask/design-system/components';

  import { holdsHere } from '../data/capability.svelte.ts';
  import { views as savedViews } from '../data/views.svelte.ts';
  import { layoutsOffered } from '../entries/layouts.ts';

  import { containers } from '../data/containers.svelte.ts';
  import { manifest } from '../data/capabilities.svelte.ts';
  import { modules, modulesHere } from '../data/modules.svelte.ts';
  import { entryTypesOffered } from '../data/entrytypes.ts';
  import { entryTypes } from '../data/entrytypes.svelte.ts';
  import { actsAsDesk } from '../portal/portal.ts';
  import { runsSprints } from '../data/sprints.svelte.ts';
  import { t } from '../i18n/i18n.svelte.ts';
  import { viewport } from '../frame/viewport.svelte.ts';
  import { collectionViews, toolViews, viewsOfPlace } from './placeViews.ts';

  interface Props {
    placeId: string;
    /** For a hub: the tool whose tabs are drawn (`plan`, `inventory`, `time`, `goals`). */
    tool?: string;
    /** The view the screen is. */
    current: string;
    /** The list's own name where it is not *List*: #s8's *Initiatives with progress*. */
    listName?: string;
    /** The current view is changed and not saved: what its dot says (scene viewcfg 1). */
    changed?: string;
    onnavigate: (path: string) => void;
    /** ＋ at the bar's end: a new view, where the screen can make one - an action, or a menu at the ＋. */
    add?: { readonly label: string; readonly onselect?: () => void; readonly menu?: Snippet<[{ close: () => void }]> };
    /** *Filter* and the like, at the bar's end. */
    tools?: Snippet;
  }
  const { placeId, tool, current, listName, changed, onnavigate, add, tools }: Props = $props();

  const place = $derived(containers.find(placeId));
  let placeModules = $state<readonly string[] | undefined>(undefined);
  // The options in use at the place: a view an option brings is drawn only where it is (`optionGates.ts`).
  let placeOptions = $state<readonly string[]>([]);
  $effect(() => {
    const at = placeId;
    placeModules = undefined;
    placeOptions = [];
    if (!at) return;
    return untrack(() => modules.here(at, (next) => {
      if (next.status !== 'ready') return;
      placeModules = next.data.modules_on;
      placeOptions = next.data.options_on ?? [];
    }));
  });
  // Whether the place uses sprints: their read is refused where the option is off, so not asked.
  const usesSprints = $derived(placeOptions.includes('planning.sprints'));

  const modulesOn = $derived(modulesHere(manifest.value?.modules_on, placeModules));
  const isCollection = $derived(place?.type === 'COLLECTION');
  // The types are read only where the portal could be a view: a collection with the desk on.
  $effect(() => {
    if (!isCollection || !modulesOn.includes('SERVICE_DESK')) return;
    return untrack(() => entryTypes.open());
  });
  const isDesk = $derived(
    place?.type === 'COLLECTION' && actsAsDesk(entryTypes.all, entryTypesOffered(place.structure?.settings, 'TASK'), place.parent_id),
  );
  const sprintsAt = $derived(isCollection && modulesOn.includes('PLANNING') && usesSprints ? placeId : undefined);
  let sprintsRun = $state(false);
  let sprintName = $state<string | undefined>(undefined);
  $effect(() => {
    const at = sprintsAt;
    sprintsRun = false;
    if (!at) return;
    return untrack(() => runsSprints(at, (runs, running) => { sprintsRun = runs; sprintName = running; }));
  });
  // A collection's saved views are views of its bar (§3).
  $effect(() => {
    if (!isCollection) return;
    const at = placeId;
    return untrack(() => savedViews.open(at));
  });
  // A hub's *Plan* shows *Sprints* only where one of its collections runs sprints (§6.3).
  const hubCollections = $derived(tool === 'plan' && !isCollection && modulesOn.includes('PLANNING') && usesSprints ? containers.collectionsOf(placeId).map((each) => each.id) : []);
  let sprintRunners = $state<readonly string[]>([]);
  $effect(() => {
    const ids = hubCollections;
    sprintRunners = [];
    return untrack(() => {
      const stops = ids.map((id) => runsSprints(id, (runs) => {
        sprintRunners = runs ? [...new Set([...sprintRunners, id])] : sprintRunners.filter((each) => each !== id);
      }));
      return () => stops.forEach((stop) => stop());
    });
  });
  const hubRunsSprints = $derived(sprintRunners.length > 0);
  const layouts = $derived(place && isCollection ? layoutsOffered(place, manifest.value) : []);
  // The budget is MANAGE_COSTS's (UC-TIM-08 check 1): no tab for anybody else (P-05).
  const mayCost = $derived(holdsHere('MANAGE_COSTS') === true || holdsHere('MANAGE_MEMBERS') === true);
  const entries = $derived(
    !place || placeModules === undefined
      ? []
      : isCollection
        ? collectionViews({
            id: placeId, modulesOn, optionsOn: placeOptions, isDesk, layouts: layouts.length > 0 ? layouts : undefined,
            runsSprints: sprintsRun || current === 'sprint' || current === 'backlog', sprintName,
            levels: (place.structure?.settings.ladder ?? []).map((rung) => rung.key),
            saved: viewsOfPlace(savedViews.of(placeId), placeId, place.parent_id).map((view) => ({ id: view.id, name: view.name, layout: view.layout, query: view.query, grouping: view.grouping })),
          })
        : toolViews(placeId, tool ?? '', { mayCost, optionsOn: placeOptions, runsSprints: hubRunsSprints || current === 'sprints' }),
  );
  const views = $derived(entries.map((entry) => ({ id: entry.id, label: entry.id === 'list' && listName ? listName : 'code' in entry && entry.code ? t(entry.code) : ('name' in entry ? (entry.name ?? '') : ''), href: entry.href, icon: entry.icon, ...(changed && entry.id === current ? { changed } : {}) })));
</script>

{#if place && (views.length > 1 || add || tools)}
  <ViewBar
    label={place.name}
    addLabel={add?.label}
    onadd={add?.onselect}
    addMenu={add?.menu}
    {tools}
    toolsLabel={t('app.nav.view_tools')}
    {views}
    {current}
    isCompact={viewport.isCompact}
    sheetTitle={t('app.nav.views_sheet')}
    closeLabel={t('app.sheet_close')}
    onnavigate={(id) => onnavigate(views.find((each) => each.id === id)?.href ?? '/')}
  />
{/if}
