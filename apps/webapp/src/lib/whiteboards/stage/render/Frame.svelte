<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A frame: its field and its name above it.
  import { outlinePath, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="frame" class:chosen={ctx.chosen.has(e.id)}>
  <path d={outlinePath(e)} />
  <text x={e.x} y={e.y - 8} class="frame-name">{e.text}</text>
</g>
