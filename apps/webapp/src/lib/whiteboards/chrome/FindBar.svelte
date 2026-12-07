<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Find on the board (`specification-client.md` §12.4, scene find): the field at the top centre,
  // below the band of the top islands and under the session bar when one runs, with where the hit
  // shown stands among them, previous, next and close. It finds as the person types; Enter steps,
  // Shift+Enter steps back, Escape closes and gives the focus back to the board.
  import { tick, untrack } from 'svelte';
  import { BarSeam, CanvasIsland, IconButton, Input, Tooltip } from '@hubtask/design-system/components';

  import { t } from '../../i18n/i18n.svelte.ts';
  import { nextHit } from '../find.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();

  const count = $derived(store.found.length);
  const isTyped = $derived(store.findWords.trim() !== '');

  // Each ask brings the focus to the field with its words chosen, as a browser's find does.
  $effect(() => {
    void store.findAsked;
    void tick().then(() => {
      const input = store.parts.find?.querySelector<HTMLInputElement>('input');
      input?.focus();
      input?.select();
    });
  });

  // As the person types: the first hit is shown, or that nothing was found.
  // The words the field opens with were shown already: by the board's opening, or before it closed.
  let typed = untrack(() => store.findWords);
  $effect(() => {
    const words = store.findWords;
    untrack(() => {
      if (words === typed) return;
      typed = words;
      store.showFound(0);
    });
  });

  function step(back = false) {
    if (count > 0) store.showFound(nextHit(store.findAt, count, back));
  }

  function close() {
    store.closeFind();
    store.parts.surface?.focus();
  }

  function keys(event: KeyboardEvent) {
    if (event.key === 'Enter') {
      event.preventDefault();
      step(event.shiftKey);
    } else if (event.key === 'Escape') {
      event.preventDefault();
      event.stopPropagation();
      close();
    }
  }
</script>

<CanvasIsland corner="top-center" class="island find" label={t('app.whiteboards.find')} bind:element={store.parts.find} data-beside-pane={store.pane === undefined ? undefined : ''} data-board-find>
  <!-- A text field in the search box's role: `type="search"` draws the browser's own clear control beside *Close*. -->
  <span class="field">
    <Input label={t('app.whiteboards.find')} isLabelHidden icon="search" size="sm" role="searchbox" placeholder={t('app.whiteboards.find')} autocomplete="off" spellcheck={false} bind:value={store.findWords} onkeydown={keys} />
  </span>
  <span class="count">{isTyped ? (count > 0 ? t('app.whiteboards.find_count', { at: String(store.findAt + 1), count: String(count) }) : t('app.whiteboards.find_none')) : ''}</span>
  <Tooltip text={t('app.whiteboards.find_previous')} keys={['Shift Enter']}>
    <IconButton size="sm" icon="chevron-up" tone="subtle" label={t('app.whiteboards.find_previous')} aria-keyshortcuts="Shift+Enter" disabledReason={count === 0 ? t('app.whiteboards.find_none') : undefined} onclick={() => step(true)} />
  </Tooltip>
  <Tooltip text={t('app.whiteboards.find_next')} keys={['Enter']}>
    <IconButton size="sm" icon="chevron-down" tone="subtle" label={t('app.whiteboards.find_next')} aria-keyshortcuts="Enter" disabledReason={count === 0 ? t('app.whiteboards.find_none') : undefined} onclick={() => step()} />
  </Tooltip>
  <BarSeam />
  <Tooltip text={t('app.whiteboards.find_close')} keys={['Esc']}>
    <IconButton size="sm" icon="x" tone="subtle" label={t('app.whiteboards.find_close')} aria-keyshortcuts="Escape" onclick={close} />
  </Tooltip>
</CanvasIsland>

<style>
  /* Below the top islands' band and the session bar, whichever ends lower (scene find). */
  :global(.canvas-island.find) {
    inset-block-start: max(calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200)), calc(var(--room-start, var(--sp-100)) + var(--sp-100)));
    gap: var(--sp-050);
  }
  /* Beside an open pane the field centres in the room the pane leaves. */
  :global(.canvas-island.find[data-beside-pane]) { inset-inline-end: calc(var(--sp-200) + min(var(--layout-pane-width), 100% - 2 * var(--sp-200)) + var(--sp-200)); }
  .field { inline-size: var(--layout-gallery-card); min-inline-size: 0; }
  .count { min-inline-size: var(--sp-800); padding-inline: var(--sp-100); color: var(--text-secondary); font-family: var(--font-mono); font-size: var(--fs-075); font-variant-numeric: tabular-nums; white-space: nowrap; }

  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    :global(.canvas-island.find) { inset-block-start: max(calc(var(--sp-100) + var(--density-control-md-min) + var(--sp-100)), calc(var(--room-start, var(--sp-100)) + var(--sp-100))); }
    :global(.canvas-island.find[data-beside-pane]) { inset-inline-end: 0; }
    .field { inline-size: auto; flex: 1 1 auto; }
  }
</style>
