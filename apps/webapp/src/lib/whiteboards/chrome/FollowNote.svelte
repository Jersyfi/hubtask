<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Whom the view follows, said at the top in their colour (W-5).
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { Presence } from '../store/presence.svelte.ts';

  const { presence }: { presence: Presence } = $props();
</script>

{#if presence.followed}
  <p class="follow-note" data-board-following>{t('app.whiteboards.following_note', { name: presence.followed.name })}</p>
{/if}

<style>
  .follow-note {
    position: absolute;
    inset-block-start: 0;
    inset-inline: 0;
    margin: 0 auto;
    inline-size: fit-content;
    padding: var(--sp-025) var(--sp-150);
    border-radius: 0 0 var(--r-md) var(--r-md);
    background: var(--follow);
    color: var(--text-inverse);
    font-size: var(--fs-075);
    font-weight: var(--fw-semibold);
  }
</style>
