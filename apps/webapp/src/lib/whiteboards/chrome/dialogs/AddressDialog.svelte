<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A web link put on the board: its address asked for and checked as it is typed.
  import { Button, Dialog, Input } from '@hubtask/design-system/components';

  import { linkAddress } from '../../../data/whiteboards.svelte.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
  const linkError = $derived(!store.linkDraft.trim() || linkAddress(store.linkDraft) ? undefined : t('whiteboards.link_url_invalid'));
</script>

<Dialog size="s" bind:isOpen={store.isLinking} title={t('app.whiteboards.link_put')} dismissLabel={t('app.links.cancel')}>
  <Input label={t('app.whiteboards.link_address')} type="url" bind:value={store.linkDraft} error={linkError} placeholder="https://" />
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.isLinking = false)}>{t('app.links.cancel')}</Button>
    <Button tone="primary" disabledReason={store.linkDraft.trim() && !linkError ? undefined : t('whiteboards.link_url_invalid')} onclick={() => store.putLink()}>{t('app.whiteboards.link_put_confirm')}</Button>
  {/snippet}
</Dialog>
