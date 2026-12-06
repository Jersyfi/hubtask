<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Time records as a file while Time is off (UC-WRK-50 check 18, P-03): exporting is the base's.
  // The days are chosen; whose records the file holds is the server's answer to the reader's
  // rights, as the report's export asks it. A hub narrows it to that hub.
  import { untrack } from 'svelte';

  import { Button, Dialog, Input, Stack } from '@hubtask/design-system/components';

  import { actor } from '../data/account.svelte.ts';
  import { exportCsv } from '../data/time.ts';
  import { time } from '../data/time.svelte.ts';
  import { t, messages } from '../i18n/i18n.svelte.ts';
  import { todayIn } from '../i18n/zone.ts';
  import { platform } from '../platform/index.ts';
  import { renderProblem } from '../problem.ts';

  interface Props {
    hubId?: string;
    isOpen?: boolean;
  }

  let { hubId, isOpen = $bindable(false) }: Props = $props();

  const today = untrack(() => todayIn(actor.zone));
  let from = $state(`${today.slice(0, 8)}01`);
  let to = $state(today);
  let isExporting = $state(false);
  let failure = $state<string | undefined>(undefined);
  let notice = $state<string | undefined>(undefined);

  async function run() {
    isExporting = true;
    failure = undefined;
    notice = undefined;
    try {
      const rows = await time.export({ from, to, ...(hubId ? { hub_id: hubId } : {}) });
      const name = `time-${from}-${to}.csv`;
      platform.saveFile(new Blob([exportCsv(rows)], { type: 'text/csv;charset=utf-8' }), name);
      notice = rows.truncated ? t('app.time.export_truncated') : t('app.export.done', { name });
    } catch (error) {
      failure = renderProblem(error as never, messages).message;
    } finally {
      isExporting = false;
    }
  }
</script>

<Dialog size="s" bind:isOpen title={t('app.export.export_time')} dismissLabel={t('app.workspace.cancel')}
  primary={{ label: t('app.export.go'), onclick: () => void run(), isBusy: isExporting, busyLabel: t('app.workspace.saving') }}>
  <Stack gap="150">
    <p class="quiet">{t('app.export.time_explains')}</p>
    <Input label={t('app.time.from')} type="date" bind:value={from} />
    <Input label={t('app.time.to')} type="date" bind:value={to} />
    {#if notice}<p role="status" data-time-exported>{notice}</p>{/if}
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
