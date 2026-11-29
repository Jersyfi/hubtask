<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An entry put on the board as its card (UC-CNV-02), chosen in the entry picker.
  import { Button, Dialog } from '@hubtask/design-system/components';
  import type { WorkItem } from '@hubtask/sync-engine';

  import EntryPicker from '../../../entries/EntryPicker.svelte';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  let picked = $state<WorkItem | undefined>(undefined);
</script>

<Dialog size="l" bind:isOpen={store.isPickingEntry} title={t('app.whiteboards.put_entry')} dismissLabel={t('app.links.cancel')} onClose={() => (picked = undefined)}
  primary={{ label: t('app.whiteboards.put_entry_confirm'), disabledReason: picked ? undefined : t('app.links.choose_first'), onclick: () => { const entry = picked; picked = undefined; store.putEntry(entry); } }}>
  <EntryPicker chosen={picked} onchoose={(item) => (picked = item)} />
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.isPickingEntry = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>
