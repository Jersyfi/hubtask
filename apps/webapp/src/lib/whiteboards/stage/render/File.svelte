<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // A file's card: the first page above, the mark, the name and pages · size below (F-4).
  import { tokenLength } from '@hubtask/design-system/components';
  import { lines, outlinePath, type Element } from '@hubtask/whiteboard';

  import { markOf, viewOf as fileViewOf } from '../../../files/viewing.ts';
  import { t } from '../../../i18n/i18n.svelte.ts';

  import type { RenderContext } from './context.ts';

  const { element: e, ctx }: { element: Element; ctx: RenderContext } = $props();
  const record = $derived(ctx.record(e.media_id));
  const page = $derived(record ? ctx.firstPage(record.id) : undefined);
  const foot = $derived(Math.min(e.height * 0.4, 64));
  const mark = $derived(record ? markOf(record) : '');
  /** The mark's corner (rule 15): a rect's `rx` takes no var(). */
  const round = tokenLength('--r-xs');
</script>

<g class="card file" class:chosen={ctx.chosen.has(e.id)} data-board-file={record ? fileViewOf(record) : 'card'}>
  <path d={outlinePath(e)} />
  <rect x={e.x + 1} y={e.y + 1} width={Math.max(e.width - 2, 0)} height={Math.max(e.height - foot - 1, 0)} class="file-top" />
  {#if page}
    <image href={page.url} x={e.x + e.width * 0.3} y={e.y + 12} width={e.width * 0.4} height={Math.max(e.height - foot - 18, 0)} preserveAspectRatio="xMidYMin meet" />
  {/if}
  {#if mark}
    <rect x={e.x + 10} y={e.y + 10} width={mark.length * 8 + 12} height={18} rx={round} class="file-mark" />
    <text x={e.x + 16} y={e.y + 23} class="file-mark-text">{mark}</text>
  {/if}
  <text x={e.x + 12} y={e.y + e.height - foot + 24} class="words">{lines(ctx.fileName(e.media_id) ?? t('app.whiteboards.card_unavailable'), e.width - 48, 14)[0] ?? ''}</text>
  <text x={e.x + 12} y={e.y + e.height - foot + 46} class="key">{e.text ? (lines(e.text, e.width - 48, 11)[0] ?? '') : ctx.fileLine(e.media_id)}</text>
  {#if ctx.isInteractive !== false}<g
    role="button"
    tabindex="-1"
    class="open"
    aria-label={t('app.whiteboards.file_open', { name: ctx.fileName(e.media_id) ?? '' })}
    onclick={() => ctx.openFile(e.media_id)}
    onkeydown={(event) => { if (event.key === 'Enter') ctx.openFile(e.media_id); }}
  ><text x={e.x + e.width - 12} y={e.y + e.height - foot + 24} text-anchor="end" class="open">↗</text></g>{/if}
</g>
