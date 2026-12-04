<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // The last import's report, kept beside the board until the pane is closed (§9.1, scene import):
  // when and where it came in, and the report's three parts.
  import { formatDateTime } from '../../../i18n/datetime.ts';
  import { messages, t } from '../../../i18n/i18n.svelte.ts';
  import type { Imported } from '../../import/imported.ts';
  import ImportReport from '../ImportReport.svelte';

  const { imported }: { imported: Imported } = $props();
  const total = $derived(imported.report.counts.reduce((sum, each) => sum + each.count, 0));
</script>

<p class="quiet">{t(imported.target === 'new' ? 'app.whiteboards.import_pane_new' : 'app.whiteboards.import_pane_this', { when: formatDateTime(imported.at, messages.locale), count: total })}</p>
{#if imported.unplaced > 0}<p class="quiet">{t('app.whiteboards.carried_unplaced', { count: String(imported.unplaced) })}</p>{/if}
<ImportReport report={imported.report} />

<style>
  .quiet { margin: 0; color: var(--text-secondary); font-size: var(--fs-075); }
</style>
