<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Words on the board, with no box of their own.
  import { textSizeOf, turnTransform, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import CoverMark from './CoverMark.svelte';
  import Words from './Words.svelte';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object text" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)} data-id={e.id}>
  <!-- A text has no fill to mark, so a chosen one shows its box (L-11). -->
  {#if ctx.chosen.has(e.id)}<rect class="text-box" x={e.x} y={e.y} width={e.width} height={e.height} data-text-box />{/if}
  {#if ctx.editing !== e.id && e.text}
    {@const isCovered = ctx.covered?.(e) ?? false}
    {@const far = ctx.detail(textSizeOf(e), Math.min(e.width, e.height))}
    {@const detail = isCovered && far === 'words' ? 'bars' : far}
    {#if isCovered && far === 'words'}<CoverMark x={e.x} y={e.y + 12} />
    {:else if ctx.coveredForOthers?.(e) && far === 'words'}<CoverMark x={e.x} y={e.y + 12} isOwn />{/if}
    {#if detail !== 'none'}<Words layout={ctx.layout(e, detail)} originX={e.x} originY={e.y} {detail} ink={e.color_token ? ctx.inkOf(e) : undefined} isLive={ctx.isInteractive !== false} needsModifier={ctx.isWritable} />{/if}
  {/if}
</g>
