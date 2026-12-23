<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Asks before an older version replaces the board for everyone (UC-CNV-06).
  import { Button, Dialog } from '@hubtask/design-system/components';
  import type { WhiteboardVersion } from '@hubtask/sync-engine';

  import { formatDateTime } from '../../../i18n/datetime.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import { shownName, versionWords } from '../../restore.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store, asked }: { store: BoardStore; asked: WhiteboardVersion } = $props();
</script>

<Dialog size="s" bind:isOpen={store.isRestoreAsked} title={t('app.whiteboards.restore_title')} dismissLabel={t('app.links.cancel')} onClose={() => (store.restoring = undefined)}>
  <p>{t(...versionWords(shownName(asked), formatDateTime(asked.created_at, messages.locale), 'app.whiteboards.restore_body', 'app.whiteboards.restore_body_named'))}</p>
  {#snippet actions()}
    <Button tone="secondary" onclick={() => { store.isRestoreAsked = false; store.restoring = undefined; }}>{t('app.links.cancel')}</Button>
    <Button tone="primary" onclick={() => void store.bringBack(asked.seq)}>{t('app.whiteboards.restore_confirm')}</Button>
  {/snippet}
</Dialog>
