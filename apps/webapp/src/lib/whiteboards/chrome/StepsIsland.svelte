<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The island of steps at the foot's start: undo and redo, redo under Insert on a phone.
  import { FloatingBar, IconButton } from '@hubtask/design-system/components';

  import { viewport } from '../../frame/viewport.svelte.ts';
  import { t } from '../../i18n/i18n.svelte.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store }: { store: BoardStore } = $props();
</script>

  <FloatingBar class="island bottom-left" role="group" aria-label={t('app.whiteboards.history_steps')}>
    <IconButton size="sm" icon="undo-2" label={t('app.whiteboards.undo')} aria-keyshortcuts="Control+Z Meta+Z" disabledReason={store.canUndo ? undefined : t('app.whiteboards.nothing_to_undo')} onclick={() => store.undo()} />
    {#if !viewport.isCompact}<IconButton size="sm" icon="redo-2" label={t('app.whiteboards.redo')} aria-keyshortcuts="Control+Shift+Z Meta+Shift+Z" disabledReason={store.canRedo ? undefined : t('app.whiteboards.nothing_to_redo')} onclick={() => store.redo()} />{/if}
  </FloatingBar>
