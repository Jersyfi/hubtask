<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // *Insert* › *Emoji*: one emoji put alone, as a text at size 48 where things land (§4.5).
  import { Button, Dialog } from '@hubtask/design-system/components';

  import { t } from '../../../i18n/i18n.svelte.ts';
  import EmojiPicker from '../../../pages/EmojiPicker.svelte';
  import type { BoardStore } from '../../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

<Dialog size="s" bind:isOpen={store.isPickingEmoji} title={t('app.whiteboards.emoji_put_title')} dismissLabel={t('app.links.cancel')}>
  <EmojiPicker onpick={(emoji) => store.putEmoji(emoji)} />
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (store.isPickingEmoji = false)}>{t('app.links.cancel')}</Button>
  {/snippet}
</Dialog>
