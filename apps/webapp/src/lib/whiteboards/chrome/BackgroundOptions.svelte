<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The board's background (UC-CNV-01/32 and 36): its colour and its pattern, for everyone, applied
  // at once. The design system's Popover at the board menu's ⋯, a sheet on a phone, as the pen's
  // options are built; it closes on Esc, on a press elsewhere and when the board is left. The row's
  // value in the menu says the choice; the panel carries no value line (N-26).
  import { Popover, SegmentedControl, SwatchGroup } from '@hubtask/design-system/components';
  import { BACKGROUND_COLORS, BACKGROUNDS, type Background, type BackgroundColor } from '@hubtask/whiteboard';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import { BACKGROUND_LABELS, COLOUR_LABELS, COLOUR_SWATCHES } from './background.ts';

  const { store }: { store: BoardStore } = $props();

  // Read when it opens: the island's ⋯, or on a phone the bar's.
  const at = $derived(store.isBackgroundOpen ? (document.querySelector<HTMLElement>('[data-board-menu], [data-opener="board-menu"]') ?? undefined) : undefined);
  const colours = $derived(BACKGROUND_COLORS.map((each) => ({ value: each, label: t(COLOUR_LABELS[each]), token: COLOUR_SWATCHES[each] })));
  const patterns = $derived(BACKGROUNDS.map((each) => ({ id: each, label: t(BACKGROUND_LABELS[each]) })));
</script>

{#if at}
  <Popover label={t('app.whiteboards.background')} {at} isOpenedByPress={store.isBackgroundPressed} bind:isOpen={store.isBackgroundOpen} placement={{ side: 'block-end', align: 'start' }}>
    <div class="background-options" data-background-options>
      <p class="name" aria-hidden="true">{t('app.whiteboards.colour')}</p>
      <SwatchGroup label={t('app.whiteboards.colour')} look="board" value={store.backgroundColor} options={colours}
        onchange={(next) => store.chooseBackgroundColor(next as BackgroundColor)} />
      <div class="pattern">
        <span class="name" aria-hidden="true">{t('app.whiteboards.pattern')}</span>
        <SegmentedControl label={t('app.whiteboards.pattern')} size="sm" segments={patterns} selected={store.background}
          onselect={(id) => store.chooseBackground(id as Background)} />
      </div>
    </div>
  </Popover>
{/if}

<style>
  .background-options { display: flex; flex-direction: column; gap: var(--sp-100); }
  .name { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
  .pattern { display: flex; align-items: center; justify-content: space-between; gap: var(--sp-150); }
</style>
