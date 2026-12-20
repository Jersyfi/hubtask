<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import BlockHandle from './BlockHandle.svelte';
  import BoxPopover from './BoxPopover.svelte';
  import FloatingToolbar from './FloatingToolbar.svelte';
  import IconButton from './IconButton.svelte';
  import InsertList from './InsertList.svelte';
  import type { Box } from './anchor.ts';

  import Menu from './Menu.svelte';

  interface Props {
    mode?: 'selection' | 'line' | 'panel' | 'room';
    /** The words typed after "/" in the panel. */
    query?: string;
  }

  const { mode = 'selection', query = '' }: Props = $props();

  let page = $state<HTMLElement | undefined>(undefined);
  let marked = $state<HTMLElement | undefined>(undefined);
  let line = $state<HTMLElement | undefined>(undefined);
  let box = $state<Box | undefined>(undefined);
  let said = $state('');

  let room = $state<HTMLElement | null>(null);
  let chosen = $state<HTMLElement | null>(null);
  $effect(() => {
    const element = mode === 'selection' ? marked : mode === 'room' ? chosen : line;
    if (element) box = element.getBoundingClientRect();
  });
  const ITEMS = ['Colour', 'Size', 'Bold', 'Italic', 'Comment', 'Lock'];
</script>

<div class="page" bind:this={page}>
  <p>The app speaks only to the <span class="selected" bind:this={marked}>public interface</span>. There is no direct access to the databases.</p>
  <p bind:this={line}>Requests made offline are kept with a key that makes a second send harmless.</p>
  <p class="said" aria-live="polite">{said}</p>
</div>
{#if mode === 'room'}
  <!-- A canvas: islands at the top and a dock at the foot stand outside the room between them; the bar lies in the room. -->
  <div class="canvas">
    <div class="band">Islands</div>
    <div class="room" bind:this={room}>
      <span class="chosen" bind:this={chosen}>Chosen</span>
      <FloatingToolbar label="Sticky note" {room} {box}>
        {#each ITEMS as each (each)}<span data-toolbar-item={each}><IconButton icon="square" size="sm" tone="subtle" label={each} onclick={() => (said = each)} /></span>{/each}
        {#snippet overflow(folded)}
          <Menu label="More" items={[...folded.map((id) => ({ id, label: id })), { id: 'remove', label: 'Remove', hasSeparatorBefore: folded.length > 0 }]} onselect={(id) => (said = id)}>
            {#snippet trigger(props)}<IconButton icon="ellipsis" size="sm" label="More" {...props} />{/snippet}
          </Menu>
        {/snippet}
      </FloatingToolbar>
    </div>
    <div class="band">Dock</div>
  </div>
{:else if mode === 'selection'}
  <FloatingToolbar label="Format" container={page} {box}>
    <IconButton icon="bold" size="sm" tone="subtle" label="Bold" onclick={() => (said = 'Bold')} />
    <IconButton icon="italic" size="sm" tone="subtle" label="Italic" onclick={() => (said = 'Italic')} />
    <IconButton icon="strikethrough" size="sm" tone="subtle" label="Struck through" onclick={() => (said = 'Struck through')} />
    <IconButton icon="code" size="sm" tone="subtle" label="Code" onclick={() => (said = 'Code')} />
    <IconButton icon="link" size="sm" tone="subtle" label="Link" onclick={() => (said = 'Link')} />
    <IconButton icon="message-square" size="sm" tone="subtle" label="Comment" onclick={() => (said = 'Comment')} />
  </FloatingToolbar>
{:else if mode === 'panel'}
  <BoxPopover label="Insert" container={page} {box} onclose={() => (said = 'Closed')}>
    <InsertList
      label="Insert"
      takesFocus
      {query}
      emptyText="No block matches"
      keys={{ move: 'choose', take: 'insert', close: 'close' }}
      groups={[
        { label: 'Hubtask', choices: [{ id: 'view', label: 'Embed a view', detail: 'A saved view, live', icon: 'table' }, { id: 'mention', label: 'Mention an entry', detail: 'With its status', icon: 'square-check' }] },
        { label: 'Blocks', choices: [{ id: 'callout', label: 'Callout', detail: 'Info, warning, success, error', icon: 'info' }, { id: 'details', label: 'Collapsible', detail: 'With a summary', icon: 'chevron-right' }] },
      ]}
      onchoose={(id) => (said = id)}
      onclose={() => (said = 'Closed')}
    />
  </BoxPopover>
{:else}
  <BlockHandle container={page} {box} addLabel="Insert a block below" handleLabel="This line" onadd={() => (said = 'Insert')} items={[{ id: 'up', label: 'Move up', icon: 'arrow-up' }, { id: 'down', label: 'Move down', icon: 'arrow-down' }, { id: 'remove', label: 'Remove', icon: 'trash', isDestructive: true, hasSeparatorBefore: true }]} onselect={(id) => (said = id)} />
{/if}

<style>
  .canvas { display: grid; grid-template-rows: auto calc(var(--sp-1600) * 2) auto; max-inline-size: calc(var(--sp-1600) * 2); margin-block-start: var(--sp-200); background: var(--bg-canvas); }
  .band { padding: var(--sp-100); color: var(--text-secondary); font-size: var(--fs-075); background: var(--bg-surface-sunken); }
  .room { position: relative; }
  .chosen { position: absolute; inset-block-start: var(--sp-100); inset-inline-start: var(--sp-300); padding: var(--sp-200); background: var(--label-amber-bg); }
  .page { max-inline-size: var(--layout-reading); padding-block: var(--sp-600); padding-inline: var(--sp-600); }
  .selected { background: var(--accent-primary-subtle); }
  .said { color: var(--text-subtle); }
</style>
