<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // How full the board is, in words, from four fifths of its nearest limit on (W-14), below the
  // title island; on a phone the title alone, across the top, the numbers standing in the bar's
  // line. The refusal at the limit is the toast of the act that would pass it.
  import { Banner } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { formatFileSize } from '../../i18n/bytes.ts';
  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const full = $derived(store.fullness);
  const count = (n: number) => new Intl.NumberFormat(messages.locale).format(n);
  const detail = $derived(
    !full ? ''
    : full.of === 'bytes' ? t('app.whiteboards.full_bytes', { used: formatFileSize(full.used, messages.locale, t), maximum: formatFileSize(full.maximum, messages.locale, t) })
    : t(`app.whiteboards.full_${full.of}`, { used: count(full.used), maximum: count(full.maximum) }),
  );
</script>

{#if full && store.mode === 'surface'}
  <div class="fullness" class:compact={viewport.isCompact} data-board-fullness>
    {#if viewport.isCompact}
      <Banner tone="warning" title={t('app.whiteboards.full_title', { percent: String(full.percent) })} />
    {:else}
      <Banner tone="warning" title={t('app.whiteboards.full_title', { percent: String(full.percent) })}>{detail}</Banner>
    {/if}
  </div>
{/if}

<style>
  .fullness {
    position: absolute;
    inset-block-start: calc(var(--sp-200) + var(--density-control-md-min) + var(--sp-200));
    inset-inline-start: var(--sp-200);
    inline-size: fit-content;
    max-inline-size: calc(100% - 2 * var(--sp-200));
    z-index: var(--z-raised);
    box-shadow: var(--shadow-overlay);
    border-radius: var(--r-lg);
  }
  .fullness.compact { inset-block-start: var(--sp-100); inset-inline: var(--sp-100); inline-size: auto; max-inline-size: none; }
</style>
