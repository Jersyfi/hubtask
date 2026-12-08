<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A frame: its field and its name above it, the frame's glyph before the name (scene select).
  import { DrawnIcon, tokenLength } from '@hubtask/design-system/components';
  import { FRAME_FILL_OPACITY, lineLook, outlinePath, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import { dashedOf } from './lines.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  /** The glyph's side and its air before the name, in the board's units as the name's type is. */
  const side = tokenLength('--fs-100');
  const air = tokenLength('--sp-050');
  const look = $derived(lineLook(e));
  const dash = $derived(dashedOf(e));
</script>

<g class="frame" class:chosen={ctx.chosen.has(e.id)}>
  <!-- A frame's colour is its edge's (`specification.md` §2.3, `color_token`). -->
  <path d={outlinePath(e)} fill-opacity={FRAME_FILL_OPACITY} class={[`width-${look.width.toLowerCase()}`, `style-${look.style.toLowerCase()}`]} style:stroke={e.color_token ? ctx.inkOf(e) : undefined} style:stroke-dasharray={dash?.dasharray} style:stroke-linecap={dash?.linecap} />
  {#if e.text}
    <g transform={`translate(${e.x + side / 2} ${e.y - 8 - side / 3})`} data-frame-glyph><DrawnIcon name="frame" side="--fs-100" class="frame-glyph" /></g>
  {/if}
  <text x={e.text ? e.x + side + air : e.x} y={e.y - 8} class="frame-name">{e.text}</text>
</g>
