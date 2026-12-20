<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The chosen pen's or marker's options (UC-CNV-01/28): its colour, width and, for the pen, style,
  // kept on this device at once. The design system's Popover at the tool's dock button, a sheet on
  // a phone; it closes on Esc, on a press elsewhere - a stroke starting - and when another tool is
  // chosen (`BoardStore.pickTool`).
  import { Popover, SwatchGroup } from '@hubtask/design-system/components';

  import { SWATCH_COLOURS } from '../../data/whiteboards.svelte.ts';
  import { device } from '../../device.svelte.ts';
  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { PenColour } from '../../pens.ts';
  import { penTool } from '../dock.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import LineChoice from './LineChoice.svelte';

  const { store }: { store: BoardStore } = $props();

  const isMarker = $derived(store.tool === 'HIGHLIGHTER');
  const name = $derived(t(isMarker ? 'app.whiteboards.tool_highlighter' : 'app.whiteboards.tool_stroke'));
  const summary = $derived(penTool(isMarker ? 'HIGHLIGHTER' : 'STROKE', device.pens, t).summary);
  // Read when it opens: on a phone the pen's button stands in the dock only once the pen is chosen.
  const at = $derived(store.isPenOpen ? (store.parts.tools?.querySelector<HTMLElement>(`[data-tool=${store.tool}]`) ?? undefined) : undefined);
  const colours = $derived([
    { value: 'ink', label: t('app.colour.ink'), token: 'ink' as const },
    ...SWATCH_COLOURS.map((each) => ({ value: each, label: t(`app.colour.${each}`), token: each })),
  ]);
</script>

{#if at}
  {#key store.tool}
    <Popover label={name} {at} isOpenedByPress={store.isPenPressed} bind:isOpen={store.isPenOpen} placement={{ side: 'block-start', align: 'center' }}>
      <div class="pen-options" role="group" aria-label={t(isMarker ? 'app.whiteboards.marker_options_label' : 'app.whiteboards.pen_options_label')}>
        <!-- A sheet carries the pen's name as its title: the summary alone under it (scene pens). -->
        {#if viewport.isCompact}
          <p class="summary">{summary}</p>
        {:else}
          <p class="head">{name} <span class="summary">{summary}</span></p>
        {/if}
        <p class="name" aria-hidden="true">{t('app.whiteboards.colour')}</p>
        {#if isMarker}
          <SwatchGroup label={t('app.whiteboards.colour')} look="marker" value={device.pens.HIGHLIGHTER.color} options={colours}
            onchange={(next) => device.setPen('HIGHLIGHTER', { ...device.pens.HIGHLIGHTER, color: next as PenColour })} />
          <LineChoice width={device.pens.HIGHLIGHTER.width} onwidth={(next) => device.setPen('HIGHLIGHTER', { ...device.pens.HIGHLIGHTER, width: next })} />
        {:else}
          <SwatchGroup label={t('app.whiteboards.colour')} look="line" value={device.pens.PEN.color} options={colours}
            onchange={(next) => device.setPen('PEN', { ...device.pens.PEN, color: next as PenColour })} />
          <LineChoice width={device.pens.PEN.width} onwidth={(next) => device.setPen('PEN', { ...device.pens.PEN, width: next })}
            style={device.pens.PEN.style} onstyle={(next) => device.setPen('PEN', { ...device.pens.PEN, style: next })} />
        {/if}
      </div>
    </Popover>
  {/key}
{/if}

<style>
  .pen-options { display: flex; flex-direction: column; gap: var(--sp-100); }
  .head { margin: 0; font-size: var(--fs-090); font-weight: var(--fw-semibold); }
  .summary { color: var(--text-secondary); font-size: var(--fs-075); font-weight: var(--fw-regular); }
  .head .summary { margin-inline-start: var(--sp-100); }
  p.summary { margin: 0; }
  .name { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
