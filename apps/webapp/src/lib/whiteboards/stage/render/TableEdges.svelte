<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A chosen table's edges (specification-client.md §7.4, scene table): a grip at the start of each
  // row and the top of each column opens its menu; a "+" past the last row and the last column adds
  // one there, and one at an edge between two the pointer is near puts one in there; a column's
  // right line is dragged to its width. Drawn at the screen's size; at the limit a "+" stands disabled
  // and says why in its bubble (`chrome/LockTips.svelte`). On a phone the ends draw no "+": rows and
  // columns come from the grips' menus there (scene table at 390).
  import { DrawnIcon, tokenLength } from '@hubtask/design-system/components';
  import { MAX_COLS, MAX_ROWS, type Element, type Point, type TableLayout } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';

  interface Props {
    table: Element;
    laid: TableLayout;
    zoom: number;
    /** The board point the pointer hovers, where it is. */
    hover: Point | undefined;
    /** The chosen cell, whose row and column keep their grips. */
    focus: { row: number; col: number } | undefined;
    /** Whether the "+" past the last row and the last column stand: not on a phone. */
    hasEnds: boolean;
    oninsert: (axis: 'row' | 'col', at: number) => void;
    onmenu: (axis: 'row' | 'col', index: number, client: Point) => void;
    onwidth: (col: number, phase: 'start' | 'move' | 'end', width: number) => void;
  }

  const { table: e, laid, zoom, hover, focus, hasEnds, oninsert, onmenu, onwidth }: Props = $props();
  /** How far from an inner edge the pointer stands for its "+": the drag handle's reach, in screen pixels. */
  const near = $derived(tokenLength('--sp-100') / zoom);
  /** Half a corner grip of the selection (`HandleSet`), in board units: the right line's drag stops short of it. */
  const cornerGrip = $derived(tokenLength('--sp-150') / zoom);
  /** How far outside the table an inner edge's "+" stands, in screen pixels. */
  const out = $derived(tokenLength('--sp-200') / zoom);
  /** How far outside the table a grip's middle stands: its pad a little clear of the edge, as scene table draws it. */
  const gripOut = $derived((tokenLength('--sp-200') + tokenLength('--sp-025')) / zoom);
  /** How far past the table the ends' "+" stand: their disc a space step clear of the edge, as scene table draws them. */
  const endOut = $derived(tokenLength('--sp-300') / zoom);
  const canRow = $derived(laid.heights.length < MAX_ROWS);
  const canCol = $derived(laid.widths.length < MAX_COLS);
  /** The inner edge the pointer is near: a row's (between two rows) or a column's. */
  const edge = $derived.by(() => {
    if (!hover) return undefined;
    const x = hover.x - e.x;
    const y = hover.y - e.y;
    if (x >= -out * 2 && x <= laid.width) {
      const row = laid.tops.findIndex((top, i) => i > 0 && i < laid.tops.length - 1 && Math.abs(y - top) < near);
      if (row > 0) return { axis: 'row' as const, at: row };
    }
    if (y >= -out * 2 && y <= laid.height) {
      const col = laid.lefts.findIndex((left, i) => i > 0 && i < laid.lefts.length - 1 && Math.abs(x - left) < near);
      if (col > 0) return { axis: 'col' as const, at: col };
    }
    return undefined;
  });

  // A row's and a column's grip stand where the pointer is and at the chosen cell, as scene table
  // draws one at the hovered row, not a column of grips down every row.
  const hoverRow = $derived(hover && hover.x >= e.x - out * 2 && hover.x <= e.x + laid.width ? laid.tops.findIndex((top, i) => i + 1 < laid.tops.length && hover.y - e.y >= top && hover.y - e.y < (laid.tops[i + 1] ?? 0)) : -1);
  const hoverCol = $derived(hover && hover.y >= e.y - out * 2 && hover.y <= e.y + laid.height ? laid.lefts.findIndex((left, i) => i + 1 < laid.lefts.length && hover.x - e.x >= left && hover.x - e.x < (laid.lefts[i + 1] ?? 0)) : -1);
  const gripRows = $derived([...new Set([hoverRow, focus?.row ?? -1].filter((i) => i >= 0 && i < laid.heights.length))]);
  const gripCols = $derived([...new Set([hoverCol, focus?.col ?? -1].filter((i) => i >= 0 && i < laid.widths.length))]);
  /** The words beside an end's "+", a space step past its disc. */
  const wordAt = $derived(tokenLength('--sp-200'));
  const at = (x: number, y: number) => `translate(${x} ${y}) scale(${1 / zoom})`;
  const press = (event: PointerEvent, act: () => void) => { event.stopPropagation(); event.preventDefault(); act(); };
  /** A "+" adds where the table has room; at the limit its press does nothing and its bubble says why. */
  const add = (event: PointerEvent, axis: 'row' | 'col', at: number) => press(event, () => { if (axis === 'row' ? canRow : canCol) oninsert(axis, at); });
  /**
   * A grip's menu opens at a mouse's press, a finger's or a pen's at its click: on a phone the menu is a sheet,
   * and the click that ends a tap would land on its backdrop and close it at once.
   */
  const isFinger = (event: Event) => ['touch', 'pen'].includes((event as PointerEvent).pointerType);
  const gripDown = (event: PointerEvent, act: () => void) => press(event, () => { if (!isFinger(event)) act(); });
  const gripClick = (event: MouseEvent, act: () => void) => { event.stopPropagation(); if (isFinger(event)) act(); };

  let dragging: { col: number; from: number; width: number; pointer: number } | undefined;
  function widthDown(event: PointerEvent, col: number) {
    event.stopPropagation();
    event.preventDefault();
    (event.currentTarget as Element & SVGElement).setPointerCapture(event.pointerId);
    dragging = { col, from: event.clientX, width: laid.widths[col] ?? 0, pointer: event.pointerId };
    onwidth(col, 'start', dragging.width);
  }
  function widthMove(event: PointerEvent) {
    if (!dragging || event.pointerId !== dragging.pointer) return;
    event.stopPropagation();
    onwidth(dragging.col, 'move', dragging.width + (event.clientX - dragging.from) / zoom);
  }
  function widthUp(event: PointerEvent) {
    if (!dragging || event.pointerId !== dragging.pointer) return;
    event.stopPropagation();
    onwidth(dragging.col, 'end', dragging.width + (event.clientX - dragging.from) / zoom);
    dragging = undefined;
  }
</script>

<g class="table-edges" data-board-table-edges>
  {#each laid.lefts.slice(1) as left, col (col)}
    <!-- The right side's line leaves the corners to the selection's grips, which scale the table. -->
    {@const corner = col === laid.widths.length - 1 ? cornerGrip : 0}
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <rect class="width-handle" x={e.x + left - near / 2} y={e.y + corner} width={near} height={Math.max(0, laid.height - 2 * corner)}
      onpointerdown={(event) => widthDown(event, col)} onpointermove={widthMove} onpointerup={widthUp} onpointercancel={widthUp} data-board-col-width={col} />
  {/each}
  {#each gripRows as row (row)}
    <!-- svelte-ignore a11y_click_events_have_key_events: the keyboard reaches the row's acts by the table's bar and menu (§7.4) -->
    <g class="grip" transform={at(e.x - gripOut, e.y + (laid.tops[row] ?? 0) + (laid.heights[row] ?? 0) / 2)} role="button" tabindex="-1" aria-label={t('app.whiteboards.table_row_menu', { n: String(row + 1) })}
      onpointerdown={(event) => gripDown(event, () => onmenu('row', row, { x: event.clientX, y: event.clientY }))}
      onclick={(event) => gripClick(event, () => onmenu('row', row, { x: event.clientX, y: event.clientY }))} data-board-row-grip={row}>
      <rect class="pad" /><DrawnIcon name="grip-vertical" class="glyph" />
    </g>
  {/each}
  {#each gripCols as col (col)}
    <!-- svelte-ignore a11y_click_events_have_key_events: the keyboard reaches the column's acts by the table's bar and menu (§7.4) -->
    <g class="grip" transform={`${at(e.x + (laid.lefts[col] ?? 0) + (laid.widths[col] ?? 0) / 2, e.y - gripOut)} rotate(90)`} role="button" tabindex="-1" aria-label={t('app.whiteboards.table_col_menu', { n: String(col + 1) })}
      onpointerdown={(event) => gripDown(event, () => onmenu('col', col, { x: event.clientX, y: event.clientY }))}
      onclick={(event) => gripClick(event, () => onmenu('col', col, { x: event.clientX, y: event.clientY }))} data-board-col-grip={col}>
      <rect class="pad" /><DrawnIcon name="grip-vertical" class="glyph" />
    </g>
  {/each}
  {#if hasEnds}
    <g class="plus" class:full={!canCol} transform={at(e.x + laid.width + endOut, e.y + laid.height / 2)} role="button" tabindex="-1" aria-label={t('app.whiteboards.table_col_add_hint')} aria-disabled={canCol ? undefined : 'true'}
      onpointerdown={(event) => add(event, 'col', laid.widths.length)} data-board-col-plus data-board-full={canCol ? undefined : 'col'}>
      <circle class="disc" /><DrawnIcon name="plus" class="glyph" /><text class="word" x={wordAt} aria-hidden="true">{t('app.whiteboards.table_col_add')}</text>
    </g>
    <g class="plus" class:full={!canRow} transform={at(e.x + laid.width / 2, e.y + laid.height + endOut)} role="button" tabindex="-1" aria-label={t('app.whiteboards.table_row_add_hint')} aria-disabled={canRow ? undefined : 'true'}
      onpointerdown={(event) => add(event, 'row', laid.heights.length)} data-board-row-plus data-board-full={canRow ? undefined : 'row'}>
      <circle class="disc" /><DrawnIcon name="plus" class="glyph" /><text class="word" x={wordAt} aria-hidden="true">{t('app.whiteboards.table_row_add')}</text>
    </g>
  {/if}
  {#if edge?.axis === 'row'}
    <g class="plus" class:full={!canRow} transform={at(e.x - out, e.y + (laid.tops[edge.at] ?? 0))} role="button" tabindex="-1" aria-label={t('app.whiteboards.table_row_insert_here')} aria-disabled={canRow ? undefined : 'true'}
      onpointerdown={(event) => add(event, 'row', edge.at)} data-board-row-insert={edge.at} data-board-full={canRow ? undefined : 'row'}>
      <circle class="disc" /><DrawnIcon name="plus" class="glyph" />
    </g>
  {:else if edge?.axis === 'col'}
    <g class="plus" class:full={!canCol} transform={at(e.x + (laid.lefts[edge.at] ?? 0), e.y - out)} role="button" tabindex="-1" aria-label={t('app.whiteboards.table_col_insert_here')} aria-disabled={canCol ? undefined : 'true'}
      onpointerdown={(event) => add(event, 'col', edge.at)} data-board-col-insert={edge.at} data-board-full={canCol ? undefined : 'col'}>
      <circle class="disc" /><DrawnIcon name="plus" class="glyph" />
    </g>
  {/if}
</g>

<style>
  /* Drawn in the screen's pixels: every length is a token. */
  .width-handle { fill: transparent; cursor: col-resize; }
  .width-handle:hover { fill: var(--accent-primary); fill-opacity: 0.4; }
  .grip, .plus { cursor: pointer; }
  /* A grip is the scene's small button in its hovered tone: a filled pad, the glyph in the primary text. */
  .grip .pad { x: calc(-1 * var(--sp-150)); y: calc(-1 * var(--sp-150)); width: var(--sp-300); height: var(--sp-300); rx: var(--r-md); fill: var(--bg-surface-hover); }
  .grip:hover .pad { fill: var(--bg-surface-sunken); }
  .grip :global(.glyph) { color: var(--text-primary); stroke-width: var(--bw-ring); }
  .plus .disc { r: var(--sp-150); fill: var(--accent-primary-subtle); stroke: var(--accent-primary); stroke-width: var(--bw-hairline); }
  .plus :global(.glyph) { color: var(--text-brand); stroke-width: var(--bw-ring); }
  .plus .word { fill: var(--text-secondary); font-family: var(--font-ui); font-size: var(--fs-090); dominant-baseline: central; }
  /* At the limit: disabled as the design system draws a control that cannot act now, its reason in its bubble. */
  .plus.full { cursor: not-allowed; }
  .plus.full .disc { fill: var(--bg-surface-sunken); stroke: var(--border-subtle); }
  .plus.full :global(.glyph) { color: var(--text-subtle); }
  .plus.full .word { fill: var(--text-subtle); }
</style>
