<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A template put on a board that already holds something (research §4.3, scene templates 1): the
  // workspace's first, then the shipped ones (`specification.md` §7.1), found by a search; the foot
  // says what the chosen one puts. *Manage templates* leads whoever may shape the workspace to the
  // administration's page (P-05).
  import { Button, Dialog, SearchField } from '@hubtask/design-system/components';

  import { holdsHere } from '../../../data/capability.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import BoardTemplates from '../../BoardTemplates.svelte';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import { ownTemplates } from '../../ownTemplates.svelte.ts';
  import { workspaceIdOf } from '../../starts.ts';
  import { putStart } from '../putStart.ts';

  const { store }: { store: BoardStore } = $props();
  const own = ownTemplates();
  // A workspace template's objects are put under its name (`BoardStore.putOwnTemplate`).
  const name = $derived(own.list.find((each) => each.id === workspaceIdOf(store.templateStart))?.name ?? '');
  let query = $state('');
  let summary = $state<{ name: string; frames: number; objects: number } | undefined>(undefined);
  const manage = $derived(holdsHere('STRUCTURE') === true ? { label: t('app.whiteboards.templates_manage'), href: '/administration/whiteboards' } : undefined);
</script>

<Dialog size="l" bind:isOpen={store.isTemplating} title={t('app.whiteboards.template_put_title')} dismissLabel={t('app.links.cancel')}
  primary={{
    label: t('app.whiteboards.template_put_button'),
    // The chosen card hidden by the search is no choice (`summary` is none then); without a search
    // the gallery holds an offered card (`heldChoice`).
    disabledReason: summary || query.trim() === '' ? undefined : t('app.whiteboards.template_hidden'),
    onclick: () => { store.isTemplating = false; void putStart(store, store.templateStart, name); },
  }}>
  <div class="body">
    <p class="intro">{t('app.whiteboards.template_put_intro')}</p>
    <SearchField label={t('app.whiteboards.templates_search')} isLabelHidden placeholder={t('app.whiteboards.templates_search')} clearLabel={t('app.whiteboards.templates_search_clear')} bind:value={query} />
    <BoardTemplates bind:chosen={store.templateStart} withBlank={false} {query} {manage} bind:summary />
  </div>
  {#snippet actions()}
    {#if summary}<span class="summary" data-template-summary>{t('app.whiteboards.template_summary', { name: summary.name, frames: summary.frames, objects: summary.objects })}</span>{/if}
    <Button tone="secondary" onclick={() => (store.isTemplating = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .body { display: grid; gap: var(--sp-150); }
  .intro { margin: 0; color: var(--text-secondary); }
  .summary { margin-inline-end: auto; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
