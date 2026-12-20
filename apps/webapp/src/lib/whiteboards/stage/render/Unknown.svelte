<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An object from a newer Hubtask: its place, never its members (specification-client.md §3.4),
  // drawn as scene select draws it: a sunken surface, the info glyph over its words, centred. The
  // board and a page's embed both draw it here, so it carries its own look.
  import { DrawnIcon, tokenLength } from '@hubtask/design-system/components';
  import { lines, type Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: Pick<RenderContext, 'chosen'> } = $props();

  /** The words' size, the glyph's side, the air between them and inside the edge, in the board's units. */
  const size = tokenLength('--fs-075');
  const side = tokenLength('--fs-300');
  const air = tokenLength('--sp-050');
  const inset = tokenLength('--sp-150');
  const leading = size * (tokenLength('--lh-snug') || 1);

  const rows = $derived(lines(t('app.whiteboards.kind_unknown'), Math.max(0, e.width - 2 * inset), size));
  /** The glyph's top: the glyph and the words stand as one block in the middle of the place. */
  const top = $derived(e.y + (e.height - (side + air + rows.length * leading)) / 2);
  const middle = $derived(e.x + e.width / 2);
</script>

<g class="object unknown" class:chosen={ctx.chosen.has(e.id)} class:locked={e.locked} data-unknown-kind={e.kind}>
  <rect class="place" x={e.x} y={e.y} width={Math.max(0, e.width)} height={Math.max(0, e.height)} />
  <g transform={`translate(${middle} ${top + side / 2})`}><DrawnIcon name="info" side="--fs-300" class="unknown-glyph" /></g>
  {#each rows as row, i (i)}
    <text x={middle} y={top + side + air + size + i * leading} text-anchor="middle" class="place-words">{row}</text>
  {/each}
</g>

<style>
  .place { rx: var(--r-md); fill: var(--bg-surface-sunken); stroke: var(--border-strong); stroke-width: var(--bw-thick); }
  .place-words { fill: var(--text-secondary); font-size: var(--fs-075); }
  .unknown :global(.unknown-glyph) { color: var(--text-secondary); stroke-width: var(--bw-thick); }
</style>
