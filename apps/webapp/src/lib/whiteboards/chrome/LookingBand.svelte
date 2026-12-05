<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The band across the board while a version is looked at (UC-CNV-06 check 6, scene history): what
  // is drawn, in a sentence, *Back to now*, and *Bring this back* for whoever may write the live board.
  import { Button, Icon } from '@hubtask/design-system/components';

  import { formatDateTime } from '../../i18n/datetime.ts';
  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const when = $derived(store.looking ? formatDateTime(store.looking.version.created_at, messages.locale) : '');
</script>

{#if store.looking}
  <div class="band" role="status" data-board-looking>
    <span class="mark"><Icon name="rotate-ccw-clock" size="sm" /></span>
    <p class="words"><strong>{t('app.whiteboards.looking_when', { when })}</strong> · {t('app.whiteboards.looking_note')}</p>
    <span class="acts">
      <Button size="sm" icon="arrow-left" onclick={() => store.backToNow()}>{t('app.whiteboards.looking_back')}</Button>
      {#if store.mayWrite && store.isLive}
        <Button size="sm" tone="primary" icon="rotate-ccw-clock" onclick={() => store.bringBackLooked()}>{t('app.whiteboards.looking_restore')}</Button>
      {/if}
    </span>
  </div>
{/if}

<style>
  .band {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: var(--sp-100) var(--sp-150);
    padding: var(--sp-100) var(--sp-200);
    border-block-end: var(--bw-hairline) solid var(--status-info-border);
    background: var(--status-info-surface);
    color: var(--text-primary);
  }
  .mark { display: inline-flex; background: var(--status-info-surface); color: var(--status-info-text); }
  /* A band runs across the board: its sentence takes the width the acts leave, not a paragraph's measure. */
  .words { flex: 1 1 0; min-inline-size: 0; max-inline-size: none; margin: 0; font-size: var(--fs-090); }
  .acts { display: flex; flex-wrap: wrap; gap: var(--sp-100); }
  /* design-system-lint-ignore: `primitive.breakpoint.medium` (600px); a media query cannot read a custom property. */
  @media (width < 600px) {
    /* At 390 the band's two acts stand under its sentence (scene history). */
    .words { flex-basis: calc(100% - var(--sp-400)); }
  }
</style>
