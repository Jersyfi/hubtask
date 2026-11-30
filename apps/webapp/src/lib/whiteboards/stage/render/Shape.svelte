<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A shape: its outline, its fill where it has a colour, its words centred.
  import { outlinePath, shapeWords, turnTransform, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object shape" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)}>
  <path d={outlinePath(e)} style:fill={e.color_token ? ctx.fillOf(e) : undefined} />
  {#if ctx.editing !== e.id}
    {@const placed = shapeWords(e, e.text ?? '', 14)}
    {#each placed.rows as row, i (i)}
      <text x={placed.x} y={row.y} text-anchor="middle" class="words">{row.text}</text>
    {/each}
  {/if}
</g>
