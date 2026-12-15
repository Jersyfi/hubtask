<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What runs in a canvas's session, the same for everyone (the whiteboard's W-5): a timer, a vote
  // and a mode such as private, each its own part with a seam between, on a `CanvasIsland` at the
  // top centre. Level with the top islands where it clears them; `isBelow` puts it under them. On a
  // phone it spans the width, under the islands. The caller draws each part; the clock in its timer is `role="timer"`.
  // Where one row is wider than `room`, the parts stand one under another and a part alone wraps
  // its words, so no act is cut.
  import type { Snippet } from 'svelte';
  import type { HTMLAttributes } from 'svelte/elements';

  import BarSeam from './BarSeam.svelte';
  import CanvasIsland from './CanvasIsland.svelte';

  interface Props extends Omit<HTMLAttributes<HTMLDivElement>, 'children' | 'class'> {
    /** The group's accessible name. */
    label: string;
    timer?: Snippet;
    vote?: Snippet;
    /** A mode the session is in, after the vote. */
    mode?: Snippet;
    /** Under the top islands rather than level with them. */
    isBelow?: boolean;
    class?: string | (string | false | undefined)[];
    /** The width the bar may take; 0 lets the row run (a phone's bar, which spans the top). */
    room?: number;
    width?: number;
    /** The width the parts take in one row, stacked or not: where the caller places the bar by it, stacking does not move it. */
    rowWidth?: number;
    element?: HTMLElement | null;
  }

  let { label, timer, vote, mode, isBelow = false, class: placed, room = 0, width = $bindable(0), rowWidth = $bindable(0), element = $bindable(null), ...rest }: Props = $props();
  const parts = $derived([timer, vote, mode].filter((part): part is Snippet => part !== undefined));
  /** Each part's own width: the same in a row and stacked, as a part never stretches. */
  let partWidths = $state<number[]>([]);
  /** What one row adds to its parts - padding, seams, gaps - read while the bar is a row. */
  let rowExtra = $state(0);
  let isStacked = $state(false);
  const partsWidth = $derived(partWidths.slice(0, parts.length).reduce((sum, each) => sum + (each ?? 0), 0));
  $effect(() => {
    if (!element || isStacked) return;
    void width;
    rowExtra = Math.max(0, element.scrollWidth - partsWidth);
  });
  $effect(() => {
    rowWidth = partsWidth + rowExtra;
    // One part alone stacks too: it then wraps its words and keeps its acts.
    isStacked = room > 0 && rowWidth > room;
  });
</script>

{#if parts.length > 0}
  <CanvasIsland corner="top-center" {label} class={['session-bar', placed]} data-below={isBelow ? '' : undefined} data-stacked={isStacked ? '' : undefined} data-session-bar bind:width bind:element {...rest}>
    {#each parts as part, index (index)}
      {#if index > 0}<BarSeam />{/if}
      <span class="session-part" bind:offsetWidth={partWidths[index]}>{@render part()}</span>
    {/each}
  </CanvasIsland>
{/if}

<style>
  /* With the attribute it outweighs the bar's own padding, whichever stylesheet comes last. */
  :global(.canvas-island.session-bar[data-session-bar]) { gap: var(--sp-100); padding-inline: var(--sp-150); }
  :global(.canvas-island.session-bar[data-below]) { inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200)); }
  .session-part { display: inline-flex; flex: none; align-items: center; gap: var(--sp-100); }
  :global(.canvas-island.session-bar[data-stacked]) { flex-direction: column; align-items: flex-start; padding-block: var(--sp-050); }
  :global(.canvas-island.session-bar[data-stacked] > [data-bar-seam]) { inline-size: auto; block-size: var(--bw-hairline); margin-inline: 0; }
  /* A part wider than the room alone keeps its acts and wraps its words. */
  :global(.canvas-island.session-bar[data-stacked]) > .session-part { max-inline-size: 100%; min-inline-size: 0; white-space: normal; }
  :global(.canvas-island.session-bar[data-stacked] button) { flex: none; white-space: nowrap; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    :global(.canvas-island.session-bar[data-corner]) { inset-inline: var(--sp-100); inline-size: auto; max-inline-size: none; }
    /* Under the top islands, a target and the island's padding and edge high (`CanvasIsland` on a phone). */
    :global(.canvas-island.session-bar[data-below]) { inset-block-start: calc(2 * var(--sp-100) + var(--layout-target) + 2 * (var(--sp-050) + var(--bw-hairline))); }
  }
</style>
