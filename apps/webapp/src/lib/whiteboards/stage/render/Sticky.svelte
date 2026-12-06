<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A sticky note: its fill, its words as laid out and the first name of who put it there.
  import { outlinePath, textSizeOf, turnTransform, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import CoverMark from './CoverMark.svelte';
  import Words from './Words.svelte';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object sticky" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)} data-id={e.id}>
  <path d={outlinePath(e)} style:fill={ctx.fillOf(e)} />
  {#if ctx.editing !== e.id}
    {@const by = ctx.makerName(e)}
    {@const isCovered = ctx.covered?.(e) ?? false}
    {@const far = ctx.detail(textSizeOf(e), Math.min(e.width, e.height))}
    <!-- Covered, the words are bars and the foot says so in place of the maker (§10.2, scene session). -->
    {@const detail = isCovered && far === 'words' ? 'bars' : far}
    {#if e.text && detail !== 'none'}<Words layout={ctx.layout(e, detail)} originX={e.x} originY={e.y} {detail} isLive={ctx.isInteractive !== false} needsModifier={ctx.isWritable} />{/if}
    {#if isCovered && far === 'words'}<CoverMark x={e.x + 12} y={e.y + e.height - 12} isWorded />
    {:else if ctx.coveredForOthers?.(e) && far === 'words'}<CoverMark x={e.x + 12} y={e.y + e.height - 12} isWorded isOwn />
    {:else if by && detail === 'words'}<text x={e.x + 12} y={e.y + e.height - 12} class="maker" data-note-maker={ctx.makerOf(e.id)}>{by}</text>{/if}
  {/if}
</g>
