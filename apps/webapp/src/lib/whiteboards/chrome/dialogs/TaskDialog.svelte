<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Task from it* (W-6, §11.2): a dialog of size S, since it creates (G6). The collection is one
  // select; the entry type a select where there are more than four, radios where four or fewer, so
  // twenty-two types still fit every width (L-7). The words become the title, the note the card.
  import { Button, Dialog, Radio, Select } from '@hubtask/design-system/components';
  import type { Element } from '@hubtask/whiteboard';
  import { untrack } from 'svelte';

  import { manifest } from '../../../data/capabilities.svelte.ts';
  import { entryTypes, entryTypesOffered, offeredTypes, typesShown } from '../../../data/entrytypes.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import { toast } from '../../../frame/toasts.svelte.ts';
  import { leavesCoveredOut } from '../../objectacts.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  interface Props {
    store: BoardStore;
    collections: readonly { id: string; name: string; settings?: { entry_types?: Record<string, readonly string[]> } }[];
    notes: readonly Element[];
    isOpen: boolean;
  }

  let { store, collections, notes, isOpen = $bindable(false) }: Props = $props();
  let collection = $state('');
  $effect(() => { if (!collections.some((each) => each.id === collection)) collection = collections[0]?.id ?? ''; });
  let kind = $state('');
  $effect(() => { if (!kinds.some((each) => each.key === kind)) kind = kinds[0]?.key ?? ''; });
  const kinds = $derived.by(() => {
    if (!collection || !typesShown(manifest.value)) return [];
    const chosen = collections.find((each) => each.id === collection);
    return offeredTypes(entryTypes.all, 'TASK', entryTypesOffered(chosen?.settings, 'TASK'), store.board.hub_id);
  });
  const options = $derived(kinds.map((each) => ({ value: each.key, label: each.name ?? t('app.whiteboards.entry_type_task') })));
  // Another person's covered notes become no task; said once as the dialog opens, as every other way out says it.
  $effect(() => { if (isOpen) untrack(() => { if (leavesCoveredOut(store)) toast.show({ text: t('app.whiteboards.covered_left_out') }); }); });
  const many = $derived(notes.length > 1 || store.chosen?.kind === 'FRAME');

  function make() {
    isOpen = false;
    void store.makeEntries(notes, collection, kinds.find((each) => each.key === kind) ?? kinds[0]);
  }
</script>

<Dialog size="s" bind:isOpen title={many ? t('app.whiteboards.make_entries_title', { count: String(notes.length) }) : t('app.whiteboards.make_entry_title')} dismissLabel={t('app.links.cancel')}>
  <div class="task" data-board-make>
    <p class="quiet">{t('app.whiteboards.make_entry_hint')}</p>
    {#if collections.length === 0}
      <p class="quiet">{t('app.whiteboards.no_collections')}</p>
    {:else}
      <Select label={t('app.whiteboards.entry_in')} bind:value={collection} options={collections.map((each) => ({ value: each.id, label: each.name }))} />
      {#if options.length > 4}
        <Select label={t('app.whiteboards.entry_type')} bind:value={kind} {options} />
      {:else if options.length > 1}
        <Radio label={t('app.whiteboards.entry_type')} bind:value={kind} {options} />
      {/if}
    {/if}
  </div>
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (isOpen = false)}>{t('app.links.cancel')}</Button>
    <Button tone="primary" disabledReason={collections.length === 0 ? t('app.whiteboards.no_collections') : undefined} onclick={make}>{many ? t('app.whiteboards.make_entries_confirm', { count: String(notes.length) }) : t('app.whiteboards.make_entry_confirm')}</Button>
  {/snippet}
</Dialog>

<style>
  .task { display: grid; gap: var(--sp-150); }
  .quiet { margin: 0; color: var(--text-secondary); }
</style>
