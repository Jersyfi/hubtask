<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The bar above the selection (W-4, W-6), in a fixed order: colour, size, arrow, comment, lock,
  // task from it, ⋯. On a phone it waits to be asked for. *Task from it* asks collection and type:
  // the words become the title, the note the card.
  import { untrack } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import { Button, FloatingBar, IconButton, Menu, Select, type MenuItem } from '@hubtask/design-system/components';
  import { DEFAULT_SIZE, ROUTES, SHAPES, bounds, connectorPoints, type Element, type Shape } from '@hubtask/whiteboard';

  import { manifest } from '../../data/capabilities.svelte.ts';
  import { entryTypes, entryTypesOffered, offeredTypes, typesShown } from '../../data/entrytypes.svelte.ts';
  import { BOARD_COLOURS, notesInFrame } from '../../data/whiteboards.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore, Size } from '../store/BoardStore.svelte.ts';

  interface Props {
    store: BoardStore;
    /** The hub's collections, offered to hold a sticky note made an entry (UC-CNV-02). */
    collections: readonly { id: string; name: string; settings?: { entry_types?: Record<string, readonly string[]> } }[];
  }

  const { store, collections }: Props = $props();
  /** A move or a resize is under way: the bar steps out of its way. */
  const isGesturing = $derived(store.gesture?.kind === 'move' || store.gesture?.kind === 'resize');
  const chosen = $derived(store.chosen);
  const byId = $derived(store.byId);
  const view = $derived(store.view);

  let isMakingEntry = $state(false);
  let entryCollection = $state<string>('');
  let entryKind = $state<string>('');
  $effect(() => { if (store.selected.length === 0) untrack(() => { store.isBarAsked = false; isMakingEntry = false; }); });

  /** The entry types a collection offers at the task level, where the workflows module is on (UC-FLW-01). */
  $effect(() => untrack(() => (store.writable ? entryTypes.open() : undefined)));
  const kindsIn = (collectionId: string) => {
    if (!typesShown(manifest.value)) return [];
    const collection = collections.find((each) => each.id === collectionId);
    return offeredTypes(entryTypes.all, 'TASK', entryTypesOffered(collection?.settings, 'TASK'), store.board.hub_id);
  };
  const kinds = $derived(entryCollection ? kindsIn(entryCollection) : []);
  const notesToTurn = $derived(
    chosen?.kind === 'FRAME' ? notesInFrame(store.elements, chosen)
    : store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e && (e.kind === 'STICKY' || e.kind === 'SHAPE') && !!(e.text ?? '').trim()),
  );

  function makeEntries() {
    isMakingEntry = false;
    void store.makeEntries(notesToTurn, entryCollection, kinds.find((each) => each.key === entryKind) ?? kinds[0]);
  }

  const chosenAll = $derived(store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e));
  const showsBar = $derived(
    store.mode === 'surface' && chosenAll.length > 0 && !store.editing && !isGesturing && (!viewport.isCompact || store.isBarAsked),
  );
  /** Where the selection stands on the screen: the bar sits above it, centred. */
  const selectionOnScreen = $derived.by(() => {
    // A connector chosen alone stands where its line runs, between the objects it joins.
    const lines = chosenAll.filter((e) => e.kind === 'CONNECTOR').flatMap((e) => connectorPoints(e, byId));
    const area = bounds(chosenAll.filter((e) => e.kind !== 'CONNECTOR'))
      ?? bounds(lines.map((p, i): Element => ({ id: `line-${i}`, kind: 'TEXT', x: p.x, y: p.y, width: 0, height: 0 })));
    if (!area) return undefined;
    return {
      x: ((area.left + area.right) / 2 - view.x) * view.zoom,
      top: (area.top - view.y) * view.zoom,
      bottom: (area.bottom - view.y) * view.zoom,
    };
  });
  let barWidth = $state(0);
  const colourable = $derived(chosenAll.length > 0 && chosenAll.every((e) => e.kind === 'STICKY' || e.kind === 'SHAPE' || e.kind === 'STROKE'));
  const sizeable = $derived(chosen && (chosen.kind === 'STICKY' || chosen.kind === 'SHAPE' || chosen.kind === 'TEXT'));
  const sizeNow = $derived.by<Size>(() => {
    if (!chosen) return 'M';
    const base = DEFAULT_SIZE[chosen.kind].width || 1;
    const ratio = chosen.width / base;
    return ratio < 0.875 ? 'S' : ratio > 1.25 ? 'L' : 'M';
  });
  const isGrouped = $derived(store.selected.some((id) => !!byId.get(id)?.group));
  const moreItems = $derived<MenuItem[]>([
    ...(chosen && chosen.kind !== 'CARD' && chosen.kind !== 'CONNECTOR' && chosen.kind !== 'STROKE' && chosen.kind !== 'LINK' ? [{ id: 'edit', label: t('app.whiteboards.edit_words'), icon: 'pencil' as const }] : []),
    ...(chosen?.kind === 'CARD' && store.cardOf(chosen)?.available ? [{ id: 'open', label: t('app.whiteboards.card_open_entry'), icon: 'arrow-right' as const }] : []),
    ...(chosen?.kind === 'FILE' ? [{ id: 'file', label: t('app.whiteboards.file_open_button'), icon: 'file-text' as const }] : []),
    ...(chosen?.kind === 'SHAPE' ? SHAPES.map((each) => ({ id: `shape:${each}`, label: t(`app.whiteboards.shape_${each.toLowerCase()}`), icon: 'shapes' as const })) : []),
    ...(chosen?.kind === 'CONNECTOR' ? ROUTES.map((each) => ({ id: `route:${each}`, label: t(`app.whiteboards.route_${each.toLowerCase()}`), icon: 'move-up-right' as const })) : []),
    ...(chosen?.kind === 'LINK' ? [{ id: 'address', label: t('app.whiteboards.link_address'), icon: 'link' as const }] : []),
    ...(chosen?.kind === 'CONNECTOR' ? [] : [{ id: 'connect', label: t('app.whiteboards.connect_to'), icon: 'move-up-right' as const, hasSeparatorBefore: true }]),
    { id: 'add', label: t('app.whiteboards.add_to_selection'), icon: 'plus' },
    ...(isGrouped ? [{ id: 'ungroup', label: t('app.whiteboards.ungroup'), icon: 'group' as const }] : store.selected.length > 1 ? [{ id: 'group', label: t('app.whiteboards.group'), icon: 'group' as const }] : []),
    { id: 'duplicate', label: t('app.whiteboards.duplicate'), icon: 'copy' },
    ...(chosen ? [{ id: 'front', label: t('app.whiteboards.front'), icon: 'layers' as const }, { id: 'back', label: t('app.whiteboards.back'), icon: 'layers' as const }] : []),
    { id: 'remove', label: t('app.whiteboards.remove'), icon: 'trash', isDestructive: true, hasSeparatorBefore: true },
  ]);
  /** The ⋯ of the bar, and the keyboard's way to connect and to add to the choice (WCAG 2.5.7). */
  function moreChose(id: string) {
    const one = chosen;
    const { model } = store;
    if (id === 'edit' && one) store.edit(one.id);
    else if (id === 'open' && one) store.openCard(one);
    else if (id === 'file' && one) void store.openFile(one.media_id);
    else if (id.startsWith('shape:') && one) model.update(one.id, { shape: id.slice(6) as Shape });
    else if (id.startsWith('route:') && one) model.update(one.id, { route: id.slice(6) as Element['route'] });
    else if (id === 'connect' || id === 'add' || id === 'address') { store.picking = id; store.pickedId = id === 'address' ? one?.url ?? '' : ''; }
    else if (id === 'group') store.group();
    else if (id === 'ungroup') store.ungroup();
    else if (id === 'duplicate') store.duplicate();
    else if (id === 'front' && one) model.front(one.id);
    else if (id === 'back' && one) model.back(one.id);
    else if (id === 'remove') store.remove();
  }
</script>

{#if showsBar && store.writable && selectionOnScreen}
  <!-- The bar above the selection, in a fixed order (W-4): colour, size, arrow, comment, lock, task from it, ⋯. -->
  <FloatingBar
    class={['selbar', selectionOnScreen.top < 120 && 'below']}
    role="toolbar"
    aria-label={store.selected.length > 1 ? t('app.whiteboards.several', { count: String(store.selected.length) }) : t(`app.whiteboards.kind_${chosen?.kind.toLowerCase() ?? 'sticky'}`)}
    bind:width={barWidth}
    at={{ inlineStart: `${Math.min(Math.max(selectionOnScreen.x, barWidth / 2 + 8), view.width - barWidth / 2 - 8)}px`, blockStart: `${selectionOnScreen.top < 120 ? selectionOnScreen.bottom + 16 : selectionOnScreen.top - 16}px` }}
    data-board-bar
  >
    {#if store.selected.length > 1}
      <span class="bar-words">{t('app.whiteboards.several', { count: String(store.selected.length) })}</span>
      <span class="seam" aria-hidden="true"></span>
    {/if}
    {#if colourable}
      <div class="swatches" role="radiogroup" aria-label={t('app.whiteboards.colour')}>
        {#each BOARD_COLOURS as colour (colour)}
          <button type="button" role="radio" aria-checked={chosen?.color_token === colour} aria-label={t(`app.colour.${colour}`)} class="swatch" style:background={tokens.label[colour].bg} onclick={() => store.colourAll(chosenAll, colour)}></button>
        {/each}
      </div>
      <span class="seam" aria-hidden="true"></span>
    {/if}
    {#if sizeable}
      <Menu label={t('app.whiteboards.size')} items={(['S', 'M', 'L'] as const).map((each) => ({ id: each, label: t(`app.whiteboards.size_${each.toLowerCase()}`) }))} onselect={(id: string) => store.sizeTo(id as Size)} placement={{ side: 'block-start', align: 'center' }}>
        {#snippet trigger(props)}
          <Button size="sm" tone="subtle" icon="type" data-bar="size" {...props}>{sizeNow}</Button>
        {/snippet}
      </Menu>
    {/if}
    {#if chosen && chosen.kind !== 'CONNECTOR' && chosen.kind !== 'STROKE'}
      <IconButton size="sm" icon="move-up-right" label={t('app.whiteboards.arrow_from')} data-bar="arrow" onclick={() => store.arrowFrom()} />
    {/if}
    <IconButton size="sm" icon="message-circle" label={t('app.whiteboards.comment_here')} data-bar="comment" onclick={() => store.commentHere()} />
    <IconButton size="sm" icon="lock" tone="subtle" aria-pressed={chosenAll.every((e) => e.locked)} label={t(chosenAll.every((e) => e.locked) ? 'app.whiteboards.unlock' : 'app.whiteboards.lock')} data-bar="lock" onclick={() => store.lockAll(chosenAll)} />
    {#if store.selected.length > 1}
      <IconButton size="sm" icon="align-start-vertical" label={t('app.whiteboards.align_top')} onclick={() => store.alignTop(chosenAll)} />
      <IconButton size="sm" icon="layout-grid" label={t('app.whiteboards.arrange')} onclick={() => store.arrangeGrid(chosenAll)} />
    {/if}
    {#if notesToTurn.length > 0}
      <span class="seam" aria-hidden="true"></span>
      <Button size="sm" tone={isMakingEntry ? 'primary' : 'secondary'} icon="square-check" aria-expanded={isMakingEntry} data-bar="task"
        onclick={() => { isMakingEntry = !isMakingEntry; entryCollection = entryCollection || collections[0]?.id || ''; entryKind = ''; }}>
        {notesToTurn.length > 1 || chosen?.kind === 'FRAME' ? t('app.whiteboards.make_entries', { count: String(notesToTurn.length) }) : t('app.whiteboards.make_entry')}
      </Button>
    {/if}
    <Menu label={t('app.whiteboards.more')} items={moreItems} onselect={moreChose} placement={{ side: 'block-start', align: 'end' }}>
      {#snippet trigger(props)}
        <IconButton size="sm" icon="ellipsis" label={t('app.whiteboards.more')} data-bar="more" {...props} />
      {/snippet}
    </Menu>
    {#if isMakingEntry}
      <!-- Task from it asks collection and type (W-6): the words become the title, the note the card. -->
      <div class="make" role="group" aria-labelledby="board-make-title" data-board-make>
        <p class="make-title" id="board-make-title">{notesToTurn.length > 1 ? t('app.whiteboards.make_entries_title', { count: String(notesToTurn.length) }) : t('app.whiteboards.make_entry_title')}</p>
        <p class="quiet small">{t('app.whiteboards.make_entry_hint')}</p>
        {#if collections.length === 0}
          <p class="quiet">{t('app.whiteboards.no_collections')}</p>
        {:else}
          <Select size="sm" label={t('app.whiteboards.entry_in')} bind:value={entryCollection} options={collections.map((each) => ({ value: each.id, label: each.name }))} />
          {#if kinds.length > 1}
            <div class="kinds" role="radiogroup" aria-label={t('app.whiteboards.entry_type')}>
              {#each kinds as each, i (each.key)}
                <button type="button" role="radio" class="kind" aria-checked={entryKind ? entryKind === each.key : i === 0} onclick={() => (entryKind = each.key)}>{each.name ?? t('app.whiteboards.entry_type_task')}</button>
              {/each}
            </div>
          {/if}
          <div class="make-foot">
            <Button size="sm" tone="subtle" onclick={() => (isMakingEntry = false)}>{t('app.links.cancel')}</Button>
            <Button size="sm" tone="primary" onclick={makeEntries}>{notesToTurn.length > 1 ? t('app.whiteboards.make_entries_confirm', { count: String(notesToTurn.length) }) : t('app.whiteboards.make_entry_confirm')}</Button>
          </div>
        {/if}
      </div>
    {/if}
  </FloatingBar>
{/if}

<style>
  .seam { align-self: stretch; inline-size: var(--bw-hairline); margin-inline: var(--sp-050); background: var(--border-subtle); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .small { font-size: var(--fs-075); }
  /* The bar's one primary act, tinted as the brand while its form is shut (scene wsel). */
  .bar-words { padding-inline: var(--sp-050); font-size: var(--fs-075); font-weight: var(--fw-semibold); }
  .make {
    position: absolute;
    inset-block-start: calc(100% + var(--sp-100));
    inset-inline-end: 0;
    inline-size: var(--layout-pane-width);
    max-inline-size: 90vw;
    display: grid;
    gap: var(--sp-100);
    padding: var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-raised);
    box-shadow: var(--shadow-overlay);
    white-space: normal;
  }
  .make-title { margin: 0; font-weight: var(--fw-semibold); }
  .make-foot { display: flex; justify-content: end; gap: var(--sp-100); }
  .kinds { display: flex; padding: var(--sp-025); border-radius: var(--r-md); background: var(--bg-surface-sunken); }
  .kind { all: unset; flex: 1 1 0; text-align: center; padding: var(--sp-050); border-radius: var(--r-sm); font-size: var(--fs-075); cursor: pointer; }
  .kind[aria-checked='true'] { background: var(--bg-raised); font-weight: var(--fw-semibold); box-shadow: var(--shadow-raised); }
  .kind:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); }
  .swatches { display: flex; gap: var(--sp-050); padding-inline: var(--sp-050); }
  .swatch { inline-size: var(--sp-200); block-size: var(--sp-200); padding: 0; border: var(--bw-hairline) solid var(--border-default); border-radius: var(--r-full); cursor: pointer; }
  .swatch[aria-checked='true'] { outline: var(--bw-ring) solid var(--accent-primary); outline-offset: var(--bw-hairline); }
</style>
