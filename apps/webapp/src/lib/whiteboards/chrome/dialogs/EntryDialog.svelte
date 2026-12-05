<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Put entries* (UC-CNV-02 checks 2 and 12, scene cards panel 3): several entries searched and
  // ticked, kept while the words change, put at once as cards in a grid where things land. What it
  // offers is what search answers, so an entry out of the reader's sight is never offered.
  import { Button, Checkbox, Dialog, Input, Spinner } from '@hubtask/design-system/components';
  import type { WorkItem } from '@hubtask/sync-engine';

  import EntryKey from '../../../entries/EntryKey.svelte';
  import FailureState from '../../../frame/FailureState.svelte';
  import { renderProblem, type RenderedProblem } from '../../../problem.ts';
  import { containers } from '../../../data/containers.svelte.ts';
  import { search } from '../../../data/search.svelte.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import { formatCount } from '../../../i18n/number.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();

  const LIMIT = 12;
  let term = $state('');
  let hits = $state<readonly WorkItem[]>([]);
  let isSearching = $state(false);
  /** The search's refusal or failure, in words; never "nothing matches". */
  let failed = $state<RenderedProblem | undefined>(undefined);
  /** The entries ticked, in the order they were ticked, kept across searches. */
  let picked = $state<readonly WorkItem[]>([]);
  let generation = 0;

  // The ticked entries stand first, then the hits not ticked.
  const rows = $derived([...picked, ...hits.filter((hit) => !picked.some((each) => each.id === hit.id))]);
  const count = $derived(String(picked.length));

  async function ask(value: string) {
    term = value;
    generation += 1;
    const mine = generation;
    failed = undefined;
    if (value.trim() === '') { hits = []; isSearching = false; return; }
    isSearching = true;
    try {
      const found = await search.peek({ q: value }, LIMIT);
      if (mine === generation) hits = found;
    } catch (error) {
      if (mine === generation) { hits = []; failed = renderProblem(error as never, messages); }
    } finally {
      if (mine === generation) isSearching = false;
    }
  }

  function toggle(item: WorkItem, on: boolean) {
    picked = on ? [...picked.filter((each) => each.id !== item.id), item] : picked.filter((each) => each.id !== item.id);
  }

  function put() {
    const entries = picked;
    picked = [];
    store.putEntries(entries);
  }
</script>

<Dialog size="m" bind:isOpen={store.isPickingEntry} title={t('app.whiteboards.put_entries')} dismissLabel={t('app.links.cancel')} onClose={() => (picked = [])}
  primary={{ label: picked.length > 0 ? t('app.whiteboards.put_entries_confirm', { count }) : t('app.whiteboards.put_entries'), disabledReason: picked.length > 0 ? undefined : t('app.links.choose_first'), onclick: put }}>
  <div class="picker">
    <p class="quiet">{t('app.whiteboards.put_entries_hint')}</p>
    <Input label={t('app.links.search')} hint={t('app.links.search_hint')} value={term} oninput={(event) => void ask((event.currentTarget as HTMLInputElement).value)} />
    {#if isSearching}
      <p class="quiet"><Spinner label={t('app.links.searching')} /> {t('app.links.searching')}</p>
    {:else if failed}
      <FailureState problem={failed} onRetry={() => void ask(term)} />
    {:else if term.trim() !== '' && hits.length === 0}
      <p class="quiet" role="status">{t('app.links.no_hits')}</p>
    {/if}
    {#if rows.length > 0}
      <ul class="rows" aria-label={t('app.whiteboards.put_entries')}>
        {#each rows as item (item.id)}
          {@const on = picked.some((each) => each.id === item.id)}
          <li class="row" class:on data-entry-row={item.id}>
            <Checkbox label={item.title} checked={on} onchange={(event) => toggle(item, (event.currentTarget as HTMLInputElement).checked)} />
            <EntryKey collection={containers.find(item.collection_id)} number={item.number} />
          </li>
        {/each}
      </ul>
    {/if}
  </div>
  {#snippet actions()}
    <p class="quiet count" aria-live="polite">{t('app.whiteboards.put_entries_count', { count: formatCount(picked.length, messages.locale) })}</p>
    <Button tone="secondary" onclick={() => (store.isPickingEntry = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .picker { display: flex; flex-direction: column; gap: var(--sp-100); }
  .quiet { margin: 0; display: flex; align-items: center; gap: var(--sp-100); color: var(--text-secondary); }
  .count { margin-inline-end: auto; font-size: var(--fs-075); }
  .rows { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-025); }
  .row { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-100); padding: var(--sp-100); border-radius: var(--r-md); }
  .row.on { background: var(--accent-primary-subtle); }
</style>
