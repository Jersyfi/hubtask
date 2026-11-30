<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A sticky note: its fill, its words and the first name of who put it there.
  import { lines, outlinePath, turnTransform, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object sticky" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)}>
  <path d={outlinePath(e)} style:fill={ctx.fillOf(e)} />
  {#if ctx.editing !== e.id}
    {@const by = ctx.makerName(e)}
    {#each lines(e.text ?? '', e.width - 24, 14).slice(0, Math.max(1, Math.floor((e.height - (by ? 34 : 12)) / 18))) as row, i (i)}
      <text x={e.x + 12} y={e.y + 24 + i * 18} class="words">{row}</text>
    {/each}
    {#if by}<text x={e.x + 12} y={e.y + e.height - 12} class="maker" data-note-maker={ctx.makerOf(e.id)}>{by}</text>{/if}
  {/if}
</g>
