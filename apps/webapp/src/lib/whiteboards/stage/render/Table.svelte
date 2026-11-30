<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A table (specification-client.md §7.1): its grid on the surface, the head row on the sunken
  // surface or in its colour and bold, the cells' lines, each cell's words as laid out (§7.2); far
  // out, bars. The chosen cells are tinted and ringed in the accent; the cell whose words stand in
  // the field draws none of its own.
  import { hasHead, textSizeOf, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import Words from './Words.svelte';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  /** The corners' radius, as the scene's table draws them. */
  const ROUND = 6;

  const detail = $derived(ctx.detail(textSizeOf(e), Math.min(e.width, e.height)));
  const laid = $derived(ctx.tableLayout(e, detail === 'words' ? 'words' : 'bars'));
  const chosenCells = $derived(ctx.chosen.has(e.id) ? ctx.cells(e.id) : undefined);
  // Only the cells in view are drawn (§7.1): on a table of 2,000 cells a pan mounts the rows and
  // columns it brings in, and the rest stay out of the page. Whole numbers, so a pan within the same
  // rows changes nothing.
  const seen = $derived(ctx.seen?.());
  const firstIn = (starts: readonly number[], from: number) => { const i = starts.findIndex((_, at) => at + 1 < starts.length && (starts[at + 1] ?? 0) > from); return i < 0 ? starts.length - 1 : i; };
  const lastIn = (starts: readonly number[], to: number) => { let i = starts.length - 2; while (i > 0 && (starts[i] ?? 0) >= to) i -= 1; return i; };
  const rowFrom = $derived(seen ? firstIn(laid.tops, seen.top - e.y) : 0);
  const rowTo = $derived(seen ? lastIn(laid.tops, seen.bottom - e.y) : laid.cells.length - 1);
  const colFrom = $derived(seen ? firstIn(laid.lefts, seen.left - e.x) : 0);
  const colTo = $derived(seen ? lastIn(laid.lefts, seen.right - e.x) : laid.widths.length - 1);
  const inField = $derived(ctx.editing === e.id ? ctx.editingCell : undefined);
  /** The head row's shape: its top corners rounded as the table's are. */
  const head = $derived.by(() => {
    const h = laid.heights[0] ?? 0;
    const w = laid.width;
    const r = Math.min(ROUND, h / 2, w / 2);
    return `M${e.x} ${e.y + h}V${e.y + r}Q${e.x} ${e.y} ${e.x + r} ${e.y}H${e.x + w - r}Q${e.x + w} ${e.y} ${e.x + w} ${e.y + r}V${e.y + h}Z`;
  });
  const lines = $derived([
    ...laid.lefts.slice(1, -1).map((x) => `M${e.x + x} ${e.y}V${e.y + laid.height}`),
    ...laid.tops.slice(1, -1).map((y) => `M${e.x} ${e.y + y}H${e.x + laid.width}`),
  ].join(''));
  const cellBox = (from: { row: number; col: number }, to: { row: number; col: number }) => ({
    x: e.x + (laid.lefts[from.col] ?? 0), y: e.y + (laid.tops[from.row] ?? 0),
    width: (laid.lefts[to.col + 1] ?? 0) - (laid.lefts[from.col] ?? 0), height: (laid.tops[to.row + 1] ?? 0) - (laid.tops[from.row] ?? 0),
  });
</script>

<g class="object table" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} data-id={e.id} data-rows={laid.heights.length} data-cols={laid.widths.length}>
  <rect class="table-ground" x={e.x} y={e.y} width={laid.width} height={laid.height} rx={ROUND} />
  {#if hasHead(e)}<path class="table-head" d={head} style:fill={e.color_token ? ctx.fillOf(e) : undefined} />{/if}
  <!-- In a group: the board's rule that an object's own outline has no stroke reaches its paths only. -->
  {#if lines}<g class="table-grid"><path class="table-lines" d={lines} /></g>{/if}
  {#if chosenCells}
    {@const range = cellBox(chosenCells.from, chosenCells.to)}
    <rect class="cell-range" x={range.x} y={range.y} width={range.width} height={range.height} data-board-cells={`${chosenCells.from.row}:${chosenCells.from.col}-${chosenCells.to.row}:${chosenCells.to.col}`} />
  {/if}
  {#if detail !== 'none'}
    {#each laid.cells.slice(rowFrom, rowTo + 1) as row, i (rowFrom + i)}
      {@const r = rowFrom + i}
      {#each row.slice(colFrom, colTo + 1) as cell, j (colFrom + j)}
        {@const c = colFrom + j}
        {#if cell.lines.length > 0 && !(inField && inField.row === r && inField.col === c)}
          <Words layout={cell} originX={e.x + (laid.lefts[c] ?? 0)} originY={e.y + (laid.tops[r] ?? 0)} {detail} isLive needsModifier={ctx.isWritable} />
        {/if}
      {/each}
    {/each}
  {/if}
  <rect class="table-edge" x={e.x} y={e.y} width={laid.width} height={laid.height} rx={ROUND} />
  {#if chosenCells}
    {@const focus = cellBox(chosenCells.focus, chosenCells.focus)}
    <rect class="cell-focus" x={focus.x} y={focus.y} width={focus.width} height={focus.height} />
  {/if}
</g>

<style>
  .table-ground { fill: var(--bg-surface); }
  .table-head { fill: var(--bg-surface-sunken); }
  .table-lines { fill: none; stroke: var(--border-default); stroke-width: var(--bw-hairline); vector-effect: non-scaling-stroke; }
  .table-edge { fill: none; stroke: var(--border-strong); stroke-width: var(--bw-hairline); vector-effect: non-scaling-stroke; }
  .table.chosen > .table-edge { stroke: var(--accent-primary); }
  .cell-range { fill: var(--accent-primary-subtle); fill-opacity: 0.5; stroke: none; pointer-events: none; }
  .cell-focus { fill: none; stroke: var(--accent-primary); stroke-width: var(--bw-ring); vector-effect: non-scaling-stroke; pointer-events: none; }
</style>
