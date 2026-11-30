<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A freehand stroke in its ink.
  import { penWidth, strokePath, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';

  /** A stroke's width is its pen's, halved or doubled (`specification.md` §2.1: MEDIUM is the pen's own). */
  const WIDTH_SHARE = { THIN: 0.5, MEDIUM: 1, THICK: 2 } as const;
  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<path
  class:highlighter={e.pen === 'HIGHLIGHTER'}
  class:chosen={ctx.chosen.has(e.id)}
  class={['stroke', e.stroke_style && `style-${e.stroke_style.toLowerCase()}`]}
  d={strokePath(e)}
  style:stroke={ctx.inkOf(e)}
  style:stroke-width={String(penWidth(e.pen) * WIDTH_SHARE[e.stroke_width ?? 'MEDIUM'])}
/>
