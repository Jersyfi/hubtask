<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The bubbles of marks drawn in the board's SVG, which no HTML can wrap, so each drawn mark is
  // handed to a `Tooltip`, which draws from the mark's box on the screen: the lock mark's name and
  // what a lock does (W-10, scenes select and states), and a quick handle's two ways (§5.8, scene
  // connect), as the dock's tools say theirs.
  import { Tooltip } from '@hubtask/design-system/components';

  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();

  /** The marks drawn now: they come and go as their objects are locked or leave the view. */
  let marks = $state<SVGElement[]>([]);
  let quick = $state<SVGElement[]>([]);
  $effect(() => {
    const surface = store.parts.surface;
    if (!surface) return;
    const read = () => {
      const now = [...surface.querySelectorAll<SVGElement>('[data-lock-mark]')];
      if (now.length !== marks.length || now.some((mark, i) => mark !== marks[i])) marks = now;
      const handles = [...surface.querySelectorAll<SVGElement>('[data-handle^="quick-"]')];
      if (handles.length !== quick.length || handles.some((each, i) => each !== quick[i])) quick = handles;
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
{#each quick as handle (handle)}
  <Tooltip control={handle} text={t('app.whiteboards.quick_tip')} detail={t('app.whiteboards.quick_tip_detail')} placement={{ side: 'block-end', align: 'start' }} />
{/each}
