<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import HandleSet, { type HandleId, type HandleKind } from './HandleSet.svelte';

  const { rotation = 0, handles = ['corners', 'sides', 'rotate', 'quick'], isLocked = false, several = false, small = false }:
    { rotation?: number; handles?: HandleKind[]; isLocked?: boolean; several?: boolean; small?: boolean } = $props();
  let pressed = $state<HandleId | undefined>(undefined);
</script>

<div class="frame">
  <svg class="canvas" viewBox="0 0 560 280" role="img" aria-label="A chosen object with its handles">
    {#if several}
      <rect class="note" x="120" y="96" width="100" height="90" /><rect class="note" x="236" y="96" width="100" height="90" /><rect class="note" x="352" y="110" width="100" height="90" />
      <HandleSet box={{ x: 116, y: 92, width: 340, height: 112 }} {handles} {isLocked} ondown={(_, id) => (pressed = id)} />
    {:else if small}
      <rect class="note" x="270" y="143" width="20" height="14" />
      <HandleSet box={{ x: 270, y: 143, width: 20, height: 14 }} {handles} {isLocked} ondown={(_, id) => (pressed = id)} />
    {:else}
      <g transform={rotation ? `rotate(${rotation} 280 150)` : undefined}><rect class="note" x="205" y="90" width="150" height="120" /></g>
      <HandleSet box={{ x: 205, y: 90, width: 150, height: 120 }} {rotation} {handles} {isLocked} ondown={(_, id) => (pressed = id)} />
    {/if}
  </svg>
  <p class="said">Pressed: {pressed ?? 'none'}</p>
</div>

<style>
  .frame { display: grid; gap: var(--sp-100); padding: var(--sp-200); }
  .canvas { inline-size: 100%; max-inline-size: calc(var(--sp-1600) * 4.375); background: var(--bg-canvas); border-radius: var(--r-md); }
  .note { fill: var(--label-amber-bg); }
  .said { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
