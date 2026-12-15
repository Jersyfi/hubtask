<!-- SPDX-License-Identifier: Apache-2.0
     Copyright (c) 2026 Jérôme Bastian Winkel -->
<script lang="ts">
  // Files on their way onto the board (§8.2–§8.4, scene media): each upload's placeholder at its
  // box with its name, how far it is and *Cancel*, or why it failed with *Try again* and *Remove*;
  // a PDF's small menu at the drop: as its card or as its pages. Under the islands, as the objects are.
  import { Button, ContextMenu, Icon, ProgressBar, tokenLength, type MenuItem } from '@hubtask/design-system/components';

  import { messages, t } from '../../i18n/i18n.svelte.ts';
  import { formatCount } from '../../i18n/number.ts';
  import { PDF_PAGES_MOST } from '../media/place.ts';
  import type { BoardStore } from '../store/BoardStore.svelte.ts';

  const { store, room }: { store: BoardStore; room: HTMLElement | null } = $props();

  const view = $derived(store.view);
  // A placeholder as wide as its box starts at the box's start; a narrower box's placeholder, at
  // its least width, is centred on the box - the act's cells leave that room (place.ts, actLayout).
  const least = tokenLength('--layout-upload-least');
  const startOf = (each: { x: number; width: number }) => (each.width * view.zoom >= least ? (each.x - view.x) * view.zoom : (each.x + each.width / 2 - view.x) * view.zoom - least / 2);
  const percent = $derived(new Intl.NumberFormat(messages.locale, { style: 'percent', maximumFractionDigits: 0 }));
  const shareOf = (each: { sent: number; total: number }) => (each.total > 0 ? Math.min(1, each.sent / each.total) : 0);
  // A transport that cannot stream the bytes says how far only at the end: until a share is told,
  // the bar is indeterminate and no share is written, never "0 %".
  const isKnown = (each: { sent: number; isPages: boolean }) => each.isPages || each.sent > 0;
  const asked = $derived(store.uploads.asking);
  const pdfItems = $derived<MenuItem[]>(asked ? [
    { id: 'card', label: t('app.whiteboards.pdf_as_card'), icon: 'file-text', description: t('app.whiteboards.pdf_as_card_hint') },
    {
      id: 'pages', label: asked.pages > PDF_PAGES_MOST ? t('app.whiteboards.pdf_first_pages', { count: PDF_PAGES_MOST }) : t('app.whiteboards.pdf_as_pages'), icon: 'frame',
      description: asked.pages > PDF_PAGES_MOST ? t('app.whiteboards.pdf_too_long', { count: formatCount(asked.pages, messages.locale), most: String(PDF_PAGES_MOST) }) : t('app.whiteboards.pdf_as_pages_hint'),
    },
  ] : []);
</script>

{#each store.uploads.placeholders as each (each.id)}
  <div
    class="upload"
    class:failed={!!each.problem}
    role="group"
    aria-label={each.name}
    data-board-upload
    style:transform={`translate(${startOf(each)}px, ${(each.y + each.height / 2 - view.y) * view.zoom}px)`}
    style:inline-size={`${each.width * view.zoom}px`}
  >
    {#if each.problem}
      <span class="name" title={each.name}><Icon name="circle-alert" size="sm" /><span class="cut">{each.name}</span></span>
      <span class="sub" title={t('app.whiteboards.upload_failed', { reason: each.problem })}>{t('app.whiteboards.upload_failed', { reason: each.problem })}</span>
      <span class="acts">
        {#if each.canRetry}
          <Button size="sm" tone="secondary" aria-label={t('app.whiteboards.upload_retry_named', { name: each.name })} onclick={() => store.uploads.retry(each.id)}>{t('app.whiteboards.upload_retry')}</Button>
        {/if}
        <Button size="sm" tone="subtle" aria-label={t('app.whiteboards.upload_remove_named', { name: each.name })} onclick={() => store.uploads.remove(each.id)}>{t('app.whiteboards.upload_remove')}</Button>
      </span>
    {:else}
      <span class="name sub">{each.name}</span>
      <ProgressBar label={each.isPages ? t('app.whiteboards.pdf_pages_up', { name: each.name }) : t('app.whiteboards.upload_of', { name: each.name })} value={isKnown(each) ? Math.round(100 * shareOf(each)) : undefined} size="sm" />
      <span class="acts">
        <span class="share" aria-hidden="true">{each.isPages ? t('app.whiteboards.pdf_pages_count', { done: String(each.sent), count: String(each.total) }) : isKnown(each) ? percent.format(shareOf(each)) : ''}</span>
        <Button size="sm" tone="subtle" aria-label={t('app.whiteboards.upload_cancel_named', { name: each.name })} onclick={() => store.uploads.cancel(each.id)}>{t('app.whiteboards.upload_cancel')}</Button>
      </span>
    {/if}
  </div>
{/each}

<ContextMenu
  label={asked ? t('app.whiteboards.pdf_heading', { name: asked.name, count: asked.pages }) : ''}
  isLabelShown
  items={pdfItems}
  point={asked?.client ?? { x: 0, y: 0 }}
  isOpen={!!asked && store.writable}
  {room}
  onselect={(id) => store.uploads.choosePdf(id === 'pages' ? 'pages' : 'card')}
  onClose={() => queueMicrotask(() => { if (store.uploads.asking) store.uploads.choosePdf('none'); })}
/>

<style>
  /* A placeholder stands on its box, at the board's zoom, on the sunken surface (scene media); never wider than the board's view. */
  /* At least as large as its name, its share and Cancel need however far out the board is: the act's cells are laid this far apart (place.ts). */
  .upload { position: absolute; inset-block-start: 0; inset-inline-start: 0; transform-origin: 0 0; box-sizing: border-box; min-inline-size: var(--layout-upload-least); max-inline-size: calc(100% - 2 * var(--sp-300)); min-block-size: var(--layout-upload-least-block); display: flex; flex-direction: column; gap: var(--sp-050); padding: var(--sp-100) var(--sp-150); border: var(--bw-hairline) solid var(--border-subtle); border-radius: var(--r-md); background: var(--bg-surface-sunken); }
  /* The name in the primary tone on one line, the reason in the secondary on two at most, the rest
     in their titles: a failed placeholder is as tall as the act's cells leave it however long its
     words are, so the next row's placeholder never stands on it (place.ts, actLayout). */
  /* Centred on its box's middle line. */
  .upload { translate: 0 -50%; }
  /* On its way it holds less than its least height: its name, bar and Cancel stand in the middle. */
  .upload:not(.failed) { justify-content: center; }
  .upload.failed { border: var(--bw-thick) dashed var(--status-danger-border); border-radius: var(--r-xs); background: var(--status-danger-surface); color: var(--text-primary); }
  .upload.failed .sub { color: var(--text-secondary); font-size: var(--fs-075); overflow-wrap: anywhere; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; line-clamp: 2; overflow: hidden; }
  .cut { overflow: hidden; text-overflow: ellipsis; }
  .upload.failed .acts { margin-block-start: auto; }
  .upload.failed :global(svg) { flex: none; color: var(--status-danger-text); }
  /* On its way, the name stands quiet in the secondary tone and regular weight; failed, it leads (scene media). */
  .upload:not(.failed) .name { color: var(--text-secondary); font-weight: var(--fw-regular); }
  .name { display: flex; align-items: center; gap: var(--sp-050); font-size: var(--fs-075); font-weight: var(--fw-semibold); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .acts { display: flex; align-items: center; gap: var(--sp-050); justify-content: flex-end; }
  /* How far, at the row's start, Cancel at its end (scene media). */
  .share { margin-inline-end: auto; font-family: var(--font-mono); font-size: var(--fs-075); color: var(--text-primary); }
</style>
