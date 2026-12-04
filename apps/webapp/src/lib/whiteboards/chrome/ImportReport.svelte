<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // An import's report in three parts (W-13, scene import): what came in by kind, what was
  // approximated and what was left out, each with its count and a sentence per code. The server
  // sends codes and counts (rule 8); the words are this client's. A part with nothing is not drawn.
  import { Callout } from '@hubtask/design-system/components';

  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import type { Report } from '../import/flow.ts';

  const { report }: { report: Report } = $props();

  /** A number as a message's parameter: the message writes it as the reader's locale writes numbers. */
  const count = (n: number) => n;
  /** A kind this build does not name is counted as objects from a newer Hubtask. */
  const kindWords = (kind: string, n: number) => {
    const code = `app.whiteboards.import_count_${kind.toLowerCase()}`;
    return messages.has(code) ? t(code, { count: count(n) }) : t('app.whiteboards.import_count_unknown', { count: count(n) });
  };
  /** A row's sentence; a code this build does not know is said by its count alone, never left out. */
  const rowWords = (row: { code: string; count: number; sources?: readonly string[] }) => {
    const code = `app.whiteboards.import_report_${row.code}`;
    const sentence = messages.has(code) ? t(code, { count: count(row.count) }) : t('app.whiteboards.import_report_other', { count: count(row.count) });
    return row.sources && row.sources.length > 0 ? t('app.whiteboards.import_report_sources', { sentence, sources: row.sources.join(', ') }) : sentence;
  };
  const approximated = $derived(report.approximated.reduce((sum, row) => sum + row.count, 0));
  const leftOut = $derived(report.leftOut.reduce((sum, row) => sum + row.count, 0));
</script>

<div class="report" data-board-import-report>
  <Callout tone="success" icon="check" title={t('app.whiteboards.import_brought', { count: count(report.brought) })}>
    <p class="words">{report.counts.map((each) => kindWords(each.kind, each.count)).join(t('app.whiteboards.import_list_joiner'))}</p>
  </Callout>
  {#if report.approximated.length > 0}
    <Callout tone="warning" icon="triangle-alert" title={t('app.whiteboards.import_approximated', { count: count(approximated) })}>
      <ul class="rows">{#each report.approximated as row (row.code)}<li>{rowWords(row)}</li>{/each}</ul>
    </Callout>
  {/if}
  {#if report.leftOut.length > 0}
    <Callout tone="info" icon="ban" title={t('app.whiteboards.import_left_out', { count: count(leftOut) })}>
      <ul class="rows">{#each report.leftOut as row (row.code)}<li>{rowWords(row)}</li>{/each}</ul>
    </Callout>
  {/if}
</div>

<style>
  .report { display: grid; gap: var(--sp-100); align-content: start; }
  .words { margin: 0; }
  .rows { margin: 0; padding-inline-start: var(--sp-200); display: grid; gap: var(--sp-025); }
</style>
