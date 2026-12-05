<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A hub's objects as a file (UC-WRK-50 check 18): a base function of every object, offered to
  // whoever reads the hub, also while Assets is off (P-03). The rows past the server's cap are said,
  // not left to be discovered from a short file.
  import { Button, Dialog, Select, Stack } from '@hubtask/design-system/components';

  import { cmdb } from '../data/cmdb.svelte.ts';
  import { exportFileName, isTruncated } from '../data/views.ts';
  import { messages, t } from '../i18n/i18n.svelte.ts';
  import { platform } from '../platform/index.ts';
  import { renderProblem } from '../problem.ts';

  interface Props {
    hubId: string;
    /** The hub's name, which names the file. */
    hubName: string;
    isOpen?: boolean;
  }

  let { hubId, hubName, isOpen = $bindable(false) }: Props = $props();

  let format = $state<'CSV' | 'JSON'>('CSV');
  let isExporting = $state(false);
  let failure = $state<string | undefined>(undefined);
  let notice = $state<string | undefined>(undefined);

  async function run() {
    isExporting = true;
    failure = undefined;
    notice = undefined;
    try {
      const document = await cmdb.exportFile(hubId, format);
      const fileName = document.fileName ?? exportFileName(hubName, format);
      platform.saveFile(document.body, fileName);
      notice = isTruncated(document.headers) ? t('app.export.objects_truncated') : t('app.export.done', { name: fileName });
    } catch (error) {
      failure = renderProblem(error as never, messages).message;
    } finally {
      isExporting = false;
    }
  }
</script>

<Dialog size="s" bind:isOpen title={t('app.export.export_objects')} dismissLabel={t('app.workspace.cancel')}
  primary={{ label: t('app.export.go'), onclick: () => void run(), isBusy: isExporting, busyLabel: t('app.workspace.saving') }}>
  <Stack gap="150">
    <p class="quiet">{t('app.export.objects_explains')}</p>
    <Select label={t('app.export.format')} bind:value={format}
      options={(['CSV', 'JSON'] as const).map((each) => ({ value: each, label: t(`app.export.format_${each}`) }))} />
    {#if notice}<p role="status" data-objects-exported>{notice}</p>{/if}
    {#if failure}<p role="alert" class="failure">{failure}</p>{/if}
  </Stack>
  {#snippet actions()}
    <Button tone="secondary" onclick={() => (isOpen = false)}>{t('app.workspace.cancel')}</Button>
  {/snippet}
</Dialog>

<style>
  .quiet { margin: 0; color: var(--text-secondary); }
  .failure { margin: 0; color: var(--text-danger); }
</style>
