<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A shape: its outline, its fill where it has a colour, its words in the box its outline holds.
  import { outlinePath, textSizeOf, turnTransform, wordsBox, wordsTop, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import Words from './Words.svelte';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object shape" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)} data-id={e.id}>
  <path d={outlinePath(e)} style:fill={e.color_token ? ctx.fillOf(e) : undefined} />
  {#if ctx.editing !== e.id && e.text}
    {@const detail = ctx.detail(textSizeOf(e), Math.min(e.width, e.height))}
    {#if detail !== 'none'}
      {@const layout = ctx.layout(e, detail)}
      <Words {layout} originX={wordsBox(e).left} originY={wordsTop(e, layout)} {detail} isLive needsModifier={ctx.isWritable} />
    {/if}
  {/if}
</g>
