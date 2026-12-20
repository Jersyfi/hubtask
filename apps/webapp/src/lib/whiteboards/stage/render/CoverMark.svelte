<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Private mode's mark on an object whose words are covered (§10.2): eye-off at a board point,
  // with "Covered" after it where the object names its maker there. On the maker's own object
  // (`isOwn`, D-25) it says "Covered for others", in the primary tone: the maker reads the words.
  import { DrawnIcon, tokenLength } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';

  const { x, y, isWorded = false, isOwn = false }: { x: number; y: number; isWorded?: boolean; isOwn?: boolean } = $props();
  const side = tokenLength('--fs-075');
  const gap = tokenLength('--sp-050');
</script>

<g class="cover-mark" class:own={isOwn} data-board-covered={isOwn ? 'own' : ''}>
  <g transform={`translate(${x + side / 2} ${y - side / 3})`}><DrawnIcon name="eye-off" class="cover-glyph" /></g>
  {#if isWorded}<text class="maker" x={x + side + gap} {y}>{t(isOwn ? 'app.whiteboards.covered_own' : 'app.whiteboards.covered')}</text>{/if}
</g>

<style>
  .cover-mark :global(.cover-glyph) { color: var(--text-secondary); stroke-width: 2; }
  .cover-mark.own :global(.cover-glyph) { color: var(--text-primary); }
  .cover-mark.own .maker { fill: var(--text-primary); }
</style>
