<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A group of controls standing in a corner of a canvas (a board's islands, W-1): the one raised
  // strip, placed by its corner rather than by a position written at the call site, and named as a
  // group. It stands in the canvas's stacking order, above what the canvas draws and below every
  // overlay, so no caller writes a `z-index` for it.
  import type { Snippet } from 'svelte';
  import type { HTMLAttributes } from 'svelte/elements';

  import FloatingBar from './FloatingBar.svelte';

  export type CanvasCorner = 'top-start' | 'top-end' | 'bottom-start' | 'bottom-end' | 'top-center';

  interface Props extends HTMLAttributes<HTMLDivElement> {
    corner: CanvasCorner;
    /** What the group holds: its accessible name. */
    label: string;
    /** The island's element and its drawn width, for whoever keeps something clear of it. */
    element?: HTMLElement | null;
    width?: number;
    children: Snippet;
  }

  let { corner, label, element = $bindable(null), width = $bindable(0), class: placed, children, ...rest }: Props = $props();
</script>

<FloatingBar class={['canvas-island', placed]} role="group" aria-label={label} data-corner={corner} bind:element bind:width {...rest}>
  {@render children()}
</FloatingBar>

<style>
  :global(.canvas-island) {
    position: absolute;
    z-index: var(--z-raised);
    white-space: nowrap;
  }
  :global(.canvas-island[data-corner^='top']) { inset-block-start: var(--sp-200); }
  :global(.canvas-island[data-corner^='bottom']) { inset-block-end: var(--sp-200); }
  :global(.canvas-island[data-corner$='-start']) { inset-inline-start: var(--sp-200); }
  :global(.canvas-island[data-corner$='-end']) { inset-inline-end: var(--sp-200); }
  :global(.canvas-island[data-corner='top-center']) {
    inset-inline: 0;
    margin-inline: auto;
    inline-size: fit-content;
    max-inline-size: calc(100% - 2 * var(--sp-200));
  }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    :global(.canvas-island[data-corner^='top']) { inset-block-start: var(--sp-100); }
    :global(.canvas-island[data-corner^='bottom']) { inset-block-end: var(--sp-100); }
    :global(.canvas-island[data-corner$='-start']) { inset-inline-start: var(--sp-100); }
    :global(.canvas-island[data-corner$='-end']) { inset-inline-end: var(--sp-100); }
  }
</style>
