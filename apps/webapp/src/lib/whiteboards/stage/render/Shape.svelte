<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A shape: its outline in its line's colour, width and style, its fill (its colour, paper or
  // none), its words in the box its outline holds.
  import { lineLook, outlinePath, textSizeOf, turnTransform, wordsBox, wordsTop, type Element } from '@hubtask/whiteboard';

  import type { RenderContext } from './context.ts';
  import CoverMark from './CoverMark.svelte';
  import Words from './Words.svelte';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
</script>

<g class="object shape" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} transform={turnTransform(e)} data-id={e.id}>
  <path
    d={outlinePath(e)}
    class={`width-${lineLook(e).width.toLowerCase()} style-${lineLook(e).style.toLowerCase()}`}
    class:unfilled={e.fill === 'NONE'}
    style:fill={e.color_token && e.fill !== 'NONE' ? ctx.fillOf(e) : undefined}
    style:stroke={ctx.tokenInk(e.stroke_token)}
  />
  {#if ctx.editing !== e.id && e.text}
    {@const isCovered = ctx.covered?.(e) ?? false}
    {@const far = ctx.detail(textSizeOf(e), Math.min(e.width, e.height))}
    {@const detail = isCovered && far === 'words' ? 'bars' : far}
    {#if isCovered && far === 'words'}<CoverMark x={wordsBox(e).left} y={wordsBox(e).top + 12} />
    {:else if ctx.coveredForOthers?.(e) && far === 'words'}<CoverMark x={wordsBox(e).left} y={wordsBox(e).top + 12} isOwn />{/if}
    {#if detail !== 'none'}
      {@const layout = ctx.layout(e, detail)}
      <Words {layout} originX={wordsBox(e).left} originY={wordsTop(e, layout)} {detail} isLive={ctx.isInteractive !== false} needsModifier={ctx.isWritable} />
    {/if}
  {/if}
</g>

<style>
  /* Its outline's colour, width and style, and its fill or none (specification.md §2.1). */
  .object.shape > path { fill: var(--bg-raised); stroke: var(--text-primary); stroke-width: var(--layout-line-thin); }
  .object.shape > path.unfilled { fill: none; }
  .object.shape > path.width-medium { stroke-width: var(--layout-line-medium); }
  .object.shape > path.width-thick { stroke-width: var(--layout-line-thick); }
  .object.shape > path.style-dashed { stroke-dasharray: calc(4 * var(--layout-line-medium)) calc(3 * var(--layout-line-medium)); }
  .object.shape > path.style-dotted { stroke-dasharray: 0 calc(3 * var(--layout-line-medium)); stroke-linecap: round; }
</style>
