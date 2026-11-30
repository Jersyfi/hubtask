<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The hub's ＋ Add (scene #s10e; UC-WRK-50 checks 6, 9, 11 and 18): the products the hub does not
  // use and the levels above allow, *Most used* first, each a card with what it adds to the sidebar
  // and what it brings along, said before *Add* acts. Lists and Notes are in every hub and never
  // listed. Adding switches the product on in this hub with the workspace's standard set; the
  // server adds what it needs with it. Afterwards the card says *Added* and the message says where
  // to find it and what to start with (user-experience.md §2.8).
  import { untrack } from 'svelte';

  import { Callout, MainPanel, ProductCard, SearchField, Spinner } from '@hubtask/design-system/components';
  import type { ConfigTemplate, ConfigTemplateList, ModuleList, ModuleState, ResourceState } from '@hubtask/sync-engine';

  import FailureNote from '../frame/FailureNote.svelte';
  import { config } from '../data/config.svelte.ts';
  import { manifest } from '../data/capabilities.svelte.ts';
  import { modules } from '../data/modules.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { alsoAdds, isOffered, sheetGroups } from '../product/addsheet.ts';
  import { markOf, productCodes } from '../product/catalogue.ts';
  import { startsOf } from '../product/switchedon.ts';
  import { hubPlaceOf } from './placeViews.ts';

  type Module = ModuleState['module'];

  interface Props {
    hubId: string;
    hubName: string;
    onclose: () => void;
    onnavigate: (path: string) => void;
  }

  const { hubId, hubName, onclose, onnavigate }: Props = $props();

  let reading = $state<ResourceState<ModuleList>>({ status: 'idle' });
  $effect(() => {
    const at = hubId;
    return untrack(() => modules.at(at, (next) => (reading = next)));
  });
  const states = $derived(reading.status === 'ready' ? reading.data.modules : []);
  const readRefusal = $derived(reading.status === 'failed' ? renderProblem(reading.error, messages) : undefined);

  /** The products added while the sheet is open: they stay, as *Added*, where they were offered. */
  let added = $state<Module[]>([]);
  let busy = $state<Module | undefined>(undefined);
  let refusal = $state<{ module: Module; message: string } | undefined>(undefined);
  let query = $state('');

  const nameOf = (module: Module) => t(productCodes(module).name);
  const offered = $derived(states.filter((state) => added.includes(state.module) || isOffered(state, manifest.value?.modules_on)).map((state) => state.module));
  const groups = $derived(sheetGroups(offered, (module) => nameOf(module).toLocaleLowerCase(messages.locale).includes(query.trim().toLocaleLowerCase(messages.locale))));
  /** The one card the sheet points at: the first of *Most used* (#s10e). */
  const focal = $derived(sheetGroups(offered, () => true).mostUsed[0]);
  const last = $derived(added.at(-1));

  // *Start with…* reads the catalogue, which the hub's shaper may read (§2.8).
  let catalogue = $state<readonly ConfigTemplate[]>([]);
  $effect(() => {
    if (!last) return;
    return untrack(() => config.templates((next: { status: string; data?: ConfigTemplateList }) => {
      if (next.status === 'ready' && Array.isArray(next.data?.data)) catalogue = next.data.data;
    }));
  });
  const templateName = (template: ConfigTemplate): string =>
    template.origin === 'HUBTASK' ? t(`app.structure.preset.${template.key.toUpperCase()}`) : template.name;

  async function add(module: Module) {
    if (busy) return;
    busy = module;
    refusal = undefined;
    try {
      await modules.switch(module, 'ON', hubId);
      added = [...added, module];
    } catch (error) {
      refusal = { module, message: renderProblem(error as never, messages).message };
    } finally {
      busy = undefined;
    }
  }

  function go(path: string) {
    onclose();
    onnavigate(path);
  }
</script>

<!-- On a phone the panel stands in for the Browse step that held ＋ Add: closed, the focus goes to
     the row drawn again in its place. -->
<MainPanel title={t('app.products.add.title', { hub: hubName })} dismissLabel={t('app.dismiss')} onClose={onclose} returnTo="[data-add-product] :is(a[href], button)">
  <div class="sheet" data-add-products>
    {#if reading.status === 'loading' || reading.status === 'idle'}
      <p class="quiet"><Spinner label={t('app.products.reading')} /><span>{t('app.products.reading')}</span></p>
    {:else if readRefusal}
      <FailureNote problem={readRefusal} />
    {:else}
      {#if last}
        {@const place = hubPlaceOf(hubId, last)}
        {@const starts = startsOf(last, catalogue, hubId)}
        <div data-product-added={last}>
          <Callout tone="success" icon="check">
            <b>{t('app.products.add.done', { product: nameOf(last), hub: hubName })}</b>
            {#if place}{t('app.products.add.find')} <a href={place.href} onclick={(event) => { event.preventDefault(); go(place.href); }}>{t(place.code)}</a>{t('app.products.add.find_end')}{/if}
            {#if starts.length > 0}
              <span class="starts">{t('app.products.add.start_with')}
                {#each starts as start, index (start.template.key)}{#if index > 0}, {/if}<a href={start.href} onclick={(event) => { event.preventDefault(); if (start.href) go(start.href); }}>{templateName(start.template)}</a>{/each}</span>
            {/if}
          </Callout>
        </div>
      {/if}
      {#if offered.length > 0}<SearchField label={t('app.products.add.search')} isLabelHidden placeholder={t('app.products.add.search')} clearLabel={t('app.products.add.clear')} bind:value={query} />{/if}
      <p class="quiet">{t('app.products.add.base')}</p>
      {#if refusal}<p class="refusal" role="alert">{t('app.products.add.refused', { product: nameOf(refusal.module) })} {refusal.message}</p>{/if}
      {#each [{ id: 'most', label: t('app.products.add.most_used'), list: groups.mostUsed }, { id: 'more', label: t('app.products.add.more'), list: groups.more }] as group (group.id)}
        {#if group.list.length > 0}
          <section class="group" aria-labelledby={`add-${group.id}`}>
            <h3 class="label" id={`add-${group.id}`}>{group.label}</h3>
            <div class="grid" data-group={group.id}>
              {#each group.list as module (module)}
                {@const codes = productCodes(module)}
                {@const brings = alsoAdds(module, states)}
                {@const place = hubPlaceOf(hubId, module)}
                <ProductCard
                  level={4}
                  name={t(codes.name)}
                  line={t(codes.about)}
                  {...markOf(module)}
                  isFocal={module === focal}
                  need={brings.length > 0
                    ? t('app.products.add.also_adds', { products: new Intl.ListFormat(messages.locale, { type: 'conjunction' }).format(brings.map(nameOf)) })
                    : module === focal ? t('app.products.add.needs_nothing') : undefined}
                  sidebarLabel={place ? t('app.products.add.sidebar') : undefined}
                  sidebarName={place ? t(place.code) : undefined}
                  addLabel={busy === module ? t('app.products.add.adding') : t('app.products.add.add')}
                  onAdd={() => void add(module)}
                  isAdded={added.includes(module)}
                  addedLabel={t('app.products.add.added')}
                />
              {/each}
            </div>
          </section>
        {/if}
      {/each}
    {/if}
    <!-- Drawn before the list arrives, so that what it says once read is announced (UC-WRK-50
         check 6): nothing to offer, or nothing that matches the search. -->
    <div class="said" role="status">
      {#if reading.status === 'ready' && !readRefusal}
        {#if offered.length === 0}
          <p class="quiet" data-add-none>{t('app.products.add.none', { hub: hubName })}</p>
        {:else if groups.mostUsed.length === 0 && groups.more.length === 0}
          <p class="quiet" data-add-none>{t('app.products.add.no_match', { query: query.trim() })}</p>
        {/if}
      {/if}
    </div>
  </div>
</MainPanel>

<style>
  .sheet { display: grid; gap: var(--sp-150); }
  .said:empty { display: none; }
  .quiet { display: flex; align-items: center; gap: var(--sp-100); margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .refusal { margin: 0; color: var(--text-danger); }
  .group { display: grid; gap: var(--sp-100); }
  /* The scenes' small capitals over a group, as the ladder's and the views' menus draw them. */
  .label { margin: var(--sp-050) 0 0; color: var(--text-subtle); font-size: var(--fs-065); font-weight: var(--fw-semibold); text-transform: uppercase; letter-spacing: var(--ls-caps); }
  /* Most used in three columns, the others in four, as #s10e draws them; narrower, fewer. The
     larger of the card's least width and a share of the row caps how many stand side by side. */
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(max(min(100%, var(--layout-gallery-card)), calc((100% - 2 * var(--sp-150)) / 3)), 1fr));
    gap: var(--sp-150);
    align-items: stretch;
  }
  .grid[data-group='more'] {
    grid-template-columns: repeat(auto-fill, minmax(max(min(100%, calc(var(--layout-field-sm) - var(--sp-200))), calc((100% - 3 * var(--sp-150)) / 4)), 1fr));
  }
  .starts { display: block; margin-block-start: var(--sp-050); }
</style>
