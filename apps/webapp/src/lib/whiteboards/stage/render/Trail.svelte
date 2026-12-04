<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The presenter's pointer trail (§10.5, scene present): a line from old to new in their colour,
  // fading with age; under reduced motion the newest point alone.
  import { isMotionReduced, tokenLength } from '@hubtask/design-system/components';

  const { points, colour, zoom }: { points: readonly number[]; colour: string; zoom: number } = $props();
  // Wider and fainter where it is older, as scene present draws it: from 6 screen px to 4, and the point's radius 6.
  const wide = tokenLength('--sp-050') + tokenLength('--sp-025');
  const narrow = tokenLength('--sp-050');
  // Read again with each trail, so a change of the setting takes effect while presenting.
  const isStill = $derived.by(() => { void points; return typeof document !== 'undefined' && isMotionReduced(document.documentElement); });
  const pairs = $derived(Array.from({ length: points.length / 2 }, (_, i) => ({ x: points[2 * i] ?? 0, y: points[2 * i + 1] ?? 0 })));
</script>

<g class="trail" style:color={colour} data-board-trail={pairs.length}>
  {#if !isStill}
    {#each pairs.slice(1) as to, i (i)}
      {@const from = pairs[i]}
      {@const fresh = pairs.length > 2 ? i / (pairs.length - 2) : 1}
      {#if from}<line x1={from.x} y1={from.y} x2={to.x} y2={to.y} stroke-width={(wide + (narrow - wide) * fresh) / zoom} opacity={0.25 + 0.35 * fresh} />{/if}
    {/each}
  {/if}
  {#if pairs.length > 0}{@const last = pairs[pairs.length - 1]}{#if last}<circle cx={last.x} cy={last.y} r={wide / zoom} />{/if}{/if}
</g>

<style>
  .trail { pointer-events: none; }
  /* Butt ends: round ends overlap where two fading segments meet and draw beads. */
  .trail line { stroke: currentColor; stroke-linecap: butt; }
  .trail circle { fill: currentColor; }
</style>
