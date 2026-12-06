<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // SettingsSection's stories: the mockup's *Passwords* rows, or a hub's products as cards (#s10f).
  import ProductCard from './ProductCard.svelte';
  import SettingsSection from './SettingsSection.svelte';
  import SignInSection from './_SignInSection.svelte';
  import StateLozenge from './StateLozenge.svelte';
  import Switch from './Switch.svelte';

  const { isLocked = false, isTitleHidden = false, content = 'rows' }: { isLocked?: boolean; isTitleHidden?: boolean; content?: 'rows' | 'cards' } = $props();
</script>

{#if content === 'cards'}
  <SettingsSection title="Products" content="cards" description="What this hub uses. Lists and Notes are in every hub.">
    <div class="grid">
      <ProductCard name="Lists" line="Entries, levels, dates, people, fields, columns, every view." icon="list" colorToken="slate">
        {#snippet status()}<StateLozenge label="Always on" shape="tag" />{/snippet}
      </ProductCard>
      <ProductCard name="Notes" line="Notes with their history, My notes, a line into an entry." icon="file-text" colorToken="teal">
        {#snippet status()}<StateLozenge label="Always on" shape="tag" />{/snippet}
      </ProductCard>
      <ProductCard name="Planning" line="Projects with dates, sprints or both." icon="calendar" product="plans">
        {#snippet status()}<StateLozenge label="Standard set" shape="tag" />{/snippet}
        <Switch label="On in this hub" hint="Switched off, its things are hidden, never deleted." checked />
      </ProductCard>
    </div>
  </SettingsSection>
{:else}
  <SignInSection {isLocked} {isTitleHidden} />
{/if}

<style>
  .grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--layout-board-column)), 1fr));
    gap: var(--sp-150);
    align-items: start;
  }
</style>
