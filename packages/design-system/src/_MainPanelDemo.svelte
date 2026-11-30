<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Button from './Button.svelte';
  import MainPanel from './MainPanel.svelte';
  import ProductCard from './ProductCard.svelte';
  import SearchField from './SearchField.svelte';

  const { mode = 'add' }: { mode?: 'add' | 'long' | 'replaced' | 'empty' } = $props();

  let isOpen = $state(true);
  let query = $state('');
</script>

<!-- Scene #s10e: the hub's ＋ Add over the main area, the sidebar beside it. -->
<div class="frame">
  <nav class="side" aria-label="Rowing club">
    <Button size="sm" tone="subtle">Overview</Button>
    <Button size="sm" tone="subtle">Boat bookings</Button>
    <Button size="sm" tone="subtle" aria-pressed={isOpen} onclick={() => (isOpen = true)}>Add</Button>
  </nav>
  <div class="main">
    {#if isOpen}
      <MainPanel title={mode === 'long' ? 'Zu Ruderverein am Rhein hinzufügen' : 'Add to Rowing club'} dismissLabel="Close" onClose={() => (isOpen = false)} returnTo="[data-demo-opener]">
        {#if mode === 'empty'}
          <p role="status">Every product this workspace allows is in use in Rowing club.</p>
        {:else}
          <div class="stack">
            <SearchField label="Search products" isLabelHidden placeholder="Search products" clearLabel="Clear" bind:value={query} />
            <div class="cards">
              <ProductCard name="Posts" line="Announcements people confirm they read." icon="send" colorToken="magenta" isFocal need="Needs nothing more" sidebarLabel="Adds to the sidebar:" sidebarName="Posts" addLabel="Add" onAdd={() => {}} />
              <ProductCard name="Whiteboards" line="Drawing, retrospectives, workshops." icon="frame" product="whiteboards" sidebarLabel="Adds to the sidebar:" sidebarName="Whiteboards" addLabel="Add" onAdd={() => {}} />
              <ProductCard name="Planning" line="Projects with dates, sprints or both." icon="calendar" product="plans" sidebarLabel="Adds to the sidebar:" sidebarName="Planning" addLabel="Add" onAdd={() => {}} />
            </div>
          </div>
        {/if}
      </MainPanel>
    {:else if mode === 'replaced'}
      <!-- A phone's Browse step: the row that opened the panel stood where the panel now is. -->
      <Button size="sm" tone="subtle" data-demo-opener onclick={() => (isOpen = true)}>Add</Button>
    {:else}
      <p>The page is back where the panel was.</p>
    {/if}
  </div>
</div>

<style>
  .frame { display: grid; grid-template-columns: var(--layout-sidenav-width) minmax(0, 1fr); gap: var(--sp-200); }
  .side { display: flex; flex-direction: column; align-items: flex-start; gap: var(--sp-050); }
  .main { min-inline-size: 0; }
  .stack { display: grid; gap: var(--sp-150); }
  .cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--layout-gallery-card)), 1fr)); gap: var(--sp-150); }
</style>
