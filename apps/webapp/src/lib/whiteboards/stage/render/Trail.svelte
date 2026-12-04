<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The presenter's pointer trail (§10.5, scene present), drawn as `trailDrawing` answers.
  import { isMotionReduced, tokenLength } from '@hubtask/design-system/components';

  import { trailDrawing } from './trail.ts';

  const { points, colour, zoom }: { points: readonly number[]; colour: string; zoom: number } = $props();
  // From 6 screen px to 4, and the point's radius 6, as scene present draws it.
  const wide = tokenLength('--sp-050') + tokenLength('--sp-025');
  const narrow = tokenLength('--sp-050');
  // Read again with each trail, so a change of the setting takes effect while presenting.
  const isStill = $derived.by(() => { void points; return typeof document !== 'undefined' && isMotionReduced(document.documentElement); });
  const drawn = $derived(trailDrawing(points, zoom, wide, narrow, isStill));
</script>

<g class="trail" style:color={colour} data-board-trail={drawn.count}>
  {#each drawn.segments as line, i (i)}
    <line x1={line.x1} y1={line.y1} x2={line.x2} y2={line.y2} stroke-width={line.width} opacity={line.opacity} />
  {/each}
  {#if drawn.point}<circle cx={drawn.point.x} cy={drawn.point.y} r={drawn.point.r} />{/if}
</g>

<style>
  .trail { pointer-events: none; }
  /* Butt ends: round ends overlap where two fading segments meet and draw beads. */
  .trail line { stroke: currentColor; stroke-linecap: butt; }
  .trail circle { fill: currentColor; }
</style>
