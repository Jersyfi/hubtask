<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A small drawing of a board's objects (user-experience.md §7.2): a board card's preview and a
  // template's in the create gallery. Outlines and fills only, no words - the card says the name -
  // so it stays legible at any size and is hidden from a screen reader as decoration.

  import { tokens } from '@hubtask/design-system';
  import { FRAME_FILL_OPACITY, bounds, connectorPath, drawingOrder, hasHead, outlinePath, strokePath, tableShape, turnTransform, widthsOf, type Element } from '@hubtask/whiteboard';

  import { BOARD_COLOURS } from '../data/whiteboards.svelte.ts';

  interface Props {
    elements: readonly Element[];
  }

  const { elements }: Props = $props();

  // In the board's order, frames first, however the saved array holds them (§3.3).
  const drawn = $derived(drawingOrder(elements));
  const byId = $derived(new Map(elements.map((e) => [e.id, e])));
  const area = $derived(bounds(elements));
  const pad = $derived(area ? Math.max(24, (area.right - area.left) * 0.04) : 0);
  const viewBox = $derived(area ? `${area.left - pad} ${area.top - pad} ${area.right - area.left + 2 * pad} ${area.bottom - area.top + 2 * pad}` : '0 0 100 50');
  const colour = (e: Element, part: 'bg' | 'fg') =>
    e.color_token && (BOARD_COLOURS as readonly string[]).includes(e.color_token) ? tokens.label[e.color_token as (typeof BOARD_COLOURS)[number]][part] : undefined;
</script>

<svg class="thumb" {viewBox} preserveAspectRatio="xMidYMid meet" aria-hidden="true" focusable="false">
  {#each drawn as e (e.id)}
    {#if e.kind === 'FRAME'}
      <path class="frame" d={outlinePath(e)} fill-opacity={FRAME_FILL_OPACITY} style:stroke={colour(e, 'fg')} vector-effect="non-scaling-stroke" />
    {:else if e.kind === 'CONNECTOR'}
      <path class="line" d={connectorPath(e, byId)} vector-effect="non-scaling-stroke" />
    {:else if e.kind === 'STROKE'}
      <path class="line" d={strokePath(e)} vector-effect="non-scaling-stroke" />
    {:else if e.kind === 'TABLE'}
      <!-- A table as its grid, its rows evenly: the thumbnail measures no words (W-7). -->
      {@const shape = tableShape(e)}
      {@const lefts = widthsOf(e).reduce<number[]>((all, w) => [...all, (all.at(-1) ?? 0) + w], [0])}
      {@const rowStep = e.height / shape.rows}
      <rect class="object" x={e.x} y={e.y} width={e.width} height={e.height} vector-effect="non-scaling-stroke" />
      {#if hasHead(e)}<rect class="table-head" x={e.x} y={e.y} width={e.width} height={rowStep} style:fill={colour(e, 'bg')} />{/if}
      <path class="grid" d={[...lefts.slice(1, -1).map((x) => `M${e.x + x} ${e.y}V${e.y + e.height}`), ...Array.from({ length: shape.rows - 1 }, (_, r) => `M${e.x} ${e.y + (r + 1) * rowStep}H${e.x + e.width}`)].join('')} vector-effect="non-scaling-stroke" />
    {:else if e.kind !== 'TEXT'}
      <path class={`object ${e.kind.toLowerCase()}`} class:unfilled={e.kind === 'SHAPE' && e.fill === 'NONE'} d={outlinePath(e)} style:fill={e.fill === 'NONE' ? undefined : colour(e, 'bg')} vector-effect="non-scaling-stroke" transform={turnTransform(e)} />
    {/if}
  {/each}
</svg>

<style>
  .thumb { display: block; inline-size: 100%; block-size: 100%; }
  .frame { fill: var(--bg-canvas); stroke: var(--border-strong); stroke-width: 1.5; }
  .line { fill: none; stroke: var(--text-subtle); stroke-width: 1.5; }
  .object { fill: var(--bg-raised); stroke: var(--border-default); stroke-width: 1; }
  .object.sticky { stroke: none; }
  .object.unfilled { fill: none; }
  .table-head { fill: var(--bg-surface-sunken); }
  .grid { fill: none; stroke: var(--border-default); stroke-width: 1; }
</style>
