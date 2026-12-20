<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The ⋯'s pickers, the keyboard's way to connect and to add to the choice (WCAG 2.5.7), and a
  // web link's address changed.
  import { Button, Dialog, Input, Select } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store, picking }: { store: BoardStore; picking: 'connect' | 'add' | 'address' } = $props();
  const chosen = $derived(store.chosen);
</script>

<Dialog size="s" isOpen={true} title={t(picking === 'connect' ? 'app.whiteboards.connect_to' : picking === 'add' ? 'app.whiteboards.add_to_selection' : 'app.whiteboards.link_address')} dismissLabel={t('app.links.cancel')} onClose={() => (store.picking = undefined)}>
  {#if picking === 'address'}
    <Input label={t('app.whiteboards.link_address')} type="url" bind:value={store.pickedId} placeholder="https://" />
  {:else}
    <!-- The title names the field; said once on the screen, the label stays for a screen reader. -->
    <Select label={t(picking === 'connect' ? 'app.whiteboards.connect_to' : 'app.whiteboards.add_to_selection')} isLabelHidden placeholder={t('app.whiteboards.connect_to_choose')} bind:value={store.pickedId} options={store.others(picking === 'connect' && chosen ? [chosen.id] : store.selected)} />
  {/if}
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.picking = undefined)}>{t('app.links.cancel')}</Button>
    <Button tone="primary" disabledReason={store.pickedId ? undefined : t('app.links.choose_first')} onclick={() => store.picked()}>{t(picking === 'connect' ? 'app.whiteboards.connect_confirm' : picking === 'add' ? 'app.whiteboards.add_confirm' : 'app.whiteboards.pick_confirm')}</Button>
  {/snippet}
</Dialog>
