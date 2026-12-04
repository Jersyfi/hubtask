<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What runs in a canvas's session, the same for everyone (the whiteboard's W-5): a timer, a vote
  // and a mode such as private, each its own part with a seam between, on a `CanvasIsland` at the
  // top centre. Level with the top islands where it clears them; `isBelow` puts it under them. On a
  // phone it spans the top. The caller draws each part; the clock in its timer is `role="timer"`.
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
    width?: number;
    element?: HTMLElement | null;
  }

  let { label, timer, vote, mode, isBelow = false, class: placed, width = $bindable(0), element = $bindable(null), ...rest }: Props = $props();
  const parts = $derived([timer, vote, mode].filter((part): part is Snippet => part !== undefined));
</script>

{#if parts.length > 0}
  <CanvasIsland corner="top-center" {label} class={['session-bar', placed]} data-below={isBelow ? '' : undefined} data-session-bar bind:width bind:element {...rest}>
    {#each parts as part, index (index)}
      {#if index > 0}<BarSeam />{/if}
      <span class="session-part">{@render part()}</span>
    {/each}
  </CanvasIsland>
{/if}

<style>
  :global(.session-bar) { gap: var(--sp-100); padding-inline: var(--sp-150); white-space: normal; }
  :global(.canvas-island.session-bar[data-below]) { inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200)); }
  .session-part { display: inline-flex; align-items: center; gap: var(--sp-100); min-inline-size: 0; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    :global(.canvas-island.session-bar[data-corner]) { inset-inline: var(--sp-100); inline-size: auto; max-inline-size: none; }
    :global(.canvas-island.session-bar[data-below]) { inset-block-start: var(--sp-100); }
    .session-part:last-child { flex: 1 1 auto; }
  }
</style>
