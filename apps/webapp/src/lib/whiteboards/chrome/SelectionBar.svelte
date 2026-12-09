<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The bar at the selection (the concept's §6.3, `specification-client.md` §11.2–§11.3): the row
  // `bars.ts` gives the choice, in its order, as far as it applies. It is a `FloatingToolbar` in
  // the room between the top islands and the dock, anchored to the selection's box with a chosen
  // frame's name included, so it never covers an island, the dock or that name (L-7); what does
  // not fit folds under ⋯. On a phone it stands at the foot above the dock, once *Properties*
  // asks for it.
  import { untrack } from 'svelte';
  import { Button, FloatingToolbar, Icon, IconButton, Menu, Popover, SwatchGroup, Tooltip, type MenuItem } from '@hubtask/design-system/components';
  import { ALIGNS, MAX_COLS, MAX_ROWS, ROUTES, SIZED_KINDS, TEXT_ALIGNS, bounds, connectorPoints, lineLook, linkHost, outlineName, tableShape, textAlignOf, textSizeOf, type Element, type TextAlign } from '@hubtask/whiteboard';

  import { entryTypes } from '../../data/entrytypes.svelte.ts';
  import { SWATCH_COLOURS } from '../../data/whiteboards.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { barKind, barOf, kindCode } from '../bars.ts';
  import { ALIGN_ICONS, DISTRIBUTE_ICONS, actsOf, keys, runAct, taskNotes, taskWords } from '../objectacts.ts';
  import { FRAME_NAME } from '../tools/select.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { SessionState } from '../store/sessionstate.svelte.ts';
  import TaskDialog from './dialogs/TaskDialog.svelte';
  import HeadPicker, { headPicture } from './HeadPicker.svelte';
  import LineChoice from './LineChoice.svelte';
  import OutlinePicker from './OutlinePicker.svelte';
  import TextSize from './TextSize.svelte';
  import { ALIGN_GLYPHS } from './textbar.ts';
  import { hasMark } from '../store/marks.ts';
  import { cardKind } from '../cards.ts';

  interface Props {
    store: BoardStore;
    /** The hub's collections, offered to hold a sticky note made an entry (UC-CNV-02). */
    collections: readonly { id: string; name: string; settings?: { entry_types?: Record<string, readonly string[]> } }[];
    sessionState: SessionState;
  }

  const { store, collections, sessionState }: Props = $props();
  /** A move or a resize is under way: the bar steps out of its way. */
  // A line being drawn or an end being dragged hides the bar as a move does (scene connect), and the small menu at a line's end stands alone.
  const isGesturing = $derived((store.gesture?.kind === 'move' && !store.gesture.isStill) || store.gesture?.kind === 'resize' || store.gesture?.kind === 'rotate'
    || (store.gesture?.kind === 'connect' && store.gesture.endX !== store.gesture.fromAt.x) || (store.gesture?.kind === 'end' && !!store.gesture.isMoved) || !!store.dropping);
  const chosen = $derived(store.chosen);
  const byId = $derived(store.byId);
  /** Before the live document arrives every act that would change the board says why it waits, as undo does (§3). */
  const waits = $derived(store.connectingReason ? t(store.connectingReason) : undefined);
  const view = $derived(store.view);

  let isColouring = $state(false);
  let isMoreOpen = $state(false);
  /** Each opening of ⋯ is one: a row it drew waiting keeps its place in it, as in the object's menu. */
  const moreOpening = $derived(isMoreOpen ? {} : undefined);
  let isOutlining = $state(false);
  let isLining = $state(false);
  // The object's menu asks for the outlines' pictures: they open at the bar.
  $effect(() => {
    if (store.asked !== 'shape.outline') return;
    untrack(() => { isOutlining = true; store.asked = undefined; });
  });
  /** Which end's heads stand open. */
  const heading = $state({ start: false, end: false });
  let isSizing = $state(false);
  /** Align's popover and distribute's: one panel with both, as scene arrange draws it under align. */
  let isAligning = $state(false);
  let isDistributing = $state(false);
  const AXES = ['x', 'y'] as const;
  let room = $state<HTMLElement | null>(null);
  let foot = $state<HTMLElement | null>(null);
  /** On a phone the bar's box is the foot's own lower edge: the bar stands on it, inside the foot. */
  const footBox = $derived.by(() => {
    void store.view.width; void store.view.height;
    const r = foot?.getBoundingClientRect();
    // design-system-lint-ignore: a box in the window, as getBoundingClientRect answers it.
    return r ? { left: r.left, top: r.bottom, width: r.width, height: 0 } : undefined;
  });
  $effect(() => { if (store.selected.length === 0) untrack(() => { store.isBarAsked = false; store.isMakingTask = false; }); });

  /** The entry types a collection offers at the task level, where the workflows module is on (UC-FLW-01). */
  $effect(() => untrack(() => (store.writable ? entryTypes.open() : undefined)));
  const notesToTurn = $derived.by(() => { void store.version; void store.selected; return taskNotes(store); });

  const chosenAll = $derived(store.selected.map((id) => byId.get(id)).filter((e): e is Element => !!e));
  const kind = $derived(barKind(chosenAll));
  const allLocked = $derived(chosenAll.length > 0 && chosenAll.every((e) => e.locked));
  const laidOut = $derived(chosenAll.filter((e) => e.kind !== 'CONNECTOR'));
  // A text's colour is its words' (`specification.md` §2.3, `color_token`; `specification-client.md` §11.3's row).
  const colourable = $derived(chosenAll.length > 0 && chosenAll.every((e) => e.kind === 'STICKY' || e.kind === 'SHAPE' || e.kind === 'STROKE' || e.kind === 'TEXT' || e.kind === 'FRAME'));
  const sizeable = $derived(!!chosen && SIZED_KINDS.has(chosen.kind));
  const isCoveredForMe = $derived(chosenAll.some((e) => store.covered.has(e.id)));
  const row = $derived(kind ? barOf(kind, (id) => {
    if (id === 'colour' || id === 'shape.fill') return colourable;
    if (id === 'text.size') return sizeable || chosen?.kind === 'TABLE';
    // Words this person cannot see get no marks from them (§10.2).
    if (id === 'text.align') return sizeable && !isCoveredForMe;
    if (id === 'text.bold' || id === 'text.italic' || id === 'text.list') return sizeable && !!chosen?.text && !isCoveredForMe;
    if (id === 'task.make') return notesToTurn.length > 0;
    if (id === 'card.open') return !!(chosen && store.cardOf(chosen)?.available);
    if (id === 'arrange.align') return laidOut.length > 1 && laidOut.some((e) => !e.locked);
    if (id === 'arrange.distribute') return laidOut.length > 2 && laidOut.some((e) => !e.locked);
    if (id === 'vote.take') return !!chosen && sessionState.myVotes.includes(chosen.id);
    return true;
  }, !!sessionState.voting?.open) : []);
  const items = $derived(row.filter((id) => id !== 'more'));
  /** On a phone's foot the words' finer acts stand under ⋯, bold stays on a thumb target (scene select). */
  const FOLDED_ON_PHONE: ReadonlySet<string> = new Set(['text.italic', 'text.list', 'text.align']);

  // The object's menu open, the bar steps aside: the menu holds its acts (scene arrange draws none).
  const showsBar = $derived(store.mode === 'surface' && chosenAll.length > 0 && !store.editing && !store.menu && store.writable && (!viewport.isCompact || store.isBarAsked));
  /** The selection's box in the window, a chosen frame's name included; a connector by its line. */
  const box = $derived.by(() => {
    const surface = store.parts.surface?.getBoundingClientRect();
    void view.x; void view.y; void view.zoom; void store.version;
    if (!surface) return undefined;
    const connectors = chosenAll.filter((e) => e.kind === 'CONNECTOR');
    const lines = connectors.flatMap((e) => connectorPoints(e, byId));
    // A connector alone: its line and the objects it joins, so the bar stands above them all and
    // covers neither end's words (scene select).
    const ends = connectors.flatMap((e) => [e.from, e.to]).map((id) => (id ? byId.get(id) : undefined)).filter((e): e is Element => !!e);
    const area = bounds(chosenAll.filter((e) => e.kind !== 'CONNECTOR'))
      ?? bounds([...ends, ...lines.map((p, i): Element => ({ id: `line-${i}`, kind: 'TEXT', x: p.x, y: p.y, width: 0, height: 0 }))]);
    if (!area) return undefined;
    // A frame's name stands above its box; the bar keeps clear of it.
    const name = chosenAll.some((e) => e.kind === 'FRAME' && e.y === area.top) ? FRAME_NAME : 0;
    // A note's or a shape's quick handles stand beside its sides, and a text's turn handle above it;
    // the bar keeps clear of them too.
    // A table's grips and its ends' "+" stand outside it (§7.4); the bar keeps clear of them as well.
    const one = chosenAll.length === 1 && !allLocked;
    const reach = one && (chosen?.kind === 'STICKY' || chosen?.kind === 'SHAPE' || chosen?.kind === 'TEXT' || chosen?.kind === 'CARD') ? reachOf('--layout-quick')
      : one && chosen?.kind === 'TABLE' ? reachOf('--sp-300') : 0;
    return {
      // design-system-lint-ignore: a box in the window, as getBoundingClientRect answers it.
      left: surface.left + (area.left - view.x) * view.zoom,
      top: surface.top + (area.top - name - view.y) * view.zoom - reach,
      width: (area.right - area.left) * view.zoom,
      height: (area.bottom - area.top + name) * view.zoom + 2 * reach,
    };
  });

  /**
   * How far a control drawn outside the selection reaches beyond its side: its centre's distance and
   * its disc. A quick handle's are the tokens `HandleSet` draws it by, a table's end "+" `TableEdges`'.
   */
  function reachOf(centre: string): number {
    const style = getComputedStyle(document.documentElement);
    return [centre, '--sp-150'].reduce((sum, name) => sum + (Number.parseFloat(style.getPropertyValue(name)) || 0), 0);
  }

  const sizeNow = $derived(chosen ? textSizeOf(chosen) : 14);
  const alignNow = $derived<TextAlign>(chosen ? textAlignOf(chosen) : 'LEFT');
  /** Whether every word of the chosen object carries the mark: the bar's toggle is pressed. */
  const markedNow = $derived.by(() => {
    const text = chosen?.text ?? '';
    return { bold: hasMark(text, 'bold'), italic: hasMark(text, 'italic'), list: hasMark(text, 'list') };
  });
  /**
   * The swatch shows the choice's colour; a text or a stroke without one is drawn in ink; a frame
   * without one in slate, square, as the scene draws it.
   */
  const colourNow = $derived(chosenAll.find((e) => e.color_token)?.color_token ?? (chosenAll.every((e) => e.kind === 'TEXT' || e.kind === 'STROKE') ? 'ink' : chosenAll.every((e) => e.kind === 'FRAME') ? 'slate' : 'amber'));
  /** Strokes show the colour they are drawn in, a marker's see-through (scene penbar). */
  const strokeLook = $derived(chosenAll.length > 0 && chosenAll.every((e) => e.kind === 'STROKE') ? (chosenAll.every((e) => e.pen === 'HIGHLIGHTER') ? 'marker' : 'line') : undefined);
  const taskWordsNow = $derived.by(() => { void notesToTurn; return taskWords(store); });
  const label = $derived(store.selected.length > 1
    ? t('app.whiteboards.several', { count: String(store.selected.length) })
    : t(kindCode(chosen?.kind ?? '')));
  /** Why a table takes no more rows or columns, at its limit (§7.4); undefined while it has room. */
  function tableFull(table: Element | undefined, axis: 'row' | 'col'): string | undefined {
    if (table?.kind !== 'TABLE') return undefined;
    const { rows, cols } = tableShape(table);
    if (axis === 'row') return rows >= MAX_ROWS ? t('app.whiteboards.table_rows_full', { maximum: String(MAX_ROWS) }) : undefined;
    return cols >= MAX_COLS ? t('app.whiteboards.table_cols_full', { maximum: String(MAX_COLS) }) : undefined;
  }
  /** ⋯: what folded out of the row first, then the object's menu whole, as a right click opens it (§11.3). */
  function moreOf(folded: readonly string[]): MenuItem[] {
    const out: MenuItem[] = folded.map((id, i) => ({
      id: `bar:${id}`, label: t(LABELS[id] ?? 'app.whiteboards.more'), icon: iconOf(id), hasSeparatorBefore: i === 0 ? false : undefined,
      disabledReason: id === 'table.row.add' ? tableFull(chosen, 'row') : id === 'table.col.add' ? tableFull(chosen, 'col') : undefined,
    }));
    const acts = actsOf(store, moreOpening);
    if (out.length > 0 && acts[0]) acts[0] = { ...acts[0], hasSeparatorBefore: true };
    return [...out, ...acts];
  }
  /** A card's open act names what it opens: the entry, or the page or board by its title. */
  const cardOpenLabel = $derived(chosen?.kind === 'CARD' && cardKind(chosen) !== 'ENTRY' ? t('app.whiteboards.card_open', { title: store.cardOf(chosen)?.title ?? '' }) : t('app.whiteboards.card_open_entry'));
  const LABELS: Record<string, string> = {
    colour: 'app.whiteboards.colour', 'shape.fill': 'app.whiteboards.colour', 'text.size': 'app.whiteboards.size',
    'text.bold': 'app.whiteboards.text_bold', 'text.italic': 'app.whiteboards.text_italic', 'text.list': 'app.whiteboards.text_list', 'shape.outline': 'app.whiteboards.shape',
    'connector.route': 'app.whiteboards.route', 'line.style': 'app.whiteboards.line', 'connector.head.start': 'app.whiteboards.connector_head_start',
    'connector.head.end': 'app.whiteboards.connector_head_end', 'connector.label': 'app.whiteboards.connector_label_edit', 'task.make': 'app.whiteboards.make_entry', 'file.open': 'app.whiteboards.file_open_button',
    'link.open': 'app.whiteboards.link_open_button', 'link.address': 'app.whiteboards.link_address', 'card.open': 'app.whiteboards.card_open_entry', 'arrange.align': 'app.whiteboards.align',
    'arrange.distribute': 'app.whiteboards.distribute',
    'table.head': 'app.whiteboards.table_head', 'table.row.add': 'app.whiteboards.table_row_add', 'table.col.add': 'app.whiteboards.table_col_add',
    group: 'app.whiteboards.group', comment: 'app.whiteboards.comment_here', lock: 'app.whiteboards.lock', 'several.count': 'app.whiteboards.several',
    'text.align': 'app.whiteboards.text_align', 'vote.give': 'app.whiteboards.vote_give', 'vote.take': 'app.whiteboards.vote_take',
  };
  /** A folded act's glyph under ⋯: the one its control draws in the bar. */
  function iconOf(id: string): MenuItem['icon'] {
    if (id === 'text.align') return ALIGN_GLYPHS[alignNow];
    if (id === 'arrange.align') return ALIGN_ICONS[ALIGNS[0] as keyof typeof ALIGN_ICONS];
    if (id === 'arrange.distribute') return DISTRIBUTE_ICONS.x;
    if (id === 'lock') return allLocked ? 'lock-open' : 'lock';
    return ICONS[id];
  }
  const ICONS: Record<string, MenuItem['icon']> = {
    colour: 'palette', 'shape.fill': 'palette', 'text.size': 'a-large-small', 'text.bold': 'bold', 'text.italic': 'italic', 'text.list': 'list',
    'shape.outline': 'shapes', 'line.style': 'pen-line', 'connector.route': 'spline', 'connector.head.start': 'arrow-left', 'connector.head.end': 'arrow-right',
    'connector.label': 'captions', 'task.make': 'square-check', 'file.open': 'external-link', 'link.open': 'external-link', 'card.open': 'external-link',
    'link.address': 'link', 'table.head': 'table', 'table.row.add': 'plus', 'table.col.add': 'plus', group: 'group', comment: 'message-circle',
    'vote.give': 'plus', 'vote.take': 'minus',
  };
  function chose(id: string) {
    if (!id.startsWith('bar:')) { runAct(store, id); return; }
    const act = id.slice(4);
    if (act === 'colour' || act === 'shape.fill') isColouring = true;
    else if (act === 'arrange.align') isAligning = true;
    else if (act === 'arrange.distribute') isDistributing = true;
    else if (act === 'task.make') store.isMakingTask = true;
    else if (act === 'text.size') isSizing = true;
    else if (act === 'shape.outline') isOutlining = true;
    else if (act === 'line.style') isLining = true;
    else if (act === 'connector.label' && chosen) store.edit(chosen.id);
    else if (act === 'text.align') store.alignWords(store.selected, TEXT_ALIGNS[(TEXT_ALIGNS.indexOf(alignNow) + 1) % TEXT_ALIGNS.length] ?? 'LEFT');
    else if (act === 'text.bold' || act === 'text.italic' || act === 'text.list') store.markWords(store.selected, act.slice(5) as 'bold' | 'italic' | 'list');
    else run(act);
  }
  /** The arrows walk the panel's eight controls, Home and End go to either end, as a toolbar's do. */
  function arrangeKey(event: KeyboardEvent) {
    const step = { ArrowRight: 1, ArrowDown: 1, ArrowLeft: -1, ArrowUp: -1 }[event.key];
    if (step === undefined && event.key !== 'Home' && event.key !== 'End') return;
    const all = [...(event.currentTarget as HTMLElement).querySelectorAll<HTMLElement>('button')];
    const at = all.indexOf(document.activeElement as HTMLElement);
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? all.length - 1 : (at + (step ?? 0) + all.length) % all.length;
    event.preventDefault();
    all[next]?.focus();
  }

  function run(act: string) {
    if (act === 'comment') void store.commentHere();
    else if (act === 'lock') store.lockAll(chosenAll);
    else if (act === 'task.make') store.isMakingTask = true;
    else if (act === 'file.open' && chosen) void store.openFile(chosen.media_id);
    else if (act === 'link.open' && chosen?.url) store.openAddress(chosen.url);
    else if (act === 'link.address') runAct(store, 'address');
    else if (act === 'card.open' && chosen) store.openCard(chosen);
    else if (act === 'group') runAct(store, chosenAll.some((e) => !!e.group) ? 'ungroup' : 'group');
    else if (act === 'table.head' && chosen) store.toggleHead(chosen.id);
    else if (act === 'table.row.add' && chosen) store.addTableLine(chosen.id, 'row');
    else if (act === 'table.col.add' && chosen) store.addTableLine(chosen.id, 'col');
  }
</script>

{#snippet arranging()}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="arrange" data-board-arrange onkeydown={arrangeKey}>
    <p class="arrange-head" id="board-align-head">{t('app.whiteboards.align')}</p>
    <div class="arrange-row" role="group" aria-labelledby="board-align-head">
      {#each ALIGNS as how (how)}<IconButton size="sm" icon={ALIGN_ICONS[how]} label={t(`app.whiteboards.align_${how}`)} onclick={() => { isAligning = false; store.align(how); }} />{/each}
    </div>
    {#if laidOut.length > 2}
      <p class="arrange-head" id="board-distribute-head">{t('app.whiteboards.distribute')}</p>
      <div class="arrange-row" role="group" aria-labelledby="board-distribute-head">
        {#each AXES as axis (axis)}<IconButton size="sm" icon={DISTRIBUTE_ICONS[axis]} label={t(`app.whiteboards.distribute_${axis}`)} onclick={() => { isDistributing = false; isAligning = false; store.distributeAll(axis); }} />{/each}
      </div>
    {/if}
  </div>
{/snippet}

{#snippet caret()}<span class="caret"><Icon name="chevron-down" size="sm" /></span>{/snippet}

{#snippet item(id: string, isFoot = false)}
  <span data-toolbar-item={id} data-bar={id}>
    {#if id === 'vote.give' && chosen}
      <Button size="sm" tone="subtle" icon="plus" aria-keyshortcuts={keys('vote.give')?.aria} disabledReason={sessionState.votesLeft > 0 ? undefined : t('app.whiteboards.no_votes_left')} onclick={() => sessionState.vote(chosen.id)}>{t('app.whiteboards.vote_give')}</Button>
    {:else if id === 'vote.take' && chosen}
      <Button size="sm" tone="subtle" icon="minus" aria-keyshortcuts={keys('vote.take')?.aria} onclick={() => sessionState.unvote(chosen.id)}>{t('app.whiteboards.vote_take')}</Button>
    {:else if id === 'several.count'}
      <span class="bar-words">{t('app.whiteboards.several_count', { count: String(store.selected.length) })}</span>{#if !isFoot}<span class="seam" aria-hidden="true"></span>{/if}
    {:else if id === 'colour' || id === 'shape.fill'}
      {#if waits}
        <Tooltip text={waits}>
          <button type="button" class="swatch" class:square={id === 'shape.fill' || kind === 'FRAME'} class:thumb={isFoot} data-token={colourNow} data-look={strokeLook} aria-disabled="true" aria-label={`${t('app.whiteboards.colour')}: ${t(`app.colour.${colourNow}`)}`}><i></i></button>
        </Tooltip>
      {:else}
      <Popover label={t('app.whiteboards.colour')} bind:isOpen={isColouring} placement={{ side: 'block-start', align: 'start' }}>
        {#snippet trigger(props)}
          <button type="button" class="swatch" class:square={id === 'shape.fill' || kind === 'FRAME'} class:thumb={isFoot} data-token={colourNow} data-look={strokeLook} aria-label={`${t('app.whiteboards.colour')}: ${t(`app.colour.${colourNow}`)}`} {...props}><i></i></button>
        {/snippet}
        <div class="colours" data-board-colours>
          <p class="colours-head" aria-hidden="true">{t('app.whiteboards.colour')} <span>{t(`app.colour.${colourNow}`)}</span></p>
          {#if id === 'shape.fill'}
            <!-- A shape's fill: a label colour, paper or none (the concept's §5.1). -->
            <SwatchGroup label={t('app.whiteboards.fill')} value={chosen?.fill === 'NONE' ? 'none' : chosen?.color_token ?? 'paper'}
              options={[{ value: 'paper', label: t('app.colour.paper'), token: 'paper' }, { value: 'none', label: t('app.whiteboards.fill_none'), token: 'none' }, ...SWATCH_COLOURS.map((each) => ({ value: each, label: t(`app.colour.${each}`), token: each }))]}
              onchange={(next) => store.restyle(next === 'none' ? { fill: 'NONE' } : { fill: null, color_token: next === 'paper' ? null : next })} />
          {:else if strokeLook}
            <!-- A stroke's colour: ink or a label colour, as a pen's options offer them. -->
            <SwatchGroup label={t('app.whiteboards.colour')} look={strokeLook} value={colourNow}
              options={[{ value: 'ink', label: t('app.colour.ink'), token: 'ink' }, ...SWATCH_COLOURS.map((each) => ({ value: each, label: t(`app.colour.${each}`), token: each }))]}
              onchange={(next) => (next === 'ink' ? store.restyle({ color_token: null }) : store.colourAll(chosenAll, next as (typeof SWATCH_COLOURS)[number]))} />
          {:else}
            <SwatchGroup label={t('app.whiteboards.colour')} value={chosen?.color_token ?? undefined}
              options={SWATCH_COLOURS.map((each) => ({ value: each, label: t(`app.colour.${each}`), token: each }))}
              onchange={(next) => store.colourAll(chosenAll, next as (typeof SWATCH_COLOURS)[number])} />
          {/if}
        </div>
      </Popover>
      {/if}
    {:else if id === 'text.size'}
      <TextSize size={sizeNow} {isFoot} disabledReason={waits} bind:isOpen={isSizing} onpick={(next) => store.sizeWords(store.selected, next)} />
    {:else if id === 'text.bold' || id === 'text.italic' || id === 'text.list'}
      {@const mark = id.slice(5) as 'bold' | 'italic' | 'list'}
      <IconButton size="sm" disabledReason={waits} icon={mark === 'bold' ? 'bold' : mark === 'italic' ? 'italic' : 'list'} tone="subtle" aria-pressed={markedNow[mark]} label={t(LABELS[id] ?? '')} onclick={() => store.markWords(store.selected, mark)} />
    {:else if id === 'text.align'}
      <Menu label={t('app.whiteboards.text_align')} items={TEXT_ALIGNS.map((each) => ({ id: each, label: t(`app.whiteboards.text_align_${each.toLowerCase()}`), icon: ALIGN_GLYPHS[each], kind: 'radio' as const, checked: each === alignNow }))} onselect={(next: string) => store.alignWords(store.selected, next as TextAlign)} placement={{ side: 'block-start', align: 'center' }}>
        {#snippet trigger(props)}<IconButton size="sm" disabledReason={waits} icon={ALIGN_GLYPHS[alignNow]} label={`${t('app.whiteboards.text_align')}: ${t(`app.whiteboards.text_align_${alignNow.toLowerCase()}`)}`} {...props} />{/snippet}
      </Menu>
    {:else if id === 'shape.outline' && chosen}
      <Popover label={t('app.whiteboards.shape')} bind:isOpen={isOutlining} placement={{ side: 'block-start', align: 'start' }}>
        {#snippet trigger(props)}{#if isFoot}<IconButton size="sm" disabledReason={waits} icon="shapes" label={t('app.whiteboards.shape')} {...props} />{:else}<Button size="sm" disabledReason={waits} tone="subtle" icon="shapes" aria-label={`${t('app.whiteboards.shape')}: ${t(`app.whiteboards.outline_${outlineName(chosen.shape ?? 'RECTANGLE', 'basic')}`)}`} {...props}>{@render caret()}</Button>{/if}{/snippet}
        <OutlinePicker heading={t('app.whiteboards.shape')} value={chosen.shape ?? 'RECTANGLE'} onpick={(next) => { isOutlining = false; store.restyle({ shape: next }); }} />
      </Popover>
    {:else if id === 'line.style' && chosen}
      {@const { width, style } = lineLook(chosen)}
      <!-- A marker has no line style: its width alone (specification-client.md §11.3). -->
      {@const isMarker = chosen.kind === 'STROKE' && chosen.pen === 'HIGHLIGHTER'}
      <Popover label={t('app.whiteboards.line')} bind:isOpen={isLining} placement={{ side: 'block-start', align: 'start' }}>
        {#snippet trigger(props)}<IconButton size="sm" disabledReason={waits} icon="pen-line" label={`${t('app.whiteboards.line')}: ${t(`app.whiteboards.line_width_${width.toLowerCase()}`)}${isMarker ? '' : `, ${t(`app.whiteboards.line_style_${style.toLowerCase()}`)}`}`} {...props} />{/snippet}
        <div class="line-pop" data-board-line>
          <p class="colours-head">{t('app.whiteboards.line')} <span>{chosen.kind === 'SHAPE' ? t('app.whiteboards.line_of_shape') : isMarker ? t('app.whiteboards.tool_highlighter') : t(`app.whiteboards.kind_${chosen.kind.toLowerCase()}`)}</span></p>
          {#if chosen.kind === 'SHAPE' || chosen.kind === 'CONNECTOR'}
            {@const field = chosen.kind === 'SHAPE' ? 'stroke_token' : 'color_token'}
            <SwatchGroup label={t('app.whiteboards.line_colour')} value={chosen[field] ?? 'ink'}
              options={[{ value: 'ink', label: t('app.colour.ink'), token: 'ink' }, ...SWATCH_COLOURS.map((each) => ({ value: each, label: t(`app.colour.${each}`), token: each }))]}
              onchange={(next) => store.restyle({ [field]: next === 'ink' ? null : next })} />
          {/if}
          <LineChoice {width} onwidth={(next) => store.restyle({ stroke_width: next })}
            style={isMarker ? undefined : style} onstyle={(next) => store.restyle({ stroke_style: next })} />
        </div>
      </Popover>
    {:else if (id === 'connector.head.start' || id === 'connector.head.end') && chosen}
      {@const end = id === 'connector.head.start' ? 'start' : 'end'}
      {@const now = (end === 'start' ? chosen.start ?? 'NONE' : chosen.end ?? 'ARROW')}
      {@const name = t(`app.whiteboards.connector_head_${end}`)}
      {@const drawn = headPicture(now)}
      <Popover label={name} bind:isOpen={heading[end]} placement={{ side: 'block-start', align: 'start' }}>
        {#snippet trigger(props)}
          <Button size="sm" disabledReason={waits} tone="subtle" aria-label={`${name}: ${t(`app.whiteboards.connector_head_${now.toLowerCase()}`)}`} {...props}>
            <!-- The head as the end draws it, pointing the way the end points (scene select). -->
            <svg class="head-glyph" class:start={end === 'start'} viewBox="-16 -8 18 16" aria-hidden="true">
              <path class="stem" d={`M -15 0 H ${drawn ? (drawn.isOpen ? -1 : -8) : 1}`} />
              {#if drawn}<path class="tip" class:open={drawn.isOpen} d={drawn.d} />{/if}
            </svg>{@render caret()}
          </Button>
        {/snippet}
        <HeadPicker heading={t(`app.whiteboards.connector_head_pick_${end}`)} value={now}
          onpick={(next) => { heading[end] = false; store.restyle({ [end]: next }); }}
          onswap={() => { heading[end] = false; store.swapEnds(chosen); }} />
      </Popover>
    {:else if id === 'connector.label' && chosen}
      {#if isFoot}
        <IconButton size="sm" disabledReason={waits} icon="captions" label={t('app.whiteboards.connector_label_edit')} onclick={() => store.edit(chosen.id)} />
      {:else}
        <Button size="sm" disabledReason={waits} tone="subtle" icon="captions" aria-label={t('app.whiteboards.connector_label_edit')} onclick={() => store.edit(chosen.id)}>{t('app.whiteboards.label')}</Button>
      {/if}
    {:else if id === 'connector.route' && chosen}
      <Menu label={t('app.whiteboards.route')} items={ROUTES.map((each) => ({ id: each, label: t(`app.whiteboards.route_${each.toLowerCase()}`), kind: 'radio' as const, checked: each === (chosen.route ?? 'STRAIGHT') }))} onselect={(next: string) => store.restyle({ route: next as Element['route'] })} placement={{ side: 'block-start', align: 'start' }}>
        {#snippet trigger(props)}{#if isFoot}<IconButton size="sm" disabledReason={waits} icon="spline" label={`${t('app.whiteboards.route')}: ${t(`app.whiteboards.route_${(chosen.route ?? 'STRAIGHT').toLowerCase()}`)}`} {...props} />{:else}<Button size="sm" disabledReason={waits} tone="subtle" icon="spline" {...props}>{t(`app.whiteboards.route_${(chosen.route ?? 'STRAIGHT').toLowerCase()}`)}{@render caret()}</Button>{/if}{/snippet}
      </Menu>
    {:else if id === 'task.make' && isFoot}
      <IconButton size="sm" disabledReason={waits} icon="square-check" label={taskWordsNow} onclick={() => (store.isMakingTask = true)} />
    {:else if id === 'task.make'}
      <Button size="sm" disabledReason={waits} tone="subtle" icon="square-check" onclick={() => (store.isMakingTask = true)}>{taskWordsNow}</Button>
    {:else if (id === 'file.open' || id === 'card.open') && isFoot}
      <IconButton size="sm" icon="external-link" label={(id === 'file.open' ? t('app.whiteboards.file_open_button') : cardOpenLabel)} onclick={() => run(id)} />
    {:else if id === 'file.open' || id === 'card.open'}
      <!-- The scene's word alone; the name keeps the object it opens, beginning with that word. -->
      <Button size="sm" tone="subtle" icon="external-link" aria-label={(id === 'file.open' ? t('app.whiteboards.file_open_button') : cardOpenLabel)} onclick={() => run(id)}>{t('app.whiteboards.open')}</Button>
    {:else if id === 'link.open' && isFoot}
      <IconButton size="sm" icon="external-link" label={t('app.whiteboards.link_open', { host: linkHost(chosen?.url ?? '') })} onclick={() => run(id)} />
    {:else if id === 'link.open'}
      <Button size="sm" tone="subtle" icon="external-link" aria-label={t('app.whiteboards.link_open', { host: linkHost(chosen?.url ?? '') })} onclick={() => run(id)}>{t('app.whiteboards.link_open_button')}</Button>
    {:else if id === 'link.address' && isFoot}
      <IconButton size="sm" disabledReason={waits} icon="link" label={t('app.whiteboards.link_address')} onclick={() => run(id)} />
    {:else if id === 'link.address'}
      <Button size="sm" disabledReason={waits} tone="subtle" icon="link" onclick={() => run(id)}>{t('app.whiteboards.link_address')}</Button>
    {:else if id === 'arrange.align' || id === 'arrange.distribute'}
      {@const isAlign = id === 'arrange.align'}
      {@const icon = isAlign ? ALIGN_ICONS[ALIGNS[0] as keyof typeof ALIGN_ICONS] : DISTRIBUTE_ICONS.x}
      {@const name = t(isAlign ? 'app.whiteboards.align' : 'app.whiteboards.distribute')}
      {#if isAlign}
        <Popover label={name} bind:isOpen={isAligning} placement={{ side: 'block-end', align: 'start' }}>
          {#snippet trigger(props)}{#if isFoot}<IconButton size="sm" disabledReason={waits} {icon} label={name} {...props} />{:else}<Button size="sm" disabledReason={waits} tone="subtle" {icon} aria-label={name} {...props}>{@render caret()}</Button>{/if}{/snippet}
          {@render arranging()}
        </Popover>
      {:else}
        <Popover label={name} bind:isOpen={isDistributing} placement={{ side: 'block-end', align: 'start' }}>
          {#snippet trigger(props)}{#if isFoot}<IconButton size="sm" disabledReason={waits} {icon} label={name} {...props} />{:else}<Button size="sm" disabledReason={waits} tone="subtle" {icon} aria-label={name} {...props}>{@render caret()}</Button>{/if}{/snippet}
          {@render arranging()}
        </Popover>
      {/if}
    {:else if id === 'table.head' && chosen}
      <Button size="sm" disabledReason={waits} tone="subtle" icon="table" aria-pressed={chosen.head !== false} onclick={() => run(id)}>{t('app.whiteboards.table_head')}</Button>
    {:else if (id === 'table.row.add' || id === 'table.col.add') && chosen}
      {@const full = tableFull(chosen, id === 'table.row.add' ? 'row' : 'col')}
      {#if full}
        <!-- At the limit: disabled with its reason as its bubble (§7.4). -->
        <Button size="sm" tone="subtle" icon="plus" disabledReason={waits ?? full}>{t(LABELS[id] ?? '')}</Button>
      {:else}
        <Tooltip text={t(id === 'table.row.add' ? 'app.whiteboards.table_row_add_hint' : 'app.whiteboards.table_col_add_hint')}>
          <Button size="sm" disabledReason={waits} tone="subtle" icon="plus" onclick={() => run(id)}>{t(LABELS[id] ?? '')}</Button>
        </Tooltip>
      {/if}
    {:else if id === 'group'}
      <IconButton size="sm" disabledReason={waits} icon="group" label={t(chosenAll.some((e) => !!e.group) ? 'app.whiteboards.ungroup' : 'app.whiteboards.group')} onclick={() => run(id)} />
    {:else if id === 'comment'}
      <IconButton size="sm" icon="message-circle" label={t('app.whiteboards.comment_here')} onclick={() => run(id)} />
    {:else if id === 'lock' && allLocked && !isFoot}
      <!-- The locked bar says what its lock does now in a word: Unlock, pressed (W-10, scene select). -->
      <Button size="sm" disabledReason={waits} tone="subtle" icon="lock-open" aria-pressed="true" aria-keyshortcuts={keys('lock')?.aria} onclick={() => run(id)}>{t('app.whiteboards.unlock')}</Button>
    {:else if id === 'lock'}
      <IconButton size="sm" disabledReason={waits} icon={allLocked ? 'lock-open' : 'lock'} tone="subtle" aria-pressed={allLocked} aria-keyshortcuts={keys('lock')?.aria} label={t(allLocked ? 'app.whiteboards.unlock' : 'app.whiteboards.lock')} onclick={() => run(id)} />
    {/if}
  </span>
{/snippet}

{#snippet row_(folded: readonly string[])}
  <Menu label={t('app.whiteboards.more')} items={moreOf(folded)} bind:isOpen={isMoreOpen} onselect={chose} placement={{ side: 'block-start', align: 'end' }}>
    {#snippet trigger(props)}<IconButton size="sm" icon="ellipsis" label={t('app.whiteboards.more')} data-bar="more" {...props} />{/snippet}
  </Menu>
{/snippet}

{#if showsBar && kind}
  {#if viewport.isCompact}
    <!-- On a phone the bar stands at the foot above the dock, its targets a thumb's and its acts
         glyphs alone, named; what does not fit the width folds under ⋯ (§11.2, scene select). -->
    <div class="foot" bind:this={foot} data-board-room>
      <FloatingToolbar {label} room={foot} box={footBox} isHidden={isGesturing} data-board-bar>
        {#each items.filter((id) => id !== '|' && !FOLDED_ON_PHONE.has(id)) as id (id)}{@render item(id, true)}{/each}
        {#snippet overflow(folded)}{@render row_([...items.filter((id) => FOLDED_ON_PHONE.has(id)), ...folded])}{/snippet}
      </FloatingToolbar>
    </div>
  {:else}
    <div class="room" bind:this={room} data-board-room data-beside-pane={store.pane === undefined ? undefined : ''}>
      <FloatingToolbar {label} {room} {box} isHidden={isGesturing} data-board-bar>
        {#each items as id, i (`${id}${i}`)}{#if id === '|'}<span class="seam" aria-hidden="true" data-toolbar-item={`seam${i}`}></span>{:else}{@render item(id)}{/if}{/each}
        {#snippet overflow(folded)}{@render row_(folded.filter((id) => !id.startsWith('seam')))}{/snippet}
      </FloatingToolbar>
    </div>
  {/if}
{/if}
<TaskDialog {store} {collections} notes={notesToTurn} bind:isOpen={store.isMakingTask} />

<style>
  /* The room between the top islands' band and the dock's band (§11.2): the bar never leaves it,
     and its own margin is the air it keeps from them. */
  .room {
    position: absolute;
    inset-inline: var(--sp-100);
    inset-block: calc(var(--sp-200) + var(--density-control-md-min));
    /* Below the session bar and *You follow …* where they stand under the islands (`--room-start`, the board's). */
    inset-block-start: max(calc(var(--sp-200) + var(--density-control-md-min)), var(--room-start, calc(var(--sp-200) + var(--density-control-md-min))));
    pointer-events: none;
  }
  /* An open pane ends the room at its start, as `store.room()` ends it (2.4.11): the bar is never cut under it. */
  .room[data-beside-pane] { inset-inline-end: calc(var(--sp-200) + min(var(--layout-pane-width), 100% - 2 * var(--sp-200)) + var(--sp-100)); }
  .room :global([data-floating-toolbar]) { pointer-events: auto; z-index: var(--z-raised); }
  /* A control whose menu is open takes the pressed look, the accent's tint and edge (scene select):
     the design system draws only a pressed toggle so, and a menu's trigger is no toggle. */
  :is(.room, .foot) :global([data-floating-toolbar] :is(.button, .icon-button)[aria-expanded='true']) {
    border-color: var(--accent-primary);
    background: var(--accent-primary-subtle);
    color: var(--text-brand);
  }
  /* The scene's air between the bar and the box: clear of the top grip and the lock mark. */
  .room :global(.floating-bar[data-floating-toolbar][data-contained]) { margin-block: var(--sp-250); }
  [data-toolbar-item] { display: inline-flex; align-items: center; }
  .seam { align-self: stretch; inline-size: var(--bw-hairline); margin-inline: var(--sp-050); background: var(--border-subtle); }
  /* The count says what the bar acts on, not an act: the secondary tone, a seam after it (scene select). */
  .bar-words { padding-inline: var(--sp-100) var(--sp-050); color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-semibold); white-space: nowrap; }
  .caret { display: inline-flex; margin-inline-start: var(--sp-025); }
  .caret :global(svg) { inline-size: var(--fs-075); block-size: var(--fs-075); }
  .colours { display: grid; gap: var(--sp-100); }
  /* The panel as wide as scene arrange's, its popover's padding and border inside that width. */
  .arrange { display: grid; gap: var(--sp-150); inline-size: calc(var(--layout-arrange-width) - 2 * var(--sp-200) - 2 * var(--bw-hairline)); }
  /* Below the bar, over the choice, as scene arrange draws it; the headings as the colour popover's. */
  .arrange-head { margin: 0; font-size: var(--fs-090); font-weight: var(--fw-semibold); }
  .arrange-row { display: flex; gap: var(--sp-025); }
  /* The focused control as scene arrange draws it: pressed in the accent, its ring a step outside. */
  .arrange :global(.icon-button:focus-visible) { background: var(--accent-primary-subtle); color: var(--text-brand); outline-offset: var(--sp-025); }
  .colours-head { margin: 0; font-size: var(--fs-090); font-weight: var(--fw-semibold); }
  .colours-head span { color: var(--text-secondary); font-weight: var(--fw-regular); }
  .line-pop { display: flex; flex-direction: column; gap: var(--sp-150); }
  .head-glyph { inline-size: var(--fs-200); overflow: visible; }
  .head-glyph.start { transform: scaleX(-1); }
  .head-glyph .stem { fill: none; stroke: currentColor; stroke-width: var(--layout-line-medium); }
  .head-glyph .tip { fill: currentColor; }
  .head-glyph .tip.open { fill: none; stroke: currentColor; stroke-width: var(--layout-line-medium); stroke-linecap: round; stroke-linejoin: round; }
  .swatch { all: unset; display: inline-grid; place-items: center; inline-size: var(--density-control-sm-min); block-size: var(--density-control-sm-min); border-radius: var(--r-md); cursor: pointer; }
  .swatch i { inline-size: var(--fs-300); block-size: var(--fs-300); border-radius: var(--r-full); background: var(--swatch); box-shadow: inset 0 0 0 var(--bw-hairline) var(--border-default); }
  .swatch.square i { border-radius: var(--r-xs); }
  /* A stroke's swatch is its line's deep tone, a marker's at the marker's see-through. */
  .swatch[data-look][data-token='slate'] { --swatch: var(--label-slate-fg); }
  .swatch[data-look][data-token='blue'] { --swatch: var(--label-blue-fg); }
  .swatch[data-look][data-token='teal'] { --swatch: var(--label-teal-fg); }
  .swatch[data-look][data-token='green'] { --swatch: var(--label-green-fg); }
  .swatch[data-look][data-token='lime'] { --swatch: var(--label-lime-fg); }
  .swatch[data-look][data-token='amber'] { --swatch: var(--label-amber-fg); }
  .swatch[data-look][data-token='orange'] { --swatch: var(--label-orange-fg); }
  .swatch[data-look][data-token='red'] { --swatch: var(--label-red-fg); }
  .swatch[data-look][data-token='magenta'] { --swatch: var(--label-magenta-fg); }
  .swatch[data-look][data-token='violet'] { --swatch: var(--label-violet-fg); }
  .swatch[data-look='marker'] i { opacity: var(--opacity-marker); }
  .swatch[aria-disabled='true'] { background: var(--bg-surface-sunken); cursor: not-allowed; }
  .swatch:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .swatch[data-token='slate'] { --swatch: var(--label-slate-bg); }
  .swatch[data-token='ink'] { --swatch: var(--text-primary); }
  .swatch[data-token='blue'] { --swatch: var(--label-blue-bg); }
  .swatch[data-token='teal'] { --swatch: var(--label-teal-bg); }
  .swatch[data-token='green'] { --swatch: var(--label-green-bg); }
  .swatch[data-token='lime'] { --swatch: var(--label-lime-bg); }
  .swatch[data-token='amber'] { --swatch: var(--label-amber-bg); }
  .swatch[data-token='orange'] { --swatch: var(--label-orange-bg); }
  .swatch[data-token='red'] { --swatch: var(--label-red-bg); }
  .swatch[data-token='magenta'] { --swatch: var(--label-magenta-bg); }
  .swatch[data-token='violet'] { --swatch: var(--label-violet-bg); }
  /* The phone's foot above the dock: as tall as the bar and its air, as wide as the board; the bar
     in it as wide as its thumb targets, set side by side (scene select). */
  .foot {
    position: absolute;
    inset-inline: 0;
    inset-block-end: calc(var(--sp-100) + var(--layout-target) + var(--sp-200) + var(--sp-050));
    block-size: calc(var(--layout-target) + 2 * var(--sp-100) + 2 * var(--sp-050));
    pointer-events: none;
  }
  .foot :global([data-floating-toolbar]) { pointer-events: auto; z-index: var(--z-raised); }
  .foot :global([data-floating-toolbar] [role='toolbar']) { gap: 0; }
  .swatch.thumb { inline-size: var(--layout-target); block-size: var(--layout-target); }
</style>
