<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import DrawnIcon from './DrawnIcon.svelte';
  import type { IconName } from './icons/index.ts';

  const { names = ['lock', 'plus', 'rotate-cw', 'frame', 'info'] }: { names?: IconName[] } = $props();
</script>

<div class="frame">
  <svg class="canvas" viewBox="0 0 320 80" role="img" aria-label="Icons drawn inside an SVG at a token's size">
    {#each names as name, i (name)}
      <g transform={`translate(${40 + i * 60} 40)`}><circle class="disc" /><DrawnIcon {name} class="glyph" /></g>
    {/each}
  </svg>
</div>

<style>
  .frame { padding: var(--sp-200); }
  .canvas { inline-size: 100%; max-inline-size: calc(var(--sp-1600) * 2.5); background: var(--bg-canvas); border-radius: var(--r-md); }
  .disc { r: var(--sp-150); fill: var(--bg-raised); stroke: var(--border-default); stroke-width: var(--bw-hairline); }
  .canvas :global(.glyph) { color: var(--text-secondary); stroke-width: var(--bw-ring); }
</style>
