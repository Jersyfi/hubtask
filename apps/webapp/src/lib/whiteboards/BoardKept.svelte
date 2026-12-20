<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A board whose product is off where it lives: it is kept, and exported all the same, since
  // exporting is the base's (P-03, UC-WRK-50 check 18) and asks only for the board's identifier.
  import { Button, Icon } from '@hubtask/design-system/components';

  import { boardFileName, whiteboards } from '../data/whiteboards.svelte.ts';
  import { toast } from '../frame/toasts.svelte.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { platform } from '../platform/index.ts';
  import { renderProblem } from '../problem.ts';

  const { boardId }: { boardId: string } = $props();

  let isExporting = $state(false);
  async function exportKept() {
    isExporting = true;
    try {
      const native = await whiteboards.exportNative(boardId);
      const name = boardFileName(native.title, 'json');
      platform.saveFile(new Blob([JSON.stringify(native, null, 2)], { type: 'application/json' }), name);
      toast.show({ text: t('app.export.done', { name }), tone: 'success' });
    } catch (error) {
      toast.show({ text: renderProblem(error as never, messages).message, tone: 'danger' });
    } finally {
      isExporting = false;
    }
  }
</script>

<div class="kept" data-board-kept>
  <p class="kept-words"><Icon name="download" size="sm" />{t('app.export.board_while_off')}</p>
  <Button size="sm" tone="secondary" icon="download" isBusy={isExporting} busyLabel={t('app.workspace.saving')} onclick={() => void exportKept()}>{t('app.export.export_board')}</Button>
</div>

<style>
  /* The words and their export in one row that wraps whole; the button never breaks its line. */
  .kept { display: flex; flex-wrap: wrap; align-items: center; gap: var(--sp-050) var(--sp-100); color: var(--text-secondary); }
  .kept-words { display: inline-flex; align-items: center; gap: var(--sp-050); margin: 0; }
  .kept :global(button) { white-space: nowrap; }
</style>
