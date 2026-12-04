<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The module switches of one place (UC-INS-21): the workspace under *How we work → Modules*, or
  // one hub in its settings. One switch per module, with where its state comes from and whether a
  // level above locked it; a hub decides for itself inside what the workspace has on (check 3).
  //
  // **A switch acts at once**, as every single switch of the administration does - one row is not
  // a form. Switching off asks first and says that the data is kept and hidden (check 4). Switching
  // on needs no configuration step (check 2); at the workspace it asks one thing where hubs exist -
  // in which of them (check 13) - because it changes no hub by itself.
  //
  // **What a level above locked is not offered** (check 6): the control is switched off with the
  // reason, and the tag says the level that locked it. *Reset* hands a value set here back to the
  // level above, in the card's foot where it would change what the place uses.

  import { untrack } from 'svelte';

  import { Button, Callout, ChoiceCards, Dialog, Disclosure, IconButton, Inline, MoveCheck, ProductCard, ProgressBar, Spinner, StateLozenge, Switch, type MoveCheckItem } from '@hubtask/design-system/components';
  import type { ConfigTemplate, ConfigTemplateList, ModuleList, ModuleOption, ModuleReach, ModuleState, ResourceState } from '@hubtask/sync-engine';

  import { buckets } from '../data/buckets.svelte.ts';
  import { workflows } from '../data/workflows.svelte.ts';
  import { statusLabel } from '../data/workflows.ts';
  import { needsChoice, rowsInReach, strandedBy, type OffChoice, type RowReach, type SchemeRow } from './workflowsoff.ts';

  import ModuleOnQuestion from './ModuleOnQuestion.svelte';
  import HideQuestion from './HideQuestion.svelte';
  import ProductOptionsAdmin from './ProductOptionsAdmin.svelte';
  import ProductOptionsHub from './ProductOptionsHub.svelte';
  import { BASE, inProductOrder, lockOf, markOf, productCodes, workspaceOptions } from '../product/catalogue.ts';
  import { changesOf, isChangedHere, startedFrom } from '../product/hub.ts';
  import { bundleFrom } from '../product/bundle.ts';
  import { alsoAdds, isOffered } from '../product/addsheet.ts';
  import ViewAsFile from '../settings/ViewAsFile.svelte';
  import SectionFindings from '../settings/SectionFindings.svelte';
  import { asksFirst, isSetHere, moduleCodes, modules, offReach, unavailableBecause } from '../data/modules.svelte.ts';
  import { manifest } from '../data/capabilities.svelte.ts';
  import { containers } from '../data/containers.svelte.ts';
  import { toast } from '../frame/toasts.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import FailureNote from '../frame/FailureNote.svelte';
  import { newMarks } from '../product/newmark.svelte.ts';
  import { settingsOf, startsOf, switchedOn } from '../product/switchedon.ts';
  import { holdsHere, hubCreationHere } from '../data/capability.svelte.ts';
  import { config } from '../data/config.svelte.ts';
  import { createHubPath } from './createHub.ts';

  interface Props {
    /** The hub to switch for; absent is the workspace. */
    hubId?: string;
    /** Where a hub made from a *Start with…* template is opened. */
    onnavigate?: (path: string) => void;
    /** The workspace's *View as file*, opened from the page's head. */
    isFileOpen?: boolean;
    /** Whether the head draws *View as file*, so the list draws no trigger of its own. */
    isTriggerHidden?: boolean;
  }

  let { hubId, onnavigate, isFileOpen = $bindable(false), isTriggerHidden = false }: Props = $props();
  const place = $derived(hubId ? 'HUB' : 'WORKSPACE');
  /** Whom may shape the workspace is offered its switches; anybody else reads them as words (P-05). */
  const shapes = $derived(holdsHere('STRUCTURE') === true);
  /** Whether *Reset* would change what the place uses (UC-WRK-50 check 13), not only switch it on. */
  const resets = (state: ModuleState): boolean =>
    shapes && !state.locked_by && isSetHere(state, place)
    && (place === 'HUB' ? state.on !== (manifest.value?.modules_on ?? []).includes(state.module) : !state.on);
  /** The one product whose options stand unfolded on *Products* (scene #s10h). */
  let unfolded = $state<ModuleState['module'] | undefined>(undefined);

  let reading = $state<ResourceState<ModuleList>>({ status: 'idle' });
  $effect(() => {
    const at = hubId;
    return untrack(() => modules.at(at, (next) => (reading = next)));
  });
  const all = $derived(reading.status === 'ready' ? reading.data.modules : []);
  /** The workspace's options at a hub: the standard set a change of the hub's is counted against (#s10f). */
  let workspaceReading = $state<ResourceState<ModuleList>>({ status: 'idle' });
  $effect(() => {
    if (!hubId) return;
    return untrack(() => modules.at(undefined, (next) => (workspaceReading = next)));
  });
  const standardOf = (module: ModuleState['module']): readonly ModuleOption[] | undefined =>
    workspaceReading.status === 'ready' ? workspaceReading.data.modules.find((state) => state.module === module)?.options : undefined;
  /** The page's values as its part of the configuration document (configuration/ui.md A10). */
  const shown = $derived(
    all.map((state) => ({
      key: `module.${state.module.toLowerCase()}`,
      value: state.on,
      source: state.source,
      lockedBy: state.locked_by,
    })),
  );
  const readRefusal = $derived(
    reading.status === 'failed' ? renderProblem(reading.error, messages) : undefined,
  );

  /**
   * What each switch draws: the saved value, the reader's choice while it is written, and the
   * saved value again once the write fails or the switch-off waits for its question. Bound, so a
   * revert redraws the switch - a box set back by hand under a bound value stayed drawn off
   * after the write had switched the module on.
   */
  let drawn = $state<Record<string, boolean>>({});
  $effect(() => {
    drawn = Object.fromEntries(all.map((state) => [state.module, state.on]));
  });

  /** The module being switched, so its row shows progress. */
  let busy = $state<ModuleState['module'] | undefined>(undefined);
  /** The module whose switch-off is being asked about. */
  let confirming = $state<ModuleState | undefined>(undefined);
  let isConfirming = $state(false);
  /** Whom and what the switch-off being asked about reaches; the question stands without it. */
  let reach = $state<ResourceState<ModuleReach>>({ status: 'idle' });
  $effect(() => {
    const module = confirming?.module;
    const at = hubId;
    reach = { status: 'idle' };
    if (!module) return;
    return untrack(() => modules.reach(module, at, (next) => (reach = next)));
  });
  const reachLines = $derived(offReach(reach.status === 'ready' ? reach.data : undefined));

  // Switching Workflows off (UC-INS-21 check 14): a workflow stays in force on the
  // server with its module off, so the question lists what it strands - read while the module is
  // still on: the scheme, one preview of removing each row in reach, each board's columns - and
  // asks whether to convert those places to columns or only pause; nothing is chosen at first.
  const asksWorkflows = $derived(confirming?.module === 'WORKFLOWS');
  $effect(() => {
    if (!asksWorkflows) return;
    const at = hubId;
    return untrack(() => {
      const stops = [workflows.open()];
      if (at) stops.push(containers.openLevel(at));
      return () => stops.forEach((stop) => stop());
    });
  });
  const inReach = $derived.by((): SchemeRow[] | undefined => {
    const list = workflows.list;
    if (!asksWorkflows || !list) return undefined;
    if (hubId && containers.isLevelLoading(hubId)) return undefined;
    return rowsInReach(list.scheme, hubId, hubId ? containers.collectionsOf(hubId).map((each) => each.id) : []);
  });
  let reaches = $state<
    | { status: 'idle' | 'loading' }
    | { status: 'ready'; data: readonly RowReach[] }
    | { status: 'failed'; error: unknown }
  >({ status: 'idle' });
  $effect(() => {
    const rows = inReach;
    reaches = { status: rows ? 'loading' : 'idle' };
    if (!rows) return;
    let isCurrent = true;
    void Promise.all(rows.map(async (row) => ({
      row,
      preview: await workflows.previewScheme({ container_id: row.container_id, ...(row.entry_type ? { entry_type: row.entry_type } : {}) }),
    }))).then(
      (data) => { if (isCurrent) reaches = { status: 'ready', data }; },
      (error) => { if (isCurrent) reaches = { status: 'failed', error }; },
    );
    return () => { isCurrent = false; };
  });
  const reached = $derived(reaches.status === 'ready' ? reaches.data : undefined);
  // The places and boards named in the question: their names and the columns that show each status.
  $effect(() => {
    const ids = [...new Set([...(reached ?? []).map((each) => each.row.container_id), ...(reached ?? []).flatMap((each) => each.preview.moves.map((move) => move.collection_id))])];
    if (ids.length === 0) return;
    return untrack(() => {
      const stops = ids.flatMap((id) => [containers.openSingle(id), buckets.open(id)]);
      return () => stops.forEach((stop) => stop());
    });
  });
  const stranded = $derived(reached ? strandedBy(reached, workflows.list?.data ?? [], (id) => buckets.of(id)) : undefined);
  let offChoice = $state<OffChoice>(undefined);
  /**
   * Converting: how many places the run set out to convert, those done so far, the one at, and why
   * it stopped. The count is the run's own, taken when it starts: each write changes the scheme,
   * and the question's reading of what is stranded follows it.
   */
  let converting = $state<{ total: number; done: number; at?: string; failure?: string } | undefined>(undefined);
  /** Under way, the question gives way to the run; stopped, it comes back with how far it came. */
  const isConverting = $derived(converting !== undefined && converting.failure === undefined);

  /** A place as the question names it: a collection with its hub, a hub with all its collections. */
  function placeName(id: string): string {
    const place = containers.find(id);
    if (!place) return t('app.modules.off_wf_unknown');
    if (place.type === 'HUB') return t('app.modules.off_wf_hub_place', { hub: place.name });
    const hub = place.parent_id ? containers.find(place.parent_id) : undefined;
    return hub ? t('app.modules.off_wf_collection_place', { collection: place.name, hub: hub.name }) : place.name;
  }
  function statusName(collectionId: string, key: string): string {
    const row = reached?.find((each) => each.preview.moves.some((move) => move.collection_id === collectionId));
    const shape = workflows.list?.data.find((each) => each.key === row?.row.workflow)?.published;
    const status = shape?.statuses.find((each) => each.key === key);
    return status ? statusLabel(status, t) : key;
  }
  function columnAfter(collectionId: string, columnId: string | undefined): string {
    const columns = buckets.of(collectionId);
    const column = columns.find((each) => each.id === columnId);
    if (column) return column.name;
    return columns[0] ? t('app.modules.off_wf_first_column', { column: columns[0].name }) : t('app.modules.off_wf_no_board');
  }

  /** Removes each scheme row in reach, then switches off; a failure stops and keeps the module on. */
  async function convertAndSwitchOff(state: ModuleState) {
    const rows = reached?.map((each) => each.row) ?? [];
    const total = rows.length;
    converting = { total, done: 0 };
    for (const row of rows) {
      converting = { total, done: converting.done, at: placeName(row.container_id) };
      try {
        await workflows.setScheme({ container_id: row.container_id, ...(row.entry_type ? { entry_type: row.entry_type } : {}) });
      } catch (error) {
        converting = { total, done: converting.done, failure: renderProblem(error as never, messages).message };
        return;
      }
      converting = { total, done: converting.done + 1 };
    }
    // The last step drawn in the run is the switch itself; a refused switch is said on its row.
    await send(state, 'OFF');
    converting = undefined;
    isConfirming = false;
    confirming = undefined;
    toast.show({ text: t('app.modules.off_wf_converted', { count: rows.length }), tone: 'success' });
  }
  /** What switching Workflows off reaches, as the question's framed list (the draft's order). */
  const consequences = $derived.by((): MoveCheckItem[] => {
    const items: MoveCheckItem[] = [];
    if (stranded && stranded.places.length > 0) {
      items.push({ id: 'places', tone: 'warning', text: t('app.modules.off_wf_places', { count: stranded.places.length }), detail: stranded.places.map(placeName).join(' · ') });
    }
    if (stranded && stranded.open > 0) {
      items.push({ id: 'open', tone: 'warning', text: t('app.modules.off_wf_open', { count: stranded.open }), ...(stranded.stuck > 0 ? { detail: t('app.modules.off_wf_stuck', { count: stranded.stuck }) } : {}) });
    }
    const rules = reachLines.find((line) => line.code === 'app.modules.off_rules');
    if (rules) items.push({ id: 'rules', tone: 'warning', icon: 'pause', text: t(rules.code, rules.params), way: { label: t('app.modules.off_rules_view'), href: '/administration/rules' } });
    const people = reachLines.find((line) => line.code === 'app.modules.off_people');
    items.push(people
      ? { id: 'kept', tone: 'ok', icon: 'info', text: t(people.code, people.params), detail: t('app.modules.off_wf_kept') }
      : { id: 'kept', tone: 'ok', icon: 'info', text: t('app.modules.off_wf_kept') });
    return items;
  });
  let isWhereOpen = $state(true);
  const offPrimary = $derived.by(() => {
    if (!asksWorkflows) return { label: t('app.modules.off_confirm'), tone: 'danger' as const, onclick: confirmOff };
    if (reaches.status === 'loading' || reaches.status === 'idle') {
      return { label: t('app.modules.off_confirm'), tone: 'danger' as const, onclick: confirmOff, disabledReason: t('app.modules.off_wf_reading') };
    }
    // Unread, what it strands is unknown, and so is whether a choice is owed: it is not switched off unseen.
    if (reaches.status === 'failed') {
      return { label: t('app.modules.off_confirm'), tone: 'danger' as const, onclick: confirmOff, disabledReason: renderProblem(reaches.error as never, messages).message };
    }
    if (!needsChoice(stranded)) return { label: t('app.modules.off_confirm'), tone: 'danger' as const, onclick: confirmOff };
    if (offChoice === 'convert') {
      return {
        label: t('app.modules.off_wf_convert_confirm'), tone: 'danger' as const,
        onclick: () => { if (confirming) void convertAndSwitchOff(confirming); },
        isBusy: converting !== undefined && !converting.failure, busyLabel: t('app.modules.off_wf_converting_short'),
      };
    }
    if (offChoice === 'pause') return { label: t('app.modules.off_wf_pause_confirm'), tone: 'danger' as const, onclick: confirmOff };
    return { label: t('app.modules.off_confirm'), tone: 'danger' as const, onclick: confirmOff, disabledReason: t('app.modules.off_wf_choose_first') };
  });

  /** The question of a switch-on at the workspace: in which existing hubs (check 13). */
  let question = $state<ReturnType<typeof ModuleOnQuestion> | undefined>(undefined);

  let refusal = $state<{ module: ModuleState['module']; message: string } | undefined>(undefined);
  /** The module just switched on here, whose card says where it is now (user-experience.md §2.8). */
  let justOn = $state<ModuleState['module'] | undefined>(undefined);

  // The card's *Start with…* (§2.8) reads the catalogue, which only a `STRUCTURE` holder may; at
  // the workspace a press makes a hub from the template, so it is offered where a hub may be made.
  let catalogue = $state<readonly ConfigTemplate[]>([]);
  const mayStart = $derived(holdsHere('STRUCTURE') === true && (hubId !== undefined || hubCreationHere() === 'shared'));
  $effect(() => {
    if (!justOn || !mayStart) return;
    return untrack(() => config.templates((next: { status: string; data?: ConfigTemplateList }) => {
      if (next.status === 'ready' && Array.isArray(next.data?.data)) catalogue = next.data.data;
    }));
  });
  const templateName = (template: ConfigTemplate): string =>
    template.origin === 'HUBTASK' ? t(`app.structure.preset.${template.key.toUpperCase()}`) : template.name;

  // A hub's *Started from* (scene #s10f): the template whose hub part it took, and how many options
  // it changed since from the standard set it was given.
  let hubTemplates = $state<readonly ConfigTemplate[]>([]);
  $effect(() => {
    const at = hubId;
    if (!at) return;
    return untrack(() => config.templates((next: { status: string; data?: ConfigTemplateList }) => {
      if (next.status === 'ready' && Array.isArray(next.data?.data)) hubTemplates = next.data.data;
    }, at));
  });
  const onHere = $derived(all.filter((state) => state.on).map((state) => state.module));
  const started = $derived(hubId ? startedFrom(hubTemplates, all) : undefined);
  /** The bundle a product in use came from (`ModuleState.bundle`, UC-WRK-50 check 12), as its foot says. */
  const bundleNote = (state: ModuleState): string | undefined => {
    const name = state.on ? bundleFrom(state.bundle, hubTemplates, templateName) : undefined;
    return name ? t('app.products.bundle_from', { template: name }) : undefined;
  };
  const hubChanges = $derived(all.filter((state) => state.on).reduce((sum, state) => sum + changesOf(state.options, standardOf(state.module)), 0));

  /** *Back to the standard set*: each option the hub stored is handed back; asked first where one in use may hide. */
  let backing = $state<{ state: ModuleState; options: ModuleOption[] } | undefined>(undefined);
  let isBacking = $state(false);
  function askBack(state: ModuleState) {
    const changed = (state.options ?? []).filter((option) => isChangedHere(option, standardOf(state.module)));
    const hides = changed.filter((option) => option.on);
    if (hides.length === 0) { void back(state, changed); return; }
    backing = { state, options: changed };
    isBacking = true;
  }
  async function back(state: ModuleState, changed: readonly ModuleOption[]) {
    refusal = undefined;
    busy = state.module;
    try {
      for (const option of changed) await modules.setOption(option.module, option.option, { value: 'INHERIT', hub_id: hubId });
      toast.show({ text: t('app.products.back_done', { product: t(productCodes(state.module).name) }), tone: 'success' });
    } catch (error) {
      refusal = { module: state.module, message: renderProblem(error as never, messages).message };
    } finally {
      busy = undefined;
    }
  }

  async function send(state: ModuleState, to: 'ON' | 'OFF' | 'INHERIT', inHubs: readonly string[] = []) {
    refusal = undefined;
    busy = state.module;
    try {
      await modules.switch(state.module, to, hubId, inHubs);
      justOn = to === 'ON' ? state.module : justOn === state.module ? undefined : justOn;
      if (to === 'ON' && switchedOn(state.module, hubId).find) newMarks.add(state.module);
      const name = t(moduleCodes(state).name);
      const code = to === 'OFF' ? 'app.modules.switched_off' : to === 'INHERIT' ? 'app.modules.reset_done'
        : inHubs.length > 0 ? 'app.modules.switched_on_hubs' : 'app.modules.switched_on';
      toast.show({ text: t(code, { module: name, count: inHubs.length }), tone: 'success' });
    } catch (error) {
      drawn[state.module] = state.on;
      refusal = { module: state.module, message: renderProblem(error as never, messages).message };
    } finally {
      busy = undefined;
    }
  }

  function change(state: ModuleState, event: Event) {
    // Kept before anything else: the read stays what is in force until the server answers.
    const control = event.currentTarget as HTMLInputElement;
    const next = control.checked;
    if (asksFirst(state, next)) {
      control.checked = state.on;
      drawn[state.module] = state.on;
      offChoice = undefined;
      converting = undefined;
      confirming = state;
      isConfirming = true;
      return;
    }
    if (next && place === 'WORKSPACE') {
      // Drawn off until the question is answered: cancelled, nothing switches.
      control.checked = state.on;
      drawn[state.module] = state.on;
      void switchOn(state);
      return;
    }
    drawn[state.module] = next;
    void send(state, next ? 'ON' : 'OFF');
  }

  /**
   * A switch-on at the workspace: after the question where hubs are offered (check 13), at once
   * where none is (check 2). The row shows progress while the offer is being decided.
   */
  async function switchOn(state: ModuleState) {
    if (!question) return;
    busy = state.module;
    const inHubs = await question.ask(state, () => (busy = undefined));
    if (inHubs === undefined) return;
    drawn[state.module] = true;
    await send(state, 'ON', inHubs);
  }

  function confirmOff() {
    const state = confirming;
    isConfirming = false;
    confirming = undefined;
    if (state) void send(state, 'OFF');
  }
</script>

<div class="switches">
  {#if reading.status === 'loading' || reading.status === 'idle'}
    <p class="waiting">
      <Spinner label={t('app.modules.reading')} />
      <span>{t('app.modules.reading')}</span>
    </p>
  {:else if readRefusal}
    <FailureNote problem={readRefusal} />
  {:else}
    {#if hubId}
      <!-- A hub's Settings → Products (scene #s10f): where it started, the base first, each product
           in use a card with its options, then those not in use and allowed, which the inventory
           switched here. -->
      {#if started}
        <div data-started-from>
          <Callout tone="neutral" icon="layers">
            {t('app.products.started_from')} <b>{templateName(started)}</b> · {t('app.products.changes_since', { count: hubChanges })}
          </Callout>
        </div>
      {/if}
      <!-- The base in the products' columns, two of three, as #s10f draws it. -->
      <div class="grid products" data-base>
        {#each BASE as base (base.key)}
          {@const codes = productCodes(base.key)}
          <ProductCard level={3} name={t(codes.name)} line={t(codes.about)} {...base.mark}>
            {#snippet status()}<StateLozenge label={t('app.products.always_on')} shape="tag" />{/snippet}
          </ProductCard>
        {/each}
      </div>
      <div class="grid products" data-in-use>
        {#each all.filter((state) => state.on) as state (state.module)}
          {@render hubCard(state)}
        {/each}
      </div>
      <!-- What the workspace does not allow is not offered here, as on ＋ Add (UC-WRK-50 check 9, P-05). -->
      {@const notInUse = all.filter((state) => isOffered(state, manifest.value?.modules_on))}
      {#if notInUse.length > 0}
        <p class="label" id="not-in-use">{t('app.products.not_in_use')}</p>
        <div class="grid products" role="group" aria-labelledby="not-in-use" data-not-in-use>
          {#each notInUse as state (state.module)}
            {@render hubCard(state)}
          {/each}
        </div>
      {/if}
    {:else}
      <!-- Administration → Products (scene #s10h): the base first, then a card per product. -->
      {#if !shapes}<p class="quiet" data-may-not-shape>{t('app.products.may_not_shape')}</p>{/if}
      <div class="grid base" data-base>
        {#each BASE as base (base.key)}
          {@const codes = productCodes(base.key)}
          <ProductCard level={3} name={t(codes.name)} line={t(codes.about)} {...base.mark} footNote={t('app.products.in_every_hub')}>
            {#snippet status()}<StateLozenge label={t('app.products.always_on')} shape="tag" />{/snippet}
          </ProductCard>
        {/each}
      </div>
      <div class="grid products">
        {#each inProductOrder(all) as state (state.module)}
          {@render productCard(state)}
        {/each}
      </div>
    {/if}
    {#if hubId}
      <SectionFindings sections={['scheme', 'tolerance']} {hubId} />
    {:else}
      <ViewAsFile values={shown} {place} bind:isOpen={isFileOpen} {isTriggerHidden} />
    {/if}
  {/if}
</div>


{#if confirming}
  <Dialog
    size={asksWorkflows && needsChoice(stranded) ? 'm' : 's'}
    bind:isOpen={isConfirming}
    title={isConverting ? t('app.modules.off_wf_converting_title') : t('app.modules.off_title', { module: t(moduleCodes(confirming).name) })}
    dismissLabel={isConverting ? undefined : t('app.modules.off_cancel')}
    onDismiss={() => !isConverting}
    onClose={() => (confirming = undefined)}
    primary={isConverting ? undefined : offPrimary}
    actions={isConverting ? undefined : keepOn}
    isAlert={asksWorkflows}
  >
    {#if isConverting && converting}
      <!-- The run: where it is, how far, and what happens if it stops. One step per place and one
           for the switch itself, so the bar is not full before the module is off. -->
      <p class="quiet" role="status" data-converting>{#if converting.at}{t('app.modules.off_wf_converting', { at: converting.done + 1, count: converting.total, place: converting.at })}{:else}{t('app.modules.off_wf_switching')}{/if}</p>
      <div class="progress" data-converting-progress>
        <ProgressBar label={t('app.modules.off_wf_converting_short')} value={Math.round((converting.done / (converting.total + 1)) * 100)} />
      </div>
      <p class="quiet">{t('app.modules.off_wf_converting_keep')}</p>
    {:else if asksWorkflows}
      <!-- What switching off strands, as the alert dialog's list of consequences (UC-INS-21 check 14). -->
      <p class="quiet">{t('app.modules.off_wf_explain')}</p>
      {#if reaches.status === 'loading'}
        <p class="waiting"><Spinner label={t('app.modules.off_wf_reading')} /><span>{t('app.modules.off_wf_reading')}</span></p>
      {:else if reaches.status === 'failed'}
        <FailureNote problem={renderProblem(reaches.error as never, messages)} />
      {/if}
      <div class="consequences" data-off-workflows data-off-open={stranded && stranded.open > 0 ? stranded.open : undefined}>
        <MoveCheck label={t('app.modules.off_wf_reach_label')} items={consequences} toneLabels={{ ok: t('app.modules.off_tone_ok'), obstacle: t('app.modules.off_tone_obstacle'), warning: t('app.modules.off_tone_warning') }} isFramed />
      </div>
      {#if stranded && needsChoice(stranded)}
        <ChoiceCards
          label={t('app.modules.off_wf_question', { count: stranded.open })}
          options={[
            { value: 'convert', label: t('app.modules.off_wf_convert'), description: t('app.modules.off_wf_convert_hint') },
            { value: 'pause', label: t('app.modules.off_wf_pause'), description: t('app.modules.off_wf_pause_hint', { open: stranded.open, stuck: stranded.stuck }) },
          ]}
          bind:value={() => offChoice ?? '', (value) => (offChoice = value === 'convert' || value === 'pause' ? value : undefined)}
          disabledReason={converting && !converting.failure ? t('app.modules.off_wf_converting_short') : undefined}
        />
        {#if offChoice === 'convert'}
          <!-- Where the entries go, per collection: each status today, the column that keeps it, how many.
               Rows, not a table: a dialog holds no table (design-system.md, where a task opens). -->
          <div class="where" data-off-where>
            <Disclosure label={t('app.modules.off_wf_where')} bind:isOpen={isWhereOpen}>
              {#each [...new Set(stranded.lines.map((line) => line.collectionId))] as collectionId (collectionId)}
                <p class="where-place" id={`off-where-${collectionId}`}>{containers.find(collectionId)?.name ?? t('app.modules.off_wf_unknown')}</p>
                <ul class="moves" aria-labelledby={`off-where-${collectionId}`}>
                  {#each stranded.lines.filter((line) => line.collectionId === collectionId) as line (line.status)}
                    <li data-off-line><span>{t('app.modules.off_wf_move', { status: statusName(collectionId, line.status), column: columnAfter(collectionId, line.columnId) })}</span><span class="count">{t('app.modules.off_wf_entries', { count: line.count })}</span></li>
                  {/each}
                </ul>
              {/each}
            </Disclosure>
          </div>
        {/if}
      {/if}
      <!-- A stopped run, said whatever the question now reads: the places it converted stay so. -->
      {#if converting?.failure}
        <div class="progress" data-converting-progress>
          <ProgressBar label={t('app.modules.off_wf_converting_short')} value={Math.round((converting.done / (converting.total + 1)) * 100)} />
        </div>
        <p class="quiet" role="status" data-converting>{t('app.modules.off_wf_stopped', { done: converting.done, count: converting.total })}</p>
        <p class="refusal-inline" role="alert">{converting.failure}</p>
      {/if}
    {:else}
      <p class="quiet">{t('app.modules.off_explain')}</p>
      {#each reachLines as line (line.code)}<p class="quiet" data-off-reach>{t(line.code, line.params)}</p>{/each}
    {/if}
  </Dialog>
{/if}

<!-- *Reset* hands the product back to the level above (UC-WRK-50 check 13). The cards draw no origin
     (#s10f, #s10h), so it stands in the foot, and only where it would change what the place uses:
     at a hub where its value differs from the workspace's, at the workspace where the product is not
     allowed - without a plan the level above allows it (UC-INS-21 check 7); a lock says its level. -->
{#snippet reset(state: ModuleState)}
  <Button tone="subtle" size="sm" data-reset={state.module} onclick={() => send(state, 'INHERIT')}>
    {t('app.modules.reset')}
  </Button>
{/snippet}

<!-- A refused switch, and the card of a module just switched on (user-experience.md §2.8): where
     it is now and what it still needs, a tinted band under the switch. -->
{#snippet afterSwitch(state: ModuleState)}
  {@const name = t(moduleCodes(state).name)}
  {#if refusal?.module === state.module}<p class="refusal" role="alert">{refusal.message}</p>{/if}
  {#if justOn === state.module && state.on}
    {@const next = switchedOn(state.module, hubId)}
    {@const starts = mayStart ? startsOf(state.module, catalogue, hubId) : []}
    <section class="card" aria-label={t('app.modules.on_card', { module: name })} data-switched-on={state.module}>
      <Inline justify="between" align="center">
        <p class="card-title">{t('app.modules.on_card', { module: name })}</p>
        <IconButton icon="x" size="sm" label={t('app.modules.on_card_close')} onclick={() => (justOn = undefined)} />
      </Inline>
      <Inline gap="150" align="center" isWrapping>
        {#if next.find}<a class="act" href={next.find.href}>{t('app.modules.on_find', { place: t(next.find.code) })}</a>{/if}
        {#if next.setup}<a class="act" href={next.setup.href}>{t(next.setup.code)}</a>{/if}
      </Inline>
      {#if starts.length > 0}
        <Inline gap="150" align="center" isWrapping data-start-with>
          <span class="quiet">{t('app.modules.on_start_with')}</span>
          {#each starts as start (start.template.key)}
            {#if start.href}
              <a class="act" href={start.href} data-start-template={start.template.key}>{templateName(start.template)}</a>
            {:else}
              <Button tone="secondary" size="sm" data-start-template={start.template.key}
                onclick={() => onnavigate?.(createHubPath({ template: start.template.key }))}>{templateName(start.template)}</Button>
            {/if}
          {/each}
        </Inline>
      {/if}
    </section>
  {/if}
{/snippet}

<!-- A product on Administration → Products (scene #s10h): *Allowed* acting at once, how many hubs
     use it, a lock above with its reason as words; *Options* unfolds its options and the standard set. -->
{#snippet productCard(state: ModuleState)}
  {@const codes = productCodes(state.module)}
  {@const product = t(codes.name)}
  {@const lock = lockOf(state)}
  {@const reason = lock ? t(lock.reason, { product }) : undefined}
  {@const settings = state.on ? settingsOf(state.module, (permission) => holdsHere(permission) === true) : undefined}
  {@const hasOptions = workspaceOptions(state.options).length > 0}
  {@const isOpen = unfolded === state.module}
  <div class="module" class:wide={isOpen} data-module={state.module} data-setting={`module.${state.module.toLowerCase()}`}>
    <ProductCard level={3} name={product} line={t(codes.about)} {...markOf(state.module)} isFocal={isOpen} {reason}
      footNote={t('app.products.hubs_using', { count: state.hubs_using ?? 0 })}>
      {#snippet status()}{#if lock}<StateLozenge label={t(lock.tag)} icon="lock" shape="tag" />{/if}{/snippet}
      {#snippet children()}
        <div class="allowed">
          {#if shapes}
            <Switch
              label={t('app.products.allowed')}
              hint={lock ? undefined : t('app.products.allowed_hint')}
              bind:checked={() => drawn[state.module] ?? state.on, (value) => (drawn[state.module] = value)}
              onchange={(event) => change(state, event)}
              isBusy={busy === state.module}
              busyLabel={t('app.workspace.saving')}
              disabledReason={reason}
            />
          {:else}
            <p class="state" data-module-state>
              <b>{t(state.on ? 'app.products.allowed' : 'app.products.not_allowed')}</b>
              <span class="quiet">{t(state.on ? 'app.products.allowed_hint' : 'app.products.not_allowed_hint')}</span>
            </p>
          {/if}
          <span class="acts">
            {#if settings}<a class="act" href={settings} data-module-settings={state.module}>{t('app.modules.settings_of', { module: t(moduleCodes(state).name) })}</a>{/if}
          </span>
        </div>
        {@render afterSwitch(state)}
        {#if isOpen}<div id={`options-${state.module}`}><ProductOptionsAdmin moduleState={state} {product} /></div>{/if}
      {/snippet}
      {#snippet footAct()}
        {#if resets(state)}{@render reset(state)}{/if}
        {#if hasOptions}
          <Button tone="secondary" size="sm" iconEnd={isOpen ? 'chevron-up' : 'chevron-down'} aria-expanded={isOpen} aria-controls={`options-${state.module}`}
            onclick={() => (unfolded = isOpen ? undefined : state.module)}>{t('app.products.options')}</Button>
        {/if}
      {/snippet}
    </ProductCard>
  </div>
{/snippet}

<!-- A product in a hub's Settings → Products (scene #s10f): *On in this hub*, its core and options
     while it is on; *Standard set* or *n changes*, and the way back. *Reset* only on a product in
     use: on one not in use it would do what its switch does. -->
{#snippet hubCard(state: ModuleState)}
  {@const codes = productCodes(state.module)}
  {@const reason = unavailableBecause(state, place, manifest.value?.modules_on)}
  {@const changes = state.on ? changesOf(state.options, standardOf(state.module)) : 0}
  <!-- What switching it on brings along is said before the switch acts (UC-WRK-50 check 6). -->
  {@const brings = state.on ? [] : alsoAdds(state.module, all)}
  <!-- *Back to the standard set* at the foot's start (#s10f), the bundle's note after it. -->
  {#snippet backAct()}
    <Button tone="secondary" size="sm" icon="repeat" isBusy={busy === state.module} busyLabel={t('app.workspace.saving')}
      onclick={() => askBack(state)}>{t('app.products.back_to_standard')}</Button>
    {#if bundleNote(state)}<span class="foot-note">{bundleNote(state)}</span>{/if}
  {/snippet}
  {#snippet resetAct()}{@render reset(state)}{/snippet}
  <div class="module" data-module={state.module} data-setting={`module.${state.module.toLowerCase()}`}>
    <ProductCard level={3} name={t(codes.name)} line={t(codes.about)} {...markOf(state.module)}
      need={brings.length > 0 ? t('app.products.add.also_adds', { products: new Intl.ListFormat(messages.locale, { type: 'conjunction' }).format(brings.map((module) => t(productCodes(module).name))) }) : undefined}
      footNote={changes > 0 ? undefined : bundleNote(state)} footAct={changes > 0 ? backAct : resets(state) && state.on ? resetAct : undefined}>
      {#snippet status()}
        {#if state.on && changes > 0}<StateLozenge label={t('app.products.changes', { count: changes })} tone="warning" shape="tag" />
        {:else if state.on && (state.options?.length ?? 0) > 0}<StateLozenge label={t('app.products.standard_set')} tone="success" shape="tag" />{/if}
      {/snippet}
      {#snippet children()}
        <div class="allowed">
          <Switch
            label={t('app.products.on_in_hub')}
            hint={t('app.products.on_in_hub_hint')}
            bind:checked={() => drawn[state.module] ?? state.on, (value) => (drawn[state.module] = value)}
            onchange={(event) => change(state, event)}
            isBusy={busy === state.module}
            busyLabel={t('app.workspace.saving')}
            disabledReason={reason ? t(reason) : undefined}
          />
        </div>
        {@render afterSwitch(state)}
        {#if state.on && hubId}<ProductOptionsHub moduleState={state} {hubId} productsOn={onHere} standard={standardOf(state.module)} />{/if}
      {/snippet}
    </ProductCard>
  </div>
{/snippet}

{#if backing}
  {@const asked = backing}
  <HideQuestion options={asked.options.filter((option) => option.on)} {hubId} bind:isOpen={isBacking}
    title={t('app.products.back_title', { product: t(productCodes(asked.state.module).name) })}
    confirmLabel={t('app.products.back_to_standard')}
    onconfirm={() => { isBacking = false; void back(asked.state, asked.options); }}
    onclose={() => (backing = undefined)} />
{/if}

{#snippet keepOn()}
  <Button tone="secondary" onclick={() => (isConfirming = false)}>{t('app.modules.off_cancel')}</Button>
{/snippet}

<ModuleOnQuestion bind:this={question} isActive={!hubId} />

<style>
  .switches { display: flex; flex-direction: column; gap: var(--sp-200); min-width: 0; }

  .quiet { margin: 0; color: var(--text-secondary); }

  .waiting {
    margin: 0;
    display: flex;
    align-items: center;
    gap: var(--sp-100);
    color: var(--text-secondary);
  }

  /* The hairline between two modules; each row is wrapped with its note, so the design system's
     own rule between sibling rows does not see them. */
  .module + .module { border-block-start: var(--bw-hairline) solid var(--border-subtle); }

  .acts { display: inline-flex; flex-wrap: wrap; align-items: center; gap: var(--sp-150); }

  /* Administration → Products (#s10h): the base two abreast, the products in a grid that unfolds
     one card across its whole width. */
  .grid { display: grid; gap: var(--sp-150); align-items: start; }
  .grid.base { grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--layout-field-lg)), 1fr)); }
  /* Dense, so the cards after an unfolded one fill the row it left, as #s10h draws Planning. */
  .grid.products { grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--layout-board-column)), 1fr)); grid-auto-flow: row dense; }
  .grid .module + .module { border-block-start: 0; }
  .grid .wide { grid-column: 1 / -1; }
  .label { margin: var(--sp-050) 0 0; color: var(--text-subtle); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  .allowed { display: flex; flex-direction: column; gap: var(--sp-050); }
  .foot-note { margin-inline-start: var(--sp-100); }
  .state { display: flex; flex-direction: column; margin: 0; }

  .refusal { margin: 0; padding: 0 var(--sp-250) var(--sp-150); color: var(--text-danger); }

  .card {
    display: grid;
    gap: var(--sp-100);
    padding: var(--sp-150) var(--sp-250);
    background: var(--accent-primary-subtle);
  }
  .card-title { margin: 0; font-weight: var(--fw-medium); }

  .consequences { margin: var(--sp-150) 0 var(--sp-200); }
  .where { margin-block-start: var(--sp-150); }
  .where-place { margin: var(--sp-100) 0 0; color: var(--text-subtle); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  .moves { margin: 0; padding: 0; list-style: none; font-size: var(--fs-075); }
  .moves li {
    display: flex;
    justify-content: space-between;
    gap: var(--sp-150);
    padding: var(--sp-050) var(--sp-100);
    border-block-end: var(--bw-hairline) solid var(--border-subtle);
  }
  .count { flex: none; color: var(--text-secondary); font-variant-numeric: tabular-nums; }
  .refusal-inline { margin: 0; color: var(--text-danger); }
  .progress { margin-block-start: var(--sp-150); }
  .act { color: var(--text-brand); font-weight: var(--fw-medium); }
</style>
