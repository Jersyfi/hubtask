<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import ProductCard from './ProductCard.svelte';

  const { mode = 'plain' }: { mode?: 'plain' | 'need' | 'added' } = $props();

  // The add sheet of scene #s10e: Posts is added in the third story.
  let added = $state<string[]>(['posts']);
</script>

<div class="grid">
  {#if mode === 'plain'}
    <ProductCard name="Whiteboards" line="Drawing, retrospectives, workshops." icon="frame" product="whiteboards" sidebarLabel="Adds to the sidebar:" sidebarName="Whiteboards" addLabel="Add" onAdd={() => {}} />
    <ProductCard name="Planning" line="Projects with dates, sprints or both." icon="calendar" product="plans" sidebarLabel="Adds to the sidebar:" sidebarName="Planning" addLabel="Add" onAdd={() => {}} />
    <ProductCard name="Goals" line="Goals, key results, portfolios and a roadmap." icon="flag" product="goals" />
  {:else if mode === 'need'}
    <ProductCard name="Posts" line="Announcements people confirm they read." icon="send" colorToken="magenta" isFocal need="Needs nothing more" sidebarLabel="Adds to the sidebar:" sidebarName="Posts" addLabel="Add" onAdd={() => {}} />
    <ProductCard name="Service desk" line="Answering requests through a portal and queues." icon="inbox" product="desk" need="Also adds Workflows" sidebarLabel="Adds to the sidebar:" sidebarName="Service desk" addLabel="Add" onAdd={() => {}} />
  {:else}
    <ProductCard name="Posts" line="Announcements people confirm they read." icon="send" colorToken="magenta" sidebarLabel="Adds to the sidebar:" sidebarName="Posts" addLabel="Add" onAdd={() => (added = [...added, 'posts'])} isAdded={added.includes('posts')} addedLabel="Added" />
    <ProductCard name="Time" line="Recording time on work." icon="timer" product="time" sidebarLabel="Adds to the sidebar:" sidebarName="Time" addLabel="Add" onAdd={() => (added = [...added, 'time'])} isAdded={added.includes('time')} addedLabel="Added" />
  {/if}
</div>

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--layout-gallery-card)), 1fr));
    gap: var(--sp-150);
    align-items: start;
  }
</style>
