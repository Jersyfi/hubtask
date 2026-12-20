<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A locked object's mark (W-10, `specification-client.md` §5.4): the lock at its world box's top end
  // corner, the same size on the screen at every zoom. It names no person: a lock is a yes or no.
  // Its bubble is `chrome/LockTips.svelte`'s: hovered, the disc takes the pointer for it, and a
  // press still reaches the board below, which picks by the point.
  import { DrawnIcon } from '@hubtask/design-system/components';
  import { box, type Element } from '@hubtask/whiteboard';

  import { t } from '../../../i18n/i18n.svelte.ts';

  const { element: e, zoom }: { element: Element; zoom: number } = $props();
</script>

<!-- At the world box's top end corner: a turned object's too (§5.4). -->
<g class="lock-mark" transform={`translate(${box(e).right} ${box(e).top}) scale(${1 / zoom})`} role="img" aria-label={t('app.whiteboards.locked')} data-lock-mark>
  <circle class="disc" />
  <DrawnIcon name="lock" class="glyph" />
</g>

<style>
  /* Drawn in the screen's pixels: every length is a token. */
  .lock-mark { pointer-events: none; }
  .disc { pointer-events: auto; r: var(--sp-150); fill: var(--bg-raised); stroke: var(--border-default); stroke-width: var(--bw-hairline); }
  .lock-mark :global(.glyph) { color: var(--text-subtle); stroke-width: var(--bw-ring); }
</style>
