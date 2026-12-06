<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // One folder of the reader's own file store (UC-INT-17 check 2), read through their connection:
  // folders first, a folder opened by choosing it, a file picked for the entry's link. Keyed on
  // the folder by its caller, so the path is fixed for its life.

  import { untrack } from 'svelte';
  import { Icon, RadioItem } from '@hubtask/design-system/components';
  import type { FileStoreFolder, FileStoreItem } from '@hubtask/sync-engine';

  import { fileStoreFolderPath, sortItems } from '../data/filestore.ts';
  import { resource } from '../data/resource.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';

  interface Props {
    connectionId: string;
    folder: string;
    /** The reference of the picked item, drawn as chosen. */
    picked?: string;
    onopen: (item: FileStoreItem) => void;
    onpick: (item: FileStoreItem) => void;
  }

  const { connectionId, folder, picked, onopen, onpick }: Props = $props();

  const uid = $props.id();
  const read = resource<FileStoreFolder>(untrack(() => fileStoreFolderPath(connectionId, folder)));
  const items = $derived(read.state.status === 'ready' ? sortItems(read.state.data.data, messages.locale) : []);
  const folders = $derived(items.filter((item) => item.folder));
  const files = $derived(items.filter((item) => !item.folder));
</script>

<div class="folder" data-store-folder={folder}>
  {#if read.state.status === 'failed'}
    <p class="refusal" role="alert">{renderProblem(read.state.error, messages).message}</p>
  {:else if read.state.status !== 'ready'}
    <p class="quiet" role="status">{t('app.filestores.loading')}</p>
  {:else if items.length === 0}
    <p class="quiet">{t('app.filestores.empty_folder')}</p>
  {:else}
    <!-- The folders open, the files answer one question: only the files stand in its radio group. -->
    <div class="items">
      {#if folders.length > 0}
        <ul class="list">
          {#each folders as item (item.ref)}
            <li>
              <button type="button" class="item" data-store-item={item.ref} onclick={() => onopen(item)}>
                <Icon name="folder" size="sm" /><span class="name">{item.name}</span><Icon name="chevron-right" size="sm" />
              </button>
            </li>
          {/each}
        </ul>
      {/if}
      {#if files.length > 0}
        <div role="radiogroup" aria-label={t('app.filestores.files')}>
          <ul class="list">
            {#each files as item (item.ref)}
              <li>
                <RadioItem name={`${uid}-file`} value={item.ref} group={picked ?? ''} label={item.name} layout="row" data-store-item={item.ref} onchange={() => onpick(item)}>
                  <span class="file"><Icon name="file-text" size="sm" /><span class="name">{item.name}</span></span>
                </RadioItem>
              </li>
            {/each}
          </ul>
        </div>
      {/if}
    </div>
  {/if}
</div>

<style>
  .folder { display: grid; gap: var(--sp-050); }
  .items { display: grid; gap: var(--sp-025); max-block-size: 50vh; overflow-y: auto; }
  .list { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-025); }
  .item {
    display: flex; align-items: center; gap: var(--sp-050); inline-size: 100%;
    padding: var(--sp-050) var(--sp-100); border: 0; border-radius: var(--r-sm);
    background: none; color: var(--text-primary); font: inherit; text-align: start; cursor: pointer;
  }
  .item:hover { background: var(--bg-surface-hover); }
  .item:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); }
  .file { display: flex; align-items: center; gap: var(--sp-050); }
  .name { flex: 1; min-inline-size: 0; overflow-wrap: anywhere; }
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .refusal { margin: 0; color: var(--text-danger); font-size: var(--fs-075); }
</style>
