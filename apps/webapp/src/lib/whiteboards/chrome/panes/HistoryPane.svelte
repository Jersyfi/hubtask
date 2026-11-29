<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The history's part of the pane (UC-CNV-06): a log as the page system draws one - newest first,
  // a named version bold, its verbs under ⋯.
  import { Button, Icon, IconButton, Input, Menu } from '@hubtask/design-system/components';

  import { formatDateTime } from '../../../i18n/datetime.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

{#if !store.versions}
  <Button size="sm" tone="subtle" icon="clock" onclick={() => void store.openHistory()}>{t('app.whiteboards.history_show')}</Button>
{:else}
  <ol class="rows" aria-label={t('app.whiteboards.history')}>
    {#each store.versions as version (version.seq)}
      <li class="row version" data-board-version={version.seq}>
        <Icon name={version.name ? 'tag' : 'clock'} size="sm" />
        <span class="row-text">
          <span class="row-name">{version.name ?? formatDateTime(version.created_at, messages.locale)}</span>
          <span class="quiet small">{version.name ? `${formatDateTime(version.created_at, messages.locale)} · ` : ''}{t('app.whiteboards.objects', { count: String(version.element_count) })}</span>
        </span>
        {#if store.writable && store.isLive}
          <Menu label={t('app.whiteboards.version_more')}
            items={[{ id: 'restore', label: t('app.whiteboards.version_restore'), icon: 'rotate-ccw' }, { id: 'name', label: t('app.whiteboards.version_name'), icon: 'tag' }]}
            onselect={(id) => { if (id === 'restore') { store.restoring = version; store.isRestoreAsked = true; } else { store.namingSeq = version.seq; store.nameDraft = version.name ?? ''; } }}>
            {#snippet trigger(props)}<IconButton {...props} size="sm" tone="subtle" icon="ellipsis" label={t('app.whiteboards.version_more')} />{/snippet}
          </Menu>
        {/if}
        {#if store.namingSeq === version.seq}
          <span class="row-form">
            <Input size="sm" label={t('app.whiteboards.version_name')} bind:value={store.nameDraft} maxlength={120} />
            <Button size="sm" tone="primary" onclick={() => void store.nameVersion(version.seq)}>{t('app.whiteboards.version_name_save')}</Button>
          </span>
        {/if}
      </li>
    {:else}
      <li class="quiet none">{t('app.whiteboards.history_empty')}</li>
    {/each}
  </ol>
{/if}

<style>
  .rows { display: grid; gap: var(--sp-025); margin: 0; padding: 0; list-style: none; }
  .row { display: grid; grid-template-columns: auto 1fr auto; align-items: center; gap: var(--sp-100); padding: var(--sp-100); border-radius: var(--r-md); color: var(--text-secondary); }
  .row-text { display: grid; min-inline-size: 0; }
  .row-name { overflow: hidden; color: var(--text-primary); font-weight: var(--fw-semibold); text-overflow: ellipsis; white-space: nowrap; }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  .none { padding: var(--sp-200) 0; text-align: center; }
  .row-form { display: flex; grid-column: 1 / -1; align-items: end; gap: var(--sp-050); }
</style>
