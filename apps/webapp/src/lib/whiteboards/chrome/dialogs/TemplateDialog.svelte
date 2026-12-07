<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A template put on a board that already holds something (research §4.3): the workspace's
  // first, then the shipped ones (`specification.md` §7.1).
  import { Button, Dialog } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import BoardTemplates from '../../BoardTemplates.svelte';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';
  import { ownTemplates } from '../../ownTemplates.svelte.ts';
  import { workspaceIdOf } from '../../starts.ts';
  import { putStart } from '../putStart.ts';

  const { store }: { store: BoardStore } = $props();
  const own = ownTemplates({ isDrawn: false });
  // A workspace template's objects are put under its name (`BoardStore.putOwnTemplate`).
  const name = $derived(own.list.find((each) => each.id === workspaceIdOf(store.templateStart))?.name ?? '');
</script>

<Dialog size="l" bind:isOpen={store.isTemplating} title={t('app.whiteboards.template_put_menu')} dismissLabel={t('app.links.cancel')}
  primary={{ label: t('app.whiteboards.template_put_button'), onclick: () => { store.isTemplating = false; void putStart(store, store.templateStart, name); } }}>
  <BoardTemplates bind:chosen={store.templateStart} withBlank={false} />
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.isTemplating = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>
