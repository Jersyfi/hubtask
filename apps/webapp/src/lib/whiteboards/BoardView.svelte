<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A whiteboard, or one frame of it, drawn live where a page embeds it (`![](hubtask:whiteboard/<id>#<frame>)`,
  // research §4.5): connected to the board's live document read-only, so what people draw shows
  // as they draw it. A reader who may not read the board sees why, never the board. Drawing happens
  // on the board itself, which the view opens.

  import { untrack } from 'svelte';
  import { tokens } from '@hubtask/design-system';
  import { Button } from '@hubtask/design-system/components';
  import { LiveDocument, type LiveSocket } from '@hubtask/editor';
  import type { ReferenceTarget, WhiteboardRead } from '@hubtask/sync-engine';
  import {
    Board, Doc, SIZED_KINDS, tableText, bounds, drawingOrder, isKnownKind, lineLook, linkHost, outlinePath, plainOf, strokePath, strokeWidthOf, turnTransform, withinFrame, wordsBox, wordsTop,
    type Chip, type Element,
  } from '@hubtask/whiteboard';

  import { accounts } from '../data/accounts.svelte.ts';
  import { engine } from '../data/engine.ts';
  import { resolveRequest } from '../data/links.svelte.ts';
  import { resource } from '../data/resource.svelte.ts';
  import { BOARD_COLOURS, boardInWords, boardPath, cardEntries, chipLabel, whiteboards } from '../data/whiteboards.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { renderProblem } from '../problem.ts';
  import { Layouts, measurer } from './stage/measure.ts';
  import Connector from './stage/render/Connector.svelte';
  import type { RenderContext } from './stage/render/context.ts';
  import Heads from './stage/render/Heads.svelte';
  import Shape from './stage/render/Shape.svelte';
  import Table from './stage/render/Table.svelte';
  import Unknown from './stage/render/Unknown.svelte';
  import Words from './stage/render/Words.svelte';

  interface Props {
    boardId: string;
    /** One frame of the board, by its identifier; the whole board without. */
    frame?: string | null;
    onopen: (path: string) => void;
    /** Drawn under a page's live block head (S-4), which names the board and opens it. */
    isUnderHead?: boolean;
  }

  const { boardId, frame, onopen, isUnderHead = false }: Props = $props();

  const read = untrack(() => resource<WhiteboardRead>(boardPath(boardId)));
  const board = $derived(read.state.status === 'ready' ? read.state.data : undefined);
  const refusal = $derived(read.state.status === 'failed' ? renderProblem(read.state.error, messages).message : undefined);

  /** The embed chooses nothing. */
  const NONE_CHOSEN = { chosen: new Set<string>() };

  const doc = new Doc();
  const model = new Board(doc);
  let live = $state<Element[] | undefined>(undefined);
  let cards = $state<Map<string, ReferenceTarget>>(new Map());

  $effect(() => {
    const id = board?.id;
    if (!id) return;
    return untrack(() => {
      const stop = model.observe(() => (live = model.size > 0 ? model.elements() : undefined));
      const connection = new LiveDocument(doc, {
        open: () => whiteboards.liveSocket(id) as unknown as LiveSocket,
        writable: false,
        onSynced: () => (live = model.size > 0 ? model.elements() : undefined),
      });
      return () => {
        stop();
        connection.destroy();
      };
    });
  });
  $effect(() => () => doc.destroy());

  // The saved scene drawn as the board draws it: frames first (§3.3, §8.6).
  const all = $derived(live ?? drawingOrder((board?.elements ?? []) as Element[]));
  const frameElement = $derived(frame ? all.find((e) => e.id === frame && e.kind === 'FRAME') : undefined);
  const elements = $derived(frameElement ? withinFrame(all, frameElement) : all);
  const byId = $derived(new Map(elements.map((e) => [e.id, e])));
  const area = $derived(bounds(elements));
  const viewBox = $derived(area ? `${area.left - 24} ${area.top - 40} ${area.right - area.left + 48} ${area.bottom - area.top + 64}` : '0 0 400 200');

  const entryIds = $derived(cardEntries(elements).join(','));
  $effect(() => {
    const ids = entryIds;
    if (!ids) return;
    untrack(async () => {
      const state = await engine.refresh<{ data: ReferenceTarget[] }>(resolveRequest(ids.split(',').map((id) => ({ kind: 'ENTRY' as const, id }))));
      if (state.status === 'ready') cards = new Map(state.data.data.map((target) => [target.id.toLowerCase(), target]));
    });
  });

  // The board's layout service (§4.2): kept per object, named chips, laid out again when the fonts arrive.
  const layouts = new Layouts();
  let fontEpoch = $state(measurer.epoch);
  $effect(() => {
    const again = () => { fontEpoch = measurer.epoch; };
    document.fonts.addEventListener('loadingdone', again);
    void document.fonts.ready.then(again);
    return () => document.fonts.removeEventListener('loadingdone', again);
  });
  /** Rises when the cards' names arrive, so a chip is laid out with its name. */
  const namesEpoch = $derived(cards.size);
  const chipName = (ref: Chip) => chipLabel(ref, (id) => cards.get(id), (id) => accounts.nameOf(id), t('app.whiteboards.card_unavailable'));
  const laidOut = (e: Element) => { void fontEpoch; return layouts.layout(e, 'words', chipName, namesEpoch); };
  $effect(() => {
    const present = byId;
    untrack(() => layouts.prune((id) => present.has(id)));
  });

  /**
   * What the board's own renderers read here: a connector and a shape are drawn by them, so the
   * embed draws their routes, heads, lines, labels and outlines as the board does (§8.6). Nothing
   * is chosen, edited or opened; every word is drawn.
   */
  // Two embeds of one board may stand on one page; each names its own markers.
  const instance = $props.id();
  const markerScope = `-${instance}`;
  const ctx: RenderContext = {
    get byId() { return byId; },
    markerScope,
    chosen: NONE_CHOSEN.chosen,
    editing: undefined,
    isWritable: false,
    fillOf: (e) => colour(e, 'bg') ?? tokens.bg.raised,
    inkOf: (e) => colour(e, 'fg') ?? tokens.text.primary,
    tokenInk: (token) => (token && (BOARD_COLOURS as readonly string[]).includes(token) ? tokens.label[token as (typeof BOARD_COLOURS)[number]].fg : undefined),
    makerName: () => '',
    makerOf: () => undefined,
    wordsOf: (e) => wordsOf(e),
    layout: (e) => laidOut(e),
    tableLayout: (e) => { void fontEpoch; return layouts.table(e, 'words'); },
    cells: () => undefined,
    editingCell: undefined,
    detail: () => 'words',
    card: (e) => (e.target ? cards.get(e.target.id.toLowerCase()) : undefined),
    personName: (account) => accounts.nameOf(account) ?? '',
    cover: () => undefined,
    record: () => undefined,
    fileName: () => undefined,
    firstPage: () => undefined,
    fileLine: () => '',
    openEntry: () => {},
    tick: () => {},
    openFile: () => {},
  };

  const colour = (e: Element, part: 'bg' | 'fg') =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token) ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]][part] : undefined;
  const path = $derived(frameElement ? `/whiteboards/${boardId}#${frameElement.id}` : `/whiteboards/${boardId}`);

  // The picture's words as text (SC 1.1.1, 1.3.1, 1.4.4): drawn at the board's scale they are
  // unreadably small on a large board and hidden from a screen reader inside role="img".
  const wordsOf = (e: Element) => {
    if (e.kind === 'CARD') {
      const target = e.target ? cards.get(e.target.id.toLowerCase()) : undefined;
      return (target?.available ? target.title : undefined) ?? t('app.whiteboards.card_unavailable');
    }
    if (e.kind === 'LINK') return linkHost(e.url ?? '');
    if (e.kind === 'TABLE') return tableText(e, chipName);
    return SIZED_KINDS.has(e.kind) ? plainOf(e.text ?? '', chipName) : e.text ?? '';
  };
  const said = $derived(boardInWords(elements, wordsOf));
  const wordsId = $derived(`board-words-${boardId}${frameElement ? `-${frameElement.id}` : ''}`);
</script>

<figure class="view">
  {#if refusal}
    <p class="quiet">{refusal}</p>
  {:else if !board}
    <p class="quiet">{t('app.whiteboards.loading')}</p>
  {:else}
    {#if !isUnderHead}<figcaption class="head">
      <span class="name">{frameElement?.text ? `${board.title} · ${frameElement.text}` : board.title}</span>
      <Button size="sm" tone="subtle" icon="external-link" onclick={() => onopen(path)}>{t('app.whiteboards.open_board')}</Button>
    </figcaption>{/if}
    {#if frame && !frameElement}
      <p class="quiet">{t('whiteboards.frame_not_found')}</p>
    {:else}
      <svg class="picture" {viewBox} role="img" aria-label={t('app.whiteboards.canvas_live', { title: board.title, count: String(elements.length) })} aria-describedby={said.length > 0 ? wordsId : undefined}>
        <defs><Heads {elements} {ctx} /></defs>
        {#each elements as e (e.id)}
          <!-- A turned object turned about its centre, as the board draws it (§5.1); a shape's renderer turns its own. -->
          <g transform={e.kind === 'SHAPE' ? undefined : turnTransform(e)}>
          {#if !isKnownKind(e.kind)}
            <Unknown element={e} ctx={NONE_CHOSEN} />
          {:else if e.kind === 'FRAME'}
            <path class={`frame width-${lineLook(e).width.toLowerCase()} style-${lineLook(e).style.toLowerCase()}`} d={outlinePath(e)} style:stroke={colour(e, 'fg')} />
            <text x={e.x} y={e.y - 8} class="frame-name">{e.text}</text>
          {:else if e.kind === 'CONNECTOR'}
            <Connector element={e} {ctx} />
          {:else if e.kind === 'SHAPE'}
            <Shape element={e} {ctx} />
          {:else if e.kind === 'TABLE'}
            <Table element={e} {ctx} />
          {:else if e.kind === 'STROKE'}
            <path class={`stroke style-${lineLook(e).style.toLowerCase()}`} class:highlighter={e.pen === 'HIGHLIGHTER'} d={strokePath(e)} style:stroke={colour(e, 'fg')} style:stroke-width={String(strokeWidthOf(e))} />
          {:else if e.kind === 'CARD' || e.kind === 'LINK'}
            {@const target = e.target ? cards.get(e.target.id.toLowerCase()) : undefined}
            <path class="card" d={outlinePath(e)} />
            <text x={e.x + 12} y={e.y + 26} class="words">
              {e.kind === 'LINK' ? linkHost(e.url ?? '') : target?.available ? target.title : t('app.whiteboards.card_unavailable')}
            </text>
          {:else}
            {#if e.kind !== 'TEXT'}<path class={`object ${e.kind.toLowerCase()}`} d={outlinePath(e)} style:fill={colour(e, 'bg')} />{/if}
            <!-- The board's own lines, from the measurer it draws with (§4.2). -->
            {#if e.text}
              {@const laid = laidOut(e)}
              <Words layout={laid} originX={wordsBox(e).left} originY={wordsTop(e, laid)} detail="words" isLive />
            {/if}
          {/if}
          </g>
        {/each}
      </svg>
      {#if said.length > 0}
        <details class="said" id={wordsId} data-board-words>
          <summary>{t('app.whiteboards.board_in_words')}</summary>
          {#each said as part (part.key)}
            {#if part.frame !== undefined}<p class="part">{part.frame || t('app.whiteboards.kind_frame')}</p>{:else if said.length > 1}<p class="part">{t('app.whiteboards.outside_frames')}</p>{/if}
            {#if part.words.length > 0}
              <ul class="said-list">{#each part.words as words, i (i)}<li>{words}</li>{/each}</ul>
            {/if}
          {/each}
        </details>
      {/if}
    {/if}
  {/if}
</figure>

<style>
  .view { margin: 0; display: grid; gap: var(--sp-050); padding: var(--sp-100); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-md); background: var(--bg-surface-sunken); }
  .head { display: flex; justify-content: space-between; align-items: center; gap: var(--sp-100); }
  .name { font-weight: var(--fw-semibold); }
  .quiet { margin: 0; color: var(--text-secondary); }
  .picture { inline-size: 100%; max-block-size: calc(var(--sp-1600) * 4); }
  /* A frame's edge and a stroke's line at their width and style, as the board draws them (BoardSvg). */
  .frame { fill: none; stroke: var(--border-strong); }
  .frame.width-thin { stroke-width: var(--layout-line-thin); }
  .frame.width-medium { stroke-width: var(--layout-line-medium); }
  .frame.width-thick { stroke-width: var(--layout-line-thick); }
  :is(.frame, .stroke).style-dashed { stroke-dasharray: calc(4 * var(--layout-line-medium)) calc(3 * var(--layout-line-medium)); }
  :is(.frame, .stroke).style-dotted { stroke-dasharray: 0 calc(3 * var(--layout-line-medium)); stroke-linecap: round; }
  .frame-name { fill: var(--text-secondary); font-size: var(--fs-100); font-weight: var(--fw-semibold); }
  .stroke { fill: none; stroke: var(--text-primary); stroke-linecap: round; stroke-linejoin: round; }
  .stroke.highlighter { stroke-opacity: 0.4; }
  .object { fill: var(--bg-raised); }
  .card { fill: var(--bg-raised); stroke: var(--border-default); }
  .words { fill: var(--text-primary); font-size: var(--fs-100); }
  .picture :global(.laid) { fill: var(--text-primary); font-family: var(--font-ui); font-weight: var(--fw-text); white-space: pre; }
  .picture :global(.laid .bold) { font-weight: var(--fw-semibold); }
  .picture :global(.laid .italic) { font-style: italic; }
  .picture :global(.laid .strike) { text-decoration: line-through; }
  .picture :global(.laid .link) { fill: var(--text-brand); text-decoration: underline; }
  .picture :global(.chip) { fill: var(--bg-surface-sunken); }
  .said { font-size: var(--fs-075); color: var(--text-secondary); }
  .said summary { cursor: pointer; }
  .part { margin: var(--sp-100) 0 0; font-size: var(--fs-075); font-weight: var(--fw-semibold); color: var(--text-primary); }
  .said-list { margin: var(--sp-025) 0 0; padding-inline-start: var(--sp-200); display: grid; gap: var(--sp-025); color: var(--text-primary); }
</style>
