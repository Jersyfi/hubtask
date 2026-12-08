<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import GroupHead from './GroupHead.svelte';
  import StateLozenge from './StateLozenge.svelte';

  const { mode = 'progress' }: { mode?: 'progress' | 'zero' | 'without' | 'unavailable' } = $props();

  let isOpen = $state(true);
</script>

{#snippet inProgress()}<StateLozenge label="In progress" vocabulary="category" state="progress" shape="round" />{/snippet}
{#snippet subtasks()}<span>4 sub-tasks</span>{/snippet}
{#snippet points()}<span><b>34</b> points</span><span>12 Jan – 27 Feb</span>{/snippet}
{#snippet twoStories()}<span>2 stories</span>{/snippet}
{#snippet nothingYet()}<span>0 stories</span>{/snippet}

<div class="group">
  {#if mode === 'progress'}
    <GroupHead title="Checkout redesign" icon="zap" colorToken="violet" href="#checkout" done={5} total={8} progressLabel="5 of 8" status={inProgress} summary={points} isExpanded={isOpen} toggleLabel="Show or hide Checkout redesign" onToggle={() => (isOpen = !isOpen)} />
    <GroupHead title="Address autocomplete and delivery estimates" icon="zap" colorToken="violet" href="#address" done={4} total={4} progressLabel="4 of 4" summary={subtasks} isExpanded={false} toggleLabel="Show or hide Address autocomplete" />
  {:else if mode === 'zero'}
    <GroupHead title="Loyalty points" icon="zap" colorToken="violet" href="#loyalty" done={0} total={0} progressLabel="0 of 0" summary={nothingYet} toggleLabel="Show or hide Loyalty points" />
  {:else if mode === 'without'}
    <GroupHead title="Without Epic" variant="none" summary={twoStories} toggleLabel="Show or hide Without Epic" />
  {:else}
    <GroupHead title="Not available" variant="not-available" href="#never" summary={twoStories} toggleLabel="Show or hide Not available" />
  {/if}
</div>

<style>
  .group {
    overflow: hidden;
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-lg);
    background: var(--bg-surface);
  }
</style>
