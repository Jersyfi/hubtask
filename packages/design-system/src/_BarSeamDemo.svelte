<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import BarSeam from './BarSeam.svelte';
  import Button from './Button.svelte';
  import FloatingBar from './FloatingBar.svelte';
  import IconButton from './IconButton.svelte';
</script>

<div class="room">
  <FloatingBar role="group" aria-label="Board">
    <IconButton size="sm" icon="chevron-left" label="Back" />
    <span class="name">Retro</span>
    <BarSeam />
    <IconButton size="sm" icon="ellipsis" label="More" />
  </FloatingBar>
  <FloatingBar role="group" aria-label="People">
    <Button size="sm" tone="subtle" icon="timer">Moderate</Button>
    <BarSeam />
    <IconButton size="sm" icon="message-square" label="Comments" />
    <IconButton size="sm" icon="rotate-ccw-clock" label="History" />
  </FloatingBar>
</div>

<style>
  .room { display: flex; flex-wrap: wrap; gap: var(--sp-200); padding: var(--sp-300); background: var(--bg-canvas); }
  .name { padding-inline: var(--sp-050); font-weight: var(--fw-semibold); }
</style>
