<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A frame: its field and its name above it.
  import { outlinePath, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="frame" class:chosen={ctx.chosen.has(e.id)}>
  <!-- A frame's colour is its edge's (`specification.md` §2.3, `color_token`). -->
  <path d={outlinePath(e)} style:stroke={e.color_token ? ctx.inkOf(e) : undefined} />
  <text x={e.x} y={e.y - 8} class="frame-name">{e.text}</text>
</g>
