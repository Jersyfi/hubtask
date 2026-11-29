<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A freehand stroke in its ink.
  import { penWidth, strokePath, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<path
  class="stroke"
  class:highlighter={e.pen === 'HIGHLIGHTER'}
  class:chosen={ctx.chosen.has(e.id)}
  d={strokePath(e)}
  style:stroke={ctx.inkOf(e)}
  style:stroke-width={String(penWidth(e.pen))}
/>
