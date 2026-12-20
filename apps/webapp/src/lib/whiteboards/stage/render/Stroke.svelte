<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A freehand stroke in its ink.
  import { lineLook, strokePath, strokeWidthOf, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import { dashedOf } from './lines.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  const dash = $derived(dashedOf(e));
</script>

<path
  class:highlighter={e.pen === 'HIGHLIGHTER'}
  class:chosen={ctx.chosen.has(e.id)}
  class:erasing={ctx.erasing?.has(e.id)}
  class={['stroke', `style-${lineLook(e).style.toLowerCase()}`]}
  d={strokePath(e)}
  style:stroke={ctx.inkOf(e)}
  style:stroke-width={String(strokeWidthOf(e))}
  style:stroke-dasharray={dash?.dasharray}
  style:stroke-linecap={dash?.linecap}
/>
