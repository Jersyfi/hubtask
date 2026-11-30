<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts" module>
  /** A length token's value in pixels, as the stylesheet declares it: 0 where none is declared or there is no document. */
  export function tokenLength(name: `--${string}`): number {
    if (typeof document === 'undefined') return 0;
    return Number.parseFloat(getComputedStyle(document.documentElement).getPropertyValue(name)) || 0;
  }
</script>

<script lang="ts">
  // An icon of the set inside an SVG drawing, such as a canvas's marks and handles, centred on its
  // group's origin. A drawing nested in an SVG takes its size from its attributes only, never from
  // a stylesheet rule, so `Icon` there is drawn at the whole drawing's size: the side is read from
  // a length token and written as attributes. Its colour is `currentColor` and its stroke the
  // caller's rule on the class it passes.
  import { ICONS, type IconName } from './icons/index.ts';

  interface Props {
    name: IconName;
    /** The length token the glyph's side is, in the drawing's units. */
    side?: `--${string}`;
    class?: string;
  }

  const { name, side = '--fs-075', class: className }: Props = $props();
  const length = $derived(tokenLength(side));
</script>

<svg class={['drawn-icon', className]} x={-length / 2} y={-length / 2} width={length} height={length} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" data-drawn-icon={name}>
  {#each ICONS[name] ?? [] as [tag, attributes], index (index)}<svelte:element this={tag} {...attributes} />{/each}
</svg>

<style>
  .drawn-icon { overflow: visible; pointer-events: none; }
</style>
