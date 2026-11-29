<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import Button from './Button.svelte';
  import Icon from './Icon.svelte';
  import OptionRow from './OptionRow.svelte';
  import ProductCard from './ProductCard.svelte';
  import StateLozenge from './StateLozenge.svelte';
  import Switch from './Switch.svelte';

  const { mode = 'plain' }: { mode?: 'plain' | 'need' | 'added' | 'feet' | 'back' | 'locked' } = $props();

  const planReason = 'Your provider’s plan does not include Whiteboards. To use it, ask the provider for a plan that does.';
  let comments = $state(false);
  let drafts = $state(true);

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
  {:else if mode === 'feet'}
    <!-- Administration → Products, scene #s10h: what is always there, and what hubs may switch on. -->
    <ProductCard level={2} name="Lists" line="Entries, levels, dates, people, fields, columns, every view." icon="list" colorToken="slate" footNote="In every hub">
      {#snippet status()}<StateLozenge label="Always on" shape="tag" />{/snippet}
    </ProductCard>
    <ProductCard level={2} name="Workflows" line="Your own kinds of work and the rules of moving it." icon="git-branch" colorToken="violet" footNote="In use in 6 hubs">
      <Switch label="Allowed" hint="Hubs may switch it on." checked />
      {#snippet footAct()}<Button size="sm" aria-expanded="false">Options <Icon name="chevron-down" size="sm" /></Button>{/snippet}
    </ProductCard>
    <ProductCard level={2} name="Posts" line="Announcements people confirm they read." icon="send" colorToken="magenta" footNote="In use in 2 hubs">
      <Switch label="Allowed" hint="Hubs may switch it on." checked />
    </ProductCard>
  {:else if mode === 'back'}
    <!-- A hub's Settings → Products, scene #s10f: the Wiki with its two changes and the way back. -->
    <ProductCard name="Wiki" line="Pages below pages for what a team keeps." icon="book-open" product="pages">
      {#snippet status()}<StateLozenge label="2 changes" tone="warning" shape="tag" />{/snippet}
      <Switch label="On in this hub" hint="Switched off, its things are hidden, never deleted." checked />
      <div>
        <OptionRow label="Comments" help="Changed: off here" bind:checked={comments} />
        <OptionRow label="Drafts and verification" help="Changed: on here" bind:checked={drafts} />
        <OptionRow label="Sharing outside" lockLabel="Not allowed" reason="Not allowed in this workspace — the administrator decided." isAllowed={false} />
      </div>
      {#snippet footAct()}<Button size="sm" icon="repeat">Back to the standard set</Button>{/snippet}
    </ProductCard>
  {:else if mode === 'locked'}
    <!-- Administration → Products, scene #s10h: Whiteboards locked off by the provider's plan. -->
    <ProductCard level={2} name="Whiteboards" line="Drawing, retrospectives, workshops." icon="frame" product="whiteboards" footNote="In use in no hub" reason={planReason}>
      {#snippet status()}<StateLozenge label="Locked by the plan" icon="lock" shape="tag" />{/snippet}
      <Switch label="Allowed" checked={false} disabledReason={planReason} />
    </ProductCard>
    <ProductCard level={2} name="Service desk" line="Answering requests through a portal and queues." icon="inbox" product="desk" footNote="In use in 1 hub">
      <Switch label="Allowed" hint="Hubs may switch it on." checked />
      {#snippet footAct()}<Button size="sm" aria-expanded="false">Options <Icon name="chevron-down" size="sm" /></Button>{/snippet}
    </ProductCard>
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
