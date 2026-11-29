<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // On a tablet the pen, the finger and the two-finger tap are said once above the dock, until the
  // board is first touched.
  import { Icon } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

{#if viewport.isCoarse && !viewport.isCompact && store.writable && store.mode === 'surface' && !store.hasTouched}
  <p class="touch-hint" data-board-touch-hint><Icon name="pencil" size="sm" />{t('app.whiteboards.touch_hint')}</p>
{/if}

<style>
  /* Above the view's corner, which a tablet raises over the dock's row: the hint is never under it. */
  .touch-hint {
    position: absolute;
    inset-block-end: calc(var(--sp-200) + 2 * var(--density-control-md-min) + var(--sp-300) + var(--sp-200));
    inset-inline: 0;
    display: flex;
    align-items: center;
    gap: var(--sp-050);
    inline-size: fit-content;
    margin: 0 auto;
    padding: var(--sp-050) var(--sp-150);
    border: var(--bw-hairline) solid var(--border-subtle);
    border-radius: var(--r-full);
    background: var(--bg-raised);
    color: var(--text-secondary);
    font-size: var(--fs-075);
    pointer-events: none;
  }
</style>
