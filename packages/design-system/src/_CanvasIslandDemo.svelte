<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import BarSeam from './BarSeam.svelte';
  import CanvasIsland from './CanvasIsland.svelte';
  import IconButton from './IconButton.svelte';
</script>

<div class="canvas">
  <CanvasIsland corner="top-start" label="Board"><IconButton size="sm" icon="chevron-left" label="Back" /><span class="name">Retro</span><BarSeam /><IconButton size="sm" icon="ellipsis" label="More" /></CanvasIsland>
  <CanvasIsland corner="top-center" label="Session"><span class="name">4:59</span></CanvasIsland>
  <CanvasIsland corner="top-end" label="Who is here"><IconButton size="sm" icon="message-square" label="Comments" /></CanvasIsland>
  <CanvasIsland corner="bottom-start" label="Steps"><IconButton size="sm" icon="undo-2" label="Undo" /><IconButton size="sm" icon="redo-2" label="Redo" /></CanvasIsland>
  <CanvasIsland corner="bottom-end" label="View"><IconButton size="sm" icon="map" label="Map" /></CanvasIsland>
</div>

<style>
  .canvas { position: relative; block-size: calc(var(--sp-1600) * 3); background: var(--bg-canvas); overflow: hidden; }
  .name { padding-inline: var(--sp-050); font-weight: var(--fw-semibold); }
</style>
