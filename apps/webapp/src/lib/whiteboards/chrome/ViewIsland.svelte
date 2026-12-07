<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The corner at the foot's end (W-1): find on the board, the frames, the zoom with its menu, *Fit*, the small map
  // and *Help and shortcuts*. The map comes on request; pressed it moves the view there, focused
  // the arrows move the view. On a tablet the corner keeps the frames and *Fit*, in the dock's row
  // where the dock leaves room; find, the zoom, the map and *Help* are rows of the board's menu. A phone
  // draws no corner: a pinch zooms, and the board's menu holds find, the zoom, *Fit* and the map (scene
  // board). The map, once asked for, stands here at every width.
  import { BarSeam, Button, CanvasIsland, Icon, IconButton, Menu, Tooltip, tokenLength, type MenuItem } from '@hubtask/design-system/components';
  import { fromMinimap, minimap } from '@hubtask/whiteboard';

  import { help } from '../../frame/help.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import { drawnKeysOf } from '../../shortcuts.ts';
  import { command } from '../commands.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Presence } from '../store/presence.svelte.ts';

  const { store, presence }: { store: BoardStore; presence: Presence } = $props();
  const MAP = { width: 224, height: 128 };
  /** One arrow on the focused map moves the view by this share of what it shows. */
  const MAP_STEP = 0.1;
  /** A tablet: the corner keeps the frames and *Fit* (scene board). */
  const isTablet = $derived(!viewport.isCompact && viewport.isBelowExpanded);
  /**
   * Whether the dock leaves the corner no room in its row, the air between them included: measured
   * across only, which raising the corner does not change. On a tablet the corner then stands above
   * the dock; on a desktop find leaves the corner for the board's menu, and comes back once the
   * corner has room for its button, and a corner that meets the dock without find stands above it.
   */
  $effect(() => {
    void store.view.width; void store.pane;
    const dock = store.parts.tools?.getBoundingClientRect();
    const island = store.parts.zoombar?.getBoundingClientRect();
    const air = tokenLength('--sp-100');
    const button = isTablet || store.isFindInCorner ? 0 : tokenLength('--density-control-sm-min') + tokenLength('--sp-050');
    const meets = !!dock && !!island && island.width > 0 && dock.left < island.right + air && island.left - button < dock.right + air;
    // Without find the corner can still meet the dock (1280 beside the sidebar): it then stands above the dock's row too.
    const crosses = meets && !!island && !!dock && island.left < dock.right + air;
    store.isCornerRaised = isTablet ? meets : !store.isFindInCorner && crosses;
    store.isFindInCorner = !isTablet && !meets;
  });
  /** On a phone the selection's bar takes the band above the dock while it stands; the corner gives way. */
  const givesWay = $derived(viewport.isCompact && store.isBarAsked && store.selected.length > 0);
  const view = $derived(store.view);

  const map = $derived(store.isMapShown && store.elements.length > 0 ? minimap(store.elements, view, MAP) : undefined);
  function mapClick(event: MouseEvent) {
    const rect = (event.currentTarget as HTMLElement).getBoundingClientRect();
    // A press of Enter or Space on the focused map is a click without a point: it moves nothing.
    if (!map || rect.width === 0 || event.detail === 0) return;
    presence.following = undefined;
    store.view = fromMinimap(map, view, { x: ((event.clientX - rect.x) / rect.width) * MAP.width, y: ((event.clientY - rect.y) / rect.height) * MAP.height });
  }
  function mapKeys(event: KeyboardEvent) {
    const steps: Record<string, [number, number]> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
    const step = steps[event.key];
    if (!step) return;
    event.preventDefault();
    presence.following = undefined;
    const seen = { w: view.width / view.zoom, h: view.height / view.zoom };
    store.view = { ...view, x: view.x + step[0] * seen.w * MAP_STEP, y: view.y + step[1] * seen.h * MAP_STEP };
  }

  const zoomItems = $derived<MenuItem[]>(['view.zoom_in', 'view.zoom_out', 'view.zoom_reset', 'view.fit'].map((id) => {
    const it = command(id);
    return { id, label: t(it.label), icon: it.icon, shortcut: it.aria ? { drawn: it.keys, aria: it.aria } : undefined, hasSeparatorBefore: id === 'view.fit' };
  }));
  const map_ = command('view.map');
  const find = command('view.find');
</script>

<div class="corner" class:raised={store.isCornerRaised} hidden={givesWay}>
  {#if map}
    <button type="button" class="minimap" aria-label={t('app.whiteboards.minimap')} aria-describedby="board-minimap-hint" aria-keyshortcuts="ArrowLeft ArrowUp ArrowRight ArrowDown" onclick={mapClick} onkeydown={mapKeys} data-board-map>
      <svg viewBox={`0 0 ${MAP.width} ${MAP.height}`} aria-hidden="true">
        {#each map.boxes as b (b.id)}
          <path class={`mini ${b.kind.toLowerCase()}`} d={b.path} />
        {/each}
        <rect class="mini-view" x={map.view.left} y={map.view.top} width={map.view.width} height={map.view.height} />
      </svg>
      <span class="hint" id="board-minimap-hint">{t('app.whiteboards.minimap_hint')}</span>
    </button>
  {/if}
  {#if !viewport.isCompact}
    <CanvasIsland corner="bottom-end" class="island zoombar" label={t('app.whiteboards.view_controls')} bind:element={store.parts.zoombar}>
      {#if store.isFindInCorner}
        <Tooltip text={t(find.label)} keys={find.keys}>
          <IconButton size="sm" icon={find.icon} tone="subtle" aria-pressed={store.isFinding} aria-keyshortcuts={find.aria} label={t(find.label)} onclick={() => (store.isFinding ? store.closeFind() : find.run(store))} data-board-find-button />
        </Tooltip>
      {/if}
      <Tooltip text={t('app.whiteboards.frames')}>
        <IconButton size="sm" icon="frame" tone="subtle" aria-pressed={store.pane === 'frames'} label={t('app.whiteboards.frames')} data-board-sheet="frames" onclick={() => store.togglePane('frames')} />
      </Tooltip>
      <BarSeam />
      {#if !isTablet}
        <Menu label={t('app.whiteboards.zoom_menu')} items={zoomItems} onselect={(id) => command(id).run(store)} placement={{ side: 'block-start', align: 'end' }}>
          {#snippet trigger(props)}
            <Button size="sm" tone="subtle" aria-label={`${t('app.whiteboards.zoom_menu')}: ${Math.round(view.zoom * 100)} %`} data-board-zoom {...props}><span class="zoom">{Math.round(view.zoom * 100)} %</span><Icon name="chevron-up" size="sm" /></Button>
          {/snippet}
        </Menu>
      {/if}
      <Tooltip text={t('app.whiteboards.fit')}>
        <IconButton size="sm" icon={command('view.fit').icon} tone="subtle" label={t('app.whiteboards.fit')} onclick={() => command('view.fit').run(store)} />
      </Tooltip>
      {#if !isTablet}
        <BarSeam />
        <Tooltip text={t(map_.label)}>
          <IconButton size="sm" icon={map_.icon} tone="subtle" aria-pressed={store.isMapShown} label={t(map_.label)} onclick={() => map_.run(store)} />
        </Tooltip>
        <Tooltip text={t('app.shortcuts.help')} keys={drawnKeysOf('help')}>
          <IconButton size="sm" icon="circle-help" tone="subtle" label={t('app.shortcuts.help')} aria-keyshortcuts="Shift+?" onclick={() => help.open()} data-board-help />
        </Tooltip>
      {/if}
    </CanvasIsland>
  {/if}
</div>

<style>
  .corner {
    position: absolute;
    z-index: var(--z-raised);
    inset-block-end: var(--sp-200);
    inset-inline-end: var(--sp-200);
    display: grid;
    justify-items: end;
    gap: var(--sp-100);
  }
  .corner[hidden] { display: none; }
  /* The island stands in the corner's grid, under the map, not at the canvas's own corner. */
  .corner :global(.canvas-island.zoombar) { position: static; }
  /* On a tablet whose dock leaves the corner no room in its row, the corner stands above it. */
  .corner.raised { inset-block-end: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-300)); }
  .zoom { min-inline-size: var(--sp-500); text-align: center; font-family: var(--font-mono); font-size: var(--fs-075); font-variant-numeric: tabular-nums; }
  .minimap {
    display: block;
    inline-size: var(--layout-gallery-card);
    block-size: var(--sp-1600);
    padding: 0;
    border: var(--bw-hairline) solid var(--border-default);
    border-radius: var(--r-md);
    background: var(--bg-raised);
    box-shadow: var(--shadow-raised);
    cursor: pointer;
  }
  .minimap:focus-visible { outline: var(--bw-ring) solid var(--focus-ring); outline-offset: var(--sp-025); }
  .minimap svg { display: block; inline-size: 100%; block-size: 100%; }
  .hint { position: absolute; inline-size: var(--bw-hairline); block-size: var(--bw-hairline); overflow: hidden; clip-path: inset(50%); white-space: nowrap; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    .corner { inset-block-end: calc(var(--sp-100) + var(--density-control-md-min) + var(--sp-300)); inset-inline-end: var(--sp-100); }
  }
  .mini { fill: var(--border-strong); }
  .mini.frame { fill: none; stroke: var(--border-default); }
  .mini-view { fill: none; stroke: var(--accent-primary); stroke-width: 2; }
</style>
