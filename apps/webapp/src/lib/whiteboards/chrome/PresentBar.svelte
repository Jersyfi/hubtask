<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The one control while presenting (§10.3, scene present): at the foot, the frame's name and
  // "1 / 4" between previous and next, and that Escape ends it.
  import { BarSeam, CanvasIsland, IconButton, Kbd } from '@hubtask/design-system/components';
  import { onMount, untrack } from 'svelte';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';
  import type { Presenting } from '../store/presenting.svelte.ts';

  const { store, presenting }: { store: BoardStore; presenting: Presenting } = $props();
  const at = $derived(presenting.at ?? 0);
  const count = $derived(store.frames.length);
  const frame = $derived(store.frames[at]);

  // Presenting starts on ›, as the scene draws it with the keyboard's ring, so Enter and Space step
  // on at once and the person sees where they will act, whatever started it.
  const toNext = () => document.querySelector<HTMLElement>('[data-board-presenting] [data-present-next]')?.focus({ focusVisible: true });
  onMount(toNext);
  // A pointer's click on ‹ leaves the focus on ›, so the space bar still steps on; a key's press
  // (no click count) keeps it where the person put it.
  const previous = (event: MouseEvent) => {
    presenting.show(at - 1);
    if (event.detail > 0) toNext();
  };

  // A frame removed while presenting: its place shows the next, and none left ends presenting.
  $effect(() => {
    void store.frames;
    untrack(() => presenting.keep());
  });

  // The board changed size (full screen granted, a window resized): the frame is fitted again.
  const width = $derived(store.view.width);
  const height = $derived(store.view.height);
  $effect(() => {
    const size = { width, height };
    untrack(() => presenting.refit(size));
  });
</script>

<CanvasIsland corner="bottom-start" class="present-bar" label={t('app.whiteboards.presenting')} data-board-presenting>
  <IconButton size="sm" icon="chevron-left" label={t('app.whiteboards.present_previous')} disabledReason={at === 0 ? t('app.whiteboards.present_first_already') : undefined} onclick={previous} />
  <span class="words" aria-live="polite"><strong>{frame?.text || t('app.whiteboards.kind_frame')}</strong> · <span class="count">{t('app.whiteboards.present_count', { at: String(at + 1), count: String(count) })}</span></span>
  <IconButton size="sm" icon="chevron-right" label={t('app.whiteboards.present_next')} data-present-next disabledReason={at === count - 1 ? t('app.whiteboards.present_last_already') : undefined} onclick={() => presenting.show(at + 1)} />
  <BarSeam />
  <span class="quiet"><Kbd>Esc</Kbd> {t('app.whiteboards.present_esc')}</span>
</CanvasIsland>

<style>
  :global(.canvas-island.present-bar[data-board-presenting]) {
    inset-inline: 0;
    margin-inline: auto;
    inline-size: fit-content;
    inset-block-end: var(--sp-300);
    gap: var(--sp-100);
  }
  .words { padding-inline: var(--sp-050); font-size: var(--fs-090); }
  .count { font-family: var(--font-mono); }
  .quiet { color: var(--text-secondary); font-size: var(--fs-075); }
</style>
