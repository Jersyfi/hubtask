<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // On a phone the frames are paged in the top start island (§7, scene board): the one before,
  // the one shown with its name and place, the one after, each a thumb's target. The name opens the
  // frames' list as a sheet from the foot (scene frames' notes).
  import { CanvasIsland, Icon, IconButton } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const frames = $derived(store.frames);
</script>

{#if viewport.isCompact && frames.length > 1 && store.mode === 'surface'}
  <CanvasIsland corner="top-start" class="pager" label={t('app.whiteboards.frames')} data-board-pager>
    <IconButton size="sm" icon="chevron-left" label={t('app.whiteboards.frame_previous')} disabledReason={store.framePage > 0 ? undefined : t('app.whiteboards.frame_first')} onclick={() => store.showFrame(store.framePage - 1)} />
    <button type="button" class="pager-name" aria-haspopup="dialog" aria-expanded={store.pane === 'frames'}
      onclick={(event) => void store.togglePane('frames', event.currentTarget)}>
      <Icon name="frame" size="sm" />
      <span class="name">{frames[store.framePage]?.text || t('app.whiteboards.kind_frame')}</span>
      <span class="at">{t('app.whiteboards.frame_at', { at: String(store.framePage + 1), count: String(frames.length) })}</span>
    </button>
    <IconButton size="sm" icon="chevron-right" label={t('app.whiteboards.frame_next')} disabledReason={store.framePage < frames.length - 1 ? undefined : t('app.whiteboards.frame_last')} onclick={() => store.showFrame(store.framePage + 1)} />
  </CanvasIsland>
{/if}

<style>
  .pager-name { display: inline-flex; flex: 0 1 auto; align-items: center; gap: var(--sp-050); min-inline-size: 0; min-block-size: var(--layout-target); padding: 0 var(--sp-050); border: 0; border-radius: var(--r-md); background: none; color: inherit; font: inherit; font-size: var(--fs-090); cursor: pointer; }
  .pager-name:hover { background: var(--bg-surface-hover); }
  .pager-name:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: calc(-1 * var(--bw-ring)); }
  .name { overflow: hidden; font-weight: var(--fw-semibold); text-overflow: ellipsis; max-inline-size: var(--sp-1000); }
  .at { color: var(--text-secondary); font-size: var(--fs-075); }
</style>
