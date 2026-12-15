<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // On a tablet the pen, the finger and the two-finger tap are said once above the dock, until the
  // board is first touched: an island like the board's others, raised and rounded as they are.
  // While a pane is open beside the board it waits, as the pane would cover its end.
  import { CanvasIsland, Icon } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  /** Whether `ViewIsland` raises its corner over the dock's row, and whether the map stands in it. */
  const isMapShown = $derived(store.isMapShown && store.elements.length > 0);
  const above = $derived(store.isCornerRaised ? (isMapShown ? 'map' : 'corner') : isMapShown ? 'map-low' : undefined);
</script>

{#if viewport.isCoarse && !viewport.isCompact && store.writable && store.mode === 'surface' && !store.hasTouched && store.pane === undefined}
  <CanvasIsland corner="top-center" class="touch-hint" label={t('app.whiteboards.touch_hint_label')} data-board-touch-hint data-above={above}>
    <Icon name="pencil" size="sm" /><span>{t('app.whiteboards.touch_hint')}</span>
  </CanvasIsland>
{/if}

<style>
  /* Above the dock's row, not at the top: the island's centre without its top; where the view's
     corner stands over that row, above the corner, and above the map when the map is shown, so
     the hint is never under them. */
  :global(.canvas-island.touch-hint[data-corner]) {
    inset-block-start: auto;
    inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300));
    gap: var(--sp-050);
    padding-inline: var(--sp-150);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    pointer-events: none;
  }
  :global(.canvas-island.touch-hint[data-above]) { inset-block-end: calc(var(--sp-200) + 2 * var(--density-control-md-min) + var(--sp-300) + var(--sp-200)); }
  :global(.canvas-island.touch-hint[data-above='map-low']) { inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300) + var(--sp-100) + var(--sp-1600) + var(--sp-200)); }
  :global(.canvas-island.touch-hint[data-above='map']) { inset-block-end: calc(var(--sp-200) + 2 * var(--density-control-md-min) + var(--sp-300) + var(--sp-100) + var(--sp-1600) + var(--sp-200)); }
</style>
