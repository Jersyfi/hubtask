<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The lock mark's bubble (W-10, scenes select and states): its name and what a lock does, as the
  // dock's tools say theirs. The marks are drawn in the board's SVG, which no HTML can wrap, so each
  // drawn mark is handed to a `Tooltip`, which draws from the mark's box on the screen.
  import { Tooltip } from '@hubtask/design-system/components';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();

  /** The marks drawn now: they come and go as their objects are locked or leave the view. */
  let marks = $state<SVGElement[]>([]);
  $effect(() => {
    const surface = store.parts.surface;
    if (!surface) return;
    const read = () => {
      const now = [...surface.querySelectorAll<SVGElement>('[data-lock-mark]')];
      if (now.length !== marks.length || now.some((mark, i) => mark !== marks[i])) marks = now;
    };
    read();
    const watch = new MutationObserver(read);
    watch.observe(surface, { childList: true, subtree: true });
    return () => watch.disconnect();
  });
</script>

{#each marks as mark (mark)}
  <Tooltip control={mark} text={t('app.whiteboards.locked')} detail={t('app.whiteboards.locked_detail')} placement={{ side: 'block-end', align: 'center' }} />
{/each}
