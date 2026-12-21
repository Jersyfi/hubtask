<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The island at the top start (W-1): the way back, the board's name and star, whether it is saved
  // in a glyph and a word, and the board's menu, which also switches between surface and list. On a
  // phone the frame's bar holds them all (scene board, L-11): the island hands the menu and the
  // saving state to the bar and keeps only the heading, which is read there, not drawn.
  import { untrack, type Snippet } from 'svelte';
  import { BarSeam, Button, CanvasIsland, Icon, IconButton, Menu, Tooltip, VisuallyHidden, type MenuItem } from '@hubtask/design-system/components';

  import { announcer } from '../../announce.svelte.ts';
  import { holdsHere } from '../../data/capability.svelte.ts';
  import { live } from '../../data/live.svelte.ts';
  import { help } from '../../frame/help.svelte.ts';
  import { isLiveUnreachable } from '../../data/liveunreachable.ts';
  import { page } from '../../frame/page.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import { formatDay } from '../../i18n/datetime.ts';
  import { device } from '../../device.svelte.ts';
  import type { BoardStore, Pane } from '../store/BoardStore.svelte.ts';
  import type { Focus } from '../store/focus.svelte.ts';
  import BackgroundOptions from './BackgroundOptions.svelte';
  import { BACKGROUND_LABELS, COLOUR_LABELS } from './background.ts';
  import FocusIsland from './FocusIsland.svelte';
  import { palette } from '../../palette/palette.svelte.ts';
  import { drawnKeysOf } from '../../shortcuts.ts';
  import { boardRows, command, menuActs } from '../commands.ts';
  import { keys } from '../objectacts.ts';
  import { titleState } from './titlestate.ts';

  interface Props {
    store: BoardStore;
    focus: Focus;
    heading: Snippet;
    back?: string;
    onnavigate: (path: string) => void;
    boardMenu?: { items: readonly MenuItem[]; onselect: (id: string) => void };
  }

  const { store, focus, heading, back, onnavigate, boardMenu }: Props = $props();
  const writable = $derived(store.writable);

  /** The saving state in a few words, its sentence in the bubble (scene states; titlestate.ts). */
  const said = $derived(titleState({
    status: store.status, refusedFor: store.refusedFor, mayWrite: store.mayWrite, writable, unsent: store.unsent,
    isUnreachable: isLiveUnreachable(store.status, store.failedAttempts, live.state),
    lookingWhen: store.looking ? formatDay(store.looking.version.created_at, messages.locale) : undefined,
    isLive: store.isLive, saveFailed: store.saveFailed, heldByNewer: store.heldByNewer !== undefined, heldSaver: Boolean(store.heldSaver), keepFailed: store.keepFailed,
  }));
  const state = $derived({ ...said, word: t(said.word.code, said.word.params), detail: said.detail ? t(said.detail.code, said.detail.params) : undefined });
  const statusText = $derived(state.word);
  // A change too large is said once as it is refused, not on each reading of the word; on a phone
  // its note under the bar says it (BoardNotes).
  let wasRetry = false;
  $effect(() => {
    const isRetry = said.isRetry === true;
    untrack(() => {
      if (isRetry && !wasRetry && !viewport.isCompact) announcer.say(t('app.live.too_large'));
      wasRetry = isRetry;
    });
  });
  /** Everything is saved and the board is live: the cloud and the word, never a colour alone (rule 3). */
  const isSaved = $derived(writable && store.isLive && store.unsent === 0 && store.status !== 'offline' && store.status !== 'refused' && !store.saveFailed && !(store.heldByNewer && !store.heldSaver));
  const glyph = $derived(state.glyph);

  /**
   * What the view's corner folds into this menu (scene board): on a tablet find, the zoom, the map and
   * *Help and shortcuts*, the corner keeping the frames and *Fit*; on a phone, which draws no
   * corner, find on the board, the zoom, *Fit* and the map. The palette has them already, as the board's commands.
   */
  const viewRows = $derived.by<MenuItem[]>(() => {
    if (!viewport.isBelowExpanded) return store.isFindInCorner ? [] : [{ id: 'view.find', label: t(command('view.find').label), icon: command('view.find').icon, shortcut: keys('view.find') }];
    const ids = viewport.isCompact ? ['view.find', 'view.zoom_in', 'view.zoom_out', 'view.zoom_reset', 'view.fit', 'view.map'] : ['view.find', 'view.zoom_in', 'view.zoom_out', 'view.zoom_reset', 'view.map'];
    const rows: MenuItem[] = ids.map((id) => {
      const it = command(id);
      return { id, label: t(it.label), icon: it.icon, shortcut: keys(id) };
    });
    return viewport.isCompact ? rows : [...rows, { id: 'help', label: t('app.shortcuts.help'), icon: 'circle-help', shortcut: { drawn: drawnKeysOf('help'), aria: 'Shift+?' } }];
  });

  // One row opens the board's background panel; its value is the colour and the pattern (D-69).
  const backgroundRow = $derived<MenuItem>({
    id: 'background', label: t('app.whiteboards.background_more'), hasSeparatorBefore: true,
    description: t('app.whiteboards.background_summary', { colour: t(COLOUR_LABELS[store.backgroundColor]), pattern: t(BACKGROUND_LABELS[store.background]) }),
    ...(store.looking ? { disabledReason: t('app.whiteboards.looking_menu_reason') } : {}),
  });
  // A phone's sheet draws no keys (scene background).
  const snapRow = $derived<MenuItem>({
    id: 'snap', label: t('app.whiteboards.snap'), description: t('app.whiteboards.snap_detail'), kind: 'checkbox', checked: device.boardSnap,
    ...(viewport.isCompact ? {} : { shortcut: keys('snap') }),
  });

  const menuItems = $derived<MenuItem[]>([
    // A phone offers no templates on a board (the concept's §6.10), as *Insert* does not there.
    ...(writable && !viewport.isCompact ? [{ id: 'template', label: t('app.whiteboards.template_put_menu'), icon: 'layout-template' as const }] : []),
    // Only whoever may shape the workspace keeps a template (P-05): absent for everyone else, and on a phone.
    ...(holdsHere('STRUCTURE') === true && !viewport.isCompact ? [{ id: 'save-template', label: t('app.whiteboards.save_template_menu'), icon: 'copy' as const }] : []),
    { id: 'frames', label: t('app.whiteboards.frames'), icon: 'frame' },
    { id: 'links', label: t('app.whiteboards.backlinks'), icon: 'link' },
    // No export on a phone (§7 Whiteboard).
    ...(viewport.isCompact ? [] : [{ id: 'export', label: t('app.whiteboards.export_menu'), icon: 'download' as const }]),
    // Surface or list is a row here at every width (the concept's §6.1). A phone draws neither the
    // history nor the moderation buttons: they are rows too, so the history, a vote and the timer
    // stay reachable (§7, WCAG 2.5.7).
    store.mode === 'list'
      ? { id: 'mode:surface', label: t('app.whiteboards.show_surface'), icon: 'layout-template' as const, hasSeparatorBefore: true }
      : { id: 'mode:list', label: t('app.whiteboards.show_list'), icon: 'list' as const, hasSeparatorBefore: true },
    ...(viewport.isCompact
      ? [
          ...(writable ? [{ id: 'session', label: t('app.whiteboards.moderate'), icon: 'timer' as const }] : []),
          { id: 'history', label: t('app.whiteboards.history'), icon: 'rotate-ccw-clock' as const },
        ]
      : []),
    { id: 'who', label: t('app.whiteboards.who_menu'), icon: 'users', hasSeparatorBefore: true },
    // The board's background and the person's snap, for whoever may write the board: a reader changes
    // no board and places nothing (UC-CNV-01 checks 32 and 33, P-05).
    ...(store.mayWrite ? [backgroundRow, snapRow] : []),
    // Focus is a view of one person: a reader has it, offline and while a version is looked at too (UC-CNV-01/34).
    {
      id: 'focus', label: t(focus.isOn ? 'app.whiteboards.focus_leave' : 'app.whiteboards.focus'), icon: focus.isOn ? 'minimize-2' : 'maximize-2', hasSeparatorBefore: true,
      ...(viewport.isCompact ? {} : { shortcut: keys('focus') }),
    },
    ...viewRows,
    // The screen's verbs change the board: while a version is looked at they wait, with their reason.
    ...(boardMenu?.items ?? []).map((item, i) => ({
      ...item,
      ...(i === 0 ? { hasSeparatorBefore: true } : {}),
      ...(store.looking ? { disabledReason: t('app.whiteboards.looking_menu_reason') } : {}),
    })),
  ]);

  function menuChose(id: string) {
    if (id === 'template') store.isTemplating = true;
    else if (id === 'save-template') store.isSavingTemplate = true;
    else if (id === 'who') store.isShowingWho = true;
    // After the menu has closed and given the focus back to ⋯, so the panel takes it from there.
    else if (id === 'background') queueMicrotask(() => (store.isBackgroundOpen = true));
    else if (id === 'snap') device.setBoardSnap(!device.boardSnap);
    else if (id === 'focus') focus.toggle();
    else if (id === 'mode:list' || id === 'mode:surface') store.mode = id === 'mode:list' ? 'list' : 'surface';
    else if (id.startsWith('view.')) command(id).run(store);
    else if (id === 'help') help.open();
    else if (id === 'frames' || id === 'links' || id === 'export' || id === 'session' || id === 'history') void store.togglePane(id as Pane, document.querySelector<HTMLElement>('[data-board-menu], [data-opener="board-menu"]'));
    else boardMenu?.onselect(id);
  }

  // The board's menu in the palette too (§11.4), while the board is open.
  $effect(() => palette.provide('whiteboard-menu', { rows: (words) => boardRows(menuActs(menuItems.filter((item) => !viewRows.includes(item)), menuChose), words, t('app.whiteboards.palette_heading')) }));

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

{#snippet status()}
  <span class="status" class:saved={isSaved} data-tone={state.tone} aria-live="polite" data-board-status data-glyph={glyph}>
    {#if glyph}<Icon name={glyph} size="sm" />{/if}{statusText}
  </span>
{/snippet}

{#if viewport.isCompact}
  <!-- In Focus the phone's bar is gone: the way out, the title and the board's menu stand in an island. -->
  {#if focus.isOn}<FocusIsland title={store.title} items={menuItems} onselect={menuChose} onleave={() => focus.leave()} />{/if}
  <div class="phone-heading">
    {@render heading()}
    <VisuallyHidden><span aria-live="polite" data-board-status data-glyph={glyph}>{statusText}</span></VisuallyHidden>
  </div>
{:else}
  <CanvasIsland corner="top-start" class="island top-left" label={t('app.whiteboards.island_title')} data-board-island="title" bind:element={store.islands.title} bind:width={store.islands.titleWidth}>
    <!-- In Focus the way back leaves Focus first, and says so. -->
    {#if back}<IconButton size="sm" icon="chevron-left" tone="subtle" label={t(focus.isOn ? 'app.whiteboards.focus_leave' : 'app.whiteboards.back_to_boards')} onclick={() => (focus.isOn ? focus.leave() : onnavigate(back))} />{/if}
    <div class="name">{@render heading()}</div>
    {#if state.detail}
      <Tooltip text={statusText} detail={state.detail} placement={{ side: 'block-end', align: 'start' }}>{@render status()}</Tooltip>
    {:else}
      {@render status()}
    {/if}
    <!-- Only on a change too large to send: the sentence is the word's detail, said once by the status. -->
    {#if state.isRetry}<Button size="sm" tone="subtle" icon="rotate-cw" onclick={() => store.retryLive()}>{t('app.retry')}</Button>{/if}
    <BarSeam />
    <Menu label={t('app.whiteboards.board_menu')} items={menuItems} onselect={menuChose} placement={{ side: 'block-end', align: 'end' }}>
      {#snippet trigger(props)}
        <IconButton size="sm" icon="ellipsis" tone="subtle" label={t('app.whiteboards.board_menu')} data-board-menu {...props} />
      {/snippet}
    </Menu>
  </CanvasIsland>
{/if}


{#if store.mayWrite}<BackgroundOptions {store} />{/if}

<style>
  .name { min-inline-size: 0; flex: 0 1 auto; padding-inline: var(--sp-050); }
  /* The board's name gives way before the status does: the saving state stays readable. */
  .status { display: inline-flex; align-items: center; gap: var(--sp-050); flex: none; min-inline-size: 0; overflow: hidden; padding-inline: var(--sp-050) var(--sp-100); color: var(--text-secondary); font-size: var(--fs-075); text-overflow: ellipsis; white-space: nowrap; }
  /* The glyph and the word say it in the secondary tone: a status colour stands only on its
     surface (design-system.md §6 rule 3, which lint-status holds), so no success colour on the cloud. */
  .status :global(.icon) { flex: none; }
  /* Unsent changes and a failed save stand on their status surface, glyph and word in its text tone. */
  .status[data-tone='warning'] { padding-block: var(--sp-025); border-radius: var(--r-sm); background: var(--status-warning-surface); color: var(--status-warning-text); }
  .status[data-tone='danger'] { padding-block: var(--sp-025); border-radius: var(--r-sm); background: var(--status-danger-surface); color: var(--status-danger-text); }
</style>
