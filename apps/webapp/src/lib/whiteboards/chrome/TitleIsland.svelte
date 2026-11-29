<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The island at the top start (W-1): the way back, the board's name and star, whether it is saved
  // in a glyph and a word, and the board's menu, which also switches between surface and list. On a
  // phone the frame's bar holds them all (scene board, L-11): the island hands the menu and the
  // saving state to the bar and keeps only the heading, which is read there, not drawn.
  import type { Snippet } from 'svelte';
  import { BarSeam, CanvasIsland, Icon, IconButton, Menu, VisuallyHidden, type MenuItem } from '@hubtask/design-system/components';

  import { live } from '../../data/live.svelte.ts';
  import { isLiveUnreachable } from '../../data/liveunreachable.ts';
  import { page } from '../../frame/page.svelte.ts';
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
    : writable ? t('app.whiteboards.status_saved')
    : t('app.whiteboards.status_reading'),
  );
  /** Everything is saved and the board is live: the tick and the word, never a colour alone (rule 3). */
  const isSaved = $derived(store.isLive && store.unsent === 0 && store.status !== 'offline' && store.status !== 'refused');
  /** A writer's board saved shows the scene's cloud; a reader's, live, the eye with "you can look" (scene states). */
  const glyph = $derived(isSaved ? (writable ? 'cloud-check' : 'eye') : undefined);

  const menuItems = $derived<MenuItem[]>([
    ...(writable ? [{ id: 'template', label: t('app.whiteboards.template_put_menu'), icon: 'layout-template' as const }] : []),
    { id: 'frames', label: t('app.whiteboards.frames'), icon: 'frame' },
    { id: 'links', label: t('app.whiteboards.backlinks'), icon: 'link' },
    // No export on a phone (§7 Whiteboard).
    ...(viewport.isCompact ? [] : [{ id: 'export', label: t('app.whiteboards.export'), icon: 'external-link' as const }]),
    // Surface or list is a row here at every width (the concept's §6.1). A phone draws neither the
    // history nor the moderation buttons: they are rows too, so the history, a vote and the timer
    // stay reachable (§7, WCAG 2.5.7).
    store.mode === 'list'
      ? { id: 'mode:surface', label: t('app.whiteboards.show_surface'), icon: 'layout-template' as const, hasSeparatorBefore: true }
      : { id: 'mode:list', label: t('app.whiteboards.show_list'), icon: 'list' as const, hasSeparatorBefore: true },
    ...(viewport.isCompact
      ? [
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
    else if (id === 'frames' || id === 'links' || id === 'export' || id === 'session' || id === 'history') void store.togglePane(id as Pane, document.querySelector<HTMLElement>('[data-board-menu], [data-opener="board-menu"]'));
    else boardMenu?.onselect(id);
  }

  /** On a phone the line under the title also says how full the board is, from four fifths on (W-14). */
  const phoneLine = $derived(store.fullness ? t('app.whiteboards.status_full', { status: statusText, percent: String(store.fullness.percent) }) : statusText);

  // On a phone the bar's ⋯ is the board's menu and the line under its title the saving state.
  $effect(() => {
    if (!viewport.isCompact) return;
    page.offer({ label: t('app.whiteboards.board_menu'), items: menuItems, onselect: menuChose, opener: 'board-menu' });
    return () => page.offer(undefined);
  });
  $effect(() => (viewport.isCompact ? page.annotate({ text: phoneLine, icon: glyph }) : undefined));
</script>

{#if viewport.isCompact}
  <div class="phone-heading">
    {@render heading()}
    <VisuallyHidden><span aria-live="polite" data-board-status data-glyph={glyph}>{statusText}</span></VisuallyHidden>
  </div>
{:else}
  <CanvasIsland corner="top-start" class="island top-left" label={t('app.whiteboards.island_title')} data-board-island="title" bind:element={store.islands.title} bind:width={store.islands.titleWidth}>
    {#if back}<IconButton size="sm" icon="chevron-left" tone="subtle" label={t('app.whiteboards.back_to_boards')} onclick={() => onnavigate(back)} />{/if}
    <div class="name">{@render heading()}</div>
    <span class="status" class:saved={isSaved} aria-live="polite" data-board-status data-glyph={glyph}>
      {#if glyph}<Icon name={glyph} size="sm" />{/if}{statusText}
    </span>
    <BarSeam />
    <Menu label={t('app.whiteboards.board_menu')} items={menuItems} onselect={menuChose} placement={{ side: 'block-end', align: 'end' }}>
      {#snippet trigger(props)}
        <IconButton size="sm" icon="ellipsis" tone="subtle" label={t('app.whiteboards.board_menu')} data-board-menu {...props} />
      {/snippet}
    </Menu>
  </CanvasIsland>
{/if}

<style>
  .name { min-inline-size: 0; flex: 0 1 auto; padding-inline: var(--sp-050); }
  /* A long status gives way before the board's name does. */
  .status { display: inline-flex; align-items: center; gap: var(--sp-050); flex: 0 100 auto; min-inline-size: 0; overflow: hidden; padding-inline: var(--sp-050) var(--sp-100); color: var(--text-secondary); font-size: var(--fs-075); text-overflow: ellipsis; white-space: nowrap; }
  /* The glyph and the word say it in the secondary tone: a status colour stands only on its
     surface (design-system.md §6 rule 3, which lint-status holds), so no success colour on the cloud. */
  .status :global(.icon) { flex: none; }
</style>
