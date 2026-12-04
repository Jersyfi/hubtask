<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Private mode's mark on an object whose words are covered (§10.2): eye-off at a board point,
  // with "Covered" after it where the object names its maker there.
  import { DrawnIcon, tokenLength } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';

  const { x, y, isWorded = false }: { x: number; y: number; isWorded?: boolean } = $props();
  const side = tokenLength('--fs-075');
  const gap = tokenLength('--sp-050');
</script>

<g class="cover-mark" data-board-covered>
  <g transform={`translate(${x + side / 2} ${y - side / 3})`}><DrawnIcon name="eye-off" class="cover-glyph" /></g>
  {#if isWorded}<text class="maker" x={x + side + gap} {y}>{t('app.whiteboards.covered')}</text>{/if}
</g>

<style>
  .cover-mark :global(.cover-glyph) { color: var(--text-secondary); stroke-width: 2; }
</style>
