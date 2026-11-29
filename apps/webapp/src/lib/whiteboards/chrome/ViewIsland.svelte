<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The corner at the foot's end (W-1): the frames, the zoom with *Fit*, and the small map, which
  // comes on request and moves the view where it is pressed.
  import { Button, FloatingBar, IconButton } from '@hubtask/design-system/components';
  import { bounds, fit, fromMinimap, minimap, zoomAt } from '@hubtask/whiteboard';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Presence } from '../store/presence.svelte.ts';

  const { store, presence }: { store: BoardStore; presence: Presence } = $props();
  const MAP = { width: 224, height: 128 };
  /** A tablet: the dock takes the foot's middle and the corner stands above it. */
  const isTablet = $derived(!viewport.isCompact && viewport.isBelowExpanded);
  const view = $derived(store.view);

  const map = $derived(store.isMapShown && store.elements.length > 0 ? minimap(store.elements, view, MAP) : undefined);
  function mapClick(event: MouseEvent) {
    const target = event.currentTarget as SVGSVGElement;
    const rect = target.getBoundingClientRect();
    if (!map || rect.width === 0) return;
    presence.following = undefined;
    store.view = fromMinimap(map, view, { x: ((event.clientX - rect.x) / rect.width) * MAP.width, y: ((event.clientY - rect.y) / rect.height) * MAP.height });
  }
</script>

<div class="corner" class:raised={isTablet}>
  {#if map}
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
    <svg class="minimap" role="img" aria-label={t('app.whiteboards.minimap')} viewBox={`0 0 ${MAP.width} ${MAP.height}`} onclick={mapClick}>
      {#each map.boxes as b (b.id)}
        <path class={`mini ${b.kind.toLowerCase()}`} d={b.path} />
      {/each}
      <rect class="mini-view" x={map.view.left} y={map.view.top} width={map.view.width} height={map.view.height} />
    </svg>
  {/if}
  <FloatingBar class="island zoombar" role="group" aria-label={t('app.whiteboards.view_controls')} bind:element={store.parts.zoombar}>
    {#if !viewport.isCompact && view.width >= 1100}
      <Button size="sm" tone="subtle" icon="frame" aria-pressed={store.pane === 'frames'} data-board-sheet="frames" onclick={() => store.togglePane('frames')}>{t('app.whiteboards.tool_frame')}</Button>
    {:else if !viewport.isCompact}
      <IconButton size="sm" icon="frame" tone="subtle" aria-pressed={store.pane === 'frames'} label={t('app.whiteboards.frames')} data-board-sheet="frames" onclick={() => store.togglePane('frames')} />
    {/if}
    <IconButton size="sm" icon="minus" label={t('app.whiteboards.zoom_out')} onclick={() => (store.view = zoomAt(view, { x: view.width / 2, y: view.height / 2 }, 1 / 1.25))} />
    <span class="zoom">{Math.round(view.zoom * 100)} %</span>
    <IconButton size="sm" icon="plus" label={t('app.whiteboards.zoom_in')} onclick={() => (store.view = zoomAt(view, { x: view.width / 2, y: view.height / 2 }, 1.25))} />
    <IconButton size="sm" icon="maximize-2" label={t('app.whiteboards.fit')} onclick={() => { const all = bounds(store.elements); if (all) store.view = fit(view, all); }} />
    <IconButton size="sm" icon="map" tone="subtle" aria-pressed={store.isMapShown} label={t('app.whiteboards.minimap')} onclick={() => (store.isMapShown = !store.isMapShown)} />
  </FloatingBar>
</div>

<style>
  .corner {
    position: absolute;
    inset-block-end: var(--sp-200);
    inset-inline-end: var(--sp-200);
    display: grid;
    justify-items: end;
    gap: var(--sp-100);
  }
  /* Above the board's rule that every island stands absolute, by one class more. */
  .corner :global(.island.zoombar) { position: static; }
  /* On a tablet the dock takes the foot's middle and the corner stands above it. */
  .corner.raised { inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300)); }
  .zoom { min-inline-size: var(--sp-500); text-align: center; color: var(--text-primary); font-size: var(--fs-075); font-variant-numeric: tabular-nums; }
  .minimap {
    inline-size: var(--layout-gallery-card);
    block-size: var(--sp-1600);
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-md);
    background: var(--bg-raised);
    box-shadow: var(--shadow-raised);
    cursor: pointer;
  }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .corner { inset-block-end: calc(var(--sp-100) + var(--density-control-md-min) + var(--sp-300)); inset-inline-end: var(--sp-100); }
  }
  .mini { fill: var(--border-strong); }
  .mini.frame { fill: none; stroke: var(--border-default); }
  .mini-view { fill: none; stroke: var(--accent-primary); stroke-width: 2; }
</style>
