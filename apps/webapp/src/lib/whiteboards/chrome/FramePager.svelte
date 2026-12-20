<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // On a phone the frames are paged in the top start island (§7, scene board): the one before,
  // the one shown with its name and place, the one after, each a thumb's target. The name opens the
  // frames' list as a sheet from the foot (scene frames' notes). Where the room beside the island
  // of who is here would cut the name below the least width it has in the scene ("Retro"), the
  // name stands for a screen reader and as the title alone: two letters say nothing.
  import { CanvasIsland, Icon, IconButton, VisuallyHidden, tokenLength } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const frames = $derived(store.frames);
  const name = $derived(frames[store.framePage]?.text || t('app.whiteboards.kind_frame'));
  let island = $state<HTMLElement | null>(null);
  let shownName = $state<HTMLElement | null>(null);
  let isNameShown = $state(true);
  $effect(() => {
    void name;
    // A new name is measured as it stands, before the next paint.
    isNameShown = true;
  });
  $effect(() => {
    const at = island;
    if (!at) return;
    const people = at.parentElement?.querySelector('[data-board-island=people]');
    // The room changed (the window, the island of who is here): the name stands again to be measured.
    // The pager's own width follows from the name, so it only decides whether the name is cut too far.
    const observer = new ResizeObserver((entries) => {
      if (!isNameShown && entries.some((entry) => entry.target !== at)) { isNameShown = true; return; }
      if (shownName && shownName.scrollWidth > shownName.clientWidth && shownName.clientWidth < tokenLength('--sp-600')) isNameShown = false;
    });
    observer.observe(at);
    if (at.parentElement) observer.observe(at.parentElement);
    if (people) observer.observe(people);
    return () => observer.disconnect();
  });
</script>

{#if viewport.isCompact && frames.length > 1 && store.mode === 'surface'}
  <CanvasIsland corner="top-start" class="pager" label={t('app.whiteboards.frames')} bind:element={island} data-board-pager>
    <IconButton size="sm" icon="chevron-left" label={t('app.whiteboards.frame_previous')} disabledReason={store.framePage > 0 ? undefined : t('app.whiteboards.frame_first')} onclick={() => store.showFrame(store.framePage - 1)} />
    <button type="button" class="pager-name" title={name} aria-haspopup="dialog" aria-expanded={store.pane === 'frames'}
      onclick={(event) => void store.togglePane('frames', event.currentTarget)}>
      <Icon name="frame" size="sm" />
      {#if isNameShown}<span class="name" bind:this={shownName}>{name}</span>{:else}<VisuallyHidden>{name}</VisuallyHidden>{/if}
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
