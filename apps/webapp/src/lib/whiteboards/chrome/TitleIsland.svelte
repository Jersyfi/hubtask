<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The island at the top start (W-1): the way back, the board's name and star, whether it is saved
  // and live, the surface or the list, and the board's menu.
  import type { Snippet } from 'svelte';
  import { FloatingBar, Icon, IconButton, Menu, VisuallyHidden, type MenuItem } from '@hubtask/design-system/components';

  import { live } from '../../data/live.svelte.ts';
  import { isLiveUnreachable } from '../../data/liveunreachable.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore, Pane } from '../store/BoardStore.svelte.ts';

  interface Props {
    store: BoardStore;
    heading: Snippet;
    back?: string;
    onnavigate: (path: string) => void;
    boardMenu?: { items: readonly MenuItem[]; onselect: (id: string) => void };
  }

  const { store, heading, back, onnavigate, boardMenu }: Props = $props();
  const writable = $derived(store.writable);

  const statusText = $derived(
    store.status === 'refused' ? t('app.whiteboards.status_refused')
    : store.unsent > 0 ? t('app.whiteboards.status_unsent', { count: String(store.unsent) })
    : isLiveUnreachable(store.status, store.failedAttempts, live.state) ? t('app.whiteboards.status_unreachable')
    : store.status === 'offline' ? t('app.whiteboards.status_offline')
    : !store.isLive ? t('app.whiteboards.status_connecting')
    : writable ? t('app.whiteboards.status_live')
    : t('app.whiteboards.status_reading'),
  );

  const menuItems = $derived<MenuItem[]>([
    ...(writable ? [{ id: 'template', label: t('app.whiteboards.template_put_menu'), icon: 'layout-template' as const }] : []),
    { id: 'frames', label: t('app.whiteboards.frames'), icon: 'frame' },
    { id: 'links', label: t('app.whiteboards.backlinks'), icon: 'link' },
    // No export on a phone (§7 Whiteboard).
    ...(viewport.isCompact ? [] : [{ id: 'export', label: t('app.whiteboards.export'), icon: 'external-link' as const }]),
    // A phone draws neither the mode switch nor the history and moderation buttons: they are rows
    // here, so the list, the history, a vote and the timer stay reachable (§7, WCAG 2.5.7).
    ...(viewport.isCompact
      ? [
          store.mode === 'list'
            ? { id: 'mode:surface', label: t('app.whiteboards.show_surface'), icon: 'layout-template' as const, hasSeparatorBefore: true }
            : { id: 'mode:list', label: t('app.whiteboards.show_list'), icon: 'list' as const, hasSeparatorBefore: true },
          { id: 'session', label: t('app.whiteboards.moderate'), icon: 'timer' as const },
          { id: 'history', label: t('app.whiteboards.history'), icon: 'rotate-ccw-clock' as const },
        ]
      : []),
    { id: 'grid', label: t(store.isGridOn ? 'app.whiteboards.grid_off' : 'app.whiteboards.grid_on'), icon: 'columns-3', hasSeparatorBefore: true },
    ...(boardMenu?.items ?? []).map((item, i) => (i === 0 ? { ...item, hasSeparatorBefore: true } : item)),
  ]);

  function menuChose(id: string) {
    if (id === 'template') store.isTemplating = true;
    else if (id === 'grid') store.isGridOn = !store.isGridOn;
    else if (id === 'mode:list' || id === 'mode:surface') store.mode = id === 'mode:list' ? 'list' : 'surface';
    else if (id === 'frames' || id === 'links' || id === 'export' || id === 'session' || id === 'history') void store.togglePane(id as Pane);
    else boardMenu?.onselect(id);
  }
</script>

<FloatingBar class="island top-left" data-board-island="title" bind:element={store.islands.title} bind:width={store.islands.titleWidth}>
  <!-- On a phone the bar carries the way back, the name and the star (§7): they stand once. -->
  {#if back && !viewport.isCompact}<IconButton size="sm" icon="chevron-left" label={t('app.whiteboards.back_to_boards')} onclick={() => onnavigate(back)} />{/if}
  <div class="name">{@render heading()}</div>
  <span class="status" class:live={store.isLive && store.unsent === 0 && store.status !== 'offline'} aria-live="polite" data-board-status>
    {#if store.isLive && store.unsent === 0 && store.status !== 'offline' && store.status !== 'refused'}<Icon name="check" size="sm" /><VisuallyHidden>{statusText}</VisuallyHidden>{:else}{statusText}{/if}
  </span>
  {#if !viewport.isCompact}
    <div class="modes" role="group" aria-label={t('app.whiteboards.mode')}>
      <button type="button" class="mode" aria-pressed={store.mode === 'surface'} onclick={() => (store.mode = 'surface')} data-board-mode="surface"><Icon name="layout-template" size="sm" />{t('app.whiteboards.mode_surface')}</button>
      <button type="button" class="mode" aria-pressed={store.mode === 'list'} onclick={() => (store.mode = 'list')} data-board-mode="list"><Icon name="list" size="sm" />{t('app.whiteboards.mode_list')}</button>
    </div>
  {/if}
  <Menu label={t('app.whiteboards.board_menu')} items={menuItems} onselect={menuChose} placement={{ side: 'block-end', align: 'end' }}>
    {#snippet trigger(props)}
      <IconButton size="sm" icon="ellipsis" label={t('app.whiteboards.board_menu')} data-board-menu {...props} />
    {/snippet}
  </Menu>
</FloatingBar>

<style>
  .name { min-inline-size: 0; flex: 0 1 auto; padding-inline: var(--sp-050); }
  /* A long status gives way before the board's name does. */
  .status { display: inline-block; flex: 0 100 auto; min-inline-size: 0; overflow: hidden; color: var(--text-secondary); font-size: var(--fs-075); text-overflow: ellipsis; white-space: nowrap; }
  .status.live { color: var(--text-success); }
  .modes { display: inline-flex; padding: var(--sp-025); border-radius: var(--r-md); background: var(--bg-surface-sunken); }
  .mode {
    all: unset;
    display: inline-flex;
    align-items: center;
    gap: var(--sp-050);
    padding: var(--sp-025) var(--sp-100);
    border-radius: var(--r-sm);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    cursor: pointer;
  }
  .mode[aria-pressed='true'] { background: var(--bg-raised); color: var(--text-primary); font-weight: var(--fw-semibold); box-shadow: var(--shadow-raised); }
  .mode:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .status { display: none; }
  }
</style>
