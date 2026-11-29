<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // On a phone the frames are paged at the top (§7): the one before, the one shown with its place,
  // the one after.
  import { FloatingBar, IconButton } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const frames = $derived(store.frames);
</script>

{#if viewport.isCompact && frames.length > 1 && store.mode === 'surface'}
  <FloatingBar class="island pager" role="group" aria-label={t('app.whiteboards.frames')} data-board-pager>
    <IconButton size="sm" icon="chevron-left" label={t('app.whiteboards.frame_previous')} disabledReason={store.framePage > 0 ? undefined : t('app.whiteboards.frame_first')} onclick={() => store.showFrame(store.framePage - 1)} />
    <span class="pager-name">{frames[store.framePage]?.text || t('app.whiteboards.kind_frame')} · {store.framePage + 1}/{frames.length}</span>
    <IconButton size="sm" icon="chevron-right" label={t('app.whiteboards.frame_next')} disabledReason={store.framePage < frames.length - 1 ? undefined : t('app.whiteboards.frame_last')} onclick={() => store.showFrame(store.framePage + 1)} />
  </FloatingBar>
{/if}

<style>
  .pager-name { font-size: var(--fs-075); padding-inline: var(--sp-050); }
</style>
