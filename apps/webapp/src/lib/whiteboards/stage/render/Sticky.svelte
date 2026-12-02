<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A sticky note: its fill, its words as laid out and the first name of who put it there.
  import { outlinePath, textSizeOf, turnTransform, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import Words from './Words.svelte';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object sticky" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)} data-id={e.id}>
  <path d={outlinePath(e)} style:fill={ctx.fillOf(e)} />
  {#if ctx.editing !== e.id}
    {@const by = ctx.makerName(e)}
    {@const detail = ctx.detail(textSizeOf(e), Math.min(e.width, e.height))}
    {#if e.text && detail !== 'none'}<Words layout={ctx.layout(e, detail)} originX={e.x} originY={e.y} {detail} isLive={ctx.isInteractive !== false} needsModifier={ctx.isWritable} />{/if}
    {#if by && detail === 'words'}<text x={e.x + 12} y={e.y + e.height - 12} class="maker" data-note-maker={ctx.makerOf(e.id)}>{by}</text>{/if}
  {/if}
</g>
