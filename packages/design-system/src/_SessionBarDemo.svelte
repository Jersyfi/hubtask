<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Button from './Button.svelte';
  import Icon from './Icon.svelte';
  import IconButton from './IconButton.svelte';
  import SessionBar from './SessionBar.svelte';

  const { state = 'running', room = 0 }: { state?: 'running' | 'paused' | 'vote'; room?: number } = $props();
</script>

{#snippet timer()}
  <Icon name="timer" size="sm" /><span class="clock" role="timer" aria-label="4 minutes 12 seconds left">04:12</span>
  {#if state === 'paused'}<IconButton size="sm" icon="play" label="Go on" />{:else}<IconButton size="sm" icon="pause" label="Pause" />{/if}
  <Button size="sm" tone="subtle" icon="plus">1 min</Button>
{/snippet}
{#snippet vote()}
  <Icon name="vote" size="sm" /><span class="words"><strong>Vote · shown at the end</strong><span class="quiet">You: 1 of 3 votes left · 5 of 7 voted</span></span>
  <Button size="sm" tone="primary">End and show</Button>
{/snippet}
{#snippet mode()}
  <Icon name="eye-off" size="sm" /><span>Private</span><Button size="sm">Reveal</Button>
{/snippet}

<div class="canvas">
  <SessionBar label="Session" {timer} vote={state === 'vote' ? vote : undefined} mode={state === 'vote' ? mode : undefined} {room} />
  <SessionBar label="Session below" {timer} isBelow />
</div>

<style>
  .canvas { position: relative; block-size: calc(var(--sp-1600) * 3); background: var(--bg-canvas); overflow: hidden; }
  .clock { font-variant-numeric: tabular-nums; font-weight: var(--fw-semibold); }
  .words { display: grid; line-height: var(--lh-tight); }
  .quiet { color: var(--text-secondary); font-size: var(--fs-075); }
</style>
