<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A template put on a board that already holds something (research §4.3).
  import { Button, Dialog } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import BoardTemplates, { templateOf } from '../../BoardTemplates.svelte';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

<Dialog size="l" bind:isOpen={store.isTemplating} title={t('app.whiteboards.template_put_menu')} dismissLabel={t('app.links.cancel')}
  primary={{ label: t('app.whiteboards.template_put_button'), onclick: () => { const name = templateOf(store.templateStart); if (name) store.putTemplate(name); } }}>
  <BoardTemplates bind:chosen={store.templateStart} withBlank={false} />
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.isTemplating = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>
