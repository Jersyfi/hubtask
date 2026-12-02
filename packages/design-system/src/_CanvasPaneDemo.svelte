<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import { untrack } from 'svelte';
  import Button from './Button.svelte';
  import CanvasPane from './CanvasPane.svelte';
  import type { IconName } from './icons/index.ts';

  const { isShut = false, icon, hasFoot = false }: { isShut?: boolean; icon?: IconName; hasFoot?: boolean } = $props();
  let isOpen = $state(untrack(() => !isShut));
  let opener = $state<HTMLElement | null>(null);
</script>

<!-- Passed only where the story asks for it: a pane without acts draws no foot. -->
{#snippet acts()}
  <Button size="sm" icon="copy">Copy as picture</Button><Button size="sm" tone="primary" icon="download">Export PDF</Button>
{/snippet}

<div class="canvas">
  <div class="opener" bind:this={opener}><Button size="sm" onclick={() => (isOpen = !isOpen)}>Comments</Button></div>
  <CanvasPane title="Comments" {icon} closeLabel="Close" {isOpen} onClose={() => { isOpen = false; opener?.querySelector('button')?.focus(); }} foot={hasFoot ? acts : undefined}>
    {#each ['Flaky tests cost half a day', 'Who books the room?', 'Move the review to Tuesday'] as thread (thread)}
      <p class="thread">{thread}</p>
    {/each}
  </CanvasPane>
</div>

<style>
  .canvas { position: relative; block-size: calc(var(--sp-1600) * 4); background: var(--bg-canvas); overflow: hidden; }
  .opener { position: absolute; inset-block-start: var(--sp-200); inset-inline-end: var(--sp-200); }
  .thread { margin: 0; padding: var(--sp-150); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-md); background: var(--bg-surface); }
</style>
