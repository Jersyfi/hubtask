<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // What happens to a dropped file, said once per device after the first (scene wbfiles); on a touch
  // screen in its own words, as wide as the board leaves.
  import { FloatingBar, IconButton } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

{#if store.isFileHintShown}
  <FloatingBar class="island file-hint" role="status" data-board-file-hint>
    <div><strong>{t('app.whiteboards.file_hint_title')}</strong><p>{t(viewport.isCoarse ? 'app.whiteboards.file_hint_touch' : 'app.whiteboards.file_hint')}</p></div>
    <IconButton icon="x" size="sm" tone="subtle" label={t('app.whiteboards.file_hint_close')} onclick={() => (store.isFileHintShown = false)} />
  </FloatingBar>
{/if}
