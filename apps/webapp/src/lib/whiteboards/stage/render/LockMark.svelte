<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A locked object's mark (W-10, `specification-client.md` §5.4): the lock at its box's top end
  // corner, the same size on the screen at every zoom. It names no person: a lock is a yes or no.
  import { ICONS } from '@hubtask/design-system/icons';
  import type { Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';

  const { element: e, zoom }: { element: Element; zoom: number } = $props();
  /**
   * The glyph's side in screen pixels, read from its token: a nested drawing takes its size from
   * attributes only, which the stylesheet cannot set.
   */
  const side = Number.parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--fs-075')) || 0;
</script>

<g class="lock-mark" transform={`translate(${e.x + e.width} ${e.y}) scale(${1 / zoom})`} role="img" aria-label={t('app.whiteboards.locked')} data-lock-mark>
  <title>{t('app.whiteboards.locked')}: {t('app.whiteboards.locked_detail')}</title>
  <circle class="disc" />
  <svg class="glyph" x={-side / 2} y={-side / 2} width={side} height={side} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round">
    {#each ICONS.lock ?? [] as [tag, attributes], index (index)}<svelte:element this={tag} {...attributes} />{/each}
  </svg>
</g>

<style>
  /* Drawn in the screen's pixels: every length is a token. */
  .lock-mark { pointer-events: none; }
  .disc { r: var(--sp-150); fill: var(--bg-raised); stroke: var(--border-default); stroke-width: var(--bw-hairline); }
  .glyph { color: var(--text-subtle); stroke-width: var(--bw-ring); }
</style>
