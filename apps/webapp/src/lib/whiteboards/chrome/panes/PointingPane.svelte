<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The part of the pane that lists what points at the board (UC-CNV-07).
  import { Button, Stack } from '@hubtask/design-system/components';

  import { backlinkHref } from '../../../data/whiteboards.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

<Stack gap="050">
  {#if !store.backlinks}
    <Button size="sm" tone="subtle" icon="link" onclick={() => void store.openBacklinks()}>{t('app.whiteboards.backlinks_show')}</Button>
  {:else}
    <ul class="choices" aria-label={t('app.whiteboards.backlinks')}>
      {#each store.backlinks as link (link.source_kind + link.source_id)}
        <li>
          <a href={backlinkHref(link)}>{link.title}</a>
          <span class="quiet">{t(`app.whiteboards.backlink.${link.source_kind}`)} · {t(`app.whiteboards.strength.${link.strength}`)}</span>
        </li>
      {:else}
        <li class="quiet">{t('app.whiteboards.no_backlinks')}</li>
      {/each}
    </ul>
  {/if}
</Stack>

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
  .choices { margin: 0; padding: 0; list-style: none; display: grid; gap: var(--sp-025); }
</style>
