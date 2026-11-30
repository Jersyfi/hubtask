<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Words on the board, with no box of their own.
  import { lines, turnTransform, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object text" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)}>
  <!-- A text has no fill to mark, so a chosen one shows its box (L-11). -->
  {#if ctx.chosen.has(e.id)}<rect class="text-box" x={e.x} y={e.y} width={e.width} height={e.height} data-text-box />{/if}
  {#if ctx.editing !== e.id}
    {#each lines(e.text ?? '', e.width - 24, 14).slice(0, Math.max(1, Math.floor((e.height - 12) / 18))) as row, i (i)}
      <text x={e.x + 12} y={e.y + 24 + i * 18} class="words" style:fill={e.color_token ? ctx.inkOf(e) : undefined}>{row}</text>
    {/each}
  {/if}
</g>
