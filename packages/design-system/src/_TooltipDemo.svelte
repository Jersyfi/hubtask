<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  import DrawnIcon from './DrawnIcon.svelte';
  import IconButton from './IconButton.svelte';
  import Inline from './Inline.svelte';
  import Stack from './Stack.svelte';
  import Tooltip from './Tooltip.svelte';
  import type { Placement } from './anchor.ts';

  const { mode = 'row' }: { mode?: 'row' | 'edges' | 'keys' | 'drawn' } = $props();
  let mark = $state<SVGGElement | null>(null);

  const sides: Placement[] = [
    { side: 'block-start', align: 'center' },
    { side: 'block-end', align: 'center' },
    { side: 'inline-start', align: 'center' },
    { side: 'inline-end', align: 'center' },
  ];
</script>

{#if mode === 'drawn'}
  <!-- A mark inside an SVG drawing, which no HTML element can wrap: the tooltip is given the mark
       and draws from its box on the screen. -->
  <svg class="drawing" viewBox="-80 -32 160 64" role="presentation">
    <g class="mark" role="img" aria-label="Locked" bind:this={mark}><circle class="disc" /><DrawnIcon name="lock" class="glyph" /></g>
  </svg>
  <Tooltip text="Locked" detail="Is not moved, changed or deleted until somebody unlocks it." control={mark} placement={{ side: 'block-start', align: 'center' }} />
{:else if mode === 'keys'}
  <!-- A tool with its key: the name and the key on one line, what it does under them. -->
  <Inline gap="200" align="center">
    <Tooltip text="Note" keys={['N']} detail="Click places a note. Double click holds the tool.">
      <IconButton icon="sticky-note" label="Note" aria-keyshortcuts="N" />
    </Tooltip>
    <Tooltip text="Redo" keys={['⌘ Shift Z', 'Ctrl Shift Z']}>
      <IconButton icon="redo-2" label="Redo" aria-keyshortcuts="Meta+Shift+Z Control+Shift+Z" />
    </Tooltip>
  </Inline>
{:else if mode === 'edges'}
  <!-- Against the edge of the viewport, which is where a positioner is worth having: the bubble
       flips to the other side rather than being cut off (ADR-0039). Scroll the pane if the
       trigger is not near an edge yet. -->
  <Inline gap="150" justify="between">
    <Tooltip text="Flips when there is no room on the side it was asked for" placement={{ side: 'inline-start', align: 'center' }}>
      <IconButton icon="chevron-left" label="Previous" />
    </Tooltip>
    <Tooltip text="Flips when there is no room on the side it was asked for" placement={{ side: 'inline-end', align: 'center' }}>
      <IconButton icon="chevron-right" label="Next" />
    </Tooltip>
  </Inline>
{:else}
  <Stack gap="300">
    <Inline gap="200" align="center">
      {#each sides as placement (placement.side)}
        <Tooltip text="Delete permanently" {placement}>
          <IconButton icon="trash" label="Delete" tone="danger" />
        </Tooltip>
      {/each}
    </Inline>
  </Stack>
{/if}

<style>
  .drawing { inline-size: calc(var(--sp-1600) * 2); background: var(--bg-canvas); border-radius: var(--r-md); }
  .disc { r: var(--sp-150); fill: var(--bg-raised); stroke: var(--border-default); stroke-width: var(--bw-hairline); }
  .mark :global(.glyph) { color: var(--text-subtle); stroke-width: var(--bw-ring); }
</style>
