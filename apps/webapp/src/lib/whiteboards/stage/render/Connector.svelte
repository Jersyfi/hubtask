<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A connector: its line between the objects it joins, its heads and its words.
  import { connectorPath, labelPoint, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="connector" class:chosen={ctx.chosen.has(e.id)}>
  <path d={connectorPath(e, ctx.byId)} marker-end={e.end === 'NONE' ? undefined : 'url(#wb-arrow)'} marker-start={e.start === 'ARROW' ? 'url(#wb-arrow)' : undefined} />
  {#if e.text}
    {@const at = labelPoint(e, ctx.byId)}
    <text x={at.x} y={at.y - 6} text-anchor="middle" class="label">{e.text}</text>
  {/if}
</g>
